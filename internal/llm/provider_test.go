package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExampleConfig(t *testing.T) {
	config, err := readConfig(filepath.Join("..", "..", "config.example.toml"))
	if err != nil {
		t.Fatal(err)
	}
	budget, err := config.WritingBudget()
	if err != nil || budget.MaxInputBytes != 8192 || budget.MaxOutputTokens != 2048 {
		t.Fatalf("unexpected writing budget: %+v, %v", budget, err)
	}
	if config.AI.Provider == "" || config.AI.OpenAI.APIKey != "" || config.AI.DeepSeek.APIKey != "" || config.AI.Codex.APIKey != "" {
		t.Fatal("the sample configuration must not contain API keys")
	}
}

func TestLegacyAISettingsFallback(t *testing.T) {
	const legacy = `[ai_translation]
provider = 'openai'
timeout_seconds = 90
[ai_translation.openai]
model = 'legacy-model'
api_key = 'legacy-test-key'
[ai_writing]
max_input_bytes = 4096
`
	const current = `[ai]
provider = 'deepseek'
[ai.deepseek]
model = 'current-model'
`
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	config, err := readConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if config.AI.Provider != "openai" || config.AI.OpenAI.Model != "legacy-model" || config.AI.TimeoutSeconds != 90 || config.Writing.MaxInputBytes != 4096 {
		t.Fatal("the old section no longer loads as shared AI settings")
	}
	if err := os.WriteFile(path, []byte(legacy+current), 0600); err != nil {
		t.Fatal(err)
	}
	config, err = readConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if config.AI.Provider != "deepseek" || config.AI.DeepSeek.Model != "current-model" || config.Writing.MaxInputBytes != 4096 ||
		config.AI.OpenAI.APIKey != "" || config.AI.TimeoutSeconds != 0 {
		t.Fatal("the shared AI section must override the old section without mixing credentials or defaults")
	}
}

