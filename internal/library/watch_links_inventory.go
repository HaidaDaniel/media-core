package library

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Release Watcher v1 reads at most 20,000 catalog entries during a scan.
// A larger result or excessive metadata must be held, never truncated.
const MaxWatchInventory = 20000
const MaxWatchInventoryBytes = 16 << 20

type InventoryChapter struct {
	Number          int
	Position        int64
	ExternalID      string
	Title           string
	SourceUpdatedAt time.Time
	Removed         bool
}

type WatchInventory struct {
	Complete   bool
	Generation string
	ObservedAt time.Time
	Total      int
	Chapters   []InventoryChapter
}

// InventoryDelta reports changes made by this commit. Pending work after
// a replay is derived independently from remote rows and local membership.
type InventoryDelta struct {
	Link                                WatchLink
	Applied                             bool
	Missing, Changed, Removed, Restored []int
}

type grantQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// A grant is the specific release binding. Rebinding even to the same
// edition during a long page read requires another observation.
func (s *Store) WatchInventoryGrant(ctx context.Context, expected WatchLink) (string, error) {
	_, grant, err := inventoryGrant(ctx, s.db, expected)
	return grant, err
}

func inventoryGrant(ctx context.Context, q grantQuery, w WatchLink) (string, string, error) {
	var source, grant string
	err := q.QueryRowContext(ctx, `SELECT s.id,i.id FROM watch_links w
 JOIN content_sources s ON s.id=w.content_source_id AND s.edition_id=w.edition_id
 JOIN import_bindings i ON i.namespace=w.producer AND i.publication_id=w.publication_id AND i.edition_id=w.edition_id
 JOIN editions e ON e.id=s.edition_id JOIN works k ON k.id=e.work_id
 WHERE w.producer=? AND w.watch_id=? AND w.publication_id=? AND w.remote_source_id=?
 AND s.provider=? AND s.external_id=? AND w.edition_id=? AND w.revision=?
 AND i.state='active' AND w.desired='active' AND w.observed NOT IN ('paused','removed')
 AND e.kind IN ('web_novel','light_novel','book') AND e.archived_at IS NULL AND k.archived_at IS NULL`, w.Producer, w.WatchID, w.PublicationID, w.RemoteSourceID,
		w.Provider, w.SourceID, w.EditionID, w.Revision).Scan(&source, &grant)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrSourceConflict
	}
	return source, grant, err
}

