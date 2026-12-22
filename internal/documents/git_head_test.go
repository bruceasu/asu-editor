package documents

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"asu-editor/internal/textencoding"
)

func TestMain(m *testing.M) {
	if os.Getenv("ASU_TEST_EXTERNAL_PLUGIN") == "1" && len(os.Args) == 1 {
		os.Exit(runTestExternalPlugin())
	}
	if len(os.Args) == 2 && os.Args[1] == "--plugin-worker" {
		if ServePluginWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestGitHeadComparison(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is unavailable")
	}
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(git, args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	path := filepath.Join(root, "sub dir", "筆記.md")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "committed\n")
	run("add", ".")
	run("-c", "user.name=ASU Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "Baseline")
	write(path, "staged\n")
	run("add", ".")
	write(path, "working copy\n")
	untracked := filepath.Join(root, "new.md")
	write(untracked, "not committed\n")

	api := &fileAPI{key: []byte("test grant key")}
	request := func(grant string) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(nativeToolRequest{Action: "git-head", Grant: grant})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		api.serveNativeTextTool(response, httptest.NewRequest(http.MethodPost, "/api/text-tools", bytes.NewReader(body)))
		return response
	}
	got := request(api.sign(path))
	var doc textencoding.Decoded
	if err := json.Unmarshal(got.Body.Bytes(), &doc); err != nil || got.Code != http.StatusOK || doc.Markdown != "committed\n" {
		t.Fatalf("Git HEAD: %d %s (%v)", got.Code, got.Body, err)
	}
	for grant, message := range map[string]string{
		api.sign(untracked):  "This file has no version in Git HEAD",
		api.sign(path) + "x": "file permission expired",
	} {
		response := request(grant)
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), message) {
			t.Errorf("expected %q: %d %s", message, response.Code, response.Body)
		}
	}
}
