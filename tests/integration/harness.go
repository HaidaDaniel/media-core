// Package integration provides the local, isolated cross-repository
// acceptance harness for the unified media library. It never contacts NAS,
// SSH, a real provider or Translator Agent. A real Narou smoke is opt-in.
package integration

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Harness owns one isolated run: temp state/library/staging roots and a
// loopback-only fake Narou server on an ephemeral port.
type Harness struct {
	Root      string
	StateDir  string
	Library   string
	Events    string
	Server    *http.Server
	BaseURL   string
	hits      []string
	mu        sync.Mutex
	failFirst int
	delayMS   int
}

// New creates an isolated harness rooted under t.TempDir().
func New(t *testing.T) *Harness {
	t.Helper()
	root := t.TempDir()
	h := &Harness{
		Root:     root,
		StateDir: filepath.Join(root, "state"),
		Library:  filepath.Join(root, "library"),
		Events:   filepath.Join(root, "events.json"),
		failFirst: -1,
	}
	if err := os.MkdirAll(h.StateDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(h.Library, 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h.BaseURL = fmt.Sprintf("http://%s", listener.Addr().String())
	h.Server = &http.Server{Handler: h}
	go func() { _ = h.Server.Serve(listener) }()
	t.Cleanup(func() {
		_ = h.Server.Close()
	})
	return h
}

// Serve implements the fake Narou chapter endpoint. It records hits and can
// fail a configured request number to exercise partial-failure handling.
func (h *Harness) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.hits = append(h.hits, r.URL.Path)
	n := len(h.hits)
	fail := h.failFirst == n
	delay := h.delayMS
	h.mu.Unlock()
	if delay > 0 {
		// Bounded delay for negative cases; the default suite uses zero.
		w.WriteHeader(http.StatusOK)
		return
	}
	if fail {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("simulated failure"))
		return
	}
	var number int
	if _, err := fmt.Sscanf(filepath.Base(r.URL.Path), "%d", &number); err != nil || number < 1 {
		number = 1
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<html><body><h1 class="p-novel__title">章%d</h1><div class="p-novel__body"><div class="p-novel__text"><p>body %d</p></div></div></body></html>`, number, number)
}

// Hits returns a copy of all fake-server request paths.
func (h *Harness) Hits() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.hits...)
}

// FailRequest configures the nth request (1-based) to return HTTP 500.
func (h *Harness) FailRequest(n int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.failFirst = n
}

// SourceURL returns a fake chapter URL for seeding through the store seam.
func (h *Harness) SourceURL(number int) string {
	return fmt.Sprintf("%s/n2166fe/%d/", h.BaseURL, number)
}

// WriteEvents writes a Release Watcher envelope into the isolated root.
func (h *Harness) WriteEvents(t *testing.T, fixture string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "contracts", "release-watcher", fixture))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.Events, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

// WriteEventJSON writes a raw envelope into the isolated root.
func (h *Harness) WriteEventJSON(t *testing.T, raw string) {
	t.Helper()
	if err := os.WriteFile(h.Events, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
}

// RealNarouEnabled reports whether the opt-in real-provider gate was set.
func RealNarouEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("INTEGRATION_REAL_NAROU")), "1")
}
