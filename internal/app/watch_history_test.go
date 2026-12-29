package app

import (
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestLatestChapter(t *testing.T) {
	rows := []library.InventoryChapter{
		{ExternalID: "a", Number: 2, Position: 1},
		{ExternalID: "b", Number: 41, Position: 2, Title: "Extra"},
		{ExternalID: "c", Number: 43, Position: 3, Removed: true},
	}
	snap := library.WatchInventory{Chapters: rows, Total: 3, ObservedAt: time.Now(), Complete: true}
	if ch := latestChapter(snap); ch == nil || ch.Number != 41 || ch.Title != "Extra" {
		t.Fatal(ch)
	}
	for _, f := range []func(*library.WatchInventory){
		func(s *library.WatchInventory) { s.Complete = false },
		func(s *library.WatchInventory) { s.Total = 4 },
		func(s *library.WatchInventory) { s.Chapters[1].ExternalID = "a" },
		func(s *library.WatchInventory) { s.Chapters[1].Position = 1 },
		func(s *library.WatchInventory) { s.Chapters[1].Number = 2 },
		func(s *library.WatchInventory) {
			for i := range s.Chapters {
				s.Chapters[i].Removed = true
			}
		},
	} {
		bad := snap
		bad.Chapters = append([]library.InventoryChapter(nil), rows...)
		f(&bad)
		if got := latestChapter(bad); got != nil {
			t.Fatal("unconfirmed result", got)
		}
	}
}
