package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChromiumCandidatesPreferConfiguredAndChrome(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"custom.exe", "chrome.exe", "msedge.exe", "brave.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LORCACHROME", filepath.Join(dir, "custom.exe"))
	t.Setenv("PATH", dir)
	browsers := chromiumCandidates()
	if len(browsers) < 4 || browsers[0].name != "Custom Chromium" || browsers[1].name != "Chrome" ||
		!strings.EqualFold(browsers[1].path, filepath.Join(dir, "chrome.exe")) {
		t.Fatalf("configured browser and Chrome were not preferred: %+v", browsers)
	}
	indices := map[string]int{}
	for i, browser := range browsers {
		for _, name := range []string{"msedge.exe", "brave.exe"} {
			if strings.EqualFold(browser.path, filepath.Join(dir, name)) {
				indices[name] = i
			}
		}
	}
	if indices["msedge.exe"] == 0 || indices["brave.exe"] == 0 || indices["msedge.exe"] >= indices["brave.exe"] {
		t.Fatalf("Edge and Brave were not found in order: %+v", browsers)
	}
}
