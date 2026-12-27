package acceptance

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/cli"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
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

func TestAcquireTextPermissionAcrossCLIAndTick(t *testing.T) {
	dir := t.TempDir()
	state, root := filepath.Join(dir, "state"), filepath.Join(dir, "library")
	script, grant := filepath.Join(dir, "operator.sh"), filepath.Join(dir, "admission")
	if err := os.WriteFile(script, []byte("echo called >>calls\nexit 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	eventFile, err := filepath.Abs(filepath.Join("..", "contracts", "release-watcher", "envelope_nested.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_CORE_NAROU_TEXT_GRANTS", grant)
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_COMMAND", "")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_SOURCE", eventFile)
	t.Setenv("MEDIA_CORE_ACQUIRE_CURSOR", filepath.Join(state, "cursor.json"))
	t.Setenv("MEDIA_CORE_ACQUIRE_TICK_INTERVAL", "15m")
	t.Setenv("MEDIA_CORE_NAROU_DOWNLOADER", script)
	t.Setenv("MEDIA_CORE_NODE", "/bin/sh")
	if code, _, stderr := runTick(t, "init", "--state-dir", state); code != 0 {
		t.Fatal(stderr)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.DB().Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES('w1',0,'now','now');
	INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES('e1','w1','web_novel',0,'now','now')`)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if _, err := lib.BindSource(ctx, "narou", "n2166fe", "e1", "ja", "Test"); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "n2166fe", library.PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	acquire := func(args ...string) (int, string) {
		t.Helper()
		code, out, stderr := runTick(t, append([]string{"acquire", "--state-dir", state, "--library-root", root}, args...)...)
		if strings.Contains(out, dir) {
			t.Fatal("exposed operator paths")
		}
		return code, out + stderr
	}
	for _, args := range [][]string{{"sync", "--from", eventFile}, {"tick", "--limit", "1"}, {"run", "--limit", "1"}} {
		if _, out := acquire(args...); !strings.Contains(out, "text permission") {
			t.Fatal(args, out)
		}
	}
	jobs, err := lib.ListDownloadJobs(ctx, "queued", 3)
	if err != nil || len(jobs) != 1 || jobs[0].Attempts != 0 {
		t.Fatal(jobs, err)
	}
	job := jobs[0].ID
	if _, err := os.Stat(filepath.Join(dir, "calls")); !os.IsNotExist(err) {
		t.Fatal("dispatched without permission")
	}
	// A fresh invocation observes an admission. Only this inert shell
	// program can run. Revoke it before a new process opens the same job.
	if err := os.WriteFile(grant, []byte("narou text n2166fe\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _ := acquire("run", "--job", job); code == 0 {
		t.Fatal("fixture should fail without a manifest")
	}
	if err := os.Remove(grant); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		code, out := acquire("run", "--job", job, "--downloader", script, "--node", "/bin/sh")
		if code == 0 || !strings.Contains(out, "not_ready") || !strings.Contains(out, "text permission") {
			t.Fatal(code, out)
		}
	}
	if got, err := os.ReadFile(filepath.Join(dir, "calls")); err != nil || string(got) != "called\n" {
		t.Fatalf("expected one synthetic call, got %q %v", got, err)
	}
	if got, err := lib.GetDownloadJob(ctx, job); err != nil || got.Attempts != 1 || got.Status != "queued" {
		t.Fatal(got, err)
	}
}

// The only executable here is a marker script. Failure must cost exactly
// one tick attempt, with the next untouched source getting its turn.
func TestAcquireTickPolicyAndBudget(t *testing.T) {
	dir := t.TempDir()
	state, root := filepath.Join(dir, "state"), filepath.Join(dir, "library")
	script, grant := filepath.Join(dir, "operator.sh"), filepath.Join(dir, "admission")
	src := filepath.Join(dir, "events.json")
	raw, err := os.ReadFile(filepath.Join("..", "contracts", "release-watcher", "envelope_nested.json"))
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string][]byte{
		src:    raw,
		grant:  []byte("narou text n2166fe\nnarou text n1111a\n"),
		script: []byte("grep '\"id\"' \"$NOVEL_HARNESS_NAROU_REQUEST\" >>calls\nexit 1\n"),
	} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("MEDIA_CORE_NAROU_TEXT_GRANTS", grant)
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_COMMAND", "")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_SOURCE", src)
	t.Setenv("MEDIA_CORE_ACQUIRE_CURSOR", filepath.Join(state, "cursor.json"))
	t.Setenv("MEDIA_CORE_ACQUIRE_TICK_INTERVAL", "15m")
	t.Setenv("MEDIA_CORE_NAROU_DOWNLOADER", script)
	t.Setenv("MEDIA_CORE_NODE", "/bin/sh")
	if code, _, stderr := runTick(t, "init", "--state-dir", state); code != 0 {
		t.Fatal(stderr)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.DB().Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES('w1',0,'now','now');
	INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES('e1','w1','web_novel',0,'now','now')`)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, code := range []string{"n2166fe", "n1111a"} {
		if _, err := lib.BindSource(ctx, "narou", code, "e1", "ja", "Test"); err != nil {
			t.Fatal(err)
		}
	}
	tick := func() (int, string) {
		t.Helper()
		code, out, stderr := runTick(t, "acquire", "tick", "--limit", "1", "--state-dir", state, "--library-root", root)
		return code, out + stderr
	}
	for range 2 {
		if code, out := tick(); code != 0 {
			t.Errorf("manual tick did work %d %s", code, out)
		}
	}
	jobs, err := lib.ListDownloadJobs(ctx, "queued", 3)
	if err != nil || len(jobs) != 1 || jobs[0].Attempts != 0 {
		t.Fatalf("manual dispatch attempted: %+v %v", jobs, err)
	}
	if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "n2166fe", library.PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	// A fresh event and an older queued job share the same tick budget.
	if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "n1111a", library.PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	next := strings.NewReplacer("n2166fe", "n1111a", "N2166FE", "N1111A", "evt_nested", "evt_second").Replace(string(raw))
	if err := os.WriteFile(src, []byte(next), 0600); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		_, out := tick()
		calls, err := os.ReadFile(filepath.Join(dir, "calls"))
		if err != nil || strings.Count(string(calls), "\n") != attempt {
			t.Fatalf("attempt %d: %q %v %s", attempt, calls, err, out)
		}
		if attempt == 2 && (!strings.Contains(string(calls), "n2166fe") || !strings.Contains(string(calls), "n1111a")) {
			t.Fatal("source starvation", string(calls))
		}
		if !strings.Contains(out, "failed") || strings.Contains(out, dir) {
			t.Fatalf("missing safe failure report: %s", out)
		}
	}
}

