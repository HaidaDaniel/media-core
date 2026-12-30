package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This fixture only speaks MCP on loopback. No source fetches.
type browserWatchFixture struct {
	dropPause bool
	sync.Mutex
	preflight                               chan struct{}
	scans                                   int
	scanError                               string
	scanPartial                             bool
	noScan                                  bool
	removed                                 bool
	started, release                        chan struct{}
	exists, lost, truncated, denied, paused bool
	adds, changes, seconds                  int
}

func (f *browserWatchFixture) attach(t *testing.T, srv *Server) {
	t.Helper()
	s := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	tools := []string{"list_watches", "get_watch", "list_release_inventory", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"}
	if !f.noScan {
		tools = append(tools, "scan_watch")
	}
	for _, tool := range tools {
		s.AddTool(&mcp.Tool{Name: tool, InputSchema: map[string]string{"type": "object"}}, func(ctx context.Context, r *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args map[string]any
			if json.Unmarshal(r.Params.Arguments, &args) != nil {
				return nil, fmt.Errorf("bad arguments")
			}
			f.Lock()
			defer f.Unlock()
			if f.seconds == 0 {
				f.seconds = 3600
			}
			watch := func() map[string]any {
				row := map[string]any{"source_type": "naro", "original_title": "Watcher title", "watch_id": "w1", "publication_id": "p1", "enabled": !f.paused, "interval_seconds": f.seconds, "original_url": watchURL}
				if f.removed {
					row["removed_at"] = "2026-12-02T00:00:00Z"
					row["enabled"] = false
				}
				if f.scans > 0 {
					row["last_success_at"] = "2026-12-01T09:01:00Z"
				}
				return row
			}
			var body any
			var problem string
			switch tool {
			case "list_watches":
				rows := []any{}
				if f.exists {
					rows = append(rows, watch())
				}
				if f.truncated {
					rows = nil
					for i := 0; i < 200; i++ {
						row := watch()
						row["watch_id"] = fmt.Sprintf("other%d", i)
						row["original_url"] = fmt.Sprintf("https://ncode.syosetu.com/n%04db/", i)
						rows = append(rows, row)
					}
					body = map[string]any{"watches": rows, "truncated": true, "total": 201}
				} else {
					body = map[string]any{"watches": rows, "total": len(rows), "truncated": false}
				}
				if f.denied {
					problem = "policy_denied"
				}
			case "get_watch":
				if f.preflight != nil {
					close(f.preflight)
					f.preflight = nil
					<-f.release
				}
				if !f.exists || args["watch_id"] != "w1" {
					problem = "not_found"
					break
				}
				body = map[string]any{"watch": watch(), "publication": map[string]any{"id": "p1", "source_id": "s1", "original_url": watchURL}, "source": map[string]any{"id": "s1", "kind": "naro", "external_id": "N1234A"}}
				body.(map[string]any)["observation"] = map[string]any{"complete": true}
				body.(map[string]any)["scans"] = []any{map[string]any{"started_at": "2026-12-01T04:00:00Z", "finished_at": "2026-12-01T04:01:00Z", "result": "error", "events_created": 0, "error_message": "PRIVATE_MESSAGE"}}
			case "list_release_inventory":
				if args["watch_id"] != "w1" {
					t.Error("wrong inventory")
				}
				body = map[string]any{"watch_id": "w1", "publication_id": "p1", "source_id": "s1", "external_work_reference": "ncode:N1234A", "schema_version": "1.0", "canonical_source": "narou/n1234a", "generation": "v1", "observed_at": "2026-12-01T04:00:00Z", "total_count": 2, "complete": true, "next_cursor": "", "items": []any{
					map[string]any{"number": 21, "kind": "chapter", "order": 1, "external_id": "N1234A/21", "removed": false},
					map[string]any{"number": 35, "kind": "chapter", "order": 2, "external_id": "N1234A/35", "removed": true},
				}}
			case "scan_watch":
				f.scans++
				if len(args) != 1 || args["watch_id"] != "w1" || !f.exists || f.paused {
					t.Error("unbound or paused scan", args)
				}
				if f.started != nil {
					close(f.started)
					<-f.release
				}
				problem = f.scanError
				body = map[string]any{"watch_id": "w1", "publication_id": "p1", "outcome": "unchanged", "partial": f.scanPartial, "events_created": 0, "generation": "g3", "last_success_at": "2026-12-01T09:01:00Z", "next_allowed_at": "2026-12-01T09:02:00Z"}
			case "add_watch":
				f.adds++
				if f.exists || args["url"] != watchURL {
					t.Error("duplicate or incorrect add")
				}
				f.exists = true
				row := watch()
				row["created"], row["external_work_reference"] = true, "ncode:N1234A"
				body = row
				if f.lost {
					problem = "timeout"
					f.truncated = true
				}
			default:
				if args["watch_id"] != "w1" {
					t.Error("incorrect target")
				}
				f.changes++
				if tool == "set_watch_interval" {
					if args["interval"] != "2h0m0s" {
						t.Error("unexpected interval")
					}
					f.seconds = 7200
				} else {
					f.paused = tool == "pause_watch"
					if f.paused && f.dropPause {
						problem = "timeout"
						f.dropPause = false
					}
				}
				body = watch()
			}
			if problem != "" {
				body = map[string]any{"error": map[string]string{"code": problem, "message": "never-print-provider-error"}}
			}
			raw, e := json.Marshal(body)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}}, StructuredContent: body, IsError: problem != ""}, e
		})
	}
	server := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{Stateless: true}))
	t.Cleanup(server.Close)
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("temporary-test-credential-for-browser-only"), 0600); err != nil {
		t.Fatal(err)
	}
	srv.cfg.Watcher = config.WatcherMCP{Endpoint: server.URL + "/mcp", TokenFile: file}
}

