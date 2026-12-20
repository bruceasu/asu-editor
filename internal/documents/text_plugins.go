package documents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"asu-editor/internal/plugins"
)

type textPluginRequest struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Option string `json:"option,omitempty"`
}

type textPluginReply struct {
	Text    *string `json:"text"`
	Message string  `json:"message,omitempty"`
}

func (api *fileAPI) listTextPlugins(w http.ResponseWriter) {
	tools, err := plugins.TextTools()
	if err != nil {
		apiError(w, http.StatusServiceUnavailable, err)
		return
	}
	jsonResponse(w, http.StatusOK, tools)
}

func (api *fileAPI) runTextPlugin(w http.ResponseWriter, r *http.Request) {
	var req textPluginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes+1024)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	result, err := runTextPlugin(r.Context(), req)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	jsonResponse(w, http.StatusOK, result)
}

func runTextPlugin(ctx context.Context, req textPluginRequest) (textPluginReply, error) {
	if !validPluginText(req.Text) {
		return textPluginReply{}, errors.New("the plugin requires UTF-8 text without NUL bytes and up to 16 MiB")
	}
	target, err := plugins.Locate(req.ID)
	if err != nil {
		return textPluginReply{}, err
	}
	tool := target.TextTool
	if tool == nil {
		return textPluginReply{}, errors.New("plugin does not declare a text tool")
	}
	if _, ok := tool.Options[req.Option]; !ok && (req.Option != "" || len(tool.Options) != 0) {
		return textPluginReply{}, errors.New("unsupported plugin option")
	}
	payload, err := json.Marshal(struct {
		Protocol string `json:"protocol"`
		Text     string `json:"text"`
		Option   string `json:"option,omitempty"`
	}{plugins.TextToolProtocol, req.Text, req.Option})
	if err != nil {
		return textPluginReply{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, target.Executable)
	command.Dir = filepath.Dir(target.Executable)
	command.Env = append(command.Environ(), "ASU_PLUGIN_CONFIG_DIR="+target.ConfigDir)
	configureToolProcess(command)
	command.Stdin = bytes.NewReader(payload)
	command.WaitDelay = time.Second
	output := conversionOutput{limit: 6*maxDocumentBytes + 1024}
	diagnostic := conversionOutput{limit: 8192}
	command.Stdout, command.Stderr = &output, &diagnostic
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return textPluginReply{}, fmt.Errorf("plugin did not finish: %w", ctx.Err())
		}
		if message := strings.TrimSpace(diagnostic.buffer.String()); message != "" {
			return textPluginReply{}, errors.New(message)
		}
		return textPluginReply{}, err
	}
	var reply textPluginReply
	if !utf8.Valid(output.buffer.Bytes()) || json.Unmarshal(output.buffer.Bytes(), &reply) != nil ||
		(reply.Text == nil) == (reply.Message == "") {
		return textPluginReply{}, errors.New("plugin must return a JSON object with text or an error message")
	}
	if reply.Message != "" {
		return textPluginReply{}, errors.New(reply.Message)
	}
	if !validPluginText(*reply.Text) {
		return textPluginReply{}, errors.New("invalid plugin output text")
	}
	return reply, nil
}

func validPluginText(text string) bool {
	return len(text) <= maxDocumentBytes && utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}
