package artwork

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestCatalogRequiresExactNovel(t *testing.T) {
	var rows []shikiResult
	if err := json.Unmarshal([]byte(`[{"id":"25","kind":"light_novel","url":"https://shikimori.io/ranobe/25-a","japanese":"魔法の物語 ～世界～","name":"Magic","russian":"Магия","related":[{"relationKind":"other","anime":{"id":"8","name":"Other","url":"https://shikimori.io/animes/8"}},{"relationKind":"adaptation","anime":{"id":"7","name":"Bad","url":"https://example.org/animes/7"}},{"relationKind":"adaptation","manga":{"id":"6","name":"Comic","kind":"manga","url":"https://shikimori.io/mangas/6"}}]}, {"id":"6","kind":"manga","url":"https://shikimori.io/mangas/6","name":"Comic","japanese":"魔法の物語 ～世界～","english":"Magic Realm","related":[{"relationKind":"adaptation","anime":{"id":"5","name":"Series","japanese":"魔法の物語 ～世界～","url":"https://shikimori.io/animes/5"}}]}]`), &rows); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"【アニメ化決定！】魔法の物語〜世界〜【WEB版】", "магия", "MAGIC"} {
		hit, ambiguous := matchNovel(rows, []string{title})
		if hit == nil || ambiguous {
			t.Fatal(title)
		}
		names, links := catalogMetadata(hit, rows)
		if len(names) != 4 || names[3].Text != "Magic Realm" || len(links) != 3 || links[1].ExternalID != "6" || links[2].ExternalID != "5" {
			t.Fatal(names, links)
		}
	}
	for _, names := range [][]string{{"魔法の物語"}, {"Comic"}, {"Магия", "違う物語"}, {"Magic II"}} {
		if hit, _ := matchNovel(rows, names); hit != nil {
			t.Fatal("false positive", names)
		}
	}
	anime := rows[1].Related[0].Anime
	anime.Japanese = "魔法"
	anime.Russian, rows[1].Russian = "Магия", "Магия"
	if _, links := catalogMetadata(&rows[0], rows); len(links) != 2 {
		t.Fatal("one localized match is insufficient")
	}
	anime.English = rows[1].English
	if _, links := catalogMetadata(&rows[0], rows); len(links) != 3 {
		t.Fatal("missed an adaptation with two corroborating titles")
	}
	second := rows[0]
	second.ID = "26"
	second.URL = ""
	for _, hits := range [][]shikiResult{{second, rows[0]}, {rows[0], second}} {
		if hit, ambiguous := matchNovel(hits, []string{"Магия"}); !ambiguous || hit != nil {
			t.Fatal("invalid URL hid another matching novel")
		}
	}
	rows[1].ID = "99"
	if names, links := catalogMetadata(&rows[0], rows); len(links) != 2 || len(names) != 3 {
		t.Fatal("borrowed metadata from a manga with the wrong ID")
	}
	second.URL = "https://shikimori.io/ranobe/26"
	if hit, ambiguous := matchNovel(append(rows, second), []string{"Магия"}); !ambiguous || hit != nil {
		t.Fatal("ambiguous match")
	}
	if qs := catalogQueries([]string{"魔法の物語～世界～", "Magic", "Магия", "more"}); len(qs) != 3 {
		t.Fatal(qs)
	}
}

func TestDiscoverBook(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.OpenForMaintenance(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.RunMigrations(db.DB()); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cache, err := NewCache(dir, 1<<20, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	img := tinyJPEG(t)
	client, _, base := testClientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cover" {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(img)
			return
		}
		var req struct{ Variables struct{ Q string } }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req.Variables.Q == "offline" {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":{"mangas":[{"id":"7","name":"Hana","japanese":"花","english":"Flower","russian":"Цветок","url":"https://shikimori.io/ranobe/7-hana","kind":"light_novel","poster":{"previewUrl":"https://%s/thumb.webp","originalUrl":"https://%s/cover"}}]}}`, r.Host, r.Host)
	}))
	svc := NewService(db, NewRegistry(&shikimoriProvider{client: client, baseURL: base, kind: KindBook}), client, cache)
	for _, test := range []struct {
		name, status string
		skip         bool
	}{{"Цветок", "matched", false}, {"花", "matched", true}, {"Hana II", "not_found", false}, {"offline", "", false}} {
		w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: test.name, Kind: domain.TitleOriginal, Provenance: "manual"}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.AddEdition(ctx, time.Now(), w.ID, w.Revision, store.EditionInput{Kind: domain.KindWebNovel}); err != nil {
			t.Fatal(err)
		}
		res, err := svc.DiscoverBook(ctx, w.ID, test.skip)
		if (err != nil) != (test.status == "") || res.Status != test.status {
			t.Fatalf("%s %+v %v", test.name, res, err)
		}
		after, err := db.GetWork(ctx, w.ID)
		if err != nil {
			t.Fatal(err)
		}
		if test.status == "matched" {
			if res.Titles != 3 || res.Links != 1 || res.Cover == test.skip {
				t.Fatal(res)
			}
			art, err := db.ArtworkForWorks(ctx, []string{w.ID})
			if err != nil || art[w.ID].SelectedByUser || (len(art) > 0) == test.skip {
				t.Fatal(art, err)
			}
		} else if len(after.Titles) != 1 {
			t.Fatal("mutated unmatched work")
		}
	}
}
