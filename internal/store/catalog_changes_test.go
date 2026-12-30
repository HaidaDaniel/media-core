package store

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestCatalogChangeAtomic(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	ctx := domain.Command(t.Context(), domain.CLI)
	now := libraryNow()
	a := changeAttempt("combined")
	a.Kind = kindPtr(domain.KindManga)
	created, err := db.AttemptEntry(ctx, now, a)
	if err != nil {
		t.Fatal(err)
	}
	id := created.Work.ID
	count := func(want int, q string, args ...any) {
		t.Helper()
		var n int
		if err := db.DB().QueryRow(q, args...).Scan(&n); err != nil || n != want {
			t.Fatalf("%s got %d want %d: %v", q, n, want, err)
		}
	}
	count(1, "SELECT count(*) FROM change_log WHERE work_id=? AND edition_id=? AND operation='entry_created'", id, created.Edition.ID)
	count(1, "SELECT count(*) FROM catalog_changes WHERE before_kind IS NULL AND after_kind='manga'")
	count(1, "SELECT count(*) FROM catalog_title_changes WHERE target='work' AND before_state='absent' AND after_state='preferred'")
	if _, err := db.DB().Exec("CREATE TRIGGER fail_detail BEFORE INSERT ON catalog_changes BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	_, err = db.SetWorkArchived(ctx, now, id, created.Work.Revision, true, &JournalInput{RequestID: "archive", Operation: "archive", RequestHash: "hash"})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("expected ignored insert to fail", err)
	}
	count(1, "SELECT count(*) FROM works WHERE archived_at IS NULL AND revision=1")
	count(1, "SELECT count(*) FROM mutation_journal")
	count(1, "SELECT count(*) FROM change_log")
	if _, err := db.DB().Exec("DROP TRIGGER fail_detail"); err != nil {
		t.Fatal(err)
	}
	a = changeAttempt("edition")
	a.WorkID = &id
	a.Kind = kindPtr(domain.KindBook)
	added, err := db.AttemptEntry(ctx, now, a)
	if err != nil {
		t.Fatal(err)
	}
	e := added.Edition
	if _, err := db.RetireEditionTitle(ctx, now, e.ID, e.Revision, e.Titles[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	count(1, "SELECT count(*) FROM change_log WHERE operation='edition_added' AND before_revision=1 AND after_revision=2 AND edition_id=?", e.ID)
	count(1, "SELECT count(*) FROM catalog_title_changes WHERE target='edition' AND title_id=? AND before_state='preferred' AND after_state='retired'", e.Titles[0].ID)
	count(3, "SELECT count(*) FROM catalog_changes")
	for _, stmt := range []string{"INSERT OR REPLACE INTO catalog_title_changes(rowid,seq,target,title_id,before_state,after_state) SELECT rowid,seq,target,'other',before_state,after_state FROM catalog_title_changes", "UPDATE catalog_changes SET after_kind='book'", "DELETE FROM catalog_title_changes", "INSERT OR REPLACE INTO catalog_changes SELECT * FROM catalog_changes"} {
		if _, err := db.DB().Exec(stmt); err == nil {
			t.Fatal("mutable detail", stmt)
		}
	}
}

func TestCatalogChangeUpgrade(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if err := ensureLedger(db); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:26] {
		if err := applyMigration(db, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES('legacy',0,'then','then');
 CREATE TABLE catalog_title_changes(blocker INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunMigrations(db); err == nil {
		t.Fatal("migration should fail")
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='catalog_changes'").Scan(&n); err != nil || n != 0 {
		t.Fatal("partial migration", n, err)
	}
	if _, err := db.Exec("DROP TABLE catalog_title_changes"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := RunMigrations(db); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("SELECT count(*) FROM works WHERE id='legacy' AND NOT EXISTS(SELECT 1 FROM catalog_changes)").Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
}

func TestCatalogChangeSamePreference(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := t.Context()
	now := libraryNow()
	w := mustWork(t, db, now, "Preferred title")
	e, w := mustEdition(t, db, now, w, domain.KindBook, "Preferred edition")
	wi, ei := w.Titles[0].ID, e.Titles[0].ID
	journal := func(key string) *JournalInput {
		return &JournalInput{RequestID: key, Operation: "prefer", RequestHash: "hash"}
	}
	if got, err := db.SetPreferredWorkTitle(ctx, now, w.ID, w.Revision, wi); err != nil || got.Revision != w.Revision {
		t.Fatal(got.Revision, err)
	}
	if got, err := db.SetPreferredEditionTitle(ctx, now, e.ID, e.Revision, ei); err != nil || got.Revision != e.Revision {
		t.Fatal(got.Revision, err)
	}
	if got, err := db.ApplyWorkTitles(ctx, now, w.ID, w.Revision, TitleMutation{Preferred: &wi}, journal("work")); err != nil || got.Revision != w.Revision {
		t.Fatal(got.Revision, err)
	}
	if got, err := db.ApplyEditionTitles(ctx, now, e.ID, e.Revision, TitleMutation{Preferred: &ei}, journal("edition")); err != nil || got.Revision != e.Revision {
		t.Fatal(got.Revision, err)
	}
	var changes, reservations int
	if err := db.DB().QueryRow("SELECT count(*),(SELECT count(*) FROM mutation_journal) FROM change_log WHERE operation='titles_changed'").Scan(&changes, &reservations); err != nil || changes != 0 || reservations != 2 {
		t.Fatal(changes, reservations, err)
	}
}
