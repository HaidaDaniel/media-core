package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	watchTestURL     = "https://ncode.syosetu.com/n2166fe/"
	watchTestSource  = "n2166fe"
	watchTestToken   = "synthetic-watcher-token-only-for-loopback-tests-0123456789"
	watchOtherURL    = "https://ncode.syosetu.com/n3456b/"
	watchOtherSource = "n3456b"
	watchLinkedID    = "w2166fe"
	watchUnlinkedID  = "w3456b"
	watchPrivateDiag = "PRIVATE_UPSTREAM_DIAGNOSTIC"
)

type fakeInventoryPage struct {
	After string
	Items []watcher.Item
	Next  string
	Total int64
}

type fakeWatchRecord struct {
	WatchID         string
	PublicationID   string
	SourceID        string
	ExternalID      string
	URL             string
	Title           string
	Enabled         bool
	RemovedAt       *time.Time
	IntervalSeconds int64
	LastChecked     *time.Time
	LastSuccess     *time.Time
	NextCheck       *time.Time
	CheckFailed     bool
	Complete        *bool
	Observed        time.Time
	Generation      string
	Scans           []watcher.ScanSummary
	Pages           []fakeInventoryPage
}

type fakeWatchServer struct {
	mu           sync.Mutex
	records      map[string]*fakeWatchRecord
	order        []string
	calls        map[string]int
	listErr      string
	getErr       string
	listTotal    int
	blockEntered chan struct{}
	blockRelease chan struct{}
	blockOnce    sync.Once
	tokenPath    string
	client       *watcher.Client
}

func watchBool(value bool) *bool { return &value }

func watchChapter(number int64, title string, order int64, removed bool, externalID string) watcher.Item {
	n := number
	ord := order
	r := removed
	t := title
	if externalID == "" {
		externalID = fmt.Sprintf("N2166FE/%d", number)
	}
	return watcher.Item{
		ExternalID: externalID, Number: &n, Kind: "chapter", Title: &t,
		Order: ord, Removed: &r,
	}
}

func baseWatchTime() time.Time {
	return time.Date(2026, 12, 1, 4, 0, 0, 0, time.UTC)
}

func tenUnchangedScans() []watcher.ScanSummary {
	base := baseWatchTime()
	out := make([]watcher.ScanSummary, 0, 10)
	for i := 0; i < 10; i++ {
		started := base.Add(time.Duration(i) * time.Minute)
		out = append(out, watcher.ScanSummary{
			Started: started, Finished: started.Add(30 * time.Second),
			Result: "unchanged", Events: 0,
		})
	}
	return out
}

