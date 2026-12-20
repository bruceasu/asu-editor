package aiwrite

import (
	"strings"
	"testing"
)

func TestWritingContextKeepsOnlyRecentTurns(t *testing.T) {
	request := Request{Action: "custom", Instruction: "Say it more clearly", Excerpt: "selected text", History: []Turn{
		{Request: "oldest", Draft: "discard this"},
		{Request: "earlier", Draft: "a previous draft"},
		{Request: "middle", Draft: "another draft"},
		{Request: "recent", Draft: "newest draft"},
	}}
	messages, err := prepare(request, 8192)
	if err != nil || len(messages) != 7 || messages[0].Content != "earlier" || !strings.Contains(messages[6].Content, "selected text") {
		t.Fatalf("wrong recent context: %+v, %v", messages, err)
	}
	request.Excerpt = ""
	messages, err = prepare(request, 8192)
	if err != nil || strings.Contains(messages[len(messages)-1].Content, "document_excerpt") {
		t.Fatalf("a follow-up without an excerpt should not send document text: %+v, %v", messages, err)
	}
}

func TestWritingBudgetRejectsOversizedInputAndDropsOlderHistory(t *testing.T) {
	large := strings.Repeat("段落\n", 1200)
	request := Request{Action: "rewrite", Excerpt: large}
	if _, err := prepare(request, 4096); err == nil {
		t.Fatal("an oversized excerpt reached the provider")
	}
	request.Excerpt = "要改的段落"
	request.History = []Turn{{Request: "old", Draft: large}, {Request: "new", Draft: "最新草稿"}}
	messages, err := prepare(request, 4096)
	if err != nil || len(messages) != 3 || messages[0].Content != "new" {
		t.Fatalf("expected only the most recent pair: %+v, %v", messages, err)
	}
	request.Excerpt = ""
	request.History = request.History[:1]
	if _, err := prepare(request, 4096); err == nil {
		t.Fatal("a follow-up silently lost the draft it refers to")
	}
}

func TestSuggestionsUseDocumentAndInterfaceLanguages(t *testing.T) {
	request := Request{Action: "suggest", Excerpt: "def greet(name):\n    return name", Language: "python", Locale: "zh-Hant"}
	messages, err := prepare(request, 8192)
	if err != nil || len(messages) != 1 || !strings.Contains(messages[0].Content, `"language":"python"`) ||
		!strings.Contains(messages[0].Content, `"response_language":"Traditional Chinese"`) ||
		!strings.Contains(messages[0].Content, "def greet") {
		t.Fatalf("suggestion context missing language or source: %+v, %v", messages, err)
	}
	request.Language = "unexpected instructions"
	if _, err := prepare(request, 8192); err == nil {
		t.Fatal("unsupported language was accepted")
	}
	request.Language, request.Excerpt = "python", "  "
	if _, err := prepare(request, 8192); err == nil {
		t.Fatal("empty suggestion source was accepted")
	}
}
