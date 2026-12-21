package documents

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

type shortcutSettings struct {
	Shortcuts map[string][]string `toml:"shortcuts"`
}

func (api *fileAPI) serveShortcuts(w http.ResponseWriter, r *http.Request) {
	if api.userConfigPath == "" {
		apiError(w, http.StatusServiceUnavailable, errors.New("shortcut configuration path is unavailable"))
		return
	}
	api.lock.Lock()
	defer api.lock.Unlock()
	raw, err := os.ReadFile(api.userConfigPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	var settings shortcutSettings
	if err := toml.Unmarshal(raw, &settings); err != nil {
		apiError(w, http.StatusUnprocessableEntity, errors.New("invalid ~/.config/asu-editor/config.toml shortcut configuration"))
		return
	}
	if settings.Shortcuts == nil {
		settings.Shortcuts = make(map[string][]string)
	}
	if r.Method == http.MethodPost {
		var edit struct {
			Command string    `json:"command"`
			Keys    *[]string `json:"keys"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&edit); err != nil ||
			!validShortcutCommand(edit.Command) || !validShortcutKeys(edit.Keys) {
			apiError(w, http.StatusBadRequest, errors.New("invalid shortcut binding"))
			return
		}
		_, exists := settings.Shortcuts[edit.Command]
		if edit.Keys != nil || exists {
			next, err := updateShortcutTOML(raw, edit.Command, edit.Keys, exists)
			if err == nil {
				err = os.MkdirAll(filepath.Dir(api.userConfigPath), 0700)
			}
			if err == nil {
				err = writeConfigFile(api.userConfigPath, next)
			}
			if err != nil {
				apiError(w, http.StatusUnprocessableEntity, err)
				return
			}
		}
		if edit.Keys == nil {
			delete(settings.Shortcuts, edit.Command)
		} else {
			settings.Shortcuts[edit.Command] = *edit.Keys
		}
	}
	jsonResponse(w, http.StatusOK, settings.Shortcuts)
}

func validShortcutCommand(command string) bool {
	return command != "" && len(command) <= 200 && strings.IndexFunc(command, unicode.IsControl) < 0
}

func validShortcutKeys(keys *[]string) bool {
	if keys == nil {
		return true
	}
	if len(*keys) > 8 {
		return false
	}
	for _, key := range *keys {
		if key == "" || len(key) > 128 || strings.IndexFunc(key, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

// Update only the requested binding, preserving other tables and standalone comments.
func updateShortcutTOML(raw []byte, command string, keys *[]string, exists bool) ([]byte, error) {
	var encoded []byte
	if keys != nil {
		var err error
		encoded, err = toml.Marshal(map[string][]string{command: *keys})
		if err != nil {
			return nil, err
		}
	}
	return updateConfigTableKey(raw, "shortcuts", command, encoded, exists)
}

func updateConfigTableKey(raw []byte, table, keyName string, encoded []byte, exists bool) ([]byte, error) {
	var parser unstable.Parser
	parser.KeepComments = true
	parser.Reset(raw)
	start, end, insertAt := -1, len(raw), len(raw)
	inTable, foundSection := false, false
	for parser.NextExpression() {
		expr := parser.Expression()
		var offset int
		var key string
		var single bool
		if expr.Kind == unstable.Comment {
			offset = int(expr.Raw.Offset)
		} else {
			parts := expr.Key()
			parts.Next()
			node := parts.Node()
			key, offset = string(node.Data), int(node.Raw.Offset)
			single = !parts.Next()
		}
		line := bytes.LastIndexByte(raw[:offset], '\n') + 1
		if start >= 0 {
			end = line
			break
		}
		switch expr.Kind {
		case unstable.Table, unstable.ArrayTable:
			if inTable {
				insertAt = line
				inTable = false
			}
			if expr.Kind == unstable.Table && single && key == table {
				foundSection, inTable = true, true
			}
		case unstable.KeyValue:
			if inTable && single && key == keyName {
				start = line
			}
		}
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	tableError := fmt.Errorf("put %s in an explicit [%s] table before editing it here", keyName, table)
	if start < 0 {
		if exists {
			return nil, tableError
		}
		start, end = insertAt, insertAt
		if !foundSection {
			encoded = append([]byte("["+table+"]\n"), encoded...)
		}
	}
	if start > 0 && raw[start-1] != '\n' {
		encoded = append([]byte("\n"), encoded...)
	}
	result := append(append(append([]byte{}, raw[:start]...), encoded...), raw[end:]...)
	// Check that a differently formatted table did not conflict with the edit.
	var verify map[string]any
	if err := toml.Unmarshal(result, &verify); err != nil {
		return nil, tableError
	}
	return result, nil
}
