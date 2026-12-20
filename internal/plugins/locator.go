package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrUnavailable marks a plugin whose manifest or native payload is absent for this platform.
var ErrUnavailable = errors.New("plugin unavailable")

type Target struct {
	Executable string    `json:"executable"`
	ConfigDir  string    `json:"configDir,omitempty"`
	TextTool   *TextTool `json:"-"`
}

const TextToolProtocol = "asu-text-tool-v1"

type TextTool struct {
	ID       string            `json:"id"`
	Protocol string            `json:"protocol"`
	Label    string            `json:"label"`
	Options  map[string]string `json:"options,omitempty"`
}

type manifest struct {
	Schema    int               `json:"schema"`
	ID        string            `json:"id"`
	Platforms map[string]Target `json:"platforms"`
	TextTool  *TextTool         `json:"textTool,omitempty"`
	Protocol  string            `json:"protocol,omitempty"`
	Adapter   bool              `json:"adapter,omitempty"`
	Commands  []Command         `json:"commands,omitempty"`
}

// Locate reads a manifest next to the host executable or under ASU_PLUGINS_DIR.
// The caller chooses the supported plugin ID and controls the process arguments.
func Locate(id string) (Target, error) {
	dir, err := root()
	if err != nil {
		return Target{}, err
	}
	return locate(dir, id, runtime.GOOS+"-"+runtime.GOARCH)
}

func root() (string, error) {
	dir := os.Getenv("ASU_PLUGINS_DIR")
	if dir == "" {
		executable, err := os.Executable()
		if err != nil {
			return "", err
		}
		executable, err = filepath.EvalSymlinks(executable)
		if err != nil {
			return "", err
		}
		dir = filepath.Join(filepath.Dir(executable), "plugins")
	}
	return dir, nil
}

// TextTools returns the compatible installed text transforms.
func TextTools() ([]TextTool, error) {
	dir, err := root()
	if err != nil {
		return nil, err
	}
	tools := []TextTool{}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return tools, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		target, err := Locate(entry.Name())
		if err == nil && target.TextTool != nil {
			tools = append(tools, *target.TextTool)
		}
	}
	return tools, nil
}

func locate(root, id, platform string) (Target, error) {
	dir, spec, err := readManifest(root, id)
	if err != nil {
		return Target{}, err
	}
	return resolveTarget(dir, id, platform, spec)
}

func readManifest(root, id string) (string, manifest, error) {
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		return "", manifest{}, errors.New("invalid plugin ID")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", manifest{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", manifest{}, lookupError(err)
	}
	dir, err := containedPath(root, id)
	if err != nil {
		return "", manifest{}, lookupError(err)
	}
	manifestPath, err := containedPath(dir, "plugin.json")
	if err != nil {
		return "", manifest{}, lookupError(err)
	}
	if err := checkKind(manifestPath, false); err != nil {
		return "", manifest{}, err
	}
	file, err := os.Open(manifestPath)
	if err != nil {
		return "", manifest{}, lookupError(err)
	}
	defer file.Close()
	var spec manifest
	if err := json.NewDecoder(io.LimitReader(file, 32<<10)).Decode(&spec); err != nil {
		return "", manifest{}, fmt.Errorf("%s plugin manifest: %w", id, err)
	}
	if spec.Schema != 1 || spec.ID != id {
		return "", manifest{}, fmt.Errorf("%s plugin manifest has an unsupported schema or ID", id)
	}
	return dir, spec, nil
}

func resolveTarget(dir, id, platform string, spec manifest) (Target, error) {
	platformSpec, ok := spec.Platforms[platform]
	if !ok {
		return Target{}, fmt.Errorf("%w: %s has no entry for %s", ErrUnavailable, id, platform)
	}
	executable, err := containedPath(dir, platformSpec.Executable)
	if err != nil {
		return Target{}, lookupError(err)
	}
	if err := checkKind(executable, false); err != nil {
		return Target{}, err
	}
	target := Target{Executable: executable}
	if tool := spec.TextTool; tool != nil {
		if tool.Protocol != TextToolProtocol || strings.TrimSpace(tool.Label) == "" || len(tool.Label) > 200 || len(tool.Options) > 32 {
			return Target{}, fmt.Errorf("%s has invalid text tool metadata", id)
		}
		for option, label := range tool.Options {
			if strings.TrimSpace(option) == "" || len(option) > 64 || strings.TrimSpace(label) == "" || len(label) > 200 {
				return Target{}, fmt.Errorf("%s has an invalid text tool option", id)
			}
		}
		tool.ID = id
		target.TextTool = tool
	}
	if platformSpec.ConfigDir != "" {
		configDir, err := containedPath(dir, platformSpec.ConfigDir)
		if err != nil {
			return Target{}, lookupError(err)
		}
		if err := checkKind(configDir, true); err != nil {
			return Target{}, err
		}
		target.ConfigDir = configDir
	}
	return target, nil
}

func containedPath(root, name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("plugin path must be relative to its directory: %q", name)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, name))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("plugin path leaves its directory: %q", name)
	}
	return resolved, nil
}

func checkKind(path string, directory bool) error {
	info, err := os.Stat(path)
	if err != nil {
		return lookupError(err)
	}
	if (directory && info.IsDir()) || (!directory && info.Mode().IsRegular()) {
		return nil
	}
	return fmt.Errorf("unexpected file type in plugin: %s", path)
}

func lookupError(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return err
}
