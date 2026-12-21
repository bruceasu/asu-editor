package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const desktopStartupTimeout = 15 * time.Second

var (
	user32             = windows.NewLazySystemDLL("user32.dll")
	enumWindows        = user32.NewProc("EnumWindows")
	getWindowProcessID = user32.NewProc("GetWindowThreadProcessId")
	isWindowVisible    = user32.NewProc("IsWindowVisible")
	getWindowClassName = user32.NewProc("GetClassNameW")
	isIconic           = user32.NewProc("IsIconic")
	showWindowAsync    = user32.NewProc("ShowWindowAsync")
	setForeground      = user32.NewProc("SetForegroundWindow")
	allowForeground    = user32.NewProc("AllowSetForegroundWindow")
)

func chromiumCandidates() []chromiumBrowser {
	var result []chromiumBrowser
	seen := map[string]bool{}
	add := func(name, program, profile string) {
		if program == "" || !filepath.IsAbs(program) {
			return
		}
		info, err := os.Stat(program)
		if err != nil || !info.Mode().IsRegular() {
			return
		}
		key := strings.ToLower(filepath.Clean(program))
		if !seen[key] {
			seen[key] = true
			result = append(result, chromiumBrowser{name: name, path: program, profile: profile})
		}
	}
	if custom := os.Getenv("LORCACHROME"); custom != "" {
		add("Custom Chromium", custom, "Chrome App")
	}
	definitions := []struct{ name, executable, relative, profile string }{
		{"Chrome", "chrome.exe", `Google\Chrome\Application\chrome.exe`, "Chrome App"},
		{"Chromium", "chromium.exe", `Chromium\Application\chrome.exe`, "Chromium App"},
		{"Edge", "msedge.exe", `Microsoft\Edge\Application\msedge.exe`, "Edge App"},
		{"Brave", "brave.exe", `BraveSoftware\Brave-Browser\Application\brave.exe`, "Brave App"},
	}
	for _, browser := range definitions {
		if program, err := exec.LookPath(browser.executable); err == nil {
			if absolute, err := filepath.Abs(program); err == nil {
				add(browser.name, absolute, browser.profile)
			}
		}
		for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			key, err := registry.OpenKey(root, `Software\Microsoft\Windows\CurrentVersion\App Paths\`+browser.executable, registry.QUERY_VALUE)
			if err == nil {
				program, kind, _ := key.GetStringValue("")
				key.Close()
				if kind == registry.EXPAND_SZ {
					program, _ = registry.ExpandString(program)
				}
				add(browser.name, program, browser.profile)
			}
		}
		for _, env := range []string{"LOCALAPPDATA", "PROGRAMFILES", "PROGRAMFILES(X86)"} {
			if base := os.Getenv(env); base != "" {
				add(browser.name, filepath.Join(base, browser.relative), browser.profile)
			}
		}
	}
	return result
}

func runBrowserApp(ctx context.Context, address string, setPID func(uint32)) (bool, error) {
	var failures []error
	for _, browser := range chromiumCandidates() {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		shown, err := runChromiumApp(ctx, browser, address, setPID)
		if shown {
			return true, err
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", browser.name, err))
		}
	}
	if len(failures) == 0 {
		return false, errors.New("no supported Chromium browser found")
	}
	return false, errors.Join(failures...)
}

func runChromiumApp(ctx context.Context, browser chromiumBrowser, address string, setPID func(uint32)) (bool, error) {
	localURL, err := desktopURL(address)
	if err != nil {
		return false, err
	}
	profile, err := desktopProfile(filepath.Join(browser.profile, localURL.Port()))
	if err != nil {
		return false, err
	}
	command := exec.CommandContext(ctx, browser.path, chromiumArgs(address, profile)...)
	if err := command.Start(); err != nil {
		return false, err
	}
	closed := make(chan error, 1)
	go func() { closed <- command.Wait() }()
	deadline := time.NewTimer(desktopStartupTimeout)
	defer deadline.Stop()
	check := time.NewTicker(100 * time.Millisecond)
	defer check.Stop()
	for {
		select {
		case err := <-closed:
			return false, errors.Join(errors.New("browser exited before opening the editor window"), err)
		case <-deadline.C:
			_ = command.Process.Kill()
			<-closed
			return false, errors.New("Chromium App startup timed out")
		case <-check.C:
			pid := uint32(command.Process.Pid)
			if findBrowserWindow(pid) != 0 {
				setPID(pid)
				defer setPID(0)
				return true, <-closed
			}
		}
	}
}

type windowSearch struct {
	pid    uint32
	window uintptr
}

var visitDesktopWindow = syscall.NewCallback(func(hwnd uintptr, search *windowSearch) uintptr {
	var pid uint32
	getWindowProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != search.pid {
		return 1
	}
	if visible, _, _ := isWindowVisible.Call(hwnd); visible != 0 {
		var class [64]uint16
		getWindowClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		name := windows.UTF16ToString(class[:])
		if name == "Chrome_WidgetWin_1" {
			search.window = hwnd
			return 0
		}
	}
	return 1
})

func findBrowserWindow(pid uint32) uintptr {
	search := windowSearch{pid: pid}
	enumWindows.Call(visitDesktopWindow, uintptr(unsafe.Pointer(&search)))
	runtime.KeepAlive(&search)
	return search.window
}

func allowDesktopActivation(pid uint32) {
	if pid != 0 {
		allowForeground.Call(uintptr(pid))
	}
}

func activateDesktop(pid uint32) {
	if pid == 0 {
		return
	}
	if window := findBrowserWindow(pid); window != 0 {
		if minimized, _, _ := isIconic.Call(window); minimized != 0 {
			showWindowAsync.Call(window, 9) // SW_RESTORE
		}
		setForeground.Call(window)
	}
}
