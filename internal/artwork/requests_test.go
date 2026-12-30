package artwork

import (
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestArtworkDiscoveryReceipt(t *testing.T) {
	for _, mode := range []string{"matched", "skip", "ambiguous", "manual", "offline"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			dir := t.TempDir()
			db, err := store.OpenForMaintenance(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = store.RunMigrations(db.DB()); err != nil {
				t.Fatal(err)
			}
			cache, err := NewCache(dir, 1<<20, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			img := tinyJPEG(t)
			var calls atomic.Int32
			var other *Service
			var work string
			var manual atomic.Value
			client, _, base := testClientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if mode == "offline" && calls.Load() == 1 {
					w.WriteHeader(503)
					return
				}
				if r.URL.Path == "/cover" {
					if mode == "manual" {
						token := other.previews.Put(ScoredCandidate{Provider: "kitsu", ExternalID: "7", Title: "Test", Kind: "book", SourceURL: "https://kitsu.io/7", AttributionURL: "https://kitsu.io/"}, img, "image/jpeg", time.Now())
						rec, e := other.Select(ctx, work, "", token, false)
						if e != nil {
							t.Error(e)
						}
						manual.Store(rec.ID)
					}
					w.Header().Set("Content-Type", "image/jpeg")
					w.Write(img)
					return
				}
				extra := ""
				if mode == "ambiguous" {
					extra = `,{"id":"8","name":"Hana","japanese":"花","kind":"light_novel","url":"https://shikimori.io/ranobe/8"}`
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"data":{"mangas":[{"id":"7","name":"Hana","japanese":"花","english":"Flower","russian":"Цветок","url":"https://shikimori.io/ranobe/7-hana","kind":"light_novel","related":[{"relationKind":"adaptation","anime":{"id":"12","name":"Flower","url":"https://shikimori.io/animes/12"}}],"poster":{"originalUrl":"https://%s/cover"}}%s]}}`, r.Host, extra)
			}))
			svc := NewService(db, NewRegistry(&shikimoriProvider{client: client, baseURL: base, kind: KindBook}), client, cache)
			other = NewService(db, NewRegistry(), client, cache)
			w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: "花", Kind: domain.TitleOriginal, Provenance: "manual"}})
			if err != nil {
				t.Fatal(err)
			}
			work = w.ID
			if _, err = db.AddEdition(ctx, time.Now(), w.ID, w.Revision, store.EditionInput{Kind: domain.KindWebNovel}); err != nil {
				t.Fatal(err)
			}
			skip := mode == "skip"
			got, err := svc.DiscoverBookOnce(ctx, "catalog", work, skip)
			if mode == "offline" {
				if !errors.Is(err, ErrUpstream) {
					t.Fatal(err)
				}
				if _, err = svc.DiscoverBookOnce(ctx, "catalog", work, skip); !errors.Is(err, ErrUpstream) {
					t.Fatal("offline retry changed", err)
				}
				if _, err = svc.DiscoverBookOnce(ctx, "catalog", work, !skip); !errors.Is(err, ErrRequestConflict) || calls.Load() != 1 {
					t.Fatal("changed retry", err, calls.Load())
				}
				saved, err := db.GetWork(ctx, work)
				if err != nil || len(saved.Titles) != 1 {
					t.Fatal(saved, err)
				}
				fresh, err := svc.DiscoverBookOnce(ctx, "fresh", work, skip)
				if err != nil || !fresh.Cover {
					t.Fatal("fresh lookup after recovery", err, fresh)
				}
				t.Log("offline retry calls=1 no write, fresh lookup matched")
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			n := calls.Load()
			repeat, err := other.DiscoverBookOnce(ctx, "catalog", work, skip)
			if err != nil || repeat.CatalogChanges != got.CatalogChanges || repeat.Status != got.Status || calls.Load() != n {
				t.Fatal(got, repeat, err)
			}
			if _, err = other.DiscoverBookOnce(ctx, "catalog", work, !skip); !errors.Is(err, ErrRequestConflict) {
				t.Fatal(err)
			}
			if mode == "ambiguous" {
				if len(repeat.Candidates) != 2 || got.Status != "ambiguous" || got.Cover {
					t.Fatal(repeat)
				}
				return
			}
			if got.Status != "matched" || got.Cover != (mode == "matched") || got.Partial != (mode == "manual") || got.Links != 2 || got.Titles != 3 {
				t.Fatal(got)
			}
			after, err := db.GetWork(ctx, work)
			if err != nil {
				t.Fatal(err)
			}
			names := map[string]bool{}
			for _, title := range after.Titles {
				names[title.Text] = true
			}
			if !names["Flower"] || !names["Цветок"] || !names["花"] {
				t.Fatal(names)
			}
			if mode == "manual" {
				active, err := db.ArtworkForWorks(ctx, []string{work})
				if err != nil || manual.Load() == nil || active[work].ID != manual.Load() {
					t.Fatal(err)
				}
			}
			var count int
			if err = db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='catalog_discovered'").Scan(&count); err != nil || count != 1 {
				t.Fatal(count, err)
			}
			t.Log(mode, got, "events", count)
		})
	}
}
