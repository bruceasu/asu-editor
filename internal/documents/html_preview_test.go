package documents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTMLPreviewUsesDraftAndServesScopedAssets(t *testing.T) {
	root := t.TempDir()
	site := filepath.Join(root, "site")
	if err := os.MkdirAll(filepath.Join(site, "css"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(site, "index.html")
	for name, body := range map[string]string{
		path:                                   "Saved HTML",
		filepath.Join(site, "css", "site.css"): "body { color: red }",
		filepath.Join(root, "outside.css"):     "Outside the preview folder",
	} {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	api := &fileAPI{host: "127.0.0.1:4173", key: []byte("test key"), fallback: http.NotFoundHandler()}
	conn := "http://" + api.host
	body, err := json.Marshal(map[string]string{"html": "<h1>Unsaved preview</h1>", "grant": api.sign(path)})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, conn+"/api/html-preview", strings.NewReader(string(body)))
	request.Header.Set("X-ASU-Request", "1")
	request.Header.Set("Origin", conn)
	response := httptest.NewRecorder()
	api.serve(response, request)
	var result struct{ URL string }
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("could not start a preview: %d %s", response.Code, response.Body.String())
	}
	address, err := url.Parse(result.URL)
	if err != nil || !strings.HasSuffix(address.Hostname(), htmlPreviewHostSuffix) || address.Host == api.host {
		t.Fatalf("unexpected preview address %q", result.URL)
	}
	get := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		uri := *address
		uri.Path = path
		w := httptest.NewRecorder()
		api.serve(w, httptest.NewRequest(method, uri.String(), nil))
		return w
	}
	page := get(http.MethodGet, "/index.html")
	if page.Code != 200 || page.Body.String() != "<h1>Unsaved preview</h1>" ||
		!strings.Contains(page.Header().Get("Content-Security-Policy"), "default-src 'none'") ||
		!strings.Contains(page.Header().Get("Content-Security-Policy"), "form-action 'none'") {
		t.Fatalf("unexpected HTML preview: %d %v %s", page.Code, page.Header(), page.Body.String())
	}
	css := get(http.MethodGet, "/css/site.css")
	if css.Code != 200 || css.Header().Get("Content-Type") != "text/css; charset=utf-8" {
		t.Fatalf("unexpected linked stylesheet: %d %v", css.Code, css.Header())
	}
	for _, target := range []string{"/../outside.css", "/css/../../outside.css", "/api/features"} {
		if got := get(http.MethodGet, target); got.Code != http.StatusNotFound {
			t.Errorf("outside resource %s: %d", target, got.Code)
		}
	}
	if got := get(http.MethodPost, "/index.html"); got.Code != http.StatusMethodNotAllowed {
		t.Errorf("preview accepted a POST: %d", got.Code)
	}
}
