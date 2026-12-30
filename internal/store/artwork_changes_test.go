package store

import (
	"context"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestArtworkHistoryAtomic(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx, now := context.Background(), workTestNow()
	w, err := db.CreateWork(ctx, now, []TitleInput{{Text: "Test", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	ed, err := db.AddEdition(ctx, now, w.ID, w.Revision, EditionInput{Kind: domain.KindBook})
	if err != nil {
		t.Fatal(err)
	}
	in := ArtworkInput{WorkID: w.ID, EditionID: &ed.ID, Provider: "manual", ExternalID: "1", Title: "Test", SourceURL: "https://example.org/book", AttributionURL: "https://example.org", Kind: "book", LocalRef: "local", MIMEType: "image/jpeg", ByteSize: 1, Provenance: "manual"}
	first, err := db.SaveArtwork(ctx, in, now, false)
	if err != nil {
		t.Fatal(err)
	}
	in.ExternalID = "2"
	second, err := db.SaveArtwork(ctx, in, now, true)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	check := func(query string, want int, args ...any) {
		t.Helper()
		if err := db.DB().QueryRow(query, args...).Scan(&n); err != nil || n != want {
			t.Fatalf("%s got %d want %d err=%v", query, n, want, err)
		}
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.DB().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	check("SELECT count(*) FROM change_log WHERE operation='cover_selected' AND before_id=? AND after_id=? AND edition_id=? AND before_revision=after_revision", 1, first.ID, second.ID, ed.ID)
	exec("CREATE TRIGGER fault BEFORE INSERT ON change_log BEGIN SELECT RAISE(ABORT,'test'); END")
	if _, err = db.SaveArtwork(ctx, in, now, true); err == nil {
		t.Fatal("unlogged replacement")
	}
	if err = db.RetireArtwork(ctx, second.ID, "private", now); err == nil {
		t.Fatal("unlogged retirement")
	}
	check("SELECT count(*) FROM work_artwork WHERE id=? AND retired_at IS NULL", 1, second.ID)
	exec("DROP TRIGGER fault")
	if err = db.RetireArtwork(ctx, second.ID, "private", now); err != nil {
		t.Fatal(err)
	}
	check("SELECT count(*) FROM change_log WHERE operation='cover_retired' AND before_id=? AND after_id IS NULL", 1, second.ID)
	w, err = db.GetWork(ctx, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	alias := TitleInput{Text: "Test alias", Kind: domain.TitleLocalized, Provenance: "shikimori:7"}
	anchor := CatalogLink{Kind: "novel", ExternalID: "7", Title: "Test", URL: "https://shikimori.io/ranobe/7", Anchor: true}
	anime := CatalogLink{Kind: "anime", ExternalID: "8", Title: "Test", URL: "https://shikimori.io/animes/8"}
	save := func() (CatalogChanges, error) {
		return db.SaveBookCatalog(ctx, w.ID, w.Revision, []TitleInput{alias, alias}, []CatalogLink{anchor, anime, anime}, &in, now)
	}
	exec("CREATE TRIGGER fault BEFORE INSERT ON discovery_links BEGIN SELECT RAISE(ABORT,'test'); END")
	if _, err = save(); err == nil {
		t.Fatal("unlogged discovery")
	}
	check("SELECT count(*) FROM work_titles WHERE work_id=?", 1, w.ID)
	check("SELECT count(*) FROM work_catalog_links", 0)
	check("SELECT count(*) FROM work_artwork WHERE retired_at IS NULL", 0)
	exec("DROP TRIGGER fault")
	if result, err := save(); err != nil || result != (CatalogChanges{Titles: 1, Links: 2, Cover: true}) {
		t.Fatal(result, err)
	}
	w, err = db.GetWork(ctx, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := save(); err != nil || result != (CatalogChanges{}) {
		t.Fatal(result, err)
	}
	check("SELECT count(*) FROM change_log l JOIN work_artwork a ON l.after_id=a.id WHERE l.operation='catalog_discovered' AND l.outcome='applied' AND a.selected_by_user=0", 1)
	check("SELECT count(*) FROM catalog_title_changes c JOIN change_log l USING(seq) JOIN work_titles t ON t.id=c.title_id WHERE l.operation='catalog_discovered' AND t.text='Test alias'", 1)
	check("SELECT count(*) FROM discovery_links", 2)
	for _, q := range []string{"INSERT OR REPLACE INTO discovery_links SELECT * FROM discovery_links", "UPDATE discovery_links SET kind='anime'", "DELETE FROM discovery_links"} {
		if _, err := db.DB().Exec(q); err == nil {
			t.Fatal(q)
		}
	}
}
