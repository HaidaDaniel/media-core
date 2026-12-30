package app

import (
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestUndoReplay(t *testing.T) {
	s := newTestService(t)
	w := mustCreateWork(t, s, "Undo")
	e := addEdition(t, s, w.ID, domain.KindManga, "Manga")
	for _, pos := range []string{"42", "142"} {
		e.Revision = mustRecordProgressView(t, s, RecordProgressRequest{MutationBase: mustBase(t, "set-"+pos, e.Revision), EditionID: e.ID, Unit: domain.UnitChapter, Position: pos}).Revision
	}
	ctx := domain.Command(t.Context(), domain.Web)
	n, _, err := s.db.TimelineBoundary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewUndo(ctx, n)
	if err != nil || p.Current.Value != "142" || p.Restore.Value != "42" || p.Unit != domain.UnitChapter {
		t.Fatal(p, err)
	}
	r := UndoRequest{MutationBase: mustBase(t, "undo", e.Revision), Target: p.Target}
	if _, err = s.ApplyUndo(ctx, r); appError(t, err).Code != ErrInvalidArgument {
		t.Fatal(err)
	}
	r.Confirm = true
	first, err := s.ApplyUndo(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	mustRecordProgressView(t, s, RecordProgressRequest{MutationBase: mustBase(t, "later", first.Revision), EditionID: e.ID, Unit: domain.UnitChapter, Position: "43"})
	again, err := s.ApplyUndo(domain.Command(t.Context(), domain.MCPHTTP), r)
	if err != nil || again != first {
		t.Fatal(again, err)
	}
	r.Target.Seq--
	if _, err = s.ApplyUndo(ctx, r); appError(t, err).Details["reason"] != "request_conflict" {
		t.Fatal(err)
	}
	if _, err = s.PreviewUndo(ctx, n); appError(t, err).Details["reason"] != "already_reversed" {
		t.Fatal(err)
	}
}

func TestUndoCatalogManual(t *testing.T) {
	s := newTestService(t)
	w := mustCreateWork(t, s, "Scope")
	addEdition(t, s, w.ID, domain.KindManga, "Edition")
	n, _, err := s.db.TimelineBoundary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.PreviewUndo(t.Context(), n); appError(t, err).Details["reason"] != "edition_kept" {
		t.Fatal(err)
	}
	a := mustCreateWork(t, s, "Duplicated")
	n, _, err = s.db.TimelineBoundary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewUndo(t.Context(), n)
	if err != nil || !p.Restore.Archived {
		t.Fatal(p, err)
	}
	r := UndoRequest{MutationBase: mustBase(t, "archive", a.Revision), Target: p.Target}
	if _, err = s.ApplyUndo(t.Context(), r); appError(t, err).Code != ErrInvalidArgument {
		t.Fatal(err)
	}
	mustCreateWork(t, s, "DUPLICATED")
	r.Confirm = true
	if _, err = s.ApplyUndo(t.Context(), r); appError(t, err).Details["reason"] != "duplicate_title" {
		t.Fatal(err)
	}
}
