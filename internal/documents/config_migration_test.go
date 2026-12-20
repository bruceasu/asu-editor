package documents

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestUserConfigMigration(t *testing.T) {
	for _, tc := range []struct {
		name, current string
		keepComments  bool
		wantTerminal  string
	}{
		{name: "legacy only", keepComments: true, wantTerminal: "pwsh"},
		{name: "disjoint sections", current: "# AI settings\n[ai]\nprovider = 'codex'\n", keepComments: true, wantTerminal: "pwsh"},
		{name: "overlapping settings", current: "# AI settings\n[ai]\nprovider = 'codex'\n[terminal]\ndefault_profile = 'bash'\n", wantTerminal: "bash"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			primary := filepath.Join(root, "asu-editor", "config.toml")
			legacy := filepath.Join(root, "asu-edit", "config.toml")
			api := &fileAPI{userConfigPath: primary, workspacePath: filepath.Join(root, "asu-editor", "workspaces.json")}
			write := func(path, value string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(value), 0600); err != nil {
					t.Fatal(err)
				}
			}
			read := func(path string) string {
				t.Helper()
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			before := "# Legacy settings\n[terminal]\ndefault_profile = 'pwsh'\n[terminal.profiles.pwsh]\nexecutable = 'pwsh'\n[shortcuts]\nedit = ['Ctrl+M']\n"
			write(legacy, before)
			if tc.current != "" {
				write(primary, tc.current)
			}
			if err := api.migrateUserConfig(legacy); err != nil {
				t.Fatal(err)
			}
			raw := read(primary)
			var config struct {
				Terminal terminalProfileConfig `toml:"terminal"`
				shortcutSettings
			}
			if err := toml.Unmarshal([]byte(raw), &config); err != nil {
				t.Fatal(err)
			}
			if config.Terminal.DefaultProfile != tc.wantTerminal || config.Terminal.Profiles["pwsh"].Executable != "pwsh" ||
				len(config.Shortcuts["edit"]) != 1 || config.Shortcuts["edit"][0] != "Ctrl+M" {
				t.Fatal("terminal or shortcut settings were lost")
			}
			if tc.keepComments && (!strings.Contains(raw, "# Legacy settings") || !strings.Contains(raw, tc.current)) {
				t.Fatal("settings or comments were lost")
			}
			if !tc.keepComments && read(primary+".pre-migration") != tc.current {
				t.Fatal("original settings were not backed up")
			}
			if _, err := os.Stat(legacy); !errors.Is(err, os.ErrNotExist) || read(legacy+".migrated") != before {
				t.Fatal("legacy settings were not archived")
			}
			write(primary, "[terminal]\n")
			if err := api.migrateUserConfig(legacy); err != nil || read(primary) != "[terminal]\n" {
				t.Fatal("migration replayed after settings were removed")
			}
		})
	}
}
