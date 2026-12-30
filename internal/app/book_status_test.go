package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// inventoryFixtureJSON preserves the existing task 0195 operation-inventory
// fixture bytes while registering it with TestFixtureRoundTrips. That fixture
// has its own typed schema and validation in tests/contracts; the app
// fixture list only requires every JSON fixture to have a mapped round trip.
type inventoryFixtureJSON struct {
	raw json.RawMessage
}

func (f *inventoryFixtureJSON) UnmarshalJSON(data []byte) error {
	if !json.Valid(data) {
		return fmt.Errorf("invalid JSON fixture")
	}
	f.raw = append(json.RawMessage(nil), bytes.TrimRight(data, "\n")...)
	return nil
}

func (f *inventoryFixtureJSON) MarshalJSON() ([]byte, error) {
	return f.raw, nil
}

func init() {
	fixtureTypes["web_mcp_inventory.json"] = func() any { return new(inventoryFixtureJSON) }
}

const (
	bookWatchSource = "n2166fe"
	bookWatchURL    = "https://ncode.syosetu.com/n2166fe/"
	bookWatchID     = "w2166fe"
	bookWatchToken  = "synthetic-book-status-watcher-token-0123456789"
)

type bookStatusWatcher struct {
	mu       sync.Mutex
	calls    map[string]int
	getErr   string
	removed  bool
	complete *bool
	scans    []watcher.ScanSummary
	client   *watcher.Client
}

func newBookStatusWatcher(t *testing.T) *bookStatusWatcher {
	t.Helper()
	f := &bookStatusWatcher{complete: bookBool(true), calls: map[string]int{}}
	s := newFakeSDKServer(f)
	handler := sdkStreamableHandler(s)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+bookWatchToken || r.URL.Path != "/mcp" {
			http.Error(w, "denied", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	tokenPath := t.TempDir() + "/token"
	if err := os.WriteFile(tokenPath, []byte(bookWatchToken+"\n"), 0600); err != nil {
		t.Fatalf("write token: %v", err)
	}
	client, err := watcher.New(config.WatcherMCP{Endpoint: server.URL + "/mcp", TokenFile: tokenPath})
	if err != nil {
		t.Fatalf("watcher client: %v", err)
	}
	f.client = client
	return f
}

func newFakeSDKServer(f *bookStatusWatcher) *sdkmcp.Server {
	s := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "book-status-watcher", Version: "1"}, nil)
	for _, toolName := range []string{"list_watches", "get_watch", "list_release_inventory"} {
		name := toolName
		s.AddTool(&sdkmcp.Tool{Name: name, InputSchema: map[string]string{"type": "object"}}, func(ctx context.Context, req *sdkmcp.CallToolRequest) (*sdkmcp.CallToolResult, error) {
			var args map[string]any
			if len(req.Params.Arguments) > 0 {
				if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
					return nil, fmt.Errorf("invalid arguments")
				}
			}
			body, problem := f.respond(name, args)
			if problem != "" {
				body = map[string]any{"error": map[string]string{"code": problem, "message": "PRIVATE_UPSTREAM_DIAGNOSTIC"}}
			}
			raw, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			return &sdkmcp.CallToolResult{
				IsError: problem != "", StructuredContent: body,
				Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: string(raw)}},
			}, nil
		})
	}
	return s
}

func sdkStreamableHandler(s *sdkmcp.Server) http.Handler {
	return sdkmcp.NewStreamableHTTPHandler(func(*http.Request) *sdkmcp.Server { return s }, &sdkmcp.StreamableHTTPOptions{Stateless: true})
}

func bookBool(value bool) *bool { return &value }

