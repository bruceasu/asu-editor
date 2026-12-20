package documents

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"asu-editor"
	"asu-editor/internal/plugins"
	"github.com/google/safeopen"
)

var commandRegistry = plugins.Registry{Bundled: asueditor.PluginManifests}

type commandRequest struct {
	Plugin  string          `json:"plugin"`
	Command string          `json:"command"`
	Input   json.RawMessage `json:"input"`
	Grant   string          `json:"grant,omitempty"`
}

func (api *fileAPI) pluginCommand(ctx context.Context, plugin, id string, input any, grant string) (plugins.Result, func(), string, error) {
	command, err := commandRegistry.Command(plugin, id)
	if err != nil {
		return plugins.Result{}, nil, "", err
	}
	scope := plugins.Scope{Config: api.userConfigPath}
	if grant != "" && command.DocumentPath {
		if len(api.key) == 0 {
			return plugins.Result{}, nil, "", errors.New("local file grants are unavailable")
		}
		scope.Source, err = api.resolve(grant)
		if err != nil {
			return plugins.Result{}, nil, "", err
		}
	}
	scope.Workspace, err = os.MkdirTemp("", "asu-plugin-*")
	if err != nil {
		return plugins.Result{}, nil, "", err
	}
	cleanup := func() { os.RemoveAll(scope.Workspace) }
	result, err := commandRegistry.Run(ctx, plugin, id, input, scope, configureToolProcess)
	if err != nil {
		cleanup()
		return plugins.Result{}, nil, "", err
	}
	return result, cleanup, scope.Workspace, nil
}

func (api *fileAPI) servePluginCommand(w http.ResponseWriter, r *http.Request) {
	var req commandRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, plugins.RequestLimit)).Decode(&req); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	api.respondPluginCommand(w, r, req.Plugin, req.Command, req.Input, req.Grant, true)
}

func (api *fileAPI) respondPluginCommand(w http.ResponseWriter, r *http.Request, plugin, command string, input any, grant string, envelope bool) {
	result, cleanup, workspace, err := api.pluginCommand(r.Context(), plugin, command, input, grant)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	defer cleanup()
	if result.Type == "file" {
		servePluginFile(w, r, workspace, result.Data)
		return
	}
	if envelope {
		jsonResponse(w, http.StatusOK, result)
	} else {
		jsonResponse(w, http.StatusOK, result.Data)
	}
}

func servePluginFile(w http.ResponseWriter, r *http.Request, workspace string, data json.RawMessage) {
	var res plugins.FileResult
	if err := json.Unmarshal(data, &res); err != nil || !validFileName(res.Name) || !filepath.IsLocal(res.Path) {
		apiError(w, http.StatusUnprocessableEntity, errors.New("plugin returned an invalid file result"))
		return
	}
	file, err := safeopen.OpenBeneath(workspace, res.Path)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, errors.New("plugin did not produce the declared file"))
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 64<<20 {
		apiError(w, http.StatusUnprocessableEntity, errors.New("plugin file is empty or exceeds 64 MiB"))
		return
	}
	kind := res.MIME
	if _, _, err := mime.ParseMediaType(kind); err != nil || kind == "application/pdf" {
		kind = "application/octet-stream"
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": res.Name}))
	w.Header().Set("X-ASU-Filename", url.PathEscape(res.Name))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, res.Name, info.ModTime(), file)
}
