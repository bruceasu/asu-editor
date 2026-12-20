//go:build !windows && !linux

package main

import (
	"context"
	"errors"
)

func runDesktopWindow(context.Context, string, func(uint32)) (bool, error) { return false, nil }
func allowDesktopActivation(uint32)                                        {}
func activateDesktop(uint32)                                               {}
func serveDesktopWindow(string) error {
	return errors.New("desktop window is only available on Windows")
}
