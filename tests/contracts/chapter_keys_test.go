package contracts

import (
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestChapterKeyFetchBoundary(t *testing.T) {
	c := library.ChapterPlacement{Key: "stable", Number: 3, Kind: "chapter", Label: "3", ExternalID: "N1234A/3"}
	if n, ok := c.NarouNumber("n1234a"); !ok || n != 3 {
		t.Fatal("lost known alias")
	}
	for _, id := range []string{"", "N1234A/1.5", "N1234A/4", "N1234A/03", "N9999A/3", "extra-A"} {
		other := c
		other.ExternalID = id
		if _, ok := other.NarouNumber("n1234a"); ok {
			t.Fatalf("accepted %s", id)
		}
	}
	for _, kind := range []string{"fractional", "volume", "extra", "prologue", "epilogue", "unknown"} {
		c.Kind = kind
		if _, ok := c.NarouNumber("n1234a"); ok {
			t.Fatalf("accepted %s", kind)
		}
	}
}
