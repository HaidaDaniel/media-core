package httpapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func browserSession(t *testing.T, srv *Server) (map[string]string, string) {
	t.Helper()
	secret, err := ReadOwnerSecretHex(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	cookie, csrf := login(t, srv, secret)
	return map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}, csrf
}

func TestBrowserLibraryRequiresSession(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/status", nil, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401: %s", resp.StatusCode, raw)
	}
}

func TestBrowserLibraryStatusAndReadReuseServices(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/status", headers, nil)
	data := expectSuccess(t, resp, raw)
	if data["configured"] != true || data["watcher_configured"] != false ||
		data["watcher_sync_configured"] != false || data["narou_downloader_configured"] != false {
		t.Fatalf("status = %v", data)
	}
	workID, editionID := seedWork(t, svc, "browser-1", []store.TitleInput{titleInput("Browser Work", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	if workID == "" || editionID == nil || *editionID == "" {
		t.Fatal("seedWork returned empty ids")
	}
	resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/works/"+workID, headers, nil)
	_ = expectSuccess(t, resp, raw)
	resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/editions/"+*editionID, headers, nil)
	_ = expectSuccess(t, resp, raw)
}

func TestBrowserLibraryMutationNeedsCSRF(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	secret, err := ReadOwnerSecretHex(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	cookie, _ := login(t, srv, secret)
	headers := map[string]string{"Cookie": cookie.String()}
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/import", headers, map[string]any{
		"name": "book", "provider": "narou", "source_id": "n9000ab", "language": "ja", "title": "Manual",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", resp.StatusCode, raw)
	}
}

func TestBrowserLibraryRejectsBearerOnly(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	key := createKey(t, svc, "library:read", "library:write")
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/status", bearer(key), nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bearer key must not authenticate browser routes: %d %s", resp.StatusCode, raw)
	}
}

func TestBrowserImportStrictDecode(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	body := strings.NewReader(`{"name":"book","provider":"narou","source_id":"n9000ab","language":"ja","title":"Manual","unknown":true}`)
	req, err := http.NewRequest(http.MethodPost, "http://"+srv.Addr().String()+"/api/v1/library-browser/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+srv.Addr().String())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "invalid_argument") {
		t.Fatalf("unexpected error: %s", raw)
	}
}

func TestBrowserImportDelegatesToService(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/import", headers, map[string]any{
		"name": "../escape", "provider": "narou", "source_id": "n9000ab", "language": "ja", "title": "Manual",
	})
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("traversal must be rejected: %d %s", resp.StatusCode, raw)
	}
}

func TestBrowserImportPreviewRequiresSessionAndStrictDecode(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/import-preview", nil, map[string]any{"name": "book"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated preview = %d, want 401: %s", resp.StatusCode, raw)
	}
	headers, _ := browserSession(t, srv)
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/import-preview", headers, map[string]any{"name": "book", "junk": 1})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("strict decode = %d, want 400: %s", resp.StatusCode, raw)
	}
}

func TestBrowserImportPreviewDelegatesToService(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/import-preview", headers, map[string]any{
		"name": "missing-entry",
	})
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing inbox entry = %d, want 404/400: %s", resp.StatusCode, raw)
	}
}

func TestBrowserImportTranslationRequiresSessionCSRFAndRevision(t *testing.T) {
	srv, _, _ := startLibraryServer(t)
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/translations/import", nil, map[string]any{
		"edition_id": "e1", "provider": "narou", "source_id": "n9000ab",
		"source_revision": strings.Repeat("a", 64), "language": "ru",
		"chapters": []map[string]any{{"number": 1, "text": "перевод"}},
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated import = %d, want 401: %s", resp.StatusCode, raw)
	}
	secret, err := ReadOwnerSecretHex(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	cookie, _ := login(t, srv, secret)
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/translations/import", map[string]string{"Cookie": cookie.String()}, map[string]any{
		"edition_id": "e1", "provider": "narou", "source_id": "n9000ab",
		"source_revision": strings.Repeat("a", 64), "language": "ru",
		"chapters": []map[string]any{{"number": 1, "text": "перевод"}},
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("missing CSRF = %d, want 403: %s", resp.StatusCode, raw)
	}
	headers, _ := browserSession(t, srv)
	// With a session the request reaches the service and fails on the
	// non-existent source rather than on transport policy.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/translations/import", headers, map[string]any{
		"edition_id": "e1", "provider": "narou", "source_id": "n9000ab",
		"source_revision": strings.Repeat("a", 64), "language": "ru",
		"chapters": []map[string]any{{"number": 1, "text": "перевод"}},
	})
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown source = %d, want 404/400: %s", resp.StatusCode, raw)
	}
}

