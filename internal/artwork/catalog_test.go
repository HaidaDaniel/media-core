package artwork

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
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

func TestCoverRetryAndEviction(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.OpenForMaintenance(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = store.RunMigrations(db.DB()); err != nil {
		t.Fatal(err)
	}
	w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: "Test", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	data := tinyJPEG(t)
	size := int64(len(data) + 1)
	cache, err := NewCache(dir, size*2, size)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(db, NewRegistry(), newSafeClient("test"), cache)
	var first, last store.ArtworkRecord
	var retry string
	for i := 0; i < 3; i++ {
		c := ScoredCandidate{Provider: "kitsu", ExternalID: "7", Title: "Test", Kind: string(KindBook), SourceURL: "https://kitsu.io/7", AttributionURL: "https://kitsu.io/"}
		token := svc.previews.Put(c, append(append([]byte{}, data...), byte(i)), "image/jpeg", time.Now())
		art, err := svc.Select(ctx, w.ID, "", token, i != 0)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = art
		}
		if i == 1 {
			retry = token
		}
		last = art
	}
	if _, err = svc.Select(ctx, w.ID, "", retry, true); err == nil {
		t.Error("old response replaced current cover")
	}
	if _, _, err = cache.Open(first.LocalRef); !os.IsNotExist(err) {
		t.Errorf("first cover still present: %v", err)
	}
	n, total, err := cache.Stats()
	if err != nil || n != 2 || total != size*2 {
		t.Errorf("cache files=%d bytes=%d want %d %v", n, total, 2*size, err)
	}
	active, err := db.ArtworkForWorks(ctx, []string{w.ID})
	if err != nil || active[w.ID].ID != last.ID {
		t.Error("wrong current selection", err)
	}
	if _, _, err = svc.ClearCache(); err != nil {
		t.Fatal(err)
	}
	if err = db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='cover_selected' AND undo='unavailable'").Scan(&n); err != nil || n != 3 {
		t.Fatalf("logged=%d %v", n, err)
	}
	t.Logf("3 selections, oldest evicted, retained bytes before clear %d, stale replay rejected", total)
}

