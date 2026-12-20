package aitranslate

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkingAndAtomicFailure(t *testing.T) {
	source := " \r\n" + strings.Repeat("廣東話\n\n", chunkBytes/2) + "   "
	count := 0
	client := translateFunc(func(_ context.Context, _, text string) (string, error) {
		count++
		if len(text) > chunkBytes || !utf8.ValidString(text) {
			t.Fatal("invalid chunk")
		}
		return text, nil
	})
	got, err := translateChunks(context.Background(), client, "prompt", source, len(source))
	if err != nil || got != source || count < 2 {
		t.Fatal("the original text or whitespace changed across chunk boundaries")
	}
	count = 0
	client = func(_ context.Context, _, text string) (string, error) {
		count++
		if count == 2 {
			return "", errors.New("provider failed")
		}
		return text, nil
	}
	if got, err := translateChunks(context.Background(), client, "prompt", source, len(source)); got != "" || err == nil {
		t.Fatal("partial translation escaped after a backend failure")
	}
}
