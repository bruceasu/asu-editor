package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const Protocol = "asu-plugin-v1"
const RequestLimit = 128 << 20
const ResultLimit = 128 << 20

type boundedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, errors.New("plugin output is too large")
	}
	return b.Buffer.Write(p)
}

type Command struct {
	Plugin        string            `json:"plugin"`
	ID            string            `json:"id"`
	Label         string            `json:"label"`
	Binding       string            `json:"binding,omitempty"`
	Menu          string            `json:"menu,omitempty"`
	Workflow      string            `json:"workflow"`
	Input         string            `json:"input"`
	Result        string            `json:"result"`
	Options       map[string]string `json:"options,omitempty"`
	OptionLabel   string            `json:"optionLabel,omitempty"`
	DefaultOption string            `json:"defaultOption,omitempty"`
	Language      string            `json:"language,omitempty"`
	Driver        string            `json:"driver,omitempty"`
	Schemes       []string          `json:"schemes,omitempty"`
	Query         *QueryTemplate    `json:"query,omitempty"`
	Format        string            `json:"format,omitempty"`
	DocumentPath  bool              `json:"documentPath,omitempty"`
}

type QueryTemplate struct {
	Label          string            `json:"label"`
	Address        string            `json:"address"`
	WindowsAddress string            `json:"windowsAddress,omitempty"`
	Extension      string            `json:"extension"`
	Comment        string            `json:"comment"`
	Examples       map[string]string `json:"examples"`
	Affected       bool              `json:"affected,omitempty"`
	File           bool              `json:"file,omitempty"`
	Database       bool              `json:"database,omitempty"`
}

type Scope struct {
	Workspace string `json:"workspace"`
	Source    string `json:"source,omitempty"`
	Config    string `json:"config,omitempty"`
	ConfigDir string `json:"configDir,omitempty"`
}

type Request struct {
	Protocol string          `json:"protocol"`
	Plugin   string          `json:"plugin"`
	Command  string          `json:"command"`
	Input    json.RawMessage `json:"input"`
	Context  Scope           `json:"context"`
}

type Result struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type Reply struct {
	Protocol string  `json:"protocol"`
	Result   *Result `json:"result,omitempty"`
	Error    string  `json:"error,omitempty"`
}

type FileResult struct {
	Path string `json:"path"`
	Name string `json:"name"`
	MIME string `json:"mime"`
}

type Registry struct {
	Bundled fs.FS
}

func (registry Registry) Commands() []Command {
	ids := make(map[string]bool)
	if registry.Bundled != nil {
		for _, entry := range listDirectories(registry.Bundled, "plugins") {
			ids[entry] = true
		}
	}
	if dir, err := root(); err == nil {
		for _, entry := range listDirectories(os.DirFS(dir), ".") {
			ids[entry] = true
		}
	}
	result := []Command{}
	names := make([]string, 0, len(ids))
	for id := range ids {
		names = append(names, id)
	}
	sort.Strings(names)
	for _, id := range names {
		spec, _, err := registry.commandManifest(id)
		if err != nil {
			continue
		}
		for _, command := range spec.Commands {
			command.Plugin = id
			result = append(result, command)
		}
	}
	return result
}

func listDirectories(files fs.FS, dir string) []string {
	entries, _ := fs.ReadDir(files, dir)
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func (registry Registry) commandManifest(id string) (manifest, string, error) {
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		return manifest{}, "", errors.New("invalid plugin ID")
	}
	dir, err := root()
	if err != nil {
		return manifest{}, "", err
	}
	installedDir, spec, err := readManifest(dir, id)
	switch {
	case err == nil && spec.Protocol != "":
		if spec.Adapter {
			if registry.Bundled == nil {
				return manifest{}, "", errors.New("plugin does not provide a protocol executable")
			}
			if _, err := fs.Stat(registry.Bundled, path.Join("plugins", id, "plugin.json")); err != nil {
				return manifest{}, "", errors.New("plugin does not provide a protocol executable")
			}
		} else if _, err := resolveTarget(installedDir, id, runtime.GOOS+"-"+runtime.GOARCH, spec); err != nil {
			return manifest{}, "", err
		}
		return spec, installedDir, validateCommands(spec)
	case err == nil && spec.TextTool != nil:
		target, err := resolveTarget(installedDir, id, runtime.GOOS+"-"+runtime.GOARCH, spec)
		if err != nil {
			return manifest{}, "", err
		}
		spec.Protocol = Protocol
		spec.Adapter = true
		spec.Commands = []Command{{
			ID: "legacy-text", Label: target.TextTool.Label, Binding: "plugin:" + id,
			Menu: "text-tools", Workflow: "text", Input: "text", Result: "text", Options: target.TextTool.Options,
		}}
		return spec, installedDir, nil
	case err != nil && !errors.Is(err, ErrUnavailable):
		return manifest{}, "", err
	}
	if registry.Bundled != nil {
		if raw, readErr := fs.ReadFile(registry.Bundled, path.Join("plugins", id, "plugin.json")); readErr == nil {
			if err := json.Unmarshal(raw, &spec); err != nil {
				return manifest{}, "", err
			}
			return spec, installedDir, validateCommands(spec)
		}
	}
	return manifest{}, "", ErrUnavailable
}

