package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type codexBackend struct {
	program, model, key string
	login               *codexLogin
}

type codexLogin struct {
	AccessToken string `json:"accessToken"`
	AccountID   string `json:"chatgptAccountId"`
	Type        string `json:"type"`
}

func newCodexBackend(settings codexSettings) (Provider, error) {
	program, err := codexExecutable(strings.TrimSpace(settings.Executable))
	if err != nil {
		return nil, err
	}
	b := &codexBackend{program: program, model: strings.TrimSpace(settings.Model), key: settings.key("ASU_CODEX_API_KEY")}
	if b.key == "" {
		authFile := strings.TrimSpace(settings.AuthFile)
		if authFile == "" {
			codexHome := os.Getenv("CODEX_HOME")
			if codexHome == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return nil, errors.New("cannot find Codex's auth.json")
				}
				codexHome = filepath.Join(home, ".codex")
			}
			authFile = filepath.Join(codexHome, "auth.json")
		}
		b.key, b.login, err = readCodexAuth(authFile)
		if err != nil {
			return nil, err
		}
	}
	if b.key != "" && b.model == "" {
		return nil, errors.New("set the Codex model in config.toml when using an API key")
	}
	return b, nil
}

func codexExecutable(name string) (string, error) {
	if name == "" {
		name = "codex"
		if runtime.GOOS == "windows" {
			if program, err := exec.LookPath("codex.exe"); err == nil {
				return program, nil
			}
			if shim, err := exec.LookPath("codex.cmd"); err == nil {
				// npm installs a native binary next to the package. Launch it directly.
				arch, target := "x64", "x86_64-pc-windows-msvc"
				if runtime.GOARCH == "arm64" {
					arch, target = "arm64", "aarch64-pc-windows-msvc"
				}
				modules := filepath.Join(filepath.Dir(shim), "node_modules")
				for _, root := range []string{filepath.Join(modules, "@openai", "codex", "node_modules"), modules} {
					program := filepath.Join(root, "@openai", "codex-win32-"+arch, "vendor", target, "bin", "codex.exe")
					if _, err := exec.LookPath(program); err == nil {
						return program, nil
					}
				}
			}
		}
	}
	program, err := exec.LookPath(name)
	if err != nil || (runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(program), ".exe")) {
		return "", errors.New("Codex CLI unavailable; set ai.codex.executable to the native Codex executable")
	}
	return filepath.Abs(program)
}

func (b *codexBackend) Generate(ctx context.Context, prompt string, messages []Message, options Options) (string, error) {
	if len(messages) == 0 {
		return "", errors.New("Codex needs at least one user message")
	}
	text := messages[len(messages)-1].Content
	if len(messages) > 1 {
		history, err := json.Marshal(messages)
		if err != nil {
			return "", err
		}
		text = string(history)
		prompt += " The input is a JSON array of recent chat messages. Use earlier messages as context and answer only the last user message."
	}
	// Isolate the translation from project instructions, MCP servers, skills and user hooks.
	home, err := os.MkdirTemp("", "asu-translate-codex-")
	if err != nil {
		return "", errors.New("could not create the temporary Codex workspace")
	}
	defer os.RemoveAll(home)
	args := []string{"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`, "-c", `cli_auth_credentials_store="file"`,
		"--disable", "shell_tool", "--disable", "unified_exec", "--disable", "apps",
		"--disable", "multi_agent", "--disable", "multi_agent_v2", "--disable", "hooks"}
	if b.key != "" {
		args = append(args, "-c", `model_provider="asu_translation"`,
			"-c", `model_providers.asu_translation.name="OpenAI"`,
			"-c", `model_providers.asu_translation.base_url="https://api.openai.com/v1"`,
			"-c", `model_providers.asu_translation.env_key="ASU_TRANSLATION_CODEX_TOKEN"`,
			"-c", `model_providers.asu_translation.wire_api="responses"`)
	}
	command := exec.CommandContext(ctx, b.program, args...)
	configureCodexProcess(command)
	command.Dir = home
	command.Env = append(command.Environ(), "CODEX_HOME="+home, "ASU_TRANSLATION_CODEX_TOKEN="+b.key,
		"OPENAI_API_KEY=", "CODEX_API_KEY=", "DEEPSEEK_API_KEY=")
	command.WaitDelay = 2 * time.Second
	input, err := command.StdinPipe()
	if err != nil {
		return "", errors.New("could not create Codex input pipe")
	}
	defer input.Close()
	output, err := command.StdoutPipe()
	if err != nil {
		return "", errors.New("could not create Codex output pipe")
	}
	defer output.Close()
	if err := command.Start(); err != nil {
		return "", errors.New("could not start the Codex app-server")
	}
	defer func() {
		command.Process.Kill()
		command.Wait()
	}()
	result, err := codexGenerate(input, output, b.model, home, prompt, text, b.login, options.Delta)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return result, err
}

