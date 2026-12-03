package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	got, err := readAcquireCursor(path)
	if err != nil || got.LastEventID != "evt_1" {
		t.Fatalf("cursor = %+v, err = %v", got, err)
	}
	missing, err := readAcquireCursor(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || missing.LastEventID != "" {
		t.Fatalf("missing cursor = %+v, err = %v", missing, err)
	}
	if err := os.WriteFile(path, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAcquireCursor(path); err == nil {
		t.Fatal("invalid cursor must be rejected")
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
