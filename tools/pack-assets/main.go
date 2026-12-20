// Command pack-assets creates the compressed assets used by release builds.
package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) > 2 {
		log.Fatal("usage: go run ./tools/pack-assets [release-languages-directory]")
	}
	var languagesDir string
	if len(os.Args) == 2 {
		languagesDir = os.Args[1]
	}
	if err := pack(languagesDir); err != nil {
		log.Fatal(err)
	}
}

func pack(languagesDir string) error {
	output, err := os.CreateTemp(".", ".public-assets-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(output.Name())
	archive := zip.NewWriter(output)
	archive.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, flate.BestCompression)
	})
	err = filepath.WalkDir("public", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name != "public" && (strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_")) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		file, err := os.Open(name)
		if err != nil {
			return err
		}
		defer file.Close()
		writer, err := archive.Create(filepath.ToSlash(name))
		if err != nil {
			return err
		}
		_, err = io.Copy(writer, file)
		return err
	})
	if err == nil {
		err = packLanguages(archive, languagesDir)
	}
	if err != nil {
		archive.Close()
		output.Close()
		return err
	}
	if err := archive.Close(); err != nil {
		output.Close()
		return err
	}
	if err := output.Close(); err != nil {
		return err
	}
	return os.Rename(output.Name(), "public-assets.zip")
}

func packLanguages(archive *zip.Writer, releaseDir string) error {
	entries, err := os.ReadDir("languages")
	if err != nil {
		return err
	}
	if releaseDir != "" {
		if err := os.MkdirAll(releaseDir, 0755); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		source, err := os.ReadFile(filepath.Join("languages", entry.Name()))
		if err != nil {
			return err
		}
		var packed bytes.Buffer
		writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
		if err != nil {
			return err
		}
		if _, err := writer.Write(source); err != nil {
			writer.Close()
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
		name := entry.Name() + ".gz"
		member, err := archive.CreateHeader(&zip.FileHeader{Name: "languages/" + name, Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err := member.Write(packed.Bytes()); err != nil {
			return err
		}
		if releaseDir != "" {
			if err := os.WriteFile(filepath.Join(releaseDir, name), packed.Bytes(), 0644); err != nil {
				return err
			}
		}
	}
	return nil
}