func TestAcquireTickMCPPreservesFileCursor(t *testing.T) {
	state := t.TempDir()
	root := filepath.Join(t.TempDir(), "library")
	cursor := filepath.Join(state, "acquire-cursor.json")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_COMMAND", "")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_SOURCE", "")
	t.Setenv("MEDIA_CORE_ACQUIRE_SYNC_MCP", "1")
	t.Setenv("MEDIA_CORE_ACQUIRE_TICK_INTERVAL", "15m")
	t.Setenv("MEDIA_CORE_WATCHER_ENDPOINT", "http://127.0.0.1:21234/mcp")
	t.Setenv("MEDIA_CORE_WATCHER_TOKEN_FILE", filepath.Join(state, "unused"))
	if code, _, stderr := runTick(t, "init", "--state-dir", state); code != 0 {
		t.Fatal(stderr)
	}
	const original = `{"after":"evt_legacy"}`
	if err := os.WriteFile(cursor, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		code, out, stderr := runTick(t, "acquire", "tick", "--state-dir", state, "--library-root", root)
		if code != 0 || !strings.Contains(out, `"watches":[]`) || !strings.Contains(out, `"attempted":0`) || strings.Contains(out, state) {
			t.Fatal(code, out, stderr)
		}
		if b, err := os.ReadFile(cursor); err != nil || string(b) != original {
			t.Fatal(string(b), err)
		}
	}
}