func TestProviderSettingsAndHTTP(t *testing.T) {
	for _, provider := range []string{"openai", "deepseek"} {
		t.Run(provider, func(t *testing.T) {
			const wantKey = "test-key"
			t.Setenv("TEST_TRANSLATION_KEY", wantKey)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer "+wantKey {
					t.Error("unexpected API path or credentials")
				}
				var request struct {
					Model    string
					Messages []struct{ Role, Content string }
					Thinking map[string]string
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Model != "test-model" || len(request.Messages) != 2 {
					t.Error("unexpected chat request", err)
				} else if request.Messages[0].Role != "system" || request.Messages[1].Role != "user" || request.Messages[1].Content != "原文" {
					t.Error("source must be a separate user message")
				}
				if (request.Thinking["type"] == "disabled") != (provider == "deepseek") {
					t.Error("unexpected DeepSeek thinking setting")
				}
				w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"Translation"}}]}`))
			}))
			defer server.Close()

			path := filepath.Join(t.TempDir(), "config.toml")
			config := "[ai]\nprovider = '" + provider + "'\n[ai." + provider + "]\n" +
				"api_key_env = 'TEST_TRANSLATION_KEY'\nmodel = 'test-model'\nbase_url = '" + server.URL + "/v1'"
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			configFile, err := readConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			client, err := configFile.AI.ProviderClient()
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Generate(context.Background(), "Translate politely", []Message{{Role: "user", Content: "原文"}}, Options{})
			if err != nil || got != "Translation" {
				t.Fatalf("translation = %q, %v", got, err)
			}
			if err := os.WriteFile(path, []byte(config+"\napi_key = 'file-key'\n"), 0600); err != nil {
				t.Fatal(err)
			}
			configFile, err = readConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			client, err = configFile.AI.ProviderClient()
			if err != nil || client.(*chatBackend).key != "file-key" {
				t.Fatal("the configured API key must take precedence over the environment")
			}
		})
	}
}

func TestCodexTranslationProtocol(t *testing.T) {
	const setup = `{"id":"init","result":{}}
{"id":"login","result":{"type":"chatgptAuthTokens"}}
{"method":"thread/started","params":{}}
{"id":"thread","result":{"thread":{"id":"test-thread","ephemeral":true}}}
{"id":"turn","result":{"turn":{"id":"test-turn"}}}
`
	const approved = setup + `{"method":"item/completed","params":{"item":{"type":"agentMessage","phase":"commentary","text":"I will translate"}}}
{"method":"item/completed","params":{"item":{"type":"agentMessage","phase":"final_answer","text":"翻譯結果"}}}
{"method":"turn/completed","params":{"turn":{"status":"completed"}}}
`
	var requests bytes.Buffer
	login := &codexLogin{Type: "chatgptAuthTokens", AccessToken: "test-token", AccountID: "test-account"}
	got, err := codexGenerate(&requests, strings.NewReader(approved), "test-model", "/temp", "prompt", "原文", login, nil)
	if err != nil || got != "翻譯結果" {
		t.Fatalf("translation = %q, %v", got, err)
	}
	for _, field := range []string{`"method":"account/login/start"`, `"ephemeral":true`, `"sandbox":"read-only"`, `"approvalPolicy":"never"`, `"text":"原文"`} {
		if !strings.Contains(requests.String(), field) {
			t.Errorf("missing protocol field %s", field)
		}
	}
	const rejected = setup + `{"method":"item/commandExecution/requestApproval","id":"approval","params":{}}` + "\n"
	if got, err := codexGenerate(&requests, strings.NewReader(rejected), "test-model", "/temp", "prompt", "原文", nil, nil); got != "" || err == nil {
		t.Fatal("translation accepted a Codex approval request")
	}
}

func TestWritingStreamsAndTokenLimits(t *testing.T) {
	for _, provider := range []string{"OpenAI", "DeepSeek"} {
		t.Run(provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Stream              bool
					MaxTokens           int `json:"max_tokens"`
					MaxCompletionTokens int `json:"max_completion_tokens"`
					Messages            []Message
				}
				if json.NewDecoder(r.Body).Decode(&request) != nil || !request.Stream || len(request.Messages) != 4 ||
					request.Messages[2].Role != "assistant" || request.Messages[3].Content != "Shorter, please" {
					t.Error("streaming request lost conversation roles")
				}
				if (provider == "OpenAI" && request.MaxCompletionTokens != 1024) ||
					(provider == "DeepSeek" && request.MaxTokens != 1024) {
					t.Error("streaming request omitted its output token budget")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				w.Write([]byte("data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"草\"}}]}\n\n" +
					"data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"稿\"}}]}\n\n" +
					"data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
			}))
			defer server.Close()
			backend, err := newChatBackend(apiSettings{Credentials: Credentials{APIKey: "test"}, Model: "test"}, provider, server.URL, "UNUSED")
			if err != nil {
				t.Fatal(err)
			}
			var streamed strings.Builder
			answer, err := backend.Generate(context.Background(), "Write", []Message{{"user", "Draft a note"}, {"assistant", "First draft"}, {"user", "Shorter, please"}},
				Options{MaxOutputTokens: 1024, Delta: func(piece string) error { streamed.WriteString(piece); return nil }})
			if err != nil || answer != "草稿" || streamed.String() != answer {
				t.Fatalf("unexpected streamed answer %q, %v", answer, err)
			}
		})
	}
	partial := `data: {"choices":[{"index":0,"delta":{"content":"Partial"},"finish_reason":"length"}]}`
	if answer, err := readChatStream(strings.NewReader(partial), func(string) error { return nil }); err == nil || answer != "" {
		t.Fatal("an incomplete draft was marked ready")
	}
}

func TestCodexStreamsFinalAnswerOnly(t *testing.T) {
	const response = `{"id":"init","result":{}}
{"id":"thread","result":{"thread":{"id":"test-thread","ephemeral":true}}}
{"id":"turn","result":{}}
{"method":"item/started","params":{"item":{"type":"agentMessage","phase":"commentary","id":"comment"}}}
{"method":"item/agentMessage/delta","params":{"itemId":"comment","delta":"Do not show"}}
{"method":"item/started","params":{"item":{"type":"agentMessage","phase":"final_answer","id":"answer"}}}
{"method":"item/agentMessage/delta","params":{"itemId":"answer","delta":"draft"}}
{"method":"item/completed","params":{"item":{"type":"agentMessage","phase":"final_answer","id":"answer","text":"draft"}}}
{"method":"turn/completed","params":{"turn":{"status":"completed"}}}
`
	var requests bytes.Buffer
	var streamed strings.Builder
	answer, err := codexGenerate(&requests, strings.NewReader(response), "test", "/temp", "Write", "Source", nil,
		func(piece string) error { streamed.WriteString(piece); return nil })
	if err != nil || answer != "draft" || streamed.String() != answer {
		t.Fatalf("unexpected answer %q, %v", answer, err)
	}
}
