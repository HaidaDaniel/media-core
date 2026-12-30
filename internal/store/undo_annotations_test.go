package store

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestUndoTags(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Tags")
	e, w := mustEdition(t, db, now, w, domain.KindManga)
	other, w := mustEdition(t, db, now, w, domain.KindAnime)
	other = mustAttachEditionTag(t, db, now, other, 0, "reading")
	w = mustAttachWorkTag(t, db, now, w, w.Revision, " Reading ")
	target := lastUndo(t, db)
	if _, err := db.ApplyUndo(t.Context(), now, target, undoJournal("work")); err != nil {
		t.Fatal(err)
	}
	fresh, err := db.GetWork(t.Context(), w.ID)
	if err != nil || len(fresh.Tags) != 0 {
		t.Fatal(err, fresh.Tags)
	}
	e = mustAttachEditionTag(t, db, now, e, 0, " READING ")
	first := lastUndo(t, db)
	e = mustDetachEditionTag(t, db, now, e, 1, "reading")
	detached := lastUndo(t, db)
	e = checkUndo(t, db, "detached")
	if len(e.Tags) != 1 || e.Tags[0] != "reading" {
		t.Fatal(e.Tags)
	}
	if _, err := db.ApplyUndo(t.Context(), now, first, undoJournal("stale")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	if _, err := db.PreviewUndo(t.Context(), detached.Seq); !errors.Is(err, ErrUndoReversed) {
		t.Fatal(err)
	}
	e = mustDetachEditionTag(t, db, now, e, e.Revision, "reading")
	second := lastUndo(t, db)
	e = mustAttachEditionTag(t, db, now, e, e.Revision, "reading")
	if _, err := db.ApplyUndo(t.Context(), now, second, undoJournal("stale2")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	e = checkUndo(t, db, "remove")
	other, err = db.GetEdition(t.Context(), other.ID)
	if err != nil || len(e.Tags) != 0 || len(other.Tags) != 1 {
		t.Fatal(err, e.Tags, other.Tags)
	}
	t.Log("stale detach rejected after reattach, work and first edition clear, second tagged")
}

func TestUndoRating(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	e := undoFixture(t, db)
	e = mustSetRating(t, db, now, e, RatingInput{Value: mustInt(8), Comment: strPtr("private")})
	e = mustSetRating(t, db, now, e, RatingInput{})
	p, err := db.PreviewUndo(t.Context(), getHigh(t, db))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(p)
	if !p.CommentChanged || strings.Contains(string(b), "private") || p.Current.Value != "cleared" || p.Restore.Value != "8" {
		t.Fatal(string(b))
	}
	receipt, err := db.ApplyUndo(t.Context(), now, p.Target, undoJournal("rating"))
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	again, err := db.ApplyUndo(t.Context(), now, p.Target, undoJournal("rating"))
	if err != nil || again != receipt {
		t.Fatal(again, err)
	}
	e, err = db.GetEdition(t.Context(), e.ID)
	if err != nil || e.Revision != 3 || *e.Rating.Value != 8 || *e.Rating.Comment != "private" {
		t.Fatal(err, e.Rating)
	}
	e = mustSetRating(t, db, now, e, RatingInput{})
	e = mustSetRating(t, db, now, e, RatingInput{Value: mustInt(5)})
	e = checkUndo(t, db, "clear")
	if e.Rating == nil || e.Rating.Value != nil {
		t.Fatal(e.Rating)
	}
	t.Log("reopened with rating 8, comment preserved, same receipt, then 5 undone to explicit clear")
}

func TestUndoNote(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	e := undoFixture(t, db)
	ctx := t.Context()
	a := NoteActor{Principal: "local"}
	if _, err := db.AddWorkNote(ctx, now, e.WorkID, NoteInput{Text: "private", Spoiler: true, Location: strPtr("chapter"), Quote: strPtr("excerpt")}, a, nil); err != nil {
		t.Fatal(err)
	}
	notes, err := db.ListWorkNotes(ctx, e.WorkID)
	if err != nil || len(notes) != 1 {
		t.Fatal(err)
	}
	id := notes[0].ID
	edit := func(n int64, body string) {
		if _, err := db.ReviseNote(ctx, now, id, n, NoteInput{Text: body}, a, nil); err != nil {
			t.Fatal(err)
		}
	}
	edit(1, "changed")
	target := lastUndo(t, db)
	if _, err := db.ApplyUndo(ctx, now, target, undoJournal("restore")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RetractNote(ctx, now, id, 3, nil, a, nil); err != nil {
		t.Fatal(err)
	}
	p, err := db.PreviewUndo(ctx, getHigh(t, db))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(p)
	if strings.Contains(string(b), "private") || strings.Contains(string(b), "excerpt") {
		t.Fatal("leak")
	}
	if _, err := db.ApplyUndo(ctx, now, p.Target, undoJournal("unretract")); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	notes, err = db.ListWorkNotes(ctx, e.WorkID)
	if err != nil || len(notes) != 1 || notes[0].Revision != 5 || notes[0].Text != "private" || !notes[0].Spoiler || *notes[0].Location != "chapter" || *notes[0].Quote != "excerpt" {
		t.Fatal(err, notes)
	}
	edit(5, "another")
	stale := lastUndo(t, db)
	edit(6, "another")
	if _, err := db.ApplyUndo(ctx, now, stale, undoJournal("stale")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	mustAddEditionNote(t, db, now, e, "private")
	checkUndo(t, db, "hide")
	if n, err := db.ListEditionNotes(ctx, e.ID); err != nil || len(n) != 0 {
		t.Fatal(n, err)
	}
	var count int
	if err = db.DB().QueryRow("SELECT count(*) FROM note_revisions").Scan(&count); err != nil || count != 9 {
		t.Fatal(count, err)
	}
	t.Log("reopened at revision 5 with all fields restored, same-text later revision blocked undo, nine revisions retained")
}

func TestUndoTagUnicode(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	e := undoFixture(t, db)
	now := libraryNow()
	const raw = "ß\u0301"
	name, _ := NormalizeTagName(raw)
	other, _ := NormalizeTagName(name)
	if name == other {
		t.Fatal("fixture needs two distinct keys")
	}
	e = mustAttachEditionTag(t, db, now, e, e.Revision, name)
	e = mustAttachEditionTag(t, db, now, e, e.Revision, raw)
	p, err := db.PreviewUndo(t.Context(), getHigh(t, db))
	if err != nil || p.Current.Value != name {
		t.Fatal(p, err)
	}
	e = checkUndo(t, db, "unicode-detach")
	if len(e.Tags) != 1 || e.Tags[0] != other {
		t.Fatal(e.Tags)
	}
	e = mustAttachEditionTag(t, db, now, e, e.Revision, raw)
	e = mustDetachEditionTag(t, db, now, e, e.Revision, raw)
	e = checkUndo(t, db, "unicode-restore")
	if len(e.Tags) != 2 || !((e.Tags[0] == name && e.Tags[1] == other) || (e.Tags[0] == other && e.Tags[1] == name)) {
		t.Fatal(e.Tags)
	}
	t.Logf("recovered %q and preserved %q", name, other)
}
