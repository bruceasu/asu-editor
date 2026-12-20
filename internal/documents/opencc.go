package documents

import (
	"bytes"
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
	"unicode/utf8"

	"asu-editor/internal/plugins"
)

type conversionOutput struct {
	buffer bytes.Buffer
	limit  int
}

func (output *conversionOutput) Write(data []byte) (int, error) {
	if len(data) > output.limit-output.buffer.Len() {
		return 0, errors.New("tool output exceeds the size limit")
	}
	return output.buffer.Write(data)
}

func serveOpenCC(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Text string `json:"text"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes+1024)).Decode(&request); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	converted, err := convertOpenCC(r.Context(), request.Text, request.Mode)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"text": converted})
}

func convertOpenCC(ctx context.Context, text, mode string) (string, error) {
	switch mode {
	case "s2t", "t2s", "s2hk", "s2tw", "s2twp":
	default:
		return "", errors.New("unsupported OpenCC conversion")
	}
	if len(text) > maxDocumentBytes || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return "", errors.New("OpenCC requires UTF-8 text without NUL bytes and up to 16 MiB")
	}
	if text == "" {
		return "", nil
	}
	target, err := resolveOpenCC(plugins.Locate, exec.LookPath)
	if err != nil {
		return "", err
	}
	config := mode + ".json"
	if target.ConfigDir != "" {
		config, err = filepath.Abs(filepath.Join(target.ConfigDir, config))
		if err != nil {
			return "", err
		}
	}
	// The native CLI's file-input mode preserves a final newline.
	input, err := os.CreateTemp("", "asu-opencc-*.txt")
	if err != nil {
		return "", err
	}
	defer os.Remove(input.Name())
	_, writeErr := input.WriteString(text)
	if err := errors.Join(writeErr, input.Close()); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, target.Executable, "-c", config, "-i", input.Name())
	if filepath.IsAbs(target.Executable) {
		command.Dir = filepath.Dir(target.Executable)
	}
	configureToolProcess(command)
	output := conversionOutput{limit: maxDocumentBytes}
	diagnostic := conversionOutput{limit: 8192}
	command.Stdout = &output
	command.Stderr = &diagnostic
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("OpenCC did not finish: %w", ctx.Err())
		}
		if message := strings.TrimSpace(diagnostic.buffer.String()); message != "" {
			return "", fmt.Errorf("OpenCC: %s", message)
		}
		return "", fmt.Errorf("OpenCC failed: %w", err)
	}
	if !utf8.Valid(output.buffer.Bytes()) {
		return "", errors.New("OpenCC returned invalid UTF-8")
	}
	return output.buffer.String(), nil
}

func resolveOpenCC(locate func(string) (plugins.Target, error), lookPath func(string) (string, error)) (plugins.Target, error) {
	program := os.Getenv("ASU_OPENCC")
	var target plugins.Target
	if program == "" {
		var err error
		target, err = locate("opencc")
		if err != nil && !errors.Is(err, plugins.ErrUnavailable) {
			return plugins.Target{}, err
		}
		program = "opencc"
	}
	if target.Executable == "" {
		var err error
		target.Executable, err = lookPath(program)
		if err != nil {
			return plugins.Target{}, fmt.Errorf("OpenCC executable unavailable (%s). Install it in plugins/opencc, add it to PATH, or set ASU_OPENCC: %w", program, err)
		}
	}
	if dir := os.Getenv("ASU_OPENCC_CONFIG_DIR"); dir != "" {
		target.ConfigDir = dir
	} else if target.ConfigDir == "" && filepath.IsAbs(target.Executable) {
		dir := filepath.Dir(target.Executable)
		// The original loose installation keeps its dictionaries beside the executable.
		if _, err := os.Stat(filepath.Join(dir, "s2t.json")); err == nil {
			target.ConfigDir = dir
		}
	}
	return target, nil
}
