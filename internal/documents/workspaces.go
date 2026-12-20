package documents

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const defaultWorkspaceID = "default"

type workspace struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Paths    []string `json:"paths"`
	Excluded []string `json:"excluded,omitempty"`
}

type workspaceSettings struct {
	Workspaces []workspace `json:"workspaces"`
}

type workspaceRequest struct {
	Action      string   `json:"action"`
	Workspace   string   `json:"workspace"`
	Destination string   `json:"destination"`
	Path        string   `json:"path"`
	Name        string   `json:"name"`
	Grants      []string `json:"grants"`
	OpenGrants  []string `json:"openGrants"`
}

type workspaceEntry struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Folder  bool   `json:"folder"`
	Missing bool   `json:"missing"`
}

type workspaceChange struct {
	Grant string `json:"grant"`
	Name  string `json:"name"`
	Path  string `json:"path"`
}

type workspaceResponse struct {
	Workspaces       []workspace                `json:"workspaces"`
	Selected         string                     `json:"selected,omitempty"`
	Entries          []workspaceEntry           `json:"entries,omitempty"`
	Document         *documentFile              `json:"document,omitempty"`
	Changes          map[string]workspaceChange `json:"changes,omitempty"`
	Warning          string                     `json:"warning,omitempty"`
	WorkspaceChanged bool                       `json:"workspaceChanged,omitempty"`
}

func (api *fileAPI) serveWorkspaces(w http.ResponseWriter, r *http.Request) {
	if api.workspacePath == "" || len(api.key) == 0 {
		apiError(w, http.StatusServiceUnavailable, errors.New("workspace storage is unavailable"))
		return
	}
	var req workspaceRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	api.lock.Lock()
	defer api.lock.Unlock()
	result, err := api.workspaceAction(req)
	if errors.Is(err, errCancelled) {
		w.WriteHeader(http.StatusNoContent)
	} else if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
	} else {
		jsonResponse(w, http.StatusOK, result)
	}
}

func (api *fileAPI) lockWorkspaces() (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(api.workspacePath), 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(api.workspacePath+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockWorkspaceFile(file); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func (api *fileAPI) loadWorkspaces() (workspaceSettings, error) {
	var settings workspaceSettings
	raw, err := os.ReadFile(api.workspacePath)
	if err == nil {
		if err = json.Unmarshal(raw, &settings); err != nil {
			return settings, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return settings, err
	}
	index := findWorkspace(settings.Workspaces, defaultWorkspaceID)
	switch {
	case index < 0:
		settings.Workspaces = slices.Insert(settings.Workspaces, 0, workspace{
			ID: defaultWorkspaceID, Name: "Default Workspace", Paths: []string{},
		})
	case index > 0:
		item := settings.Workspaces[index]
		copy(settings.Workspaces[1:index+1], settings.Workspaces[:index])
		settings.Workspaces[0] = item
	}
	return settings, nil
}

// assignUnfiledDocuments files only explicit opens and saves with a selected destination.
func (api *fileAPI) assignUnfiledDocuments(paths []string) (bool, error) {
	if api.workspacePath == "" || len(paths) == 0 {
		return false, nil
	}
	lock, err := api.lockWorkspaces()
	if err != nil {
		return false, err
	}
	defer lock.Close()
	settings, err := api.loadWorkspaces()
	if err != nil {
		return false, err
	}
	changed := false
	for _, path := range paths {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil || api.workspaceSettingsPath(resolved) {
			continue
		}
		if slices.ContainsFunc(settings.Workspaces, func(item workspace) bool { return workspaceContains(item, resolved) }) {
			continue
		}
		addWorkspacePath(&settings.Workspaces[0], resolved)
		changed = true
	}
	if changed {
		if err := api.saveWorkspaces(settings); err != nil {
			return false, err
		}
	}
	return changed, nil
}

func (api *fileAPI) saveWorkspaces(settings workspaceSettings) error {
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return writeConfigFile(api.workspacePath, append(raw, '\n'))
}

func writeConfigFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".asu-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func findWorkspace(items []workspace, id string) int {
	return slices.IndexFunc(items, func(item workspace) bool { return item.ID == id })
}

func newWorkspace(name string) (workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return workspace{}, errors.New("enter a workspace name")
	}
	var id [16]byte
	_, err := rand.Read(id[:])
	return workspace{ID: hex.EncodeToString(id[:]), Name: name, Paths: []string{}}, err
}

func workspaceRelative(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	return rel, err == nil && filepath.IsAbs(root) && filepath.IsAbs(path) && filepath.IsLocal(rel)
}

func sameWorkspacePath(first, second string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(first, second)
	}
	return first == second
}

