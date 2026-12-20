package web

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type languageFile struct {
	Name       string            `toml:"name" json:"name"`
	CherryBase string            `toml:"cherry_base" json:"cherryBase"`
	Messages   map[string]string `toml:"messages" json:"messages"`
	Source     map[string]string `toml:"source" json:"source"`
	Cherry     map[string]string `toml:"cherry" json:"cherry"`
}

type languageSettings struct {
	SystemLanguage string                  `json:"systemLanguage"`
	Catalog        map[string]languageFile `json:"catalog"`
}

var languageID = regexp.MustCompile(`^[A-Za-z]{2,8}(?:[-_][A-Za-z0-9]{2,8}){0,3}$`)

const maxLanguageSize = 512 << 10

func readLanguages(files fs.FS, dir string, catalog map[string]languageFile) {
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return
	}
	// Read .toml.gz before .toml so an editable file can override a release pack.
	loadedHere := make(map[string]bool)
	for index := len(entries) - 1; index >= 0; index-- {
		entry := entries[index]
		stem, compressed := strings.CutSuffix(entry.Name(), ".gz")
		id, ok := strings.CutSuffix(stem, ".toml")
		if !ok || !languageID.MatchString(id) || !entry.Type().IsRegular() {
			continue
		}
		// A broken installed pack should fall back to English. Keep the bundled
		// English and any other format that already loaded from this directory.
		if id != "en" && !loadedHere[id] {
			delete(catalog, id)
		}
		file, err := files.Open(path.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		locale, err := decodeLanguage(file, compressed)
		file.Close()
		if err != nil || strings.TrimSpace(locale.Name) == "" {
			continue
		}
		if locale.CherryBase != "zh_CN" {
			locale.CherryBase = "en_US"
		}
		if base := catalog[id].Messages; id == "en" && base != nil {
			messages := maps.Clone(base)
			maps.Copy(messages, locale.Messages)
			locale.Messages = messages
		}
		catalog[id] = locale
		loadedHere[id] = true
	}
}

func decodeLanguage(file io.Reader, compressed bool) (languageFile, error) {
	var locale languageFile
	if compressed {
		reader, err := gzip.NewReader(file)
		if err != nil {
			return locale, err
		}
		defer reader.Close()
		file = reader
	}
	data, err := io.ReadAll(io.LimitReader(file, maxLanguageSize+1))
	if err != nil {
		return locale, err
	}
	if len(data) > maxLanguageSize {
		return locale, errors.New("language file is too large")
	}
	err = toml.Unmarshal(data, &locale)
	return locale, err
}

func (h *editorHandler) serveLanguages(w http.ResponseWriter, r *http.Request) {
	catalog := make(map[string]languageFile)
	readLanguages(h.assets, "languages", catalog)
	if dir := os.Getenv("ASU_LANGUAGES_DIR"); dir != "" {
		readLanguages(os.DirFS(dir), ".", catalog)
	} else if executable, err := os.Executable(); err == nil {
		readLanguages(os.DirFS(filepath.Dir(executable)), "languages", catalog)
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		return
	}
	payload, err := json.Marshal(languageSettings{SystemLanguage: systemLanguage(), Catalog: catalog})
	if err != nil {
		http.Error(w, "Unable to load interface languages", http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(w, "window.asuLanguageSettings = ")
	_, _ = w.Write(payload)
	_, _ = io.WriteString(w, ";\n")
}
