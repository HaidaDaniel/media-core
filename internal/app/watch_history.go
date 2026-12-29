package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

type Subscription struct {
	Removed *time.Time `json:"removed_at,omitempty"`
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	Source  string     `json:"source"`
	WorkID  string     `json:"work_id,omitempty"`
	Enabled bool       `json:"enabled"`
	Checked *time.Time `json:"checked_at"`
	Next    *time.Time `json:"next_at"`
	Failed  bool       `json:"failed"`
}
type WatchOverview struct {
	Items     []Subscription  `json:"items"`
	Total     int             `json:"total"`
	Truncated bool            `json:"truncated"`
	Issue     watcher.Failure `json:"issue,omitempty"`
}

func (s *Service) WatchOverview(ctx context.Context, c *watcher.Client) (WatchOverview, error) {
	out := WatchOverview{Items: []Subscription{}}
	if c == nil {
		out.Issue = watcher.Disabled
		return out, nil
	}
	page, err := c.List(ctx)
	if err != nil {
		out.Issue = watchFailure(err)
		return out, nil
	}
	out.Total, out.Truncated = *page.Total, *page.Truncated
	ids := make([]string, 0, len(page.Watches))
	for _, w := range page.Watches {
		ids = append(ids, w.ID)
	}
	refs, err := s.db.WatchRefs(ctx, "", ids)
	if err != nil {
		return out, mapStoreError(err, MutationBase{})
	}
	byID := map[string]store.WatchRef{}
	for _, ref := range refs {
		byID[ref.WatchID] = ref
	}
	for _, w := range page.Watches {
		item := Subscription{
			ID: w.ID, Title: w.Title, Source: w.SourceType,
			Enabled: *w.Enabled && w.Removed == nil, Removed: w.Removed,
			Checked: w.LastChecked, Failed: w.CheckFailed,
		}
		if item.Enabled {
			item.Next = w.NextCheck
		}
		if w.SourceType == "naro" {
			code, _, err := watcher.CanonicalBook(w.URL)
			if err == nil {
				item.Source = "Narou · " + strings.ToUpper(code)
				if r, ok := byID[w.ID]; ok && r.PublicationID == w.Publication && code == r.SourceID {
					item.WorkID = r.WorkID
					if r.LocalName != "" {
						item.Title = r.LocalName
					}
				}
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

type LastChapter struct {
	Number   int64     `json:"number"`
	Title    string    `json:"title,omitempty"`
	Observed time.Time `json:"observed_at"`
}
type WatchHistory struct {
	Removed        *time.Time            `json:"removed_at,omitempty"`
	WorkID         string                `json:"work_id"`
	WatchID        string                `json:"watch_id"`
	SourceID       string                `json:"source_id"`
	Issue          watcher.Failure       `json:"issue,omitempty"`
	Enabled        bool                  `json:"enabled"`
	Failed         bool                  `json:"failed"`
	LastCheck      *time.Time            `json:"checked_at"`
	LastSuccess    *time.Time            `json:"success_at"`
	Next           *time.Time            `json:"next_at"`
	Scans          []watcher.ScanSummary `json:"scans"`
	Chapter        *LastChapter          `json:"chapter,omitempty"`
	InventoryState string                `json:"inventory_state,omitempty"`
}

// Only a complete, consistent inventory can establish the last numbered
// chapter. The release count and local reader progress are independent.
func latestChapter(ctx context.Context, page func(context.Context, watcher.Binding, string, string, int) (watcher.InventoryPage, error), binding watcher.Binding) (*LastChapter, bool) {
	// Stream the validated pages. Keep only the last chapter, identity sets
	// and generation metadata, never the entire list of titles.
	const size = 100
	var after, generation string
	var total, order int64
	var observed time.Time
	var last *LastChapter
	prefix := strings.TrimPrefix(binding.Reference, "ncode:") + "/"
	numbers, cursors := map[int64]bool{}, map[string]bool{}
	budget := library.MaxWatchInventoryBytes
	for i := 0; i < library.MaxWatchInventory/size; i++ {
		if ctx.Err() != nil {
			return nil, false
		}
		p, err := page(ctx, binding, after, generation, size)
		if err != nil || p.Binding != binding || p.Complete == nil || !*p.Complete ||
			p.Observed == nil || p.Observed.IsZero() || p.Total == nil || *p.Total < 0 ||
			*p.Total > library.MaxWatchInventory || p.Generation == "" ||
			p.Generation == "unknown" || p.Next == nil || len(p.Items) > size {
			return nil, false
		}
		if i == 0 {
			generation, total, observed = p.Generation, *p.Total, *p.Observed
		}
		if p.Generation != generation || *p.Total != total || !observed.Equal(*p.Observed) {
			return nil, false
		}
		for _, ch := range p.Items {
			// Bind every item, including tombstones, to this Narou source.
			if ch.Kind != "chapter" || ch.Number == nil || *ch.Number < 1 || *ch.Number > 9007199254740991 ||
				ch.Removed == nil || ch.Order <= order || numbers[*ch.Number] ||
				ch.ExternalID != prefix+strconv.FormatInt(*ch.Number, 10) {
				return nil, false
			}
			budget -= len(ch.ExternalID)
			if ch.Title != nil {
				if len(*ch.Title) > 4096 {
					return nil, false
				}
				budget -= len(*ch.Title)
			}
			if budget < 0 {
				return nil, false
			}
			order = ch.Order
			numbers[*ch.Number] = true
			if *ch.Removed {
				continue
			}
			if last == nil || *ch.Number > last.Number {
				last = &LastChapter{Number: *ch.Number, Observed: observed}
				if ch.Title != nil {
					last.Title = *ch.Title
				}
			}
		}
		after = *p.Next
		if after == "" {
			if int64(len(numbers)) != total {
				return nil, false
			}
			return last, true
		}
		if cursors[after] || len(p.Items) == 0 || int64(len(numbers)) >= total {
			return nil, false
		}
		cursors[after] = true
	}
	return nil, false
}

func (s *Service) WatchHistory(ctx context.Context, c *watcher.Client, edition, source string) (WatchHistory, error) {
	v, err := s.WatchStatus(ctx, c, edition, source)
	if err != nil {
		return WatchHistory{}, err
	}
	if v.Link == nil || v.Link.Desired == "detached" {
		return WatchHistory{}, NewAppError(ErrNotFound, "no linked subscription")
	}
	out := WatchHistory{WorkID: v.WorkID, WatchID: v.Link.WatchID, SourceID: source, Issue: v.Issue, Scans: []watcher.ScanSummary{}}
	if v.Issue != "" || v.Remote == nil {
		return out, nil
	}
	w := v.Remote
	out.Enabled = *w.Enabled && w.Removed == nil
	out.Removed = w.Removed
	out.Failed = w.CheckFailed
	out.LastCheck, out.LastSuccess = w.LastChecked, w.LastSuccess
	if out.Enabled {
		out.Next = w.NextCheck
	}
	out.Scans = w.Recent
	if w.Removed == nil {
		switch {
		case w.Complete == nil:
			out.InventoryState = "missing"
		case !*w.Complete:
			out.InventoryState = "incomplete"
		default:
			read, cancel := context.WithTimeout(ctx, 10*time.Second)
			chapter, confirmed := latestChapter(read, c.Inventory, watchBinding(*v.Link))
			cancel()
			switch {
			case !confirmed:
				out.InventoryState = "unavailable"
			case chapter == nil:
				out.InventoryState = "empty"
			default:
				out.Chapter, out.InventoryState = chapter, "complete"
			}
		}
	}
	// Do not return a stale association after the paginated read.
	current, _, err := s.watchSource(ctx, edition, source)
	if err != nil {
		return WatchHistory{}, err
	}
	if current.WorkID != v.WorkID || current.Link == nil || current.Link.Desired == "detached" || watchBinding(*current.Link) != watchBinding(*v.Link) {
		return WatchHistory{}, watchConflict()
	}
	binding, err := s.db.GetReleaseBinding(ctx, v.Link.Producer, v.Link.PublicationID)
	if err != nil {
		return WatchHistory{}, mapLibraryError(err)
	}
	if binding == nil || binding.EditionID != edition {
		return WatchHistory{}, watchConflict()
	}
	return out, nil
}
