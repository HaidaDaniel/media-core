package artwork

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestUndoCover(t *testing.T) {
	for _, mode := range []string{"retained", "missing", "corrupt", "cleared", "evicted", "busy", "symlink", "work_changed", "newer", "first", "retired", "limit"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			db, err := store.OpenForMaintenance(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = store.RunMigrations(db.DB()); err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			w, err := db.CreateWork(t.Context(), now, []store.TitleInput{{Text: "Test", Kind: domain.TitleOriginal, Provenance: "manual"}})
			if err != nil {
				t.Fatal(err)
			}
			data := tinyJPEG(t)
			size := int64(len(data) + 1)
			cache, err := NewCache(dir, 2*size, size)
			if err != nil {
				t.Fatal(err)
			}
			svc := NewService(db, NewRegistry(), newSafeClient("test"), cache)
			ctx := store.WithUndoArtwork(t.Context(), cache)
			choose := func(work string, i byte) store.ArtworkRecord {
				c := ScoredCandidate{Provider: "kitsu", ExternalID: "1", Title: "Sample", Kind: string(KindBook), SourceURL: "https://kitsu.io/1", AttributionURL: "https://kitsu.io/"}
				token := svc.previews.Put(c, append(append([]byte{}, data...), i), "image/jpeg", now)
				row, err := svc.Select(ctx, work, "", token, true)
				if err != nil {
					t.Fatal(err)
				}
				return row
			}
			a := choose(w.ID, 1)
			active := a
			if mode == "retired" {
				if err = db.RetireArtwork(ctx, a.ID, "correction", now); err != nil {
					t.Fatal(err)
				}
			} else if mode != "first" {
				active = choose(w.ID, 2)
			}
			high, _, err := db.TimelineBoundary(ctx)
			if err != nil {
				t.Fatal(err)
			}
			p, err := db.PreviewUndo(ctx, high)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "first" && p.Restore.ID != a.ID {
				t.Fatal(p)
			}
			path := filepath.Join(dir, CacheDirName, a.LocalRef)
			var want error
			switch mode {
			case "busy":
				unlock, err := cache.LockSelections()
				if err != nil {
					t.Fatal(err)
				}
				defer unlock()
				if _, _, err = svc.ClearCache(); !errors.Is(err, store.ErrLocked) {
					t.Fatalf("clear raced undo: %v", err)
				}
				want = store.ErrLocked
			case "work_changed":
				if _, err = db.SetWorkArchived(ctx, now, w.ID, w.Revision, true, nil); err != nil {
					t.Fatal(err)
				}
				want = store.ErrUndoStale
			case "symlink":
				if err = os.Rename(path, path+".old"); err != nil {
					t.Fatal(err)
				}
				if err = os.Symlink(path+".old", path); err != nil {
					t.Fatal(err)
				}
				want = store.UndoUnavailable("prior_image_unavailable")
			case "missing":
				if err = os.Remove(path); err != nil {
					t.Fatal(err)
				}
				want = store.UndoUnavailable("prior_image_unavailable")
			case "corrupt":
				if err = os.WriteFile(path, append(data, 4), 0600); err != nil {
					t.Fatal(err)
				}
				want = store.UndoUnavailable("prior_image_unavailable")
			case "cleared":
				if _, _, err = svc.ClearCache(); err != nil {
					t.Fatal(err)
				}
				want = store.UndoUnavailable("prior_image_unavailable")
			case "evicted":
				other, err := db.CreateWork(ctx, now, []store.TitleInput{{Text: "Other", Kind: domain.TitleOriginal, Provenance: "manual"}})
				if err != nil {
					t.Fatal(err)
				}
				choose(other.ID, 3)
				want = store.UndoUnavailable("prior_image_unavailable")
			case "newer":
				active = choose(w.ID, 3)
				want = store.ErrUndoStale
			case "limit":
				small, err := NewCache(dir, size, size)
				if err != nil {
					t.Fatal(err)
				}
				ctx = store.WithUndoArtwork(ctx, small)
				want = store.UndoUnavailable("prior_image_unavailable")
			}
			j := store.JournalInput{RequestID: "cover", RequestHash: "hash", Operation: "undo_change", Actor: "local"}
			result, err := db.ApplyUndo(ctx, now, p.Target, j)
			if !errors.Is(err, want) {
				t.Fatalf("got %v want %v", err, want)
			}
			saved, err := db.ArtworkForWorks(ctx, []string{w.ID})
			if err != nil {
				t.Fatal(err)
			}
			if want != nil {
				if saved[w.ID].ID != active.ID {
					t.Fatal("changed current")
				}
				if receipt, err := db.LookupJournal(ctx, j.RequestID); err != nil || receipt != nil {
					t.Fatal(receipt, err)
				}
				return
			}
			again, err := db.ApplyUndo(ctx, now, p.Target, j)
			if err != nil || again != result || result.Reverses != high {
				t.Fatal(again, err)
			}
			if mode == "first" {
				if len(saved) != 0 {
					t.Fatal("first cover still active")
				}
				return
			}
			current := saved[w.ID]
			if current.ID == a.ID || current.LocalRef != a.LocalRef || !current.SelectedByUser {
				t.Fatal("wrong restore")
			}
			bytes, _, err := svc.ArtworkImage(ctx, current.ID)
			if err != nil || bytes[len(bytes)-1] != 1 {
				t.Fatal(err)
			}
			refs, err := db.AllLocalRefs(ctx)
			if err != nil || len(refs) != 1 || refs[0] != a.LocalRef {
				t.Fatal(refs, err)
			}
			if n, total, err := cache.Stats(); err != nil || total > 2*size {
				t.Fatal(n, total, err)
			} else {
				t.Log("A restored with linked receipt, active refs", len(refs), "files", n, "bytes", total)
			}
		})
	}
}