func addWorkspacePath(item *workspace, path string) {
	if !slices.ContainsFunc(item.Paths, func(existing string) bool { return sameWorkspacePath(existing, path) }) {
		item.Paths = append(item.Paths, path)
	}
	item.Excluded = slices.DeleteFunc(item.Excluded, func(excluded string) bool {
		return sameWorkspacePath(excluded, path)
	})
}

func removeWorkspacePath(item *workspace, path string) {
	item.Paths = slices.DeleteFunc(item.Paths, func(existing string) bool { _, inside := workspaceRelative(path, existing); return inside })
	item.Excluded = slices.DeleteFunc(item.Excluded, func(existing string) bool { _, inside := workspaceRelative(path, existing); return inside })
	if workspaceContains(*item, path) {
		item.Excluded = append(item.Excluded, path)
	}
}

func workspaceContains(item workspace, path string) bool {
	for _, root := range item.Paths {
		if _, inside := workspaceRelative(root, path); !inside {
			continue
		}
		blocked := slices.ContainsFunc(item.Excluded, func(excluded string) bool {
			_, withinRoot := workspaceRelative(root, excluded)
			_, withinExcluded := workspaceRelative(excluded, path)
			return withinRoot && withinExcluded
		})
		if !blocked {
			return true
		}
	}
	return false
}

func workspacePathInfo(path string) (os.FileInfo, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if !sameWorkspacePath(path, resolved) {
		return nil, errors.New("symbolic links are not available in the workspace")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return nil, errors.New("select a regular file or directory")
	}
	return info, nil
}

func workspaceEntryFor(path string, info os.FileInfo) workspaceEntry {
	name := filepath.Base(path)
	if name == string(filepath.Separator) {
		name = path
	}
	return workspaceEntry{Path: path, Name: name, Missing: info == nil, Folder: info != nil && info.IsDir()}
}

func listWorkspaceEntries(item workspace, path string) ([]workspaceEntry, error) {
	entries := []workspaceEntry{}
	if path == "" {
		for _, root := range item.Paths {
			info, _ := workspacePathInfo(root)
			entries = append(entries, workspaceEntryFor(root, info))
		}
		return entries, nil
	}
	info, err := workspacePathInfo(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("select a folder")
	}
	children, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		childPath := filepath.Join(path, child.Name())
		if child.Type()&os.ModeSymlink != 0 || !workspaceContains(item, childPath) {
			continue
		}
		childInfo, err := child.Info()
		if err == nil && (childInfo.IsDir() || childInfo.Mode().IsRegular()) {
			entries = append(entries, workspaceEntryFor(childPath, childInfo))
		}
	}
	return entries, nil
}

func (api *fileAPI) workspaceAction(req workspaceRequest) (workspaceResponse, error) {
	var paths []string
	var err error
	switch req.Action {
	case "addFiles":
		paths, err = chooseOpenFiles()
	case "addFolder", "openFolder":
		var path string
		path, err = chooseFolder()
		paths = []string{path}
	}
	if err != nil {
		return workspaceResponse{}, err
	}
	return api.workspaceActionWithSelection(req, paths)
}

