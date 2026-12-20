package documents

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type writeJob struct {
	Path     string
	Revision string
	Data     []byte
	NewFile  bool
}

func checkDestination(job writeJob) (os.FileMode, error) {
	info, err := os.Lstat(job.Path)
	if errors.Is(err, os.ErrNotExist) {
		if job.Revision != "" {
			return 0, errFileChanged
		}
		return 0600, nil
	}
	if err != nil {
		return 0, err
	}
	if job.NewFile {
		return 0, errFileChanged
	}
	if !info.Mode().IsRegular() {
		return 0, errors.New("the destination must be a regular file")
	}
	if job.Revision != "" {
		raw, err := readDocument(job.Path)
		if err != nil {
			return 0, err
		}
		if revision(raw) != job.Revision {
			return 0, errFileChanged
		}
	}
	return info.Mode().Perm(), nil
}

func writeDocument(job writeJob) error {
	if !filepath.IsAbs(job.Path) || len(job.Data) > maxDocumentBytes {
		return errors.New("invalid save request")
	}
	mode, err := checkDestination(job)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(job.Path), ".asu-save-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	if info, err := os.Lstat(job.Path); err == nil {
		if err := preserveFileAccess(job.Path, temp.Name(), info); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_, writeErr := temp.Write(job.Data)
	if err := errors.Join(writeErr, temp.Sync(), temp.Close()); err != nil {
		return err
	}
	if err := os.Chmod(temp.Name(), mode); err != nil {
		return err
	}
	if _, err := checkDestination(job); err != nil {
		return err
	}
	if job.NewFile {
		return renameDocument(temp.Name(), job.Path)
	}
	return os.Rename(temp.Name(), job.Path)
}

func runElevatedWrite(job writeJob) error {
	dir, err := os.MkdirTemp("", "asu-editor-save-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "save.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return runElevatedHelper(exe, path)
}

// FinishElevatedWrite runs the single file write requested by the parent process.
func FinishElevatedWrite(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var job writeJob
	if err := json.NewDecoder(io.LimitReader(f, 2*maxDocumentBytes)).Decode(&job); err != nil {
		return err
	}
	return writeDocument(job)
}
