//go:build !linux && !windows

package documents

import "errors"

func terminalAvailable() bool { return false }

func builtinTerminalProfiles() []terminalProfile { return nil }

func startTerminal(terminalProfile, string, terminalSize) (terminalProcess, error) {
	return nil, errors.New("terminal is unavailable on this platform")
}
