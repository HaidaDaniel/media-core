package library

import (
	"context"
	"database/sql"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Local aliases and published membership are separate. A key can outlive
// every current chapter, or predate its first successful acquisition.
type inventoryAlias struct {
	number         int
	external, kind string
	published      bool
}

func inventoryAliases(ctx context.Context, tx *sql.Tx, source string) (map[int]inventoryAlias, error) {
	rows, err := tx.QueryContext(ctx, `SELECT k.number,COALESCE(k.external_id,''),c.number IS NOT NULL,
 COALESCE((SELECT o.kind FROM chapter_order o JOIN content_revisions r USING(source_id,revision_id)
 WHERE o.source_id=k.source_id AND o.number=k.number
 ORDER BY (o.revision_id=s.current_revision) DESC,r.published_at DESC,o.revision_id DESC,o.generation DESC LIMIT 1),'chapter')
 FROM chapter_keys k JOIN content_sources s ON s.id=k.source_id
 LEFT JOIN content_chapters c ON c.source_id=k.source_id AND c.number=k.number AND c.revision_id=s.current_revision
 WHERE k.source_id=?`, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	aliases := map[int]inventoryAlias{}
	for rows.Next() {
		var row inventoryAlias
		if err := rows.Scan(&row.number, &row.external, &row.published, &row.kind); err != nil {
			return nil, err
		}
		aliases[row.number] = row
	}
	return aliases, rows.Err()
}

type previousChapter struct {
	number                              int
	position                            int64
	external, title, removedAt, updated string
	dirty, wasRemoved, recorded         bool
}

// Compare source metadata with the last complete observation. Events may
// already have modified the live remote row since that observation.
func previousInventory(ctx context.Context, tx *sql.Tx, w WatchLink, at time.Time) (map[int]previousChapter, error) {
	rows, err := tx.QueryContext(ctx, `SELECT r.number,COALESCE(r.release_id,''),r.dirty,COALESCE(r.removed_at,''),r.observed_at,
 h.seq IS NOT NULL,COALESCE(h.position,0),COALESCE(h.title,r.title,''),COALESCE(h.source_updated_at,''),
 COALESCE(h.change='removed',r.removed_at IS NOT NULL)
 FROM acquisition_remote_chapters r LEFT JOIN watch_inventory_changes h ON h.seq=(
 SELECT seq FROM watch_inventory_changes WHERE producer=? AND watch_id=? AND number=r.number ORDER BY seq DESC LIMIT 1)
 WHERE r.provider=? AND r.source_id=?`, w.Producer, w.WatchID, w.Provider, w.SourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	old := map[int]previousChapter{}
	for rows.Next() {
		var ch previousChapter
		var observed string
		if err := rows.Scan(&ch.number, &ch.external, &ch.dirty, &ch.removedAt, &observed, &ch.recorded, &ch.position, &ch.title, &ch.updated, &ch.wasRemoved); err != nil {
			return nil, err
		}
		when, err := time.Parse(time.RFC3339Nano, observed)
		if err != nil || when.After(at) {
			return nil, ErrRevisionConflict
		}
		if ch.external != "" && ch.external != strings.ToUpper(w.SourceID)+"/"+strconv.Itoa(ch.number) {
			return nil, ErrSourceConflict
		}
		old[ch.number] = ch
	}
	return old, rows.Err()
}

func projectInventory(ctx context.Context, tx *sql.Tx, source string, w WatchLink, snap WatchInventory, delta *InventoryDelta) error {
	aliases, err := inventoryAliases(ctx, tx, source)
	if err != nil {
		return err
	}
	old, err := previousInventory(ctx, tx, w, snap.ObservedAt)
	if err != nil {
		return err
	}
	// Complete observations can retire previously known remote entries
	// only. A local-only chapter is never evidence of a remote removal.
	live, err := tx.PrepareContext(ctx, `INSERT INTO acquisition_remote_chapters
 (provider,source_id,number,release_id,title,dirty,removed_at,observed_at,updated_at)
 VALUES(?,?,?,?,NULLIF(?,''),?,NULLIF(?,''),?,?)
 ON CONFLICT(provider,source_id,number) DO UPDATE SET release_id=excluded.release_id,title=excluded.title,
 dirty=excluded.dirty,removed_at=excluded.removed_at,observed_at=excluded.observed_at,
 updated_at=CASE WHEN ? THEN excluded.updated_at ELSE acquisition_remote_chapters.updated_at END`)
	if err != nil {
		return err
	}
	defer live.Close()
	history, err := tx.PrepareContext(ctx, `INSERT INTO watch_inventory_changes
 (producer,watch_id,generation,observed_at,source_id,number,external_id,position,title,source_updated_at,change)
 VALUES(?,?,?,?,?,?,?,NULLIF(?,0),?,?,?)`)
	if err != nil {
		return err
	}
	defer history.Close()
	now := nowUTC()
	observed := snap.ObservedAt.UTC().Format(time.RFC3339Nano)
	apply := func(ch InventoryChapter, prev previousChapter, updated string) error {
		n := ch.Number
		alias, known := aliases[n]
		if known && (alias.kind != "chapter" || alias.external != "" && alias.external != ch.ExternalID) {
			return ErrSourceConflict
		}
		if !known {
			if _, err := tx.ExecContext(ctx, `INSERT INTO chapter_keys(source_id,number) VALUES(?,?)`, source, n); err != nil {
				return err
			}
		}
		if alias.external == "" {
			if err := bindChapterExternal(ctx, tx, source, ChapterPlacement{Number: n, ExternalID: ch.ExternalID}); err != nil {
				return err
			}
		}
		change := ""
		removed := ""
		dirty := prev.dirty
		if ch.Removed {
			removed = prev.removedAt
			if removed == "" {
				removed = FormatInstant(snap.ObservedAt)
			}
			dirty = false
			if !prev.recorded || !prev.wasRemoved {
				change = "removed"
				delta.Removed = append(delta.Removed, n)
			}
		} else {
			switch {
			case prev.wasRemoved || prev.removedAt != "":
				change = "restored"
				delta.Restored = append(delta.Restored, n)
			case !prev.recorded:
				change = "discovered"
			case prev.title != ch.Title || prev.updated != updated:
				change = "changed"
			case prev.position != ch.Position:
				change = "moved"
			}
			if change != "" && change != "moved" {
				if !alias.published {
					delta.Missing = append(delta.Missing, n)
				} else if change == "changed" || change == "restored" || prev.dirty {
					delta.Changed = append(delta.Changed, n)
					dirty = true
				}
			}
		}
		if change != "" {
			if _, err := history.ExecContext(ctx, w.Producer, w.WatchID, snap.Generation, observed, source, n, ch.ExternalID, ch.Position, ch.Title, updated, change); err != nil {
				return err
			}
		}
		// Updating the observation time alone must not invalidate a job
		// already fetching the same bytes.
		_, err := live.ExecContext(ctx, w.Provider, w.SourceID, n, ch.ExternalID, ch.Title, dirty, removed, FormatInstant(snap.ObservedAt), now, change != "" && change != "moved")
		return err
	}
	for _, ch := range snap.Chapters {
		updated := ""
		if !ch.SourceUpdatedAt.IsZero() {
			updated = ch.SourceUpdatedAt.UTC().Format(time.RFC3339Nano)
		}
		if err := apply(ch, old[ch.Number], updated); err != nil {
			return err
		}
		delete(old, ch.Number)
	}
	absent := make([]int, 0, len(old))
	for n := range old {
		absent = append(absent, n)
	}
	sort.Ints(absent)
	for _, n := range absent {
		p := old[n]
		if p.external == "" {
			return ErrSourceConflict
		}
		if err := apply(InventoryChapter{Number: n, ExternalID: p.external, Position: p.position, Title: p.title, Removed: true}, p, p.updated); err != nil {
			return err
		}
	}
	return nil
}
