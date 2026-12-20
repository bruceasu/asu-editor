package documents

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"asu-editor/internal/textencoding"
)

const maxDocumentBytes = 16 << 20

var (
	errCancelled   = errors.New("cancelled")
	errFileChanged = errors.New("file changed on disk; reload it or use Save As")
)

type fileAPI struct {
	host           string
	key            []byte
	fallback       http.Handler
	takeLaunch     func() string
	quit           func()
	lock           sync.Mutex
	workspacePath  string
	userConfigPath string
	terminal       terminalSessions
	htmlPreviews   htmlPreviewSessions
}

type documentFile struct {
	textencoding.Decoded
	Name             string `json:"name"`
	Path             string `json:"path"`
	LineEnding       string `json:"lineEnding,omitempty"`
	Grant            string `json:"grant"`
	Revision         string `json:"revision"`
	WorkspaceChanged bool   `json:"workspaceChanged,omitempty"`
	WorkspaceError   string `json:"workspaceError,omitempty"`
}

type fileRequest struct {
	Action   string `json:"action"`
	Name     string `json:"name"`
	Grant    string `json:"grant"`
	Revision string `json:"revision"`
	Encoding string `json:"encoding"`
	Markdown string `json:"markdown"`
	Elevated bool   `json:"elevated"`
}

// NewHandler serves the local document API and passes other requests to fallback.
// The handler can still transcode text and serve fallback if loading the key fails.
func NewHandler(host string, fallback http.Handler, takeLaunch func() string, quit func()) (http.Handler, error) {
	key, err := loadFileKey()
	home, _ := os.UserHomeDir()
	var workspacePath string
	if home != "" {
		workspacePath = filepath.Join(home, ".config", "asu-editor", "workspaces.json")
	}
	api := &fileAPI{host: host, key: key, fallback: fallback, workspacePath: workspacePath, takeLaunch: takeLaunch, quit: quit}
	if home != "" {
		api.userConfigPath = filepath.Join(filepath.Dir(workspacePath), "config.toml")
		if err := api.migrateUserConfig(filepath.Join(home, ".config", "asu-edit", "config.toml")); err != nil {
			log.Printf("Could not migrate the legacy ASU Editor configuration: %v", err)
		}
	}
	return http.HandlerFunc(api.serve), err
}

func loadFileKey() ([]byte, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "ASU Editor")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "file-grants.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		temp, createErr := os.CreateTemp(dir, "key-*")
		if createErr != nil {
			return nil, createErr
		}
		defer os.Remove(temp.Name())
		_, writeErr := temp.Write(key)
		if err := errors.Join(writeErr, temp.Close()); err != nil {
			return nil, err
		}
		// Link without replacing a key created by another editor process.
		if err := os.Link(temp.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		key, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("invalid file grants key")
	}
	return key, nil
}

