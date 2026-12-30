package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestBookExportPlan(t *testing.T) {
	svc, db, _, root := newLibraryService(t)
	defer db.Close()
	ctx := t.Context()
	_, id := librarySeedEntry(t, svc, "private-title")
	src, err := svc.BindLibrarySource(ctx, BindSourceRequest{Provider: "narou", SourceID: "n0168a", EditionID: id, Language: "ja_JP", Title: "物語"})
	if err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{Provider: "narou", SourceID: "n0168a", Language: "ja_JP", Title: "物語", Chapters: []PublishChapter{
		{Number: 1, Filename: library.CanonicalFileName(1), Text: "first"},
		{Number: 3, Filename: library.CanonicalFileName(3), Text: "last"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	st, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	rev := published.RevisionID
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	in := BookSelection{Provider: "narou", SourceID: "n0168a", Revision: rev, Format: "txt"}
	const caller = "fixture"
	now := time.Now()
	svc.now = func() time.Time { return now }
	preview := func(sel BookSelection) BookPlan {
		t.Helper()
		plan, err := svc.PreviewBookExport(ctx, caller, id, sel)
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	denied := func(req BookExportRequest, code ErrorCode) {
		t.Helper()
		file, err := svc.ExportBook(ctx, caller, id, req)
		var e *AppError
		if len(file.Data) > 0 || !errors.As(err, &e) || e.Code != code {
			t.Fatal("expected no bytes", code, err)
		}
	}
	if preview(in).Language != "und" {
		t.Fatal("malformed source language")
	}
	for _, bounds := range [][2]int{{-1, 1}, {1, 3}, {2, 1}} {
		invalid := in
		invalid.First, invalid.Last = bounds[0], bounds[1]
		if _, err := svc.PreviewBookExport(ctx, caller, id, invalid); err == nil {
			t.Fatal(bounds)
		}
	}
	req := BookExportRequest{Selection: in, AuthorizeExport: true, Token: preview(in).Token}
	if err := svc.ValidateBookExport(ctx, caller, id, req); err != nil {
		t.Fatal(err)
	}
	now = now.Add(5 * time.Minute)
	if err := svc.ValidateBookExport(ctx, caller, id, req); err == nil {
		t.Fatal("expired continuation")
	}
	denied(req, ErrForbidden)
	req.Token = preview(in).Token
	order.Entries[0], order.Entries[1] = order.Entries[1], order.Entries[0]
	if _, err = st.ConfirmChapterOrder(ctx, order); err != nil {
		t.Fatal(err)
	}
	denied(req, ErrRevisionConflict)
	req.Token = preview(in).Token
	file, err := svc.ExportBook(ctx, caller, id, req)
	if err != nil {
		t.Fatal(err)
	}
	txt := string(file.Data)
	if strings.Index(txt, "last") < 0 || strings.Index(txt, "first") < strings.Index(txt, "last") || strings.Contains(txt, "private-title") {
		t.Fatal("order or metadata")
	}
	subset := in
	subset.Keys = []string{order.Entries[1].Key}
	if parts := preview(subset).Chapters; len(parts) != 1 || parts[0].Number != 1 {
		t.Fatal(parts)
	}
	subset.Keys = []string{"unknown"}
	if _, err := svc.PreviewBookExport(ctx, caller, id, subset); err == nil {
		t.Fatal("unknown key")
	}
	v, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: "private-run"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.PutTranslationChapter(ctx, v.ID, 1, []byte("Русский текст"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.PutTranslationChapter(ctx, v.ID, 3, []byte("private-draft"), ""); err != nil {
		t.Fatal(err)
	}
	in.VersionID, in.Language = v.ID, "ru"
	if _, err := svc.PreviewBookExport(ctx, caller, id, in); err == nil {
		t.Fatal("unpublished version")
	}
	_, err = st.SelectChapter(ctx, library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: order.Entries[1].Key, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256})
	if err != nil {
		t.Fatal(err)
	}
	plan := preview(in)
	if len(plan.Chapters) != 1 || plan.Chapters[0].Number != 1 || len(plan.Omitted) != 1 || plan.Omitted[0].Number != 3 {
		t.Fatal("missing chapter must be explicit")
	}
	other, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: "another"})
	if err != nil {
		t.Fatal(err)
	}
	alt, err := st.PutTranslationChapter(ctx, other.ID, 1, []byte("другой"), "")
	if err != nil {
		t.Fatal(err)
	}
	seq := plan.Chapters[0].Selection
	for n := 0; n < 12; n++ {
		choice := library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: order.Entries[1].Key, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256, PreviousSeq: seq}
		if n%2 == 0 {
			choice.VersionID, choice.BlobSHA256 = other.ID, alt.BlobSHA256
		}
		selected, err := st.SelectChapter(ctx, choice)
		if err != nil {
			t.Fatal(err)
		}
		seq = selected.Seq
	}
	denied(BookExportRequest{Selection: in, Token: plan.Token, AuthorizeExport: true, AcceptOmissions: true}, ErrRevisionConflict)
	mismatch := in
	mismatch.Language = "fr"
	if _, err := svc.PreviewBookExport(ctx, caller, id, mismatch); err == nil {
		t.Fatal("wrong translation language")
	}
	narrow := in
	narrow.First, narrow.Last = 2, 2
	if q := preview(narrow); q.Total != 2 || len(q.Chapters) != 1 || q.Chapters[0].Selection != seq || len(q.Omitted) != 0 || q.Language != "ru" {
		t.Fatal("narrow selection")
	}
	plan = preview(in)
	req.Token, req.Selection = plan.Token, in
	denied(req, ErrNotReady)
	req.AcceptOmissions = true
	file, err = svc.ExportBook(ctx, caller, id, req)
	if err != nil || !strings.Contains(string(file.Data), "Русский текст") || strings.Contains(string(file.Data), "private") || strings.Contains(string(file.Data), "last") {
		t.Fatal("partial export", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if data, err := svc.ExportBook(cancelled, caller, id, req); err == nil || len(data.Data) != 0 {
		t.Fatal("cancelled export escaped")
	}
	if err = os.WriteFile(filepath.Join(root, "blobs", c.BlobSHA256[:2], c.BlobSHA256), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	denied(req, ErrStorageError)
}

func TestBookExportSize(t *testing.T) {
	for _, format := range []string{"epub", "txt"} {
		plan := BookPlan{Chapters: []library.ExportEntry{{Label: "1"}}}
		if f, err := renderBook(t.Context(), plan, []string{strings.Repeat("a", MaxBookBytes)}, format, "fixture"); err == nil || len(f.Data) > 0 {
			t.Fatal(format)
		}
	}
}
