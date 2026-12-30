package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestMCPTranslationRoles(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	w := seedWork(t, e.db, store.TitleInput{Text: "Example", Kind: domain.TitleOriginal, Provenance: "manual"})
	ed := seedEdition(t, e.db, w, domain.KindWebNovel)
	ja := inventoryBindAndPublish(t, e, ed, "original", "ja", "Book", map[int]string{1: "one", 4: "four"})
	ru := inventoryBindAndPublish(t, e, ed, "separate", "ru", "Book", map[int]string{1: "one ru"})
	src, err := e.svc.LibrarySource(e.ctx, "narou", "original")
	if err != nil {
		t.Fatal(err)
	}
	draft := map[string]any{"edition_id": ed, "source_id": src.Source.SourceID, "source_revision": ja.RevisionID, "language": "en", "translator_run_id": "attempt-a", "confirm": true}
	draft["confirm"] = false
	if !e.call("create_translation_draft", draft).IsError {
		t.Fatal("implicit draft")
	}
	draft["confirm"] = true
	var v, again library.TranslationVersion
	inventoryDecode(t, e.call("create_translation_draft", draft), &v)
	inventoryDecode(t, e.call("create_translation_draft", draft), &again)
	if v.ID == "" || again.ID != v.ID || v.Origin != "machine" || v.Status != "draft" {
		t.Fatal(v, again)
	}
	inventoryBindAndPublish(t, e, ed, "original", "ja", "Book", map[int]string{1: "new", 4: "four"})
	in := map[string]any{"edition_id": ed, "provider": "narou", "source_id": "original", "source_revision": ja.RevisionID, "language": "ru", "chapters": []app.BrowserTranslationInput{{Number: 1, Text: "first"}, {Number: 7, Text: "extra"}}, "confirm": true}
	var result struct {
		library.TranslationVersion
		Progress  library.TranslationProgress `json:"progress"`
		Unmatched []int                       `json:"unmatched"`
	}
	inventoryDecode(t, e.call("import_translation", in), &result)
	if result.Status != "draft" || result.Origin != "imported" || result.SourceRevision != ja.RevisionID || result.Progress.Translated != 2 || len(result.Unmatched) != 2 || result.Unmatched[1] != 7 {
		t.Fatal(result)
	}
	web, err := e.svc.BrowserImportExternalTranslation(e.ctx, app.BrowserImportExternalTranslationRequest{EditionID: ed, Provider: "narou", SourceID: "original", SourceRevision: ja.RevisionID, Language: "ru", Chapters: in["chapters"].([]app.BrowserTranslationInput)})
	if err != nil || web.ID != result.ID {
		t.Fatal(err, web)
	}
	in["source_revision"] = ru.RevisionID
	if !e.call("import_translation", in).IsError {
		t.Fatal("foreign revision")
	}
	russian, err := e.svc.LibrarySource(e.ctx, "narou", "separate")
	if err != nil || russian.Source.CurrentRevision != ru.RevisionID {
		t.Fatal("foreign source changed")
	}
	versions, err := e.svc.LibraryTranslations(e.ctx, ed)
	if err != nil || len(versions) != 2 {
		t.Fatal(versions, err)
	}
	var n int
	if err = e.db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='translation_changed' AND channel='mcp_stdio'").Scan(&n); err != nil || n != 2 {
		t.Fatal(err, n)
	}
	t.Log("machine en and imported ru drafts, old ja revision kept separate from Russian source, exact web replay")
}
func TestMCPTranslationStage(t *testing.T) {
	e, path, dest := staged(t)
	ed := dest["edition_id"].(string)
	published := inventoryBindAndPublish(t, e, ed, "chapterbook", "ja", "Book", map[int]string{1: "one", 2: "two"})
	dest["name"] = filepath.Base(filepath.Dir(path))
	dest["provider"] = "narou"
	dest["source_id"] = "chapterbook"
	dest["translation_language"] = "ru"
	dest["source_revision"] = published.RevisionID
	var p map[string]any
	preview := func() string {
		inventoryDecode(t, e.call("preview_inbox", dest), &p)
		return p["choice"].(string)
	}
	input := map[string]any{"edition_id": ed, "provider": "narou", "source_id": "chapterbook", "source_revision": published.RevisionID, "language": "ru", "choice": preview(), "confirm": true}
	if !e.call("import_inbox", map[string]any{"choice": input["choice"], "confirm": true}).IsError {
		t.Fatal("translation choice used as original")
	}
	input["language"] = "en"
	if !e.call("import_translation", input).IsError {
		t.Fatal("language changed")
	}
	input["language"] = "ru"
	if err := os.WriteFile(path, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if !e.call("import_translation", input).IsError {
		t.Fatal("stale bytes")
	}
	input["choice"] = preview()
	var a, b library.TranslationVersion
	inventoryDecode(t, e.call("import_translation", input), &a)
	inventoryDecode(t, e.call("import_translation", input), &b)
	detail, err := e.svc.LibraryTranslation(e.ctx, ed, a.ID)
	if err != nil || a.ID != b.ID || a.Status != "draft" || detail.Progress.Missing != 1 || detail.Progress.Approved != 0 {
		t.Fatal(err, a, b)
	}
	page, err := e.svc.ReadChapterForReader(e.ctx, ed, "narou", "chapterbook", published.RevisionID, 1, 20, "", 0)
	if err != nil || len(page.Publications) != 0 {
		t.Fatal("draft reader visibility", err)
	}
	inventoryBindAndPublish(t, e, ed, "chapterbook", "ja", "Book", map[int]string{1: "replacement"})
	if !e.call("import_translation", input).IsError {
		t.Fatal("stale source accepted")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	t.Log("changed bytes, wrong purpose, language or source rejected, draft with one missing and zero approved")
}
