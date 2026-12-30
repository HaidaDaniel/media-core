package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	adapter "github.com/HaidaDaniel/media-core/internal/mcp"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Second database connection and a distinct Watcher client. No shared
// browser mutex or in-memory command cache can serialize these writes.
func watchSession(t *testing.T, srv *Server) *sdk.ClientSession {
	t.Helper()
	db, err := store.Open(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	upstream, err := watcher.New(srv.cfg.Watcher)
	if err != nil {
		t.Fatal(err)
	}
	svc := app.NewService(db, app.WithLibraryRoot(filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")))
	server := adapter.New(svc, slog.New(slog.NewTextHandler(io.Discard, nil))).WithWatcher(upstream)
	a, b := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, a) }()
	t.Cleanup(func() { cancel(); <-done })
	session, err := sdk.NewClient(&sdk.Implementation{Name: "watch-test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

type commandView struct {
	Edition    string `json:"edition_id"`
	Source     string `json:"source_id"`
	Reconciled bool   `json:"reconciled"`
	Issue      string `json:"issue"`
	Lost       bool   `json:"lost_scan"`
	Link       struct {
		Revision int64  `json:"revision"`
		Owned    bool   `json:"owned"`
		Desired  string `json:"desired"`
	} `json:"link"`
	Remote struct {
		ID       string `json:"watch_id"`
		Interval int    `json:"interval_seconds"`
	} `json:"remote"`
	Scan struct {
		Outcome string `json:"outcome"`
	} `json:"scan"`
}

func watchResult(t *testing.T, res *sdk.CallToolResult, err error, code string) commandView {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	raw := res.Content[0].(*sdk.TextContent).Text
	if strings.Contains(raw, "never-print") || strings.Contains(raw, "PRIVATE_MESSAGE") || strings.Contains(raw, "publication_id") || strings.Contains(raw, "remote_source_id") {
		t.Fatal("upstream details exposed")
	}
	var out commandView
	if code != "" {
		if !res.IsError || !strings.Contains(raw, code) {
			t.Fatalf("want %s, got %s", code, raw)
		}
	} else if res.IsError || json.Unmarshal([]byte(raw), &out) != nil {
		t.Fatal(raw)
	}
	return out
}

func watchCall(t *testing.T, c *sdk.ClientSession, name string, args map[string]any, code string) commandView {
	t.Helper()
	res, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
	return watchResult(t, res, err, code)
}

func watchCommand(edition, action string, rev int64) map[string]any {
	return map[string]any{"edition_id": edition, "source_id": "n1234a", "action": action, "revision": rev}
}

func TestWatchMCPRace(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	started, release := make(chan struct{}), make(chan struct{})
	f := &browserWatchFixture{started: started, release: release, scanError: "scan_interrupted"}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	c := watchSession(t, srv)
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	req := map[string]any{"url": watchURL, "title": "Race", "monitor": true, "request_id": "race"}
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	saved := expectSuccess(t, resp, raw)
	id := saved["edition_id"].(string)
	rev := int64(saved["link"].(map[string]any)["revision"].(float64))
	path := "/api/v1/library-browser/editions/" + id + "/watch/n1234a"
	scan := watchCommand(id, "scan", rev)
	var result *sdk.CallToolResult
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, err = c.CallTool(t.Context(), &sdk.CallToolParams{Name: "change_watch", Arguments: scan})
	}()
	select {
	case <-started:
	case <-done:
		t.Fatalf("scan never reached remote: %v %+v", err, result)
	case <-time.After(4 * time.Second):
		t.Fatal("scan did not start")
	}
	for _, revision := range []int64{rev, rev + 1} {
		resp, raw = doJSON(t, srv, "POST", path, h, map[string]any{"action": "pause", "revision": revision})
		if resp.StatusCode != 409 {
			t.Fatalf("pause during scan %d %s", resp.StatusCode, raw)
		}
	}
	resp, raw = doJSON(t, srv, "POST", path, h, map[string]any{"action": "disconnect", "revision": rev + 1})
	if resp.StatusCode != 409 {
		t.Fatalf("disconnect during scan %d %s", resp.StatusCode, raw)
	}
	close(release)
	<-done
	lost := watchResult(t, result, err, "")
	if !lost.Lost || lost.Issue != "watcher_scan_unknown" || lost.Scan.Outcome != "unknown" {
		t.Fatal(lost)
	}
	watchCall(t, c, "change_watch", scan, "revision_conflict")
	status := watchCall(t, c, "get_watch_status", map[string]any{"edition_id": id, "source_id": "n1234a"}, "")
	if !status.Lost || status.Link.Revision != lost.Link.Revision {
		t.Fatal(status)
	}
	ack := watchCall(t, c, "change_watch", watchCommand(id, "scan", status.Link.Revision), "")
	if ack.Lost || ack.Issue != "watcher_scan_unknown" || ack.Reconciled || ack.Link.Revision <= status.Link.Revision {
		t.Fatal(ack)
	}
	var stages string
	if err := db.DB().QueryRow("SELECT group_concat(stage,',' ORDER BY seq) FROM watch_changes WHERE action='scan'").Scan(&stages); err != nil || stages != "pending,uncertain,unverified" {
		t.Fatal(stages, err)
	}
	f.Lock()
	defer f.Unlock()
	if f.scans != 1 || f.changes != 0 || f.adds != 1 {
		t.Fatal("duplicate write")
	}
	t.Log("pause conflicts=2 disconnect conflicts=1 scans=1 stages", stages)
}

func TestWatchMCPControls(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{dropPause: true}
	f.attach(t, srv)
	c := watchSession(t, srv)
	h, _ := browserSession(t, srv)
	preview := watchCall(t, c, "preview_watch", map[string]any{"url": watchURL}, "")
	if preview.Source != "n1234a" || preview.Edition != "" || preview.Remote.ID != "" {
		t.Fatal(preview)
	}
	req := map[string]any{"url": watchURL, "title": "Original", "monitor": true, "request_id": "one", "expect_new": true}
	saved := watchCall(t, c, "confirm_watch", req, "")
	if !saved.Link.Owned || saved.Remote.ID != "w1" {
		t.Fatal(saved)
	}
	id, rev := saved.Edition, saved.Link.Revision
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	if expectSuccess(t, resp, raw)["edition_id"] != id {
		t.Fatal("cross-adapter replay changed edition")
	}
	path := "/api/v1/library-browser/editions/" + id + "/watch/n1234a"
	resp, raw = doJSON(t, srv, "POST", path, h, map[string]any{"action": "pause", "revision": rev})
	lost := expectSuccess(t, resp, raw)
	if lost["issue"] == nil {
		t.Fatal("timeout hidden")
	}
	rev = int64(lost["link"].(map[string]any)["revision"].(float64))
	for _, action := range []string{"pause", "resume", "interval", "disconnect", "reconnect", "scan"} {
		cmd := watchCommand(id, action, rev)
		if action == "interval" {
			cmd["interval_seconds"] = 59
			watchCall(t, c, "change_watch", cmd, "invalid_argument")
			cmd["interval_seconds"] = 7200
		}
		out := watchCall(t, c, "change_watch", cmd, "")
		if out.Issue != "" || out.Link.Revision <= rev {
			t.Fatal(action, out)
		}
		switch action {
		case "pause":
			if !out.Reconciled || out.Link.Desired != "paused" {
				t.Fatal(out)
			}
		case "resume", "reconnect":
			if out.Link.Desired != "active" {
				t.Fatal(out)
			}
		case "interval":
			if out.Remote.Interval != 7200 {
				t.Fatal(out)
			}
		case "disconnect":
			if out.Link.Desired != "detached" {
				t.Fatal(out)
			}
		case "scan":
			if out.Scan.Outcome != "unchanged" {
				t.Fatal(out)
			}
		}
		watchCall(t, c, "change_watch", cmd, "revision_conflict")
		rev = out.Link.Revision
	}
	var enabled, count int
	if err := db.DB().QueryRow("SELECT enabled FROM acquisition_policies WHERE source_id='n1234a'").Scan(&enabled); err != nil || enabled != 0 {
		t.Fatal("download enabled", err)
	}
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_changes WHERE stage='reconciled' AND action='pause'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	f.Lock()
	defer f.Unlock()
	if f.changes != 3 || f.scans != 1 || f.adds != 1 {
		t.Fatal(f.changes, f.scans, f.adds)
	}
	t.Log("adds=1 writes=3 including 1 late pause reconciled scans=1 downloads enabled=0")
}

func TestWatchMCPAdoption(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{lost: true}
	f.attach(t, srv)
	c := watchSession(t, srv)
	watchCall(t, c, "preview_watch", map[string]any{"url": watchURL + "1/"}, "invalid_argument")
	req := map[string]any{"url": watchURL, "title": "Original", "monitor": true, "request_id": "lost"}
	for i := 0; i < 2; i++ {
		v := watchCall(t, c, "confirm_watch", req, "")
		if v.Issue != "watcher_reconciliation_required" || v.Link.Revision != 0 {
			t.Fatal(v)
		}
	}
	preview := watchCall(t, c, "preview_watch", map[string]any{"url": watchURL, "watch_id": "w1"}, "")
	if preview.Remote.ID != "w1" {
		t.Fatal(preview)
	}
	req["watch_id"] = preview.Remote.ID
	link := watchCall(t, c, "confirm_watch", req, "")
	if link.Link.Owned || link.Link.Revision == 0 {
		t.Fatal(link)
	}
	cmd := watchCommand(link.Edition, "pause", link.Link.Revision)
	watchCall(t, c, "change_watch", cmd, "forbidden")
	cmd["owned"] = true
	res, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: "change_watch", Arguments: cmd})
	if err == nil && !res.IsError {
		t.Fatal("accepted caller-supplied permission")
	}
	f.Lock()
	defer f.Unlock()
	if f.adds != 1 || f.scans != 0 || f.changes != 0 {
		t.Fatal("unexpected remote write")
	}
}
