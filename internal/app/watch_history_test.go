package app

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/watcher"
)

func TestLatestChapter(t *testing.T) {
	b := watcher.Binding{WatchID: "a", Reference: "ncode:N1234A"}
	now := time.Now()
	item := func(id string, n int64, removed bool) watcher.Item {
		return watcher.Item{Kind: "chapter", ExternalID: "N1234A/" + strconv.FormatInt(n, 10), Title: &id, Order: n, Number: &n, Removed: &removed}
	}
	check := func(change func(*watcher.InventoryPage)) (*LastChapter, bool) {
		done, next := "", "more"
		total := int64(3)
		complete := true
		return latestChapter(context.Background(), func(_ context.Context, got watcher.Binding, after, generation string, size int) (watcher.InventoryPage, error) {
			if got != b || size != 100 {
				t.Fatal(got, size)
			}
			p := watcher.InventoryPage{Binding: b, Generation: "g", Observed: &now, Complete: &complete, Total: &total}
			switch after {
			case "":
				if generation != "" {
					t.Fatal("unexpected generation")
				}
				p.Items = []watcher.Item{item("a", 2, false)}
				p.Next = &next
			case "more":
				if generation != "g" {
					t.Fatal("unpinned generation")
				}
				p.Items = []watcher.Item{item("extra", 41, false), item("removed", 43, true)}
				p.Next = &done
				change(&p)
			default:
				t.Fatal(after)
			}
			return p, nil
		}, b)
	}
	if ch, ok := check(func(*watcher.InventoryPage) {}); !ok || ch == nil || ch.Number != 41 || ch.Title != "extra" {
		t.Fatal(ch)
	}
	for _, f := range []func(*watcher.InventoryPage){
		func(p *watcher.InventoryPage) { p.Complete = new(false) },
		func(p *watcher.InventoryPage) { p.Total = new(int64(4)) },
		func(p *watcher.InventoryPage) { p.Generation = "g2" },
		func(p *watcher.InventoryPage) { p.Observed = new(now.Add(time.Minute)) },
		func(p *watcher.InventoryPage) { p.Items[0].ExternalID = "N9876B/41" },
		func(p *watcher.InventoryPage) { p.Items[0].ExternalID = "N1234A/40" },
		func(p *watcher.InventoryPage) { p.Items[1].ExternalID = "N9876B/43" },
		func(p *watcher.InventoryPage) { p.Items[1] = item("same", 41, true); p.Items[1].Order = 43 },
		func(p *watcher.InventoryPage) { p.Items[0].Title = new(strings.Repeat("a", 4097)) },
		func(p *watcher.InventoryPage) { p.Items[0].Order = 1 },
		func(p *watcher.InventoryPage) { p.Items[0].Number = new(int64(2)) },
		func(p *watcher.InventoryPage) { p.Items = p.Items[:1] },
		func(p *watcher.InventoryPage) { p.Next = new("more") },
	} {
		if got, ok := check(f); ok || got != nil {
			t.Fatal("unconfirmed result", got)
		}
	}
}
