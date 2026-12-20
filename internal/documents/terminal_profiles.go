package documents

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type terminalProfile struct {
	ID                string   `json:"id" toml:"-"`
	Name              string   `json:"name" toml:"name"`
	Executable        string   `json:"executable" toml:"executable"`
	Args              []string `json:"args,omitempty" toml:"args,omitempty"`
	StartingDirectory string   `json:"startingDirectory,omitempty" toml:"starting_directory,omitempty"`
	Custom            bool     `json:"custom,omitempty" toml:"-"`
}

type terminalProfileList struct {
	DefaultProfile    string            `json:"defaultProfile"`
	ConfiguredDefault string            `json:"configuredDefault"`
	Platform          string            `json:"platform"`
	Profiles          []terminalProfile `json:"profiles"`
}

type terminalProfileConfig struct {
	DefaultProfile string                     `toml:"default_profile"`
	Profiles       map[string]terminalProfile `toml:"profiles"`
}

var terminalProfileID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

func readTerminalConfig(path string) ([]byte, terminalProfileConfig, error) {
	var config struct {
		Terminal terminalProfileConfig `toml:"terminal"`
	}
	if path == "" {
		return nil, config.Terminal, nil
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, config.Terminal, nil
	}
	if err != nil {
		return nil, config.Terminal, err
	}
	defer file.Close()
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, config.Terminal, err
	}
	if len(raw) > limit || toml.Unmarshal(raw, &config) != nil {
		return nil, config.Terminal, errors.New("invalid terminal configuration in ~/.config/asu-editor/config.toml")
	}
	return raw, config.Terminal, nil
}

func (profile terminalProfile) validate() error {
	if !terminalProfileID.MatchString(profile.ID) {
		return errors.New("use a profile ID of up to 64 letters, digits, dots, underscores or hyphens, starting with a letter or digit")
	}
	if strings.TrimSpace(profile.Executable) == "" || strings.IndexByte(profile.Executable, 0) >= 0 {
		return errors.New("terminal profile needs an executable")
	}
	if !filepath.IsAbs(profile.Executable) && strings.ContainsAny(profile.Executable, `/\`) {
		return errors.New("use an absolute path or an executable name on PATH")
	}
	if profile.StartingDirectory != "" && (!filepath.IsAbs(profile.StartingDirectory) || strings.IndexByte(profile.StartingDirectory, 0) >= 0) {
		return errors.New("terminal starting_directory must be an absolute directory")
	}
	for _, arg := range profile.Args {
		if strings.IndexByte(arg, 0) >= 0 {
			return errors.New("terminal arguments cannot contain NUL")
		}
	}
	return nil
}

func (config terminalProfileConfig) list(builtins []terminalProfile) (terminalProfileList, error) {
	list := terminalProfileList{Profiles: slices.Clone(builtins), Platform: runtime.GOOS, ConfiguredDefault: config.DefaultProfile}
	ids := make([]string, 0, len(config.Profiles))
	for id := range config.Profiles {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		profile := config.Profiles[id]
		profile.ID = id
		profile.Custom = true
		if err := profile.validate(); err != nil {
			return list, fmt.Errorf("terminal profile %q: %w", id, err)
		}
		if strings.TrimSpace(profile.Name) == "" {
			profile.Name = id
		}
		if index := slices.IndexFunc(list.Profiles, func(current terminalProfile) bool { return current.ID == id }); index >= 0 {
			list.Profiles[index] = profile
		} else {
			list.Profiles = append(list.Profiles, profile)
		}
	}
	if len(list.Profiles) == 0 {
		return list, errors.New("no terminal shells available")
	}
	list.DefaultProfile = config.DefaultProfile
	if list.DefaultProfile == "" || !slices.ContainsFunc(list.Profiles, func(profile terminalProfile) bool { return profile.ID == list.DefaultProfile }) {
		list.DefaultProfile = list.Profiles[0].ID
	}
	return list, nil
}

func (list terminalProfileList) profile(id string) (terminalProfile, error) {
	if id == "" {
		id = list.DefaultProfile
	}
	for _, profile := range list.Profiles {
		if profile.ID == id {
			return profile, nil
		}
	}
	return terminalProfile{}, errors.New("terminal profile is unavailable")
}

func resolveTerminalExecutable(executable string) (string, error) {
	if !filepath.IsAbs(executable) && (filepath.Base(executable) != executable || strings.ContainsAny(executable, `/\`)) {
		return "", errors.New("use an absolute path or an executable name on PATH")
	}
	path, err := exec.LookPath(executable)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(path) {
		return "", errors.New("terminal executable did not resolve to an absolute path")
	}
	return path, nil
}

func (api *fileAPI) terminalProfiles() (terminalProfileList, error) {
	if !terminalAvailable() {
		return terminalProfileList{}, errors.New("terminal is unavailable on this platform")
	}
	_, config, err := readTerminalConfig(api.userConfigPath)
	if err != nil {
		return terminalProfileList{}, err
	}
	return config.list(builtinTerminalProfiles())
}

func (api *fileAPI) serveTerminalProfiles(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var change terminalProfileEdit
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&change); err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		if err := api.editTerminalProfile(change); err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
	}
	list, err := api.terminalProfiles()
	if err != nil {
		apiError(w, http.StatusServiceUnavailable, err)
		return
	}
	jsonResponse(w, http.StatusOK, list)
}
