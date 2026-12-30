package httpapi

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestReaderBookmarks(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "marks", "n167a", map[int]string{1: "一\r\nа😀", 3: "third"})
	ctx := t.Context()
	base := "/api/v1/library-browser/editions/" + id
	call := func(headers map[string]string, body any, code int) map[string]any {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		resp, b := doJSON(t, srv, method, base+"/bookmarks", headers, body)
		if resp.StatusCode != code || strings.Contains(string(b), "😀") {
			t.Fatalf("bookmarks got %d want %d", resp.StatusCode, code)
		}
		if code != 200 {
			return nil
		}
		return expectSuccess(t, resp, b)
	}
	initial := call(h, nil, 200)
	if initial["revision"] != float64(0) || len(initial["items"].([]any)) != 0 {
		t.Fatal(initial)
	}
	call(nil, nil, 401)
	resp, b := doJSON(t, srv, "GET", base+"/reader/narou/n167a/"+rev+"?chapter=1&translations=1", h, nil)
	ch := expectSuccess(t, resp, b)
	pin := map[string]any{"provider": "narou", "source_id": "n167a", "content_revision": rev, "chapter": 1, "chapter_key": ch["chapter_key"], "text_sha256": ch["source_sha256"], "paragraph": 1, "offset": 3}
	req := map[string]any{"request_id": "create", "expected_revision": 0, "anchor": pin, "name": "Звезда"}
	call(map[string]string{"Cookie": h["Cookie"]}, req, 403)
	call(h, req, 400)
	pin["offset"] = 2
	if _, err := db.DB().Exec("CREATE TRIGGER stop_mark BEFORE INSERT ON change_log WHEN NEW.operation='bookmark_added' BEGIN SELECT RAISE(ABORT,'fixture'); END"); err != nil {
		t.Fatal(err)
	}
	call(h, req, 500)
	if call(h, nil, 200)["revision"] != float64(0) {
		t.Fatal("failed event left a bookmark")
	}
	if _, err := db.DB().Exec("DROP TRIGGER stop_mark"); err != nil {
		t.Fatal(err)
	}
	created := call(h, req, 200)
	if call(h, req, 200)["id"] != created["id"] {
		t.Fatal("replayed as new")
	}
	req["request_id"] = "stale"
	call(h, req, 409)
	req["expected_revision"] = 1
	if call(h, req, 200)["id"] != created["id"] {
		t.Fatal("duplicate")
	}
	list := call(h, nil, 200)
	if len(list["items"].([]any)) != 1 || list["revision"] != float64(1) {
		t.Fatal(list)
	}
	var raw bytes.Buffer
	if _, err := svc.Export(ctx, &raw); err != nil || !strings.Contains(raw.String(), "Звезда") {
		t.Fatal("export missing", err)
	}
	_, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "narou", SourceID: "n167a", Language: "ja", Title: "updated", ExpectedCurrentRevision: &rev, Chapters: publishChapters(map[int]string{1: "changed", 3: "third"})})
	if err != nil {
		t.Fatal(err)
	}
	item := call(h, nil, 200)["items"].([]any)[0].(map[string]any)
	if item["stale"] != true || item["anchor"].(map[string]any)["content_revision"] != rev {
		t.Fatal(item)
	}
	req["request_id"] = "new"
	call(h, req, 409)
	req["request_id"] = "create"
	req["expected_revision"] = 0
	if call(h, req, 200)["id"] != created["id"] {
		t.Fatal("lost receipt")
	}
	remove := map[string]any{"request_id": "remove", "expected_revision": 1, "remove_id": created["id"]}
	for range 2 {
		if call(h, remove, 200)["revision"] != float64(2) {
			t.Fatal("remove replay")
		}
	}
	if len(call(h, nil, 200)["items"].([]any)) != 0 {
		t.Fatal("retired bookmark visible")
	}
	var n int
	if err = db.DB().QueryRow("SELECT (SELECT count(*) FROM reading_anchors)+(SELECT count(*) FROM notes)+(SELECT count(*) FROM progress_observations)+(SELECT count(*) FROM completed_chapters)").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err = db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation IN ('bookmark_added','bookmark_retired') AND channel='web' AND edition_id=?", id).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	a, err := backup.Create(ctx, backup.Options{StateDir: srv.cfg.StateDir, DestDir: t.TempDir(), LibraryRoot: filepath.Join(filepath.Dir(srv.cfg.StateDir), "library"), Name: "bookmarks"})
	if err != nil {
		t.Fatal(err)
	}
	pair, err := backup.StagePair(ctx, a.Path, filepath.Join(t.TempDir(), "restored"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Open(pair.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err = second.DB().QueryRow("SELECT count(*) FROM reader_bookmarks WHERE id=? AND retired_revision=2", created["id"]).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestReaderBookmarksConcurrent(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	_, id, rev := seedContent(t, svc, "marks-race", "n167b", map[int]string{1: "一\nа😀"})
	ctx := t.Context()
	ch, err := svc.ReadChapterForReader(ctx, id, "narou", "n167b", rev, 1, 1, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Open(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	another := app.NewService(second, app.WithLibraryRoot(filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")))
	a := app.ReadingAnchor{Provider: "narou", SourceID: "n167b", ContentRevision: rev, Chapter: 1, ChapterKey: ch.ChapterKey, TextSHA256: ch.SourceSHA256, Paragraph: 1, Offset: 2}
	req := app.BookmarkRequest{RequestID: "double", ExpectedRevision: new(int64), Name: "Утро", Anchor: &a}
	results := make(chan error, 2)
	for _, service := range []*app.Service{svc, another} {
		go func() { _, e := service.ChangeBookmark(ctx, id, req, trustedActor()); results <- e }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='bookmark_added'").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	list, err := another.ListBookmarks(ctx, id)
	if err != nil || len(list.Items) != 1 || list.Revision != 1 || list.Items[0].Anchor != a {
		t.Fatal(list, err)
	}
}
