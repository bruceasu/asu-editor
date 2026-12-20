// Command pack-linux-archive creates a Linux tarball with portable executable modes.
package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/pack-linux-archive <package-directory> <output.tar.gz>")
		os.Exit(2)
	}
	if err := pack(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "Linux archive:", err)
		os.Exit(1)
	}
}

func pack(source, output string) error {
	file, err := os.Create(output)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		file.Close()
		if !complete {
			os.Remove(output)
		}
	}()
	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)
	err = filepath.WalkDir(source, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		link := ""
		if info.Mode()&os.ModeSymlink != 0 {
			link, err = os.Readlink(name)
			if err != nil {
				return err
			}
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		header.Name = filepath.ToSlash(filepath.Join(filepath.Base(source), rel))
		if entry.IsDir() {
			header.Mode = 0755
		} else if info.Mode().IsRegular() {
			header.Mode = 0644
			if executable(rel) {
				header.Mode = 0755
			}
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		input, err := os.Open(name)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, input)
		closeErr := input.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	complete = true
	return nil
}

func executable(name string) bool {
	if name == "asu-editor" || name == "plugins/asu-plugin-tool" {
		return true
	}
	parts := strings.Split(name, "/")
	if len(parts) == 5 && parts[0] == "plugins" && parts[1] == "runtime" && strings.HasPrefix(parts[2], "linux-") {
		return parts[3] == "bin" || parts[3] == "lib" && strings.HasPrefix(parts[4], "ld-musl-")
	}
	return len(parts) == 4 && parts[0] == "plugins" && strings.HasPrefix(parts[2], "linux-") && parts[1] == parts[3]
}
