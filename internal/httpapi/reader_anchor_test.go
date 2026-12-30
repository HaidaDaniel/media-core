package httpapi

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadingAnchor(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "anchor", "n164a", map[int]string{1: "一\r\nа😀", 3: "third"})
	ctx := t.Context()
	path := "/api/v1/library-browser/editions/" + id + "/reading-anchor"
	call := func(headers map[string]string, body any, code int) map[string]any {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		resp, b := doJSON(t, srv, method, path, headers, body)
		if resp.StatusCode != code || strings.Contains(string(b), "😀") {
			t.Fatalf("got %d want %d %s", resp.StatusCode, code, b)
		}
		if code != 200 {
			return nil
		}
		return expectSuccess(t, resp, b)
	}
	status := call(h, nil, 200)
	if status["revision"] != float64(0) || status["anchor"] != nil {
		t.Fatal(status)
	}
	call(nil, nil, 401)
	read := func(n string) map[string]any {
		resp, b := doJSON(t, srv, "GET", "/api/v1/library-browser/editions/"+id+"/reader/narou/n164a/"+rev+"?chapter="+n+"&translations=1", h, nil)
		return expectSuccess(t, resp, b)
	}
	ch := read("1")
	p := map[string]any{"provider": "narou", "source_id": "n164a", "content_revision": rev, "chapter": 1, "chapter_key": ch["chapter_key"], "text_sha256": ch["source_sha256"], "paragraph": 1, "offset": 2}
	req := map[string]any{"request_id": "one", "expected_revision": 0, "anchor": p}
	call(map[string]string{"Cookie": h["Cookie"]}, req, 403)
	p["offset"] = 3
	call(h, req, 400)
	p["offset"] = 2
	saved := call(h, req, 200)
	if saved["revision"] != float64(1) || call(h, req, 200)["revision"] != float64(1) {
		t.Fatal(saved)
	}
	h2, _ := browserSession(t, srv)
	call(h, nil, 401)
	h = h2
	req["request_id"] = "second"
	call(h2, req, 409)
	if call(h2, nil, 200)["anchor"].(map[string]any)["offset"] != float64(2) {
		t.Fatal("lost saved position")
	}
	req["expected_revision"] = 1
	p["offset"] = 1
	call(h2, req, 409)
	req["reread"] = true
	if call(h2, req, 200)["revision"] != float64(2) {
		t.Fatal("reread")
	}
	req["request_id"] = "complete"
	req["expected_revision"] = 2
	req["complete"] = true
	req["edition_revision"] = status["edition_revision"]
	if _, err := db.DB().Exec("CREATE TRIGGER abort_completion BEFORE INSERT ON completed_chapters BEGIN SELECT RAISE(ABORT,'test'); END;"); err != nil {
		t.Fatal(err)
	}
	call(h, req, 500)
	if _, err := db.DB().Exec("DROP TRIGGER abort_completion"); err != nil {
		t.Fatal(err)
	}
	if got := call(h, nil, 200); got["revision"] != float64(2) || got["edition_revision"] != status["edition_revision"] {
		t.Fatal(got)
	}
	for range 2 {
		if call(h, req, 200)["completed"] != float64(1) {
			t.Fatal("completion")
		}
	}
	second, err := store.Open(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	reopened, err := second.ReadingStatus(ctx, id, nil)
	if err != nil || reopened.Revision != 3 || reopened.Anchor == nil || reopened.Anchor.Offset != 1 || reopened.Completed != 1 {
		t.Fatal(reopened, err)
	}
	var count int
	if err = second.DB().QueryRow("SELECT count(*) FROM progress_observations WHERE edition_id=?", id).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	updated, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "narou", SourceID: "n164a", Language: "ja", Title: "new", ExpectedCurrentRevision: &rev, Chapters: publishChapters(map[int]string{1: "changed", 3: "third"})})
	if err != nil {
		t.Fatal(err)
	}
	if call(h2, nil, 200)["relocation_required"] != true {
		t.Fatal("stale location accepted")
	}
	delete(req, "edition_revision")
	delete(req, "complete")
	req["request_id"] = "relocate"
	req["expected_revision"] = 3
	call(h2, req, 409)
	rev = updated.RevisionID
	p["content_revision"] = rev
	p["text_sha256"] = read("1")["source_sha256"]
	p["paragraph"] = 0
	p["offset"] = 0
	call(h2, req, 409)
	req["relocate"] = true
	if call(h2, req, 200)["relocation_required"] != false {
		t.Fatal("relocation failed")
	}
}

