package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"reflect"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/httpapi"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestReadingPositionSurface(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	list, err := e.session.ListTools(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"get_reading_position": true, "list_bookmarks": true, "set_reading_position": false, "change_bookmark": false}
	for _, tool := range list.Tools {
		if read, ok := want[tool.Name]; ok {
			if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != read {
				t.Fatal(tool.Name)
			}
			delete(want, tool.Name)
		}
	}
	if len(want) != 0 {
		t.Fatal("missing tools", want)
	}
}

// Exercise both authenticated browser routes and actual SDK calls over one
// disposable catalog. No session or credential material leaves the fixture.
func TestReadingPositionParity(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	work := seedWork(t, e.db, store.TitleInput{Text: "Positions", Kind: domain.TitleOriginal, Provenance: "manual"})
	id := seedEdition(t, e.db, work, domain.KindWebNovel)
	other := seedEdition(t, e.db, work, domain.KindBook)
	rev := readerPublish(t, e, id, "local", "pages", "ja", "Book", map[int]readerChapterInput{1: {Text: "頁\r\nа😀я"}}).RevisionID
	secret, err := httpapi.GenerateOwnerSecret(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := httpapi.New(&config.Config{StateDir: e.stateDir, ListenAddr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	srv.WithCatalog(e.svc)
	ctx, cancel := context.WithCancel(e.ctx)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	defer func() { cancel(); <-done }()
	for n := 0; srv.Addr() == nil; n++ {
		if n > 200 {
			t.Fatal("session server unavailable")
		}
		time.Sleep(5 * time.Millisecond)
	}
	origin := "http://" + srv.Addr().String()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	csrf := ""
	web := func(path string, body any, out any) {
		t.Helper()
		method := "GET"
		var buf bytes.Buffer
		if body != nil {
			method = "POST"
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		r, err := http.NewRequestWithContext(ctx, method, origin+"/api/v1/"+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CSRF-Token", csrf)
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(path, res.StatusCode)
		}
		reply := struct {
			Data any `json:"data"`
		}{Data: out}
		if err = json.NewDecoder(res.Body).Decode(&reply); err != nil {
			t.Fatal(err)
		}
	}
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	web("session", map[string]string{"owner_secret": secret}, &session)
	csrf = session.CSRF
	base := "library-browser/editions/" + id + "/"
	var original originalReadResult
	inventoryDecode(t, e.call("read_original", readerArgs(id, "local", "pages", rev, "chapter", map[string]any{"chapter": 1})), &original)
	var httpChapter app.ReadableChapter
	web(base+"reader/local/pages/"+rev+"?chapter=1&translations=1", nil, &httpChapter)
	if original.ChapterKey == "" || original.ChapterKey != httpChapter.ChapterKey || original.SourceSHA256 != httpChapter.SourceSHA256 || original.UntrustedText.Content != httpChapter.Text {
		t.Fatal("chapter mismatch")
	}
	a := app.ReadingAnchor{Provider: "local", SourceID: "pages", ContentRevision: rev, Chapter: 1, ChapterKey: original.ChapterKey, TextSHA256: original.SourceSHA256, Paragraph: 1, Offset: 1}
	get := map[string]any{"edition_id": id}
	read := func(input map[string]any) app.ReadingStatus {
		t.Helper()
		var status app.ReadingStatus
		inventoryDecode(t, e.call("get_reading_position", input), &status)
		return status
	}
	before := snapshotReaderSideEffects(t, e, id)
	if st := read(get); st.Revision != 0 || st.Anchor != nil {
		t.Fatal(st)
	}
	if code := failureCode(t, e.call("list_bookmarks", map[string]any{"edition_id": "missing"})); code != "not_found" {
		t.Fatal(code)
	}
	var marks store.BookmarkList
	inventoryDecode(t, e.call("list_bookmarks", get), &marks)
	if !e.call("get_reading_position", map[string]any{"edition_id": id, "provider": "local"}).IsError {
		t.Fatal("accepted incomplete scope")
	}
	if len(marks.Items) != 0 || snapshotReaderSideEffects(t, e, id) != before {
		t.Fatal("read changed progress")
	}
	var saved app.ReadingStatus
	web(base+"reading-anchor", map[string]any{"anchor": a, "request_id": "web", "expected_revision": 0}, &saved)
	if got := read(get); !reflect.DeepEqual(got, saved) {
		t.Fatal("web save missing", got)
	}
	write := map[string]any{"action": "save", "edition_id": id, "request_id": "position", "expected_revision": 0, "anchor": a}
	if code := failureCode(t, e.call("set_reading_position", write)); code != "revision_conflict" {
		t.Fatal(code)
	}
	if !reflect.DeepEqual(read(get), saved) {
		t.Fatal("older tab replaced latest anchor")
	}
	a.Offset = 2
	write["anchor"], write["expected_revision"] = a, saved.Revision
	if _, err = e.db.DB().Exec("CREATE TRIGGER fail_position BEFORE INSERT ON change_log WHEN NEW.operation='reading_position_set' BEGIN SELECT RAISE(ABORT,'fixture'); END"); err != nil {
		t.Fatal(err)
	}
	if !e.call("set_reading_position", write).IsError || !reflect.DeepEqual(read(get), saved) {
		t.Fatal("position survived a failed timeline insert")
	}
	if _, err = e.db.DB().Exec("DROP TRIGGER fail_position"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		inventoryDecode(t, e.call("set_reading_position", write), &saved)
	}
	if saved.Revision != 2 || *saved.Anchor != a || saved.Completed != 0 {
		t.Fatal(saved)
	}
	var visible app.ReadingStatus
	web(base+"reading-anchor", map[string]any{"anchor": a, "request_id": "position", "expected_revision": 1}, &visible)
	if !reflect.DeepEqual(visible, saved) {
		t.Fatal("web did not replay MCP receipt")
	}
	web(base+"reading-anchor", nil, &visible)
	if !reflect.DeepEqual(visible, saved) {
		t.Fatal(visible)
	}
	mark := map[string]any{"action": "add", "request_id": "bookmark", "edition_id": id, "expected_revision": marks.Revision, "anchor": a, "name": "Star"}
	var receipt store.BookmarkReceipt
	for range 2 {
		inventoryDecode(t, e.call("change_bookmark", mark), &receipt)
	}
	web(base+"bookmarks", nil, &marks)
	if len(marks.Items) != 1 || marks.Items[0].ID != receipt.ID || marks.Items[0].Anchor != a || !reflect.DeepEqual(read(get), saved) {
		t.Fatal(marks)
	}
	mark["edition_id"], mark["request_id"] = other, "foreign"
	if !e.call("change_bookmark", mark).IsError {
		t.Fatal("accepted wrong edition")
	}
	remove := map[string]any{"action": "retire", "request_id": "retire", "edition_id": id, "expected_revision": marks.Revision, "remove_id": receipt.ID}
	remove["expected_revision"] = 0
	if code := failureCode(t, e.call("change_bookmark", remove)); code != "revision_conflict" {
		t.Fatal(code)
	}
	var unchanged store.BookmarkList
	inventoryDecode(t, e.call("list_bookmarks", get), &unchanged)
	if !reflect.DeepEqual(unchanged, marks) || !reflect.DeepEqual(read(get), saved) {
		t.Fatal("stale removal changed state")
	}
	remove["expected_revision"] = marks.Revision
	for range 2 {
		inventoryDecode(t, e.call("change_bookmark", remove), &receipt)
	}
	inventoryDecode(t, e.call("list_bookmarks", get), &marks)
	if len(marks.Items) != 0 || marks.Revision != 2 || !reflect.DeepEqual(read(get), saved) {
		t.Fatal(marks)
	}
	st, err := library.New(e.db.DB(), e.root)
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, a.Provider, a.SourceID)
	if err != nil {
		t.Fatal(err)
	}
	v, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: "test-run"})
	if err != nil {
		t.Fatal(err)
	}
	translated, err := st.PutTranslationChapter(ctx, v.ID, 1, []byte("Утро"), "")
	if err != nil {
		t.Fatal(err)
	}
	choice, err := st.SelectChapter(ctx, library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: a.ChapterKey, Language: "ru", VersionID: v.ID, SourceSHA256: translated.SourceSHA256, BlobSHA256: translated.BlobSHA256})
	if err != nil {
		t.Fatal(err)
	}
	ru := a
	ru.Selection, ru.Language, ru.VersionID, ru.Paragraph = choice.Seq, "ru", v.ID, 0
	write["anchor"], write["request_id"], write["expected_revision"] = ru, "wrong-digest", saved.Revision
	if !e.call("set_reading_position", write).IsError {
		t.Fatal("accepted source digest as translated text")
	}
	ru.TextSHA256 = translated.BlobSHA256
	write["anchor"], write["request_id"], write["action"] = ru, "finish", "complete"
	if !e.call("set_reading_position", write).IsError {
		t.Fatal("unguarded completion")
	}
	write["edition_revision"] = read(get).EditionRevision
	for range 2 {
		inventoryDecode(t, e.call("set_reading_position", write), &saved)
	}
	if saved.Completed != 1 || saved.Revision != 3 || *saved.Anchor != ru {
		t.Fatal(saved)
	}
	if got := read(map[string]any{"edition_id": id, "provider": "local", "source_id": "pages", "selection": 0}); *got.Anchor != a || got.Revision != 3 {
		t.Fatal(got)
	}
	web(base+"reading-anchor", nil, &visible)
	if !reflect.DeepEqual(visible, saved) {
		t.Fatal(visible)
	}
	var n int
	if err = e.db.DB().QueryRow(`SELECT count(*) FROM change_log WHERE edition_id=? AND channel='mcp_stdio' AND actor='shared_owner' AND operation IN ('bookmark_added','bookmark_retired','reading_position_set','chapter_completed','progress_recorded')`, id).Scan(&n); err != nil || n != 5 {
		t.Fatal(n, err)
	}
	if err = e.db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='reading_position_set' AND channel='web'").Scan(&n); err != nil || n != 0 {
		t.Fatal("automatic movement flooded timeline", n, err)
	}
}
