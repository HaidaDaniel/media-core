package store

import (
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestAnnotationChanges(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	w := mustWork(t, db, now, "Personal")
	e, w := mustEdition(t, db, now, w, domain.KindManga)
	other := mustWork(t, db, now, "Other")
	w = mustAttachWorkTag(t, db, now, w, w.Revision, "Reading")
	w = mustAttachWorkTag(t, db, now, w, w.Revision, " READING ")
	e = mustAttachEditionTag(t, db, now, e, e.Revision, "reading")
	w = mustDetachWorkTag(t, db, now, w, w.Revision, "reading")
	w = mustDetachWorkTag(t, db, now, w, w.Revision, "Reading")
	mustDetachWorkTag(t, db, now, w, w.Revision, "never-created")
	v := 8
	e = mustSetRating(t, db, now, e, RatingInput{Value: &v})
	e = mustSetRating(t, db, now, e, RatingInput{})
	e = mustSetRating(t, db, now, e, RatingInput{})
	v = 6
	e = mustSetRating(t, db, now, e, RatingInput{Value: &v, ObservedAt: now.Add(-time.Hour)})
	body := strings.Repeat("private text ", 500)
	mustAddWorkNote(t, db, now, other, body)
	mustAddEditionNote(t, db, now, e, body)
	var id string
	if err := db.DB().QueryRow("SELECT id FROM notes WHERE edition_id=?", e.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	ctx := domain.Command(t.Context(), domain.MCPHTTP)
	a := NoteActor{Principal: "claimed"}
	if _, err := db.ReviseNote(ctx, now, id, 1, NoteInput{Text: "changed"}, a, nil); err != nil {
		t.Fatal(err)
	}
	for _, rev := range []int64{2, 3} {
		if _, err := db.RetractNote(ctx, now, id, rev, nil, a, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	count := func(want int, q string, args ...any) {
		t.Helper()
		var n int
		if err := db.DB().QueryRow(q, args...).Scan(&n); err != nil || n != want {
			t.Fatalf("%s returned %d, want %d: %v", q, n, want, err)
		}
	}
	count(3, "SELECT count(*) FROM change_log WHERE operation IN ('tag_attached','tag_detached')")
	count(1, "SELECT count(*) FROM tags")
	count(1, `SELECT count(*) FROM change_log a JOIN change_log d ON d.before_id=a.after_id
 WHERE a.work_id=? AND a.edition_id IS NULL AND d.after_id IS NULL AND a.operation='tag_attached' AND d.operation='tag_detached'`, w.ID)
	count(1, "SELECT count(*) FROM change_log WHERE edition_id=? AND operation='tag_attached'", e.ID)
	count(3, "SELECT count(*) FROM change_log WHERE operation='rating_set'")
	count(1, `SELECT count(*) FROM change_log c JOIN rating_observations b ON c.before_id=b.id JOIN rating_observations r ON r.id=c.after_id
 WHERE b.value=8 AND r.value IS NULL AND c.after_id=c.record_id AND c.edition_id=?`, e.ID)
	count(1, "SELECT count(*) FROM change_log WHERE operation='rating_set' AND before_id=after_id AND after_id!=record_id")
	count(4, "SELECT count(*) FROM change_log WHERE operation LIKE 'note_%'")
	count(2, `SELECT count(*) FROM change_log c JOIN note_revisions r ON c.record_id=r.id
 WHERE c.edition_id=? AND c.work_id=? AND c.channel='mcp_http' AND r.prev_id=c.before_id AND r.id=c.after_id AND
 c.after_revision=r.revision AND c.before_revision=r.revision-1 AND r.note_id=?`, e.ID, w.ID, id)
	count(1, "SELECT count(*) FROM change_log WHERE work_id=? AND operation='note_created' AND edition_id IS NULL", other.ID)
	notes, err := db.ListWorkNotes(ctx, other.ID)
	if err != nil || len(notes) != 1 || notes[0].Text != body {
		t.Fatal("unrelated note changed", err)
	}
}
func TestAnnotationChangeRollback(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Atomic")
	if _, err := db.DB().Exec("CREATE TRIGGER fail_note BEFORE INSERT ON change_log BEGIN SELECT RAISE(ABORT,'fail'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddWorkNote(t.Context(), now, w.ID, NoteInput{Text: "not committed"}, NoteActor{}, nil); err == nil {
		t.Fatal("no write error")
	}
	notes, err := db.ListWorkNotes(t.Context(), w.ID)
	if err != nil || len(notes) != 0 {
		t.Fatal("orphan note", err)
	}
}