func (api *fileAPI) sign(path string) string {
	h := hmac.New(sha256.New, api.key)
	h.Write([]byte(path))
	return base64.RawURLEncoding.EncodeToString([]byte(path)) + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (api *fileAPI) resolve(grant string) (string, error) {
	encoded, signature, ok := strings.Cut(grant, ".")
	path, pathErr := base64.RawURLEncoding.DecodeString(encoded)
	mac, macErr := base64.RawURLEncoding.DecodeString(signature)
	h := hmac.New(sha256.New, api.key)
	h.Write(path)
	if !ok || pathErr != nil || macErr != nil || !hmac.Equal(mac, h.Sum(nil)) || !filepath.IsAbs(string(path)) {
		return "", errors.New("file permission expired; open the file again or use Save As")
	}
	return string(path), nil
}

func jsonResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func apiError(w http.ResponseWriter, status int, err error) {
	jsonResponse(w, status, map[string]string{"message": err.Error()})
}

func (api *fileAPI) serve(w http.ResponseWriter, r *http.Request) {
	if api.serveHTMLPreview(w, r) {
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		api.fallback.ServeHTTP(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/api/terminal/stream" {
		api.serveTerminalStream(w, r)
		return
	}
	if r.Host != api.host || r.Header.Get("X-ASU-Request") != "1" ||
		(r.Method != http.MethodGet && r.Header.Get("Origin") != "http://"+api.host) {
		apiError(w, http.StatusForbidden, errors.New("local editor origin required"))
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/features" {
		native, elevated := nativeFileFeatures()
		native = native && len(api.key) > 0
		jsonResponse(w, http.StatusOK, map[string]bool{
			"native": native, "elevated": native && elevated, "launch": api.takeLaunch != nil && len(api.key) > 0,
			"markdownExport": markdownExportAvailable(), "docxExport": pandocAvailable(),
		})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/fonts" {
		fonts, err := installedFontFamilies(r.Context())
		if err != nil {
			apiError(w, http.StatusServiceUnavailable, err)
			return
		}
		slices.Sort(fonts)
		jsonResponse(w, http.StatusOK, slices.Compact(fonts))
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/plugins" {
		api.listTextPlugins(w)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/plugin-commands" {
		jsonResponse(w, http.StatusOK, commandRegistry.Commands())
		return
	}
	if r.URL.Path == "/api/terminal/profiles" && (r.Method == http.MethodGet || r.Method == http.MethodPost) {
		api.serveTerminalProfiles(w, r)
		return
	}
	if r.URL.Path == "/api/shortcuts" && (r.Method == http.MethodGet || r.Method == http.MethodPost) {
		api.serveShortcuts(w, r)
		return
	}
	if r.URL.Path == "/api/database" {
		api.serveDatabase(w, r)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/ai-write" {
		serveWritingBudget(w)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/api/html-preview" {
		api.createHTMLPreview(w, r)
		return
	}
	if r.URL.Path == "/api/markdown-export" {
		api.exportMarkdown(w, r)
		return
	}
	if r.URL.Path == "/api/launch" {
		api.serveLaunch(w)
		return
	}
	if r.URL.Path == "/api/quit" && api.quit != nil {
		w.WriteHeader(http.StatusNoContent)
		api.quit()
		return
	}
	if r.URL.Path == "/api/workspaces" {
		api.serveWorkspaces(w, r)
		return
	}
	if r.URL.Path == "/api/recent" {
		api.serveRecent(w, r)
		return
	}
	if r.URL.Path == "/api/opencc" {
		api.serveOpenCC(w, r)
		return
	}
	if r.URL.Path == "/api/text-tools" {
		api.serveNativeTextTool(w, r)
		return
	}
	if r.URL.Path == "/api/plugins/run" {
		api.runTextPlugin(w, r)
		return
	}
	if r.URL.Path == "/api/plugin-commands/run" {
		api.servePluginCommand(w, r)
		return
	}
	if r.URL.Path == "/api/terminal/sessions" {
		api.createTerminalSession(w, r)
		return
	}
	if r.URL.Path == "/api/translate" {
		serveTranslation(w, r)
		return
	}
	if r.URL.Path == "/api/ai-write" {
		serveWriting(w, r)
		return
	}
	if r.URL.Path == "/api/drafts" {
		api.serveDrafts(w, r)
		return
	}
	if r.URL.Path == "/api/files" {
		if len(api.key) == 0 {
			apiError(w, http.StatusServiceUnavailable, errors.New("local file grants are unavailable"))
			return
		}
		var request fileRequest
		body := http.MaxBytesReader(w, r.Body, 6*maxDocumentBytes)
		if err := json.NewDecoder(body).Decode(&request); err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		api.lock.Lock()
		defer api.lock.Unlock()
		data, err := api.files(request)
		if errors.Is(err, errCancelled) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if errors.Is(err, errFileChanged) {
			apiError(w, http.StatusConflict, err)
			return
		}
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
		jsonResponse(w, http.StatusOK, data)
		return
	}
	if r.URL.Path != "/api/decode" && r.URL.Path != "/api/encode" {
		http.NotFound(w, r)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDocumentBytes))
	if err != nil {
		apiError(w, http.StatusRequestEntityTooLarge, err)
		return
	}
	name := r.URL.Query().Get("encoding")
	if r.URL.Path == "/api/decode" {
		decoded, err := textencoding.Decode(body, name)
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
		jsonResponse(w, http.StatusOK, decoded)
		return
	}
	data, err := textencoding.Encode(string(body), name)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
}

func readDocument(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("please select a regular file")
	}
	if info.Size() > maxDocumentBytes {
		return nil, errors.New("file exceeds 16 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errFileChanged
	}
	data, err := io.ReadAll(io.LimitReader(f, maxDocumentBytes+1))
	if len(data) > maxDocumentBytes {
		return nil, errors.New("file exceeds 16 MiB")
	}
	return data, err
}

func revision(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (api *fileAPI) open(path, charset string) (documentFile, error) {
	raw, err := readDocument(path)
	if err != nil {
		return documentFile{}, err
	}
	text, err := textencoding.Decode(raw, charset)
	if err != nil {
		return documentFile{}, err
	}
	return documentFile{Decoded: text, Name: filepath.Base(path), Path: path, Grant: api.sign(path), Revision: revision(raw)}, nil
}

func (api *fileAPI) files(req fileRequest) (any, error) {
	if req.Elevated && req.Action != "save" && req.Action != "saveAs" {
		return nil, errors.New("this operation does not support elevated access")
	}
	if req.Action == "open" {
		paths, err := chooseOpenFiles()
		if err != nil {
			return nil, err
		}
		docs := make([]documentFile, 0, len(paths))
		opened := make([]string, 0, len(paths))
		var failures []string
		for _, path := range paths {
			doc, err := api.open(path, req.Encoding)
			if err != nil {
				failures = append(failures, filepath.Base(path)+": "+err.Error())
				continue
			}
			docs = append(docs, doc)
			opened = append(opened, doc.Path)
		}
		changed, workspaceErr := api.assignUnfiledDocuments(opened)
		response := map[string]any{"documents": docs, "failures": failures, "workspaceChanged": changed}
		if workspaceErr != nil {
			response["workspaceError"] = workspaceErr.Error()
		}
		return response, nil
	}
	var path string
	var err error
	if req.Action != "saveAs" {
		path, err = api.resolve(req.Grant)
		if err != nil {
			return nil, err
		}
	}
	switch req.Action {
	case "reopen":
		return api.open(path, req.Encoding)
	case "openRecent":
		doc, err := api.open(path, req.Encoding)
		if err == nil {
			api.assignDocumentWorkspace(&doc)
		}
		return doc, err
	case "rename":
		if !validFileName(req.Name) {
			return nil, errors.New("enter a valid file name")
		}
		next := filepath.Join(filepath.Dir(path), req.Name)
		if next != path {
			raw, err := readDocument(path)
			if err != nil {
				return nil, err
			}
			if req.Revision != revision(raw) {
				return nil, errFileChanged
			}
			if err := api.renameWithWorkspaces(path, next); err != nil {
				return nil, err
			}
		}
		return documentFile{Decoded: textencoding.Decoded{Encoding: req.Encoding}, Name: filepath.Base(next), Path: next, Grant: api.sign(next), Revision: req.Revision}, nil
	case "save", "saveAs":
		if len(req.Markdown) > maxDocumentBytes {
			return nil, errors.New("document exceeds 16 MiB")
		}
		expected := req.Revision
		newFile := false
		if req.Action == "saveAs" {
			if !validFileName(req.Name) {
				return nil, errors.New("enter a valid file name")
			}
			var directory string
			if prior, err := api.resolve(req.Grant); err == nil {
				directory = filepath.Dir(prior)
			}
			path, err = chooseSaveFile(req.Name, directory, req.Elevated)
			if err != nil {
				return nil, err
			}
			expected = ""
			if raw, err := readDocument(path); err == nil {
				expected = revision(raw)
			} else if errors.Is(err, os.ErrNotExist) {
				newFile = true
			} else if !req.Elevated {
				return nil, err
			}
		} else if expected == "" {
			return nil, errors.New("reload the file before saving")
		}
		lineEnding := requiredLineEnding(path)
		text := req.Markdown
		if lineEnding != "" {
			text = strings.NewReplacer("\r\n", lineEnding, "\r", lineEnding, "\n", lineEnding).Replace(text)
		}
		data, err := textencoding.Encode(text, req.Encoding)
		if err != nil {
			return nil, err
		}
		if len(data) > maxDocumentBytes {
			return nil, errors.New("encoded document exceeds 16 MiB")
		}
		job := writeJob{Path: path, Revision: expected, Data: data, NewFile: newFile}
		if req.Elevated {
			if req.Action == "save" {
				if err := confirmElevatedSave(path); err != nil {
					return nil, err
				}
			}
			err = runElevatedWrite(job)
		} else {
			err = writeDocument(job)
		}
		if err != nil {
			return nil, err
		}
		doc := documentFile{Decoded: textencoding.Decoded{Encoding: req.Encoding}, Name: filepath.Base(path), Path: path, LineEnding: lineEnding, Grant: api.sign(path), Revision: revision(data)}
		if req.Action == "saveAs" {
			api.assignDocumentWorkspace(&doc)
		}
		return doc, nil
	default:
		return nil, fmt.Errorf("unknown file operation %q", req.Action)
	}
}

func (api *fileAPI) assignDocumentWorkspace(doc *documentFile) {
	changed, err := api.assignUnfiledDocuments([]string{doc.Path})
	doc.WorkspaceChanged = changed
	if err != nil {
		doc.WorkspaceError = err.Error()
	}
}

func requiredLineEnding(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".bat", ".cmd":
		return "\r\n"
	case ".sh":
		return "\n"
	default:
		return ""
	}
}

func validFileName(name string) bool {
	return strings.TrimSpace(name) != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\:<>\"|?*\x00\r\n")
}
