package app

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func editCtx(t *testing.T) context.Context { return domain.Command(t.Context(), domain.Web) }

func editFixture(t *testing.T) (*Service, store.EditIntent) {
	s := newTestService(t)
	w := mustCreateWork(t, s, "Group")
	e := addEdition(t, s, w.ID, domain.KindManga, "Manga")
	rev := mustRecordProgressView(t, s, RecordProgressRequest{MutationBase: mustBase(t, "initial", e.Revision), EditionID: e.ID, Unit: domain.UnitChapter, Position: "42"}).Revision
	v := 8
	return s, store.EditIntent{Edits: []store.PersonalEdit{{EditionID: e.ID, BaseRevision: &rev, Operation: store.ProgressRecorded, Unit: domain.UnitChapter, Position: "142"}, {EditionID: e.ID, BaseRevision: &rev, Operation: store.RatingSet, Rating: &v}}}
}

func previewEdit(t *testing.T, s *Service, in store.EditIntent, key string) (EditPreview, ConfirmEditRequest) {
	t.Helper()
	p, err := s.PreviewEdits(editCtx(t), in)
	if err != nil || p.Token == "" {
		t.Fatal(p, err)
	}
	return p, ConfirmEditRequest{RequestID: key, Confirm: true, Token: p.Token, Intent: in}
}