func newFakeWatchServer(t *testing.T) *fakeWatchServer {
	t.Helper()
	f := &fakeWatchServer{
		records: map[string]*fakeWatchRecord{},
		calls:   map[string]int{},
	}
	base := baseWatchTime()
	lastChecked := base.Add(10 * time.Minute)
	lastSuccess := base.Add(10 * time.Minute)
	nextCheck := base.Add(time.Hour)
	f.records[watchLinkedID] = &fakeWatchRecord{
		WatchID: watchLinkedID, PublicationID: "p2166fe", SourceID: "s2166fe",
		ExternalID: "N2166FE", URL: watchTestURL, Title: "Watcher 2166fe",
		Enabled: true, IntervalSeconds: 3600,
		LastChecked: &lastChecked, LastSuccess: &lastSuccess, NextCheck: &nextCheck,
		Complete: watchBool(true), Observed: base.Add(5 * time.Minute),
		Generation: "gen-1", Scans: tenUnchangedScans(),
		Pages: []fakeInventoryPage{
			{
				After: "",
				Items: []watcher.Item{
					watchChapter(1, "Chapter 1", 1, false, ""),
					watchChapter(210, "Chapter 210", 2, false, ""),
				},
				Next: "page2", Total: 3,
			},
			{
				After: "page2",
				Items: []watcher.Item{
					watchChapter(211, "Chapter 211", 3, true, ""),
				},
				Next: "", Total: 3,
			},
		},
	}
	f.records[watchUnlinkedID] = &fakeWatchRecord{
		WatchID: watchUnlinkedID, PublicationID: "p3456b", SourceID: "s3456b",
		ExternalID: "N3456B", URL: watchOtherURL, Title: "Watcher other",
		Enabled: true, IntervalSeconds: 3600, Complete: watchBool(true),
		Observed: base.Add(5 * time.Minute), Generation: "gen-1",
	}
	f.order = []string{watchLinkedID, watchUnlinkedID}

	s := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "fake-watcher", Version: "1"}, nil)
	tools := []string{
		"list_watches", "get_watch", "list_release_inventory",
		"scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval",
	}
	for _, toolName := range tools {
		name := toolName
		s.AddTool(&mcpsdk.Tool{Name: name, InputSchema: map[string]string{"type": "object"}}, func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
			var args map[string]any
			if len(req.Params.Arguments) > 0 {
				if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
					return nil, fmt.Errorf("invalid arguments")
				}
			}
			f.mu.Lock()
			f.calls[name]++
			entered, release := f.blockEntered, f.blockRelease
			f.mu.Unlock()
			if name == "get_watch" && release != nil {
				if entered != nil {
					f.blockOnce.Do(func() { close(entered) })
				}
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-release:
				}
			}
			body, problem := f.respond(name, args)
			return fakeToolResult(body, problem), nil
		})
	}
	handler := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return s }, &mcpsdk.StreamableHTTPOptions{Stateless: true})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+watchTestToken || r.URL.Path != "/mcp" {
			http.Error(w, "denied", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	tokenPath := t.TempDir() + "/token"
	if err := os.WriteFile(tokenPath, []byte(watchTestToken+"\n"), 0600); err != nil {
		t.Fatalf("write watcher token: %v", err)
	}
	f.tokenPath = tokenPath
	client, err := watcher.New(config.WatcherMCP{Endpoint: server.URL + "/mcp", TokenFile: tokenPath})
	if err != nil {
		t.Fatalf("watcher client: %v", err)
	}
	f.client = client
	return f
}

func fakeToolResult(body any, problem string) *mcpsdk.CallToolResult {
	if problem != "" {
		body = map[string]any{"error": map[string]string{"code": problem, "message": watchPrivateDiag}}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return &mcpsdk.CallToolResult{IsError: true, Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: `{"error":{"code":"internal"}}`}}}
	}
	return &mcpsdk.CallToolResult{
		IsError:           problem != "",
		StructuredContent: body,
		Content:           []mcpsdk.Content{&mcpsdk.TextContent{Text: string(raw)}},
	}
}

func (f *fakeWatchServer) watchJSON(rec *fakeWatchRecord) map[string]any {
	row := map[string]any{
		"watch_id": rec.WatchID, "publication_id": rec.PublicationID,
		"original_url": rec.URL, "source_type": "naro", "original_title": rec.Title,
		"enabled": rec.Enabled, "interval_seconds": rec.IntervalSeconds, "can_scan": true,
	}
	if rec.LastChecked != nil {
		row["last_checked_at"] = rec.LastChecked
	}
	if rec.LastSuccess != nil {
		row["last_success_at"] = rec.LastSuccess
	}
	if rec.NextCheck != nil {
		row["next_check_at"] = rec.NextCheck
	}
	if rec.RemovedAt != nil {
		row["removed_at"] = rec.RemovedAt
	}
	if rec.CheckFailed {
		row["last_error_category"] = "source_failed"
	}
	return row
}

