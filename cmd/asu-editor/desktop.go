package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type chromiumBrowser struct {
	name, path, profile string
}

func preferredDesktop(attempts ...func() (bool, error)) (bool, error) {
	var failures []error
	for _, attempt := range attempts {
		shown, err := attempt()
		if shown {
			return true, nil
		}
		if err != nil {
			failures = append(failures, err)
		}
	}
	return false, errors.Join(failures...)
}

func desktopURL(address string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "http" || parsed.Hostname() != "127.0.0.1" || parsed.User != nil ||
		parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("desktop window requires the ASU Editor loopback URL")
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("invalid ASU Editor desktop port")
	}
	return parsed, nil
}

func desktopProfile(name string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	profile := filepath.Join(base, "ASU Editor", name)
	return profile, os.MkdirAll(profile, 0700)
}

func chromiumArgs(address, profile string) []string {
	return []string{"--app=" + address, "--user-data-dir=" + profile,
		"--no-first-run", "--no-default-browser-check", "--disable-background-mode"}
}

func shutdownServer(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		_ = server.Close()
	}
}