func (f *bookStatusWatcher) respond(tool string, args map[string]any) (any, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[tool]++
	if tool == "get_watch" && f.getErr != "" {
		return nil, f.getErr
	}
	now := time.Date(2026, 12, 29, 4, 19, 0, 0, time.UTC)
	checked := now.Add(-5 * time.Minute)
	next := now.Add(time.Hour)
	row := map[string]any{
		"watch_id": bookWatchID, "publication_id": "p2166fe", "original_url": bookWatchURL,
		"source_type": "naro", "original_title": "Synthetic 210",
		"enabled": !f.removed, "interval_seconds": 3600, "can_scan": true,
		"last_checked_at": checked, "last_success_at": checked, "next_check_at": next,
	}
	if f.removed {
		removedAt := now
		row["removed_at"] = removedAt
	}
	switch tool {
	case "list_watches":
		return map[string]any{"watches": []any{row}, "total": 1, "truncated": false}, ""
	case "get_watch":
		if args["watch_id"] != bookWatchID {
			return nil, "not_found"
		}
		scans := f.scans
		if scans == nil {
			scans = []watcher.ScanSummary{}
		}
		body := map[string]any{
			"watch":       row,
			"publication": map[string]any{"id": "p2166fe", "source_id": "s2166fe", "original_url": bookWatchURL},
			"source":      map[string]any{"id": "s2166fe", "kind": "naro", "external_id": "N2166FE"},
			"scans":       scans,
		}
		if f.complete != nil {
			body["observation"] = map[string]any{"complete": *f.complete}
		}
		return body, ""
	case "list_release_inventory":
		if args["watch_id"] != bookWatchID {
			return nil, "not_found"
		}
		if f.complete == nil {
			return nil, "unavailable"
		}
		items := []watcher.Item{}
		for _, item := range []struct {
			number  int64
			title   string
			removed bool
			order   int64
		}{
			{1, "Chapter 1", false, 1}, {210, "Chapter 210", false, 2}, {211, "Chapter 211", true, 3},
		} {
			n, ord, rem := item.number, item.order, item.removed
			title := item.title
			items = append(items, watcher.Item{
				ExternalID: fmt.Sprintf("N2166FE/%d", n), Number: &n, Kind: "chapter",
				Title: &title, Order: ord, Removed: &rem,
			})
		}
		return map[string]any{
			"watch_id": bookWatchID, "publication_id": "p2166fe", "source_id": "s2166fe",
			"external_work_reference": "ncode:N2166FE", "schema_version": "1.0",
			"canonical_source": "narou/n2166fe", "generation": "gen-1", "observed_at": now,
			"complete": *f.complete, "total_count": 3, "next_cursor": "", "items": items,
		}, ""
	default:
		return nil, "write_disabled"
	}
}

func (f *bookStatusWatcher) callCount(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[name]
}

func newBookStatusService(t *testing.T) (*Service, *store.Database) {
	t.Helper()
	svc, db, _, _ := newLibraryService(t)
	t.Cleanup(func() { _ = db.Close() })
	return svc, db
}

func bookStatusChapters(count, skip int, prefix string) ([]PublishChapter, map[int]string) {
	chapters := make([]PublishChapter, 0, count)
	texts := map[int]string{}
	for number := 1; number <= count; number++ {
		if number == skip {
			continue
		}
		text := fmt.Sprintf("%s CHAPTER_BODY_SENTINEL %d\n", prefix, number)
		texts[number] = text
		chapters = append(chapters, PublishChapter{Number: number, Text: text})
	}
	return chapters, texts
}