func confirmEdit(t *testing.T, s *Service, r ConfirmEditRequest) store.EditReceipt {
	t.Helper()
	got, err := s.ConfirmEdits(editCtx(t), r)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func assertEdition(t *testing.T, s *Service, id, pos string, rating int, rev int64) {
	t.Helper()
	e, err := s.db.GetEdition(t.Context(), id)
	if err != nil || len(e.Progress) != 1 || *e.Progress[0].Position != pos || e.Revision != rev {
		t.Fatal(e, err)
	}
	got := 0
	if e.Rating != nil && e.Rating.Value != nil {
		got = *e.Rating.Value
	}
	if got != rating {
		t.Fatal(got)
	}
}

func TestEditGroupRoundTrip(t *testing.T) {
	for _, repeat := range []bool{false, true} {
		s, in := editFixture(t)
		id, rev := in.Edits[0].EditionID, *in.Edits[0].BaseRevision
		if repeat {
			a, b := in.Edits[0], in.Edits[1]
			a.Position = "199"
			n := 9
			b.Rating = &n
			in.Edits = append(in.Edits, b, a)
		}
		p, apply := previewEdit(t, s, in, "batch")
		if p.Members[0].Current.Value != "42" || p.Members[0].Restore.Value != "142" {
			t.Fatal(p)
		}
		assertEdition(t, s, id, "42", 0, rev)
		first := confirmEdit(t, s, apply)
		if len(first.Members) != len(in.Edits) {
			t.Fatal(first)
		}
		back, undo := previewEdit(t, s, store.EditIntent{GroupID: first.GroupID}, "reverse")
		if len(back.Members) != len(in.Edits) || back.Members[len(in.Edits)-1].Restore.Value != "42" || back.Members[len(in.Edits)-2].Current.Value != "8" || back.Members[len(in.Edits)-2].Restore.Value != "cleared" {
			t.Fatal(back)
		}
		if repeat {
			assertEdition(t, s, id, "199", 9, rev+4)
		} else {
			assertEdition(t, s, id, "142", 8, rev+2)
		}
		r := confirmEdit(t, s, undo)
		if r.GroupID == first.GroupID || len(r.Members) != len(first.Members) {
			t.Fatal(r)
		}
		for i, m := range r.Members {
			if m.Reverses != first.Members[len(first.Members)-1-i].Seq {
				t.Fatal(r)
			}
		}
		dir := filepath.Dir(s.db.Path())
		if err := s.db.Close(); err != nil {
			t.Fatal(err)
		}
		db, err := store.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		s = NewService(db)
		s.now = func() time.Time { return time.Now().Add(time.Hour) }
		if !reflect.DeepEqual(confirmEdit(t, s, apply), first) || !reflect.DeepEqual(confirmEdit(t, s, undo), r) {
			t.Fatal("receipt changed after restart")
		}
		if _, err = s.PreviewEdits(editCtx(t), undo.Intent); appError(t, err).Details["reason"] != "already_reversed" {
			t.Fatal(err)
		}
		assertEdition(t, s, id, "42", 0, rev+int64(2*len(in.Edits)))
		t.Logf("%d edits restored chapter 42, no score, same receipts after restart", len(r.Members))
		db.Close()
	}
}

func TestEditGroupConflict(t *testing.T) {
	s, in := editFixture(t)
	id, rev := in.Edits[0].EditionID, *in.Edits[0].BaseRevision
	_, apply := previewEdit(t, s, in, "apply")
	r := confirmEdit(t, s, apply)
	_, undo := previewEdit(t, s, store.EditIntent{GroupID: r.GroupID}, "undo")
	mustRecordProgressView(t, s, RecordProgressRequest{MutationBase: mustBase(t, "racing", rev+2), EditionID: id, Unit: domain.UnitChapter, Position: "143"})
	if _, err := s.ConfirmEdits(editCtx(t), undo); appError(t, err).Details["reason"] != "stale" {
		t.Fatal(err)
	}
	assertEdition(t, s, id, "143", 8, rev+3)
	t.Log("143 and rating 8 retained")
}

func TestEditGroupSecondMemberFailure(t *testing.T) {
	s, in := editFixture(t)
	id, rev := in.Edits[0].EditionID, *in.Edits[0].BaseRevision
	_, apply := previewEdit(t, s, in, "apply")
	r := confirmEdit(t, s, apply)
	_, undo := previewEdit(t, s, store.EditIntent{GroupID: r.GroupID}, "undo")
	if _, err := s.db.DB().Exec("CREATE TRIGGER reject_second BEFORE INSERT ON change_log WHEN NEW.part=2 BEGIN SELECT RAISE(ABORT,'fail'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmEdits(editCtx(t), undo); err == nil {
		t.Fatal("partial success")
	}
	assertEdition(t, s, id, "142", 8, rev+2)
	if j, err := s.db.LookupJournal(t.Context(), "undo"); err != nil || j != nil {
		t.Fatal(j, err)
	}
	if _, err := s.db.DB().Exec("DROP TRIGGER reject_second"); err != nil {
		t.Fatal(err)
	}
	confirmEdit(t, s, undo)
	assertEdition(t, s, id, "42", 0, rev+4)
}

func TestEditConfirmation(t *testing.T) {
	s, in := editFixture(t)
	id, rev := in.Edits[0].EditionID, *in.Edits[0].BaseRevision
	_, apply := previewEdit(t, s, in, "apply")
	bad := apply
	bad.Confirm = false
	if _, err := s.ConfirmEdits(editCtx(t), bad); appError(t, err).Code != ErrInvalidArgument {
		t.Fatal(err)
	}
	if _, err := s.ConfirmEdits(domain.Command(t.Context(), domain.CLI), apply); appError(t, err).Code != ErrConflict {
		t.Fatal(err)
	}
	bad = apply
	bad.Intent.Edits = []store.PersonalEdit{in.Edits[1], in.Edits[0]}
	if _, err := s.ConfirmEdits(editCtx(t), bad); appError(t, err).Code != ErrConflict {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Now().Add(6 * time.Minute) }
	if _, err := s.ConfirmEdits(editCtx(t), apply); appError(t, err).Details["reason"] != "expired" {
		t.Fatal(err)
	}
	assertEdition(t, s, id, "42", 0, rev)
	_, apply = previewEdit(t, s, in, "apply")
	r := confirmEdit(t, s, apply)
	if _, err := s.ConfirmEdits(editCtx(t), bad); appError(t, err).Details["reason"] != "request_conflict" {
		t.Fatal(err)
	}
	_, one := previewEdit(t, s, store.EditIntent{Seq: r.Members[1].Seq}, "single")
	if got := confirmEdit(t, s, one); got.Members[0].Reverses != r.Members[1].Seq {
		t.Fatal(got)
	}
	assertEdition(t, s, id, "142", 0, rev+3)
}
