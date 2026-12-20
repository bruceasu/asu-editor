package documents

import (
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestShortcutTOMLEditsPreserveOtherSettings(t *testing.T) {
	raw := []byte("# keep this\n[shortcuts]\nclose-document = [\n  'Ctrl+W',\n]\n# keep this too\n\n[other]\nname = 'example'\n")
	keys := []string{"Ctrl+M W"}
	updated, err := updateShortcutTOML(raw, "close-document", &keys, true)
	if err != nil {
		t.Fatal(err)
	}
	check := func(data []byte, expected string, present bool) {
		t.Helper()
		var parsed shortcutSettings
		if err := toml.Unmarshal(data, &parsed); err != nil {
			t.Fatal(err)
		}
		keys, exists := parsed.Shortcuts["close-document"]
		if exists != present || (expected != "" && (len(keys) != 1 || keys[0] != expected)) || (expected == "" && len(keys) != 0) {
			t.Fatalf("unexpected shortcut settings: %#v", parsed.Shortcuts)
		}
		for _, untouched := range []string{"# keep this\n", "# keep this too\n", "[other]\nname = 'example'\n"} {
			if !strings.Contains(string(data), untouched) {
				t.Errorf("missing original config fragment %q", untouched)
			}
		}
	}
	check(updated, "Ctrl+M W", true)
	empty := []string{}
	updated, err = updateShortcutTOML(updated, "close-document", &empty, true)
	if err != nil {
		t.Fatal(err)
	}
	check(updated, "", true)
	updated, err = updateShortcutTOML(updated, "close-document", nil, true)
	if err != nil {
		t.Fatal(err)
	}
	check(updated, "", false)
}
