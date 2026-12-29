package app

import (
	"context"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

type WatchAction struct {
	Action   string `json:"action"`
	Revision int64  `json:"revision"`
	Interval int64  `json:"interval_seconds,omitempty"`
}

func (s *Service) watchSource(ctx context.Context, edition, source string) (WatchView, *library.Store, error) {
	v, st, err := s.lookupWatchBook(ctx, WatchBook{URL: "https://ncode.syosetu.com/" + source + "/", EditionID: edition}, s.libraryReadStore)
	if err != nil {
		return WatchView{}, nil, err
	}
	if !v.Bound || source != v.SourceID || edition == "" {
		return WatchView{}, nil, NewAppError(ErrNotFound, "no matching original for the selected edition")
	}
	return v, st, nil
}

// WatchStatus keeps the saved intent visible while the producer is down.
// No write, including to the observation revision, is made by a GET.
func (s *Service) WatchStatus(ctx context.Context, c *watcher.Client, edition, source string) (WatchView, error) {
	v, _, err := s.watchSource(ctx, edition, source)
	if err != nil {
		return WatchView{}, err
	}
	if v.Link == nil || v.Link.Desired == "detached" {
		return v, nil
	}
	if c == nil {
		v.Issue = watcher.Disabled
		return v, nil
	}
	d, err := c.Show(ctx, v.Link.WatchID)
	current, readErr := s.db.GetReleaseBinding(ctx, v.Link.Producer, v.Link.PublicationID)
	if readErr != nil {
		return WatchView{}, mapLibraryError(readErr)
	}
	switch {
	case current == nil || current.EditionID != v.EditionID:
		v.Issue = watcher.BindingChanged
	case err != nil:
		v.Issue = watchFailure(err)
	case d.Binding != watchBinding(*v.Link):
		v.Issue = watcher.Uncertain
	default:
		v.Remote = &d.Watch
	}
	return v, nil
}

// ChangeWatch requires a current link revision. Disconnect is always
// local, even for an owned watch. Only a fresh explicit reconnect can
// attach the same remote identity again, without enabling downloads.
func (s *Service) ChangeWatch(ctx context.Context, c *watcher.Client, edition, source string, req WatchAction) (WatchView, error) {
	v, st, err := s.watchSource(ctx, edition, source)
	if err != nil {
		return WatchView{}, err
	}
	if v.Link == nil || req.Revision != v.Link.Revision {
		return WatchView{}, NewAppError(ErrRevisionConflict, "watch changed, refresh its status")
	}
	link := *v.Link
	if req.Action != "interval" && req.Interval != 0 {
		return WatchView{}, NewAppError(ErrInvalidArgument, "interval applies only to schedule changes")
	}
	switch req.Action {
	case "disconnect":
		link, err = st.SetWatchDesired(ctx, link, "detached")
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		v.Link = &link
		return v, nil
	case "reconnect":
		if link.Desired != "detached" {
			return WatchView{}, watchConflict()
		}
	case "pause", "resume", "interval", "scan":
		if req.Action == "scan" && link.Desired != "active" {
			return WatchView{}, watchConflict()
		}
		if link.Desired == "detached" {
			return WatchView{}, watchConflict()
		}
		if !link.Owned {
			return WatchView{}, NewAppError(ErrForbidden, "adopted watches are managed by their original owner")
		}
		if req.Action == "interval" && (req.Interval < 60 || req.Interval > int64((1<<63-1)/time.Second)) {
			return WatchView{}, NewAppError(ErrInvalidArgument, "interval must be at least 60 seconds and fit a duration")
		}
	default:
		return WatchView{}, NewAppError(ErrInvalidArgument, "unknown watch action")
	}
	// The separate release administration path may have corrected the
	// publication mapping since the browser last loaded this link.
	target, err := s.db.GetReleaseBinding(ctx, link.Producer, link.PublicationID)
	if err != nil {
		return WatchView{}, mapLibraryError(err)
	}
	if target != nil && target.EditionID != link.EditionID || req.Action == "scan" && target == nil {
		return WatchView{}, watchConflict()
	}
	if c == nil {
		v.Issue = watcher.Disabled
		return v, nil
	}
	b := watchBinding(link)
	if req.Action == "scan" {
		// Consume the caller's revision before the external operation. A
		// disconnected browser must refresh even if its reply was lost.
		// Leave both inventory and event checkpoints to their consumers.
		claimed, err := st.ObserveWatch(ctx, link, library.WatchObservation{State: link.Observed})
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		// Reserve part of the HTTP budget for a read-back. No second write,
		// even when the producer committed but its response was lost.
		attempt, cancel := context.WithTimeout(ctx, 16*time.Second)
		result, scanErr := c.Scan(attempt, b, func(admit context.Context) bool {
			return s.scanStillAllowed(admit, claimed, target.ID)
		})
		cancel()
		if scanErr == watcher.BindingChanged {
			return WatchView{}, watchConflict()
		}
		fresh, e := s.WatchStatus(ctx, c, edition, source)
		if e != nil {
			return WatchView{}, e
		}
		if fresh.Link == nil || fresh.Link.WatchIdentity != claimed.WatchIdentity {
			return WatchView{}, watchConflict()
		}
		if result.Outcome != "" {
			fresh.Scan = &result
		}
		if scanErr != nil && fresh.Issue == "" {
			fresh.Issue = watchFailure(scanErr)
		}
		return fresh, nil
	}
	var remote watcher.Watch
	switch req.Action {
	case "reconnect":
		d, e := c.Lookup(ctx, v.CanonicalURL, link.WatchID)
		if e != nil {
			v.Issue = watchFailure(e)
			return v, nil
		}
		if d.Binding != b {
			return WatchView{}, watchConflict()
		}
		remote = d.Watch
		link, err = st.SetWatchDesired(ctx, link, watchState(remote))
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
	case "interval":
		remote, err = c.SetInterval(ctx, b, time.Duration(req.Interval)*time.Second)
	default:
		desired := "paused"
		if req.Action == "resume" {
			desired = "active"
		}
		link, err = st.SetWatchDesired(ctx, link, desired)
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		remote, err = c.SetEnabled(ctx, b, req.Action == "resume")
	}
	observation := library.WatchObservation{State: "unavailable"}
	if err != nil {
		v.Issue = watchFailure(err)
	} else {
		observation.State = watchState(remote)
		v.Remote = &remote
	}
	link, err = st.ObserveWatch(ctx, link, observation)
	if err != nil {
		return WatchView{}, mapLibraryError(err)
	}
	v.Link = &link
	return v, nil
}

// Require the same grant and local intent in a single SQLite snapshot.
// A revoke and rebind to the same edition also invalidates an older check.
// Do not hold a transaction or writer lock over remote I/O.
func (s *Service) scanStillAllowed(ctx context.Context, w library.WatchLink, grant string) bool {
	var ok bool
	err := s.db.DB().QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM watch_links w
 JOIN content_sources s ON s.id=w.content_source_id AND s.edition_id=w.edition_id
 JOIN import_bindings i ON i.namespace=w.producer AND i.publication_id=w.publication_id AND i.edition_id=w.edition_id
 JOIN editions e ON e.id=w.edition_id JOIN works k ON k.id=e.work_id
 WHERE i.id=? AND i.state='active' AND w.owned=1 AND w.desired='active'
 AND w.producer=? AND w.watch_id=? AND w.publication_id=? AND w.remote_source_id=?
 AND w.revision=? AND s.provider=? AND s.external_id=? AND e.archived_at IS NULL AND k.archived_at IS NULL)`,
		grant, w.Producer, w.WatchID, w.PublicationID, w.RemoteSourceID, w.Revision, w.Provider, w.SourceID).Scan(&ok)
	return err == nil && ok
}
