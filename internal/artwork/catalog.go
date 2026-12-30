package artwork

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

var announcement = regexp.MustCompile(`^【(?:アニメ[^】]*|書籍化[^】]*|コミカライズ[^】]*|完結済|完結)】`)
var editionSuffix = regexp.MustCompile(`(?i)(?:【(?:web版|改定版)】|（\s*web版\s*）)$`)
var shikiURL = regexp.MustCompile(`^https://shikimori\.io/(ranobe|mangas|animes)/[a-z]?([1-9][0-9]{0,11})(?:-[a-zA-Z0-9_-]+)?$`)

func cleanTitle(s string) string {
	s = announcement.ReplaceAllString(strings.TrimSpace(s), "")
	return strings.TrimSpace(editionSuffix.ReplaceAllString(s, ""))
}

// Short queries can help the provider locate a record. They are never
// compared as if they were saved names.
func catalogQueries(names []string) []string {
	var out, short []string
	for _, raw := range names {
		s := cleanTitle(raw)
		if s == "" || utf8.RuneCountInString(s) > 200 {
			continue
		}
		out = append(out, s)
		if i := strings.IndexAny(s, "～〜－"); i > 0 && utf8.RuneCountInString(s[:i]) >= 4 {
			short = append(short, strings.TrimSpace(s[:i]))
		}
	}
	out = dedupeStrings(append(out, short...))
	return out[:min(3, len(out))]
}

var subtitleMark = regexp.MustCompile(`\s*[~〜]\s*`)

func catalogKey(s string) string {
	return subtitleMark.ReplaceAllString(domain.SearchKey(cleanTitle(s)), "~")
}

func sameName(a, b string) bool {
	// Preserve punctuation inside names. Do not auto-match a prefix, slug
	// or approximate transliteration even if the cover picker ranks it highly.
	k := catalogKey(a)
	return k != "" && k == catalogKey(b)
}

func (m shikiMedia) matches(names []string) bool {
	var japanese, corroborated, exact bool
	for _, s := range names {
		if strings.ContainsFunc(s, func(r rune) bool {
			return unicode.In(r, unicode.Han, unicode.Katakana, unicode.Hiragana)
		}) {
			japanese = true
			if sameName(m.Japanese, s) {
				return true
			}
			// A web title may have a subtitle absent from print. Require
			// an independent full alias match in addition to the stem.
			stem := catalogKey(m.Japanese)
			if utf8.RuneCountInString(stem) >= 4 && strings.HasPrefix(catalogKey(s), stem+"~") {
				corroborated = true
			}
			continue
		}
		for _, n := range []string{m.Japanese, m.Russian, m.English, m.Name} {
			if sameName(n, s) {
				exact = true
			}
		}
	}
	return exact && (!japanese || corroborated)
}
func safeName(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 200 && !strings.ContainsFunc(s, unicode.IsControl)
}

func (m shikiMedia) link(kind string) (store.CatalogLink, bool) {
	parts := shikiURL.FindStringSubmatch(m.URL)
	if len(parts) == 0 || parts[2] != m.ID || len(m.URL) > 1024 || !safeName(m.Name) {
		return store.CatalogLink{}, false
	}
	switch kind {
	case "anime":
		if parts[1] != "animes" {
			return store.CatalogLink{}, false
		}
	case "manga":
		if m.Kind != "manga" || parts[1] != "mangas" {
			return store.CatalogLink{}, false
		}
	case "novel", "light_novel":
		if !m.isNovel() || parts[1] != "ranobe" {
			return store.CatalogLink{}, false
		}
	default:
		return store.CatalogLink{}, false
	}
	title := m.Russian
	if !safeName(title) {
		title = m.Name
	}
	return store.CatalogLink{Kind: kind, ExternalID: m.ID, Title: title, URL: m.URL}, true
}

type CatalogResult struct {
	Candidates []store.CatalogLink `json:"candidates,omitempty"`
	Status     string              `json:"status"`
	store.CatalogChanges
}

// Accept only a single exact novel. A second media record can contribute
// metadata only through an explicit adaptation edge to this same book.
func matchNovel(rows []shikiResult, names []string) (*shikiResult, bool) {
	var match *shikiResult
	var first *shikiResult
	for i := range rows {
		item := &rows[i]
		if !item.isNovel() || !item.matches(names) {
			continue
		}
		// A missing or malformed link cannot disambiguate two exact hits.
		if first != nil && (item.ID != first.ID || item.Kind != first.Kind) {
			return nil, true
		}
		first = item
		if _, ok := item.link(item.Kind); ok {
			match = item
		}
	}
	return match, false
}

