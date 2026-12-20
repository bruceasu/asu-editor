package documents

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDraftCachePreservesTextAndEncoding(t *testing.T) {
	api := &fileAPI{workspacePath: filepath.Join(t.TempDir(), "asu-editor", "workspaces.json")}
	first := cachedDraft{ID: "00000000-0000-4000-8000-000000000001", Name: "run.cmd", Markdown: "echo 好\necho end\n", LineEnding: "\n"}
	second := cachedDraft{ID: "00000000-0000-4000-8000-000000000002", Name: "notes.txt", Markdown: "微軟", Encoding: "windows-1252", LineEnding: "\n"}
	snapshot, err := api.writeDraftSnapshot("", draftSnapshot{Active: first.ID, Drafts: []cachedDraft{first, second}})
	if err != nil {
		t.Fatal(err)
	}
	read := func(draft cachedDraft) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(api.cacheDir(), snapshot.Version, draft.ID+".md"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got := read(first); got != "echo 好\r\necho end\r\n" {
		t.Fatalf("unexpected batch draft bytes: %q", got)
	}
	if got := read(second); got != second.Markdown {
		t.Fatalf("unrepresentable characters were lost: %q", got)
	}
	manifest, err := api.readDraftManifest()
	if err != nil {
		t.Fatal(err)
	}
	if err := api.readDraftContents(&manifest); err != nil || manifest.Drafts[0].Markdown != first.Markdown || manifest.Drafts[1].Encoding != second.Encoding {
		t.Fatalf("restored drafts have incorrect content or preferences: %+v (%v)", manifest, err)
	}
	if _, err := api.writeDraftSnapshot(snapshot.Version, draftSnapshot{}); !errors.Is(err, errDraftsConflict) {
		t.Fatalf("expected a draft revision conflict, got %v", err)
	}
	if _, err := api.writeDraftSnapshot(snapshot.Version, draftSnapshot{Version: snapshot.Version}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(api.cacheDir(), snapshot.Version)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("removed drafts left a cache generation: %v", err)
	}
}

func TestSaveEnforcesRequiredLineEndings(t *testing.T) {
	api := &fileAPI{key: []byte("test key")}
	for _, example := range []struct{ filename, ending string }{{"build.CMD", "\r\n"}, {"run.bat", "\r\n"}, {"run.sh", "\n"}} {
		path := filepath.Join(t.TempDir(), example.filename)
		original := []byte("original")
		if err := os.WriteFile(path, original, 0600); err != nil {
			t.Fatal(err)
		}
		result, err := api.files(fileRequest{Action: "save", Grant: api.sign(path), Revision: revision(original), Encoding: "utf-8", Markdown: "one\r\ntwo\rthree\n"})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		want := "one" + example.ending + "two" + example.ending + "three" + example.ending
		if err != nil || string(data) != want || result.(documentFile).LineEnding != example.ending {
			t.Fatalf("%s: unexpected line endings %q (%v)", example.filename, data, err)
		}
	}
}
