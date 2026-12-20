package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const maxProviderResponse = 2 << 20

var chatClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

type chatBackend struct {
	name, endpoint, model, key string
}

func newChatBackend(settings apiSettings, name, defaultURL, defaultEnv string) (Provider, error) {
	model := strings.TrimSpace(settings.Model)
	if model == "" {
		return nil, fmt.Errorf("set the %s model in config.toml", name)
	}
	key := settings.key(defaultEnv)
	if key == "" {
		return nil, fmt.Errorf("set the %s API key in config.toml or %s", name, settings.envName(defaultEnv))
	}
	baseURL := strings.TrimSpace(settings.BaseURL)
	if baseURL == "" {
		baseURL = defaultURL
	}
	endpoint, err := url.Parse(baseURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" || endpoint.RawQuery != "" {
		return nil, fmt.Errorf("invalid %s base_url in config.toml", name)
	}
	host := endpoint.Hostname()
	loopback := host == "localhost" || net.ParseIP(host).IsLoopback()
	if endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && loopback) {
		return nil, fmt.Errorf("%s base_url requires HTTPS, except on loopback", name)
	}
	return &chatBackend{name, endpoint.JoinPath("chat/completions").String(), model, key}, nil
}

func (b *chatBackend) Generate(ctx context.Context, prompt string, messages []Message, options Options) (string, error) {
	stream := options.Delta != nil
	request := map[string]any{
		"model":    b.model,
		"messages": append([]Message{{Role: "system", Content: prompt}}, messages...),
	}
	if stream {
		request["stream"] = true
	}
	if b.name == "DeepSeek" {
		request["thinking"] = map[string]string{"type": "disabled"}
		if options.MaxOutputTokens > 0 {
			request["max_tokens"] = options.MaxOutputTokens
		}
	} else if options.MaxOutputTokens > 0 {
		request["max_completion_tokens"] = options.MaxOutputTokens
	}
	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("invalid %s request configuration", b.name)
	}
	req.Header.Set("Authorization", "Bearer "+b.key)
	req.Header.Set("Content-Type", "application/json")
	response, err := chatClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("could not connect to %s", b.name)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s request failed (HTTP %d)", b.name, response.StatusCode)
	}
	if stream {
		return readChatStream(response.Body, options.Delta)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxProviderResponse+1))
	if err != nil || len(data) > maxProviderResponse {
		return "", fmt.Errorf("could not read the %s translation response", b.name)
	}
	var result struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &result); err != nil || len(result.Choices) != 1 {
		return "", fmt.Errorf("invalid translation response from %s", b.name)
	}
	choice := result.Choices[0]
	if choice.FinishReason != "stop" || choice.Message.Refusal != "" {
		return "", fmt.Errorf("%s did not return a complete translation", b.name)
	}
	return choice.Message.Content, nil
}

func readChatStream(body io.Reader, emit func(string) error) (string, error) {
	reader := &io.LimitedReader{R: body, N: maxProviderResponse + 1}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), maxProviderResponse)
	var output strings.Builder
	var finished bool
	for scanner.Scan() {
		data, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Index        int    `json:"index"`
				FinishReason string `json:"finish_reason"`
				Delta        struct {
					Content string `json:"content"`
					Refusal string `json:"refusal"`
				} `json:"delta"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil || len(chunk.Error) != 0 {
			return "", errors.New("invalid streaming response from the AI provider")
		}
		for _, choice := range chunk.Choices {
			if choice.Index != 0 {
				continue
			}
			if choice.Delta.Refusal != "" || (choice.FinishReason != "" && choice.FinishReason != "stop") {
				return "", errors.New("the AI provider did not return a complete draft")
			}
			if choice.Delta.Content != "" {
				if err := emit(choice.Delta.Content); err != nil {
					return "", err
				}
				output.WriteString(choice.Delta.Content)
			}
			finished = finished || choice.FinishReason == "stop"
		}
	}
	if scanner.Err() != nil || reader.N <= 0 || !finished {
		return "", errors.New("the AI response stream was interrupted")
	}
	return output.String(), nil
}
