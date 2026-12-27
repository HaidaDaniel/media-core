package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

const watchURL = "https://ncode.syosetu.com/n1234a/"
const watchPath = "/api/v1/library-browser/watch/"

func TestBrowserWatchOffline(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	checkRows := func(works, sources, links int) {
		t.Helper()
		for table, want := range map[string]int{"works": works, "content_sources": sources, "watch_links": links} {
			var n int
			if e := db.DB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); e != nil || n != want {
				t.Fatalf("%s %d want %d: %v", table, n, want, e)
			}
		}
	}
	req := map[string]any{"url": "https://ncode.syosetu.com/N1234A", "title": "Example"}
	resp, body := doJSON(t, srv, "POST", watchPath+"preview", h, req)
	preview := expectSuccess(t, resp, body)
	if preview["canonical_url"] != watchURL || preview["issue"] != "watcher_disabled" {
		t.Fatal(preview)
	}
	checkRows(0, 0, 0)
	req["request_id"] = "local-1"
	for _, bad := range []string{"http://ncode.syosetu.com/n1234a/", watchURL + "1/", watchURL + "?x=1", watchURL + "#next", "", "https://example.invalid/n1234a/"} {
		denied, raw := doJSON(t, srv, "POST", watchPath+"confirm", h, map[string]any{"url": bad, "request_id": "x", "title": "Example"})
		if denied.StatusCode != 400 {
			t.Fatalf("invalid link %d %s", denied.StatusCode, raw)
		}
	}
	for _, headers := range []map[string]string{nil, {"Cookie": h["Cookie"]}, {"Cookie": h["Cookie"], "X-CSRF-Token": h["X-CSRF-Token"], "Origin": "https://other.invalid"}, {"Authorization": "Bearer test"}} {
		denied, _ := doJSON(t, srv, "POST", watchPath+"confirm", headers, req)
		if denied.StatusCode != http.StatusForbidden && denied.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unexpected status %d", denied.StatusCode)
		}
	}
	checkRows(0, 0, 0)
	var edition string
	for i := 0; i < 2; i++ {
		resp, body = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
		data := expectSuccess(t, resp, body)
		got := data["edition_id"].(string)
		if i > 0 && got != edition {
			t.Fatal("duplicate edition")
		}
		edition = got
		checkRows(1, 1, 0)
	}
	_, different := seedWork(t, svc, "other", []store.TitleInput{titleInput("Other", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	req["edition_id"] = *different
	resp, body = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	if resp.StatusCode != 409 {
		t.Fatalf("different edition %s", body)
	}
	checkRows(2, 1, 0)
}

func TestBrowserWatchExplicitTitleDecision(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	work, _ := seedWork(t, svc, "other", []store.TitleInput{titleInput("Similar", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	req := map[string]any{"url": watchURL, "title": "Similar"}
	resp, body := doJSON(t, srv, "POST", watchPath+"preview", h, req)
	match := expectSuccess(t, resp, body)["match"].(map[string]any)
	if match["outcome"] != "candidates" || match["candidate_token"] == nil {
		t.Fatal(match)
	}
	req["request_id"] = "distinct"
	resp, body = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	if resp.StatusCode != 409 {
		t.Fatal(string(body))
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM content_sources").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	req["distinct_token"] = match["candidate_token"]
	resp, body = doJSON(t, srv, "POST", watchPath+"confirm", h, req)
	if expectSuccess(t, resp, body)["work_id"] == work {
		t.Fatal("title match auto-selected")
	}
}

func TestBrowserWatchStrictBody(t *testing.T) {
	for _, raw := range []string{`{"url":"first","url":"second"}`, `{"url":"first","URL":"second"}`, `{"url":"x"} {}`, `{"monitor":null}`, `{"actor":"other"}`, `null`, `{"endpoint":"example"}`} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(raw))
		w := httptest.NewRecorder()
		if decodeWatch(w, r, &app.WatchConfirmation{}) || w.Code != 400 {
			t.Error(raw)
		}
	}
}
