package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	activationRoute = "/__asu-editor/activate"
	maxLaunchPaths  = 64
	maxLaunchBody   = 256 << 10
)

type activationQueue struct {
	mu        sync.Mutex
	paths     []string
	windowPID atomic.Uint32
}

func (q *activationQueue) take() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.paths) == 0 {
		return ""
	}
	path := q.paths[0]
	q.paths[0] = ""
	q.paths = q.paths[1:]
	return path
}

func launchPaths(args []string) ([]string, error) {
	if len(args) > maxLaunchPaths {
		return nil, fmt.Errorf("specify at most %d launch paths", maxLaunchPaths)
	}
	paths := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "" {
			return nil, errors.New("empty launch path")
		}
		path, err := filepath.Abs(arg)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("launch path must be a regular file or directory: %s", path)
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func activationKey(create bool) ([]byte, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "ASU Editor")
	path := filepath.Join(dir, "activation.key")
	key, err := os.ReadFile(path)
	if create && errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
		var generated [32]byte
		if _, err := rand.Read(generated[:]); err != nil {
			return nil, err
		}
		temp, errCreate := os.CreateTemp(dir, "activation-*")
		if errCreate != nil {
			return nil, errCreate
		}
		defer os.Remove(temp.Name())
		_, writeErr := temp.Write(generated[:])
		if err := errors.Join(writeErr, temp.Close()); err != nil {
			return nil, err
		}
		if err := os.Link(temp.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		key, err = os.ReadFile(path)
	}
	if err == nil && len(key) != 32 {
		err = errors.New("invalid activation key")
	}
	return key, err
}

func activationMAC(key []byte, purpose, challenge string, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(purpose + ":" + challenge + ":"))
	mac.Write(data)
	return mac.Sum(nil)
}

func validActivationMAC(value string, expected []byte) bool {
	received, err := hex.DecodeString(value)
	return err == nil && hmac.Equal(received, expected)
}

func (q *activationQueue) handler(host string, key []byte, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != activationRoute {
			fallback.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		challenge := r.Header.Get("X-ASU-Challenge")
		rawChallenge, err := hex.DecodeString(challenge)
		if r.Host != host || r.Header.Get("Origin") != "" || err != nil || len(rawChallenge) != 16 {
			http.Error(w, "Invalid activation request", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet {
			pid := strconv.FormatUint(uint64(q.windowPID.Load()), 10)
			w.Header().Set("X-ASU-Window-PID", pid)
			w.Header().Set("X-ASU-Proof", hex.EncodeToString(activationMAC(key, "probe", challenge, []byte(pid))))
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLaunchBody))
		if err != nil || !validActivationMAC(r.Header.Get("X-ASU-Proof"), activationMAC(key, "launch", challenge, body)) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var paths []string
		if err := json.Unmarshal(body, &paths); err != nil || len(paths) > maxLaunchPaths {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, path := range paths {
			if !filepath.IsAbs(path) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		q.mu.Lock()
		if len(q.paths)+len(paths) > maxLaunchPaths {
			q.mu.Unlock()
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		q.paths = append(q.paths, paths...)
		q.mu.Unlock()
		activateDesktop(q.windowPID.Load())
		w.WriteHeader(http.StatusNoContent)
	})
}

func forwardLaunch(address string, paths []string) error {
	body, err := json.Marshal(paths)
	if err != nil {
		return err
	}
	if len(body) > maxLaunchBody {
		return errors.New("launch paths exceed the request limit")
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	challenge := hex.EncodeToString(nonce[:])
	client := &http.Client{
		Timeout:       400 * time.Millisecond,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	url := "http://" + address + activationRoute
	probe := func(key []byte) (uint32, bool) {
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("X-ASU-Challenge", challenge)
		res, err := client.Do(req)
		if err != nil {
			return 0, false
		}
		res.Body.Close()
		pid := res.Header.Get("X-ASU-Window-PID")
		value, err := strconv.ParseUint(pid, 10, 32)
		return uint32(value), err == nil && res.StatusCode == http.StatusNoContent &&
			validActivationMAC(res.Header.Get("X-ASU-Proof"), activationMAC(key, "probe", challenge, []byte(pid)))
	}
	// A concurrent first launch may be preparing its server and activation key.
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(75 * time.Millisecond) {
		key, err := activationKey(false)
		if err != nil {
			continue
		}
		pid, ok := probe(key)
		if !ok {
			continue
		}
		allowDesktopActivation(pid)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		req.Header.Set("X-ASU-Challenge", challenge)
		req.Header.Set("X-ASU-Proof", hex.EncodeToString(activationMAC(key, "launch", challenge, body)))
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode == http.StatusNoContent {
			return nil
		}
		return fmt.Errorf("the running editor rejected activation: HTTP %d", res.StatusCode)
	}
	return errors.New("the port is in use and no compatible ASU Editor instance responded")
}