func TestDelayedPoster(t *testing.T) {
	for _, mode := range []string{"manual", "unavailable", "ambiguous"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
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
			entered, release := make(chan struct{}), make(chan struct{})
			client, _, base := testClientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/cover" {
					if mode != "manual" {
						w.WriteHeader(503)
						return
					}
					close(entered)
					select {
					case <-release:
					case <-r.Context().Done():
						return
					}
					w.Header().Set("Content-Type", "image/jpeg")
					w.Write(img)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				extra := ""
				if mode == "ambiguous" {
					extra = `,{"id":"8","name":"Hana","japanese":"花","kind":"light_novel","url":"https://shikimori.io/ranobe/8"}`
				}
				fmt.Fprintf(w, `{"data":{"mangas":[{"id":"7","name":"Hana","japanese":"花","english":"Flower","russian":"Цветок","url":"https://shikimori.io/ranobe/7-hana","kind":"light_novel","poster":{"originalUrl":"https://%s/cover"}}%s]}}`, r.Host, extra)
			}))
			svc := NewService(db, NewRegistry(&shikimoriProvider{client: client, baseURL: base, kind: KindBook}), client, cache)
			w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: "花", Kind: domain.TitleOriginal, Provenance: "manual"}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = db.AddEdition(ctx, time.Now(), w.ID, w.Revision, store.EditionInput{Kind: domain.KindWebNovel}); err != nil {
				t.Fatal(err)
			}
			var result CatalogResult
			var lookupErr error
			done := make(chan struct{})
			go func() { defer close(done); result, lookupErr = svc.DiscoverBook(ctx, w.ID, false) }()
			var manual store.ArtworkRecord
			if mode == "manual" {
				select {
				case <-entered:
				case <-done:
					t.Fatal(result, lookupErr)
				case <-time.After(5 * time.Second):
					close(release)
					t.Fatal("poster request missing")
				}
				token := svc.previews.Put(ScoredCandidate{Provider: "kitsu", ExternalID: "1", Title: "Hana", Kind: string(KindBook), SourceURL: "https://kitsu.io/1", AttributionURL: "https://kitsu.io/"}, img, "image/jpeg", time.Now())
				manual, err = svc.Select(ctx, w.ID, "", token, false)
				close(release)
			}
			<-done
			if err != nil || lookupErr != nil {
				t.Fatal(err, lookupErr)
			}
			var events int
			if err = db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='catalog_discovered'").Scan(&events); err != nil {
				t.Fatal(err)
			}
			if mode == "ambiguous" {
				if events != 0 || result.Status != "ambiguous" {
					t.Fatal(events, result)
				}
				return
			}
			if events != 1 || !result.Partial || result.Cover || result.Titles != 3 || result.Links != 1 {
				t.Fatal(events, result)
			}
			var outcome string
			if err = db.DB().QueryRow("SELECT outcome FROM change_log WHERE operation='catalog_discovered' AND after_id IS NULL").Scan(&outcome); err != nil || outcome != "partial" {
				t.Fatal(outcome, err)
			}
			active, err := db.ArtworkForWorks(ctx, []string{w.ID})
			if err != nil || active[w.ID].ID != manual.ID {
				t.Fatal("unexpected automatic cover", err)
			}
			t.Logf("outcome=%s titles=%d links=%d automatic=%t manual=%t", outcome, result.Titles, result.Links, result.Cover, manual.SelectedByUser)
		})
	}
}
func TestCappedDiscovery(t *testing.T) {
	ctx := context.Background()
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
	var edges []string
	for i := 1; i <= 16; i++ {
		edges = append(edges, fmt.Sprintf(`{"relationKind":"adaptation","anime":{"id":"%d","name":"Series %d","url":"https://shikimori.io/animes/%d"}}`, i, i, i))
	}
	client, _, base := testClientFor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":{"mangas":[{"id":"7","name":"Hana","japanese":"花","kind":"light_novel","url":"https://shikimori.io/ranobe/7","related":[%s]}]}}`, strings.Join(edges, ","))
	}))
	svc := NewService(db, NewRegistry(&shikimoriProvider{client: client, baseURL: base, kind: KindBook}), client, cache)
	w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: "花", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.AddEdition(ctx, time.Now(), w.ID, w.Revision, store.EditionInput{Kind: domain.KindWebNovel}); err != nil {
		t.Fatal(err)
	}
	result, err := svc.DiscoverBook(ctx, w.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	var outcome string
	var links int
	if err = db.DB().QueryRow("SELECT outcome, count(*) FROM change_log JOIN discovery_links USING(seq) WHERE operation='catalog_discovered' GROUP BY outcome").Scan(&outcome, &links); err != nil {
		t.Fatal(err)
	}
	t.Logf("provider links=17 (anchor + 16 valid adaptations), inserted=%d, response=%+v, history=%s", links, result, outcome)
	if links != 16 || outcome != "partial" || !result.Partial {
		t.Error("link cap omitted one valid adaptation without flagging partial completion")
	}
}
func TestReview203aPostClearReplay(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.OpenForMaintenance(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = store.RunMigrations(db.DB()); err != nil {
		t.Fatal(err)
	}
	w, err := db.CreateWork(ctx, time.Now(), []store.TitleInput{{Text: "Test", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	img := tinyJPEG(t)
	size := int64(len(img) + 1)
	cache, err := NewCache(dir, 2*size, size)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(db, NewRegistry(), newSafeClient("test"), cache)
	var old string
	var last store.ArtworkRecord
	for i := 0; i < 3; i++ {
		c := ScoredCandidate{Provider: "kitsu", ExternalID: "7", Title: "Test", Kind: string(KindBook), SourceURL: "https://kitsu.io/7", AttributionURL: "https://kitsu.io/"}
		token := svc.previews.Put(c, append(append([]byte{}, img...), byte(i)), "image/jpeg", time.Now())
		last, err = svc.Select(ctx, w.ID, "", token, i > 0)
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			old = token
		}
	}
	if n, total, err := svc.ClearCache(); err != nil || n != 2 || total != size*2 {
		t.Fatal(n, total, err)
	}
	if _, err = svc.Select(ctx, w.ID, "", old, true); err != ErrUnknownPreview {
		t.Fatal(err)
	}
	if n, total, err := cache.Stats(); err != nil || n != 0 || total != 0 {
		t.Fatal(n, total, err)
	}
	active, err := db.ArtworkForWorks(ctx, []string{w.ID})
	if err != nil || active[w.ID].ID != last.ID {
		t.Fatal(err)
	}
	var count int
	if err = db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='cover_selected' AND undo='unavailable'").Scan(&count); err != nil || count != 3 {
		t.Fatal(count, err)
	}
	t.Log("After explicit clear: 0 files/0 bytes, rejected stale replay, latest selection active, 3 events without direct undo")
}
