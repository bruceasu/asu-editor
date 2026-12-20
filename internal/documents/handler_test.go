package documents

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"asu-editor/internal/textencoding"
)

func TestFileGrantSaveAndRename(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		t.Skip("native file platform")
	}
	api := &fileAPI{key: bytes.Repeat([]byte{3}, 32)}
	dir := t.TempDir()
	source := filepath.Join(dir, "original.md")
	raw, _ := textencoding.Encode("# 繁體\r\n", "big5")
	if err := os.WriteFile(source, raw, 0600); err != nil {
		t.Fatal(err)
	}
	initial, err := api.open(source, "big5")
	if err != nil || initial.Markdown != "# 繁體\r\n" {
		t.Fatalf("open: %#v %v", initial, err)
	}
	if _, err := api.resolve(initial.Grant + "x"); err == nil {
		t.Fatal("tampered grant was accepted")
	}
	if _, err := api.files(fileRequest{Action: "save", Grant: initial.Grant, Revision: "old", Encoding: "utf-8", Markdown: "stale"}); !errors.Is(err, errFileChanged) {
		t.Fatalf("stale save: %v", err)
	}
	written, err := api.files(fileRequest{Action: "save", Grant: initial.Grant, Revision: initial.Revision, Encoding: "utf-16le-bom", Markdown: "# 完成\r\n"})
	if err != nil {
		t.Fatal(err)
	}
	saved := written.(documentFile)
	want, _ := textencoding.Encode("# 完成\r\n", "utf-16le-bom")
	if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("on-disk bytes %x, %v", got, err)
	}
	other := filepath.Join(dir, "existing.md")
	if err := os.WriteFile(other, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := api.files(fileRequest{Action: "rename", Name: "existing.md", Grant: saved.Grant, Revision: saved.Revision}); err == nil {
		t.Fatal("rename replaced an existing file")
	}
	result, err := api.files(fileRequest{Action: "rename", Name: "renamed.md", Grant: saved.Grant, Revision: saved.Revision})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old path still exists: %v", err)
	}
	reopened, err := api.files(fileRequest{Action: "reopen", Grant: result.(documentFile).Grant, Encoding: "auto"})
	if err != nil || reopened.(documentFile).Markdown != "# 完成\r\n" {
		t.Fatalf("reopen: %#v %v", reopened, err)
	}
}

func TestFileAPIOriginChecks(t *testing.T) {
	api := &fileAPI{host: "127.0.0.1:4173", key: bytes.Repeat([]byte{4}, 32)}
	for _, tc := range []struct {
		host, origin, header string
		want                 int
	}{
		{"127.0.0.1:4173", "http://127.0.0.1:4173", "1", http.StatusOK},
		{"127.0.0.1:4173", "null", "1", http.StatusForbidden},
		{"spoof.test", "http://127.0.0.1:4173", "1", http.StatusForbidden},
		{"127.0.0.1:4173", "https://spoof.test", "1", http.StatusForbidden},
		{"127.0.0.1:4173", "http://127.0.0.1:4173", "", http.StatusForbidden},
	} {
		r := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/api/decode?encoding=auto", strings.NewReader("test"))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-ASU-Request", tc.header)
		w := httptest.NewRecorder()
		api.serve(w, r)
		if w.Code != tc.want {
			t.Errorf("origin %q host %q: got %d, want %d", tc.origin, tc.host, w.Code, tc.want)
		}
	}
}
