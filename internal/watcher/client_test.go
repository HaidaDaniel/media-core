package watcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const example = "https://ncode.syosetu.com/n1234a/"
const testToken = "synthetic-watcher-secret-only-for-loopback"

var bound = Binding{"watch_fixture", "pub_fixture", "src_fixture", "ncode:N1234A"}

type toolFunc func(context.Context, map[string]any) any

func clientFor(t *testing.T, h http.Handler) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte(testToken+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := New(config.WatcherMCP{Endpoint: server.URL + "/mcp", TokenFile: path})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func stub(t *testing.T, tools map[string]toolFunc) *Client {
	s := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	for name, invoke := range tools {
		s.AddTool(&mcp.Tool{Name: name, InputSchema: map[string]string{"type": "object"}}, func(ctx context.Context, r *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args map[string]any
			if json.Unmarshal(r.Params.Arguments, &args) != nil {
				return nil, fmt.Errorf("invalid arguments")
			}
			body := invoke(ctx, args)
			failed := false
			if code, ok := body.(Failure); ok {
				failed = true
				body = map[string]any{"error": map[string]string{"code": string(code), "message": testToken}}
			}
			raw, err := json.Marshal(body)
			return &mcp.CallToolResult{IsError: failed, StructuredContent: body, Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}}}, err
		})
	}
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{Stateless: true})
	return clientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testToken || r.URL.Path != "/mcp" {
			http.Error(w, "denied", 401)
			return
		}
		h.ServeHTTP(w, r)
	}))
}

func watch() map[string]any {
	return map[string]any{"watch_id": bound.WatchID, "publication_id": bound.PublicationID, "original_url": example, "source_type": "naro", "enabled": true, "interval_seconds": 3600}
}
func show(_ context.Context, args map[string]any) any {
	if args["watch_id"] != bound.WatchID {
		return Failure("not_found")
	}
	return map[string]any{"watch": watch(), "publication": map[string]any{"id": bound.PublicationID, "source_id": bound.SourceID, "original_url": example}, "source": map[string]any{"id": bound.SourceID, "kind": "naro", "external_id": "N1234A"}}
}
func list(watches ...any) any {
	return map[string]any{"watches": append([]any{}, watches...), "truncated": false, "total": len(watches)}
}
func constant(value any) toolFunc { return func(context.Context, map[string]any) any { return value } }

func TestWatcherReconcileTimedOutAdd(t *testing.T) {
	var created atomic.Int32
	c := stub(t, map[string]toolFunc{
		"list_watches": func(context.Context, map[string]any) any {
			if created.Load() > 0 {
				return list(watch())
			}
			return list()
		},
		"get_watch": show,
		"add_watch": func(ctx context.Context, args map[string]any) any {
			if args["url"] != example {
				t.Error(args)
			}
			created.Add(1)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
			return watch()
		},
	})
	c.timeout = 350 * time.Millisecond
	ctx := t.Context()
	found, err := c.Ensure(ctx, example, "")
	if err != nil || found.Created || !found.Reconciled || found.Binding != bound {
		t.Fatalf("ambiguous outcome %+v %v", found, err)
	}
	retry, err := c.Ensure(ctx, example, "")
	if err != nil || retry.Created || retry.Binding != bound || created.Load() != 1 {
		t.Fatalf("duplicate: %+v %v %d", retry, err, created.Load())
	}
}

func TestWatcherTruncationAndReadOnly(t *testing.T) {
	watches := make([]any, 200)
	for i := range watches {
		w := watch()
		w["watch_id"] = fmt.Sprintf("other%d", i)
		w["original_url"] = fmt.Sprintf("https://ncode.syosetu.com/n%04da/", i)
		watches[i] = w
	}
	c := stub(t, map[string]toolFunc{"list_watches": constant(map[string]any{"watches": watches, "total": 201, "truncated": true}), "get_watch": show,
		"add_watch":    func(context.Context, map[string]any) any { t.Error("blind add"); return nil },
		"remove_watch": func(context.Context, map[string]any) any { t.Error("disallowed tool"); return nil }})
	if _, err := c.Ensure(t.Context(), example, ""); err != Uncertain {
		t.Fatal(err)
	}
	got, err := c.Ensure(t.Context(), example, bound.WatchID)
	if err != nil || got.Binding != bound || got.Created {
		t.Fatal(got, err)
	}
	if _, err := c.SetEnabled(t.Context(), bound, false); err != WriteDisabled {
		t.Fatal(err)
	}
	if _, err := c.Inventory(t.Context(), bound, "", "", 50); err != Unsupported {
		t.Fatal(err)
	}
	if err := c.call(t.Context(), "remove_watch", nil, nil); err != Unsupported {
		t.Fatal(err)
	}
}

