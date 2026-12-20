package documents

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

type terminalProfileEdit struct {
	Action  string          `json:"action"`
	ID      string          `json:"id"`
	Profile terminalProfile `json:"profile"`
}

func (api *fileAPI) editTerminalProfile(edit terminalProfileEdit) error {
	if api.userConfigPath == "" || !terminalAvailable() {
		return errors.New("terminal configuration is unavailable")
	}
	api.lock.Lock()
	defer api.lock.Unlock()
	raw, config, err := readTerminalConfig(api.userConfigPath)
	if err != nil {
		return err
	}
	var next []byte
	switch edit.Action {
	case "save":
		profile := edit.Profile
		if err := profile.validate(); err != nil {
			return err
		}
		_, exists := config.Profiles[profile.ID]
		fields, err := toml.Marshal(profile)
		if err != nil {
			return err
		}
		table := append([]byte("[terminal.profiles.\""+profile.ID+"\"]\n"), fields...)
		next, err = updateTerminalProfileTable(raw, profile.ID, table, exists)
		if err != nil {
			return err
		}
	case "remove":
		if _, exists := config.Profiles[edit.ID]; !exists {
			return errors.New("only custom terminal profiles can be removed")
		}
		next, err = updateTerminalProfileTable(raw, edit.ID, nil, true)
		if err == nil && config.DefaultProfile == edit.ID {
			next, err = updateConfigTableKey(next, "terminal", "default_profile", nil, true)
		}
		if err != nil {
			return err
		}
	case "default":
		var line []byte
		if edit.ID != "" {
			list, err := config.list(builtinTerminalProfiles())
			if err != nil {
				return err
			}
			if _, err := list.profile(edit.ID); err != nil {
				return err
			}
			line, err = toml.Marshal(map[string]string{"default_profile": edit.ID})
			if err != nil {
				return err
			}
		} else if config.DefaultProfile == "" {
			return nil
		}
		next, err = updateConfigTableKey(raw, "terminal", "default_profile", line, config.DefaultProfile != "")
		if err != nil {
			return err
		}
	default:
		return errors.New("unknown terminal profile operation")
	}
	var verify map[string]any
	if err := toml.Unmarshal(next, &verify); err != nil {
		return errors.New("terminal profiles must use explicit [terminal.profiles.<id>] TOML tables")
	}
	if err := os.MkdirAll(filepath.Dir(api.userConfigPath), 0700); err != nil {
		return err
	}
	return writeConfigFile(api.userConfigPath, next)
}

// Edit the explicit profile table without re-encoding the surrounding user settings.
func updateTerminalProfileTable(raw []byte, id string, replacement []byte, exists bool) ([]byte, error) {
	var parser unstable.Parser
	parser.KeepComments = true
	parser.Reset(raw)
	start, end, trailingComment := -1, len(raw), -1
	for parser.NextExpression() {
		node := parser.Expression()
		if node.Kind != unstable.Table && node.Kind != unstable.ArrayTable {
			if start >= 0 {
				switch node.Kind {
				case unstable.Comment:
					if trailingComment < 0 {
						trailingComment = bytes.LastIndexByte(raw[:node.Raw.Offset], '\n') + 1
					}
				case unstable.KeyValue:
					trailingComment = -1
				}
			}
			continue
		}
		keys := node.Key()
		keys.Next()
		first := keys.Node()
		line := bytes.LastIndexByte(raw[:first.Raw.Offset], '\n') + 1
		if start >= 0 {
			end = line
			break
		}
		if node.Kind == unstable.Table && string(first.Data) == "terminal" &&
			keys.Next() && string(keys.Node().Data) == "profiles" &&
			keys.Next() && string(keys.Node().Data) == id && !keys.Next() {
			start = line
		}
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	if trailingComment >= 0 {
		end = trailingComment
	}
	if start < 0 {
		if exists {
			return nil, errors.New("put the profile in an explicit [terminal.profiles.<id>] TOML table before editing it here")
		}
		start = len(raw)
		if start > 0 && raw[start-1] != '\n' {
			replacement = append([]byte("\n"), replacement...)
		}
	}
	return append(append(append([]byte{}, raw[:start]...), replacement...), raw[end:]...), nil
}
