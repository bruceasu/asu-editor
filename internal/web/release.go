package web

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// releaseVersion can be set by the packaging scripts using go build -ldflags.
var releaseVersion string

func buildVersion() string {
	if releaseVersion != "" {
		return releaseVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "development"
}

func (h *editorHandler) serveRelease(w http.ResponseWriter, r *http.Request, name string) {
	if name == "docs/Change" {
		name = "docs/ChangeLog"
	}
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if name == "build.json" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"version": buildVersion(), "platform": runtime.GOOS + "/" + runtime.GOARCH,
			})
		}
		return
	}
	switch name {
	case "config.example.toml", "COPYRIGHT.md", "docs/usage.md", "docs/ChangeLog":
	default:
		if !strings.HasPrefix(name, "licenses/") {
			http.NotFound(w, r)
			return
		}
	}
	file, err := h.assets.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	content, ok := file.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.ServeContent(w, r, name, time.Time{}, content)
}
