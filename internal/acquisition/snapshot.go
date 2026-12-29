package acquisition

import (
	"context"
	"errors"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

// WatchInventoryReader is the inventory operation on watcher.Client.
// Neither an event count nor a source URL is an alternate inventory.
type WatchInventoryReader interface {
	Inventory(context.Context, watcher.Binding, string, string, int) (watcher.InventoryPage, error)
}

const inventoryPageSize = 100
const inventoryPageBudget = library.MaxWatchInventory / inventoryPageSize

// ReconcileWatch never downloads content or changes the event cursor.
// Discard a mixed read in its entirety. One restart is allowed within
// the caller's deadline. A busy producer can wait for the next tick.
func (e *Engine) ReconcileWatch(ctx context.Context, client WatchInventoryReader, expected library.WatchLink) (library.InventoryDelta, error) {
	var empty library.InventoryDelta
	if client == nil || expected.Provider != "narou" || expected.Producer != importer.DefaultNamespace {
		return empty, library.ErrInvalidInput
	}
	grant, err := e.lib.WatchInventoryGrant(ctx, expected)
	if err != nil {
		return empty, err
	}
	binding := watcher.Binding{WatchID: expected.WatchID, PublicationID: expected.PublicationID, SourceID: expected.RemoteSourceID, Reference: "ncode:" + strings.ToUpper(expected.SourceID)}
	for attempt := 0; attempt < 2; attempt++ {
		snapshot, err := ReadWatchSnapshot(ctx, client, binding, expected.SourceID)
		if errors.Is(err, watcher.Stale) || errors.Is(err, watcher.CursorLost) {
			continue
		}
		if err != nil {
			return empty, err
		}
		return e.lib.ApplyWatchInventory(ctx, expected, grant, snapshot)
	}
	return empty, watcher.Stale
}

// ReadWatchSnapshot reads one consistent inventory without persisting it,
// changing a cursor or triggering a scan.
func ReadWatchSnapshot(ctx context.Context, client WatchInventoryReader, b watcher.Binding, book string) (library.WatchInventory, error) {
	var snap library.WatchInventory
	var empty library.WatchInventory
	after := ""
	seen := map[string]bool{}
	remainingBytes := library.MaxWatchInventoryBytes
	for page := 0; page < inventoryPageBudget; page++ {
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		p, err := client.Inventory(ctx, b, after, snap.Generation, inventoryPageSize)
		if err != nil {
			return empty, err
		}
		if p.Binding != b || p.Schema != "1.0" || p.Canonical != "narou/"+book || p.Total == nil || *p.Total < 0 ||
			*p.Total > library.MaxWatchInventory || p.Next == nil || len(*p.Next) > 1024 || p.Items == nil || len(p.Items) > inventoryPageSize {
			return empty, watcher.Malformed
		}
		if p.Complete == nil || !*p.Complete || p.Observed == nil || p.Observed.IsZero() || p.Generation == "" || p.Generation == "unknown" {
			return empty, watcher.Partial
		}
		if page == 0 {
			snap.Generation = p.Generation
			snap.ObservedAt = p.Observed.UTC()
			snap.Total = int(*p.Total)
			snap.Chapters = make([]library.InventoryChapter, 0, snap.Total)
		} else if p.Generation != snap.Generation || !p.Observed.Equal(snap.ObservedAt) || int(*p.Total) != snap.Total {
			return empty, watcher.Stale
		}
		for _, item := range p.Items {
			if item.Kind != "chapter" || item.Number == nil || *item.Number < 1 || int64(int(*item.Number)) != *item.Number || item.Removed == nil {
				return empty, library.ErrSourceConflict
			}
			ch := library.InventoryChapter{ExternalID: item.ExternalID, Position: item.Order, Number: int(*item.Number), Removed: *item.Removed}
			if item.Title != nil {
				ch.Title = *item.Title
			}
			if item.Updated != nil {
				ch.SourceUpdatedAt = item.Updated.UTC()
			}
			remainingBytes -= len(ch.ExternalID) + len(ch.Title)
			if remainingBytes < 0 || len(snap.Chapters) >= snap.Total {
				return empty, watcher.Malformed
			}
			snap.Chapters = append(snap.Chapters, ch)
		}
		after = *p.Next
		if after == "" {
			if len(snap.Chapters) != snap.Total {
				return empty, watcher.Partial
			}
			snap.Complete = true
			return snap, nil
		}
		if seen[after] || len(p.Items) == 0 || len(snap.Chapters) >= snap.Total {
			return empty, watcher.Malformed
		}
		seen[after] = true
	}
	return empty, watcher.Partial
}
