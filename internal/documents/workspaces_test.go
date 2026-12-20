package documents

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWorkspaceFileLifecycle(t *testing.T) {
	root := t.TempDir()
	api := &fileAPI{key: []byte("test key"), workspacePath: filepath.Join(root, ".config", "asu-editor", "workspaces.json")}
	folder := filepath.Join(root, "project")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, "notes.md")
	if err := os.WriteFile(file, []byte("# Notes"), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(req workspaceRequest) workspaceResponse {
		t.Helper()
		result, err := api.workspaceAction(req)
		if err != nil {
			t.Fatalf("%s: %v", req.Action, err)
		}
		return result
	}
	opened, err := api.workspaceActionWithSelection(workspaceRequest{Action: "openFolder"}, []string{folder})
	if err != nil || len(opened.Workspaces) != 2 || opened.Workspaces[0].ID != defaultWorkspaceID ||
		opened.Workspaces[1].Name != "project" || opened.Workspaces[1].Paths[0] != folder {
		t.Fatalf("folder was not turned into a workspace: %+v %v", opened, err)
	}
	first := opened.Selected
	second := call(workspaceRequest{Action: "create", Name: "Second"}).Selected

	doc := call(workspaceRequest{Action: "open", Workspace: first, Path: file}).Document
	if doc.Markdown != "# Notes" || doc.Grant == "" {
		t.Fatalf("unexpected open result: %+v", doc)
	}
	call(workspaceRequest{Action: "copy", Workspace: first, Destination: second, Path: file})
	result := call(workspaceRequest{Action: "rename", Workspace: first, Path: file, Name: "shared.md", Grants: []string{doc.Grant}})
	shared := filepath.Join(folder, "shared.md")
	if result.Workspaces[findWorkspace(result.Workspaces, second)].Paths[0] != shared || result.Changes[doc.Grant].Grant != api.sign(shared) {
		t.Fatalf("rename did not update both workspace references and grants: %+v", result)
	}
	call(workspaceRequest{Action: "move", Workspace: first, Destination: second, Path: shared})
	if children := call(workspaceRequest{Action: "entries", Workspace: first, Path: folder}).Entries; len(children) != 0 {
		t.Fatalf("moved item still visible under source folder: %+v", children)
	}
	if _, err := os.Stat(shared); err != nil {
		t.Fatal("moving membership must leave the file on disk", err)
	}
	if _, err := api.workspaceAction(workspaceRequest{Action: "open", Workspace: first, Path: shared}); err == nil {
		t.Fatal("excluded item is still accessible through its original workspace")
	}
	if _, err := api.workspaceAction(workspaceRequest{Action: "open", Workspace: first, Path: api.workspacePath}); err == nil {
		t.Fatal("workspace may not open unlisted config file")
	}
	call(workspaceRequest{Action: "newFolder", Workspace: first, Path: folder, Name: "drafts"})
	drafts := filepath.Join(folder, "drafts")
	newDoc := call(workspaceRequest{Action: "newFile", Workspace: first, Path: drafts, Name: "start.md"}).Document
	if newDoc.Name != "start.md" || newDoc.Grant == "" {
		t.Fatalf("new file was not opened: %+v", newDoc)
	}
	call(workspaceRequest{Action: "copy", Workspace: first, Destination: second, Path: drafts})
	call(workspaceRequest{Action: "rename", Workspace: first, Path: drafts, Name: "archive"})
	archive := filepath.Join(folder, "archive")
	result = call(workspaceRequest{Action: "delete", Workspace: second, Path: archive})
	if paths := result.Workspaces[findWorkspace(result.Workspaces, second)].Paths; len(paths) != 1 {
		t.Fatalf("unexpected paths after recursive deletion: %+v", paths)
	}
	if _, err := os.Stat(archive); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("folder still exists: %v", err)
	}
	call(workspaceRequest{Action: "deleteWorkspace", Workspace: second})
	if raw, err := os.ReadFile(shared); err != nil || string(raw) != "# Notes" {
		t.Fatalf("deleting a workspace changed the underlying file: %q %v", raw, err)
	}
	settingsBytes, err := os.ReadFile(api.workspacePath)
	if err != nil || !json.Valid(settingsBytes) || len(call(workspaceRequest{Action: "list"}).Workspaces) != 2 {
		t.Fatalf("invalid persisted workspace settings: %v", err)
	}
}

