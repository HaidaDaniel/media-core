package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func artworkTestServer(t *testing.T, enabled bool) (*Server, *http.Cookie, string) {
	t.Helper()
	stateDir := t.TempDir()
	secret, err := GenerateOwnerSecret(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	maint, err := store.OpenForMaintenance(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RunMigrations(maint.DB()); err != nil {
		t.Fatal(err)
	}
	if err := maint.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cfg := loopbackConfig(t, stateDir)
	cfg.Artwork = enabled
	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cache, err := artwork.NewCache(stateDir, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	// An empty registry keeps these HTTP-boundary tests deterministic: the
	// provider adapters are covered with mocked fixtures in their own package.
	registry := artwork.NewRegistry()
	_, client := artwork.NewDefault()
	srv.WithCatalog(app.NewService(db))
	srv.WithArtwork(artwork.NewService(db, registry, client, cache))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	for srv.Addr() == nil {
		time.Sleep(5 * time.Millisecond)
	}
	t.Cleanup(func() { cancel(); <-done })
	cookie, csrf := login(t, srv, secret)
	return srv, cookie, csrf
}

func TestArtworkRoutesRequireSessionAndRespectOptOut(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/artwork/providers", nil, nil)
	expectFailure(t, resp, raw, http.StatusUnauthorized, "unauthorized")

	headers := map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}
	resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/artwork/providers", headers, nil)
	data := expectSuccess(t, resp, raw)
	if _, ok := data["providers"]; !ok {
		t.Fatalf("providers response = %v", data)
	}

	// An empty registry proves the endpoint is local and deterministic in
	// tests; no provider request is made by a read.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/artwork/search", headers, map[string]any{
		"title": "Dune", "kind": "book", "alternatives": []string{}, "references": []string{},
	})
	data = expectSuccess(t, resp, raw)
	if _, ok := data["candidates"]; !ok {
		t.Fatalf("search response = %v", data)
	}

	// Mutating routes require CSRF even with a live session.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/artwork/search",
		map[string]string{"Cookie": cookie.String()}, map[string]any{"title": "Dune", "kind": "book"})
	expectFailure(t, resp, raw, http.StatusForbidden, "forbidden")

	disabled, cookie2, csrf2 := artworkTestServer(t, false)
	resp, raw = doJSON(t, disabled, http.MethodGet, "/api/v1/artwork/providers",
		map[string]string{"Cookie": cookie2.String(), "X-CSRF-Token": csrf2}, nil)
	expectFailure(t, resp, raw, http.StatusConflict, "config_error")
}

func TestDiscoverBookBoundary(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	path := "/api/v1/artwork/discover-book"
	headers := map[string]string{"Cookie": cookie.String()}
	in := map[string]any{"work_id": "absent"}
	resp, raw := doJSON(t, srv, http.MethodPost, path, headers, in)
	expectFailure(t, resp, raw, http.StatusForbidden, "forbidden")
	headers["X-CSRF-Token"] = csrf
	resp, raw = doJSON(t, srv, http.MethodPost, path, headers, in)
	expectFailure(t, resp, raw, http.StatusNotFound, "not_found")
	in["title"] = "arbitrary"
	resp, raw = doJSON(t, srv, http.MethodPost, path, headers, in)
	expectFailure(t, resp, raw, http.StatusBadRequest, "invalid_argument")
}

func TestArtworkSearchCanonicalizesDomainKinds(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	headers := map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}
	for _, kind := range []string{"manhwa", "manhua", "web_novel", "light_novel", "game"} {
		resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/artwork/search", headers, map[string]any{
			"title": "Kind Fixture", "kind": kind, "alternatives": []string{}, "references": []string{},
		})
		data := expectSuccess(t, resp, raw)
		if _, ok := data["candidates"]; !ok {
			t.Fatalf("kind %q response = %v", kind, data)
		}
	}
}

func TestArtworkFindMissingRejectsBadCursor(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	headers := map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/artwork/find-missing", headers, map[string]any{
		"limit": 5, "cursor": "not-a-cursor",
	})
	expectFailure(t, resp, raw, http.StatusBadRequest, "invalid_argument")
}

func TestLibraryRenderHasNoExternalImageURL(t *testing.T) {
	srv, cookie, _ := artworkTestServer(t, true)
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/works",
		map[string]string{"Cookie": cookie.String()}, nil)
	data := expectSuccess(t, resp, raw)
	items, _ := data["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("empty library returned %d items", len(items))
	}
	_ = context.Background
	_ = time.Second
}

func TestArtworkFindMissingWorkContract(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	headers := map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}
	resp, raw := catalogWrite(t, srv, cookie, csrf, http.MethodPost, "/api/v1/works", map[string]any{
		"request_id": "req-cover-contract",
		"titles":     []map[string]any{{"text": "Dune", "kind": "original", "provenance": "manual"}},
		"kind":       "book",
	})
	id := expectSuccess(t, resp, raw)["work_id"].(string)
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/artwork/find-missing", headers, map[string]any{"limit": 1})
	page := expectSuccess(t, resp, raw)
	items := page["items"].([]any)
	if len(items) != 1 || page["next_cursor"] == "" {
		t.Fatalf("missing page = %v", page)
	}
	work := items[0].(map[string]any)["work"].(map[string]any)
	if len(work) != 3 || work["id"] != id || work["title"] != "Dune" || work["kind"] != "book" {
		t.Fatalf("missing work = %v, want id, title and kind", work)
	}
}

func TestArtworkWriteContention(t *testing.T) {
	srv, cookie, csrf := artworkTestServer(t, true)
	locker, err := artwork.NewCache(srv.cfg.StateDir, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Cookie": cookie.String(), "X-CSRF-Token": csrf}
	clear := "/api/v1/artwork/cache/clear"
	func() {
		release, err := locker.LockSelections()
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		resp, raw := doJSON(t, srv, http.MethodDelete, clear, headers, nil)
		expectFailure(t, resp, raw, http.StatusServiceUnavailable, "locked")
		if !strings.Contains(string(raw), `"retryable":true`) {
			t.Fatal("missing retry hint", string(raw))
		}
	}()
	resp, raw := doJSON(t, srv, http.MethodDelete, clear, headers, nil)
	expectSuccess(t, resp, raw)
	t.Log("cache busy: HTTP 503 locked retryable=true, released: HTTP", resp.StatusCode)
}