func (f *fakeWatchServer) respond(toolName string, args map[string]any) (any, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch toolName {
	case "list_watches":
		if f.listErr != "" {
			return nil, f.listErr
		}
		rows := make([]any, 0, len(f.order))
		for _, id := range f.order {
			if rec := f.records[id]; rec != nil {
				rows = append(rows, f.watchJSON(rec))
			}
		}
		total := len(rows)
		if f.listTotal > total {
			total = f.listTotal
		}
		return map[string]any{"watches": rows, "total": total, "truncated": total > len(rows)}, ""
	case "get_watch":
		if f.getErr != "" {
			return nil, f.getErr
		}
		watchID, _ := args["watch_id"].(string)
		rec := f.records[watchID]
		if rec == nil {
			return nil, "not_found"
		}
		scans := rec.Scans
		if scans == nil {
			scans = []watcher.ScanSummary{}
		}
		body := map[string]any{
			"watch": f.watchJSON(rec),
			"publication": map[string]any{
				"id": rec.PublicationID, "source_id": rec.SourceID, "original_url": rec.URL,
			},
			"source": map[string]any{
				"id": rec.SourceID, "kind": "naro", "external_id": rec.ExternalID,
			},
			"scans": scans,
		}
		if rec.Complete != nil {
			body["observation"] = map[string]any{"complete": *rec.Complete}
		}
		return body, ""
	case "list_release_inventory":
		watchID, _ := args["watch_id"].(string)
		rec := f.records[watchID]
		if rec == nil {
			return nil, "not_found"
		}
		if rec.Complete == nil {
			return nil, "unavailable"
		}
		after, _ := args["after"].(string)
		generation, _ := args["generation"].(string)
		if generation != "" && generation != rec.Generation {
			return nil, "stale_generation"
		}
		var page *fakeInventoryPage
		for i := range rec.Pages {
			if rec.Pages[i].After == after {
				page = &rec.Pages[i]
				break
			}
		}
		if page == nil {
			return nil, "invalid_cursor"
		}
		items := page.Items
		if items == nil {
			items = []watcher.Item{}
		}
		return map[string]any{
			"watch_id": rec.WatchID, "publication_id": rec.PublicationID,
			"source_id": rec.SourceID, "external_work_reference": "ncode:" + rec.ExternalID,
			"schema_version": "1.0", "canonical_source": "narou/" + strings.ToLower(rec.ExternalID),
			"generation": rec.Generation, "observed_at": rec.Observed,
			"complete": *rec.Complete, "total_count": page.Total,
			"next_cursor": page.Next, "items": items,
		}, ""
	case "scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval":
		return nil, "write_disabled"
	default:
		return nil, "invalid_argument"
	}
}

func (f *fakeWatchServer) resetCalls() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = map[string]int{}
}

func (f *fakeWatchServer) callCount(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[name]
}

func (f *fakeWatchServer) update(watchID string, fn func(*fakeWatchRecord)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f.records[watchID])
}

func (f *fakeWatchServer) setErrors(listErr, getErr string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listErr, f.getErr = listErr, getErr
}

func (f *fakeWatchServer) blockGetWatch(entered, release chan struct{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blockEntered, f.blockRelease = entered, release
}

type watchTestEnv struct {
	t        *testing.T
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan error
	stateDir string
	root     string
	db       *store.Database
	svc      *app.Service
	session  *mcpsdk.ClientSession
	closed   bool
}

func openWatchTestEnv(t *testing.T, watcherClient *watcher.Client) *watchTestEnv {
	t.Helper()
	base := t.TempDir()
	stateDir := base + "/state"
	root := base + "/library"
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	maint, err := store.OpenForMaintenance(stateDir)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(maint.DB()); err != nil {
		maint.Close()
		t.Fatalf("migrations: %v", err)
	}
	if err := maint.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}
	db, err := store.Open(stateDir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc := app.NewService(db, app.WithLibraryRoot(root))
	srv := NewWithRuntime(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), RuntimeConfig{}).WithWatcher(watcherClient)
	srvT, cliT := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, srvT) }()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "watch-reads-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, cliT, nil)
	if err != nil {
		cancel()
		<-done
		db.Close()
		t.Fatalf("connect: %v", err)
	}
	env := &watchTestEnv{
		t: t, ctx: ctx, cancel: cancel, done: done,
		stateDir: stateDir, root: root, db: db, svc: svc, session: session,
	}
	t.Cleanup(env.close)
	return env
}

func (e *watchTestEnv) close() {
	if e.closed {
		return
	}
	e.closed = true
	e.cancel()
	<-e.done
	if err := e.db.Close(); err != nil {
		e.t.Errorf("close database: %v", err)
	}
}

func (e *watchTestEnv) call(name string, args map[string]any) *mcpsdk.CallToolResult {
	e.t.Helper()
	return callTool(e.t, &libraryFixture{ctx: e.ctx, service: e.svc, db: e.db, session: e.session}, name, args)
}

func watchDecode(t *testing.T, res *mcpsdk.CallToolResult, dst any) {
	t.Helper()
	if res.IsError {
		t.Fatalf("tool failed: %s", resultText(t, res))
	}
	if err := json.Unmarshal([]byte(resultText(t, res)), dst); err != nil {
		t.Fatalf("decode tool result: %v (%s)", err, resultText(t, res))
	}
}

