package store

import (
	"errors"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"testing"
)

func undoCatalog(t *testing.T, db *Database, key string) UndoReceipt {
	t.Helper()
	target := lastUndo(t, db)
	result, err := db.ApplyUndo(t.Context(), libraryNow(), target, undoJournal(key))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestUndoCatalogArchive(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Archive")
	e, w := mustEdition(t, db, now, w, domain.KindManga, "Child")
	if _, err := db.PreviewUndo(t.Context(), getHigh(t, db)); !errors.Is(err, ErrUndoUnsupported) {
		t.Fatal(err)
	}
	w = mustAttachWorkTag(t, db, now, w, w.Revision, "test")
	mustAddWorkNote(t, db, now, w, "retained")
	if _, err := db.SetWorkArchived(t.Context(), now, w.ID, w.Revision, true, nil); err != nil {
		t.Fatal(err)
	}
	undoCatalog(t, db, "archive")
	w, err := db.GetWork(t.Context(), w.ID)
	if err != nil || w.ArchivedAt != nil || len(w.Tags) != 1 {
		t.Fatal(w, err)
	}
	if n, err := db.ListWorkNotes(t.Context(), w.ID); err != nil || len(n) != 1 {
		t.Fatal(err)
	}
	if ed, err := db.GetEdition(t.Context(), e.ID); err != nil || ed.WorkID != w.ID {
		t.Fatal(err)
	}
	isolated := mustWork(t, db, now, "Isolated")
	archive := undoCatalog(t, db, "creation")
	archiveDetail, err := db.TimelineDetail(t.Context(), archive.Seq)
	if err != nil || len(archiveDetail.Titles) != 0 {
		t.Fatal("archive reported title edits", archiveDetail.Titles, err)
	}
	got, err := db.GetWork(t.Context(), isolated.ID)
	if err != nil || got.ArchivedAt == nil || len(got.Titles) != 1 {
		t.Fatal(err, got)
	}
	unsafe := mustWork(t, db, now, "Used")
	stale := lastUndo(t, db)
	mustAddWorkNote(t, db, now, unsafe, "added after preview")
	if _, err := db.ApplyUndo(t.Context(), now, stale, undoJournal("unsafe")); err == nil {
		t.Fatal("archived used work")
	}
	t.Log("work restored with edition, tag and note, isolated creation archived, later note blocked archive")
}

func TestUndoCatalogTitles(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	ctx := t.Context()
	w := mustWork(t, db, now, "Original")
	add := func(text string) TitleInput {
		return TitleInput{Text: text, Kind: domain.TitleOriginal, Provenance: "manual"}
	}
	w, err := db.ApplyWorkTitles(ctx, now, w.ID, w.Revision, TitleMutation{Add: []TitleInput{add("Second"), add("Alias")}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	original, second, alias := w.Titles[0].ID, w.Titles[1].ID, w.Titles[2].ID
	w, err = db.SetPreferredWorkTitle(ctx, now, w.ID, w.Revision, second)
	if err != nil {
		t.Fatal(err)
	}
	target := lastUndo(t, db)
	plan, err := db.PreviewUndo(ctx, target.Seq)
	if err != nil || len(plan.Titles) != 2 || plan.Titles[0].Target != "work" || plan.Current.Value != "Second" || plan.Restore.Value != "Original" {
		t.Fatal(plan, err)
	}
	if _, err = db.DB().Exec("CREATE TRIGGER stop_detail BEFORE INSERT ON catalog_changes BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ApplyUndo(ctx, now, target, undoJournal("title")); err == nil || getHigh(t, db) != target.Seq {
		t.Fatal(err)
	}
	if _, err = db.DB().Exec("DROP TRIGGER stop_detail"); err != nil {
		t.Fatal(err)
	}
	result := undoCatalog(t, db, "title")
	detail, err := db.TimelineDetail(ctx, result.Seq)
	if err != nil || len(detail.Titles) != 2 {
		t.Fatal(detail, err)
	}
	w, err = db.GetWork(ctx, w.ID)
	if err != nil || !w.Titles[0].Preferred || w.Titles[2].ID != alias {
		t.Fatal(w, err)
	}
	w, err = db.ApplyWorkTitles(ctx, now, w.ID, w.Revision, TitleMutation{Retire: []string{original}, Preferred: &second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	undoCatalog(t, db, "retire")
	w, err = db.GetWork(ctx, w.ID)
	if err != nil || len(w.Titles) != 3 {
		t.Fatal(w, err)
	}
	var ok bool
	for _, title := range w.Titles {
		if title.Preferred && title.Text == "Original" {
			ok = true
		}
	}
	if !ok {
		t.Fatal(w)
	}
	w, err = db.SetPreferredWorkTitle(ctx, now, w.ID, w.Revision, alias)
	if err != nil {
		t.Fatal(err)
	}
	old := lastUndo(t, db)
	if _, err = db.SetPreferredWorkTitle(ctx, now, w.ID, w.Revision, second); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ApplyUndo(ctx, now, old, undoJournal("late")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	t.Log("two title deltas, alias survived, retirement restored and later preference blocked stale preview")
}

func TestUndoCatalogConflict(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	ctx := t.Context()
	w := mustWork(t, db, now, "Duplicates")
	e, w := mustEdition(t, db, now, w, domain.KindManga, "Russian", "English")
	if _, err := db.RetireEditionTitle(ctx, now, e.ID, e.Revision, e.Titles[1].ID); err != nil {
		t.Fatal(err)
	}
	old := lastUndo(t, db)
	mustWork(t, db, now, " English ")
	if _, err := db.ApplyUndo(ctx, now, old, undoJournal("dup")); err == nil {
		t.Fatal("duplicate restored")
	}
	if _, err := db.SetWorkArchived(ctx, now, w.ID, w.Revision, true, nil); err != nil {
		t.Fatal(err)
	}
	old = lastUndo(t, db)
	e, err := db.GetEdition(ctx, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	mustAddReference(t, db, now, e, urlRef("https://example.org/book"))
	if _, err = db.ApplyUndo(ctx, now, old, undoJournal("reference")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	if w, err = db.GetWork(ctx, w.ID); err != nil || w.ArchivedAt == nil {
		t.Fatal(w, err)
	}
	t.Log("new duplicate and child reference blocked confirmation, work remains archived")
}

func TestUndoCatalogMeta(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	e := undoFixture(t, db)
	if _, err := db.UpdateEditionMeta(t.Context(), now, e.ID, e.Revision, kindPtr(domain.KindOther), strPtr("ja"), strPtr("Special"), nil); err != nil {
		t.Fatal(err)
	}
	e = checkUndo(t, db, "meta")
	if e.Kind != domain.KindManga || e.Language != nil || e.OtherLabel != nil {
		t.Fatal(e)
	}
	if _, err := db.SetEditionArchived(t.Context(), now, e.ID, e.Revision, true, nil); err != nil {
		t.Fatal(err)
	}
	if e = checkUndo(t, db, "edition"); e.ArchivedAt != nil {
		t.Fatal(e)
	}
}

func TestUndoCatalogPartial(t *testing.T) {
	for _, restore := range []bool{false, true} {
		db := openMigrated(t, t.TempDir())
		defer db.Close()
		ctx, now := t.Context(), libraryNow()
		w := mustWork(t, db, now, "Current")
		var m TitleMutation
		for _, alias := range []string{"A", "B"} {
			m.Add = append(m.Add, TitleInput{Text: alias, Kind: domain.TitleAlias, Provenance: "manual"})
		}
		w, err := db.ApplyWorkTitles(ctx, now, w.ID, w.Revision, m, nil)
		if err != nil {
			t.Fatal(err)
		}
		when := "UPDATE OF retired_at ON work_titles WHEN OLD.text='B'"
		if restore {
			w, err = db.ApplyWorkTitles(ctx, now, w.ID, w.Revision, TitleMutation{Retire: []string{w.Titles[1].ID, w.Titles[2].ID}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			when = "INSERT ON work_titles WHEN NEW.text='B'"
		}
		target := lastUndo(t, db)
		if _, err = db.DB().Exec("CREATE TRIGGER skip_one BEFORE " + when + " BEGIN SELECT RAISE(IGNORE); END"); err != nil {
			t.Fatal(err)
		}
		if _, err = db.ApplyUndo(ctx, now, target, undoJournal("partial")); !errors.Is(err, ErrUndoStale) {
			t.Fatal(err)
		}
		after, err := db.GetWork(ctx, w.ID)
		if err != nil || len(after.Titles) != len(w.Titles) || after.Revision != w.Revision || getHigh(t, db) != target.Seq {
			t.Fatal(after, err)
		}
		if j, err := db.LookupJournal(ctx, "partial"); err != nil || j != nil {
			t.Fatal(j, err)
		}
		t.Log("unchanged aliases", len(after.Titles)-1, "revision", after.Revision, "no receipt")
	}
}

func TestUndoCatalogInherited(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now, ctx := libraryNow(), t.Context()
	w := mustWork(t, db, now, "First")
	w = mustWorkAddTitle(t, db, w, "Second")
	e, w := mustEdition(t, db, now, w, domain.KindManga)
	e, err := db.AddEditionTitle(ctx, now, e.ID, e.Revision, TitleInput{Text: "Override", Kind: domain.TitleOriginal, Provenance: "manual"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := db.PreviewUndo(ctx, getHigh(t, db))
	if err != nil || p.Current.Value != "Override" || p.Restore.Kind != "work" || p.Restore.Value != "First" || p.Target.ParentRevision != w.Revision {
		t.Fatal(p, err)
	}
	if _, err = db.SetPreferredWorkTitle(ctx, now, w.ID, w.Revision, w.Titles[1].ID); err != nil {
		t.Fatal(err)
	}
	high := getHigh(t, db)
	if _, err = db.ApplyUndo(ctx, now, p.Target, undoJournal("inherit")); !errors.Is(err, ErrUndoStale) || getHigh(t, db) != high {
		t.Fatal(err)
	}
	fresh, err := db.PreviewUndo(ctx, p.Target.Seq)
	if err != nil || fresh.Restore.Value != "Second" {
		t.Fatal(err, fresh)
	}
	if _, err = db.ApplyUndo(ctx, now, fresh.Target, undoJournal("inherit")); err != nil {
		t.Fatal(err)
	}
	if e, err = db.GetEdition(ctx, e.ID); err != nil || len(e.Titles) != 0 {
		t.Fatal(e, err)
	}
	t.Log("Override to First blocked after rename, fresh confirmation inherits Second")
}
