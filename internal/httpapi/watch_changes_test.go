package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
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
		for range 2 {
			resp, raw = doJSON(t, srv, "GET", path, h, nil)
			status := expectSuccess(t, resp, raw)
			if (status["lost_scan"] == true) != (i == 0) || status["link"].(map[string]any)["revision"] != data["link"].(map[string]any)["revision"] {
				t.Fatal("status should distinguish an unresolved loss from explicit readback without advancing revision")
			}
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
func TestWatchChangeAdoption(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{exists: true, paused: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "adopt"})
	link := expectSuccess(t, resp, raw)["link"].(map[string]any)
	var desired, observed string
	var rev int64
	if err := db.DB().QueryRow("SELECT desired,observed,link_revision FROM watch_changes WHERE action='confirm' AND stage='confirmed'").Scan(&desired, &observed, &rev); err != nil {
		t.Fatal(err)
	}
	t.Logf("journal=%s/%s rev%d, returned=%s/%s rev%v", desired, observed, rev, link["desired"], link["observed"], link["revision"])
	if float64(rev) != link["revision"] || desired != link["desired"] || observed != link["observed"] {
		t.Error("Adoption history never recorded actual paused observation")
	}
}
func TestWatchChangePreflight(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "new"})
	data := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	saved := srv.cfg.Watcher.Endpoint
	outage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	defer outage.Close()
	srv.cfg.Watcher.Endpoint = outage.URL + "/mcp"
	for i := 0; i < 2; i++ {
		cmd := map[string]any{"action": "pause", "revision": data["link"].(map[string]any)["revision"]}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		data = expectSuccess(t, resp, raw)
		f.Lock()
		t.Logf("attempt %d: issue=%v, writes=%d, remote paused=%t", i+1, data["issue"], f.changes, f.paused)
		f.Unlock()
		srv.cfg.Watcher.Endpoint = saved
	}
	f.Lock()
	defer f.Unlock()
	if !f.paused || f.changes != 1 {
		t.Error("failed preflight permanently blocks new explicit pause after reconnect")
	}
}
func TestWatchChangeConfirmationGroups(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{lost: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	req := map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "new"}
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	expectSuccess(t, resp, raw)
	req["watch_id"] = "w1"
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	expectSuccess(t, resp, raw)
	var n int
	var groups string
	if err := db.DB().QueryRow("SELECT count(*),group_concat(ops,' / ') FROM (SELECT group_concat(operation,',' ORDER BY seq) ops FROM change_log GROUP BY group_id)").Scan(&n, &groups); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal(groups)
	}
	t.Logf("groups=%d %s", n, groups)
}
func TestWatchChangePauseOnRestoredWatch(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "new"})
	data := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	for i := 0; i < 3; i++ {
		f.Lock()
		f.removed = i == 0
		f.Unlock()
		cmd := map[string]any{"action": "pause", "revision": data["link"].(map[string]any)["revision"]}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		data = expectSuccess(t, resp, raw)
		var states string
		if err := db.DB().QueryRow("select group_concat(stage,',' order by seq) from watch_changes where action='pause'").Scan(&states); err != nil {
			t.Fatal(err)
		}
		f.Lock()
		t.Logf("attempt=%d removed=%t rev=%v issue=%v writes=%d paused=%t stages=%s", i+1, f.removed, data["link"].(map[string]any)["revision"], data["issue"], f.changes, f.paused, states)
		f.Unlock()
	}
	f.Lock()
	defer f.Unlock()
	if !f.paused || f.changes != 1 {
		t.Error("pause preflight issued no command, explicit pause after restoration never reached producer")
	}
}
func TestWatchChangeFailedToolDiscovery(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Example", "monitor": true, "request_id": "new"})
	data := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	saved := srv.cfg.Watcher.Endpoint
	target, err := url.Parse(saved)
	if err != nil || target.Hostname() != "127.0.0.1" {
		t.Fatal("expected local synthetic fixture")
	}
	target.Path = ""
	proxy := httputil.NewSingleHostReverseProxy(target)
	var lists atomic.Int64
	temporary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if bytes.Contains(body, []byte("tools/list")) && lists.Add(1) == 2 {
			w.WriteHeader(503)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		proxy.ServeHTTP(w, r)
	}))
	defer temporary.Close()
	srv.cfg.Watcher.Endpoint = temporary.URL + "/mcp"
	for i := 0; i < 3; i++ {
		cmd := map[string]any{"action": "pause", "revision": data["link"].(map[string]any)["revision"]}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		data = expectSuccess(t, resp, raw)
		var states string
		if err := db.DB().QueryRow("select group_concat(stage,',' order by seq) from watch_changes where action='pause'").Scan(&states); err != nil {
			t.Fatal(err)
		}
		f.Lock()
		t.Logf("attempt=%d tools/list=%d rev=%v issue=%v writes=%d paused=%t stages=%s", i+1, lists.Load(), data["link"].(map[string]any)["revision"], data["issue"], f.changes, f.paused, states)
		f.Unlock()
		srv.cfg.Watcher.Endpoint = saved
	}
	f.Lock()
	defer f.Unlock()
	if !f.paused || f.changes != 1 {
		t.Error("tool discovery failure blocked new pause after service recovered")
	}
}
