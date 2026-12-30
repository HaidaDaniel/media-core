package httpapi

import (
	"fmt"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReaderPublished(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	ctx := t.Context()
	_, edition, rev := seedContent(t, svc, "published", "n162a", map[int]string{1: "original", 3: "third"})
	root := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")
	st, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, "narou", "n162a")
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	key := order.Entries[0].Key
	base := "/api/v1/library-browser/editions/" + edition + "/reader/narou/n162a/" + rev
	path := base + "?chapter=1&language=ru"
	get := func(url string, h map[string]string, status int) map[string]any {
		t.Helper()
		resp, b := doJSON(t, srv, http.MethodGet, url, h, nil)
		if resp.StatusCode != status || strings.Contains(string(b), "secret draft") || strings.Contains(string(b), root) {
			t.Fatalf("reader status %d want %d, response bytes %d", resp.StatusCode, status, len(b))
		}
		if status != 200 {
			return nil
		}
		if !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
			t.Fatal("cacheable")
		}
		return expectSuccess(t, resp, b)
	}
	state := func(url, status, text string) map[string]any {
		t.Helper()
		d := get(url, headers, 200)
		meta := d["translation"].(map[string]any)
		if meta["status"] != status || meta["chapter_key"] != key || text == "" && d["text"] != nil || text != "" && d["text"] != text {
			t.Fatalf("status %s, match %t", meta["status"], d["text"] == text)
		}
		return meta
	}
	get(path, nil, 401)
	get(path, bearer(createKey(t, svc, "library:read")), 401)
	get(path+"&language=en", headers, 400)
	get(path+"&selection=0", headers, 400)
	get(path+"&translations=1", headers, 400)
	get(path+"&selection=1&selection=2", headers, 400)
	get(base+"?chapter=1&selection=1", headers, 400)
	get(base+"?language=ru&page=1", headers, 400)
	get(base+"?chapter=1&language=..", headers, 400)
	state(path, "missing", "")
	makeChoice := func(name, text string) library.ChapterChoice {
		v, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: edition, SourceRevision: rev, Language: "ru", TranslatorRunID: name})
		if err != nil {
			t.Fatal(err)
		}
		c, err := st.PutTranslationChapter(ctx, v.ID, 1, []byte(text), "")
		if err != nil {
			t.Fatal(err)
		}
		return library.ChapterChoice{EditionID: edition, SourceID: src.SourceID, Revision: rev, Key: key, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256}
	}
	approved := makeChoice("unpublished", "secret draft")
	if _, err = st.PutTranslationChapter(ctx, approved.VersionID, 3, []byte("secret draft chapter three"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err = st.FinalizeTranslationVersion(ctx, edition, approved.VersionID); err != nil {
		t.Fatal(err)
	}
	state(path, "pending", "")
	if choices := get(base+"?chapter=1&translations=1", headers, 200)["publications"].([]any); len(choices) != 0 {
		t.Fatal("approved unpublished text listed")
	}
	a := makeChoice("one", "first")
	state(path, "pending", "")
	get(path+"&version_id="+a.VersionID, headers, 400)
	get(path+"&selection=1", headers, 404)
	first, err := st.SelectChapter(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	b := makeChoice("two", "second")
	b.PreviousSeq = first.Seq
	last, err := st.SelectChapter(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	secret := makeChoice("draft", "secret draft")
	old := path + fmt.Sprintf("&selection=%d", first.Seq)
	get(strings.Replace(old, "ru&", "en&", 1), headers, 404)
	get(strings.Replace(old, "chapter=1", "chapter=3", 1), headers, 404)
	get(strings.Replace(old, edition, "wrong", 1), headers, 404)
	get(path+"&version_id="+secret.VersionID, headers, 400)
	var high, events int64
	if err = db.DB().QueryRow("SELECT max(seq) FROM change_log").Scan(&high); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		head := state(path, "selected", "second")
		if head["selection"] != float64(last.Seq) || head["version_id"] != b.VersionID || head["blob_sha256"] != b.BlobSHA256 {
			t.Fatal("wrong publication")
		}
		prior := state(old, "historical", "first")
		if prior["historical"] != true {
			t.Fatal(prior)
		}
		original := get(base+"?chapter=1&translations=1", headers, 200)
		if original["text"] != "original" || len(original["publications"].([]any)) != 2 {
			t.Fatal("wrong choices")
		}
	}
	if err = db.DB().QueryRow("SELECT max(seq) FROM change_log").Scan(&events); err != nil || events != high {
		t.Fatal("read changed history")
	}
	blob := filepath.Join(root, "blobs", b.BlobSHA256[:2], b.BlobSHA256)
	if err = os.WriteFile(blob, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	get(path, headers, 500)
	if err = os.WriteFile(blob, []byte("second"), 0600); err != nil {
		t.Fatal(err)
	}
	state(path, "selected", "second")
	publish := func(prev string, chapters map[int]string) string {
		res, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "narou", SourceID: "n162a", Language: "ja", Title: "作品", ExpectedCurrentRevision: &prev, Chapters: publishChapters(chapters)})
		if err != nil {
			t.Fatal(err)
		}
		return res.RevisionID
	}
	more := publish(rev, map[int]string{1: "original", 3: "third", 4: "four"})
	state(strings.Replace(path, rev, more, 1), "selected", "second")
	revised := publish(more, map[int]string{1: "changed", 3: "third"})
	state(strings.Replace(path, rev, revised, 1), "stale", "")
	state(path, "stale", "")
	if state(old, "stale", "first")["historical"] != true {
		t.Fatal("lost historical flag")
	}
	removed := publish(revised, map[int]string{3: "third"})
	state(strings.Replace(path, rev, removed, 1), "removed", "")
	t.Log("missing, pending, two selected versions, historical, digest failure then repair, unchanged, stale and removed, no draft bytes")
}
