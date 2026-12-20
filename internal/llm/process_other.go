//go:build !windows

package llm

import "os/exec"

func configureCodexProcess(*exec.Cmd) {}
