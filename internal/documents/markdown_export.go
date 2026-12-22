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
	api.respondPluginCommand(w, r, "md2html", req.Format, markdownPluginInput{Text: req.Markdown, Name: req.Name}, req.Grant, false)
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