func readCodexAuth(path string) (string, *codexLogin, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", nil, errors.New("Codex needs a file-based login (auth.json) or a configured API key")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxProviderResponse+1))
	var auth struct {
		Key    string `json:"OPENAI_API_KEY"`
		Tokens struct {
			AccessToken string `json:"access_token"`
			AccountID   string `json:"account_id"`
		} `json:"tokens"`
	}
	if err != nil || len(data) > maxProviderResponse || json.Unmarshal(data, &auth) != nil {
		return "", nil, errors.New("could not read Codex auth.json")
	}
	if auth.Tokens.AccessToken != "" && auth.Tokens.AccountID != "" {
		// Pass only the access token to the subprocess. The CLI retains ownership of refresh tokens.
		return "", &codexLogin{AccessToken: auth.Tokens.AccessToken, AccountID: auth.Tokens.AccountID, Type: "chatgptAuthTokens"}, nil
	}
	if auth.Key != "" {
		return auth.Key, nil, nil
	}
	return "", nil, errors.New("Codex auth.json needs a ChatGPT login or OpenAI API key")
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

type codexRPC struct {
	input  *json.Encoder
	output *bufio.Scanner
}

func (rpc codexRPC) send(id string, method string, params any) error {
	message := map[string]any{"method": method}
	if id != "" {
		message["id"] = id
	}
	if params != nil {
		message["params"] = params
	}
	if err := rpc.input.Encode(message); err != nil {
		return errors.New("could not send a request to Codex app-server")
	}
	return nil
}

func (rpc codexRPC) next() (rpcMessage, error) {
	if !rpc.output.Scan() {
		return rpcMessage{}, errors.New("Codex app-server disconnected or exceeded the response limit")
	}
	var message rpcMessage
	if json.Unmarshal(rpc.output.Bytes(), &message) != nil {
		return rpcMessage{}, errors.New("invalid response from Codex app-server")
	}
	if message.Method != "" && len(message.ID) != 0 {
		return rpcMessage{}, errors.New("Codex requested an action outside the writing or translation request")
	}
	return message, nil
}

func (rpc codexRPC) call(id, method string, params any) (json.RawMessage, error) {
	if err := rpc.send(id, method, params); err != nil {
		return nil, err
	}
	for {
		message, err := rpc.next()
		if err != nil {
			return nil, err
		}
		if string(message.ID) != `"`+id+`"` {
			continue
		}
		if len(message.Error) != 0 {
			return nil, errors.New("Codex app-server rejected " + method)
		}
		return message.Result, nil
	}
}

func codexGenerate(input io.Writer, output io.Reader, model, cwd, prompt, text string, login *codexLogin, emit func(string) error) (string, error) {
	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 32<<10), maxProviderResponse)
	rpc := codexRPC{input: json.NewEncoder(input), output: scanner}
	capabilities := map[string]any{"experimentalApi": login != nil}
	if emit == nil {
		capabilities["optOutNotificationMethods"] = []string{"item/agentMessage/delta"}
	}
	if _, err := rpc.call("init", "initialize", map[string]any{
		"clientInfo":   map[string]string{"name": "asu_editor", "title": "ASU Editor", "version": "1.0"},
		"capabilities": capabilities,
	}); err != nil {
		return "", err
	}
	if err := rpc.send("", "initialized", nil); err != nil {
		return "", err
	}
	if login != nil {
		if _, err := rpc.call("login", "account/login/start", login); err != nil {
			return "", errors.New("Codex could not use the ChatGPT login; refresh it in Codex or configure an API key")
		}
	}
	params := map[string]any{
		"cwd": cwd, "baseInstructions": prompt, "developerInstructions": prompt,
		"ephemeral": true, "sandbox": "read-only", "approvalPolicy": "never",
	}
	if model != "" {
		params["model"] = model
	}
	result, err := rpc.call("thread", "thread/start", params)
	if err != nil {
		return "", err
	}
	var thread struct {
		Thread struct {
			ID        string `json:"id"`
			Ephemeral bool   `json:"ephemeral"`
		} `json:"thread"`
	}
	if json.Unmarshal(result, &thread) != nil || thread.Thread.ID == "" || !thread.Thread.Ephemeral {
		return "", errors.New("Codex did not start a temporary thread")
	}
	if err := rpc.send("turn", "turn/start", map[string]any{
		"threadId": thread.Thread.ID,
		"input":    []map[string]string{{"type": "text", "text": text}},
	}); err != nil {
		return "", err
	}
	return rpc.readAnswer(emit)
}

func (rpc codexRPC) readAnswer(emit func(string) error) (string, error) {
	var final, legacy string
	var finalItem string
	for {
		message, err := rpc.next()
		if err != nil {
			return "", err
		}
		if len(message.Error) != 0 || message.Method == "error" {
			return "", errors.New("Codex request failed; check the selected model and Codex credentials")
		}
		switch message.Method {
		case "item/agentMessage/delta":
			var event struct{ ItemID, Delta string }
			if emit != nil && finalItem != "" && json.Unmarshal(message.Params, &event) == nil && event.ItemID == finalItem {
				if err := emit(event.Delta); err != nil {
					return "", err
				}
			}
		case "item/started", "item/completed":
			var event struct {
				Item struct {
					ID, Type, Text, Phase string
				} `json:"item"`
			}
			if json.Unmarshal(message.Params, &event) != nil {
				return "", errors.New("invalid item from Codex app-server")
			}
			switch item := event.Item; item.Type {
			case "userMessage", "reasoning", "plan":
			case "agentMessage":
				if message.Method == "item/started" && item.Phase == "final_answer" {
					finalItem = item.ID
				}
				if message.Method == "item/completed" {
					if item.Phase == "final_answer" {
						final = item.Text
					} else if item.Phase == "" {
						legacy = item.Text
					}
				}
			default:
				return "", errors.New("Codex attempted a tool action outside the writing or translation request")
			}
		case "turn/completed":
			var event struct {
				Turn struct{ Status string } `json:"turn"`
			}
			if json.Unmarshal(message.Params, &event) != nil || event.Turn.Status != "completed" {
				return "", errors.New("Codex did not complete the request; check the model and credentials")
			}
			if final != "" {
				return final, nil
			}
			return legacy, nil
		}
	}
}