func validateSnapshot(w WatchLink, snap WatchInventory) (string, error) {
	if !snap.Complete || w.Provider != "narou" || !narouChapterSource.MatchString(w.SourceID) || snap.Total != len(snap.Chapters) ||
		snap.Total > MaxWatchInventory || snap.Chapters == nil || snap.Generation == "" || snap.Generation == "unknown" || !printable(snap.Generation, 128) || snap.ObservedAt.IsZero() {
		return "", ErrInvalidInput
	}
	var position int64
	remaining := MaxWatchInventoryBytes
	seen := map[int]bool{}
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	for _, ch := range snap.Chapters {
		remaining -= len(ch.ExternalID) + len(ch.Title)
		if ch.Number <= 0 || seen[ch.Number] || ch.ExternalID != strings.ToUpper(w.SourceID)+"/"+strconv.Itoa(ch.Number) ||
			ch.Position <= position || remaining < 0 || len(ch.Title) > 4096 || !utf8.ValidString(ch.Title) {
			return "", ErrSourceConflict
		}
		seen[ch.Number], position = true, ch.Position
		ch.SourceUpdatedAt = ch.SourceUpdatedAt.UTC()
		if err := encoder.Encode(ch); err != nil {
			return "", ErrInvalidInput
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// Without two complete, timed observations, only the producer's numeric
// generation sequence (or exact equality) proves a non-regressing read.
func advancesGeneration(previous, next string) bool {
	if previous == "" || previous == next {
		return true
	}
	a, ea := strconv.ParseUint(strings.TrimPrefix(previous, "g"), 10, 64)
	b, eb := strconv.ParseUint(strings.TrimPrefix(next, "g"), 10, 64)
	return ea == nil && eb == nil && strings.HasPrefix(previous, "g") && strings.HasPrefix(next, "g") && b > a
}

func checkInventoryHead(ctx context.Context, tx *sql.Tx, w WatchLink, snap WatchInventory, digest string) (bool, error) {
	var generation, stamp, prior string
	err := tx.QueryRowContext(ctx, `SELECT generation,observed_at,digest FROM watch_inventory_heads WHERE producer=? AND watch_id=?`, w.Producer, w.WatchID).Scan(&generation, &stamp, &prior)
	if errors.Is(err, sql.ErrNoRows) {
		if !advancesGeneration(w.Generation, snap.Generation) {
			return false, ErrRevisionConflict
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// The link may already carry a newer trusted observation than the
	// last fully materialized inventory. Check both, even for a replay.
	if generation != w.Generation && !advancesGeneration(w.Generation, snap.Generation) {
		return false, ErrRevisionConflict
	}
	previous, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil || snap.ObservedAt.Before(previous) {
		return false, ErrRevisionConflict
	}
	if generation == snap.Generation {
		if digest != prior || !snap.ObservedAt.Equal(previous) {
			return false, ErrSourceConflict
		}
		return true, nil
	}
	// Never turn a restored older catalog into deletions by relying on a
	// newer wall clock alone. The producer must catch up or be reconciled
	// explicitly. For opaque generations a clock tie is ambiguous.
	a, ea := strconv.ParseUint(strings.TrimPrefix(generation, "g"), 10, 64)
	b, eb := strconv.ParseUint(strings.TrimPrefix(snap.Generation, "g"), 10, 64)
	if ea == nil && strings.HasPrefix(generation, "g") {
		if eb != nil || !strings.HasPrefix(snap.Generation, "g") || b <= a {
			return false, ErrRevisionConflict
		}
	} else if snap.ObservedAt.Equal(previous) {
		return false, ErrRevisionConflict
	}
	return false, nil
}

// ApplyWatchInventory commits a complete external observation, its changes,
// stable aliases and the local checkpoint together. Neither source bytes nor
// the current published revision can be removed by discovery.
func (s *Store) ApplyWatchInventory(ctx context.Context, expected WatchLink, grant string, snap WatchInventory) (InventoryDelta, error) {
	var empty InventoryDelta
	digest, err := validateSnapshot(expected, snap)
	if err != nil {
		return empty, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return empty, err
	}
	source, currentGrant, err := inventoryGrant(ctx, tx, w)
	if err != nil {
		return empty, err
	}
	if currentGrant != grant || grant == "" {
		return empty, ErrSourceConflict
	}
	replay, err := checkInventoryHead(ctx, tx, w, snap, digest)
	if err != nil {
		return empty, err
	}
	if replay && w.Generation == snap.Generation {
		return InventoryDelta{Link: w}, nil
	}
	delta := InventoryDelta{Applied: !replay}
	if !replay {
		if err := projectInventory(ctx, tx, source, w, snap, &delta); err != nil {
			return empty, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO watch_inventory_heads(producer,watch_id,generation,observed_at,item_count,digest)
 VALUES(?,?,?,?,?,?) ON CONFLICT (producer,watch_id) DO UPDATE SET generation=excluded.generation,
 observed_at=excluded.observed_at,item_count=excluded.item_count,digest=excluded.digest`,
			w.Producer, w.WatchID, snap.Generation, snap.ObservedAt.UTC().Format(time.RFC3339Nano), snap.Total, digest)
		if err != nil {
			return empty, err
		}
	}
	w.Generation = snap.Generation
	delta.Link, err = saveWatch(ctx, tx, w)
	if err != nil {
		return empty, err
	}
	return delta, nil
}
