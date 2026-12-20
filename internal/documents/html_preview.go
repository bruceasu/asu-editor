package documents

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/safeopen"
)

const (
	htmlPreviewHostSuffix = ".asu-preview.localhost"
	maxHTMLPreviews       = 8
	htmlPreviewLifetime   = 30 * time.Minute
)

type htmlPreview struct {
	html       string
	name       string
	root       string
	lastAccess time.Time
}

type htmlPreviewSessions struct {
	mu       sync.Mutex
	sessions map[string]htmlPreview
}

func (previews *htmlPreviewSessions) add(id string, preview htmlPreview) {
	previews.mu.Lock()
	defer previews.mu.Unlock()
	if previews.sessions == nil {
		previews.sessions = make(map[string]htmlPreview)
	}
	var oldest string
	for key, item := range previews.sessions {
		if preview.lastAccess.Sub(item.lastAccess) >= htmlPreviewLifetime {
			delete(previews.sessions, key)
		} else if oldest == "" || item.lastAccess.Before(previews.sessions[oldest].lastAccess) {
			oldest = key
		}
	}
	if len(previews.sessions) >= maxHTMLPreviews {
		delete(previews.sessions, oldest)
	}
	previews.sessions[id] = preview
}

func (previews *htmlPreviewSessions) get(id string) (htmlPreview, bool) {
	previews.mu.Lock()
	defer previews.mu.Unlock()
	preview, ok := previews.sessions[id]
	if !ok {
		return htmlPreview{}, false
	}
	now := time.Now()
	if now.Sub(preview.lastAccess) >= htmlPreviewLifetime {
		delete(previews.sessions, id)
		return htmlPreview{}, false
	}
	preview.lastAccess = now
	previews.sessions[id] = preview
	return preview, true
}

func (api *fileAPI) createHTMLPreview(w http.ResponseWriter, r *http.Request) {
	var input struct {
		HTML  string `json:"html"`
		Grant string `json:"grant"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes+1024)).Decode(&input); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if len(input.HTML) > maxDocumentBytes {
		apiError(w, http.StatusRequestEntityTooLarge, errors.New("HTML preview is too large"))
		return
	}
	_, port, err := net.SplitHostPort(api.host)
	if err != nil {
		apiError(w, http.StatusInternalServerError, errors.New("HTML preview is unavailable"))
		return
	}
	preview := htmlPreview{html: input.HTML, name: "index.html", lastAccess: time.Now()}
	if input.Grant != "" {
		if len(api.key) == 0 {
			apiError(w, http.StatusServiceUnavailable, errors.New("local file grants are unavailable"))
			return
		}
		file, err := api.resolve(input.Grant)
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
		ext := strings.ToLower(filepath.Ext(file))
		if ext == ".html" || ext == ".htm" {
			preview.name, preview.root = filepath.Base(file), filepath.Dir(file)
		}
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		apiError(w, http.StatusInternalServerError, errors.New("could not create an HTML preview"))
		return
	}
	id := hex.EncodeToString(nonce[:])
	api.htmlPreviews.add(id, preview)
	address := url.URL{Scheme: "http", Host: net.JoinHostPort(id+htmlPreviewHostSuffix, port), Path: "/" + preview.name}
	jsonResponse(w, http.StatusOK, map[string]string{"url": address.String()})
}

var htmlPreviewTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".avif":  "image/avif",
	".ico":   "image/x-icon",
	".bmp":   "image/bmp",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
}

func (api *fileAPI) serveHTMLPreview(w http.ResponseWriter, r *http.Request) bool {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || !strings.HasSuffix(host, htmlPreviewHostSuffix) {
		return false
	}
	_, expectedPort, _ := net.SplitHostPort(api.host)
	if port != expectedPort {
		http.NotFound(w, r)
		return true
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	id := strings.TrimSuffix(host, htmlPreviewHostSuffix)
	preview, ok := api.htmlPreviews.get(id)
	if !ok {
		http.NotFound(w, r)
		return true
	}
	headers := w.Header()
	headers.Set("Cache-Control", "no-store")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Referrer-Policy", "no-referrer")
	headers.Set("Content-Security-Policy", "default-src 'none'; style-src 'self' 'unsafe-inline' http: https:; "+
		"img-src 'self' http: https: data: blob:; font-src 'self' http: https: data:; "+
		"base-uri 'self'; form-action 'none'; sandbox allow-same-origin; frame-ancestors http://"+api.host)
	if r.URL.Path == "/" || r.URL.Path == "/"+preview.name {
		headers.Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, preview.name, time.Time{}, strings.NewReader(preview.html))
		return true
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	contentType := htmlPreviewTypes[strings.ToLower(filepath.Ext(name))]
	if preview.root == "" || contentType == "" || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
		http.NotFound(w, r)
		return true
	}
	file, err := safeopen.OpenBeneath(preview.root, filepath.FromSlash(name))
	if err != nil {
		http.NotFound(w, r)
		return true
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return true
	}
	headers.Set("Content-Type", contentType)
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	return true
}