func TestBrowserWatchLostReply(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{lost: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	submit := func(req map[string]any) map[string]any {
		t.Helper()
		resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, req)
		if strings.Contains(string(raw), "never-print") || strings.Contains(string(raw), srv.cfg.Watcher.TokenFile) {
			t.Fatal("private diagnostic escaped")
		}
		return expectSuccess(t, resp, raw)
	}
	req := map[string]any{"url": watchURL, "title": "Original", "monitor": true, "request_id": "lost"}
	for i := 0; i < 2; i++ {
		result := submit(req)
		if result["issue"] != "watcher_reconciliation_required" || result["bound"] != true || result["link"] != nil {
			t.Fatal(result)
		}
	}
	req["watch_id"] = "w1"
	req["title"] = "Do not overwrite"
	saved := submit(req)
	link := saved["link"].(map[string]any)
	if link["owned"] != false || saved["title"] != "Original" || link["observed"] != "active" {
		t.Fatal(saved)
	}
	if submit(req)["link"].(map[string]any)["revision"] != link["revision"] {
		t.Fatal("replay mutated link")
	}
	path := "/api/v1/library-browser/editions/" + saved["edition_id"].(string) + "/watch/n1234a"
	for _, action := range []string{"pause", "interval", "resume"} {
		command := map[string]any{"revision": link["revision"], "action": action}
		resp, raw := doJSON(t, srv, "POST", path, h, command)
		if resp.StatusCode != 403 {
			t.Fatalf("adopted %s %s", action, raw)
		}
	}
	resp, raw := doJSON(t, srv, "POST", path, h, map[string]any{"revision": link["revision"], "action": "disconnect"})
	if expectSuccess(t, resp, raw)["link"].(map[string]any)["desired"] != "detached" {
		t.Fatal("disconnect")
	}
	if submit(req)["link"].(map[string]any)["desired"] != "detached" {
		t.Fatal("replay undid disconnect")
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_links WHERE owned=0 AND desired='detached'").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	f.Lock()
	defer f.Unlock()
	if f.adds != 1 || f.changes != 0 {
		t.Fatal(f.adds, f.changes)
	}
}

func TestWatchOverviewAndHistory(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{exists: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	list := watchPath + "overview"
	resp, raw := doJSON(t, srv, "GET", list, nil, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatal(resp.StatusCode)
	}
	resp, raw = doJSON(t, srv, "GET", list, h, nil)
	if item := expectSuccess(t, resp, raw)["items"].([]any)[0].(map[string]any); item["work_id"] != nil {
		t.Fatal("unlinked", item)
	}
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "journal", "title": "Title"})
	work := expectSuccess(t, resp, raw)
	resp, raw = doJSON(t, srv, "GET", list, h, nil)
	if item := expectSuccess(t, resp, raw)["items"].([]any)[0].(map[string]any); item["work_id"] != work["work_id"] {
		t.Fatal("not linked", item)
	}
	path := "/api/v1/library-browser/editions/" + work["edition_id"].(string) + "/watch/n1234a/history"
	resp, raw = doJSON(t, srv, "GET", path, nil, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatal(resp.StatusCode)
	}
	resp, raw = doJSON(t, srv, "GET", path, h, nil)
	out := expectSuccess(t, resp, raw)
	ch, ok := out["chapter"].(map[string]any)
	if !ok || fmt.Sprint(ch["number"]) != "21" || len(out["scans"].([]any)) != 1 || strings.Contains(string(raw), "PRIVATE_MESSAGE") || f.scans != 0 || f.adds != 0 {
		t.Fatal(out)
	}
	resp, raw = doJSON(t, srv, "GET", strings.Replace(path, "n1234a", "n3456a", 1), h, nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("wrong source returned")
	}
	f.Lock()
	f.removed = true
	f.Unlock()
	resp, raw = doJSON(t, srv, "GET", list, h, nil)
	item := expectSuccess(t, resp, raw)["items"].([]any)[0].(map[string]any)
	resp, raw = doJSON(t, srv, "GET", path, h, nil)
	history := expectSuccess(t, resp, raw)
	for _, row := range []map[string]any{item, history} {
		if row["removed_at"] == nil || row["enabled"] != false || row["next_at"] != nil || row["chapter"] != nil {
			t.Fatal("removed subscription", row)
		}
	}
}

