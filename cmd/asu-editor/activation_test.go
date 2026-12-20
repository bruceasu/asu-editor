package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestActivationKeyFirstRun(t *testing.T) {
	dir := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", dir)
	case "darwin":
		t.Setenv("HOME", dir)
	default:
		t.Setenv("XDG_CONFIG_HOME", dir)
	}
	first, err := activationKey(true)
	if err != nil || len(first) != 32 {
		t.Fatalf("creating activation key: %v (length %d)", err, len(first))
	}
	reopened, err := activationKey(false)
	if err != nil || !bytes.Equal(first, reopened) {
		t.Fatalf("reading existing activation key: %v", err)
	}
}

func TestActivationQueuesOnlyAuthenticatedLaunches(t *testing.T) {
	const host = "127.0.0.1:4173"
	queue := &activationQueue{}
	key := bytes.Repeat([]byte{1}, 32)
	handler := queue.handler(host, key, http.NotFoundHandler())
	path := filepath.Join(t.TempDir(), "document.md")
	body, err := json.Marshal([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	challenge := strings.Repeat("ab", 16)
	post := func(origin, proof string) int {
		req := httptest.NewRequest(http.MethodPost, "http://"+host+activationRoute, bytes.NewReader(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-ASU-Challenge", challenge)
		req.Header.Set("X-ASU-Proof", proof)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response.Code
	}
	proof := hex.EncodeToString(activationMAC(key, "launch", challenge, body))
	if status := post("", ""); status != http.StatusForbidden {
		t.Fatalf("unsigned request returned %d", status)
	}
	if status := post("http://"+host, proof); status != http.StatusForbidden {
		t.Fatalf("browser-originated request returned %d", status)
	}
	if got := queue.take(); got != "" {
		t.Fatalf("unauthorized request queued %q", got)
	}
	if status := post("", proof); status != http.StatusNoContent {
		t.Fatalf("authenticated request returned %d", status)
	}
	if got := queue.take(); filepath.Clean(got) != path {
		t.Fatalf("got launch path %q, want %q", got, path)
	}
}
