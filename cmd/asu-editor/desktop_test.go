package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestPreferredDesktopOrderAndFallback(t *testing.T) {
	firstError := errors.New("Chromium could not start")
	var order []string
	first := func() (bool, error) { order = append(order, "chromium"); return false, firstError }
	second := func() (bool, error) { order = append(order, "webview2"); return true, nil }
	shown, err := preferredDesktop(first, second)
	if !shown || err != nil || !reflect.DeepEqual(order, []string{"chromium", "webview2"}) {
		t.Fatalf("fallback = %v, %v; attempts %v", shown, err, order)
	}
	order = nil
	shown, err = preferredDesktop(func() (bool, error) {
		order = append(order, "chromium")
		return true, errors.New("window later closed")
	}, second)
	if !shown || err != nil || !reflect.DeepEqual(order, []string{"chromium"}) {
		t.Fatalf("a window that opened should not launch a fallback: %v, %v; attempts %v", shown, err, order)
	}
	secondError := errors.New("WebView2 could not start")
	shown, err = preferredDesktop(first, func() (bool, error) { return false, secondError })
	if shown || !errors.Is(err, firstError) || !errors.Is(err, secondError) {
		t.Fatalf("both failures should reach system browser fallback: %v, %v", shown, err)
	}
}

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
