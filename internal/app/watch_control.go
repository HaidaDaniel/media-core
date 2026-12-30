package app

import (
	"context"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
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
	// A status read does not acknowledge a lost reply. The same watch
	// revision is required for the explicit readback in ChangeWatch.
	if err := s.db.DB().QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM unresolved_watch_changes i JOIN content_sources s ON i.source_id=s.id
 WHERE i.lost=1 AND i.action='scan' AND i.producer=? AND i.watch_id=? AND i.publication_id=?
 AND i.remote_source_id=? AND s.provider=? AND s.external_id=? AND s.edition_id=?)`,
		v.Link.Producer, v.Link.WatchID, v.Link.PublicationID, v.Link.RemoteSourceID, v.Link.Provider, source, edition).Scan(&v.LostScan); err != nil {
		return WatchView{}, mapStoreError(err, MutationBase{})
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
	ctx = store.ChangeGroup(ctx)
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
		link, err = st.SetWatchDesiredIfIdle(ctx, link, "detached")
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
	var intent library.WatchCommand
	if req.Action != "reconnect" {
		intent, err = st.BeginWatchAction(ctx, link, req.Action, req.Interval)
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		if intent.Existing {
			return s.readBackWatch(ctx, c, st, v, intent)
		}
		link = intent.WatchLink
	}
	if req.Action == "scan" {
		claimed := link
		// Reserve part of the HTTP budget for a read-back. No second write,
		// even when the producer committed but its response was lost.
		attempt, cancel := context.WithTimeout(ctx, 16*time.Second)
		result, scanErr := c.Scan(attempt, b, func(admit context.Context) bool {
			return s.scanStillAllowed(admit, claimed, target.ID)
		})
		cancel()
		partial := result.Partial != nil && *result.Partial
		if _, e := st.CompleteWatchAction(ctx, intent, watchResultStage(scanErr), "", result.Outcome, partial); e != nil {
			return WatchView{}, mapLibraryError(e)
		}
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
		link, err = st.SetWatchDesiredIfIdle(ctx, link, watchState(remote))
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		v.Link = &link
		v.Remote = &remote
		return v, nil
	case "interval":
		remote, err = c.SetInterval(ctx, b, time.Duration(req.Interval)*time.Second)
	default:
		remote, err = c.SetEnabled(ctx, b, req.Action == "resume")
	}
	observed := "unavailable"
	if err != nil {
		v.Issue = watchFailure(err)
	} else {
		observed = watchState(remote)
		v.Remote = &remote
	}
	link, err = st.CompleteWatchAction(ctx, intent, watchResultStage(err), observed, "", false)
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

func watchResultStage(err error) string {
	switch err {
	case nil:
		return "confirmed"
	// Ensure and SetEnabled/SetInterval translate transport failures
	// following a possible write to Uncertain. Scan does so with ScanUnknown.
	// A bare unavailable/timeout from their preflight is safe to retry.
	case watcher.Uncertain, watcher.ScanUnknown:
		return "uncertain"
	default:
		return "rejected"
	}
}

// Repeated commands after a timeout use only get_watch. A generic
// last-success timestamp cannot establish the outcome of a manual scan.
func (s *Service) readBackWatch(ctx context.Context, c *watcher.Client, st *library.Store, v WatchView, intent library.WatchCommand) (WatchView, error) {
	d, err := c.Show(ctx, intent.WatchID)
	if err != nil {
		v.Issue = watchFailure(err)
		return v, nil
	}
	if d.Binding != watchBinding(intent.WatchLink) {
		return WatchView{}, watchConflict()
	}
	v.Remote = &d.Watch
	state := watchState(d.Watch)
	if intent.Action == "scan" {
		link, err := st.CompleteWatchAction(ctx, intent, "unverified", "", "unknown", false)
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		v.Link = &link
		v.Issue = watcher.ScanUnknown
		return v, nil
	}
	if state == "removed" {
		v.Issue = watcher.Uncertain
		return v, nil
	}
	stage := "reconciled"
	if intent.Action == "interval" && d.Watch.IntervalSeconds != intent.Interval || intent.Action != "interval" && state != intent.Desired {
		// A verified readback can disagree with the requested state, for
		// example after restoration of a removed watch. Preserve uncertainty
		// and return a fresh revision for a separate explicit decision.
		stage = "unverified"
		v.Issue = watcher.Uncertain
	}
	link, err := st.CompleteWatchAction(ctx, intent, stage, state, "", false)
	if err != nil {
		return WatchView{}, mapLibraryError(err)
	}
	v.Link = &link
	v.Reconciled = stage == "reconciled"
	return v, nil
}
