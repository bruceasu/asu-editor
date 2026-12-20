//go:build compressed

package asueditor

import (
	"archive/zip"
	"bytes"
	"embed"
	"io"
	"io/fs"
	"strings"
	"sync"
)

//go:embed public-assets.zip
var publicArchive []byte

//go:embed config.example.toml COPYRIGHT.md docs/usage.md docs/Change licenses
var releaseAssets embed.FS

type compressedFS struct {
	once  sync.Once
	files map[string]*zip.File
	err   error
}

type memoryFile struct {
	*bytes.Reader
	info fs.FileInfo
}

func (f *memoryFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *memoryFile) Close() error               { return nil }

func (a *compressedFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if !strings.HasPrefix(name, "public/") {
		return releaseAssets.Open(name)
	}
	a.once.Do(func() {
		var archive *zip.Reader
		archive, a.err = zip.NewReader(bytes.NewReader(publicArchive), int64(len(publicArchive)))
		if a.err == nil {
			a.files = make(map[string]*zip.File, len(archive.File))
			for _, file := range archive.File {
				a.files[file.Name] = file
			}
		}
	})
	if a.err != nil {
		return nil, a.err
	}
	file := a.files[name]
	if file == nil || file.FileInfo().IsDir() {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return &memoryFile{Reader: bytes.NewReader(data), info: file.FileInfo()}, nil
}

func (a *compressedFS) ReadFile(name string) ([]byte, error) {
	file, err := a.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

var compressedAssets compressedFS

// Assets returns the embedded browser application and release documents.
func Assets() fs.ReadFileFS { return &compressedAssets }
