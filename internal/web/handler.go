package web

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

const editorCSP = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: http: https:; " +
	"font-src 'self' data:; connect-src 'self'; frame-src 'self' http://*.asu-preview.localhost:*; " +
	"object-src 'none'; base-uri 'none'; frame-ancestors 'none'"

var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".ico":   "image/vnd.microsoft.icon",
	".png":   "image/png",
	".webp":  "image/webp",
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
}

type editorHandler struct {
	assets           fs.FS
	compressedAssets sync.Map
}

// NewHandler serves the editor from the public/ directory in assets.
func NewHandler(assets fs.FS) http.Handler {
	return &editorHandler{assets: assets}
}

func (h *editorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "languages.js" {
		h.serveLanguages(w, r)
		return
	}
	if releaseName, ok := strings.CutPrefix(name, "release/"); ok {
		h.serveRelease(w, r, releaseName)
		return
	}
	if r.URL.Path == "/" {
		name = "index.html"
	}
	file, err := h.assets.Open("public/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	// Embedded regular files are seekable. Directories are never served.
	content, ok := file.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)
		return
	}
	info, err := file.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}

	contentType := contentTypes[path.Ext(name)]
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	header := w.Header()
	header.Set("Content-Type", contentType)
	header.Set("X-Content-Type-Options", "nosniff")
	if name == "index.html" {
		header.Set("Content-Security-Policy", editorCSP)
	}
	if strings.HasPrefix(name, "archyne/assets/") {
		header.Add("Vary", "Origin")
		if r.Header.Get("Origin") == "null" {
			header.Set("Access-Control-Allow-Origin", "null")
		}
	}
	h.serveAsset(w, r, name, contentType, info.Size(), content)
}
