package documents

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

type launchResult struct {
	Document  *documentFile      `json:"document,omitempty"`
	Workspace *workspaceResponse `json:"workspace,omitempty"`
	Error     string             `json:"error,omitempty"`
}

func (api *fileAPI) serveLaunch(w http.ResponseWriter) {
	if api.takeLaunch == nil || len(api.key) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	api.lock.Lock()
	defer api.lock.Unlock()
	path := api.takeLaunch()
	if path == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	result, err := api.openLaunchPath(path)
	if err != nil {
		result.Error = fmt.Sprintf("%s: %v", filepath.Base(path), err)
	}
	jsonResponse(w, http.StatusOK, result)
}

func (api *fileAPI) openLaunchPath(path string) (launchResult, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return launchResult{}, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return launchResult{}, err
	}
	if info.IsDir() {
		if api.workspacePath == "" {
			return launchResult{}, errors.New("workspace storage is unavailable")
		}
		workspace, err := api.workspaceActionWithSelection(workspaceRequest{Action: "launchFolder"}, []string{resolved})
		if err != nil {
			return launchResult{}, err
		}
		return launchResult{Workspace: &workspace}, nil
	}
	doc, err := api.open(resolved, "auto")
	if err != nil {
		return launchResult{}, err
	}
	api.assignDocumentWorkspace(&doc)
	return launchResult{Document: &doc}, nil
}