func TestBookStatusAcceptanceFixture(t *testing.T) {
	svc, db := newBookStatusService(t)
	ctx := context.Background()
	f := newBookStatusWatcher(t)
	linked, err := svc.ConfirmWatch(ctx, f.client, WatchConfirmation{
		WatchBook: WatchBook{URL: bookWatchURL, Title: "Synthetic 210 Work"},
		RequestID: "book-status-0219", Monitor: true,
	}, Actor{Principal: "test", Origin: domain.OriginUser})
	if err != nil {
		t.Fatalf("confirm linked watch: %v", err)
	}
	workID, editionID := linked.WorkID, linked.EditionID
	if workID == "" || editionID == "" {
		t.Fatalf("linked watch = %+v", linked)
	}

	jaChapters, jaTexts := bookStatusChapters(205, 200, "JA")
	pubJA, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: bookWatchSource, Language: "ja", Title: "Synthetic 210 Work",
		Chapters: jaChapters,
	})
	if err != nil {
		t.Fatalf("publish JA source: %v", err)
	}
	draft, err := svc.CreateLibraryTranslation(ctx, CreateTranslationRequest{
		EditionID: editionID, Language: "ru", SourceRevision: pubJA.RevisionID, TranslatorRunID: "draft-190",
	})
	if err != nil {
		t.Fatalf("create draft translation: %v", err)
	}
	for number := 1; number <= 190; number++ {
		if _, err := svc.PutLibraryTranslationChapter(ctx, editionID, draft.ID, PutTranslationChapterRequest{
			Number: number, SourceSHA256: library.SHA256([]byte(jaTexts[number])),
			Text: fmt.Sprintf("TRANSLATED_BODY_SENTINEL %d\n", number),
		}); err != nil {
			t.Fatalf("put draft chapter %d: %v", number, err)
		}
	}
	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nru1234", EditionID: editionID, Language: "ru", Title: "Русский источник",
	}); err != nil {
		t.Fatalf("bind RU source: %v", err)
	}
	ruChapters, _ := bookStatusChapters(180, 0, "RU")
	pubRU, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "nru1234", Language: "ru", Title: "Русский источник",
		Chapters: ruChapters,
	})
	if err != nil {
		t.Fatalf("publish RU source: %v", err)
	}
	editionView, err := svc.GetEdition(ctx, editionID)
	if err != nil {
		t.Fatalf("get edition: %v", err)
	}
	if _, err := svc.RecordProgress(ctx, RecordProgressRequest{
		MutationBase: MutationBase{
			RequestID: "book-status-progress", Actor: Actor{Principal: "test", Origin: domain.OriginUser},
			ExpectedRevision: &editionView.Revision,
		},
		EditionID: editionID, Unit: domain.UnitChapter, Position: "42",
		ObservedAt: time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}
	f.mu.Lock()
	f.calls = map[string]int{}
	f.mu.Unlock()

	status, err := svc.GetBookStatus(ctx, f.client, BookStatusRequest{WorkID: workID})
	if err != nil {
		t.Fatalf("GetBookStatus: %v", err)
	}
	if status.WorkID != workID || status.EditionID != editionID || status.Status != "resolved" ||
		status.Ambiguous || status.Partial || len(status.Issues) != 0 {
		t.Fatalf("status envelope = %+v", status)
	}
	if status.ImportedEvents == nil || *status.ImportedEvents != 0 {
		t.Fatalf("imported_events = %v, want confirmed 0", status.ImportedEvents)
	}
	if len(status.Local) != 2 {
		t.Fatalf("local sources = %+v", status.Local)
	}
	local := map[string]BookLocalAvailability{}
	for _, row := range status.Local {
		local[row.Key] = row
	}
	ja := local["narou/n2166fe"]
	if ja.Provider != "narou" || ja.SourceID != "n2166fe" || ja.Language != "ja" ||
		ja.CurrentRevision == nil || *ja.CurrentRevision != pubJA.RevisionID ||
		ja.PublishedChapters == nil || *ja.PublishedChapters != 204 ||
		ja.LocalChapters != 204 || ja.LastChapter == nil || *ja.LastChapter != 205 ||
		ja.ContiguousThrough != 199 || !ja.Gaps || ja.GapCount != 1 {
		t.Fatalf("JA local availability = %+v", ja)
	}
	ru := local["narou/nru1234"]
	if ru.Language != "ru" || ru.CurrentRevision == nil || *ru.CurrentRevision != pubRU.RevisionID ||
		ru.PublishedChapters == nil || *ru.PublishedChapters != 180 ||
		ru.LocalChapters != 180 || ru.LastChapter == nil || *ru.LastChapter != 180 ||
		ru.ContiguousThrough != 180 || ru.Gaps || ru.GapCount != 0 {
		t.Fatalf("RU local availability = %+v", ru)
	}

	upstreams := map[string]BookUpstreamStatus{}
	for _, row := range status.Upstreams {
		upstreams[row.SourceKey] = row
	}
	jaUpstream := upstreams["narou/n2166fe"]
	if jaUpstream.State != "active" || jaUpstream.Issue != "" ||
		jaUpstream.LastActiveChapter == nil || *jaUpstream.LastActiveChapter != 210 ||
		jaUpstream.ObservedAt == nil || !jaUpstream.ObservedAt.Equal(time.Date(2026, 12, 29, 4, 19, 0, 0, time.UTC)) {
		t.Fatalf("JA upstream = %+v", jaUpstream)
	}
	ruUpstream := upstreams["narou/nru1234"]
	if ruUpstream.State != "unlinked" || ruUpstream.LastActiveChapter != nil || ruUpstream.ObservedAt != nil {
		t.Fatalf("RU upstream = %+v", ruUpstream)
	}

	if len(status.Translations) != 1 || len(status.PublishedTranslations) != 0 || status.PublishedTranslation != nil {
		t.Fatalf("publication distinction failed: translations=%+v published=%+v single=%v",
			status.Translations, status.PublishedTranslations, status.PublishedTranslation)
	}
	draftStatus := status.Translations[0]
	if draftStatus.VersionID != draft.ID || draftStatus.Language != "ru" || draftStatus.Status != "draft" ||
		draftStatus.Published || draftStatus.Verified || draftStatus.SourceKey != "narou/n2166fe" ||
		draftStatus.TotalChapters != 204 || draftStatus.TranslatedChapters != 190 ||
		draftStatus.MissingChapters != 14 || draftStatus.StaleChapters != 0 ||
		draftStatus.LastChapter == nil || *draftStatus.LastChapter != 190 {
		t.Fatalf("draft translation = %+v", draftStatus)
	}
	if status.Progress.Chapter == nil || status.Progress.Chapter.Position != "42" ||
		status.Progress.Chapter.Unit != "chapter" || status.Progress.Chapter.Total != nil ||
		status.Progress.Volume != nil || status.Progress.Episode != nil ||
		status.Progress.Page != nil || status.Progress.Percent != nil {
		t.Fatalf("personal progress = %+v", status.Progress)
	}

	raw, err := json.Marshal(status)
	if err != nil {
		t.Fatalf("marshal status: %v", err)
	}
	for _, forbidden := range []string{"CHAPTER_BODY_SENTINEL", "TRANSLATED_BODY_SENTINEL", "p2166fe", "s2166fe"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("book status leaked %q: %s", forbidden, raw)
		}
	}
	var links int
	if err := db.DB().QueryRow(`SELECT count(*) FROM watch_links`).Scan(&links); err != nil || links != 1 {
		t.Fatalf("watch links changed: %d err=%v", links, err)
	}
	for _, name := range []string{"scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"} {
		if got := f.callCount(name); got != 0 {
			t.Fatalf("%s called %d times during GetBookStatus", name, got)
		}
	}
}

