package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"asu-editor"
	"asu-editor/internal/documents"
	"asu-editor/internal/web"
)

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		rundll32 := filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe")
		return exec.Command(rundll32, "url.dll,FileProtocolHandler", url).Run()
	case "linux":
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return nil
		}
		return exec.Command("xdg-open", url).Run()
	default:
		return nil
	}
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--desktop-child" {
		if err := serveDesktopWindow(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--write-elevated" {
		if err := documents.FinishElevatedWrite(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	noBrowser := flag.Bool("no-browser", false, "serve ASU Editor without opening a window")
	browser := flag.Bool("browser", false, "open the system browser instead of the desktop window")
	newInstance := flag.Bool("new-instance", false, "start an independent editor on an available port")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [options] [file or directory ...]\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
	flag.Parse()
	paths, err := launchPaths(flag.Args())
	if err != nil {
		log.Fatal(err)
	}

	port := 4173
	if *newInstance {
		port = 0
	} else if value, ok := os.LookupEnv("ASU_EDITOR_PORT"); ok {
		var err error
		port, err = strconv.Atoi(value)
		if err != nil || port < 0 || port > 65535 {
			log.Fatal("ASU_EDITOR_PORT must be an integer from 0 to 65535")
		}
	}

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		if port == 0 {
			log.Fatal(err)
		}
		if forwardErr := forwardLaunch(address, paths); forwardErr != nil {
			log.Fatalf("%v: %v", err, forwardErr)
		}
		fmt.Printf("Using ASU Editor at http://%s\n", address)
		return
	}
	queue := &activationQueue{paths: paths}
	url := "http://" + listener.Addr().String()
	fmt.Printf("ASU Editor · %s\n", url)
	handler, err := documents.NewHandler(listener.Addr().String(), web.NewHandler(asueditor.Assets()), queue.take)
	if err != nil {
		log.Printf("Local file operations are unavailable: %v", err)
	}
	if port != 0 {
		key, err := activationKey(true)
		if err != nil {
			log.Printf("Desktop instance reuse is unavailable: %v", err)
		} else {
			handler = queue.handler(listener.Addr().String(), key, handler)
		}
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	desktopClosed := make(chan struct{})
	if !*noBrowser {
		go func() {
			if !*browser {
				shown, err := runDesktopWindow(url, queue.windowPID.Store)
				if err != nil {
					log.Printf("Could not open the desktop window (%v). Opening the system browser.", err)
				} else if shown {
					shutdownServer(server)
					close(desktopClosed)
					return
				}
			}
			if err := openBrowser(url); err != nil {
				log.Printf("Could not open the browser (%v). Open %s manually.", err, url)
			}
		}()
	}
	if err := server.Serve(listener); errors.Is(err, http.ErrServerClosed) {
		<-desktopClosed
	} else if err != nil {
		log.Fatal(err)
	}
}