func TestBrowserWatchOwned(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "monitor": true, "request_id": "own", "title": "My work"})
	data := expectSuccess(t, resp, raw)
	link := data["link"].(map[string]any)
	if link["owned"] != true {
		t.Fatal(data)
	}
	path := "/api/v1/library-browser/editions/" + data["edition_id"].(string) + "/watch/n1234a"
	for _, step := range []struct{ action, state string }{{"pause", "paused"}, {"resume", "active"}, {"interval", "active"}, {"disconnect", "detached"}, {"reconnect", "active"}} {
		cmd := map[string]any{"revision": link["revision"], "action": step.action}
		if step.action == "interval" {
			cmd["interval_seconds"] = 7200
		}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		link = expectSuccess(t, resp, raw)["link"].(map[string]any)
		if link["desired"] != step.state || step.state != "detached" && link["observed"] != step.state {
			t.Fatal(link)
		}
		resp, raw = doJSON(t, srv, "POST", path, h, cmd)
		if resp.StatusCode != 409 {
			t.Fatalf("stale replay %d %s", resp.StatusCode, raw)
		}
	}
	resp, raw = doJSON(t, srv, "GET", path, h, nil)
	if expectSuccess(t, resp, raw)["remote"].(map[string]any)["interval_seconds"] != float64(7200) {
		t.Fatal("interval lost")
	}
	resp, raw = doJSON(t, srv, "GET", strings.Replace(path, data["edition_id"].(string), "wrong", 1), h, nil)
	if resp.StatusCode != 409 {
		t.Fatalf("wrong edition %d %s", resp.StatusCode, raw)
	}
	f.Lock()
	defer f.Unlock()
	if f.adds != 1 || f.changes != 3 {
		t.Fatal(f.adds, f.changes)
	}
}

