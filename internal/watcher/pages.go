package watcher

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

type EventPage struct {
	Events []json.RawMessage `json:"events"`
	Next   *string           `json:"next_cursor"`
}

// Events preserves raw events for the durable inbox, including unknown
// extension fields. The empty page is not a new checkpoint.
func (c *Client) Events(ctx context.Context, b Binding, after string, limit int) (EventPage, error) {
	if !b.valid() || limit < 1 || limit > 100 || len(after) > 1024 {
		return EventPage{}, Invalid
	}
	var page EventPage
	err := c.call(ctx, "list_events", map[string]any{"watch_id": b.WatchID, "after": after, "limit": limit}, &page)
	if err == NotFound && after != "" {
		return EventPage{}, CursorLost
	}
	if err != nil {
		return EventPage{}, err
	}
	if page.Events == nil || len(page.Events) > limit || page.Next == nil {
		return EventPage{}, Malformed
	}
	last := ""
	for _, raw := range page.Events {
		var e struct {
			Binding
			ID     string `json:"event_id"`
			Schema string `json:"schema_version"`
			Ref    string `json:"external_work_ref"`
		}
		if len(raw) > 256<<10 || json.Unmarshal(raw, &e) != nil || e.Binding != b || e.Ref != "" && e.Ref != b.Reference || e.Schema != "1.0" || !validID.MatchString(e.ID) {
			return EventPage{}, Malformed
		}
		last = e.ID
	}
	if *page.Next != last || last != "" && last == after {
		return EventPage{}, Malformed
	}
	return page, nil
}

type Item struct {
	ExternalID string     `json:"external_id"`
	Number     *int64     `json:"number"`
	Kind       string     `json:"kind"`
	Title      *string    `json:"title"`
	Order      int64      `json:"order"`
	Removed    *bool      `json:"removed"`
	Updated    *time.Time `json:"updated_at"`
}

type InventoryPage struct {
	Binding
	Schema     string     `json:"schema_version"`
	Canonical  string     `json:"canonical_source"`
	Generation string     `json:"generation"`
	Observed   *time.Time `json:"observed_at"`
	Complete   *bool      `json:"complete"`
	Total      *int64     `json:"total_count"`
	Next       *string    `json:"next_cursor"`
	Items      []Item     `json:"items"`
}

// Inventory returns one bounded page. A partial page is diagnostic only.
// Reconciliation across pages and local writes belong to the consumer.
func (c *Client) Inventory(ctx context.Context, b Binding, after, generation string, limit int) (InventoryPage, error) {
	if !b.valid() || limit < 1 || limit > 100 || len(after) > 1024 || len(generation) > 128 || after != "" && generation == "" {
		return InventoryPage{}, Invalid
	}
	args := map[string]any{"watch_id": b.WatchID, "limit": limit}
	if generation != "" {
		args["generation"] = generation
	}
	if after != "" {
		args["after"] = after
	}
	var p InventoryPage
	if err := c.call(ctx, "list_release_inventory", args, &p); err != nil {
		return InventoryPage{}, err
	}
	canonical := "narou/" + strings.ToLower(strings.TrimPrefix(b.Reference, "ncode:"))
	if p.Binding != b || p.Canonical != canonical || p.Schema != "1.0" || p.Generation == "" || len(p.Generation) > 128 ||
		p.Items == nil || len(p.Items) > limit || p.Complete == nil || p.Total == nil || *p.Total < int64(len(p.Items)) || p.Next == nil || len(*p.Next) > 1024 {
		return InventoryPage{}, Malformed
	}
	if generation != "" && p.Generation != generation {
		return InventoryPage{}, Stale
	}
	if *p.Next != "" && (len(p.Items) == 0 || *p.Next == after) {
		return InventoryPage{}, Malformed
	}
	var order int64
	seen := map[string]bool{}
	for _, item := range p.Items {
		if item.ExternalID == "" || seen[item.ExternalID] || item.Order <= order || item.Kind == "" || item.Removed == nil || item.Number != nil && *item.Number < 1 {
			return InventoryPage{}, Malformed
		}
		seen[item.ExternalID] = true
		order = item.Order
	}
	if !*p.Complete || p.Observed == nil || p.Observed.IsZero() || p.Generation == "unknown" {
		return p, Partial
	}
	if after == "" && *p.Next == "" && int64(len(p.Items)) != *p.Total {
		return InventoryPage{}, Malformed
	}
	return p, nil
}