func TestWatcherControl(t *testing.T) {
	add := watch()
	add["created"] = true
	add["external_work_reference"] = bound.Reference
	paused := watch()
	paused["enabled"] = false
	c := stub(t, map[string]toolFunc{
		"list_watches": constant(list()), "get_watch": show, "add_watch": constant(add),
		"pause_watch": constant(paused), "resume_watch": constant(watch()),
		"set_watch_interval": func(ctx context.Context, args map[string]any) any {
			if args["interval"] != "2h0m0s" || args["watch_id"] != bound.WatchID {
				t.Error(args)
			}
			w := watch()
			w["interval_seconds"] = 7200
			return w
		},
	})
	confirmed, err := c.Ensure(t.Context(), example, "")
	if err != nil || !confirmed.Created || confirmed.Binding != bound {
		t.Fatal(confirmed, err)
	}
	for _, enabled := range []bool{false, true} {
		if _, err := c.SetEnabled(t.Context(), bound, enabled); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.SetInterval(t.Context(), bound, 2*time.Hour); err != nil {
		t.Fatal(err)
	}
	wrong := bound
	wrong.SourceID = "different"
	if _, err := c.SetEnabled(t.Context(), wrong, true); err != Uncertain {
		t.Fatal(err)
	}
}

func TestWatcherFailures(t *testing.T) {
	c := stub(t, map[string]toolFunc{"list_events": constant(Failure("not_found")), "list_release_inventory": constant(Failure("stale_generation")), "list_watches": constant(Failure("mcp_rate_limited"))})
	if _, err := c.Events(t.Context(), bound, "lost", 100); err != CursorLost {
		t.Fatal(err)
	}
	if _, err := c.Inventory(t.Context(), bound, "key", "g1", 100); err != Stale {
		t.Fatal(err)
	}
	if _, err := c.List(t.Context()); err != RateLimited || strings.Contains(err.Error(), testToken) {
		t.Fatal("diagnostic not sanitized")
	}
	if err := os.Chmod(c.cfg.TokenFile, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := c.List(t.Context()); err != Unauthorized {
		t.Fatal(err)
	}
	var requests atomic.Int32
	redirect := clientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/mcp" {
			t.Error("followed redirect", r.URL.Path)
		}
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	}))
	if _, err := redirect.List(t.Context()); err == nil || requests.Load() < 1 || requests.Load() > 2 {
		t.Fatal("unexpected discovery / legacy initialization count", requests.Load())
	}
	giant := clientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", maxResponse+1)))
	}))
	if _, err := giant.List(t.Context()); err == nil {
		t.Fatal("accepted oversized response")
	}
}

func TestWatcherPages(t *testing.T) {
	content := func(name string) any {
		data, err := os.ReadFile("../../tests/contracts/release-watcher/v1/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var obj map[string]any
		if err := json.Unmarshal(data, &obj); err != nil {
			t.Fatal(err)
		}
		if result, ok := obj["result"]; ok {
			obj = result.(map[string]any)
		}
		return obj["structuredContent"]
	}
	first, second, third, partial := content("inventory-page1"), content("inventory-page2"), content("inventory-page3"), content("inventory-partial")
	c := stub(t, map[string]toolFunc{"list_events": constant(content("events-mcp")), "list_release_inventory": func(_ context.Context, args map[string]any) any {
		if args["watch_id"] != bound.WatchID {
			t.Error(args)
		}
		if args["after"] != nil && args["generation"] != "g1" {
			t.Error(args)
		}
		switch args["after"] {
		case nil:
			return first
		case "key-A":
			return second
		case "key-B":
			return third
		default:
			return partial
		}
	}})
	var after, generation string
	for _, count := range []int{100, 100, 11} {
		p, err := c.Inventory(t.Context(), bound, after, generation, 100)
		if err != nil || len(p.Items) != count || *p.Total != 211 {
			t.Fatalf("page %v %d", err, len(p.Items))
		}
		after, generation = *p.Next, p.Generation
	}
	if after != "" {
		t.Fatal("unconsumed continuation")
	}
	events, err := c.Events(t.Context(), bound, "", 100)
	if err != nil || len(events.Events) != 2 || *events.Next != "evt_002" {
		t.Fatal(err)
	}
	c = stub(t, map[string]toolFunc{"list_release_inventory": constant(partial), "list_events": constant(content("events-empty"))})
	p, err := c.Inventory(t.Context(), bound, "", "", 100)
	if err != Partial || len(p.Items) != 1 || *p.Total != 211 {
		t.Fatal("partial baseline not held", err)
	}
	events, err = c.Events(t.Context(), bound, "evt_002", 100)
	if err != nil || len(events.Events) != 0 || *events.Next != "" {
		t.Fatal(err)
	}
}

func TestEnsureRequiresConclusiveDiscovery(t *testing.T) {
	for _, kind := range []string{"missing-type", "conflicting-type", "not-found", "no-get", "no-add"} {
		t.Run(kind, func(t *testing.T) {
			var attempts atomic.Int32
			row := watch()
			catalog := map[string]toolFunc{
				"add_watch":    func(context.Context, map[string]any) any { attempts.Add(1); return Failure("not_found") },
				"list_watches": constant(list()), "get_watch": show,
			}
			want := Uncertain
			switch kind {
			case "missing-type":
				delete(row, "source_type")
				catalog["list_watches"] = constant(list(row))
				want = Malformed
			case "conflicting-type":
				row["source_type"] = "feed"
				catalog["list_watches"] = constant(list(row))
			case "not-found":
				catalog["list_watches"] = constant(Failure("not_found"))
			case "no-get":
				delete(catalog, "get_watch")
				want = Unsupported
			case "no-add":
				delete(catalog, "add_watch")
				want = WriteDisabled
			}
			_, err := stub(t, catalog).Ensure(t.Context(), example, "")
			if err != want || attempts.Load() != 0 {
				t.Fatalf("result=%v, adds=%d", err, attempts.Load())
			}
		})
	}
}

func TestWatcherHTTPFailure(t *testing.T) {
	if _, err := New(config.WatcherMCP{}); err != Disabled {
		t.Fatal(err)
	}
	for status, want := range map[int]Failure{401: Unauthorized, 403: Unauthorized, 429: RateLimited, 500: Unavailable} {
		c := clientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, testToken, status) }))
		if _, err := c.List(t.Context()); err != want {
			t.Errorf("http %d: got %v want %v", status, err, want)
		}
	}
}
