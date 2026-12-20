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
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"asu-editor/internal/plugins"
)

type nativeToolRequest struct {
	Action   string `json:"action"`
	Text     string `json:"text"`
	Baseline string `json:"baseline"`
	Option   string `json:"option"`
	Language string `json:"language,omitempty"`
	Grant    string `json:"grant"`
}

type sourceSymbol struct {
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
	Line int    `json:"line"`
}

func (api *fileAPI) serveNativeTextTool(w http.ResponseWriter, r *http.Request) {
	var req nativeToolRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 12*maxDocumentBytes+1024)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch req.Action {
	case "git-head":
		api.respondPluginCommand(w, r, "git", "head", req, req.Grant, false)
	case "sort":
		api.respondPluginCommand(w, r, "sort", "sort", req, "", false)
	case "diff":
		api.respondPluginCommand(w, r, "diff", "compare", req, "", false)
	case "symbols":
		api.respondPluginCommand(w, r, "ctags", "symbols", req, "", false)
	default:
		apiError(w, http.StatusUnprocessableEntity, errors.New("unknown native text tool"))
	}
}

func runNativeTextTool(ctx context.Context, req nativeToolRequest) (any, error) {
	for _, text := range []string{req.Text, req.Baseline} {
		if len(text) > maxDocumentBytes || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return nil, errors.New("the tool requires UTF-8 text without NUL bytes and up to 16 MiB per input")
		}
	}
	switch req.Action {
	case "sort":
		return sortDocumentLines(ctx, req.Text, req.Option)
	case "diff":
		return diffDocuments(ctx, req.Baseline, req.Text)
	case "symbols":
		return scanSourceSymbols(ctx, req.Text, req.Option)
	default:
		return nil, errors.New("unknown native text tool")
	}
}

func runNativeTool(ctx context.Context, id, dir string, args ...string) (string, int, error) {
	target, err := plugins.Locate(id)
	if errors.Is(err, plugins.ErrUnavailable) {
		target.Executable, err = exec.LookPath(id)
		if err != nil {
			return "", 0, fmt.Errorf("%s plugin is unavailable; install it in plugins/%s or provide it on PATH", id, id)
		}
		if runtime.GOOS == "windows" && id == "sort" && strings.EqualFold(filepath.Clean(target.Executable), filepath.Join(os.Getenv("SystemRoot"), "System32", "sort.exe")) {
			return "", 0, errors.New("the sort plugin requires GNU sort; install it in plugins/sort or provide it on PATH")
		}
	} else if err != nil {
		return "", 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, target.Executable, args...)
	command.Dir = dir
	command.Env = append(command.Environ(), "LC_ALL=C", "CTAGS=", "ETAGS=")
	configureToolProcess(command)
	output := conversionOutput{limit: maxDocumentBytes}
	diagnostic := conversionOutput{limit: 8192}
	command.Stdout, command.Stderr = &output, &diagnostic
	err = command.Run()
	if ctx.Err() != nil {
		return "", 0, fmt.Errorf("%s did not finish: %w", id, ctx.Err())
	}
	var exit *exec.ExitError
	if id == "diff" && errors.As(err, &exit) && exit.ExitCode() == 1 && diagnostic.buffer.Len() == 0 {
		err = nil
	}
	if err != nil {
		if message := strings.TrimSpace(diagnostic.buffer.String()); message != "" {
			return "", 0, fmt.Errorf("%s: %s", id, message)
		}
		return "", 0, fmt.Errorf("%s: %w", id, err)
	}
	if !utf8.Valid(output.buffer.Bytes()) {
		return "", 0, fmt.Errorf("%s returned invalid UTF-8", id)
	}
	return strings.ReplaceAll(output.buffer.String(), "\r\n", "\n"), command.ProcessState.ExitCode(), nil
}

func sortDocumentLines(ctx context.Context, text, option string) (map[string]string, error) {
	var args []string
	switch option {
	case "ascending":
	case "descending":
		args = append(args, "-r")
	case "unique":
		args = append(args, "-u")
	case "numeric":
		args = append(args, "-n")
	default:
		return nil, errors.New("unsupported sort order")
	}
	dir, err := os.MkdirTemp("", "asu-sort-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte(text), 0600); err != nil {
		return nil, err
	}
	sorted, _, err := runNativeTool(ctx, "sort", dir, append(args, "input.txt")...)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(text, "\n") {
		sorted = strings.TrimSuffix(sorted, "\n")
	}
	return map[string]string{"text": sorted}, nil
}

func diffDocuments(ctx context.Context, baseline, current string) (map[string]any, error) {
	dir, err := os.MkdirTemp("", "asu-diff-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "baseline.txt"), []byte(baseline), 0600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "current.txt"), []byte(current), 0600); err != nil {
		return nil, err
	}
	diff, status, err := runNativeTool(ctx, "diff", dir, "-u", "-L", "baseline", "-L", "current", "baseline.txt", "current.txt")
	if err != nil {
		return nil, err
	}
	return map[string]any{"text": diff, "different": status == 1}, nil
}

var ctagsLanguages = map[string]struct{ language, extension string }{
	"c": {"C", ".c"}, "cpp": {"C++", ".cpp"}, "java": {"Java", ".java"},
	"javascript": {"JavaScript", ".js"}, "jsx": {"JavaScript", ".jsx"},
	"typescript": {"TypeScript", ".ts"}, "tsx": {"TypeScript", ".tsx"},
	"python": {"Python", ".py"}, "sql": {"SQL", ".sql"}, "sh": {"Sh", ".sh"},
}

func scanSourceSymbols(ctx context.Context, text, language string) (map[string][]sourceSymbol, error) {
	spec, ok := ctagsLanguages[language]
	if !ok {
		return nil, errors.New("unsupported source outline language")
	}
	dir, err := os.MkdirTemp("", "asu-ctags-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	name := "document" + spec.extension
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
		return nil, err
	}
	tags, _, err := runNativeTool(ctx, "ctags", dir, "--options=NONE", "-f", "-", "--format=2", "--excmd=number", "--fields=+nK", "--sort=no", "--language-force="+spec.language, name)
	if err != nil {
		return nil, err
	}
	return map[string][]sourceSymbol{"symbols": parseSourceSymbols(tags, strings.Count(text, "\n")+1)}, nil
}

func parseSourceSymbols(tags string, maxLine int) []sourceSymbol {
	symbols := []sourceSymbol{}
	for _, tag := range strings.Split(tags, "\n") {
		fields := strings.Split(tag, "\t")
		if len(fields) < 3 || fields[0] == "" || strings.HasPrefix(fields[0], "!_TAG_") {
			continue
		}
		line, err := strconv.Atoi(strings.TrimSuffix(fields[2], `;"`))
		if err != nil || line < 1 || line > maxLine {
			continue
		}
		symbol := sourceSymbol{Name: fields[0], Line: line}
		if len(fields) > 3 && !strings.HasPrefix(fields[3], "line:") {
			symbol.Kind = strings.TrimPrefix(fields[3], "kind:")
		}
		symbols = append(symbols, symbol)
	}
	slices.SortStableFunc(symbols, func(a, b sourceSymbol) int { return a.Line - b.Line })
	return symbols
}
