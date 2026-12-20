package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"asu-editor/internal/llm"
	"asu-editor/internal/plugins/aiwrite"
)

func serveWritingBudget(w http.ResponseWriter) {
	cfg, err := llm.LoadConfig()
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	limits, err := cfg.WritingBudget()
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	jsonResponse(w, http.StatusOK, limits)
}

func serveWriting(w http.ResponseWriter, r *http.Request) {
	var request aiwrite.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	if decoder.Decode(&request) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		apiError(w, http.StatusBadRequest, errors.New("invalid writing request"))
		return
	}
	controller := http.NewResponseController(w)
	encoder := json.NewEncoder(w)
	started := false
	send := func(event any) error {
		if !started {
			w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
			started = true
		}
		if err := encoder.Encode(event); err != nil {
			return err
		}
		return controller.Flush()
	}
	result, err := aiwrite.Generate(r.Context(), request, func(part string) error {
		return send(map[string]string{"type": "delta", "text": part})
	})
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		status := http.StatusUnprocessableEntity
		if errors.Is(err, context.DeadlineExceeded) {
			err = errors.New("AI 寫作逾時。")
			status = http.StatusGatewayTimeout
		}
		if !started {
			apiError(w, status, err)
			return
		}
		_ = send(map[string]string{"type": "error", "message": err.Error()})
		return
	}
	_ = send(struct {
		Type string `json:"type"`
		aiwrite.Result
	}{Type: "done", Result: result})
}
