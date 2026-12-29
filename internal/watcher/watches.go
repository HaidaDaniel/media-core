package watcher

import (
	"context"
	"regexp"
	"strings"
	"time"
)

var (
	validID = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	bookURL = regexp.MustCompile(`^https://ncode\.syosetu\.com/([Nn][a-zA-Z0-9]{3,20})/?$`)
)

// CanonicalBook accepts only a Narou book root. No user-supplied address is
// forwarded as a transport endpoint or as an arbitrary provider URL.
func CanonicalBook(raw string) (string, string, error) {
	m := bookURL.FindStringSubmatch(raw)
	if m == nil {
		return "", "", Invalid
	}
	code := strings.ToLower(m[1])
	return code, "https://ncode.syosetu.com/" + code + "/", nil
}

type Watch struct {
	Recent          []ScanSummary `json:"-"`
	CanScan         bool          `json:"can_scan"`
	LastChecked     *time.Time    `json:"last_checked_at"`
	CheckFailed     bool          `json:"check_failed,omitempty"`
	Complete        *bool         `json:"catalog_complete,omitempty"`
	ID              string        `json:"watch_id"`
	Publication     string        `json:"publication_id"`
	URL             string        `json:"original_url"`
	SourceType      string        `json:"source_type"`
	Title           string        `json:"original_title"`
	Enabled         *bool         `json:"enabled"`
	IntervalSeconds int64         `json:"interval_seconds"`
	NextCheck       *time.Time    `json:"next_check_at"`
	LastSuccess     *time.Time    `json:"last_success_at"`
	Removed         *time.Time    `json:"removed_at"`
}

func (w Watch) valid() bool {
	return validID.MatchString(w.ID) && validID.MatchString(w.Publication) && w.URL != "" && w.SourceType != "" && w.Enabled != nil && w.IntervalSeconds > 0
}

type Binding struct {
	WatchID       string `json:"watch_id"`
	PublicationID string `json:"publication_id"`
	SourceID      string `json:"source_id"`
	Reference     string `json:"external_work_reference"`
}

func (b Binding) valid() bool {
	return validID.MatchString(b.WatchID) && validID.MatchString(b.PublicationID) && validID.MatchString(b.SourceID) &&
		validReference.MatchString(b.Reference)
}

var validReference = regexp.MustCompile(`^ncode:N[0-9A-Z]{3,20}$`)

type Detail struct {
	Watch   Watch
	Binding Binding
}
type List struct {
	Watches   []Watch `json:"watches"`
	Total     *int    `json:"total"`
	Truncated *bool   `json:"truncated"`
}

func (c *Client) List(ctx context.Context) (List, error) {
	var wire struct {
		Watches []struct {
			Watch
			LastError *string `json:"last_error_category"`
		} `json:"watches"`
		Total     *int  `json:"total"`
		Truncated *bool `json:"truncated"`
	}
	if err := c.call(ctx, "list_watches", struct{}{}, &wire); err != nil {
		return List{}, err
	}
	n := len(wire.Watches)
	if wire.Watches == nil || wire.Total == nil || wire.Truncated == nil || n > 200 || *wire.Total < n || *wire.Truncated != (*wire.Total > n) {
		return List{}, Malformed
	}
	page := List{Watches: make([]Watch, 0, n), Total: wire.Total, Truncated: wire.Truncated}
	seen := map[string]bool{}
	for _, entry := range wire.Watches {
		w := entry.Watch
		w.CheckFailed = entry.LastError != nil && *entry.LastError != ""
		if !w.valid() || seen[w.ID] {
			return List{}, Malformed
		}
		seen[w.ID] = true
		page.Watches = append(page.Watches, w)
	}
	return page, nil
}

func (c *Client) Show(ctx context.Context, id string) (Detail, error) {
	if !validID.MatchString(id) {
		return Detail{}, Invalid
	}
	var row struct {
		Scans []ScanSummary `json:"scans"`
		Watch struct {
			Watch
			LastError *string `json:"last_error_category"`
		} `json:"watch"`
		Observation *struct {
			Complete *bool `json:"complete"`
		} `json:"observation"`
		Publication struct {
			ID     string `json:"id"`
			Source string `json:"source_id"`
			URL    string `json:"original_url"`
		} `json:"publication"`
		Source struct {
			ID       string `json:"id"`
			Kind     string `json:"kind"`
			External string `json:"external_id"`
		} `json:"source"`
	}
	var canScan bool
	if err := c.callListed(ctx, "get_watch", map[string]string{"watch_id": id}, &row, callOptions{canScan: &canScan}); err != nil {
		return Detail{}, err
	}
	w, p, s := row.Watch.Watch, row.Publication, row.Source
	w.Recent = recentScans(row.Scans)
	w.CanScan, w.Complete = canScan, nil
	w.CheckFailed = row.Watch.LastError != nil && *row.Watch.LastError != ""
	if row.Observation != nil {
		w.Complete = row.Observation.Complete
	}
	code, url, err := CanonicalBook(w.URL)
	if err != nil || !w.valid() || w.ID != id || w.SourceType != "naro" || w.Publication != p.ID || p.URL != url || p.Source != s.ID ||
		!validID.MatchString(s.ID) || s.Kind != "naro" || s.External != strings.ToUpper(code) {
		return Detail{}, Malformed
	}
	return Detail{w, Binding{id, p.ID, s.ID, "ncode:" + s.External}}, nil
}

