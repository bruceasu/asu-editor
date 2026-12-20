package llm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type Settings struct {
	Provider       string        `toml:"provider"`
	TimeoutSeconds int           `toml:"timeout_seconds"`
	OpenAI         apiSettings   `toml:"openai"`
	DeepSeek       apiSettings   `toml:"deepseek"`
	Codex          codexSettings `toml:"codex"`
}

type Credentials struct {
	APIKey    string `toml:"api_key"`
	APIKeyEnv string `toml:"api_key_env"`
}

func (c Credentials) key(defaultEnv string) string {
	if key := strings.TrimSpace(c.APIKey); key != "" {
		return key
	}
	return strings.TrimSpace(os.Getenv(c.envName(defaultEnv)))
}

func (c Credentials) envName(defaultEnv string) string {
	if name := strings.TrimSpace(c.APIKeyEnv); name != "" {
		return name
	}
	return defaultEnv
}

type apiSettings struct {
	Credentials
	Model   string `toml:"model"`
	BaseURL string `toml:"base_url"`
}

type codexSettings struct {
	Credentials
	Executable string `toml:"executable"`
	Model      string `toml:"model"`
	AuthFile   string `toml:"auth_file"`
}

type Config struct {
	AI      Settings
	Writing WritingLimits
}

type WritingLimits struct {
	MaxInputBytes   int `toml:"max_input_bytes" json:"maxInputBytes"`
	MaxOutputTokens int `toml:"max_output_tokens" json:"maxOutputTokens"`
}

func LoadConfig() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, errors.New("cannot find ~/.config/asu-editor/config.toml")
	}
	return readConfig(filepath.Join(home, ".config", "asu-editor", "config.toml"))
}

func readConfig(path string) (Config, error) {
	var file struct {
		AI      *Settings     `toml:"ai"`
		Legacy  *Settings     `toml:"ai_translation"`
		Writing WritingLimits `toml:"ai_writing"`
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("set [ai] in ~/.config/asu-editor/config.toml to connect an AI provider")
	}
	if err != nil {
		return Config{}, errors.New("cannot read ~/.config/asu-editor/config.toml")
	}
	if err := toml.Unmarshal(data, &file); err != nil {
		// Parser diagnostics may contain lines with API keys.
		var parseError *toml.DecodeError
		if errors.As(err, &parseError) {
			line, column := parseError.Position()
			return Config{}, fmt.Errorf("invalid config.toml at line %d, column %d", line, column)
		}
		return Config{}, errors.New("invalid config.toml")
	}
	config := Config{Writing: file.Writing}
	section := "ai"
	if file.AI != nil {
		config.AI = *file.AI
	} else if file.Legacy != nil {
		config.AI = *file.Legacy
		section = "ai_translation"
	}
	if config.AI.TimeoutSeconds < 0 || config.AI.TimeoutSeconds > 3600 {
		return Config{}, fmt.Errorf("%s.timeout_seconds must be between 0 and 3600", section)
	}
	return config, nil
}

func (c Config) WritingBudget() (WritingLimits, error) {
	limits := c.Writing
	if limits.MaxInputBytes == 0 {
		limits.MaxInputBytes = 8192
	}
	if limits.MaxOutputTokens == 0 {
		limits.MaxOutputTokens = 2048
	}
	if limits.MaxInputBytes < 2048 || limits.MaxInputBytes > 65536 {
		return WritingLimits{}, errors.New("ai_writing.max_input_bytes must be between 2048 and 65536")
	}
	if limits.MaxOutputTokens < 256 || limits.MaxOutputTokens > 8192 {
		return WritingLimits{}, errors.New("ai_writing.max_output_tokens must be between 256 and 8192")
	}
	return limits, nil
}

func (s Settings) Timeout() time.Duration {
	if s.TimeoutSeconds == 0 {
		return 5 * time.Minute
	}
	return time.Duration(s.TimeoutSeconds) * time.Second
}

func (s Settings) ProviderClient() (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(s.Provider)) {
	case "openai":
		return newChatBackend(s.OpenAI, "OpenAI", "https://api.openai.com/v1", "OPENAI_API_KEY")
	case "deepseek":
		return newChatBackend(s.DeepSeek, "DeepSeek", "https://api.deepseek.com", "DEEPSEEK_API_KEY")
	case "codex", "codex-app-server":
		return newCodexBackend(s.Codex)
	default:
		return nil, errors.New("set ai.provider in config.toml to openai, deepseek, or codex")
	}
}
