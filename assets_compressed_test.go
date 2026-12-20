//go:build compressed

package asueditor

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompressedAssetsMatchSource(t *testing.T) {
	err := filepath.WalkDir("public", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != "public" && (strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_")) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		original, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		actual, err := Assets().ReadFile(filepath.ToSlash(name))
		if err != nil || !bytes.Equal(actual, original) {
			t.Errorf("compressed asset %s differs from source: %v", name, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
