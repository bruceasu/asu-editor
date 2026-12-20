package documents

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"asu-editor/internal/textencoding"
)

var (
	draftIDPattern    = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	draftGeneration   = regexp.MustCompile(`^drafts-[0-9]+$`)
	errDraftsConflict = errors.New("another editor updated the draft cache")
)

type cachedDraft struct {
	ID              string `json:"cacheId"`
	Name            string `json:"name"`
	Markdown        string `json:"markdown,omitempty"`
	Encoding        string `json:"encoding"`
	StorageEncoding string `json:"storageEncoding,omitempty"`
	Grant           string `json:"grant,omitempty"`
	Path            string `json:"path,omitempty"`
	Revision        string `json:"revision,omitempty"`
	LineEnding      string `json:"lineEnding"`
	SavedMarkdown   string `json:"savedMarkdown"`
	SavedName       string `json:"savedName"`
	SavedEncoding   string `json:"savedEncoding"`
	SavedLineEnding string `json:"savedLineEnding"`
}

type draftSnapshot struct {
	Version string        `json:"version"`
	Active  string        `json:"active"`
	Drafts  []cachedDraft `json:"drafts"`
}

func (api *fileAPI) cacheDir() string {
	return filepath.Join(filepath.Dir(api.workspacePath), "cache")
}

func (api *fileAPI) serveDrafts(w http.ResponseWriter, r *http.Request) {
	if api.workspacePath == "" {
		apiError(w, http.StatusServiceUnavailable, errors.New("draft cache is unavailable"))
		return
	}
	var input struct {
		Action string `json:"action"`
		draftSnapshot
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes)).Decode(&input); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if input.Action != "list" && input.Action != "save" {
		apiError(w, http.StatusBadRequest, errors.New("unknown draft cache action"))
		return
	}
	lock, err := api.lockWorkspaces()
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	defer lock.Close()
	current, err := api.readDraftManifest()
	if err == nil {
		if input.Action == "list" {
			err = api.readDraftContents(&current)
		} else {
			current, err = api.writeDraftSnapshot(current.Version, input.draftSnapshot)
			current.Drafts = nil // the browser already has the draft text
		}
	}
	if errors.Is(err, errDraftsConflict) {
		apiError(w, http.StatusConflict, err)
	} else if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
	} else {
		jsonResponse(w, http.StatusOK, current)
	}
}

func (api *fileAPI) readDraftManifest() (draftSnapshot, error) {
	result := draftSnapshot{Drafts: []cachedDraft{}}
	data, err := os.ReadFile(filepath.Join(api.cacheDir(), "index.json"))
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	if !draftGeneration.MatchString(result.Version) {
		return result, errors.New("invalid draft generation")
	}
	return result, nil
}

func (api *fileAPI) readDraftContents(snapshot *draftSnapshot) error {
	for i := range snapshot.Drafts {
		draft := &snapshot.Drafts[i]
		if !draftIDPattern.MatchString(draft.ID) {
			return errors.New("invalid cached draft identifier")
		}
		data, err := os.ReadFile(filepath.Join(api.cacheDir(), snapshot.Version, draft.ID+".md"))
		if err != nil {
			return err
		}
		decoded, err := textencoding.Decode(data, draft.StorageEncoding)
		if err != nil {
			return err
		}
		draft.Markdown = strings.ReplaceAll(strings.ReplaceAll(decoded.Markdown, "\r\n", "\n"), "\r", "\n")
		if _, err := api.resolve(draft.Grant); err != nil {
			draft.Grant, draft.Path, draft.Revision = "", "", ""
		}
	}
	return nil
}

func (api *fileAPI) writeDraftSnapshot(currentVersion string, proposed draftSnapshot) (draftSnapshot, error) {
	if proposed.Version != currentVersion {
		return draftSnapshot{}, errDraftsConflict
	}
	if err := os.MkdirAll(api.cacheDir(), 0700); err != nil {
		return draftSnapshot{}, err
	}
	staging, err := os.MkdirTemp(api.cacheDir(), "drafts-")
	if err != nil {
		return draftSnapshot{}, err
	}
	committed := false
	defer func() {
		if !committed {
			os.RemoveAll(staging)
		}
	}()
	proposed.Version = filepath.Base(staging)
	for i := range proposed.Drafts {
		draft := &proposed.Drafts[i]
		if !draftIDPattern.MatchString(draft.ID) || len(draft.Markdown) > maxDocumentBytes {
			return draftSnapshot{}, errors.New("invalid draft identifier or draft exceeds 16 MiB")
		}
		if err := saveDraftText(staging, draft); err != nil {
			return draftSnapshot{}, err
		}
		draft.Markdown = ""
	}
	data, err := json.Marshal(proposed)
	if err != nil {
		return draftSnapshot{}, err
	}
	if err := writeConfigFile(filepath.Join(api.cacheDir(), "index.json"), data); err != nil {
		return draftSnapshot{}, err
	}
	committed = true
	if draftGeneration.MatchString(currentVersion) {
		os.RemoveAll(filepath.Join(api.cacheDir(), currentVersion))
	}
	if len(proposed.Drafts) == 0 {
		os.Remove(staging)
	}
	return proposed, nil
}

func saveDraftText(dir string, draft *cachedDraft) error {
	filename := draft.Path
	if filename == "" {
		filename = draft.Name
	}
	if required := requiredLineEnding(filename); required != "" {
		draft.LineEnding = required
	}
	if draft.LineEnding != "\n" && draft.LineEnding != "\r\n" && draft.LineEnding != "\r" {
		draft.LineEnding = "\n"
	}
	text := strings.ReplaceAll(draft.Markdown, "\n", draft.LineEnding)
	encoding := draft.Encoding
	if encoding == "" {
		encoding = "utf-8"
	}
	data, err := textencoding.Encode(text, encoding)
	if err == nil && encoding != "utf-8" {
		decoded, decodeErr := textencoding.Decode(data, encoding)
		if decodeErr != nil || decoded.Markdown != text {
			err = errors.New("draft encoding did not round-trip")
		}
	}
	if err != nil {
		encoding = "utf-8"
		data = []byte(text)
	}
	draft.StorageEncoding = encoding
	file, err := os.OpenFile(filepath.Join(dir, draft.ID+".md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return fmt.Errorf("could not save temporary draft: %w", err)
	}
	return nil
}
