package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"debug/elf"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractAPKStreamsAndResolveSymlinks(t *testing.T) {
	var archive bytes.Buffer
	for _, content := range []bool{false, true} {
		gz := gzip.NewWriter(&archive)
		tw := tar.NewWriter(gz)
		if content {
			if err := tw.WriteHeader(&tar.Header{Name: "usr/lib/libexample.so.1", Typeflag: tar.TypeSymlink, Linkname: "libexample.so.1.0"}); err != nil {
				t.Fatal(err)
			}
			if err := tw.WriteHeader(&tar.Header{Name: "usr/lib/libexample.so.1.0", Mode: 0644, Size: 4}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write([]byte("test")); err != nil {
				t.Fatal(err)
			}
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]entry{}
	if err := extract(archive.Bytes(), files); err != nil {
		t.Fatal(err)
	}
	got, err := resolve(files, "usr/lib/libexample.so.1")
	if err != nil || string(got) != "test" {
		t.Fatalf("symlink target: %q, %v", got, err)
	}
}

// Set ASU_TEST_LINUX_PLUGINS to a generated plugin directory to validate its ELF dependencies.
func TestPreparedPayload(t *testing.T) {
	root := os.Getenv("ASU_TEST_LINUX_PLUGINS")
	arch := os.Getenv("ASU_TEST_LINUX_ARCH")
	if root == "" {
		t.Skip("no generated Linux plugin directory")
	}
	machine := elf.EM_X86_64
	if arch == "arm64" {
		machine = elf.EM_AARCH64
	} else if arch != "amd64" {
		t.Fatal("invalid test architecture")
	}
	platform := "linux-" + arch
	runtimeDir := filepath.Join(root, "runtime", platform)
	for _, dir := range []string{"bin", "lib"} {
		entries, err := os.ReadDir(filepath.Join(runtimeDir, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			file, err := elf.Open(filepath.Join(runtimeDir, dir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if file.Machine != machine {
				t.Errorf("wrong architecture for %s: %s", entry.Name(), file.Machine)
			}
			needed, err := file.ImportedLibraries()
			file.Close()
			if err != nil {
				t.Fatal(err)
			}
			for _, library := range needed {
				if _, err := os.Stat(filepath.Join(runtimeDir, "lib", library)); err != nil {
					t.Errorf("%s depends on missing %s", entry.Name(), library)
				}
			}
		}
	}
	configDir := filepath.Join(root, "opencc", platform, "share", "opencc")
	for _, name := range []string{"s2t.json", "t2s.json", "s2hk.json", "s2tw.json", "s2twp.json"} {
		data, err := os.ReadFile(filepath.Join(configDir, name))
		if err != nil {
			t.Fatal(err)
		}
		var config any
		if err := json.Unmarshal(data, &config); err != nil {
			t.Fatal(err)
		}
		var check func(any)
		check = func(v any) {
			switch v := v.(type) {
			case map[string]any:
				for k, child := range v {
					if k == "file" {
						filename, ok := child.(string)
						if !ok {
							t.Errorf("%s has a non-string dictionary file", name)
						} else if _, err := os.Stat(filepath.Join(configDir, filename)); err != nil {
							t.Errorf("%s: missing dictionary %s", name, filename)
						}
					}
					check(child)
				}
			case []any:
				for _, child := range v {
					check(child)
				}
			}
		}
		check(config)
	}
}
