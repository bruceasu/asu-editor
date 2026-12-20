package main

import (
	"strings"
	"testing"
)

func TestDesktopAppOnlyAcceptsLocalEditorURL(t *testing.T) {
	for _, address := range []string{"https://127.0.0.1:4173", "http://localhost:4173", "http://127.0.0.1:0", "http://127.0.0.1:4173/path"} {
		if _, err := desktopURL(address); err == nil {
			t.Errorf("accepted %q", address)
		}
	}
	if _, err := desktopURL("http://127.0.0.1:4173"); err != nil {
		t.Fatal(err)
	}
	args := chromiumArgs("http://127.0.0.1:4173", "profile directory")
	if !strings.HasPrefix(args[0], "--app=") || args[1] != "--user-data-dir=profile directory" {
		t.Fatalf("wrong app arguments: %v", args)
	}
}
