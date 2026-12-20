package documents

import (
	"context"
	"testing"
)

func TestParseSourceSymbols(t *testing.T) {
	tags := "child\tdocument.cpp\t9;\"\tfunction\tline:9\n" +
		"!_TAG_FILE_FORMAT\t2\t/extended format/\n" +
		"Parent\tdocument.cpp\t2;\"\tkind:class\n" +
		"outside\tdocument.cpp\t20;\"\tv\n" +
		"invalid\tdocument.cpp\t/^pattern$/;\"\tx\n"
	got := parseSourceSymbols(tags, 10)
	want := []sourceSymbol{{Name: "Parent", Kind: "class", Line: 2}, {Name: "child", Kind: "function", Line: 9}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("unexpected symbols: %+v", got)
	}
}

func TestNativeToolRejectsUnregisteredOptions(t *testing.T) {
	for _, req := range []nativeToolRequest{
		{Action: "sort", Option: "--output=other-file"},
		{Action: "symbols", Option: "../../some-program"},
		{Action: "diff", Baseline: "binary\x00data"},
		{Action: "unregistered"},
	} {
		if _, err := runNativeTextTool(context.Background(), req); err == nil {
			t.Fatalf("expected native tool request to be rejected: %+v", req)
		}
	}
}