func validateCommands(spec manifest) error {
	if spec.Protocol != Protocol || len(spec.Commands) == 0 {
		return errors.New("unsupported plugin command protocol")
	}
	seen := make(map[string]bool)
	for _, command := range spec.Commands {
		if command.ID == "" || seen[command.ID] || command.Label == "" || !validCommand(command) {
			return errors.New("invalid plugin command declaration")
		}
		seen[command.ID] = true
	}
	return nil
}

func validCommand(command Command) bool {
	switch command.Workflow {
	case "text":
		return command.Input == "text" && command.Result == "text"
	case "compare":
		return command.Input == "comparison" && command.Result == "diff"
	case "outline":
		return command.Input == "document" && command.Result == "symbols"
	case "database":
		return command.Input == "query" && command.Result == "table" && command.Driver != "" && len(command.Schemes) > 0
	case "context":
		return command.Input == "document" && command.Result == "document"
	case "export":
		return command.Input == "document" && command.Result == "file"
	case "command":
		return (command.Input == "none" || command.Input == "text" || command.Input == "document") &&
			(command.Result == "text" || command.Result == "file" || command.Result == "table")
	default:
		return false
	}
}

func (registry Registry) Command(plugin, id string) (Command, error) {
	spec, _, err := registry.commandManifest(plugin)
	if err != nil {
		return Command{}, err
	}
	for _, command := range spec.Commands {
		if command.ID == id {
			command.Plugin = plugin
			return command, nil
		}
	}
	return Command{}, fmt.Errorf("plugin command %s/%s is unavailable", plugin, id)
}

func (registry Registry) Run(ctx context.Context, plugin, id string, input any, scope Scope, configure func(*exec.Cmd)) (Result, error) {
	spec, dir, err := registry.commandManifest(plugin)
	if err != nil {
		return Result{}, err
	}
	var command Command
	for _, candidate := range spec.Commands {
		if candidate.ID == id {
			command = candidate
			break
		}
	}
	if command.ID == "" {
		return Result{}, fmt.Errorf("plugin command %s/%s is unavailable", plugin, id)
	}
	var executable string
	var args []string
	if spec.Adapter {
		executable, args, err = adapterExecutable()
	} else {
		var target Target
		target, err = resolveTarget(dir, plugin, runtime.GOOS+"-"+runtime.GOARCH, spec)
		executable = target.Executable
		scope.ConfigDir = target.ConfigDir
		scope.Config = ""
	}
	if err != nil {
		return Result{}, err
	}
	if !command.DocumentPath {
		scope.Source = ""
	}
	if scope.Workspace == "" {
		return Result{}, errors.New("plugin workspace is required")
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return Result{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return Result{}, errors.New("plugin input must be a JSON object")
	}
	if fields == nil {
		raw = json.RawMessage("{}")
	}
	if command.Input == "text" && len(command.Options) > 0 {
		var option string
		if supplied, ok := fields["option"]; ok {
			if json.Unmarshal(supplied, &option) != nil {
				return Result{}, errors.New("select an option for this plugin command")
			}
		} else if command.DefaultOption != "" {
			option = command.DefaultOption
			if fields == nil {
				fields = make(map[string]json.RawMessage)
			}
			fields["option"], _ = json.Marshal(option)
			raw, err = json.Marshal(fields)
			if err != nil {
				return Result{}, err
			}
		}
		if _, found := command.Options[option]; !found {
			return Result{}, errors.New("unsupported plugin option")
		}
	}
	payload, err := json.Marshal(Request{Protocol: Protocol, Plugin: plugin, Command: id, Input: raw, Context: scope})
	if err != nil || len(payload) > RequestLimit {
		return Result{}, errors.New("plugin request is too large or invalid")
	}
	ctx, cancel := context.WithTimeout(ctx, 70*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = filepath.Dir(executable)
	if spec.Adapter {
		pluginsDir, err := root()
		if err != nil {
			return Result{}, err
		}
		pluginsDir, err = filepath.Abs(pluginsDir)
		if err != nil {
			return Result{}, err
		}
		cmd.Env = append(cmd.Environ(), "ASU_PLUGINS_DIR="+pluginsDir)
	}
	cmd.Stdin = bytes.NewReader(payload)
	cmd.WaitDelay = time.Second
	if configure != nil {
		configure(cmd)
	}
	output := boundedBuffer{limit: ResultLimit}
	diagnostic := boundedBuffer{limit: 8192}
	cmd.Stdout, cmd.Stderr = &output, &diagnostic
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if message := strings.TrimSpace(diagnostic.String()); message != "" {
			return Result{}, errors.New(message)
		}
		return Result{}, err
	}
	var reply Reply
	if err := json.Unmarshal(output.Bytes(), &reply); err != nil || reply.Protocol != Protocol {
		return Result{}, errors.New("plugin returned an invalid protocol response")
	}
	if reply.Error != "" && reply.Result == nil {
		return Result{}, errors.New(reply.Error)
	}
	if reply.Result == nil || reply.Error != "" || reply.Result.Type != command.Result || len(reply.Result.Data) == 0 {
		return Result{}, errors.New("plugin returned an unexpected result type")
	}
	return *reply.Result, nil
}

func adapterExecutable() (string, []string, error) {
	host, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	name := "asu-plugin-tool"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	worker := filepath.Join(filepath.Dir(host), "plugins", name)
	if info, err := os.Stat(worker); err == nil && info.Mode().IsRegular() {
		abs, err := filepath.Abs(worker)
		return abs, nil, err
	}
	// Source builds use the same worker through the executable's CLI entry.
	return host, []string{"--plugin-worker"}, nil
}
