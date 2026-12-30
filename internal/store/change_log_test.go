package store

import (
	"fmt"
	"sync"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func changeAttempt(key string) EntryAttempt {
	return EntryAttempt{
		Titles:  []TitleInput{{Text: key, Kind: domain.TitleOriginal, Preferred: true, Provenance: "manual"}},
		Journal: &JournalInput{RequestID: key, Operation: "create_library_entry", RequestHash: "hash", Actor: "claimed"},
	}
}

func TestChangeLogAtomic(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	ctx := domain.Command(t.Context(), domain.MCPHTTP)
	counts := func(want int) {
		t.Helper()
		for _, table := range []string{"works", "mutation_journal", "change_log"} {
			var n int
			if err := db.DB().QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != want {
				t.Fatalf("%s=%d want %d, err=%v", table, n, want, err)
			}
		}
	}
	a := changeAttempt("one")
	if _, err := db.DB().Exec("CREATE TRIGGER fail_event BEFORE INSERT ON change_log BEGIN SELECT RAISE(ABORT,'injected'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AttemptEntry(ctx, libraryNow(), a); err == nil {
		t.Fatal("append failure did not abort")
	}
	counts(0)
	if _, err := db.DB().Exec("DROP TRIGGER fail_event"); err != nil {
		t.Fatal(err)
	}
	res, err := db.AttemptEntry(ctx, libraryNow(), a)
	if err != nil {
		t.Fatal(err)
	}
	counts(1)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	j, err := db.LookupJournal(ctx, "one")
	if err != nil || j == nil || j.RequestHash != "hash" || j.Actor != "claimed" {
		t.Fatalf("journal: %+v %v", j, err)
	}
	var ch, actor, group, req, work string
	if err := db.DB().QueryRow("SELECT channel, actor, group_id, request_id, work_id FROM change_log").Scan(&ch, &actor, &group, &req, &work); err != nil {
		t.Fatal(err)
	}
	c := domain.ChangeFrom(ctx)
	if ch != "mcp_http" || actor != "shared_owner" || group != c.GroupID || req != c.RequestID || work != res.Work.ID {
		t.Fatal("wrong event attribution or target")
	}
	counts(1)
	t.Log("failed append: 0/0/0; after commit and reopen: 1 work, 1 reservation, 1 event")
}

func TestChangeLogConcurrent(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	const n = 6
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			ctx := domain.Command(t.Context(), domain.Web)
			if _, err := db.AttemptEntry(ctx, libraryNow(), changeAttempt(fmt.Sprintf("book-%d", i))); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var count, last, groups, instants int
	if err := db.DB().QueryRow("SELECT count(*),max(seq),count(DISTINCT group_id),count(DISTINCT recorded_at) FROM change_log").Scan(&count, &last, &groups, &instants); err != nil || count != n || last != n || groups != n || instants != 1 {
		t.Fatalf("concurrency: %d %d %d %d %v", count, last, groups, instants, err)
	}
}

func TestChangeLogPartAndBounds(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := domain.Command(t.Context(), domain.Web)
	a := changeAttempt("first")
	a.Kind = kindPtr(domain.KindManga)
	first, err := db.AttemptEntry(ctx, libraryNow(), a)
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.AttemptEntry(ctx, libraryNow(), changeAttempt("second"))
	if err != nil {
		t.Fatal(err)
	}
	var parts, groups int
	if err := db.DB().QueryRow("SELECT max(part),count(DISTINCT group_id) FROM change_log").Scan(&parts, &groups); err != nil || parts != 2 || groups != 1 {
		t.Fatal(parts, groups, err)
	}
	tx, err := db.beginImmediate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, bad := range []Change{
		{WorkID: first.Work.ID, Operation: "private payload"},
		{WorkID: first.Work.ID, Operation: ChangeEntryCreated, RecordID: "raw-result"},
		{WorkID: other.Work.ID, EditionID: first.Edition.ID, Operation: ChangeEditionAdded},
	} {
		if _, err := AppendChange(ctx, tx, libraryNow(), bad); err == nil {
			t.Fatal("accepted invalid change")
		}
	}
	for _, stmt := range []string{"UPDATE change_log SET actor='changed'", "DELETE FROM change_log", "INSERT OR REPLACE INTO change_log SELECT * FROM change_log"} {
		if _, err := tx.Exec(stmt); err == nil {
			t.Fatal("mutable log", stmt)
		}
	}
}
