package httpapi

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowserInboxConfirmation(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	_, edition, baseline := seedContent(t, svc, "inbox-bound", "n132a", map[int]string{1: "old"})
	root := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")
	file := filepath.Join(root, "inbox", "story.txt")
	replace := func(text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const endpoint = "/api/v1/library-browser/import"
	send := func(suffix string, body map[string]any, want int) map[string]any {
		t.Helper()
		r, raw := doJSON(t, srv, http.MethodPost, endpoint+suffix, headers, body)
		if r.StatusCode != want || strings.Contains(string(raw), root) {
			t.Fatalf("%s status %d want %d body %s", suffix, r.StatusCode, want, raw)
		}
		if want == http.StatusOK {
			return expectSuccess(t, r, raw)
		}
		return nil
	}
	state := func(revision string, count int) {
		t.Helper()
		var actual string
		var revisions int
		err := db.DB().QueryRow("SELECT current_revision,(SELECT COUNT(*) FROM content_revisions) FROM content_sources WHERE external_id='n132a'").Scan(&actual, &revisions)
		if err != nil || actual != revision || revisions != count {
			t.Fatalf("revision=%q count=%d err=%v", actual, revisions, err)
		}
	}
	replace("Book\nfirst")
	// A name-only inspection remains available. It cannot authorize a write.
	send("-preview", map[string]any{"name": "story.txt"}, 200)
	replace("Book\nother")
	send("", map[string]any{"name": "story.txt", "provider": "narou", "source_id": "n132a", "language": "ja", "title": "Book"}, 400)
	state(baseline, 1)
	target := map[string]any{"name": "story.txt", "provider": "narou", "source_id": "n132a"}
	withoutOrigin, _ := doJSON(t, srv, http.MethodPost, endpoint+"-preview", map[string]string{"Cookie": headers["Cookie"], "Origin": ""}, target)
	if withoutOrigin.StatusCode != http.StatusForbidden {
		t.Fatalf("preview without Origin status=%d", withoutOrigin.StatusCode)
	}
	preview := send("-preview", target, 200)
	if preview["edition_id"] != edition || preview["base_revision"] != baseline || len(preview["preview_id"].(string)) != 64 {
		t.Fatalf("preview = %v", preview)
	}
	confirm := maps.Clone(target)
	for _, k := range []string{"edition_id", "base_revision", "preview_id", "title", "language"} {
		confirm[k] = preview[k]
	}
	for field, wrong := range map[string]any{"edition_id": "other", "title": "Different", "language": "en", "base_revision": "", "preview_id": strings.Repeat("f", 64)} {
		changed := maps.Clone(confirm)
		changed[field] = wrong
		send("", changed, 409)
	}
	replace("Book\nthird")
	send("", confirm, 409)
	state(baseline, 1)
	replace("Book\nother")
	r, body := doJSON(t, srv, http.MethodPost, endpoint, map[string]string{"Cookie": headers["Cookie"]}, confirm)
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("CSRF status=%d body=%s", r.StatusCode, body)
	}
	state(baseline, 1)
	first := send("", confirm, 200)
	again := send("", confirm, 200)
	if first["status"] != "imported" || first["revision_id"] == baseline || again["status"] != "already_present" || again["revision_id"] != first["revision_id"] {
		t.Fatalf("first=%v replay=%v", first, again)
	}
	state(first["revision_id"].(string), 2)
	if data, err := os.ReadFile(file); err != nil || string(data) != "Book\nother" {
		t.Fatalf("staged file = %q err=%v", data, err)
	}
}
