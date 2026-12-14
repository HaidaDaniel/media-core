package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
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
	if data["configured"] != true {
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
