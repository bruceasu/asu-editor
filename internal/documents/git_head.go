package documents

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"asu-editor/internal/textencoding"
)

func gitHeadDocument(ctx context.Context, path string) (textencoding.Decoded, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return textencoding.Decoded{}, errors.New("Git is unavailable; install it and put it on PATH")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	gitCommand := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, git, args...)
		cmd.Dir = filepath.Dir(path)
		for _, env := range cmd.Environ() {
			key, _, _ := strings.Cut(env, "=")
			if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
				cmd.Env = append(cmd.Env, env)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_OPTIONAL_LOCKS=0", "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1")
		configureToolProcess(cmd)
		return cmd
	}
	prefix, err := gitCommand("rev-parse", "--show-prefix").Output()
	if err != nil {
		if ctx.Err() != nil {
			return textencoding.Decoded{}, ctx.Err()
		}
		return textencoding.Decoded{}, errors.New("Could not find a Git repository for this file")
	}
	repoPath := strings.TrimSuffix(strings.TrimSuffix(string(prefix), "\n"), "\r") + filepath.Base(path)
	cmd := gitCommand("cat-file", "blob", "HEAD:"+repoPath)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return textencoding.Decoded{}, err
	}
	if err := cmd.Start(); err != nil {
		return textencoding.Decoded{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(out, maxDocumentBytes+1))
	if len(data) > maxDocumentBytes || readErr != nil {
		cancel()
	}
	err = cmd.Wait()
	switch {
	case len(data) > maxDocumentBytes:
		return textencoding.Decoded{}, errors.New("file exceeds 16 MiB")
	case readErr != nil:
		return textencoding.Decoded{}, readErr
	case ctx.Err() != nil:
		return textencoding.Decoded{}, ctx.Err()
	case err != nil:
		return textencoding.Decoded{}, errors.New("This file has no version in Git HEAD")
	default:
		return textencoding.Decode(data, "auto")
	}
}
