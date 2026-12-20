package documents

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"asu-editor/internal/database"
)

type databaseScriptResult struct {
	Format    string `json:"format"`
	Content   string `json:"content,omitempty"`
	Path      string `json:"path,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

func (api *fileAPI) executeDatabaseScript(w http.ResponseWriter, r *http.Request, input databaseRequest) {
	script, err := database.ParseScript(input.Source)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	var path string
	if script.File != "" {
		path, err = api.databaseOutputPath(script.File, input.Grant)
		if err != nil {
			databaseRunFailure(w, err)
			return
		}
	}
	conn := database.Connection{Address: script.Address}
	if script.Profile != "" {
		conn, err = api.profileConnection(script.Profile)
		if err != nil {
			databaseRunFailure(w, err)
			return
		}
	}
	if script.Database != "" {
		conn.Database = script.Database
	}
	result, err := api.runDatabase(r.Context(), conn, script.Query, script.Affected)
	if err != nil {
		databaseRunFailure(w, err)
		return
	}
	response := databaseScriptResult{Format: script.Format, Truncated: result.Truncated}
	content, err := database.FormatResult(result, script.Format)
	if err == nil && len(content) > maxDocumentBytes {
		err = errors.New("the formatted result is too large; reduce the number of rows or columns")
	}
	if err != nil {
		databaseRunFailure(w, fmt.Errorf("query completed; could not format the output: %w", err))
		return
	}
	if path == "" {
		response.Content = content
	} else {
		if script.Format == "csv" {
			content = "\uFEFF" + content
		}
		response.Path, err = writeDatabaseOutput(path, []byte(content), time.Now())
		if err != nil {
			databaseRunFailure(w, fmt.Errorf("query completed; could not write the output file: %w", err))
			return
		}
	}
	jsonResponse(w, http.StatusOK, response)
}

func (api *fileAPI) databaseOutputPath(name, grant string) (string, error) {
	if strings.HasSuffix(name, "/") || strings.HasSuffix(name, "\\") {
		return "", errors.New("@file must name an output file")
	}
	path := filepath.Clean(name)
	if !filepath.IsAbs(path) {
		if grant == "" {
			return "", errors.New("@file requires an absolute path for an unsaved query document")
		}
		document, err := api.resolve(grant)
		if err != nil {
			return "", err
		}
		path = filepath.Join(filepath.Dir(document), path)
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	if !dir.IsDir() {
		return "", errors.New("the output file needs an existing parent directory")
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return "", errors.New("@file must name an output file")
	}
	return path, nil
}

func writeDatabaseOutput(path string, content []byte, now time.Time) (string, error) {
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	stamped := stem + "_" + now.Format("20060102150405")
	for attempt := 0; attempt < 1000; attempt++ {
		target := path
		if attempt == 1 {
			target = stamped + ext
		} else if attempt > 1 {
			target = fmt.Sprintf("%s_%d%s", stamped, attempt, ext)
		}
		err := writeDocument(writeJob{Path: target, Data: content, NewFile: true})
		if err == nil {
			return target, nil
		}
		if !errors.Is(err, errFileChanged) && !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", errors.New("could not find an unused output file name")
}
