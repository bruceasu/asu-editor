package documents

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const maxRecentFiles = 50

type recentEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Line  int    `json:"line,omitempty"`
	Grant string `json:"grant"`
}

type recentRequest struct {
	Action string `json:"action"`
	Grant  string `json:"grant"`
	Line   int    `json:"line"`
}

func (api *fileAPI) recentPath() string {
	return filepath.Join(filepath.Dir(api.workspacePath), "recently")
}

func splitRecentLine(text string) (string, int) {
	text = strings.TrimSuffix(text, "\r")
	if delimiter := strings.LastIndexByte(text, ':'); delimiter >= 0 {
		// A Windows drive letter is part of the path. The portion before a line number must be absolute.
		if line, err := strconv.Atoi(text[delimiter+1:]); err == nil && line > 0 && filepath.IsAbs(text[:delimiter]) {
			return text[:delimiter], line
		}
	}
	return text, 0
}

func (api *fileAPI) loadRecentFiles() ([]recentEntry, error) {
	files := []recentEntry{}
	raw, err := os.ReadFile(api.recentPath())
	if errors.Is(err, os.ErrNotExist) {
		return files, nil
	}
	if err != nil {
		return nil, err
	}
	for _, text := range strings.Split(string(raw), "\n") {
		path, line := splitRecentLine(text)
		if !filepath.IsAbs(path) || strings.IndexByte(path, 0) >= 0 || api.workspaceSettingsPath(path) {
			continue
		}
		path = filepath.Clean(path)
		if slices.ContainsFunc(files, func(file recentEntry) bool { return sameWorkspacePath(file.Path, path) }) {
			continue
		}
		files = append(files, recentEntry{Path: path, Line: line})
		if len(files) == maxRecentFiles {
			break
		}
	}
	return files, nil
}

func (api *fileAPI) saveRecentFiles(files []recentEntry) error {
	var text strings.Builder
	for _, file := range files[:min(maxRecentFiles, len(files))] {
		text.WriteString(file.Path)
		line := file.Line
		if line == 0 {
			if _, ambiguous := splitRecentLine(file.Path); ambiguous > 0 {
				line = 1
			}
		}
		if line > 0 {
			text.WriteByte(':')
			text.WriteString(strconv.Itoa(line))
		}
		text.WriteByte('\n')
	}
	return writeConfigFile(api.recentPath(), []byte(text.String()))
}

func (api *fileAPI) serveRecent(w http.ResponseWriter, r *http.Request) {
	if api.workspacePath == "" || len(api.key) == 0 {
		apiError(w, http.StatusServiceUnavailable, errors.New("recent file storage is unavailable"))
		return
	}
	var req recentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	files, err := api.recentAction(req)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	if req.Action == "list" {
		jsonResponse(w, http.StatusOK, files)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (api *fileAPI) recentAction(req recentRequest) ([]recentEntry, error) {
	lock, err := api.lockWorkspaces()
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	files, err := api.loadRecentFiles()
	if err != nil {
		return nil, err
	}
	if req.Action == "list" {
		for i := range files {
			files[i].Name = filepath.Base(files[i].Path)
			files[i].Grant = api.sign(files[i].Path)
		}
		return files, nil
	}
	if req.Action != "visit" && req.Action != "position" {
		return nil, errors.New("unknown recent file action")
	}
	path, err := api.resolve(req.Grant)
	if err != nil {
		return nil, err
	}
	path = filepath.Clean(path)
	if strings.ContainsAny(path, "\r\n") || api.workspaceSettingsPath(path) {
		return nil, nil
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		return nil, nil
	}
	index := slices.IndexFunc(files, func(file recentEntry) bool { return sameWorkspacePath(path, file.Path) })
	line := max(req.Line, 0)
	if index >= 0 {
		if line == 0 {
			line = files[index].Line
		}
		if req.Action == "position" || index == 0 {
			if files[index].Line == line {
				return nil, nil
			}
			files[index].Line = line
			return nil, api.saveRecentFiles(files)
		}
		files = slices.Delete(files, index, index+1)
	}
	return nil, api.saveRecentFiles(slices.Insert(files, 0, recentEntry{Path: path, Line: line}))
}

// relocateRecentPaths is called with the settings lock held after a disk rename or removal.
func (api *fileAPI) relocateRecentPaths(from, to string) error {
	files, err := api.loadRecentFiles()
	if err != nil {
		return err
	}
	changed := false
	kept := files[:0]
	for _, file := range files {
		if rel, inside := workspaceRelative(from, file.Path); inside {
			changed = true
			if to == "" {
				continue
			}
			file.Path = filepath.Join(to, rel)
		}
		if !slices.ContainsFunc(kept, func(existing recentEntry) bool { return sameWorkspacePath(existing.Path, file.Path) }) {
			kept = append(kept, file)
		}
	}
	if changed {
		return api.saveRecentFiles(kept)
	}
	return nil
}
