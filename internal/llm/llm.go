package llm

import "context"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Options struct {
	MaxOutputTokens int
	Delta           func(string) error
}

type Provider interface {
	Generate(context.Context, string, []Message, Options) (string, error)
}
