//go:build !windows

package documents

import "os/exec"

func configureToolProcess(*exec.Cmd) {}
