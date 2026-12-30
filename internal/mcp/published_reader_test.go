package mcp

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPublishedReader(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	tools, err := e.session.ListTools(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tool := range tools.Tools {
		if tool.Name == "read_translation" {
			found = tool.Annotations != nil && tool.Annotations.ReadOnlyHint && tool.Annotations.OpenWorldHint != nil && !*tool.Annotations.OpenWorldHint
		}
	}
	if !found {
		t.Fatal("missing local read_translation tool")
	}
	work := seedWork(t, e.db, store.TitleInput{Text: "Versions", Kind: domain.TitleOriginal, Provenance: "manual"})
	id := seedEdition(t, e.db, work, domain.KindWebNovel)
	rev := readerPublish(t, e, id, "local", "novel", "ja", "Original", map[int]readerChapterInput{1: {Text: "原文"}}).RevisionID
	args := readerArgs(id, "local", "novel", rev, "versions", map[string]any{"chapter": 1, "language": "ru"})
	type response struct {
		ChapterKey   string                      `json:"chapter_key"`
		Status       string                      `json:"status"`
		Publications []library.ReaderPublication `json:"publications"`
		Text         *untrustedOriginalText      `json:"untrusted_text"`
		Next         string                      `json:"next_cursor"`
	}
	call := func() response {
		t.Helper()
		var out response
		inventoryDecode(t, e.call("read_translation", args), &out)
		return out
	}
	missing := call()
	if missing.Status != "missing" || missing.Text != nil || missing.ChapterKey == "" {
		t.Fatal(missing)
	}
	st, err := library.New(e.db.DB(), e.root)
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(e.ctx, "local", "novel")
	if err != nil {
		t.Fatal(err)
	}
	create := func(run, text string) library.ChapterChoice {
		v, err := st.CreateTranslationVersion(e.ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: run})
		if err != nil {
			t.Fatal(err)
		}
		ch, err := st.PutTranslationChapter(e.ctx, v.ID, 1, []byte(text), "")
		if err != nil {
			t.Fatal(err)
		}
		return library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: missing.ChapterKey, Language: "ru", VersionID: v.ID, SourceSHA256: ch.SourceSHA256, BlobSHA256: ch.BlobSHA256}
	}
	_, err = st.ImportExternalTranslation(e.ctx, library.ImportExternalTranslationRequest{EditionID: id, Provider: "local", SourceID: "novel", SourceRevision: rev, Language: "fr", Chapters: []library.InputChapter{{Number: 1, Text: []byte("unaligned")}}})
	if err != nil {
		t.Fatal(err)
	}
	args["language"] = "fr"
	if manual := call(); manual.Text != nil || len(manual.Publications) > 0 {
		t.Fatal("unverified import exposed")
	}
	args["language"] = "ru"
	draft := create("never", "hidden")
	for i := 0; i < 2; i++ {
		pending := call()
		if pending.Status != "pending" || pending.Text != nil || len(pending.Publications) != 0 {
			t.Fatal(pending)
		}
		if i == 0 {
			if _, err := st.FinalizeTranslationVersion(e.ctx, id, draft.VersionID); err != nil {
				t.Fatal(err)
			}
		}
	}
	text := strings.Repeat("日本語😀тест", 690)
	a, err := st.SelectChapter(e.ctx, create("first", text))
	if err != nil {
		t.Fatal(err)
	}
	options := call()
	if len(options.Publications) != 1 || options.Publications[0].Selection != a.Seq || options.Text != nil {
		t.Fatal(options)
	}
	args["action"] = "chapter"
	args["chapter_key"] = missing.ChapterKey
	args["selection"] = a.Seq
	first := call()
	if first.Text == nil || !first.Text.Untrusted || len(first.Text.Content) > 8192 || first.Next == "" || !utf8.ValidString(first.Text.Content) {
		t.Fatal("bad first chunk")
	}
	next := create("second", "new")
	next.PreviousSeq = a.Seq
	b, err := st.SelectChapter(e.ctx, next)
	if err != nil {
		t.Fatal(err)
	}
	before := snapshotReaderSideEffects(t, e, id)
	args["cursor"] = first.Next
	args["selection"] = b.Seq
	if !e.call("read_translation", args).IsError {
		t.Fatal("cursor allowed a different selection")
	}
	args["selection"] = a.Seq
	combined := first.Text.Content
	for more := 0; more < 4; more++ {
		out := call()
		if out.Status != "historical" || out.Text == nil || !utf8.ValidString(out.Text.Content) {
			t.Fatal("lost pinned selection")
		}
		combined += out.Text.Content
		if out.Next == "" {
			break
		}
		args["cursor"] = out.Next
	}
	web, err := e.svc.ReadChapterForReader(e.ctx, id, "local", "novel", rev, 1, 50, "ru", a.Seq)
	if err != nil || combined != text || combined != web.Text {
		t.Fatal("web and MCP chapter differ", err)
	}
	delete(args, "cursor")
	args["selection"] = b.Seq
	if now := call(); now.Text == nil || now.Text.Content != "new" || now.Status != "selected" {
		t.Fatal(now.Status)
	}
	args["chapter_key"] = "wrong"
	if !e.call("read_translation", args).IsError {
		t.Fatal("wrong key")
	}
	var status bookStatusView
	inventoryDecode(t, e.call(ToolGetBookStatus, map[string]any{"edition_id": id}), &status)
	if status.PublishedTranslation == nil || status.PublishedTranslation.VersionID != b.VersionID {
		t.Fatal("current selection not reflected in book status")
	}
	if after := snapshotReaderSideEffects(t, e, id); after != before {
		t.Fatal("read changed edition, progress or journal")
	}
	updated, err := e.svc.PublishLibraryRevision(e.ctx, app.PublishRevisionRequest{Provider: "local", SourceID: "novel", Language: "ja", Title: "Original", ExpectedCurrentRevision: &rev, Chapters: []app.PublishChapter{{Number: 1, Text: "changed"}}})
	if err != nil {
		t.Fatal(err)
	}
	args["chapter_key"] = missing.ChapterKey
	args["revision"] = updated.RevisionID
	if stale := call(); stale.Status != "stale" || stale.Text != nil {
		t.Fatal("original mismatch leaked translation")
	}
	args["action"] = "versions"
	delete(args, "language")
	delete(args, "selection")
	if options := call(); options.Status != "stale" || options.Text != nil {
		t.Fatal("stale publication was advertised as available")
	}
}
