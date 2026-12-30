package store

import (
	"errors"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestSingleUndoCannotGuessBatch(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := domain.Command(t.Context(), domain.Web)
	e := undoFixture(t, db)
	e, err := db.RecordProgress(ctx, libraryNow(), e.ID, e.Revision, ProgressInput{Unit: domain.UnitChapter, Position: "142"}, ProgressActor{Principal: "test"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	first := lastUndo(t, db)
	v := 8
	if _, err = db.SetRating(ctx, libraryNow(), e.ID, e.Revision, RatingInput{Value: &v}, RatingActor{Principal: "test"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = db.PreviewUndo(ctx, first.Seq); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	t.Log("chapter 142 then rating 8: single progress preview is stale")
}

func TestMixedEditGroup(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	e := undoFixture(t, db)
	ctx := domain.Command(t.Context(), domain.MCPHTTP)
	e, err := db.RecordProgress(ctx, libraryNow(), e.ID, e.Revision, ProgressInput{Unit: domain.UnitChapter, Position: "142"}, ProgressActor{Principal: "test"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	seq := lastUndo(t, db).Seq
	tx, err := db.beginImmediate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = AppendChange(ctx, tx, libraryNow(), Change{Operation: WatchChanged, WorkID: e.WorkID, EditionID: e.ID, Uncertain: true}); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	in := EditIntent{GroupID: domain.ChangeFrom(ctx).GroupID}
	ctx = domain.Command(t.Context(), domain.Web)
	p, err := db.PreviewEdits(ctx, libraryNow(), in)
	if err != nil || len(p.Independent) != 1 || p.Independent[0] != seq || len(p.Blocked) != 1 || p.Blocked[0].Reason != "uncertain" {
		t.Fatal(p, err)
	}
	t.Log("uncertain Watcher member blocked group, progress offered separately")
	j := JournalInput{Operation: in.Operation(), RequestID: "mixed", RequestHash: "test", Actor: domain.ChangeFrom(ctx).Actor}
	if _, err = db.ConfirmEdits(ctx, libraryNow(), in, j, func(EditPlan) error { return nil }); !errors.Is(err, ErrUndoUnsupported) {
		t.Fatal(err)
	}
	if target := lastUndoForSequence(t, db, seq); target.Revision != e.Revision {
		t.Fatal(target)
	}
}

func lastUndoForSequence(t *testing.T, db *Database, seq int64) UndoTarget {
	t.Helper()
	p, err := db.PreviewUndo(t.Context(), seq)
	if err != nil {
		t.Fatal(err)
	}
	return p.Target
}
