package documents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"asu-editor/internal/plugins"
)

func markdownExporter() (string, error) {
	if executable := os.Getenv("ASU_MD2HTML"); executable != "" {
		return exec.LookPath(executable)
	}
	target, err := plugins.Locate("md2html")
	if err == nil {
		return target.Executable, nil
	}
	if !errors.Is(err, plugins.ErrUnavailable) {
		return "", err
	}
	executable, err := exec.LookPath("md2html")
	if err != nil {
		return "", errors.New("md2html is unavailable; install the export plugin or set ASU_MD2HTML")
	}
	return executable, nil
}

func pandocExporter() (string, error) {
	name := os.Getenv("ASU_PANDOC")
	if name == "" {
		name = "pandoc"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", errors.New("Pandoc is unavailable; install it or set ASU_PANDOC")
	}
	return path, nil
}

func markdownExportAvailable() bool {
	_, err := markdownExporter()
	return err == nil
}

func pandocAvailable() bool {
	_, err := pandocExporter()
	return err == nil
}

func (api *fileAPI) exportMarkdown(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Markdown string `json:"markdown"`
		Format   string `json:"format"`
		Name     string `json:"name"`
		Grant    string `json:"grant"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes+1024)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if len(req.Markdown) > maxDocumentBytes {
		apiError(w, http.StatusRequestEntityTooLarge, errors.New("document exceeds 16 MiB"))
		return
	}
	contentTypes := map[string]string{
		"html": "text/html; charset=utf-8",
		// Chromium App can intercept application/pdf before fetch receives its body.
		"pdf":  "application/octet-stream",
		"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	}
	contentType, ok := contentTypes[req.Format]
	if !ok {
		apiError(w, http.StatusBadRequest, errors.New("unsupported Markdown export format"))
		return
	}
	var imageRoot string
	if req.Grant != "" {
		if len(api.key) == 0 {
			apiError(w, http.StatusServiceUnavailable, errors.New("local file grants are unavailable"))
			return
		}
		path, err := api.resolve(req.Grant)
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
		imageRoot = filepath.Dir(path)
	}
	dir, err := os.MkdirTemp("", "asu-export-*")
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	defer os.RemoveAll(dir)
	if imageRoot == "" {
		imageRoot = dir
	}
	name := strings.TrimSuffix(req.Name, filepath.Ext(req.Name)) + ".md"
	if !validFileName(name) || name == ".md" {
		name = "document.md"
	}
	input := filepath.Join(dir, name)
	if err := os.WriteFile(input, []byte(req.Markdown), 0600); err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	path, err := renderMarkdownExport(ctx, dir, input, imageRoot, req.Format)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, errors.New("the export tool did not produce a file"))
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 64<<20 {
		apiError(w, http.StatusUnprocessableEntity, errors.New("the exported file is empty or exceeds 64 MiB"))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), file)
}

func renderMarkdownExport(ctx context.Context, dir, input, imageRoot, format string) (string, error) {
	executable, err := markdownExporter()
	if err != nil {
		return "", err
	}
	html := filepath.Join(dir, "export.html")
	args := []string{"--image-root", imageRoot, "--output", html, input}
	if format != "docx" {
		args = append(args, "--offline")
	}
	if format == "pdf" {
		args = append(args, "--pdf")
	}
	if err := runExportTool(ctx, dir, executable, args...); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "export."+format)
	if format == "docx" {
		pandoc, err := pandocExporter()
		if err != nil {
			return "", err
		}
		if err := runExportTool(ctx, dir, pandoc, "--from=html", "--to=docx", "--output", path, html); err != nil {
			return "", err
		}
	}
	return path, nil
}

func runExportTool(ctx context.Context, dir, executable string, args ...string) error {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = dir
	configureToolProcess(cmd)
	stderr := conversionOutput{limit: 4096}
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if message := strings.TrimSpace(stderr.buffer.String()); message != "" {
			return errors.New(message)
		}
		return fmt.Errorf("%s: %w", filepath.Base(executable), err)
	}
	return nil
}
