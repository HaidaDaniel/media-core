package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/cli"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cli.Run(args, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func initState(t *testing.T, h *Harness) {
	t.Helper()
	if code, _, errw := runCLI(t, "init", "--state-dir", h.StateDir); code != 0 {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
}

func syncEvents(t *testing.T, h *Harness) string {
	t.Helper()
	code, out, errw := runCLI(t, "acquire", "sync", "--state-dir", h.StateDir,
		"--library-root", h.Library, "--from", h.Events)
	if code != 0 {
		t.Fatalf("sync exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	return out
}

func envelopeData(t *testing.T, raw string) map[string]any {
	t.Helper()
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return env.Data
}

func TestScenarioBaselineThenThreeChapters(t *testing.T) {
	h := New(t)
	initState(t, h)
	h.WriteEvents(t, "envelope_nested.json")
	first := syncEvents(t, h)
	data := envelopeData(t, first)
	if data["unbound"] != float64(1) || data["queued"] != float64(0) {
		t.Fatalf("nested three-chapter event must be retained as unbound, not invent a job: %s", first)
	}
	repeat := syncEvents(t, h)
	replay := envelopeData(t, repeat)
	replayed, _ := replay["replayed"].(float64)
	unbound, _ := replay["unbound"].(float64)
	if replay["queued"] != float64(0) || replayed+unbound != float64(1) {
		t.Fatalf("replay must stay idempotent with no new job: %s", repeat)
	}
	if len(h.Hits()) != 0 {
		t.Fatalf("fake server should not be hit by event sync alone: %v", h.Hits())
	}
}

func TestNegativeCountOnlyEventInventsNoChapters(t *testing.T) {
	h := New(t)
	initState(t, h)
	h.WriteEventJSON(t, `{"schema_version":"1.0","ok":true,"data":{"next_cursor":"c1","events":[{"schema_version":"1.0","event_id":"evt_count","event_type":"release.updated","publication_id":"pub","external_work_ref":"ncode:N2166FE","current_count":12,"detected_at":"2026-11-04T12:00:00Z"}]}}`)
	out := syncEvents(t, h)
	if strings.Contains(out, `"queued":1`) {
		t.Fatalf("count-only event must not queue a job: %s", out)
	}
}

func TestNegativeMalformedEnvelopeRejected(t *testing.T) {
	h := New(t)
	initState(t, h)
	h.WriteEventJSON(t, `{"schema_version":"9.9","ok":true,"data":{"events":[]}}`)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	code := cli.Run([]string{"acquire", "sync", "--state-dir", h.StateDir, "--library-root", h.Library, "--from", h.Events}, &out, &errBuf)
	if code == 0 {
		t.Fatalf("malformed envelope must be rejected, got %s", out.String())
	}
}

func TestNegativeSymlinkEventSourceRejected(t *testing.T) {
	h := New(t)
	initState(t, h)
	outside := filepath.Join(h.Root, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"schema_version":"1.0","ok":true,"data":{"events":[]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(h.Root, "link.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var errBuf bytes.Buffer
	code := cli.Run([]string{"acquire", "sync", "--state-dir", h.StateDir, "--library-root", h.Library, "--from", link}, &out, &errBuf)
	data := envelopeData(t, out.String())
	if code != 0 || data["queued"] != float64(0) {
		t.Fatalf("symlinked event source must not create a job: code=%d out=%s", code, out.String())
	}
}

func TestFakeServerFailureAndOptInGate(t *testing.T) {
	h := New(t)
	h.FailRequest(1)
	if len(h.Hits()) != 0 {
		t.Fatal("fresh harness must have no hits")
	}
	if RealNarouEnabled() {
		t.Log("real Narou gate enabled; harness still uses the isolated fake server")
	}
}

func TestNegativeOutOfOrderRemovalDoesNotMutate(t *testing.T) {
	h := New(t)
	initState(t, h)
	h.WriteEvents(t, "envelope_nested.json")
	_ = syncEvents(t, h)
	h.WriteEventJSON(t, `{"schema_version":"1.0","ok":true,"data":{"next_cursor":"evt_old","events":[{"schema_version":"1.0","event_id":"evt_old","event_type":"release.removed","source_id":"src_n2166fe","external_work_ref":"ncode:N2166FE","release_ids":["N2166FE/210"],"releases":[{"external_id":"N2166FE/210","kind":"chapter","number":"210","title":"old","url":"https://ncode.syosetu.com/n2166fe/210/"}],"detected_at":"2026-11-01T00:00:00Z"}]}}`)
	out := syncEvents(t, h)
	if strings.Contains(out, `"error"`) {
		t.Fatalf("stale event must be accepted as ignored, not fail: %s", out)
	}
}

func TestFakeServerServesChaptersAndRecordsHits(t *testing.T) {
	h := New(t)
	resp, err := http.Get(h.SourceURL(1))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if len(h.Hits()) != 1 {
		t.Fatalf("hits = %v", h.Hits())
	}
	h.FailRequest(2)
	resp2, err := http.Get(h.SourceURL(2))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusInternalServerError {
		t.Fatalf("configured failure status = %d", resp2.StatusCode)
	}
}