func TestReadingAnchorPublication(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "translation", "n164t", map[int]string{1: "original"})
	ctx := t.Context()
	st, err := library.New(db.DB(), filepath.Join(filepath.Dir(srv.cfg.StateDir), "library"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, "narou", "n164t")
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	key := order.Entries[0].Key
	v, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: "translation"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.PutTranslationChapter(ctx, v.ID, 1, []byte("текст"), "")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/library-browser/editions/" + id + "/reading-anchor"
	a := app.ReadingAnchor{Provider: "narou", SourceID: "n164t", ContentRevision: rev, Chapter: 1, ChapterKey: key, TextSHA256: c.SourceSHA256, Offset: 2}
	req := app.SaveAnchorRequest{RequestID: "source", AnchorUpdate: app.AnchorUpdate{ExpectedRevision: new(int64), Anchor: a}}
	resp, raw := doJSON(t, srv, "POST", path, h, req)
	expectSuccess(t, resp, raw)
	req.RequestID = "ru"
	*req.ExpectedRevision = 1
	req.Anchor.Language = "ru"
	req.Anchor.VersionID = v.ID
	req.Anchor.Selection = 1
	req.Anchor.Offset = 4
	req.Anchor.TextSHA256 = c.BlobSHA256
	resp, _ = doJSON(t, srv, "POST", path, h, req)
	if resp.StatusCode != 404 {
		t.Fatal(resp.StatusCode)
	}
	p, err := st.SelectChapter(ctx, library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: key, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256})
	if err != nil {
		t.Fatal(err)
	}
	req.Anchor.Selection = p.Seq
	resp, raw = doJSON(t, srv, "POST", path, h, req)
	expectSuccess(t, resp, raw)
	req.Anchor.Offset = 2
	resp, _ = doJSON(t, srv, "POST", path, h, req)
	if resp.StatusCode != 409 {
		t.Fatal(resp.StatusCode)
	}
	for query, offset := range map[string]float64{"": 4, "?provider=narou&source_id=n164t&selection=0": 2} {
		resp, raw = doJSON(t, srv, "GET", path+query, h, nil)
		got := expectSuccess(t, resp, raw)
		if got["anchor"].(map[string]any)["offset"] != offset || got["revision"] != float64(2) || got["completed"] != float64(0) {
			t.Fatal(got)
		}
	}
	req.RequestID = "back_to_original"
	*req.ExpectedRevision = 2
	req.Anchor = a
	req.Anchor.Offset = 1
	resp, raw = doJSON(t, srv, "POST", path, h, req)
	if resp.StatusCode != 409 {
		t.Errorf("source 2 -> translation 4 -> source 1 without reread: %d %s", resp.StatusCode, raw)
	}
}
func TestReadingAnchorConfirmedOrder(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "reorder", "n164r", map[int]string{1: "once", 3: "three"})
	ctx := t.Context()
	st, err := library.New(db.DB(), filepath.Join(filepath.Dir(srv.cfg.StateDir), "library"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, "narou", "n164r")
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	order.Entries[0], order.Entries[1] = order.Entries[1], order.Entries[0]
	if _, err = st.ConfirmChapterOrder(ctx, order); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/library-browser/editions/" + id + "/reading-anchor"
	for i, n := range []int{1, 3} {
		ch, err := svc.ReadChapterForReader(ctx, id, "narou", "n164r", rev, n, 1, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		a := app.ReadingAnchor{Provider: "narou", SourceID: "n164r", ContentRevision: rev, Chapter: n, ChapterKey: ch.ChapterKey, TextSHA256: ch.SourceSHA256}
		r := int64(i)
		req := app.SaveAnchorRequest{RequestID: ch.ChapterKey, AnchorUpdate: app.AnchorUpdate{ExpectedRevision: &r, Anchor: a}}
		resp, raw := doJSON(t, srv, "POST", path, h, req)
		if i == 0 {
			expectSuccess(t, resp, raw)
			continue
		}
		if resp.StatusCode != 409 {
			t.Fatalf("confirmed [3,1], 1 to 3 without reread: %d %s", resp.StatusCode, raw)
		}
		req.Reread = true
		resp, raw = doJSON(t, srv, "POST", path, h, req)
		expectSuccess(t, resp, raw)
	}
}

func TestReadingAnchorForwardCompletion(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "reorder", "n164r", map[int]string{1: "once", 3: "three"})
	ctx := t.Context()
	st, err := library.New(db.DB(), filepath.Join(filepath.Dir(srv.cfg.StateDir), "library"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, "narou", "n164r")
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	order.Entries[0], order.Entries[1] = order.Entries[1], order.Entries[0]
	if _, err = st.ConfirmChapterOrder(ctx, order); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/library-browser/editions/" + id + "/reading-anchor"
	for i, n := range []int{3, 1} {
		ch, err := svc.ReadChapterForReader(ctx, id, "narou", "n164r", rev, n, 1, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		a := app.ReadingAnchor{Provider: "narou", SourceID: "n164r", ContentRevision: rev, Chapter: n, ChapterKey: ch.ChapterKey, TextSHA256: ch.SourceSHA256}
		r := int64(i)
		req := app.SaveAnchorRequest{RequestID: ch.ChapterKey, AnchorUpdate: app.AnchorUpdate{ExpectedRevision: &r, Anchor: a}}
		status, err := svc.ReadingStatus(ctx, id, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Complete = true
		req.EditionRevision = &status.EditionRevision
		resp, raw := doJSON(t, srv, "POST", path, h, req)
		if resp.StatusCode != 200 {
			t.Fatalf("confirmed [3,1] forward completion %d, completed=%d, previousRev=%d: %d %s", n, status.Completed, status.Revision, resp.StatusCode, raw)
		}

		var count int
		err = db.DB().QueryRow("SELECT count(*) FROM progress_observations WHERE edition_id=? AND unit='chapter' AND position=?", id, i+1).Scan(&count)
		if err != nil || count != 1 {
			t.Fatal(count, err)
		}
	}
	final, err := svc.ReadingStatus(ctx, id, nil)
	if err != nil || final.Completed != 2 || final.Revision != 2 || final.Anchor.Chapter != 1 {
		t.Fatal(final, err)
	}
}

func TestReadingAnchorTotals(t *testing.T) {
	for _, total := range []string{"2", "5"} {
		t.Run(total, func(t *testing.T) {
			srv, svc, db := startLibraryServer(t)
			h, _ := browserSession(t, srv)
			_, id, rev := seedContent(t, svc, "prior", "n164p", map[int]string{1: "once", 3: "three"})
			ctx := t.Context()
			status, err := svc.ReadingStatus(ctx, id, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, raw := doJSON(t, srv, "POST", "/api/v1/editions/"+id+"/progress", h, map[string]any{"request_id": "manual", "expected_revision": status.EditionRevision, "unit": "chapter", "position": "1", "total": total})
			expectSuccess(t, resp, raw)
			status, err = svc.ReadingStatus(ctx, id, nil)
			if err != nil {
				t.Fatal(err)
			}
			ch, err := svc.ReadChapterForReader(ctx, id, "narou", "n164p", rev, 3, 1, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			a := app.ReadingAnchor{Provider: "narou", SourceID: "n164p", ContentRevision: rev, Chapter: 3, ChapterKey: ch.ChapterKey, TextSHA256: ch.SourceSHA256}
			req := app.SaveAnchorRequest{RequestID: "third", AnchorUpdate: app.AnchorUpdate{ExpectedRevision: &status.Revision, Anchor: a, Complete: true, EditionRevision: &status.EditionRevision}}
			resp, raw = doJSON(t, srv, "POST", "/api/v1/library-browser/editions/"+id+"/reading-anchor", h, req)
			if resp.StatusCode != 200 {
				t.Fatalf("1/%s then complete 3 returned %d: %s", total, resp.StatusCode, raw)
			}
			var got string
			if err := db.DB().QueryRow("SELECT COALESCE(total,'missing') FROM progress_observations WHERE edition_id=? AND position='3'", id).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != "missing" {
				t.Errorf("new observation implicitly inherited total %s", got)
			}
		})
	}
}
