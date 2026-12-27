package watcher

import (
	"context"
	"time"
)

// A scan does not advance Media Core's inventory generation or event
// cursor. Only the inventory and event consumers may checkpoint those.
type ScanResult struct {
	Outcome     string     `json:"outcome"`
	Events      *int       `json:"events_created,omitempty"`
	Partial     *bool      `json:"partial,omitempty"`
	NextAllowed *time.Time `json:"next_allowed_at,omitempty"`
	LastSuccess *time.Time `json:"last_success_at,omitempty"`
}

type scanWire struct {
	ScanResult
	ID          string `json:"watch_id"`
	Publication string `json:"publication_id"`
	Error       *struct {
		Code string `json:"code"`
	} `json:"error"`
}

// Scan rechecks the entire binding immediately before the single write.
// An unreadable answer might follow a committed scan. Never retry here.
func (c *Client) Scan(ctx context.Context, b Binding, authorize func(context.Context) bool) (ScanResult, error) {
	if !b.valid() {
		return ScanResult{}, Invalid
	}
	detail, err := c.Show(ctx, b.WatchID)
	if err != nil {
		return ScanResult{}, err
	}
	if detail.Binding != b {
		return ScanResult{}, Uncertain
	}
	if detail.Watch.Removed != nil || !*detail.Watch.Enabled {
		return ScanResult{}, Inactive
	}
	if !detail.Watch.CanScan {
		return ScanResult{}, Unsupported
	}
	var r scanWire
	err = c.callListed(ctx, "scan_watch", map[string]string{"watch_id": b.WatchID}, &r, callOptions{allowScan: authorize})
	return r.result(b, err)
}

func (r scanWire) result(b Binding, err error) (ScanResult, error) {
	unknown := ScanResult{Outcome: "unknown"}
	if err == Malformed {
		return unknown, ScanUnknown
	}
	// The MCP-wide limiter rejects before reading any watch.
	if r.ID == "" && r.Publication == "" && err != nil {
		switch err {
		case RateLimited:
			return ScanResult{Outcome: "limited", NextAllowed: r.NextAllowed}, RateLimited
		case BindingChanged, Inactive, Unsupported, WriteDisabled, Denied, Unauthorized, NotFound, Invalid:
			return ScanResult{}, err
		}
		return unknown, ScanUnknown
	}
	if r.ID != b.WatchID || r.Publication != b.PublicationID || r.Partial == nil || r.Events == nil || *r.Events < 0 ||
		r.NextAllowed == nil || r.NextAllowed.IsZero() {
		return unknown, ScanUnknown
	}
	if err != nil {
		if r.Error == nil || !*r.Partial || *r.Events != 0 {
			return unknown, ScanUnknown
		}
		switch {
		case err == RateLimited && r.Outcome == "skipped":
			r.Outcome = "limited"
		case r.Outcome == "error":
			r.Outcome = "failed"
			if err != Denied && err != Inactive && err != TimedOut {
				err = ScanFailed
			}
		default:
			return unknown, ScanUnknown
		}
		return r.ScanResult, err
	}
	if r.Error != nil || r.LastSuccess == nil || r.LastSuccess.IsZero() || r.NextAllowed.Before(*r.LastSuccess) {
		return unknown, ScanUnknown
	}
	switch r.Outcome {
	case "baseline", "unchanged":
		if *r.Events != 0 {
			return unknown, ScanUnknown
		}
	case "ok":
		if *r.Events == 0 {
			return unknown, ScanUnknown
		}
	default:
		return unknown, ScanUnknown
	}
	return r.ScanResult, nil
}
