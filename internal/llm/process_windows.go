package llm

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func configureCodexProcess(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
