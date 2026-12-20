package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"asu-editor/internal/plugins/aitranslate"
)

func serveTranslation(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Text   string `json:"text"`
		Target string `json:"target"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes+1024))
	if decoder.Decode(&request) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		apiError(w, http.StatusBadRequest, errors.New("invalid translation request"))
		return
	}
	text, err := aitranslate.Translate(r.Context(), request.Text, request.Target, maxDocumentBytes)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			apiError(w, http.StatusGatewayTimeout, errors.New("translation timed out"))
			return
		}
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"text": text})
}
