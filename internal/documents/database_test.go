package documents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDatabaseProfilesKeepAddressesOnServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	data := `[database.connections.test]
kind = "mongo"
database = "sandbox"
label = "Local Mongo"
address_env = "ASU_TEST_MONGO_URI"
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASU_TEST_MONGO_URI", "mongodb://test:test@localhost:27017")
	api := &fileAPI{host: "127.0.0.1:4173", userConfigPath: path}
	conn, err := api.profileConnection("test")
	if err != nil || conn.Database != "sandbox" || conn.Kind != "mongo" || !strings.Contains(conn.Address, "test:test") {
		t.Fatalf("profile connection = %+v, %v", conn, err)
	}
	r := httptest.NewRequest(http.MethodGet, "http://"+api.host+"/api/database", nil)
	w := httptest.NewRecorder()
	api.serve(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("request missing the editor header = %d", w.Code)
	}
	r.Header.Set("X-ASU-Request", "1")
	w = httptest.NewRecorder()
	api.serve(w, r)
	var list []map[string]string
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &list) != nil ||
		len(list) != 1 || len(list[0]) != 3 || list[0]["id"] != "test" || list[0]["kind"] != "mongo" || list[0]["label"] != "Local Mongo" {
		t.Fatalf("unexpected profile listing: %d %s", w.Code, w.Body)
	}
}

func TestDatabaseExportDoesNotClobberExistingFiles(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "query.csv")
	stamp := time.Date(2026, 12, 22, 10, 11, 12, 0, time.Local)
	for i, want := range []string{"query.csv", "query_20261222101112.csv", "query_20261222101112_2.csv"} {
		got, err := writeDatabaseOutput(path, []byte{byte('a' + i)}, stamp)
		if err != nil || filepath.Base(got) != want {
			t.Fatalf("output = %q, %v; want %s", got, err, want)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "a" {
		t.Fatalf("original output was replaced: %q, %v", raw, err)
	}
}
