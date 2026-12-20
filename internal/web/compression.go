package web

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var archyneAssetHash = regexp.MustCompile(`-[A-Za-z0-9_-]{8}\.[A-Za-z0-9]+$`)

type compressedAsset struct {
	once sync.Once
	data []byte
}

func acceptsGzip(values []string) bool {
	var wildcard bool
	for _, value := range values {
		for _, offer := range strings.Split(value, ",") {
			coding, params, _ := strings.Cut(offer, ";")
			coding = strings.ToLower(strings.TrimSpace(coding))
			if coding != "gzip" && coding != "*" {
				continue
			}
			quality := 1.0
			for _, param := range strings.Split(params, ";") {
				key, value, _ := strings.Cut(param, "=")
				if strings.EqualFold(strings.TrimSpace(key), "q") {
					quality, _ = strconv.ParseFloat(strings.TrimSpace(value), 64)
				}
			}
			if coding == "gzip" {
				return quality > 0 && quality <= 1
			}
			wildcard = quality > 0 && quality <= 1
		}
	}
	return wildcard
}

func (h *editorHandler) gzipAsset(name string, size int64, content io.ReadSeeker) []byte {
	value, _ := h.compressedAssets.LoadOrStore(name, &compressedAsset{})
	asset := value.(*compressedAsset)
	asset.once.Do(func() {
		var buffer bytes.Buffer
		writer, _ := gzip.NewWriterLevel(&buffer, gzip.BestSpeed)
		_, copyErr := io.Copy(writer, content)
		if err := errors.Join(copyErr, writer.Close()); err == nil && int64(buffer.Len()) < size {
			asset.data = buffer.Bytes()
		}
		content.Seek(0, io.SeekStart)
	})
	return asset.data
}

func (h *editorHandler) serveAsset(w http.ResponseWriter, r *http.Request, name, contentType string, size int64, content io.ReadSeeker) {
	// The locally patched Archyne entry retains its upstream filename for
	// the lazy modules that import it, so its hash no longer names its content.
	if strings.HasPrefix(name, "archyne/assets/") && name != "archyne/assets/index-Bqp-Y73L.js" && archyneAssetHash.MatchString(name) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	text := strings.HasPrefix(contentType, "text/") || contentType == "application/json" || contentType == "image/svg+xml"
	if text && size >= 1024 {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Header.Get("Range") == "" && acceptsGzip(r.Header.Values("Accept-Encoding")) {
			if encoded := h.gzipAsset(name, size, content); encoded != nil {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Content-Length", strconv.Itoa(len(encoded)))
				content = bytes.NewReader(encoded)
			}
		}
	}
	http.ServeContent(w, r, name, time.Time{}, content)
}
