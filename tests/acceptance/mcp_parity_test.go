package acceptance

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/httpapi"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/mcp"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type parityObject = map[string]any

// Simulate a provider outage after the catalog write.
type offlineCovers struct{ calls atomic.Int32 }

func (*offlineCovers) ID() string             { return "kitsu" }
func (*offlineCovers) Label() string          { return "offline" }
func (*offlineCovers) AttributionURL() string { return "https://example.invalid/" }
func (*offlineCovers) Kinds() []artwork.Kind  { return []artwork.Kind{artwork.KindBook} }
func (c *offlineCovers) Search(context.Context, string, artwork.Kind, int) ([]artwork.Candidate, error) {
	c.calls.Add(1)
	return nil, errors.New("offline")
}

func parityUpstream(t *testing.T) config.WatcherMCP {
	t.Helper()
	u := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	scans := []watcher.ScanSummary{}
	for i := range 10 {
		started := now.Add(time.Duration(i) * time.Minute)
		scans = append(scans, watcher.ScanSummary{Started: started, Finished: started.Add(time.Second), Result: "unchanged"})
	}
	items := []watcher.Item{}
	for i, n := range []int64{1, 210, 211} {
		removed := n == 211
		items = append(items, watcher.Item{ExternalID: fmt.Sprintf("N2166FE/%d", n), Number: &n, Kind: "chapter", Order: int64(i + 1), Removed: &removed})
	}
	watch := parityObject{"watch_id": "w", "publication_id": "pub", "original_url": "https://ncode.syosetu.com/n2166fe/", "source_type": "naro", "original_title": "Synthetic", "enabled": true, "interval_seconds": 3600, "can_scan": true, "last_checked_at": now.Add(time.Hour)}
	for name, body := range map[string]parityObject{
		"get_watch":              {"watch": watch, "publication": parityObject{"id": "pub", "source_id": "remote", "original_url": watch["original_url"]}, "source": parityObject{"id": "remote", "kind": "naro", "external_id": "N2166FE"}, "scans": scans, "observation": parityObject{"complete": true}},
		"list_release_inventory": {"watch_id": "w", "publication_id": "pub", "source_id": "remote", "external_work_reference": "ncode:N2166FE", "schema_version": "1.0", "canonical_source": "narou/n2166fe", "generation": "gen-1", "observed_at": now, "complete": true, "total_count": 3, "next_cursor": "", "items": items},
	} {
		u.AddTool(&sdk.Tool{Name: name, InputSchema: parityObject{"type": "object"}}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			raw, _ := json.Marshal(body)
			return &sdk.CallToolResult{StructuredContent: body, Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}}, nil
		})
	}
	server := httptest.NewServer(sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return u }, &sdk.StreamableHTTPOptions{Stateless: true}))
	t.Cleanup(server.Close)
	path := t.TempDir() + "/token"
	if err := os.WriteFile(path, []byte(strings.Repeat("f", 48)), 0600); err != nil {
		t.Fatal(err)
	}
	return config.WatcherMCP{Endpoint: server.URL + "/mcp", TokenFile: path}
}

type parityInvoke func(tool, path string, args parityObject) (json.RawMessage, string)

