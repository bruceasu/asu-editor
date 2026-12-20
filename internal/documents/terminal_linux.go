package documents

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/creack/pty"
)

type localPTY struct {
	*os.File
	cmd *exec.Cmd
}

func terminalAvailable() bool { return true }

func builtinTerminalProfiles() []terminalProfile {
	shell := os.Getenv("SHELL")
	if !filepath.IsAbs(shell) {
		shell = "/bin/sh"
	}
	if _, err := os.Stat(shell); err != nil {
		shell = "/bin/sh"
	}
	return []terminalProfile{{ID: "system-shell", Name: "System Shell", Executable: shell, Args: []string{"-i"}}}
}

func startTerminal(profile terminalProfile, dir string, size terminalSize) (terminalProcess, error) {
	cmd := exec.Command(profile.Executable, profile.Args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "TERM=xterm-256color")
	file, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(size.Cols), Rows: uint16(size.Rows)})
	if err != nil {
		return nil, err
	}
	return &localPTY{File: file, cmd: cmd}, nil
}

func (terminal *localPTY) Resize(cols, rows int) error {
	return pty.Setsize(terminal.File, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (terminal *localPTY) Wait(context.Context) (int, error) {
	err := terminal.cmd.Wait()
	return terminal.cmd.ProcessState.ExitCode(), err
}

func (terminal *localPTY) Close() error {
	_ = terminal.cmd.Process.Signal(syscall.SIGHUP)
	if err := terminal.File.Close(); err != nil {
		_ = terminal.cmd.Process.Kill()
		return err
	}
	_ = terminal.cmd.Process.Kill()
	return nil
}
