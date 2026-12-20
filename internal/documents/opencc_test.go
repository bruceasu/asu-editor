package documents

import (
	"testing"

	"asu-editor/internal/plugins"
)

func TestResolveOpenCCPrecedence(t *testing.T) {
	t.Setenv("ASU_OPENCC", "")
	t.Setenv("ASU_OPENCC_CONFIG_DIR", "")
	locate := func(id string) (plugins.Target, error) {
		if id != "opencc" {
			t.Fatalf("unexpected plugin ID %q", id)
		}
		return plugins.Target{Executable: "portable-opencc", ConfigDir: "portable-config"}, nil
	}
	lookPath := func(program string) (string, error) { return "resolved-" + program, nil }
	target, err := resolveOpenCC(locate, lookPath)
	if err != nil || target.Executable != "portable-opencc" || target.ConfigDir != "portable-config" {
		t.Fatalf("expected portable plugin before PATH, got %+v (%v)", target, err)
	}
	target, err = resolveOpenCC(func(string) (plugins.Target, error) { return plugins.Target{}, plugins.ErrUnavailable }, lookPath)
	if err != nil || target.Executable != "resolved-opencc" {
		t.Fatalf("expected PATH fallback, got %+v (%v)", target, err)
	}
	t.Setenv("ASU_OPENCC", "chosen-opencc")
	t.Setenv("ASU_OPENCC_CONFIG_DIR", "chosen-config")
	target, err = resolveOpenCC(locate, lookPath)
	if err != nil || target.Executable != "resolved-chosen-opencc" || target.ConfigDir != "chosen-config" {
		t.Fatalf("expected explicit overrides before portable plugin, got %+v (%v)", target, err)
	}
}