func TestTranslationVerificationBudget(t *testing.T) {
	for _, b := range []translationCheckBudget{{files: 0, bytes: 1}, {files: 1, bytes: 0}} {
		if issue := b.check(t.Context(), nil, []library.TranslationChapter{{}}); issue != "translation_check_limit" {
			t.Fatalf("budget exhaustion = %q", issue)
		}
	}
}

func TestBookStatusPublishedTranslationsAndNoProgress(t *testing.T) {
	svc, _ := newBookStatusService(t)
	ctx := context.Background()
	workID, editionID := librarySeedEntry(t, svc, "book-published")
	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "npub1", EditionID: editionID, Language: "ja", Title: "Original",
	}); err != nil {
		t.Fatalf("bind original: %v", err)
	}
	chapters := []PublishChapter{{Number: 1, Text: "one\n"}, {Number: 2, Text: "two\n"}}
	pub, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "npub1", Language: "ja", Title: "Original", Chapters: chapters,
	})
	if err != nil {
		t.Fatalf("publish original: %v", err)
	}
	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nru1", EditionID: editionID, Language: "ru", Title: "RU local source",
	}); err != nil {
		t.Fatalf("bind RU source: %v", err)
	}
	if _, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "nru1", Language: "ru", Title: "RU local source",
		Chapters: []PublishChapter{{Number: 1, Text: "один\n"}, {Number: 2, Text: "два\n"}},
	}); err != nil {
		t.Fatalf("publish RU source: %v", err)
	}
	source, err := svc.LibrarySource(ctx, "narou", "npub1")
	if err != nil {
		t.Fatalf("internal source: %v", err)
	}
	createComplete := func(language, run string) library.TranslationVersion {
		version, err := svc.CreateLibraryTranslation(ctx, CreateTranslationRequest{
			EditionID: editionID, Language: language, SourceID: source.Source.SourceID,
			SourceRevision: pub.RevisionID, TranslatorRunID: run,
		})
		if err != nil {
			t.Fatalf("create %s translation: %v", language, err)
		}
		for number, text := range []string{"один\n", "два\n"} {
			if _, err := svc.PutLibraryTranslationChapter(ctx, editionID, version.ID, PutTranslationChapterRequest{
				Number: number + 1, Text: text,
				SourceSHA256: library.SHA256([]byte(chapters[number].Text)),
			}); err != nil {
				t.Fatalf("put %s chapter: %v", language, err)
			}
		}
		version, err = svc.FinalizeLibraryTranslation(ctx, editionID, version.ID)
		if err != nil {
			t.Fatalf("finalize %s translation: %v", language, err)
		}
		return version
	}
	approved := createComplete("ru", "run-ru")
	published := createComplete("en", "run-en")
	if _, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: editionID}); err != nil {
		t.Fatalf("baseline status: %v", err)
	}
	if _, err := svc.db.DB().Exec(`UPDATE translation_versions SET status='published' WHERE id=?`, published.ID); err != nil {
		t.Fatalf("mark published: %v", err)
	}
	incomplete, err := svc.CreateLibraryTranslation(ctx, CreateTranslationRequest{
		EditionID: editionID, Language: "fr", SourceID: source.Source.SourceID,
		SourceRevision: pub.RevisionID, TranslatorRunID: "run-fr",
	})
	if err != nil {
		t.Fatalf("create incomplete: %v", err)
	}
	if _, err := svc.PutLibraryTranslationChapter(ctx, editionID, incomplete.ID, PutTranslationChapterRequest{
		Number: 1, Text: "un\n", SourceSHA256: library.SHA256([]byte("one\n")),
	}); err != nil {
		t.Fatalf("put incomplete: %v", err)
	}
	if _, err := svc.db.DB().Exec(`UPDATE translation_versions SET status='published' WHERE id=?`, incomplete.ID); err != nil {
		t.Fatalf("mark incomplete published: %v", err)
	}

	st, err := svc.libraryReadStore()
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, source.Source.SourceID, pub.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	selectAll := func(id string) {
		detail, err := st.GetTranslation(ctx, editionID, id)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range detail.Chapters {
			if _, err = st.SelectChapter(ctx, library.ChapterChoice{EditionID: editionID, SourceID: detail.SourceID, Revision: detail.SourceRevision, Key: order.Entries[c.Number-1].Key, Language: detail.Language, VersionID: detail.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The legacy status alone must never publish a chapter.
	legacy, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: editionID})
	if err != nil || legacy.PublishedTranslation == nil || !legacy.PublishedTranslation.LegacyPublication || legacy.PublishedTranslation.SelectedChapters != 0 {
		t.Fatal("legacy metadata indistinguishable from a selected chapter", err)
	}
	selectAll(published.ID)
	selectAll(incomplete.ID)

	status, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: editionID})
	if err != nil {
		t.Fatal(err)
	}
	if status.WorkID != workID || len(status.Translations) != 3 {
		t.Fatalf("status = %+v", status)
	}
	if len(status.PublishedTranslations) != 1 || status.PublishedTranslation == nil ||
		status.PublishedTranslation.LegacyPublication || status.PublishedTranslation.VersionID != published.ID || !status.PublishedTranslation.Verified ||
		status.PublishedTranslation.Language != "en" || status.PublishedTranslation.Status != "published" {
		t.Fatalf("verified published translations = %+v single=%v",
			status.PublishedTranslations, status.PublishedTranslation)
	}
	byVersion := map[string]BookTranslationAvailability{}
	for _, row := range status.Translations {
		byVersion[row.VersionID] = row
	}
	if byVersion[approved.ID].Published || !byVersion[approved.ID].Verified || byVersion[approved.ID].Status != "approved" {
		t.Fatalf("approved translation = %+v", byVersion[approved.ID])
	}
	if byVersion[published.ID].SelectedChapters != 2 || byVersion[incomplete.ID].SelectedChapters != 1 || !byVersion[incomplete.ID].Published || byVersion[incomplete.ID].Verified {
		t.Fatalf("incomplete published translation = %+v", byVersion[incomplete.ID])
	}
	// The RU local source is local availability, never a published translation.
	for _, row := range status.PublishedTranslations {
		if row.Language == "ru" {
			t.Fatalf("RU local source or draft counted as published translation: %+v", row)
		}
	}
	if status.Progress.Chapter != nil || status.Progress.Volume != nil || status.Progress.Episode != nil ||
		status.Progress.Page != nil || status.Progress.Percent != nil {
		t.Fatalf("no personal record must stay null: %+v", status.Progress)
	}
	if len(status.Local) != 2 || status.Upstreams[0].State != "unlinked" {
		t.Fatalf("local/unlinked = %+v / %+v", status.Local, status.Upstreams)
	}
}

