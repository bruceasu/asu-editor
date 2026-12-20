package web

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"asu-editor"
)

func TestBundledLanguageCatalog(t *testing.T) {
	handler := NewHandler(asueditor.Assets())
	t.Setenv("ASU_LANGUAGES_DIR", t.TempDir())
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/languages.js", nil))
	payload, ok := strings.CutPrefix(strings.TrimSpace(w.Body.String()), "window.asuLanguageSettings = ")
	var settings languageSettings
	if !ok || w.Code != http.StatusOK || json.Unmarshal([]byte(strings.TrimSuffix(payload, ";")), &settings) != nil {
		t.Fatalf("invalid language catalog response: %d", w.Code)
	}
	if settings.SystemLanguage != systemLanguage() {
		t.Errorf("unexpected system language %q", settings.SystemLanguage)
	}
	for _, id := range []string{"zh_CN", "zh_TW", "zh_HK", "ja", "en"} {
		locale := settings.Catalog[id]
		if locale.Name == "" || locale.Messages["退出"] == "" || locale.Cherry["shortcutStatic1"] == "" {
			t.Errorf("incomplete language in catalog: %s", id)
		}
	}
}

func TestReadCompressedLanguagePacks(t *testing.T) {
	var pack bytes.Buffer
	writer := gzip.NewWriter(&pack)
	if _, err := io.WriteString(writer, "name = 'Packed language'\n[messages]\n'退出' = 'Exit'\n"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	broken := bytes.Clone(pack.Bytes())
	broken[len(broken)-1] ^= 1
	files := fstest.MapFS{
		"langs/de.toml.gz": {Data: pack.Bytes()},
		"langs/fr.toml.gz": {Data: pack.Bytes()},
		"langs/fr.toml":    {Data: []byte("name = 'Editable language'\n")},
		"langs/it.toml.gz": {Data: broken},
		"langs/en.toml.gz": {Data: broken},
	}
	catalog := map[string]languageFile{
		"it": {Name: "Bundled Italian"},
		"en": {Name: "Bundled English"},
	}
	readLanguages(files, "langs", catalog)
	if catalog["de"].Messages["退出"] != "Exit" || catalog["fr"].Name != "Editable language" {
		t.Fatalf("unexpected language catalog: %+v", catalog)
	}
	if _, ok := catalog["it"]; ok {
		t.Fatal("loaded a gzip language file with an invalid checksum")
	}
	if catalog["en"].Name != "Bundled English" {
		t.Fatal("invalid English override removed the built-in fallback")
	}
}

func TestReleaseDocumentsServeOnlyPublicReleaseFiles(t *testing.T) {
	handler := NewHandler(asueditor.Assets())
	for _, name := range []string{"docs/usage.md", "docs/ChangeLog", "docs/Change", "COPYRIGHT.md", "config.example.toml", "licenses/archyne.NOTICE"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/release/"+name, nil))
		asset := name
		if name == "docs/Change" {
			asset = "docs/ChangeLog"
		}
		expected, err := asueditor.Assets().ReadFile(asset)
		if err != nil || w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), expected) ||
			w.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("release file %s was not served verbatim as text: %v", name, err)
		}
	}
	for _, name := range []string{"config.toml", "docs/design.md", "public/index.html", "licenses/../public/index.html", "licenses/"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/release/"+name, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("expected %s to be unavailable, got %d", name, w.Code)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/release/build.json", nil))
	var build map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &build); err != nil || build["version"] == "" || build["platform"] == "" {
		t.Fatalf("invalid build metadata: %v", err)
	}
}

func TestAssetCompressionPreservesContentAndRanges(t *testing.T) {
	const pathname = "/ui/vendor/cherry-0.11.15/cherry-markdown.core.js"
	assets := asueditor.Assets()
	handler := NewHandler(assets)
	plain, err := assets.ReadFile("public" + pathname)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, pathname, nil)
	r.Header.Set("Accept-Encoding", "gzip, br")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Header().Get("Content-Encoding") != "gzip" || w.Body.Len() >= len(plain) {
		t.Fatalf("expected a smaller gzip response, got %d (%d bytes)", w.Code, w.Body.Len())
	}
	reader, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	decoded, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(decoded, plain) {
		t.Fatalf("gzip changed the asset: %v", err)
	}
	head := httptest.NewRecorder()
	handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, pathname, nil))
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatal("HEAD unexpectedly returned a body")
	}
	rangeRequest := httptest.NewRequest(http.MethodGet, pathname, nil)
	rangeRequest.Header.Set("Accept-Encoding", "gzip")
	rangeRequest.Header.Set("Range", "bytes=0-15")
	ranged := httptest.NewRecorder()
	handler.ServeHTTP(ranged, rangeRequest)
	if ranged.Code != http.StatusPartialContent || ranged.Header().Get("Content-Encoding") != "" || !bytes.Equal(ranged.Body.Bytes(), plain[:16]) {
		t.Fatal("byte ranges no longer return the original asset bytes")
	}
}

func TestArchyneCacheAndOriginAreIndependentOfGzip(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/archyne/assets/index-gGStePZK.css", nil)
	r.Header.Set("Origin", "null")
	r.Header.Set("Accept-Encoding", "*;q=1, gzip;q=0")
	w := httptest.NewRecorder()
	NewHandler(asueditor.Assets()).ServeHTTP(w, r)
	vary := strings.Join(w.Header().Values("Vary"), ", ")
	if w.Header().Get("Content-Encoding") != "" || !strings.Contains(vary, "Origin") || !strings.Contains(vary, "Accept-Encoding") {
		t.Fatalf("wrong negotiated headers: %v", w.Header())
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "null" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("wrong CORS or cache policy: %v", w.Header())
	}
}
