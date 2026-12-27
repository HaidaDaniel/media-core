package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

type snapshotPages struct {
	t       *testing.T
	cursors []string
	mutate  func(int, *watcher.InventoryPage) error
}

func (s *snapshotPages) Inventory(_ context.Context, b watcher.Binding, after, generation string, limit int) (watcher.InventoryPage, error) {
	s.cursors = append(s.cursors, after)
	name := map[string]string{"": "page1", "key-A": "page2", "key-B": "page3"}[after]
	s.t.Helper()
	var wire struct {
		Result struct {
			Content watcher.InventoryPage `json:"structuredContent"`
		}
	}
	if err := json.Unmarshal(watcherFixture(s.t, "inventory-"+name), &wire); err != nil {
		s.t.Fatal(err)
	}
	page := wire.Result.Content
	if limit != 100 || b != page.Binding || (after == "" && generation != "") || (after != "" && generation != "g1") {
		s.t.Fatalf("wrong request %s %s %+v %d", after, generation, b, limit)
	}
	// Preserve the 100/100/11 page sizes and shift the final 111 aliases,
	// leaving seven real holes that no count-based baseline can express.
	for i := range page.Items {
		item := &page.Items[i]
		if *item.Number > 100 {
			*item.Number += 7
			item.ExternalID = fmt.Sprintf("N1234A/%d", *item.Number)
		}
	}
	if s.mutate != nil {
		if err := s.mutate(len(s.cursors), &page); err != nil {
			return watcher.InventoryPage{}, err
		}
	}
	return page, nil
}

func TestWatcherSnapshotReconciliation(t *testing.T) {
	ctx := t.Context()
	state, root := t.TempDir(), t.TempDir()
	db, lib := watcherDB(t, state, root, true)
	_, err := db.DB().Exec(`INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at) VALUES ('i','release-watcher','pub_fixture','e','active','owner','now')`)
	if err != nil {
		t.Fatal(err)
	}
	link, err := lib.ConfirmWatch(ctx, library.WatchIdentity{Producer: "release-watcher", WatchID: fixtureBinding.Watch, PublicationID: fixtureBinding.Publication, RemoteSourceID: fixtureBinding.Source, Provider: "narou", SourceID: "n1234a", EditionID: "e"}, true)
	if err != nil {
		t.Fatal(err)
	}
	e := acquisition.New(lib, acquisition.Config{})
	for _, bad := range []string{"partial", "conflicting-id", "early-end", "duplicate", "label", "non-advancing", "zero", "mixed-time", "changed-total", "lost-cursor", "oversize"} {
		t.Run(bad, func(t *testing.T) {
			f := &snapshotPages{t: t, mutate: func(_ int, p *watcher.InventoryPage) error {
				if *p.Next != "key-B" {
					return nil
				}
				x := &p.Items[0]
				switch bad {
				case "partial":
					*p.Complete = false
				case "conflicting-id":
					x.ExternalID = "N1234B/108"
				case "early-end":
					*p.Next = ""
				case "duplicate":
					x.ExternalID = "N1234A/1"
					*x.Number = 1
				case "label":
					x.Number = nil
					x.Kind = "extra"
				case "non-advancing":
					*p.Next = "key-A"
				case "zero":
					*x.Number = 0
				case "mixed-time":
					*p.Observed = p.Observed.Add(1)
				case "changed-total":
					*p.Total = 212
				case "lost-cursor":
					return watcher.CursorLost
				case "oversize":
					*p.Total = library.MaxWatchInventory + 1
				}
				return nil
			}}
			if _, err := e.ReconcileWatch(ctx, f, link); err == nil || len(f.cursors) > 6 {
				t.Fatal("accepted bad catalog", err, f.cursors)
			}
			if rows, err := lib.ListRemoteChapters(ctx, "narou", "n1234a", true); err != nil || len(rows) != 0 {
				t.Fatal("partial state", len(rows), err)
			}
		})
	}
	f := &snapshotPages{t: t, mutate: func(call int, p *watcher.InventoryPage) error {
		if call == 2 {
			p.Generation = "g2"
		}
		return nil
	}}
	result, err := e.ReconcileWatch(ctx, f, link)
	if err != nil || !slices.Equal(f.cursors, []string{"", "key-A", "", "key-A", "key-B"}) || len(result.Missing) != 211 || !result.Applied || result.Link.Generation != "g1" || result.Link.Cursor != "" {
		t.Fatalf("snapshot %+v, cursors %v, %v", result, f.cursors, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, lib = watcherDB(t, state, root, false)
	e = acquisition.New(lib, acquisition.Config{})
	rows, err := lib.ListRemoteChapters(ctx, "narou", "n1234a", true)
	if err != nil || len(rows) != 211 {
		t.Fatal(len(rows), err)
	}
	for i, row := range rows {
		want := i + 1
		if i >= 100 {
			want += 7
		}
		if row.Number != want || result.Missing[i] != want || row.ReleaseID != "N1234A/"+strconv.Itoa(want) {
			t.Fatal(row, want)
		}
	}
	replay, err := e.ReconcileWatch(ctx, &snapshotPages{t: t}, result.Link)
	if err != nil || replay.Applied || len(replay.Missing) != 0 || replay.Link != result.Link {
		t.Fatal(replay, err)
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_inventory_changes").Scan(&n); err != nil || n != 211 {
		t.Fatal(n, err)
	}
	for _, table := range []string{"download_jobs", "content_revisions", "watch_inbox"} {
		if err := db.DB().QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatal(table, n, err)
		}
	}
	// A replacement grant must not allow a page read begun on the old one.
	f = &snapshotPages{t: t, mutate: func(call int, p *watcher.InventoryPage) error {
		if call == 2 {
			_, err := db.DB().Exec(`UPDATE import_bindings SET state='revoked' WHERE id='i';
        INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at) VALUES('replacement','release-watcher','pub_fixture','e','active','owner','new')`)
			return err
		}
		return nil
	}}
	if _, err := e.ReconcileWatch(ctx, f, result.Link); !errors.Is(err, library.ErrSourceConflict) {
		t.Fatal(err)
	}
}