func seedLinkedWatch(t *testing.T, env *watchTestEnv, f *fakeWatchServer) app.WatchView {
	t.Helper()
	view, err := env.svc.ConfirmWatch(env.ctx, f.client, app.WatchConfirmation{
		WatchBook: app.WatchBook{URL: watchTestURL, Title: "Synthetic 210"},
		RequestID: "watch-0218", Monitor: true,
	}, app.Actor{Principal: "test", Origin: domain.OriginUser})
	if err != nil {
		t.Fatalf("confirm linked watch: %v", err)
	}
	if view.WorkID == "" || view.EditionID == "" || view.Link == nil {
		t.Fatalf("linked watch setup = %+v", view)
	}
	return view
}

type watchDBState struct {
	Links     int
	Revision  int64
	Inbox     int
	Bindings  int
	Downloads int
}

func snapshotWatchDB(t *testing.T, env *watchTestEnv) watchDBState {
	t.Helper()
	var state watchDBState
	if err := env.db.DB().QueryRow(`SELECT count(*), COALESCE(MAX(revision), 0) FROM watch_links`).Scan(&state.Links, &state.Revision); err != nil {
		t.Fatal(err)
	}
	for query, target := range map[string]*int{
		`SELECT count(*) FROM watch_inbox`:     &state.Inbox,
		`SELECT count(*) FROM import_bindings`: &state.Bindings,
		`SELECT count(*) FROM download_jobs`:   &state.Downloads,
	} {
		if err := env.db.DB().QueryRow(query).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	return state
}

func TestMCPWatchReadToolsListAndDisabled(t *testing.T) {
	env := openWatchTestEnv(t, nil)
	result, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	want := map[string]bool{
		ToolListWatches: false, ToolGetWatchStatus: false, ToolGetWatchHistory: false,
	}
	for _, tool := range result.Tools {
		if _, ok := want[tool.Name]; !ok {
			continue
		}
		want[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("%s must be read-only: %+v", tool.Name, tool.Annotations)
		}
		if strings.TrimSpace(tool.Description) == "" {
			t.Fatalf("%s has no description", tool.Name)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("tools/list missing %s", name)
		}
	}

	var list watchListView
	watchDecode(t, env.call(ToolListWatches, map[string]any{}), &list)
	if list.Issue != watcher.Disabled || list.Items == nil || len(list.Items) != 0 ||
		list.Total != 0 || list.Truncated {
		t.Fatalf("disabled overview = %+v", list)
	}

	workID := seedWork(t, env.db, store.TitleInput{Text: "Saved Watch Source", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	if _, err := env.svc.BindLibrarySource(env.ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: "n1234a", EditionID: editionID, Language: "ja", Title: "Saved source",
	}); err != nil {
		t.Fatalf("bind saved source: %v", err)
	}
	var status watchStatusView
	watchDecode(t, env.call(ToolGetWatchStatus, map[string]any{
		"edition_id": editionID, "source_id": "n1234a",
	}), &status)
	if !status.Bound || status.Link != nil || status.Remote != nil || status.State != "saved" ||
		status.WorkID != workID || status.EditionID != editionID || status.SourceID != "n1234a" ||
		status.Issue != "" || status.InventoryComplete != nil || status.Scans == nil || len(status.Scans) != 0 {
		t.Fatalf("saved association status = %+v", status)
	}
	if code := failureCode(t, env.call(ToolGetWatchHistory, map[string]any{
		"edition_id": editionID, "source_id": "n1234a",
	})); code != "not_found" {
		t.Fatalf("history without subscription = %q, want not_found", code)
	}
	if code := failureCode(t, env.call(ToolGetWatchStatus, map[string]any{
		"edition_id": editionID, "source_id": "n9999z",
	})); code != "not_found" {
		t.Fatalf("unknown source status = %q, want not_found", code)
	}
}

func TestMCPWatchOverviewStatusAndHistory(t *testing.T) {
	f := newFakeWatchServer(t)
	env := openWatchTestEnv(t, f.client)
	// Construction and tools/list must not contact the Watcher.
	if len(f.calls) != 0 {
		t.Fatalf("eager Watcher contact before tool calls: %v", f.calls)
	}
	if _, err := env.session.ListTools(env.ctx, nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	f.mu.Lock()
	earlyCalls := len(f.calls)
	f.mu.Unlock()
	if earlyCalls != 0 {
		t.Fatalf("tools/list contacted Watcher: %v", f.calls)
	}

	linked := seedLinkedWatch(t, env, f)
	f.resetCalls()
	before := snapshotWatchDB(t, env)

	var list watchListView
	listRes := env.call(ToolListWatches, map[string]any{})
	watchDecode(t, listRes, &list)
	if list.Issue != "" || list.Total != 2 || list.Truncated || len(list.Items) != 2 {
		t.Fatalf("overview = %+v", list)
	}
	items := map[string]watchListItem{}
	for _, item := range list.Items {
		items[item.WatchID] = item
	}
	linkedItem := items[watchLinkedID]
	if linkedItem.WorkID != linked.WorkID || linkedItem.State != "active" || !linkedItem.Enabled ||
		linkedItem.Failed || linkedItem.CheckedAt == nil || linkedItem.NextAt == nil ||
		linkedItem.RemovedAt != nil || !strings.Contains(linkedItem.Source, "N2166FE") {
		t.Fatalf("linked overview item = %+v", linkedItem)
	}
	unlinkedItem := items[watchUnlinkedID]
	if unlinkedItem.WorkID != "" || unlinkedItem.State != "active" || !strings.Contains(unlinkedItem.Source, "N3456B") {
		t.Fatalf("unlinked overview item = %+v", unlinkedItem)
	}

	// Compare semantic fields with the shared browser service.
	directOverview, err := env.svc.WatchOverview(env.ctx, f.client)
	if err != nil {
		t.Fatalf("direct WatchOverview: %v", err)
	}
	if directOverview.Total != list.Total || directOverview.Truncated != list.Truncated || len(directOverview.Items) != len(list.Items) {
		t.Fatalf("direct overview differs: %+v vs %+v", directOverview, list)
	}

	var status watchStatusView
	statusRes := env.call(ToolGetWatchStatus, map[string]any{
		"edition_id": linked.EditionID, "source_id": watchTestSource,
	})
	watchDecode(t, statusRes, &status)
	if !status.Bound || status.State != "active" || status.WorkID != linked.WorkID ||
		status.EditionID != linked.EditionID || status.SourceID != watchTestSource ||
		status.Issue != "" || status.Link == nil || status.Remote == nil ||
		status.InventoryComplete == nil || !*status.InventoryComplete ||
		status.Link.WatchID != watchLinkedID || status.Link.Desired != "active" ||
		status.Link.Observed != "active" || status.Link.Revision == 0 ||
		status.Remote.Enabled != true || status.Remote.CatalogComplete == nil || !*status.Remote.CatalogComplete ||
		status.Remote.IntervalSeconds != 3600 || len(status.Scans) != 10 {
		t.Fatalf("status = %+v", status)
	}
	for _, scan := range status.Scans {
		if scan.Result != "unchanged" || scan.Events != 0 {
			t.Fatalf("status scan = %+v", scan)
		}
	}
	directStatus, err := env.svc.WatchStatus(env.ctx, f.client, linked.EditionID, watchTestSource)
	if err != nil {
		t.Fatalf("direct WatchStatus: %v", err)
	}
	if directStatus.WorkID != status.WorkID || directStatus.EditionID != status.EditionID ||
		directStatus.Issue != status.Issue || directStatus.Link == nil ||
		directStatus.Link.Revision != status.Link.Revision || directStatus.Remote == nil ||
		(*directStatus.Remote.Complete != *status.InventoryComplete) ||
		len(directStatus.Remote.Recent) != len(status.Scans) {
		t.Fatalf("direct status differs: %+v vs %+v", directStatus, status)
	}

	var history watchHistoryView
	historyRes := env.call(ToolGetWatchHistory, map[string]any{
		"edition_id": linked.EditionID, "source_id": watchTestSource,
	})
	watchDecode(t, historyRes, &history)
	if history.WorkID != linked.WorkID || history.EditionID != linked.EditionID ||
		history.WatchID != watchLinkedID || history.SourceID != watchTestSource ||
		history.State != "active" || history.Issue != "" || !history.Enabled || history.Failed ||
		history.LastCheck == nil || history.LastSuccess == nil || history.Next == nil ||
		history.Removed != nil || len(history.Scans) != 10 || history.Chapter == nil ||
		history.Chapter.Number != 210 || history.Chapter.Title != "Chapter 210" {
		t.Fatalf("history = %+v", history)
	}
	directHistory, err := env.svc.WatchHistory(env.ctx, f.client, linked.EditionID, watchTestSource)
	if err != nil {
		t.Fatalf("direct WatchHistory: %v", err)
	}
	if directHistory.WorkID != history.WorkID || directHistory.WatchID != history.WatchID ||
		directHistory.Enabled != history.Enabled || directHistory.Removed != nil ||
		len(directHistory.Scans) != len(history.Scans) ||
		directHistory.Chapter == nil || history.Chapter == nil ||
		directHistory.Chapter.Number != history.Chapter.Number {
		t.Fatalf("direct history differs: %+v vs %+v", directHistory, history)
	}

	// list_releases remains the imported-event projection and does not
	// turn into Watcher history.
	var releases struct {
		Items []any `json:"items"`
	}
	releasesRes := env.call(ToolListReleases, map[string]any{"edition_id": linked.EditionID})
	watchDecode(t, releasesRes, &releases)
	if len(releases.Items) != 0 {
		t.Fatalf("release list = %+v", releases)
	}

	after := snapshotWatchDB(t, env)
	if after != before {
		t.Fatalf("watch reads mutated local state: before=%+v after=%+v", before, after)
	}
	for _, name := range []string{"scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"} {
		if got := f.callCount(name); got != 0 {
			t.Fatalf("%s called %d times during read tools", name, got)
		}
	}
	for _, res := range []*mcpsdk.CallToolResult{listRes, statusRes, historyRes, releasesRes} {
		text := resultText(t, res)
		for _, forbidden := range []string{
			watchTestToken, f.tokenPath, watchPrivateDiag, `"publication_id"`,
			`"remote_source_id"`, `"event_cursor"`, `"generation"`, `"producer"`,
			"p2166fe", "s2166fe",
		} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("watch response leaked %q: %s", forbidden, text)
			}
		}
	}
}

func TestMCPWatchReadStates(t *testing.T) {
	start := func(t *testing.T) (*fakeWatchServer, *watchTestEnv, app.WatchView) {
		t.Helper()
		f := newFakeWatchServer(t)
		env := openWatchTestEnv(t, f.client)
		linked := seedLinkedWatch(t, env, f)
		f.resetCalls()
		return f, env, linked
	}
	statusOf := func(t *testing.T, env *watchTestEnv, linked app.WatchView) (*mcpsdk.CallToolResult, watchStatusView) {
		t.Helper()
		res := env.call(ToolGetWatchStatus, map[string]any{
			"edition_id": linked.EditionID, "source_id": watchTestSource,
		})
		var out watchStatusView
		watchDecode(t, res, &out)
		return res, out
	}
	historyOf := func(t *testing.T, env *watchTestEnv, linked app.WatchView) (*mcpsdk.CallToolResult, watchHistoryView) {
		t.Helper()
		res := env.call(ToolGetWatchHistory, map[string]any{
			"edition_id": linked.EditionID, "source_id": watchTestSource,
		})
		var out watchHistoryView
		watchDecode(t, res, &out)
		return res, out
	}

	t.Run("paused subscription retains confirmed chapter and clears next time", func(t *testing.T) {
		f, env, linked := start(t)
		f.update(watchLinkedID, func(r *fakeWatchRecord) {
			r.Enabled = false
			r.NextCheck = nil
		})
		_, status := statusOf(t, env, linked)
		if status.State != "paused" || status.Remote == nil || status.Remote.Enabled ||
			status.Link == nil || status.Link.Desired != "active" ||
			status.InventoryComplete == nil || !*status.InventoryComplete {
			t.Fatalf("paused status = %+v", status)
		}
		_, history := historyOf(t, env, linked)
		if history.State != "paused" || history.Enabled || history.Removed != nil ||
			history.Next != nil || history.Chapter == nil || history.Chapter.Number != 210 {
			t.Fatalf("paused history = %+v", history)
		}
	})

	t.Run("removed subscription is distinct and has no confirmed chapter", func(t *testing.T) {
		f, env, linked := start(t)
		removedAt := baseWatchTime().Add(20 * time.Minute)
		f.update(watchLinkedID, func(r *fakeWatchRecord) {
			r.Enabled = false
			r.RemovedAt = &removedAt
			r.NextCheck = nil
		})
		var list watchListView
		watchDecode(t, env.call(ToolListWatches, map[string]any{}), &list)
		var item watchListItem
		for _, row := range list.Items {
			if row.WatchID == watchLinkedID {
				item = row
			}
		}
		if item.State != "removed" || item.RemovedAt == nil || item.Enabled || item.NextAt != nil {
			t.Fatalf("removed overview item = %+v", item)
		}
		_, status := statusOf(t, env, linked)
		if status.State != "removed" || status.Remote == nil || status.Remote.RemovedAt == nil {
			t.Fatalf("removed status = %+v", status)
		}
		_, history := historyOf(t, env, linked)
		if history.State != "removed" || history.Removed == nil || history.Enabled ||
			history.Next != nil || history.Chapter != nil || len(history.Scans) != 10 {
			t.Fatalf("removed history = %+v", history)
		}
	})

	t.Run("partial inventory is unconfirmed and missing snapshot stays null", func(t *testing.T) {
		f, env, linked := start(t)
		f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Complete = watchBool(false) })
		_, status := statusOf(t, env, linked)
		if status.InventoryComplete == nil || *status.InventoryComplete ||
			status.Remote == nil || status.Remote.CatalogComplete == nil || *status.Remote.CatalogComplete {
			t.Fatalf("partial status = %+v", status)
		}
		_, history := historyOf(t, env, linked)
		if history.Chapter != nil {
			t.Fatalf("partial history fabricated chapter: %+v", history.Chapter)
		}

		f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Complete = nil })
		_, missing := statusOf(t, env, linked)
		if missing.InventoryComplete != nil || missing.Remote == nil || missing.Remote.CatalogComplete != nil {
			t.Fatalf("missing snapshot status = %+v", missing)
		}
		f.resetCalls()
		_, missingHistory := historyOf(t, env, linked)
		if missingHistory.Chapter != nil || f.callCount("list_release_inventory") != 0 {
			t.Fatalf("missing snapshot history = %+v inventoryCalls=%d", missingHistory, f.callCount("list_release_inventory"))
		}
	})

	t.Run("complete empty inventory differs from partial and missing", func(t *testing.T) {
		f, env, linked := start(t)
		f.update(watchLinkedID, func(r *fakeWatchRecord) {
			r.Complete = watchBool(true)
			r.Pages = []fakeInventoryPage{{After: "", Items: []watcher.Item{}, Next: "", Total: 0}}
		})
		_, status := statusOf(t, env, linked)
		if status.InventoryComplete == nil || !*status.InventoryComplete {
			t.Fatalf("empty complete status = %+v", status)
		}
		_, history := historyOf(t, env, linked)
		if history.Chapter != nil || f.callCount("list_release_inventory") == 0 {
			t.Fatalf("empty complete history = %+v inventoryCalls=%d", history, f.callCount("list_release_inventory"))
		}
	})

	t.Run("foreign NCODE on page two never confirms a chapter", func(t *testing.T) {
		f, env, linked := start(t)
		f.update(watchLinkedID, func(r *fakeWatchRecord) {
			r.Complete = watchBool(true)
			r.Pages = []fakeInventoryPage{
				{
					After: "",
					Items: []watcher.Item{
						watchChapter(1, "Chapter 1", 1, false, ""),
						watchChapter(210, "Chapter 210", 2, false, ""),
					},
					Next: "page2", Total: 3,
				},
				{
					After: "page2",
					Items: []watcher.Item{
						watchChapter(211, "Foreign 211", 3, true, "N9999Z/211"),
					},
					Next: "", Total: 3,
				},
			}
		})
		_, history := historyOf(t, env, linked)
		if history.Chapter != nil {
			t.Fatalf("foreign NCODE confirmed chapter: %+v", history.Chapter)
		}
		if f.callCount("list_release_inventory") < 2 {
			t.Fatalf("expected both inventory pages to be checked, calls=%d", f.callCount("list_release_inventory"))
		}
	})

	t.Run("missing history is an empty list without fabricated scans", func(t *testing.T) {
		f, env, linked := start(t)
		f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Scans = []watcher.ScanSummary{} })
		_, status := statusOf(t, env, linked)
		_, history := historyOf(t, env, linked)
		if status.Scans == nil || len(status.Scans) != 0 ||
			history.Scans == nil || len(history.Scans) != 0 || history.LastCheck == nil {
			t.Fatalf("missing history status=%+v history=%+v", status, history)
		}
	})

	t.Run("failed refresh clears unconfirmed data and reports the outage", func(t *testing.T) {
		f, env, linked := start(t)
		_, firstStatus := statusOf(t, env, linked)
		_, firstHistory := historyOf(t, env, linked)
		if firstHistory.Chapter == nil || firstHistory.Chapter.Number != 210 ||
			firstStatus.Remote == nil {
			t.Fatalf("initial reads failed: status=%+v history=%+v", firstStatus, firstHistory)
		}
		f.setErrors("unavailable", "unavailable")
		_, status := statusOf(t, env, linked)
		if status.Issue != watcher.Unavailable || status.Remote != nil ||
			status.InventoryComplete != nil || status.State != "unknown" ||
			status.Link == nil || len(status.Scans) != 0 || status.WorkID != linked.WorkID {
			t.Fatalf("failed status = %+v", status)
		}
		_, history := historyOf(t, env, linked)
		if history.Issue != watcher.Unavailable || history.Chapter != nil ||
			history.State != "unknown" || history.Enabled || history.LastCheck != nil ||
			history.LastSuccess != nil || history.Next != nil || len(history.Scans) != 0 {
			t.Fatalf("failed history = %+v", history)
		}
		var list watchListView
		watchDecode(t, env.call(ToolListWatches, map[string]any{}), &list)
		if list.Issue != watcher.Unavailable || list.Items == nil || len(list.Items) != 0 || list.Total != 0 {
			t.Fatalf("failed overview = %+v", list)
		}
		f.setErrors("", "")
		_, recovered := statusOf(t, env, linked)
		if recovered.Issue != "" || recovered.Remote == nil || recovered.State != "active" {
			t.Fatalf("recovered status = %+v", recovered)
		}
	})

	t.Run("truncated overview reports total and explicit truncation", func(t *testing.T) {
		f, env, _ := start(t)
		f.mu.Lock()
		f.listTotal = 3
		f.mu.Unlock()
		var list watchListView
		watchDecode(t, env.call(ToolListWatches, map[string]any{}), &list)
		if list.Total != 3 || !list.Truncated || len(list.Items) != 2 {
			t.Fatalf("truncated overview = %+v", list)
		}
	})
}

