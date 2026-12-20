package plugins

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLocatePortablePayload(t *testing.T) {
	testRoot := t.TempDir()
	root, err := filepath.EvalSymlinks(testRoot)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "opencc")
	executable := filepath.Join(dir, "bin", "opencc.exe")
	data := filepath.Join(dir, "share", "opencc")
	for _, path := range []string{filepath.Dir(executable), data} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(executable, []byte("test payload"), 0700); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "plugin.json")
	writeManifest := func(target string) {
		t.Helper()
		spec := `{"schema":1,"id":"opencc","platforms":{"windows-amd64":{"executable":"` + target + `","configDir":"share/opencc"}}}`
		if err := os.WriteFile(manifestPath, []byte(spec), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeManifest("bin/opencc.exe")
	target, err := locate(root, "opencc", "windows-amd64")
	if err != nil || target.Executable != executable || target.ConfigDir != data {
		t.Fatalf("unexpected target: %+v (%v)", target, err)
	}
	if _, err := locate(root, "opencc", "linux-arm64"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected missing platform to be unavailable, got %v", err)
	}
	writeManifest("bin/missing.exe")
	if _, err := locate(root, "opencc", "windows-amd64"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected missing payload to be unavailable, got %v", err)
	}
	writeManifest("../outside.exe")
	if _, err := locate(root, "opencc", "windows-amd64"); err == nil || errors.Is(err, ErrUnavailable) {
		t.Fatalf("an escaping path must be rejected, got %v", err)
	}
}
