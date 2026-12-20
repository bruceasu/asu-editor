package documents

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/UserExistsError/conpty"
	"golang.org/x/sys/windows"
)

type localPTY struct {
	*conpty.ConPty
	waitMu sync.Mutex
	mu     sync.Mutex
	closed bool
}

func terminalAvailable() bool { return conpty.IsConPtyAvailable() }

func builtinTerminalProfiles() []terminalProfile {
	system, _ := windows.GetSystemDirectory()
	profiles := []terminalProfile{}
	add := func(id, name string, args []string, candidates ...string) {
		for _, candidate := range candidates {
			if executable, err := resolveTerminalExecutable(candidate); err == nil {
				profiles = append(profiles, terminalProfile{ID: id, Name: name, Executable: executable, Args: args})
				return
			}
		}
	}
	add("powershell7", "PowerShell 7", []string{"-NoLogo"}, "pwsh.exe",
		filepath.Join(os.Getenv("ProgramFiles"), "PowerShell", "7", "pwsh.exe"))
	add("powershell", "Windows PowerShell 5.1", []string{"-NoLogo"},
		filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "powershell.exe")
	add("cmd", "Command Prompt", nil, filepath.Join(system, "cmd.exe"), "cmd.exe")

	var gitBashPaths []string
	if git, err := exec.LookPath("git.exe"); err == nil && filepath.IsAbs(git) {
		gitBashPaths = append(gitBashPaths, filepath.Join(filepath.Dir(filepath.Dir(git)), "bin", "bash.exe"))
	}
	for _, name := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if root := os.Getenv(name); root != "" {
			gitBashPaths = append(gitBashPaths, filepath.Join(root, "Git", "bin", "bash.exe"))
			if name == "LOCALAPPDATA" {
				gitBashPaths = append(gitBashPaths, filepath.Join(root, "Programs", "Git", "bin", "bash.exe"))
			}
		}
	}
	add("git-bash", "Git Bash", []string{"--login", "-i"}, gitBashPaths...)
	if executable := installedWSL(); executable != "" {
		add("wsl", "WSL", nil, executable)
	}
	return profiles
}

var installedWSL = sync.OnceValue(func() string {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return ""
	}
	executable, err := resolveTerminalExecutable(filepath.Join(system, "wsl.exe"))
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	probe := exec.CommandContext(ctx, executable, "--list", "--quiet")
	configureToolProcess(probe)
	output, err := probe.Output()
	// wsl.exe can write the list as UTF-16LE when stdout is redirected.
	if err != nil || len(bytes.Trim(output, "\x00\xff\xfe\r\n \t")) == 0 {
		return ""
	}
	return executable
})

func startTerminal(profile terminalProfile, dir string, size terminalSize) (terminalProcess, error) {
	commandLine := windows.ComposeCommandLine(append([]string{profile.Executable}, profile.Args...))
	options := []conpty.ConPtyOption{conpty.ConPtyWorkDir(dir), conpty.ConPtyDimensions(size.Cols, size.Rows)}
	if strings.EqualFold(filepath.Base(profile.Executable), "bash.exe") {
		options = append(options, conpty.ConPtyEnv(append(os.Environ(), "CHERE_INVOKING=1")))
	}
	pty, err := conpty.Start(commandLine, options...)
	if err != nil {
		return nil, err
	}
	return &localPTY{ConPty: pty}, nil
}

func (terminal *localPTY) Wait(ctx context.Context) (int, error) {
	terminal.waitMu.Lock()
	defer terminal.waitMu.Unlock()
	if terminal.closed {
		return -1, os.ErrClosed
	}
	code, err := terminal.ConPty.Wait(ctx)
	return int(code), err
}

func (terminal *localPTY) Resize(cols, rows int) error {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	if terminal.closed {
		return os.ErrClosed
	}
	return terminal.ConPty.Resize(cols, rows)
}

func (terminal *localPTY) Close() error {
	terminal.waitMu.Lock()
	defer terminal.waitMu.Unlock()
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	terminal.closed = true
	return terminal.ConPty.Close()
}