// TestBrowserLibraryEditionContentCarriesDistinctCounts pins the payload
// behind the /content edition screen (task 0100): the published, downloaded,
// translated and read chapter counters each live in their own JSON
// container and never share one counter.
func TestBrowserLibraryEditionContentCarriesDistinctCounts(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	ctx := context.Background()
	headers, _ := browserSession(t, srv)
	workID, editionID := seedWork(t, svc, "counts-1", []store.TitleInput{titleInput("Counted Work", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	if workID == "" || editionID == nil || *editionID == "" {
		t.Fatal("seedWork returned empty ids")
	}
	if _, err := svc.BindLibrarySource(ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: "n2166fe", EditionID: *editionID, Language: "ja", Title: "作品",
	}); err != nil {
		t.Fatalf("bind source: %v", err)
	}
	pub, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: "n2166fe", Language: "ja", Title: "作品",
		Chapters: []app.PublishChapter{
			{Number: 1, Text: "一章\n"}, {Number: 2, Text: "二章\n"}, {Number: 3, Text: "三章\n"},
		},
	})
	if err != nil {
		t.Fatalf("publish revision: %v", err)
	}
	total := "5"
	editionView, err := svc.GetEdition(ctx, *editionID)
	if err != nil {
		t.Fatalf("get edition: %v", err)
	}
	expected := editionView.Revision
	if _, err := svc.RecordProgress(ctx, app.RecordProgressRequest{
		MutationBase: app.MutationBase{RequestID: "counts-progress-1", Actor: testActor, ExpectedRevision: &expected},
		EditionID:    *editionID, Unit: domain.UnitChapter, Position: "2", Total: &total,
		ObservedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}
	version, err := svc.CreateLibraryTranslation(ctx, app.CreateTranslationRequest{
		EditionID: *editionID, Language: "ru", SourceRevision: pub.RevisionID, TranslatorRunID: "counts-run",
	})
	if err != nil {
		t.Fatalf("create translation: %v", err)
	}
	if _, err := svc.PutLibraryTranslationChapter(ctx, *editionID, version.ID, app.PutTranslationChapterRequest{
		Number: 1, SourceSHA256: library.SHA256([]byte("一章\n")), Text: "первая\n",
	}); err != nil {
		t.Fatalf("put translation chapter: %v", err)
	}

	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/editions/"+*editionID, headers, nil)
	data := expectSuccess(t, resp, raw)
	edition, _ := data["edition"].(map[string]any)
	if edition == nil {
		t.Fatalf("edition missing: %s", raw)
	}
	// Read: the personal chapter progress record, distinct from every
	// content-side counter.
	progress, _ := edition["progress"].(map[string]any)
	chapter, _ := progress["chapter"].(map[string]any)
	if chapter == nil || chapter["position"] != "2" {
		t.Fatalf("read progress = %v", progress)
	}
	// Translated: the translation-side aggregate only.
	translationProgress, _ := data["translation_progress"].(map[string]any)
	if translationProgress["translated"] != float64(1) || translationProgress["total"] != float64(3) {
		t.Fatalf("translation_progress = %v", translationProgress)
	}
	// Published and downloaded: distinct containers under the bound source.
	sources, _ := data["sources"].([]any)
	if len(sources) != 1 {
		t.Fatalf("sources = %v", sources)
	}
	source, _ := sources[0].(map[string]any)
	revisions, _ := source["revisions"].([]any)
	if len(revisions) != 1 {
		t.Fatalf("revisions = %v", revisions)
	}
	revision, _ := revisions[0].(map[string]any)
	if revision["revision_id"] != pub.RevisionID || revision["chapter_count"] != float64(3) {
		t.Fatalf("published revision = %v", revision)
	}
	inventory, _ := source["current_inventory"].(map[string]any)
	inventoryChapters, _ := inventory["chapters"].([]any)
	if len(inventoryChapters) != 3 {
		t.Fatalf("downloaded inventory = %v", inventory)
	}
	// Translations list only real rows, with their origin.
	translations, _ := data["translations"].([]any)
	if len(translations) != 1 {
		t.Fatalf("translations = %v", translations)
	}
	translation, _ := translations[0].(map[string]any)
	if translation["origin"] != "machine" {
		t.Fatalf("translation origin = %v", translation)
	}
}

func TestBrowserExternalImportRejectsChangedReplay(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	ctx := context.Background()
	headers, _ := browserSession(t, srv)
	_, edition := seedWork(t, svc, "repeat-import", []store.TitleInput{titleInput("Book", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	if _, err := svc.BindLibrarySource(ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: "nrepeat", EditionID: *edition, Language: "ja", Title: "作品",
	}); err != nil {
		t.Fatal(err)
	}
	pub, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nrepeat", Language: "ja", Title: "作品",
		Chapters: []app.PublishChapter{{Number: 1, Text: "一章"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	submit := func(text string, status int) any {
		t.Helper()
		resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/translations/import", headers, map[string]any{
			"edition_id": *edition, "provider": "narou", "source_id": "nrepeat",
			"source_revision": pub.RevisionID, "language": "ru",
			"chapters": []map[string]any{{"number": 1, "text": text}},
		})
		if resp.StatusCode != status {
			t.Fatalf("status = %d, want %d: %s", resp.StatusCode, status, raw)
		}
		if status != http.StatusOK {
			if strings.Contains(string(raw), text) {
				t.Fatal("conflict exposed submitted text")
			}
			return nil
		}
		return expectSuccess(t, resp, raw)["id"]
	}
	id := submit("первая", http.StatusOK)
	submit("исправленная", http.StatusConflict)
	if repeat := submit("первая", http.StatusOK); id == nil || repeat != id {
		t.Fatalf("initial id %v, repeat %v", id, repeat)
	}
}
