//go:build !windows && !linux

package main

import "context"

func runBrowserApp(context.Context, string, func(uint32)) (bool, error) { return false, nil }
func allowDesktopActivation(uint32)                                     {}
func activateDesktop(uint32)                                            {}