// Lookup returns NotFound only for an exhaustive list. Truncated results
// require an explicit ID, including while reconciling a lost add response.
func (c *Client) Lookup(ctx context.Context, raw, explicitID string) (Detail, error) {
	_, target, err := CanonicalBook(raw)
	if err != nil {
		return Detail{}, err
	}
	var publication string
	if explicitID == "" {
		page, err := c.List(ctx)
		if err == NotFound {
			return Detail{}, Uncertain
		}
		if err != nil {
			return Detail{}, err
		}
		if *page.Truncated {
			return Detail{}, Uncertain
		}
		for _, w := range page.Watches {
			_, url, err := CanonicalBook(w.URL)
			if w.SourceType != "naro" {
				if url == target {
					return Detail{}, Uncertain
				}
				continue
			}
			if err != nil {
				return Detail{}, Uncertain
			}
			if url == target {
				if explicitID != "" {
					return Detail{}, Uncertain
				}
				explicitID, publication = w.ID, w.Publication
			}
		}
		if explicitID == "" {
			return Detail{}, NotFound
		}
	}
	detail, err := c.Show(ctx, explicitID)
	if err == NotFound {
		return Detail{}, Uncertain
	}
	if err != nil {
		return Detail{}, err
	}
	if detail.Watch.URL != target || detail.Watch.Removed != nil || publication != "" && publication != detail.Watch.Publication {
		return Detail{}, Uncertain
	}
	return detail, nil
}

type Confirmation struct {
	Detail
	Created    bool
	Reconciled bool
}

// Ensure performs at most one add. An ambiguous outcome never grants
// ownership, including when the exact watch was recovered by lookup.
func (c *Client) Ensure(ctx context.Context, raw, explicitID string) (Confirmation, error) {
	code, url, err := CanonicalBook(raw)
	if err != nil {
		return Confirmation{}, err
	}
	found, err := c.Lookup(ctx, url, explicitID)
	if err == nil {
		return Confirmation{Detail: found}, nil
	}
	if err != NotFound || explicitID != "" {
		return Confirmation{}, err
	}
	var added struct {
		Watch
		Created   *bool  `json:"created"`
		Reference string `json:"external_work_reference"`
	}
	err = c.call(ctx, "add_watch", map[string]string{"url": url}, &added)
	switch err {
	case nil:
		if !added.Watch.valid() || added.Created == nil || added.URL != url || added.Reference != "ncode:"+strings.ToUpper(code) || added.SourceType != "naro" {
			return Confirmation{}, Uncertain
		}
		detail, e := c.Lookup(ctx, url, added.ID)
		if e != nil || detail.Watch.Publication != added.Publication {
			return Confirmation{}, Uncertain
		}
		return Confirmation{Detail: detail, Created: *added.Created}, nil
	case TimedOut, Unavailable, Malformed:
		detail, e := c.Lookup(ctx, url, "")
		if e != nil {
			return Confirmation{}, Uncertain
		}
		return Confirmation{Detail: detail, Reconciled: true}, nil
	default:
		return Confirmation{}, err
	}
}

func (c *Client) SetEnabled(ctx context.Context, b Binding, enabled bool) (Watch, error) {
	tool := "pause_watch"
	if enabled {
		tool = "resume_watch"
	}
	w, err := c.change(ctx, b, tool, map[string]string{})
	if err == nil && *w.Enabled != enabled {
		return Watch{}, Uncertain
	}
	return w, err
}
func (c *Client) SetInterval(ctx context.Context, b Binding, d time.Duration) (Watch, error) {
	if d < time.Minute || d%time.Second != 0 {
		return Watch{}, Invalid
	}
	w, err := c.change(ctx, b, "set_watch_interval", map[string]string{"interval": d.String()})
	if err == nil && w.IntervalSeconds != int64(d/time.Second) {
		return Watch{}, Uncertain
	}
	return w, err
}

func (c *Client) change(ctx context.Context, b Binding, tool string, args map[string]string) (Watch, error) {
	if !b.valid() {
		return Watch{}, Invalid
	}
	detail, err := c.Show(ctx, b.WatchID)
	if err != nil {
		return Watch{}, err
	}
	if detail.Binding != b || detail.Watch.Removed != nil {
		return Watch{}, Uncertain
	}
	args["watch_id"] = b.WatchID
	var w Watch
	var canScan bool
	if err := c.callListed(ctx, tool, args, &w, callOptions{canScan: &canScan}); err != nil {
		if err == TimedOut || err == Unavailable || err == Malformed {
			return Watch{}, Uncertain
		}
		return Watch{}, err
	}
	if !w.valid() || w.ID != b.WatchID || w.Publication != b.PublicationID || w.URL != detail.Watch.URL || w.SourceType != detail.Watch.SourceType || w.Removed != nil {
		return Watch{}, Uncertain
	}
	w.CanScan = canScan
	w.Complete = nil
	return w, nil
}