func TestUnfiledDocumentsUseDefaultWorkspace(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, ".config", "asu-editor", "workspaces.json")
	api := &fileAPI{key: []byte("test key"), workspacePath: config}
	folder := filepath.Join(root, "project")
	for _, dir := range []string{folder, filepath.Dir(config)} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	const customID = "legacy-project"
	legacy := workspaceSettings{Workspaces: []workspace{{ID: customID, Name: "Project", Paths: []string{folder}}}}
	if err := api.saveWorkspaces(legacy); err != nil {
		t.Fatal(err)
	}
	customFile := filepath.Join(folder, "project.md")
	looseFile := filepath.Join(root, "loose.md")
	recentFile := filepath.Join(root, "recent.md")
	for _, path := range []string{customFile, looseFile, recentFile} {
		if err := os.WriteFile(path, []byte("# Notes"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	call := func(req workspaceRequest) workspaceResponse {
		t.Helper()
		result, err := api.workspaceAction(req)
		if err != nil {
			t.Fatalf("%s: %v", req.Action, err)
		}
		return result
	}
	entries := func() []workspaceEntry {
		return call(workspaceRequest{Action: "entries", Workspace: defaultWorkspaceID}).Entries
	}
	if ws := call(workspaceRequest{Action: "list"}).Workspaces; len(ws) != 2 || ws[0].ID != defaultWorkspaceID || ws[1].ID != customID {
		t.Fatalf("unexpected workspaces after loading legacy settings: %+v", ws)
	}
	if result, err := api.openLaunchPath(customFile); err != nil || result.Document.WorkspaceChanged {
		t.Fatalf("file under a workspace folder was reassigned: %+v %v", result, err)
	}
	if result, err := api.openLaunchPath(looseFile); err != nil || !result.Document.WorkspaceChanged {
		t.Fatalf("unfiled launch document was not assigned: %+v %v", result, err)
	}
	if result, err := api.openLaunchPath(looseFile); err != nil || result.Document.WorkspaceChanged {
		t.Fatalf("reopening created a duplicate assignment: %+v %v", result, err)
	}
	if result, err := api.files(fileRequest{Action: "openRecent", Grant: api.sign(recentFile), Encoding: "auto"}); err != nil || !result.(documentFile).WorkspaceChanged {
		t.Fatalf("recent document was not assigned: %+v %v", result, err)
	}
	call(workspaceRequest{Action: "move", Workspace: defaultWorkspaceID, Destination: customID, Path: looseFile})
	if result, err := api.openLaunchPath(looseFile); err != nil || result.Document.WorkspaceChanged {
		t.Fatalf("moved document was reassigned: %+v %v", result, err)
	}
	call(workspaceRequest{Action: "remove", Workspace: defaultWorkspaceID, Path: recentFile})
	if got := entries(); len(got) != 0 {
		t.Fatalf("unexpected default entries: %+v", got)
	}
	if _, err := os.Stat(recentFile); err != nil {
		t.Fatalf("removing a workspace reference affected the file: %v", err)
	}
	if _, err := api.files(fileRequest{Action: "reopen", Grant: api.sign(recentFile), Encoding: "auto"}); err != nil || len(entries()) != 0 {
		t.Fatalf("reloading reassigned a removed reference: %v", err)
	}
	for _, action := range []string{"renameWorkspace", "deleteWorkspace"} {
		if _, err := api.workspaceAction(workspaceRequest{Action: action, Workspace: defaultWorkspaceID, Name: "Other"}); err == nil {
			t.Fatalf("default workspace allowed %s", action)
		}
	}
}

func TestWorkspaceCloseRemovesOnlyClosedDefaultFileReferences(t *testing.T) {
	root := t.TempDir()
	api := &fileAPI{key: []byte("test key"), workspacePath: filepath.Join(root, "workspaces.json")}
	folder := filepath.Join(root, "folder")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	closed := filepath.Join(folder, "closed.md")
	open := filepath.Join(root, "open.md")
	missing := filepath.Join(root, "moved-externally.md")
	for _, path := range []string{closed, open} {
		if err := os.WriteFile(path, []byte("# Notes"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	settings := workspaceSettings{Workspaces: []workspace{
		{ID: defaultWorkspaceID, Name: "Default Workspace", Paths: []string{folder, closed, open, missing}},
		{ID: "project", Name: "Project", Paths: []string{closed}},
	}}
	if err := api.saveWorkspaces(settings); err != nil {
		t.Fatal(err)
	}
	request := workspaceRequest{
		Action:     "closeFiles",
		Grants:     []string{api.sign(closed), api.sign(open), api.sign(missing), "invalid"},
		OpenGrants: []string{api.sign(open), "expired"},
	}
	response, err := api.workspaceAction(request)
	if err != nil || !response.WorkspaceChanged {
		t.Fatalf("close files: %+v, %v", response, err)
	}
	saved, err := api.loadWorkspaces()
	if err != nil {
		t.Fatal(err)
	}
	temporary := saved.Workspaces[0]
	if !slices.Equal(temporary.Paths, []string{folder, open}) || len(temporary.Excluded) != 0 ||
		!slices.Equal(saved.Workspaces[1].Paths, []string{closed}) {
		t.Fatalf("closing changed other workspace entries: %+v", saved)
	}
	if raw, err := os.ReadFile(closed); err != nil || string(raw) != "# Notes" {
		t.Fatalf("closing changed the file on disk: %q, %v", raw, err)
	}
	if result, err := api.workspaceAction(request); err != nil || result.WorkspaceChanged {
		t.Fatalf("repeating close should be a no-op: %+v, %v", result, err)
	}
}
