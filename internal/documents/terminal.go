package documents

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const terminalProtocol = "asu-terminal-v1"
const terminalLimit = 12

type terminalSize struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

func (s terminalSize) valid() bool {
	return s.Cols >= 2 && s.Cols <= 500 && s.Rows >= 2 && s.Rows <= 300
}

type terminalTicket struct {
	dir     string
	size    terminalSize
	profile terminalProfile
	expires time.Time
}

type terminalSessions struct {
	mu      sync.Mutex
	tickets map[string]terminalTicket
	active  int
}

type terminalProcess interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	Wait(context.Context) (int, error)
}

func (api *fileAPI) createTerminalSession(w http.ResponseWriter, r *http.Request) {
	var request struct {
		terminalSize
		Grant   string `json:"grant"`
		Profile string `json:"profile"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&request); err != nil || !request.terminalSize.valid() {
		apiError(w, http.StatusBadRequest, errors.New("invalid terminal size or request"))
		return
	}
	list, err := api.terminalProfiles()
	if err != nil {
		apiError(w, http.StatusServiceUnavailable, err)
		return
	}
	profile, err := list.profile(request.Profile)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	profile.Executable, err = resolveTerminalExecutable(profile.Executable)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, fmt.Errorf("terminal profile %q: %w", profile.ID, err))
		return
	}
	dir, _ := os.UserHomeDir()
	if request.Grant != "" && len(api.key) > 0 {
		if path, err := api.resolve(request.Grant); err == nil {
			parent := filepath.Dir(path)
			if info, err := os.Stat(parent); err == nil && info.IsDir() {
				dir = parent
			}
		}
	}
	if profile.StartingDirectory != "" {
		info, err := os.Stat(profile.StartingDirectory)
		if !filepath.IsAbs(profile.StartingDirectory) || err != nil || !info.IsDir() {
			apiError(w, http.StatusUnprocessableEntity, errors.New("terminal starting_directory must be an existing absolute directory"))
			return
		}
		dir = profile.StartingDirectory
	}
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		apiError(w, http.StatusServiceUnavailable, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(random[:])
	now := time.Now()
	sessions := &api.terminal
	sessions.mu.Lock()
	if sessions.tickets == nil {
		sessions.tickets = make(map[string]terminalTicket)
	}
	for key, ticket := range sessions.tickets {
		if !ticket.expires.After(now) {
			delete(sessions.tickets, key)
		}
	}
	if len(sessions.tickets)+sessions.active >= terminalLimit {
		sessions.mu.Unlock()
		apiError(w, http.StatusTooManyRequests, errors.New("too many terminal sessions"))
		return
	}
	sessions.tickets[token] = terminalTicket{dir: dir, size: request.terminalSize, profile: profile, expires: now.Add(20 * time.Second)}
	sessions.mu.Unlock()
	jsonResponse(w, http.StatusCreated, map[string]string{"ticket": token, "protocol": terminalProtocol})
}

func (api *fileAPI) serveTerminalStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.Host != api.host || r.Header.Get("Origin") != "http://"+api.host {
		apiError(w, http.StatusForbidden, errors.New("local editor origin required"))
		return
	}
	protocols := websocket.Subprotocols(r)
	if len(protocols) != 2 || protocols[0] != terminalProtocol || !strings.HasPrefix(protocols[1], "ticket.") {
		apiError(w, http.StatusForbidden, errors.New("terminal ticket required"))
		return
	}
	token := strings.TrimPrefix(protocols[1], "ticket.")
	sessions := &api.terminal
	sessions.mu.Lock()
	ticket, ok := sessions.tickets[token]
	delete(sessions.tickets, token)
	if !ok || !ticket.expires.After(time.Now()) {
		sessions.mu.Unlock()
		apiError(w, http.StatusForbidden, errors.New("terminal ticket expired or invalid"))
		return
	}
	sessions.active++
	sessions.mu.Unlock()
	defer func() {
		sessions.mu.Lock()
		sessions.active--
		sessions.mu.Unlock()
	}()

	upgrader := websocket.Upgrader{Subprotocols: []string{terminalProtocol}}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stopSocketClose := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopSocketClose()
	conn.SetReadLimit(64 << 10)
	write := func(kind int, data []byte) error {
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		return conn.WriteMessage(kind, data)
	}
	control := func(event string, code int, message string) error {
		payload, _ := json.Marshal(struct {
			Type    string `json:"type"`
			Code    int    `json:"code"`
			Message string `json:"message,omitempty"`
		}{event, code, message})
		return write(websocket.TextMessage, payload)
	}
	process, err := startTerminal(ticket.profile, ticket.dir, ticket.size)
	if err != nil {
		control("error", 0, err.Error())
		return
	}
	defer process.Close()
	defer cancel() // Release the output queue before closing the pseudoconsole.
	// Keep reading WebSocket frames if the program stops consuming terminal input.
	type terminalInput struct {
		data []byte
		size terminalSize
	}
	input := make(chan terminalInput, 8)
	go func() {
		defer cancel()
		for {
			kind, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			frame := terminalInput{data: data}
			if kind == websocket.TextMessage {
				var request struct {
					Type string `json:"type"`
					terminalSize
				}
				if json.Unmarshal(data, &request) != nil || request.Type != "resize" || !request.terminalSize.valid() {
					return
				}
				frame = terminalInput{size: request.terminalSize}
			}
			select {
			case input <- frame:
			default:
				return
			}
		}
	}()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case frame := <-input:
				if frame.size.valid() {
					_ = process.Resize(frame.size.Cols, frame.size.Rows)
				} else if _, err := process.Write(frame.data); err != nil {
					return
				}
			}
		}
	}()
	output := make(chan []byte, 8)
	go func() {
		defer close(output)
		var buffer [8192]byte
		for {
			n, err := process.Read(buffer[:])
			if n > 0 {
				select {
				case output <- append([]byte(nil), buffer[:n]...):
				case <-ctx.Done():
					// Keep draining the PTY while closing the pseudoconsole.
				}
			}
			if err != nil {
				return
			}
		}
	}()
	exited := make(chan int, 1)
	go func() {
		code, _ := process.Wait(ctx)
		exited <- code
	}()
	if control("ready", 0, "") != nil {
		return
	}
	var drain <-chan time.Time
	var exitCode int
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-output:
			if !ok {
				output = nil
				if exited == nil {
					control("exit", exitCode, "")
					return
				}
			} else if write(websocket.BinaryMessage, data) != nil {
				return
			}
		case exitCode = <-exited:
			exited = nil
			if output == nil {
				control("exit", exitCode, "")
				return
			}
			// ConPTY can keep its output pipe open after the shell exits.
			drain = time.After(250 * time.Millisecond)
		case <-drain:
			control("exit", exitCode, "")
			return
		}
	}
}