func catalogMetadata(hit *shikiResult, rows []shikiResult) ([]store.TitleInput, []store.CatalogLink) {
	main, _ := hit.link(hit.Kind)
	main.Anchor = true
	links := []store.CatalogLink{main}
	var names []store.TitleInput
	addName := func(value, lang string, kind domain.TitleKind, source string) {
		if safeName(value) {
			names = append(names, store.TitleInput{Text: strings.TrimSpace(value), Language: &lang, Kind: kind, Provenance: "shikimori:" + source})
		}
	}
	addName(hit.Russian, "ru", domain.TitleLocalized, hit.URL)
	addName(hit.English, "en", domain.TitleLocalized, hit.URL)
	addName(hit.Japanese, "ja", domain.TitleAlias, hit.URL)
	addName(hit.Name, "ja-Latn", domain.TitleRomanized, hit.URL)
	seen := map[string]bool{}
	// Carry one extra distinct key to the transaction so it can distinguish
	// a truncated response from exactly MaxCatalogLinks stored links.
	keys := map[[2]string]bool{}
	add := func(m *shikiMedia, kind string) {
		if m == nil || len(links) > store.MaxCatalogLinks {
			return
		}
		l, ok := m.link(kind)
		key := [2]string{l.Kind, l.ExternalID}
		if ok && !keys[key] {
			keys[key] = true
			if len(links) < store.MaxCatalogLinks {
				seen[l.URL] = true
			}
			links = append(links, l)
		}
	}
	for _, edge := range hit.Related {
		if edge.RelationKind != "adaptation" {
			continue
		}
		add(edge.Anime, "anime")
		add(edge.Manga, "manga")
	}
	// Some catalogs list the anime only on the linked manga. Require the
	// identical original title as well as the edge, even for a title fallback.
	for _, row := range rows {
		if _, valid := row.link("manga"); !valid || !seen[row.URL] || !sameName(row.Japanese, hit.Japanese) {
			continue
		}
		if hit.English == "" {
			addName(row.English, "en", domain.TitleLocalized, row.URL)
		}
		if hit.Russian == "" {
			addName(row.Russian, "ru", domain.TitleLocalized, row.URL)
		}
		for _, edge := range row.Related {
			anime := edge.Anime
			if edge.RelationKind != "adaptation" || anime == nil {
				continue
			}
			// An adaptation may have a shorter original title. In that
			// case require both localized titles on the linked manga.
			if sameName(anime.Japanese, hit.Japanese) ||
				(sameName(anime.Russian, row.Russian) && sameName(anime.English, row.English)) {
				add(anime, "anime")
			}
		}
	}
	return names, links
}

// DiscoverBook runs only for a saved book and only from a session mutation.
// The provider sees titles only. Network failures cannot roll back creation.
func (s *Service) DiscoverBook(ctx context.Context, workID string, skipCover bool) (CatalogResult, error) {
	return s.discoverBook(ctx, workID, skipCover, nil)
}

func (s *Service) discoverBook(ctx context.Context, workID string, skipCover bool, journal *store.JournalInput) (CatalogResult, error) {
	var out CatalogResult
	w, err := s.db.GetWork(ctx, workID)
	if err != nil {
		return out, err
	}
	editions, err := s.db.ListEditions(ctx, workID)
	if err != nil {
		return out, err
	}
	book := false
	for _, e := range editions {
		k, _ := ParseKind(string(e.Kind))
		if e.ArchivedAt == nil && k == KindBook {
			book = true
		}
	}
	if !book || w.ArchivedAt != nil {
		return out, ErrInvalidInput
	}
	var p *shikimoriProvider
	for _, a := range s.registry.forKind(KindBook) {
		if shiki, ok := a.(*shikimoriProvider); ok {
			p = shiki
			break
		}
	}
	if p == nil {
		return out, ErrDisabled
	}
	var names []string
	for _, t := range w.Titles {
		if t.Preferred {
			names = append(names, t.Text)
		}
	}
	for _, t := range w.Titles {
		if !t.Preferred && !strings.HasPrefix(t.Provenance, "shikimori:") {
			names = append(names, t.Text)
		}
	}
	var rows []shikiResult
	for _, q := range catalogQueries(names) {
		found, err := p.lookup(ctx, q, searchLimit, true)
		if err != nil {
			return out, ErrUpstream
		}
		rows = append(rows, found...)
		hit, ambiguous := matchNovel(rows, names)
		if ambiguous {
			out.Status = "ambiguous"
			seen := map[string]bool{}
			for _, item := range rows {
				if !item.isNovel() || !item.matches(names) {
					continue
				}
				if link, ok := item.link(item.Kind); ok && !seen[link.URL] {
					seen[link.URL] = true
					out.Candidates = append(out.Candidates, link)
					if len(out.Candidates) == 5 {
						break
					}
				}
			}
			return out, nil
		}
		if hit != nil && sameName(hit.Japanese, q) {
			break
		}
	}
	hit, _ := matchNovel(rows, names)
	if hit != nil {
		titles, links := catalogMetadata(hit, rows)
		existing, err := s.db.ArtworkForWorks(ctx, []string{workID})
		if err != nil {
			return out, err
		}
		var res fetchResult
		_, hasCover := existing[workID]
		wantCover := !skipCover && !hasCover
		if wantCover && hit.image() != "" {
			// A missing or unsupported poster does not discard catalog metadata.
			res, _ = s.client.fetch(ctx, "shikimori-image", hit.image(), shikiHosts, maxImageBytes, "image/jpeg,image/png,image/gif")
		}
		s.selectMu.Lock()
		defer s.selectMu.Unlock()
		var cover *store.ArtworkInput
		if len(res.Body) > 0 {
			ref := Ref(p.ID(), fmt.Sprintf("%s#%x", hit.URL, sha256.Sum256(res.Body)))
			unlock, err := s.cache.LockSelections()
			if err != nil {
				return out, err
			}
			defer unlock()
			protected, err := s.db.AllLocalRefs(ctx)
			if err != nil {
				return out, err
			}
			keep := map[string]bool{}
			for _, r := range protected {
				keep[r] = true
			}
			if _, err := s.cache.Put(ref, res.Body, res.ContentType, keep); err == nil {
				cover = &store.ArtworkInput{Provider: p.ID(), ExternalID: hit.ID, Title: hit.Name, SourceURL: hit.URL, AttributionURL: p.AttributionURL(), Kind: string(KindBook), LocalRef: ref, MIMEType: res.ContentType, ByteSize: int64(len(res.Body)), Provenance: "catalog:shikimori"}
			}
		}
		out.Status = "matched"
		out.CatalogChanges, err = s.db.SaveDiscoveryJournaled(ctx, w.ID, w.Revision, titles, links, cover, wantCover, s.now(), journal)
		return out, err
	}
	return CatalogResult{Status: "not_found"}, nil
}