func TestBookStatusAmbiguityValidationAndLimits(t *testing.T) {
	svc, db := newBookStatusService(t)
	ctx := context.Background()
	work := mustCreateWork(t, svc, "Two Editions Work")
	first := addEdition(t, svc, work.ID, domain.KindWebNovel, "Web edition")
	second := addEdition(t, svc, work.ID, domain.KindManga, "Manga edition")

	ambiguous, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{WorkID: work.ID})
	if err != nil {
		t.Fatalf("ambiguous status: %v", err)
	}
	if ambiguous.Status != "ambiguous" || !ambiguous.Ambiguous || ambiguous.EditionID != "" ||
		len(ambiguous.Choices) != 2 || ambiguous.Choices[0].EditionID != first.ID ||
		ambiguous.Choices[1].EditionID != second.ID || len(ambiguous.Local) != 0 ||
		ambiguous.PublishedTranslation != nil || ambiguous.ImportedEvents != nil {
		t.Fatalf("ambiguous status = %+v", ambiguous)
	}
	resolved, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: first.ID})
	if err != nil {
		t.Fatalf("edition status: %v", err)
	}
	if resolved.Status != "resolved" || resolved.Ambiguous || resolved.EditionID != first.ID ||
		len(resolved.Local) != 0 || resolved.ImportedEvents == nil || *resolved.ImportedEvents != 0 ||
		resolved.Progress.Chapter != nil {
		t.Fatalf("empty edition status = %+v", resolved)
	}
	for _, req := range []BookStatusRequest{{}, {WorkID: work.ID, EditionID: first.ID}} {
		if _, err := svc.GetBookStatus(ctx, nil, req); err == nil || appError(t, err).Code != ErrInvalidArgument {
			t.Fatalf("invalid request %+v: want invalid_argument, got %v", req, err)
		}
	}
	if _, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{WorkID: "missing"}); err == nil || appError(t, err).Code != ErrNotFound {
		t.Fatalf("missing work: want not_found, got %v", err)
	}

	// Two same-language sources on one edition stay separate choices; no
	// silent first-original selection occurs.
	sameWork := mustCreateWork(t, svc, "Two Originals Work")
	sameEdition := addEdition(t, svc, sameWork.ID, domain.KindWebNovel)
	for i := 1; i <= 2; i++ {
		if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
			Provider: "narou", SourceID: fmt.Sprintf("norig%d", i), EditionID: sameEdition.ID,
			Language: "ja", Title: fmt.Sprintf("Original %d", i),
		}); err != nil {
			t.Fatalf("bind original %d: %v", i, err)
		}
	}
	two, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: sameEdition.ID})
	if err != nil {
		t.Fatalf("two original status: %v", err)
	}
	if len(two.Local) != 2 || two.Local[0].Key == two.Local[1].Key ||
		len(two.Upstreams) != 2 || two.Upstreams[0].State != "unlinked" || two.Upstreams[1].State != "unlinked" {
		t.Fatalf("two originals = local %+v upstreams %+v", two.Local, two.Upstreams)
	}

	// Source fan-out is bounded; excess sources are declared partial and
	// remain reachable through get_library_edition.
	boundedWork := mustCreateWork(t, svc, "Many Sources Work")
	boundedEdition := addEdition(t, svc, boundedWork.ID, domain.KindWebNovel)
	for i := 0; i <= MaxBookStatusSources; i++ {
		if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
			Provider: "narou", SourceID: fmt.Sprintf("nmany%02d", i), EditionID: boundedEdition.ID,
			Language: "ja", Title: fmt.Sprintf("Source %d", i),
		}); err != nil {
			t.Fatalf("bind limited source %d: %v", i, err)
		}
	}
	bounded, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: boundedEdition.ID})
	if err != nil {
		t.Fatalf("bounded status: %v", err)
	}
	if len(bounded.Local) != MaxBookStatusSources || len(bounded.Upstreams) != MaxBookStatusSources ||
		!bounded.Partial || len(bounded.Issues) != 1 || bounded.Issues[0] != "source_limit_reached" {
		t.Fatalf("bounded status = local %d upstream %d partial=%v issues=%v",
			len(bounded.Local), len(bounded.Upstreams), bounded.Partial, bounded.Issues)
	}
	var sourceCount int
	if err := db.DB().QueryRow(`SELECT count(*) FROM content_sources WHERE edition_id=?`, boundedEdition.ID).Scan(&sourceCount); err != nil || sourceCount != MaxBookStatusSources+1 {
		t.Fatalf("bound did not persist all sources: %d err=%v", sourceCount, err)
	}
}