func TestBrowserWatchPreviewDenial(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{exists: true, denied: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	for _, deny := range []bool{true, false} {
		f.Lock()
		f.denied = deny
		f.Unlock()
		resp, raw := doJSON(t, srv, "POST", watchPath+"preview", h, map[string]string{"url": watchURL})
		result := expectSuccess(t, resp, raw)
		if deny && (result["issue"] != "watcher_policy_denied" || strings.Contains(string(raw), "never-print")) {
			t.Fatal(result)
		}
		if !deny && result["title"] != "Watcher title" {
			t.Fatal(result)
		}
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM works").Scan(&n); err != nil || n != 0 {
		t.Fatal(err, n)
	}
}

func TestBrowserWatchExistingBinding(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	f := &browserWatchFixture{exists: true, paused: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	_, right := seedWork(t, svc, "right", []store.TitleInput{titleInput("Japanese", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	_, wrong := seedWork(t, svc, "wrong", []store.TitleInput{titleInput("Different", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	if _, err := db.BindReleaseBinding(t.Context(), "release-watcher", "p1", *right, "local", time.Now()); err != nil {
		t.Fatal(err)
	}
	resp, raw := doJSON(t, srv, "POST", watchPath+"preview", h, map[string]string{"url": watchURL})
	if expectSuccess(t, resp, raw)["edition_id"] != *right {
		t.Fatal("missing publication match")
	}
	req := map[string]any{"url": watchURL, "title": "Remote", "watch_id": "w1", "monitor": true, "edition_id": *wrong, "request_id": "bind"}
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM content_sources").Scan(&n); resp.StatusCode != 409 || err != nil || n != 0 {
		t.Fatal(string(raw), err, n)
	}
	if _, err := svc.BindLibrarySource(t.Context(), app.BindSourceRequest{Provider: "narou", SourceID: "n1234a", EditionID: *right, Title: "Keep title", Language: "ja-JP"}); err != nil {
		t.Fatal(err)
	}
	req["edition_id"] = *right
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	view := expectSuccess(t, resp, raw)
	src, err := svc.LibrarySource(t.Context(), "narou", "n1234a")
	if err != nil || src.Source.Language != "ja-JP" || src.Source.Title != "Keep title" || view["link"].(map[string]any)["desired"] != "paused" {
		t.Fatal(view, err)
	}
}

func TestBrowserWatchRecoverPausedAdoption(t *testing.T) {
	srv, _, db := startLibraryServer(t)
	f := &browserWatchFixture{exists: true, paused: true}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	req := map[string]any{"url": watchURL, "title": "Paused", "monitor": true, "watch_id": "w1", "request_id": "retry", "expect_new": true}
	if _, err := db.DB().Exec("CREATE TRIGGER stop_pause BEFORE UPDATE ON watch_links WHEN NEW.desired='paused' BEGIN SELECT RAISE(ABORT,'interrupted'); END"); err != nil {
		t.Fatal(err)
	}
	resp, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	if resp.StatusCode != 500 {
		t.Fatal(string(raw))
	}
	if _, err := db.DB().Exec("DROP TRIGGER stop_pause"); err != nil {
		t.Fatal(err)
	}
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	v := expectSuccess(t, resp, raw)
	link := v["link"].(map[string]any)
	f.Lock()
	defer f.Unlock()
	if link["desired"] != "paused" || link["observed"] != "paused" || link["owned"] != false || f.adds != 0 || f.changes != 0 {
		t.Fatal(v)
	}
}

func TestBrowserWatchStaleCreation(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	f := &browserWatchFixture{}
	f.attach(t, srv)
	h, _ := browserSession(t, srv)
	_, ed := seedWork(t, svc, "other", []store.TitleInput{titleInput("Same", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	req := map[string]any{"url": watchURL, "title": "Same"}
	resp, raw := doJSON(t, srv, "POST", watchPath+"preview", h, req)
	token := expectSuccess(t, resp, raw)["match"].(map[string]any)["candidate_token"]
	resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": watchURL, "title": "Same", "edition_id": *ed, "request_id": "winner"})
	expectSuccess(t, resp, raw)
	for key, value := range map[string]any{"distinct_token": token, "expect_new": true} {
		req := map[string]any{"url": watchURL, "title": "Same", "request_id": "other-tab", "monitor": true, key: value}
		resp, raw = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
		if resp.StatusCode != 409 {
			t.Fatal(string(raw))
		}
	}
	f.Lock()
	defer f.Unlock()
	if f.adds != 0 {
		t.Fatalf("added %d watches on an unchosen edition", f.adds)
	}
}
