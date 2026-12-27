package library

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

func inventoryFixture(t *testing.T) (*Store, *sql.DB, WatchLink) {
	t.Helper()
	s, db, w := watchFixture(t)
	if _, err := db.DB().Exec(`INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at)
    VALUES('grant',?,?,?,'active','owner','now')`, w.Producer, w.PublicationID, w.EditionID); err != nil {
		t.Fatal(err)
	}
	return s, db.DB(), w
}

func observedBook(g int, numbers ...int) WatchInventory {
	obs := WatchInventory{Complete: true, Generation: fmt.Sprintf("g%d", g), ObservedAt: time.Date(2026, 12, 2, 10, g, 0, 0, time.UTC), Total: len(numbers), Chapters: []InventoryChapter{}}
	for i, n := range numbers {
		obs.Chapters = append(obs.Chapters, InventoryChapter{Number: n, ExternalID: fmt.Sprintf("N1234A/%d", n), Position: int64(i + 1), Title: fmt.Sprint(n)})
	}
	return obs
}

func TestWatchSnapshotHistory(t *testing.T) {
	s, db, w := inventoryFixture(t)
	ctx := t.Context()
	first, err := s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(1, "one"), chapter(3, "three"), chapter(40, "local-only")}})
	if err != nil {
		t.Fatal(err)
	}
	apply := func(book WatchInventory) InventoryDelta {
		t.Helper()
		d, err := s.ApplyWatchInventory(ctx, w, "grant", book)
		if err != nil {
			t.Fatal(err)
		}
		w = d.Link
		return d
	}
	initial := observedBook(1, 1, 3, 7)
	if d := apply(initial); !slices.Equal(d.Missing, []int{7}) || len(d.Changed)+len(d.Removed) != 0 {
		t.Fatal(d)
	}
	readKey := func(n int) string {
		var key string
		if err := db.QueryRow("SELECT chapter_key FROM chapter_keys WHERE number=? AND external_id=?", n, fmt.Sprintf("N1234A/%d", n)).Scan(&key); err != nil {
			t.Fatal(err)
		}
		return key
	}
	originalKey := readKey(3)
	before := w
	if d := apply(initial); d.Applied || w != before || len(d.Missing)+len(d.Changed)+len(d.Removed) != 0 {
		t.Fatal(d)
	}
	// Even a late source timestamp (before the last observation) is a change.
	update := observedBook(2, 7, 1)
	update.Chapters[1].SourceUpdatedAt = initial.ObservedAt.Add(-time.Hour)
	if d := apply(update); !slices.Equal(d.Removed, []int{3}) || !slices.Equal(d.Changed, []int{1}) || len(d.Missing) != 0 {
		t.Fatal(d)
	}
	if _, err := s.ApplyWatchInventory(ctx, w, "grant", initial); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("stale applied", err)
	}
	rows, err := s.ListRemoteChapters(ctx, w.Provider, w.SourceID, true)
	if err != nil || len(rows) != 3 || !rows[0].Dirty || rows[1].RemovedAt == "" {
		t.Fatal(rows, err)
	}
	// A reappearing key keeps its original identity, even with a new title.
	again := observedBook(3, 7, 1, 3)
	again.Chapters[1].SourceUpdatedAt = update.Chapters[1].SourceUpdatedAt
	again.Chapters[2].Title = "back"
	if d := apply(again); !slices.Equal(d.Restored, []int{3}) || !slices.Equal(d.Changed, []int{3}) || readKey(3) != originalKey {
		t.Fatal(d)
	}
	var changes string
	if err := db.QueryRow("SELECT group_concat(change,',') FROM (SELECT change FROM watch_inventory_changes WHERE number=3 ORDER BY seq)").Scan(&changes); err != nil || changes != "discovered,removed,restored" {
		t.Fatal(changes, err)
	}
	tomb := observedBook(4, 7, 1, 3)
	tomb.Chapters[1].SourceUpdatedAt = update.Chapters[1].SourceUpdatedAt
	tomb.Chapters[2].Removed = true
	if d := apply(tomb); !slices.Equal(d.Removed, []int{3}) {
		t.Fatal(d)
	}
	rev, nums, err := s.CurrentRevisionNumbers(ctx, w.Provider, w.SourceID)
	if err != nil || rev != first.RevisionID || !slices.Equal(nums, []int{1, 3, 40}) {
		t.Fatal(rev, nums, err)
	}
	rows, err = s.ListRemoteChapters(ctx, w.Provider, w.SourceID, true)
	if err != nil || !rows[0].Dirty || rows[0].UpdatedAt == "" || rows[1].RemovedAt == "" {
		t.Fatal(rows, err)
	}
	empty := observedBook(5)
	if d := apply(empty); !slices.Equal(d.Removed, []int{1, 7}) {
		t.Fatal(d)
	}
	if d := apply(empty); d.Applied || len(d.Removed) != 0 {
		t.Fatal(d)
	}
}