func TestMCPWatchReadCancellation(t *testing.T) {
	f := newFakeWatchServer(t)
	env := openWatchTestEnv(t, f.client)
	linked := seedLinkedWatch(t, env, f)
	f.resetCalls()
	before := snapshotWatchDB(t, env)

	entered := make(chan struct{})
	release := make(chan struct{})
	f.blockGetWatch(entered, release)
	defer close(release)

	ctx, cancel := context.WithCancel(env.ctx)
	defer cancel()
	type outcome struct {
		res *mcpsdk.CallToolResult
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		res, err := env.session.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      ToolGetWatchStatus,
			Arguments: map[string]any{"edition_id": linked.EditionID, "source_id": watchTestSource},
		})
		done <- outcome{res: res, err: err}
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("watcher status call did not reach the fake Watcher")
	}
	cancel()
	select {
	case result := <-done:
		if result.err == nil && result.res == nil {
			t.Fatal("cancelled call returned neither result nor error")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancelled watcher status call did not return promptly")
	}
	if after := snapshotWatchDB(t, env); after != before {
		t.Fatalf("cancelled watch read mutated state: before=%+v after=%+v", before, after)
	}
	for _, name := range []string{"scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"} {
		if got := f.callCount(name); got != 0 {
			t.Fatalf("%s called %d times during cancelled read", name, got)
		}
	}
}
