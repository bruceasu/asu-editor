package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const desktopStartupTimeout = 15 * time.Second

var (
	user32             = windows.NewLazySystemDLL("user32.dll")
	registerClass      = user32.NewProc("RegisterClassW")
	createWindow       = user32.NewProc("CreateWindowExW")
	defaultWindowProc  = user32.NewProc("DefWindowProcW")
	destroyWindow      = user32.NewProc("DestroyWindow")
	showWindow         = user32.NewProc("ShowWindow")
	postQuitMessage    = user32.NewProc("PostQuitMessage")
	getMessage         = user32.NewProc("GetMessageW")
	translateMessage   = user32.NewProc("TranslateMessage")
	dispatchMessage    = user32.NewProc("DispatchMessageW")
	enumWindows        = user32.NewProc("EnumWindows")
	getWindowProcessID = user32.NewProc("GetWindowThreadProcessId")
	isWindowVisible    = user32.NewProc("IsWindowVisible")
	getWindowClassName = user32.NewProc("GetClassNameW")
	isIconic           = user32.NewProc("IsIconic")
	showWindowAsync    = user32.NewProc("ShowWindowAsync")
	setForeground      = user32.NewProc("SetForegroundWindow")
	allowForeground    = user32.NewProc("AllowSetForegroundWindow")
)

func runDesktopWindow(ctx context.Context, address string, setPID func(uint32)) (bool, error) {
	return preferredDesktop(
		func() (bool, error) {
			shown, err := runChromiumApps(ctx, address, setPID)
			if !shown {
				log.Printf("Chromium App unavailable (%v). Trying WebView2.", err)
			}
			return shown, err
		},
		func() (bool, error) { return runWebViewProcess(ctx, address, setPID) },
	)
}

func runWebViewProcess(ctx context.Context, address string, setPID func(uint32)) (bool, error) {
	program, err := os.Executable()
	if err != nil {
		return false, err
	}
	// Keep WebView2 setup errors inside the desktop process so the HTTP server
	// can still hand off the same session URL to another browser.
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	command := exec.Command(program, "--desktop-child", address)
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	command.Stderr = os.Stderr
	parent, err := command.StdinPipe()
	if err != nil {
		return false, err
	}
	defer parent.Close()
	stopClose := context.AfterFunc(ctx, func() { _ = parent.Close() })
	defer stopClose()
	stdout, err := command.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := command.Start(); err != nil {
		return false, err
	}
	ready := make(chan error, 1)
	go func() {
		var marker [1]byte
		_, err := io.ReadFull(stdout, marker[:])
		if err == nil && marker[0] != 1 {
			err = errors.New("invalid desktop startup response")
		}
		ready <- err
	}()
	deadline := time.NewTimer(desktopStartupTimeout)
	defer deadline.Stop()
	select {
	case err := <-ready:
		if err == nil {
			setPID(uint32(command.Process.Pid))
			defer setPID(0)
		}
		waitErr := command.Wait()
		return err == nil, errors.Join(err, waitErr)
	case <-deadline.C:
		_ = command.Process.Kill()
		_ = command.Wait()
		return false, errors.New("WebView2 startup timed out")
	}
}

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

func runChromiumApps(ctx context.Context, address string, setPID func(uint32)) (bool, error) {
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
			if findDesktopWindow(pid, true) != 0 {
				setPID(pid)
				defer setPID(0)
				return true, <-closed
			}
		}
	}
}

type windowSearch struct {
	pid        uint32
	chromeOnly bool
	window     uintptr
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
		if name == "Chrome_WidgetWin_1" || (!search.chromeOnly && name == "ASUEditorDesktop") {
			search.window = hwnd
			return 0
		}
	}
	return 1
})

func findDesktopWindow(pid uint32, chromeOnly bool) uintptr {
	search := windowSearch{pid: pid, chromeOnly: chromeOnly}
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
	if window := findDesktopWindow(pid, false); window != 0 {
		if minimized, _, _ := isIconic.Call(window); minimized != 0 {
			showWindowAsync.Call(window, 9) // SW_RESTORE
		}
		setForeground.Call(window)
	}
}