func TestWatchSnapshotRollback(t *testing.T) {
	s, db, w := inventoryFixture(t)
	ctx := t.Context()
	snap := observedBook(1, 1, 3)
	if _, err := db.Exec(`CREATE TRIGGER stop_change BEFORE INSERT ON watch_inventory_changes WHEN NEW.number=3 BEGIN SELECT RAISE(ABORT,'stop'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyWatchInventory(ctx, w, "grant", snap); err == nil {
		t.Fatal("partial commit")
	}
	for _, table := range []string{"chapter_keys", "watch_inventory_heads", "watch_inventory_changes", "acquisition_remote_chapters"} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatal(table, n, err)
		}
	}
	if _, err := db.Exec("DROP TRIGGER stop_change"); err != nil {
		t.Fatal(err)
	}
	d, err := s.ApplyWatchInventory(ctx, w, "grant", snap)
	if err != nil || !slices.Equal(d.Missing, []int{1, 3}) {
		t.Fatal(d, err)
	}
	for _, bad := range []string{"wrong_grant", "payload", "partial", "order", "alias", "stale_event"} {
		next := observedBook(2, 1, 3)
		grant := "grant"
		switch bad {
		case "wrong_grant":
			grant = "other"
		case "payload":
			next = observedBook(1, 1, 4)
		case "partial":
			next.Complete = false
		case "order":
			next.Chapters[1].Position = 1
		case "alias":
			next.Chapters[1].ExternalID = "N1234A/4"
		case "stale_event":
			if _, err := s.UpsertRemoteChapters(ctx, w.Provider, w.SourceID, []RemoteChapterUpdate{{Number: 3, ReleaseID: "N1234A/3", ObservedAt: FormatInstant(next.ObservedAt.Add(time.Second))}}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.ApplyWatchInventory(ctx, d.Link, grant, next); err == nil {
			t.Fatalf("accepted %s", bad)
		}
		if got, err := s.WatchForSource(ctx, w.Provider, w.SourceID); err != nil || got != d.Link {
			t.Fatal(got, err)
		}
	}
}

func TestWatchSnapshotManualAlias(t *testing.T) {
	s, _, w := inventoryFixture(t)
	ctx := t.Context()
	p, err := s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: w.SourceID, Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(3, "Manual")}})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.Source(ctx, w.Provider, w.SourceID)
	if err != nil {
		t.Fatal(err)
	}
	order, err := s.ChapterOrder(ctx, src.SourceID, p.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	order.Entries[0].Kind = "fractional"
	order.Entries[0].Label = "1.5"
	if _, err := s.ConfirmChapterOrder(ctx, order); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(1, 1, 3)); !errors.Is(err, ErrSourceConflict) {
		t.Fatal(err)
	}
}

func TestWatchSnapshotStableKeyOnFirstPublication(t *testing.T) {
	s, db, w := inventoryFixture(t)
	ctx := t.Context()
	d, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(5, 3))
	if err != nil {
		t.Fatal(err)
	}
	var key string
	if err := db.QueryRow("SELECT chapter_key FROM chapter_keys WHERE number=3").Scan(&key); err != nil {
		t.Fatal(err)
	}
	p, err := s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: w.SourceID, Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(3, "first")}})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.Source(ctx, w.Provider, w.SourceID)
	if err != nil {
		t.Fatal(err)
	}
	order, err := s.ChapterOrder(ctx, src.SourceID, p.RevisionID, 0)
	if err != nil || len(order.Entries) != 1 {
		t.Fatal(err, order)
	}
	n, ok := order.Entries[0].NarouNumber(w.SourceID)
	if !ok || n != 3 || order.Entries[0].Key != key {
		t.Error("missing confirmed primary identity", order)
	}
	rollback := observedBook(4)
	rollback.ObservedAt = rollback.ObservedAt.Add(2 * time.Hour)
	if _, err := s.ApplyWatchInventory(ctx, d.Link, "grant", rollback); !errors.Is(err, ErrRevisionConflict) {
		t.Error("accepted generation rollback", err)
	}
}

func TestWatchSnapshotTrustedGeneration(t *testing.T) {
	for _, head := range []bool{false, true} {
		s, _, w := inventoryFixture(t)
		ctx := t.Context()
		book := observedBook(1, 3)
		if head {
			d, err := s.ApplyWatchInventory(ctx, w, "grant", book)
			if err != nil {
				t.Fatal(err)
			}
			w = d.Link
		} else {
			if _, err := s.UpsertRemoteChapters(ctx, w.Provider, w.SourceID, []RemoteChapterUpdate{{Number: 3, ReleaseID: "N1234A/3", ObservedAt: FormatInstant(book.ObservedAt)}}); err != nil {
				t.Fatal(err)
			}
		}
		w, err := s.ObserveWatch(ctx, w, WatchObservation{State: "active", Generation: "g9"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.ObserveWatch(ctx, w, WatchObservation{State: "active", Generation: "g2"}); !errors.Is(err, ErrRevisionConflict) {
			t.Fatal("rewound trusted observation", err)
		}
		for _, desired := range []string{"detached", "active"} {
			w, err = s.SetWatchDesired(ctx, w, desired)
			if err != nil || w.Generation != "g9" {
				t.Fatal(desired, w, err)
			}
		}
		for _, older := range []WatchInventory{observedBook(2), book} {
			if _, err := s.ApplyWatchInventory(ctx, w, "grant", older); !errors.Is(err, ErrRevisionConflict) {
				t.Fatal("stale inventory", err)
			}
		}
		if got, err := s.WatchForSource(ctx, w.Provider, w.SourceID); err != nil || got != w {
			t.Fatal(got, err)
		}
		if rows, err := s.ListRemoteChapters(ctx, w.Provider, w.SourceID, false); err != nil || len(rows) != 1 {
			t.Fatal(rows, err)
		}
		if d, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(10)); err != nil || !slices.Equal(d.Removed, []int{3}) {
			t.Fatal(d, err)
		}
	}
}

func TestWatchSnapshotEventTransitions(t *testing.T) {
	s, db, w := inventoryFixture(t)
	ctx := t.Context()
	event := func(g int, removed bool, title string) {
		t.Helper()
		u := RemoteChapterUpdate{Number: 3, ReleaseID: "N1234A/3", Title: title, Removed: removed, ObservedAt: FormatInstant(observedBook(g).ObservedAt)}
		for range 2 {
			if _, err := s.UpsertRemoteChapters(ctx, w.Provider, w.SourceID, []RemoteChapterUpdate{u}); err != nil {
				t.Fatal(err)
			}
		}
	}
	event(1, true, "old")
	d, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(2, 3))
	if err != nil || !slices.Equal(d.Restored, []int{3}) {
		t.Fatal(d, err)
	}
	event(3, true, "gone")
	event(4, false, "returned")
	d, err = s.ApplyWatchInventory(ctx, d.Link, "grant", observedBook(5))
	if err != nil || !slices.Equal(d.Removed, []int{3}) {
		t.Fatal(d, err)
	}
	var history string
	err = db.QueryRow(`SELECT group_concat(note,',') FROM (
	SELECT COALESCE(generation,'event')||'/'||change||'/'||title AS note
	FROM watch_inventory_changes WHERE number=3 ORDER BY seq)`).Scan(&history)
	if err != nil || history != "event/removed/old,g2/restored/3,event/removed/gone,event/restored/returned,g5/removed/returned" {
		t.Fatal(history, err)
	}
	// A matching live title cannot establish that published bytes after
	// a re-add are still the provider's current bytes.
	if _, err := s.PublishRevision(ctx, PublishRequest{Provider: w.Provider, SourceID: w.SourceID, Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(3, "three")}}); err != nil {
		t.Fatal(err)
	}
	event(6, false, "3")
	d, err = s.ApplyWatchInventory(ctx, d.Link, "grant", observedBook(7, 3))
	if err != nil || !slices.Equal(d.Changed, []int{3}) {
		t.Fatal(d, err)
	}
	d, err = s.ApplyWatchInventory(ctx, d.Link, "grant", observedBook(8, 3))
	if err != nil || len(d.Changed) != 0 {
		t.Fatal(d, err)
	}
}

func TestWatchSnapshotLegacyMetadata(t *testing.T) {
	s, db, w := inventoryFixture(t)
	ctx := t.Context()
	_, err := s.PublishRevision(ctx, PublishRequest{Provider: w.Provider, SourceID: w.SourceID, Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(3, "three"), chapter(4, "four")}})
	if err != nil {
		t.Fatal(err)
	}
	stamp := FormatInstant(observedBook(1).ObservedAt)
	// Pre-upgrade rows have no per-key history, including a prior tombstone.
	_, err = db.Exec(`INSERT INTO acquisition_remote_chapters(provider,source_id,number,release_id,title,dirty,removed_at,observed_at,updated_at) VALUES
	('narou','n1234a',3,'N1234A/3','old title',0,NULL,?,?),
	('narou','n1234a',4,'N1234A/4','4',0,NULL,?,?),
	('narou','n1234a',5,'N1234A/5','gone',0,?,?,?)`, stamp, stamp, stamp, stamp, stamp, stamp, stamp)
	if err != nil {
		t.Fatal(err)
	}
	book := observedBook(2, 3, 4, 5)
	d, err := s.ApplyWatchInventory(ctx, w, "grant", book)
	if err != nil || !slices.Equal(d.Changed, []int{3}) || !slices.Equal(d.Restored, []int{5}) {
		t.Fatal(d, err)
	}
	rows, err := s.ListRemoteChapters(ctx, w.Provider, w.SourceID, false)
	if err != nil || len(rows) != 3 || !rows[0].Dirty || rows[1].Dirty {
		t.Fatal(rows, err)
	}
	var count int
	err = db.QueryRow("SELECT count(*) FROM watch_inventory_changes WHERE number=5 AND change='removed' AND title='gone' AND observed_at=?", stamp).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if d, err = s.ApplyWatchInventory(ctx, d.Link, "grant", book); err != nil || d.Applied || len(d.Changed) != 0 {
		t.Fatal(d, err)
	}
}

func TestWatchSnapshotLegacyRemovalReplay(t *testing.T) {
	// Different paths replace a tombstone without its old external ID.
	// Its observed time and title must survive, with no invented identity.
	for _, via := range []string{"event", "snapshot", "absence", "restore"} {
		t.Run(via, func(t *testing.T) {
			s, db, w := inventoryFixture(t)
			ctx := t.Context()
			stamp := FormatInstant(observedBook(1).ObservedAt)
			var ext any
			if via == "absence" {
				ext = "N1234A/7"
			}
			if _, err := db.Exec(`INSERT INTO acquisition_remote_chapters(provider,source_id,number,release_id,title,dirty,removed_at,observed_at,updated_at) VALUES
			('narou','n1234a',7,?,'original',0,?,?,?)`, ext, stamp, stamp, stamp); err != nil {
				t.Fatal(err)
			}
			switch via {
			case "event", "restore":
				for i, removed := range []bool{via == "event", false} {
					_, err := s.UpsertRemoteChapters(ctx, w.Provider, w.SourceID, []RemoteChapterUpdate{{Number: 7, Title: "returned", Removed: removed, ObservedAt: FormatInstant(observedBook(2 + i).ObservedAt)}})
					if err != nil {
						t.Fatal(err)
					}
				}
			case "snapshot", "absence":
				snap := observedBook(2)
				if via == "snapshot" {
					snap = observedBook(2, 7)
					snap.Chapters[0].Removed = true
				}
				d, err := s.ApplyWatchInventory(ctx, w, "grant", snap)
				if err != nil || len(d.Removed) != 0 {
					t.Fatal(d, err)
				}
				w = d.Link
			}
			d, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(4, 7))
			if err != nil || !slices.Equal(d.Missing, []int{7}) {
				t.Fatal(d, err)
			}
			var original, removed, restored int
			err = db.QueryRow(`SELECT sum(title='original' AND observed_at=? AND external_id=COALESCE(?,'')),sum(change='removed'),sum(change='restored')
			FROM watch_inventory_changes WHERE number=7`, stamp, ext).Scan(&original, &removed, &restored)
			if err != nil || original != 1 || removed != 1 || restored != 1 {
				t.Fatal(original, removed, restored, err)
			}
		})
	}
}
