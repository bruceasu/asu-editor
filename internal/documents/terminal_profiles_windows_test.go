package documents

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsPowerShellTerminalPriority(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	pwsh := filepath.Join(dir, "pwsh.exe")
	if err := os.WriteFile(pwsh, nil, 0600); err != nil {
		t.Fatal(err)
	}
	profiles := builtinTerminalProfiles()
	if len(profiles) < 3 {
		t.Fatalf("expected PowerShell 7, Windows PowerShell and cmd: %+v", profiles)
	}
	for i, want := range []string{"powershell7", "powershell", "cmd"} {
		if profiles[i].ID != want {
			t.Fatalf("Windows shell %d is %q, want %q", i, profiles[i].ID, want)
		}
	}
	if profiles[0].Executable != pwsh {
		t.Fatalf("expected to discover the PATH copy of pwsh.exe, got %q", profiles[0].Executable)
	}
}
