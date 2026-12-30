package httpapi

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

func TestWatchChangeLostPause(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{dropPause: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "watch-test"})
	data := expectSuccess(t, resp, raw)
	edition := data["edition_id"].(string)
	rev := data["link"].(map[string]any)["revision"]
	path := "/api/v1/library-browser/editions/" + edition + "/watch/n1234a"
	cmd := map[string]any{"action": "pause", "revision": rev}
	resp, raw = doJSON(t, srv, "POST", path, h, cmd)
	lost := expectSuccess(t, resp, raw)
	if lost["issue"] == nil || strings.Contains(string(raw), "never-print") {
		t.Fatal("lost reply presented as success or leaked")
	}
	resp, _ = doJSON(t, srv, "POST", path, h, cmd)
	if resp.StatusCode != 409 {
		t.Fatal("old revision accepted")
	}
	// A fresh service has no shared mutex, client or in-memory operation ID.
	second, err := store.Open(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	svc := app.NewService(second, app.WithLibraryRoot(filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")))
	c, err := watcher.New(srv.cfg.Watcher)
	if err != nil {
		t.Fatal(err)
	}
	ctx := domain.Command(t.Context(), domain.MCPHTTP)
	count := func() int {
		var n int
		if err := db.DB().QueryRow("SELECT COUNT(*) FROM change_log").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	n := count()
	view, err := svc.WatchStatus(ctx, c, edition, "n1234a")
	if err != nil || view.Link == nil || view.Remote == nil || *view.Remote.Enabled || count() != n {
		t.Fatal("read changed history", err)
	}
	req := app.WatchAction{Revision: view.Link.Revision, Action: "pause"}
	if _, err := svc.ChangeWatch(ctx, c, edition, "n9999b", req); err == nil {
		t.Fatal("wrong source accepted")
	}
	result, err := svc.ChangeWatch(ctx, c, edition, "n1234a", req)
	if err != nil || result.Link == nil || result.Link.Observed != "paused" {
		t.Fatal(err)
	}
	f.Lock()
	defer f.Unlock()
	t.Logf("writes=%d reconciled=%t status=%s", f.changes, result.Reconciled, result.Link.Observed)
	if f.changes != 1 || !result.Reconciled {
		t.Fatal("repeated remote mutation")
	}
	var groups int
	var states string
	err = db.DB().QueryRow("SELECT count(DISTINCT group_id),group_concat(stage||'/'||outcome,',' ORDER BY seq) FROM watch_changes JOIN change_log USING(seq) WHERE action='pause' AND edition_id=?", edition).Scan(&groups, &states)
	if err != nil || groups != 1 || states != "pending/uncertain,uncertain/uncertain,reconciled/applied" {
		t.Fatal(groups, states, err)
	}
}

func TestWatchChangeLostScan(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{scanError: "scan_interrupted"}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "scan-test"})
	data := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	for i := 0; i < 2; i++ {
		cmd := map[string]any{"action": "scan", "revision": data["link"].(map[string]any)["revision"]}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		data = expectSuccess(t, resp, raw)
		if data["issue"] != "watcher_scan_unknown" || data["reconciled"] != nil {
			t.Fatal("speculative success")
		}
		resp, _ = doJSON(t, srv, "POST", path, h, cmd)
		if resp.StatusCode != 409 {
			t.Fatal("replayed revision")
		}
	}
	f.Lock()
	if f.scans != 1 {
		f.Unlock()
		t.Fatal("scan retried")
	}
	f.scanError = ""
	f.Unlock()
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_changes JOIN change_log USING(seq) WHERE action='scan' AND outcome='uncertain'").Scan(&n); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	// A later independent request is possible with the next revision.
	resp, raw = doJSON(t, srv, "POST", path, h, map[string]any{"action": "scan", "revision": data["link"].(map[string]any)["revision"]})
	data = expectSuccess(t, resp, raw)
	f.Lock()
	defer f.Unlock()
	if data["issue"] != nil || f.scans != 2 {
		t.Fatal("fresh scan blocked")
	}
	for _, q := range []string{"DELETE FROM watch_changes", "UPDATE watch_changes SET stage='pending'", "INSERT OR REPLACE INTO watch_changes SELECT * FROM watch_changes"} {
		if _, err := db.DB().Exec(q); err == nil {
			t.Fatal(q)
		}
	}
}
