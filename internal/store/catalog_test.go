package store

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestCatalogIsAdditive(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx, now := context.Background(), workTestNow()
	w, err := db.CreateWork(ctx, now, []TitleInput{{Text: "本", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	ed, err := db.AddEdition(ctx, now, w.ID, w.Revision, EditionInput{Kind: domain.KindLightNovel})
	if err != nil {
		t.Fatal(err)
	}
	names := []TitleInput{{Text: "Book", Kind: domain.TitleLocalized, Language: strPtr("en"), Provenance: "shikimori:7"}}
	links := []CatalogLink{{Kind: "light_novel", ExternalID: "7", URL: "https://shikimori.io/ranobe/7", Title: "Book", Anchor: true}}
	manual := ArtworkInput{WorkID: w.ID, EditionID: &ed.ID, Provider: "manual", ExternalID: "1", Title: "Book", SourceURL: "https://example.org/book", AttributionURL: "https://example.org", Kind: "book", LocalRef: "local", MIMEType: "image/jpeg", ByteSize: 1, Provenance: "manual"}
	art, err := db.SaveArtwork(ctx, manual, now, false)
	if err != nil {
		t.Fatal(err)
	}
	suggested := manual
	suggested.ExternalID = "2"
	if _, err = db.SaveBookCatalog(ctx, w.ID, w.Revision, names, links, &suggested, now); !errors.Is(err, ErrRevisionMismatch) {
		t.Fatal("stale", err)
	}
	w, err = db.GetWork(ctx, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := db.SaveBookCatalog(ctx, w.ID, w.Revision, names, links, &suggested, now)
	if err != nil || changes != (CatalogChanges{Titles: 1, Links: 1}) {
		t.Fatal(changes, err)
	}
	w, err = db.GetWork(ctx, w.ID)
	if err != nil || len(w.Titles) != 2 || !w.Titles[0].Preferred || w.Titles[1].Preferred {
		t.Fatal(w, err)
	}
	changes, err = db.SaveBookCatalog(ctx, w.ID, w.Revision, names, links, &suggested, now)
	if err != nil || changes != (CatalogChanges{}) {
		t.Fatal(changes, err)
	}
	links[0].ExternalID = "8"
	if _, err = db.SaveBookCatalog(ctx, w.ID, w.Revision, names, links, nil, now); !errors.Is(err, ErrRevisionMismatch) {
		t.Fatal("changed anchor", err)
	}
	before, err := db.ArtworkForWorks(ctx, []string{w.ID})
	if err != nil || before[w.ID].ID != art.ID || !before[w.ID].SelectedByUser {
		t.Fatal(before, err)
	}
	stored, err := db.CatalogLinks(ctx, w.ID)
	if err != nil || len(stored) != 1 || stored[0].ExternalID != "7" {
		t.Fatal(stored, err)
	}
	for round := 0; round < 2; round++ {
		batch := []CatalogLink{stored[0]}
		for i := 1; i < MaxCatalogLinks; i++ {
			id := strconv.Itoa(i + round)
			batch = append(batch, CatalogLink{Kind: "anime", ExternalID: id, Title: "Book", URL: "https://shikimori.io/animes/" + id})
		}
		w, err = db.GetWork(ctx, w.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.SaveBookCatalog(ctx, w.ID, w.Revision, nil, batch, nil, now); err != nil {
			t.Fatal(err)
		}
	}
	if stored, err = db.CatalogLinks(ctx, w.ID); err != nil || len(stored) != MaxCatalogLinks {
		t.Fatal("cumulative link count", len(stored), err)
	}
}
