package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestAcquireTickDisabledIsNoOp(t *testing.T) {
	dir := t.TempDir()
	if code, _, _ := runCLI(t, "init", "--state-dir", dir); code != ExitOK {
		t.Fatalf("init exit = %d", code)
	}
	code, out, errw := runCLI(t, "acquire", "tick", "--state-dir", dir,
		"--library-root", filepath.Join(filepath.Dir(dir), filepath.Base(dir)+"-library"))
	if code != ExitOK {
		t.Fatalf("tick exit = %d, stderr=%s", code, errw)
	}
	if !strings.Contains(out, `"disabled"`) {
		t.Fatalf("tick output = %s, want disabled", out)
	}
}

func TestAcquireCursorRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cursor.json")
	if err := writeAcquireCursor(path, acquireCursor{LastEventID: "evt_1"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 {
		t.Fatalf("cursor mode = %v", info.Mode().Perm())
	}
	got, reset := readAcquireCursor(path)
	if reset != "" || got.LastEventID != "evt_1" {
		t.Fatalf("cursor = %+v, reset = %q", got, reset)
	}
	missing, reset := readAcquireCursor(filepath.Join(t.TempDir(), "absent.json"))
	if reset != "" || missing.LastEventID != "" {
		t.Fatalf("missing cursor = %+v, reset = %q", missing, reset)
	}
}

// A corrupt or unreadable cursor file must reset to an empty cursor with an
// observable reason instead of failing every later tick.
func TestAcquireCursorCorruptResets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cursor.json")
	if err := os.WriteFile(path, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	cursor, reset := readAcquireCursor(path)
	if cursor.LastEventID != "" {
		t.Fatalf("corrupt cursor must reset to empty, got %+v", cursor)
	}
	if !strings.Contains(reset, "invalid") {
		t.Fatalf("corrupt cursor reset reason = %q, want an invalid marker", reset)
	}
	// The reset must be recoverable: the next successful write replaces it.
	if err := writeAcquireCursor(path, acquireCursor{LastEventID: "evt_2"}); err != nil {
		t.Fatal(err)
	}
	cursor, reset = readAcquireCursor(path)
	if reset != "" || cursor.LastEventID != "evt_2" {
		t.Fatalf("recovered cursor = %+v, reset = %q", cursor, reset)
	}
	// An unreadable cursor path (a directory) resets the same way.
	_, reset = readAcquireCursor(dir)
	if reset == "" {
		t.Fatal("unreadable cursor must report a reset reason")
	}
}

// Concurrent ticks must not interleave partial cursor content: writes go
// through unique temporary names, so the cursor file is always valid JSON.
func TestAcquireCursorConcurrentWritesStayValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cursor.json")
	const writers = 8
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		go func(i int) {
			errs <- writeAcquireCursor(path, acquireCursor{LastEventID: "evt_" + strings.Repeat("x", 40) + strconv.Itoa(i)})
		}(i)
	}
	for i := 0; i < writers; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cursor acquireCursor
	if err := json.Unmarshal(raw, &cursor); err != nil {
		t.Fatalf("cursor file is not valid JSON after concurrent writes: %v (%q)", err, raw)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp-") {
			t.Fatalf("concurrent write left a temporary file behind: %s", entry.Name())
		}
	}
}

func TestAcquireCursorString(t *testing.T) {
	value := "evt_42"
	if got := cursorString(&value); got != value {
		t.Fatalf("cursorString = %q", got)
	}
	if got := cursorString(nil); got != "" {
		t.Fatalf("nil cursorString = %q", got)
	}
}

func TestWriteEnvelopeShape(t *testing.T) {
	var out strings.Builder
	if err := writeEnvelope(&out, map[string]any{"tick": "disabled"}, nil); err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Tick string `json:"tick"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out.String()), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK || envelope.Data.Tick != "disabled" {
		t.Fatalf("envelope = %+v", envelope)
	}
}
