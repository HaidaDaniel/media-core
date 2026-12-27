package httpapi

import (
	"strings"
	"testing"
	"time"
)

// The browser can name only the local edition and source. The producer
// identity, publication and revision come from the confirmed binding.
func TestBrowserWatchScan(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "own-scan", "title": "Book"})
	data := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	link := data["link"].(map[string]any)
	post := map[string]any{"revision": link["revision"], "action": "scan"}
	resp, raw = doJSON(t, srv, "POST", path, h, post)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), `"outcome":"unchanged"`) {
		t.Fatalf("scan not confirmed: %d %s", resp.StatusCode, raw)
	}
	data = expectSuccess(t, resp, raw)
	next := data["link"].(map[string]any)
	if next["generation"] != link["generation"] || next["event_cursor"] != link["event_cursor"] || next["revision"] == link["revision"] {
		t.Fatal(next)
	}
	resp, raw = doJSON(t, srv, "POST", path, h, post)
	if resp.StatusCode != 409 {
		t.Fatalf("replay: %d %s", resp.StatusCode, raw)
	}
}

func TestBrowserWatchScanAdmission(t *testing.T) {
	for _, test := range []struct {
		name   string
		f      *browserWatchFixture
		status int
		issue  string
		calls  int
	}{
		{"unsupported", &browserWatchFixture{noScan: true}, 200, "watcher_unsupported", 0},
		{"adopted", &browserWatchFixture{exists: true}, 403, "", 0},
		{"remote-paused", &browserWatchFixture{}, 200, "watcher_inactive", 0},
		{"local-paused", &browserWatchFixture{}, 409, "", 0},
		{"detached", &browserWatchFixture{}, 409, "", 0},
		{"revoked", &browserWatchFixture{}, 409, "", 0},
		{"lost-response", &browserWatchFixture{scanError: "scan_interrupted"}, 200, "watcher_scan_unknown", 1},
		{"incomplete", &browserWatchFixture{scanPartial: true}, 200, "", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv, _, db := startLibraryServer(t)
			f := test.f
			f.attach(t, srv)
			h, _ := browserSession(t, srv)
			resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "confirm", "title": "Book"})
			view := expectSuccess(t, resp, raw)
			path := "/api/v1/library-browser/editions/" + view["edition_id"].(string) + "/watch/n1234a"
			rev := view["link"].(map[string]any)["revision"]
			switch test.name {
			case "remote-paused":
				f.Lock()
				f.paused = true
				f.Unlock()
			case "local-paused", "detached":
				cmd := "pause"
				if test.name == "detached" {
					cmd = "disconnect"
				}
				resp, raw = doJSON(t, srv, "POST", path, h, map[string]any{"action": cmd, "revision": rev})
				rev = expectSuccess(t, resp, raw)["link"].(map[string]any)["revision"]
			case "revoked":
				if _, err := db.DB().Exec("DELETE FROM import_bindings WHERE publication_id='p1'"); err != nil {
					t.Fatal(err)
				}
			}
			cmd := map[string]any{"action": "scan", "revision": rev}
			resp, raw = doJSON(t, srv, "POST", path, h, cmd)
			if resp.StatusCode != test.status || strings.Contains(string(raw), "never-print-provider-error") {
				t.Fatalf("%d %s", resp.StatusCode, raw)
			}
			if test.status == 200 {
				v := expectSuccess(t, resp, raw)
				if test.issue != "" && test.issue != v["issue"] {
					t.Fatal(v)
				}
				switch test.name {
				case "incomplete":
					if v["scan"].(map[string]any)["partial"] != true {
						t.Fatal(v)
					}
				case "unsupported":
					if v["remote"].(map[string]any)["can_scan"] != false {
						t.Fatal(v)
					}
				case "lost-response":
					if v["scan"].(map[string]any)["outcome"] != "unknown" || v["remote"].(map[string]any)["last_success_at"] == nil {
						t.Fatal(v)
					}
					resp, raw = doJSON(t, srv, "POST", path, h, cmd)
					if resp.StatusCode != 409 {
						t.Fatal(string(raw))
					}
					resp, raw = doJSON(t, srv, "GET", path, h, nil)
					latest := expectSuccess(t, resp, raw)
					if latest["issue"] != nil || latest["scan"] != nil || latest["remote"].(map[string]any)["last_success_at"] == nil {
						t.Fatal(latest)
					}
				}
			}
			f.Lock()
			defer f.Unlock()
			if f.scans != test.calls {
				t.Fatalf("calls %d want %d", f.scans, test.calls)
			}
		})
	}
}

func TestBrowserWatchScanOverlap(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{started: make(chan struct{}), release: make(chan struct{})}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "overlap", "title": "Book"})
	view := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + view["edition_id"].(string) + "/watch/n1234a"
	cmd := map[string]any{"action": "scan", "revision": view["link"].(map[string]any)["revision"]}
	done := make(chan int, 1)
	go func() {
		defer close(done)
		r, _ := doJSON(t, srv, "POST", path, h, cmd)
		done <- r.StatusCode
	}()
	select {
	case <-f.started:
	case <-time.After(3 * time.Second):
		close(f.release)
		t.Fatal("first scan never started")
	}
	resp, raw = doJSON(t, srv, "POST", path, h, cmd)
	close(f.release)
	if status := <-done; status != 200 || resp.StatusCode != 409 {
		t.Fatalf("first %d, replay %d %s", status, resp.StatusCode, raw)
	}
	f.Lock()
	defer f.Unlock()
	if f.scans != 1 {
		t.Fatal(f.scans)
	}
}

func TestBrowserWatchScanRevokedDuringDiscovery(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "grant", "title": "Book"})
	view := expectSuccess(t, resp, raw)
	path := "/api/v1/library-browser/editions/" + view["edition_id"].(string) + "/watch/n1234a"
	cmd := map[string]any{"action": "scan", "revision": view["link"].(map[string]any)["revision"]}
	pending := make(chan struct{})
	f.Lock()
	f.preflight, f.release = pending, make(chan struct{})
	f.Unlock()
	done := make(chan int, 1)
	go func() {
		defer close(done)
		r, _ := doJSON(t, srv, "POST", path, h, cmd)
		done <- r.StatusCode
	}()
	func() {
		defer close(f.release)
		select {
		case <-pending:
		case <-time.After(3 * time.Second):
			t.Fatal("producer status not requested")
		}
		r, b := doJSON(t, srv, "DELETE", "/api/v1/releases/bindings", h, map[string]any{"request_id": "revoke", "publication_id": "p1"})
		expectSuccess(t, r, b)
	}()
	if status := <-done; status != 409 {
		t.Fatalf("stale grant: %d", status)
	}
	resp, raw = doJSON(t, srv, "GET", path, h, nil)
	status := expectSuccess(t, resp, raw)
	f.Lock()
	defer f.Unlock()
	if status["remote"] != nil || status["issue"] != "watcher_binding_changed" || f.scans != 0 {
		t.Fatal(status, f.scans)
	}
}
