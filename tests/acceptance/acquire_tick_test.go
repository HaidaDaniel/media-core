package acceptance

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/cli"
)

func runTick(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cli.Run(args, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestAcquireTickDisabledByDefault(t *testing.T) {
	state := t.TempDir()
	library := filepath.Join(t.TempDir(), "library")
	if code, _, errw := runTick(t, "init", "--state-dir", state); code != 0 {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	t.Setenv("MEDIA_CORE_ACQUIRE_TICK_INTERVAL", "")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_SOURCE", "")
	code, out, errw := runTick(t, "acquire", "tick", "--state-dir", state, "--library-root", library)
	if code != 0 {
		t.Fatalf("tick exit = %d, stderr = %s", code, errw)
	}
	if !strings.Contains(out, `"disabled"`) {
		t.Fatalf("tick output = %s", out)
	}
}

func TestAcquireTickSyncsAndPersistsCursor(t *testing.T) {
	state := t.TempDir()
	library := filepath.Join(t.TempDir(), "library")
	source := filepath.Join(t.TempDir(), "events.json")
	raw, err := os.ReadFile(filepath.Join("..", "contracts", "release-watcher", "envelope_nested.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := runTick(t, "init", "--state-dir", state); code != 0 {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	t.Setenv("MEDIA_CORE_ACQUIRE_TICK_INTERVAL", "15m")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_SOURCE", source)
	t.Setenv("MEDIA_CORE_ACQUIRE_CURSOR", filepath.Join(state, "cursor.json"))
	code, out, errw := runTick(t, "acquire", "tick", "--state-dir", state, "--library-root", library, "--limit", "1")
	if code != 0 {
		t.Fatalf("tick exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Cursor string `json:"cursor"`
			Sync   struct {
				Replayed int `json:"replayed"`
			} `json:"sync"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &envelope); err != nil {
		t.Fatalf("decode: %v; out = %s", err, out)
	}
	if !envelope.OK || envelope.Data.Cursor == "" {
		t.Fatalf("unexpected envelope: %s", out)
	}
	cursorBytes, err := os.ReadFile(filepath.Join(state, "cursor.json"))
	if err != nil {
		t.Fatalf("cursor not persisted: %v", err)
	}
	if !strings.Contains(string(cursorBytes), envelope.Data.Cursor) {
		t.Fatalf("cursor file = %s, want %s", cursorBytes, envelope.Data.Cursor)
	}
}