func TestBookStatusWatcherUnavailableAndRemoved(t *testing.T) {
	svc, _ := newBookStatusService(t)
	ctx := context.Background()
	f := newBookStatusWatcher(t)
	linked, err := svc.ConfirmWatch(ctx, f.client, WatchConfirmation{
		WatchBook: WatchBook{URL: bookWatchURL, Title: "Watcher Work"},
		RequestID: "book-status-watcher", Monitor: true,
	}, Actor{Principal: "test", Origin: domain.OriginUser})
	if err != nil {
		t.Fatalf("confirm watch: %v", err)
	}
	chapters, _ := bookStatusChapters(3, 0, "JA")
	if _, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: bookWatchSource, Language: "ja", Title: "Watcher Work",
		Chapters: chapters,
	}); err != nil {
		t.Fatalf("publish source: %v", err)
	}

	// Disabled Watcher keeps local/personal data and explicitly reports the
	// upstream issue.
	disabled, err := svc.GetBookStatus(ctx, nil, BookStatusRequest{EditionID: linked.EditionID})
	if err != nil {
		t.Fatalf("disabled watcher status: %v", err)
	}
	if !disabled.Partial || len(disabled.Upstreams) != 1 || disabled.Upstreams[0].Issue != watcher.Disabled ||
		disabled.Upstreams[0].LastActiveChapter != nil || disabled.Upstreams[0].ObservedAt != nil ||
		len(disabled.Local) != 1 || disabled.Local[0].LastChapter == nil || *disabled.Local[0].LastChapter != 3 {
		t.Fatalf("disabled status = %+v", disabled)
	}

	f.mu.Lock()
	f.getErr = "unavailable"
	f.mu.Unlock()
	down, err := svc.GetBookStatus(ctx, f.client, BookStatusRequest{EditionID: linked.EditionID})
	if err != nil {
		t.Fatalf("watcher down status: %v", err)
	}
	if !down.Partial || len(down.Upstreams) != 1 || down.Upstreams[0].State != "unknown" ||
		down.Upstreams[0].Issue != watcher.Unavailable || down.Upstreams[0].LastActiveChapter != nil ||
		down.Upstreams[0].ObservedAt != nil {
		t.Fatalf("watcher down status = %+v", down.Upstreams)
	}

	f.mu.Lock()
	f.getErr = ""
	f.removed = true
	f.mu.Unlock()
	removed, err := svc.GetBookStatus(ctx, f.client, BookStatusRequest{EditionID: linked.EditionID})
	if err != nil {
		t.Fatalf("removed watch status: %v", err)
	}
	if removed.Upstreams[0].State != "removed" || removed.Upstreams[0].RemovedAt == nil ||
		removed.Upstreams[0].LastActiveChapter != nil || removed.Upstreams[0].ObservedAt != nil {
		t.Fatalf("removed watch status = %+v", removed.Upstreams[0])
	}
}