type desktopWindowClass struct {
	style             uint32
	proc              uintptr
	classExtra, extra int32
	instance          uintptr
	icon, cursor      uintptr
	background        uintptr
	menu, name        *uint16
}

type desktopMessage struct {
	window         uintptr
	code           uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

func serveDesktopWindow(address string) error {
	localURL, err := desktopURL(address)
	if err != nil {
		return err
	}
	version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil {
		return err
	}
	if version == "" || strings.Contains(version, " ") {
		return errors.New("WebView2 Evergreen Runtime is not installed")
	}
	profile, err := desktopProfile("WebView2")
	if err != nil {
		return err
	}
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(1) // the process hosting the loopback server has stopped
	}()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && !errors.Is(err, syscall.Errno(windows.S_FALSE)) {
		return err
	}
	defer windows.CoUninitialize()
	view := edge.NewChromium()
	view.DataPath = profile
	hwnd, err := createDesktopWindow(view)
	if err != nil {
		return err
	}
	defer destroyWindow.Call(hwnd)
	if !view.Embed(hwnd) || view.GetController() == nil {
		return errors.New("could not initialise WebView2")
	}
	settings, err := view.GetSettings()
	if err != nil {
		return err
	}
	defer settings.Release()
	for _, configure := range []func(bool) error{
		settings.PutAreHostObjectsAllowed, settings.PutIsWebMessageEnabled,
		settings.PutAreDevToolsEnabled, settings.PutAreBrowserAcceleratorKeysEnabled,
	} {
		if err := configure(false); err != nil {
			return err
		}
	}
	view.WebResourceRequestedCallback = func(request *edge.ICoreWebView2WebResourceRequest, args *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		uri, err := request.GetUri()
		target, parseErr := url.Parse(uri)
		if err == nil && parseErr == nil && target.Scheme == localURL.Scheme && target.Host == localURL.Host && target.User == nil {
			return
		}
		response, err := view.Environment().CreateWebResourceResponse(nil, 403, "Forbidden", "")
		if err == nil {
			defer response.Release()
			err = args.PutResponse(response)
		}
		if err != nil {
			log.Fatal(err)
		}
	}
	view.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_DOCUMENT)
	showWindow.Call(hwnd, 5) // SW_SHOW
	view.Resize()
	if err := view.Show(); err != nil {
		return fmt.Errorf("show WebView2 controller: %w", err)
	}
	view.Navigate(address)
	view.Focus()
	if _, err := os.Stdout.Write([]byte{1}); err != nil {
		return err
	}
	var message desktopMessage
	for {
		r, _, err := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(r) < 0 {
			return err
		}
		if r == 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&message)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
	}
}

func createDesktopWindow(view *edge.Chromium) (uintptr, error) {
	className, _ := windows.UTF16PtrFromString("ASUEditorDesktop")
	title, _ := windows.UTF16PtrFromString("ASU Editor")
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(2, nil, &instance); err != nil {
		return 0, err
	}
	class := desktopWindowClass{
		instance: uintptr(instance), name: className, background: 6, // COLOR_WINDOW + 1
		proc: syscall.NewCallback(func(hwnd, message, wParam, lParam uintptr) uintptr {
			switch message {
			case 0x0002: // WM_DESTROY
				postQuitMessage.Call(0)
				return 0
			case 0x0005: // WM_SIZE
				if view.GetController() != nil {
					view.Resize()
				}
			case 0x0007: // WM_SETFOCUS
				if view.GetController() != nil {
					view.Focus()
				}
			}
			result, _, _ := defaultWindowProc.Call(hwnd, message, wParam, lParam)
			return result
		}),
	}
	if atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return 0, fmt.Errorf("register desktop window: %w", err)
	}
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		0x00cf0000, 0x80000000, 0x80000000, 1200, 800, 0, 0, uintptr(instance), 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("create desktop window: %w", err)
	}
	return hwnd, nil
}
