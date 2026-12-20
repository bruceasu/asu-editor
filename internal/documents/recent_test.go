package documents

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecentFilesPersistPathAndLine(t *testing.T) {
	root := t.TempDir()
	api := &fileAPI{key: []byte("test key"), workspacePath: filepath.Join(root, ".config", "asu-editor", "workspaces.json")}
	first := filepath.Join(root, "one.md")
	second := filepath.Join(root, "two.md")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("one\ntwo"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	call := func(action, path string, line int) []recentEntry {
		t.Helper()
		files, err := api.recentAction(recentRequest{Action: action, Grant: api.sign(path), Line: line})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	call("visit", first, 0)
	call("visit", second, 0)
	call("position", first, 2)
	raw, err := os.ReadFile(api.recentPath())
	if err != nil || string(raw) != second+"\n"+first+":2\n" {
		t.Fatalf("unexpected recently file: %q (%v)", raw, err)
	}
	call("visit", first, 0)
	files := call("list", "", 0)
	if len(files) != 2 || files[0].Path != first || files[0].Line != 2 || files[0].Grant != api.sign(first) {
		t.Fatalf("unexpected ordering or file location: %+v", files)
	}
	next := filepath.Join(root, "renamed.md")
	if err := api.renameWithWorkspaces(first, next); err != nil {
		t.Fatal(err)
	}
	files = call("list", "", 0)
	if files[0].Path != next || files[0].Line != 2 {
		t.Fatalf("rename lost the recent location: %+v", files)
	}
}
