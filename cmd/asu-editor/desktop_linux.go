package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func chromiumCandidates() []chromiumBrowser {
	var result []chromiumBrowser
	seen := map[string]bool{}
	add := func(name, program, profile string) {
		if program == "" {
			return
		}
		absolute, err := filepath.Abs(program)
		if err != nil {
			return
		}
		info, err := os.Stat(absolute)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 || seen[absolute] {
			return
		}
		seen[absolute] = true
		result = append(result, chromiumBrowser{name: name, path: absolute, profile: profile})
	}
	if custom := os.Getenv("LORCACHROME"); custom != "" {
		add("Custom Chromium", custom, "Chrome App")
	}
	for _, candidate := range []struct{ name, executable, profile string }{
		{"Chrome", "google-chrome-stable", "Chrome App"},
		{"Chrome", "google-chrome", "Chrome App"},
		{"Chromium", "chromium", "Chromium App"},
		{"Chromium", "chromium-browser", "Chromium App"},
		{"Edge", "microsoft-edge-stable", "Edge App"},
		{"Edge", "microsoft-edge", "Edge App"},
		{"Brave", "brave-browser", "Brave App"},
		{"Brave", "brave", "Brave App"},
	} {
		if program, err := exec.LookPath(candidate.executable); err == nil {
			add(candidate.name, program, candidate.profile)
		}
	}
	return result
}

func runDesktopWindow(ctx context.Context, address string, setPID func(uint32)) (bool, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false, nil
	}
	localURL, err := desktopURL(address)
	if err != nil {
		return false, err
	}
	var failures []error
	for _, browser := range chromiumCandidates() {
		profile, err := desktopProfile(filepath.Join(browser.profile, localURL.Port()))
		if err != nil {
			failures = append(failures, err)
			continue
		}
		command := exec.CommandContext(ctx, browser.path, chromiumArgs(address, profile)...)
		if err := command.Start(); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", browser.name, err))
			continue
		}
		closed := make(chan error, 1)
		go func() { closed <- command.Wait() }()
		timer := time.NewTimer(time.Second)
		select {
		case err := <-closed:
			timer.Stop()
			failures = append(failures, fmt.Errorf("%s: %w", browser.name, errors.Join(errors.New("browser exited before opening an app window"), err)))
		case <-timer.C:
			setPID(uint32(command.Process.Pid))
			defer setPID(0)
			<-closed
			return true, nil
		}
	}
	if len(failures) == 0 {
		return false, nil
	}
	return false, errors.Join(failures...)
}

func allowDesktopActivation(uint32) {}
func activateDesktop(uint32)        {}
func serveDesktopWindow(string) error {
	return errors.New("WebView2 is only available on Windows")
}