func parityBrowser(t *testing.T, cfg *config.Config, svc *app.Service, covers *artwork.Service, secret string) parityInvoke {
	t.Helper()
	srv, err := httpapi.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv.WithCatalog(svc).WithArtwork(covers)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	deadline := time.After(5 * time.Second)
	for srv.Addr() == nil {
		select {
		case err := <-done:
			done <- err
			t.Fatal(err)
		case <-deadline:
			t.Fatal("no browser listener")
		case <-time.After(time.Millisecond):
		}
	}
	base := "http://" + srv.Addr().String()
	cookie, csrf := "", ""
	c := http.Client{Timeout: 10 * time.Second}
	call := func(_, path string, args parityObject) (json.RawMessage, string) {
		t.Helper()
		method := "GET"
		var body io.Reader
		if args != nil {
			method = "POST"
			raw, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.NewReader(raw)
		}
		req, err := http.NewRequest(method, base+"/api/v1/"+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", base)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		req.Header.Set(httpapi.CSRFHeader, csrf)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		for _, v := range resp.Cookies() {
			if v.Name == httpapi.SessionCookieName {
				cookie = v.Name + "=" + v.Value
			}
		}
		var out struct {
			OK    bool
			Data  json.RawMessage
			Error struct{ Code string }
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.OK && out.Error.Code == "" {
			t.Fatalf("%s HTTP %d: %v", path, resp.StatusCode, err)
		}
		return out.Data, out.Error.Code
	}
	raw, code := call("", "session", parityObject{"owner_secret": secret})
	var login struct {
		CSRF string `json:"csrf_token"`
	}
	if code != "" || json.Unmarshal(raw, &login) != nil || login.CSRF == "" || cookie == "" {
		t.Fatal("login failed")
	}
	csrf = login.CSRF
	return call
}

func parityMCP(t *testing.T, mode, client, secret string, srv *mcp.Server) (parityInvoke, string) {
	t.Helper()
	var send func(string, parityObject) json.RawMessage
	var pipes *hermesStdio
	if mode == "stdio" {
		ctx, cancel := context.WithCancel(context.Background())
		input, writer := io.Pipe()
		reader, output := io.Pipe()
		done := make(chan error, 1)
		go func() { done <- srv.Run(ctx, input, output); output.Close() }()
		t.Cleanup(func() { writer.Close(); <-done; reader.Close(); cancel() })
		pipes = &hermesStdio{t: t, stdin: writer, scanner: bufio.NewScanner(reader), diag: &bytes.Buffer{}, deadline: 10 * time.Second}
		pipes.scanner.Buffer(nil, 2<<20)
		send = pipes.call
	} else {
		h := httptest.NewServer(srv.StreamableHTTP(mcp.HTTPOptions{SecretReader: func() ([]byte, error) { return []byte(secret), nil }}))
		t.Cleanup(h.Close)
		id := 0
		send = func(method string, params parityObject) json.RawMessage {
			id++
			status, raw, _ := hermesMCPOverHTTP(t, h.Client(), h.URL+"/mcp", secret, parityObject{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
			if status != 200 {
				t.Fatalf("MCP HTTP %d", status)
			}
			return raw
		}
	}
	send("initialize", parityObject{"protocolVersion": "2025-06-18", "capabilities": parityObject{}, "clientInfo": parityObject{"name": client, "version": "1", "title": client + "-model"}, "_meta": parityObject{"model": client + "-model"}})
	if pipes != nil {
		pipes.notify("notifications/initialized")
	}
	tools := send("tools/list", parityObject{})
	if !bytes.Contains(tools, []byte("create_confirmed")) {
		t.Fatal("missing direct creation")
	}
	return func(tool, _ string, args parityObject) (json.RawMessage, string) {
		raw := send("tools/call", parityObject{"name": tool, "arguments": args, "_meta": parityObject{"model": client + "-model"}})
		var out struct {
			IsError bool
			Content []struct{ Text string }
		}
		if json.Unmarshal(raw, &out) != nil || len(out.Content) == 0 {
			t.Fatalf("%s malformed response", tool)
		}
		data := json.RawMessage(out.Content[0].Text)
		if !out.IsError {
			return data, ""
		}
		var wire struct{ Code string }
		if json.Unmarshal(data, &wire) != nil || wire.Code == "" {
			t.Fatalf("%s untyped rejection: %s", tool, data)
		}
		return nil, wire.Code
	}, string(tools)
}
func TestMCPParity(t *testing.T) {
	type obj = parityObject
	var reference []any
	var descriptors string
	secretDir := t.TempDir()
	secret, err := httpapi.GenerateOwnerSecret(secretDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct{ mode, client string }{{"web", "browser"}, {"stdio", "alpha"}, {"stdio", "beta"}, {"http", "alpha"}, {"http", "beta"}} {
		t.Run(spec.mode+"-"+spec.client, func(t *testing.T) {
			ctx := t.Context()
			_, db := openService(t)
			root := t.TempDir()
			svc := app.NewService(db, app.WithLibraryRoot(root), app.WithArtworkServing(true))
			provider := new(offlineCovers)
			cache, err := artwork.NewCache(t.TempDir(), 1<<20, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			_, network := artwork.NewDefault()
			covers := artwork.NewService(db, artwork.NewRegistry(provider), network, cache)
			cfg := &config.Config{ListenAddr: "127.0.0.1:0", StateDir: secretDir, Artwork: true, Watcher: parityUpstream(t)}
			var call parityInvoke
			web := spec.mode == "web"
			if web {
				call = parityBrowser(t, cfg, svc, covers, secret)
			} else {
				remote, err := watcher.New(cfg.Watcher)
				if err != nil {
					t.Fatal(err)
				}
				var listed string
				call, listed = parityMCP(t, spec.mode, spec.client, secret, mcp.New(svc, nil).WithArtwork(covers, true).WithWatcher(remote))
				if descriptors != "" && descriptors != listed {
					t.Fatal("client changed capabilities")
				}
				descriptors = listed
			}
			var results []any
			invoke := func(tool, path string, args obj) (json.RawMessage, string) {
				t.Helper()
				a := maps.Clone(args)
				if web {
					if strings.HasPrefix(path, "GET ") {
						path = strings.TrimPrefix(path, "GET ")
						a = nil
					}
				} else {
					switch tool {
					case "create_entry", "write_relation", "write_origin", "update_catalog":
						a["actor"] = hermesActor()
					}
				}
				return call(tool, path, a)
			}
			ok := func(tool, path string, args obj) obj {
				t.Helper()
				raw, code := invoke(tool, path, args)
				if code != "" {
					t.Fatalf("%s failed %s", tool, code)
				}
				var out obj
				if err := json.Unmarshal(raw, &out); err != nil {
					t.Fatalf("%s decode: %v", tool, err)
				}
				return out
			}
			expect := func(tool, path string, args obj, code string) {
				t.Helper()
				_, got := invoke(tool, path, args)
				if got == "" || code != "" && got != code {
					t.Fatalf("%s code %q want %q", tool, got, code)
				}
				results = append(results, got)
			}
			create := obj{"request_id": "add", "kind": "web_novel", "titles": []obj{
				{"text": "星の物語", "kind": "original", "language": "ja", "preferred": true, "provenance": "manual"},
				{"text": "Повесть о звёздах", "kind": "alias", "language": "ru", "provenance": "manual"},
				{"text": "Star Tale", "kind": "alias", "language": "en", "provenance": "manual"},
				{"text": "Hoshi no monogatari", "kind": "alias", "provenance": "manual"},
			}}
			ids := ok("create_entry", "works", create)
			ed, work := ids["edition_id"].(string), ids["work_id"].(string)
			expect("search_artwork", "artwork/search", obj{"title": "Star Tale", "kind": "web_novel"}, "")
			if provider.calls.Load() == 0 || ok("create_entry", "works", create)["edition_id"] != ed {
				t.Fatal("cover failure undid creation or repeated add")
			}
			for _, title := range []string{"星の物語", "Повесть о звёздах", "Star Tale", "Hoshi no monogatari"} {
				raw, code := invoke("search_library", "GET works?query="+url.QueryEscape(title), obj{"query": title})
				if code != "" || !bytes.Contains(raw, []byte(work)) || !bytes.Contains(raw, []byte(ed)) {
					t.Fatalf("lookup %s %s %s", title, code, raw)
				}
			}
			results = append(results, provider.calls.Load())
			edition := func() obj { return ok("get_edition", "GET editions/"+ed, obj{"edition_id": ed}) }
			revision := func() int { return int(edition()["revision"].(float64)) }
			req := func(pos, key string) obj {
				intent := obj{"edits": []obj{{"edition_id": ed, "operation": "progress_recorded", "base_revision": revision(), "unit": "chapter", "position": pos}}}
				p := ok("preview_edits", "changes/preview", intent)
				if p["token"] == nil {
					t.Fatal("no eligible preview")
				}
				return obj{"intent": intent, "token": p["token"], "confirm": true, "request_id": key}
			}
			send := func(a obj) obj {
				x := ok("confirm_edits", "changes/confirm", a)
				if !reflect.DeepEqual(x, ok("confirm_edits", "changes/confirm", a)) {
					t.Fatal("receipt changed after retry")
				}
				return x
			}
			read := func(want string) {
				e := edition()
				got := e["progress"].(obj)["chapter"].(obj)["position"]
				if got != want {
					t.Fatalf("progress got %v want %s", got, want)
				}
				results = append(results, e["revision"], got)
			}
			send(req("42", "initial"))
			read("42")
			stale := req("100", "stale")
			batch := send(req("142", "correct"))
			expect("confirm_edits", "changes/confirm", stale, "conflict")
			read("142")
			undo := obj{"group_id": batch["group_id"]}
			preview := ok("preview_edits", "changes/preview", undo)
			send(obj{"intent": undo, "token": preview["token"], "confirm": true, "request_id": "undo"})
			read("42")
			expect("preview_edits", "changes/preview", undo, "conflict")
			_, other := seedWorkEdition(t, db, time.Now(), "Second", domain.KindManga)
			for _, tool := range []string{"write_relation", "write_origin"} {
				a := obj{"request_id": tool, "provenance": "manual", "expected_revision": revision()}
				route, key := "relations", "confirmed"
				if tool == "write_relation" {
					a["from_id"], a["to_id"], a["type"], a["scope"] = ed, other, "adaptation_of", "edition"
				} else {
					route, key = "origins", "claims"
					a["edition_id"], a["kind"] = ed, "original"
				}
				if web {
					a["state"] = "confirmed"
				} else {
					a["action"], a["user_instruction"], a["confirmation"] = "create_confirmed", "confirm this claim", true
				}
				out := ok(tool, route, a)
				rows := out[key].([]any)
				if len(rows) != 1 || rows[0].(obj)["state"] != "confirmed" || !reflect.DeepEqual(out, ok(tool, route, a)) {
					t.Fatalf("%s unexpected creation or replay %v", tool, out)
				}
				results = append(results, key, revision())
			}
			if _, err := svc.BindLibrarySource(ctx, app.BindSourceRequest{EditionID: ed, Provider: "narou", SourceID: "n2166fe", Language: "ja", Title: "Star Tale"}); err != nil {
				t.Fatal(err)
			}
			pub, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "narou", SourceID: "n2166fe", Language: "ja", Title: "Star Tale", Chapters: []app.PublishChapter{{Number: 1, Text: "synthetic-chapter"}}})
			if err != nil {
				t.Fatal(err)
			}
			before := revision()
			raw, code := invoke("read_original", "GET library-browser/editions/"+ed+"/reader/narou/n2166fe/"+pub.RevisionID+"?chapter=1", obj{"action": "chapter", "edition_id": ed, "provider": "narou", "source_id": "n2166fe", "revision": pub.RevisionID, "chapter": 1})
			if code != "" || !bytes.Contains(raw, []byte("synthetic-chapter")) || revision() != before {
				t.Fatalf("reader %s %s", code, raw)
			}
			lib, err := library.New(db.DB(), root)
			if err != nil {
				t.Fatal(err)
			}
			link, err := lib.ConfirmWatch(ctx, library.WatchIdentity{Producer: "release-watcher", WatchID: "w", PublicationID: "pub", RemoteSourceID: "remote", Provider: "narou", SourceID: "n2166fe", EditionID: ed}, true)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = lib.ObserveWatch(ctx, link, library.WatchObservation{State: "active"}); err != nil {
				t.Fatal(err)
			}
			readWatch := func() obj {
				return ok("get_watch_history", "GET library-browser/editions/"+ed+"/watch/n2166fe/history", obj{"edition_id": ed, "source_id": "n2166fe"})
			}
			if broken := readWatch(); broken["issue"] != "watcher_binding_changed" || broken["chapter"] != nil {
				t.Fatalf("misbound watch leaked a chapter %v", broken)
			}
			if _, err := db.BindReleaseBinding(ctx, "release-watcher", "pub", ed, "owner", time.Now()); err != nil {
				t.Fatal(err)
			}
			hist := readWatch()
			ch, _ := hist["chapter"].(obj)
			scans, _ := hist["scans"].([]any)
			imports := ok("list_releases", "GET editions/"+ed+"/releases", obj{"edition_id": ed})
			if ch["number"] != float64(210) || len(scans) != 10 || len(imports["items"].([]any)) != 0 {
				t.Fatalf("history %v imports %v", hist, imports)
			}
			results = append(results, ch["number"], len(scans))
			var jobs int
			countJobs := func(want int) {
				if err := db.DB().QueryRow("SELECT COUNT(*) FROM download_jobs").Scan(&jobs); err != nil || jobs != want {
					t.Fatalf("jobs %d want %d: %v", jobs, want, err)
				}
			}
			countJobs(0)
			job := obj{"provider": "narou", "source_id": "n2166fe", "missing_chapters": []int{210}}
			if web {
				job["trigger"] = "manual"
			} else {
				job["confirm"] = true
			}
			scheduled := ok("create_download_job", "library-browser/download-jobs", job)
			id := scheduled["id"].(string)
			check := ok("get_library_job", "GET library-browser/download-jobs/"+id, obj{"job_id": id})
			if check["id"] != id || check["status"] != "queued" || !reflect.DeepEqual(check["missing_chapters"], []any{float64(210)}) {
				t.Fatalf("job %v", check)
			}
			results = append(results, check["status"], check["missing_chapters"])
			countJobs(1)
			// Only this fake worker can take the explicit job. No downloader process runs.
			run, claimed, err := lib.ClaimAcquisitionRun(ctx, id, time.Minute)
			if err != nil || !reflect.DeepEqual(claimed.MissingChapters, []int{210}) {
				t.Fatalf("worker: %v %v", claimed, err)
			}
			if err = lib.FinishAcquisitionRun(ctx, run, "failed", "simulated failure", "", "", "", nil, ""); err != nil {
				t.Fatal(err)
			}
			if err = lib.FailStagedAttempt(ctx, run, "failed"); err != nil {
				t.Fatal(err)
			}
			countJobs(1)
			failed := ok("get_library_job", "GET library-browser/download-jobs/"+id, obj{"job_id": id})
			if failed["status"] != "failed" || failed["id"] != id {
				t.Fatalf("lost job %v", failed)
			}
			results = append(results, failed["status"])
			if !web {
				history := ok("get_history", "", obj{"work_id": work})
				if len(history["items"].([]any)) == 0 {
					t.Fatal("empty work history")
				}
				editTitle := func(action string, extra obj) {
					maps.Copy(extra, obj{"request_id": action, "action": action, "target_scope": "edition", "edition_id": ed, "expected_revision": revision()})
					ok("update_catalog", "", extra)
				}
				editTitle("add_title", obj{"add_titles": []obj{{"text": "First Alias", "kind": "alias", "provenance": "manual"}, {"text": "Second Alias", "kind": "alias", "provenance": "manual"}}})
				aliases := map[string]string{}
				for _, v := range edition()["titles"].([]any) {
					row := v.(obj)
					aliases[row["text"].(string)] = row["id"].(string)
				}
				editTitle("set_preferred_title", obj{"preferred_title_id": aliases["First Alias"]})
				editTitle("retire_title", obj{"retire_title_ids": []string{aliases["Second Alias"]}})
				preferred := false
				for _, v := range edition()["titles"].([]any) {
					row := v.(obj)
					if row["text"] == "Second Alias" {
						t.Fatal("retired alias still active")
					}
					if row["text"] == "First Alias" && row["preferred"] == true {
						preferred = true
					}
				}
				if !preferred {
					t.Fatal("missing preferred edition alias")
				}
				for _, action := range []string{"archive", "unarchive"} {
					ok("update_catalog", "", obj{"request_id": action, "action": action, "target_scope": "edition", "edition_id": ed, "expected_revision": revision()})
					var archived bool
					if err := db.DB().QueryRow("SELECT archived_at IS NOT NULL FROM editions WHERE id=?", ed).Scan(&archived); err != nil || archived != (action == "archive") {
						t.Fatalf("%s %t %v", action, archived, err)
					}
				}
			}
			if reference == nil {
				reference = results
			} else if !reflect.DeepEqual(results, reference) {
				t.Fatalf("effective outcomes %v want %v", results, reference)
			}
			t.Logf("4 titles, failed cover after add, stale + replay, chapter 1, Watcher 210 (10 checks, 0 imports), one queued job. Outcomes %v", results)
		})
	}
}