func (api *fileAPI) workspaceActionWithSelection(req workspaceRequest, paths []string) (workspaceResponse, error) {
	var err error
	openFolder := req.Action == "openFolder" || req.Action == "launchFolder"
	expectFolder := req.Action == "addFolder" || openFolder
	for index, path := range paths {
		paths[index], err = filepath.EvalSymlinks(path)
		if err != nil {
			return workspaceResponse{}, err
		}
		info, err := workspacePathInfo(paths[index])
		if err != nil {
			return workspaceResponse{}, err
		}
		if info.IsDir() != expectFolder {
			return workspaceResponse{}, errors.New("selection does not match the requested file or folder type")
		}
	}
	lock, err := api.lockWorkspaces()
	if err != nil {
		return workspaceResponse{}, err
	}
	defer lock.Close()
	settings, err := api.loadWorkspaces()
	if err != nil {
		return workspaceResponse{}, err
	}
	response := workspaceResponse{Workspaces: settings.Workspaces, Selected: req.Workspace}
	if req.Action == "list" {
		return response, nil
	}
	if req.Action == "closeFiles" {
		changed, err := api.removeClosedWorkspaceFiles(settings, req.Grants, req.OpenGrants)
		response.WorkspaceChanged = changed
		return response, err
	}
	if req.Action == "create" || openFolder {
		if openFolder && len(paths) != 1 {
			return response, errors.New("select one folder")
		}
		if req.Action == "launchFolder" {
			for _, item := range settings.Workspaces {
				if item.ID != defaultWorkspaceID && len(item.Paths) == 1 && sameWorkspacePath(item.Paths[0], paths[0]) {
					response.Selected = item.ID
					return response, nil
				}
			}
		}
		if openFolder && strings.TrimSpace(req.Name) == "" {
			req.Name = workspaceEntryFor(paths[0], nil).Name
		}
		item, err := newWorkspace(req.Name)
		if err != nil {
			return response, err
		}
		for _, path := range paths {
			addWorkspacePath(&item, path)
		}
		settings.Workspaces = append(settings.Workspaces, item)
		response.Workspaces, response.Selected = settings.Workspaces, item.ID
		return response, api.saveWorkspaces(settings)
	}
	index := findWorkspace(settings.Workspaces, req.Workspace)
	if index < 0 {
		return response, errors.New("workspace no longer exists")
	}
	item := &settings.Workspaces[index]
	if req.Path != "" {
		req.Path = filepath.Clean(req.Path)
		if !workspaceContains(*item, req.Path) {
			return response, errors.New("path is outside this workspace")
		}
	}
	switch req.Action {
	case "entries":
		response.Entries, err = listWorkspaceEntries(*item, req.Path)
		return response, err
	case "deleteWorkspace":
		if item.ID == defaultWorkspaceID {
			return response, errors.New("the default workspace cannot be deleted")
		}
		settings.Workspaces = slices.Delete(settings.Workspaces, index, index+1)
		response.Selected = ""
	case "renameWorkspace":
		if item.ID == defaultWorkspaceID {
			return response, errors.New("the default workspace cannot be renamed")
		}
		item.Name = strings.TrimSpace(req.Name)
		if item.Name == "" {
			return response, errors.New("enter a workspace name")
		}
	case "addFiles", "addFolder":
		for _, path := range paths {
			addWorkspacePath(item, path)
		}
	case "addOpenFile":
		if len(req.Grants) != 1 {
			return response, errors.New("select an open local file")
		}
		path, err := api.resolve(req.Grants[0])
		if err != nil {
			return response, err
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return response, err
		}
		addWorkspacePath(item, path)
	default:
		return api.workspaceFileAction(req, settings, item, response)
	}
	response.Workspaces = settings.Workspaces
	return response, api.saveWorkspaces(settings)
}

// A closed file can remove a direct reference from the default workspace.
func (api *fileAPI) removeClosedWorkspaceFiles(settings workspaceSettings, grants, openGrants []string) (bool, error) {
	item := &settings.Workspaces[0]
	if len(item.Paths) == 0 || len(grants) == 0 {
		return false, nil
	}
	pathsFor := func(grants []string) []string {
		var paths []string
		for _, grant := range grants {
			path, err := api.resolve(grant)
			if err != nil {
				continue
			}
			paths = append(paths, path)
			if resolved, err := filepath.EvalSymlinks(path); err == nil && !sameWorkspacePath(path, resolved) {
				paths = append(paths, resolved)
			}
		}
		return paths
	}
	closed, open := pathsFor(grants), pathsFor(openGrants)
	hasPath := func(paths []string, path string) bool {
		return slices.ContainsFunc(paths, func(candidate string) bool { return sameWorkspacePath(candidate, path) })
	}
	before := len(item.Paths)
	item.Paths = slices.DeleteFunc(item.Paths, func(path string) bool {
		return hasPath(closed, path) && !hasPath(open, path)
	})
	if len(item.Paths) == before {
		return false, nil
	}
	if err := api.saveWorkspaces(settings); err != nil {
		return false, err
	}
	return true, nil
}

