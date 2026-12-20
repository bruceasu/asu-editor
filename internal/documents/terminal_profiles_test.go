package documents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditTerminalProfilesKeepsShortcutSettings(t *testing.T) {
	if !terminalAvailable() {
		t.Skip("terminal unavailable on this platform")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	const unrelated = "# keep this comment\n[shortcuts]\nclose-document = ['Ctrl+W']\n"
	if err := os.WriteFile(path, []byte(unrelated), 0600); err != nil {
		t.Fatal(err)
	}
	api := &fileAPI{userConfigPath: path}
	profile := terminalProfile{
		ID: "shell-work", Name: "Shell work",
		Executable: "example-shell", Args: []string{"--flag", "two words"},
		StartingDirectory: t.TempDir(),
	}
	for _, edit := range []terminalProfileEdit{
		{Action: "save", Profile: profile},
		{Action: "default", ID: profile.ID},
	} {
		if err := api.editTerminalProfile(edit); err != nil {
			t.Fatal(err)
		}
	}
	list, err := api.terminalProfiles()
	if err != nil {
		t.Fatal(err)
	}
	selected, err := list.profile("")
	if err != nil || !selected.Custom || list.DefaultProfile != profile.ID ||
		selected.Executable != profile.Executable || selected.StartingDirectory != profile.StartingDirectory ||
		len(selected.Args) != 2 || selected.Args[1] != "two words" {
		t.Fatalf("unexpected default profile: %+v, %v", selected, err)
	}
	if err := api.editTerminalProfile(terminalProfileEdit{Action: "remove", ID: profile.ID}); err != nil {
		t.Fatal(err)
	}
	raw, config, err := readTerminalConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Profiles) != 0 || config.DefaultProfile != "" || !strings.Contains(string(raw), unrelated) {
		t.Fatalf("removing the profile changed unrelated settings: %s", raw)
	}
}