func (api *fileAPI) workspaceFileAction(req workspaceRequest, settings workspaceSettings, item *workspace, response workspaceResponse) (workspaceResponse, error) {
	if req.Path == "" {
		return response, errors.New("select a workspace file or folder")
	}
	switch req.Action {
	case "remove":
		removeWorkspacePath(item, req.Path)
		return response, api.saveWorkspaces(settings)
	case "move", "copy":
		dest := findWorkspace(settings.Workspaces, req.Destination)
		if dest < 0 || req.Destination == item.ID {
			return response, errors.New("select another workspace")
		}
		addWorkspacePath(&settings.Workspaces[dest], req.Path)
		if req.Action == "move" {
			removeWorkspacePath(item, req.Path)
		}
		return response, api.saveWorkspaces(settings)
	}
	info, err := workspacePathInfo(req.Path)
	if err != nil {
		return response, err
	}
	if req.Action == "open" {
		if api.workspaceSettingsPath(req.Path) {
			return response, errors.New("this path contains workspace settings")
		}
		doc, err := api.open(req.Path, "auto")
		response.Document = &doc
		return response, err
	}
	if req.Action == "newFile" || req.Action == "newFolder" {
		if !info.IsDir() || !validWorkspaceFilename(req.Name) {
			return response, errors.New("select a folder and enter a valid name")
		}
		path := filepath.Join(req.Path, req.Name)
		if api.workspaceSettingsPath(path) {
			return response, errors.New("this path contains workspace settings")
		}
		if req.Action == "newFolder" {
			return response, os.Mkdir(path, 0777)
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
		if err != nil {
			return response, err
		}
		if err := file.Close(); err != nil {
			return response, err
		}
		doc, err := api.open(path, "utf-8")
		response.Document = &doc
		return response, err
	}
	if api.workspaceSettingsPath(req.Path) || filepath.Dir(req.Path) == req.Path {
		return response, errors.New("this path cannot be modified in the workspace")
	}
	var next, staging string
	switch req.Action {
	case "rename":
		if !validWorkspaceFilename(req.Name) {
			return response, errors.New("enter a valid file or folder name")
		}
		next = filepath.Join(filepath.Dir(req.Path), req.Name)
		if api.workspaceSettingsPath(next) {
			return response, errors.New("this path contains workspace settings")
		}
		if req.Path == next {
			return response, nil
		}
		if err := api.relocateWorkspacePath(settings, req.Path, next, next); err != nil {
			return response, err
		}
	case "delete":
		staging, err = os.MkdirTemp(filepath.Dir(req.Path), ".asu-delete-*")
		if err != nil {
			return response, err
		}
		defer os.Remove(staging)
		if err := api.relocateWorkspacePath(settings, req.Path, filepath.Join(staging, "item"), ""); err != nil {
			return response, err
		}
		if err := os.RemoveAll(staging); err != nil {
			response.Warning = fmt.Sprintf("could not finish deleting; remaining files are in %s: %v", staging, err)
		}
	default:
		return response, fmt.Errorf("unknown workspace operation %q", req.Action)
	}
	response.Changes = make(map[string]workspaceChange)
	for _, grant := range req.Grants {
		path, err := api.resolve(grant)
		if rel, inside := workspaceRelative(req.Path, path); err == nil && inside {
			change := workspaceChange{}
			if next != "" {
				path = filepath.Join(next, rel)
				change = workspaceChange{Grant: api.sign(path), Name: filepath.Base(path), Path: path}
			}
			response.Changes[grant] = change
		}
	}
	return response, nil
}

func validWorkspaceFilename(name string) bool {
	return validFileName(name) && filepath.IsLocal(name) && (runtime.GOOS != "windows" || strings.TrimRight(name, " .") == name)
}

func (api *fileAPI) workspaceSettingsPath(path string) bool {
	config := filepath.Dir(api.workspacePath)
	_, above := workspaceRelative(path, config)
	_, below := workspaceRelative(config, path)
	return above || below
}

func (api *fileAPI) relocateWorkspacePath(settings workspaceSettings, from, to, reference string) error {
	if err := renameDocument(from, to); err != nil {
		return err
	}
	changed := false
	update := func(paths []string) []string {
		return slices.DeleteFunc(paths, func(path string) bool {
			_, inside := workspaceRelative(from, path)
			changed = changed || inside
			return inside && reference == ""
		})
	}
	for index := range settings.Workspaces {
		item := &settings.Workspaces[index]
		item.Paths, item.Excluded = update(item.Paths), update(item.Excluded)
		if reference != "" {
			for _, paths := range [][]string{item.Paths, item.Excluded} {
				for i, path := range paths {
					if rel, inside := workspaceRelative(from, path); inside {
						paths[i] = filepath.Join(reference, rel)
					}
				}
			}
		}
	}
	if changed {
		if err := api.saveWorkspaces(settings); err != nil {
			return errors.Join(err, renameDocument(to, from))
		}
	}
	if err := api.relocateRecentPaths(from, reference); err != nil {
		// History can be refreshed by opening the file again.
		log.Printf("Could not update recent files: %v", err)
	}
	return nil
}

func (api *fileAPI) renameWithWorkspaces(from, to string) error {
	if api.workspacePath == "" {
		return renameDocument(from, to)
	}
	if api.workspaceSettingsPath(from) || api.workspaceSettingsPath(to) {
		return errors.New("this path contains workspace settings")
	}
	lock, err := api.lockWorkspaces()
	if err != nil {
		return err
	}
	defer lock.Close()
	settings, err := api.loadWorkspaces()
	if err != nil {
		return err
	}
	return api.relocateWorkspacePath(settings, from, to, to)
}
