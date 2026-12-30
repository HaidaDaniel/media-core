package app

import (
	"context"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

// WatchReader deliberately excludes scan and all mutation tools.
type WatchReader interface {
	acquisition.WatchInventoryReader
	Show(context.Context, string) (watcher.Detail, error)
	Events(context.Context, watcher.Binding, string, int) (watcher.EventPage, error)
}

type WatchSync struct {
	WatchID    string `json:"watch_id"`
	Status     string `json:"status"`
	Imported   int    `json:"imported"`
	Replayed   int    `json:"replayed"`
	Pending    int    `json:"pending"`
	Resets     int    `json:"cursor_resets"`
	Generation string `json:"generation,omitempty"`
	JobID      string `json:"job_id,omitempty"`
}

const eventPageSize = 8

// ReplayWatches isolates failures per source. A poll reads existing data on
// the producer, never contacts the underlying website or starts a download.
func (s *Service) ReplayWatches(ctx context.Context, c WatchReader) ([]WatchSync, error) {
	if c == nil || s.acquisition == nil {
		return nil, library.ErrNotReady
	}
	st, err := s.libraryStore()
	if err != nil {
		return nil, err
	}
	targets, err := st.ReplayTargets(ctx, 8)
	if err != nil {
		return nil, err
	}
	out := make([]WatchSync, 0, len(targets))
	for _, w := range targets {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		r := WatchSync{WatchID: w.WatchID, Status: "ok"}
		deadline, cancel := context.WithTimeout(ctx, 45*time.Second)
		err := s.replayOne(deadline, st, c, w, &r)
		cancel()
		switch {
		case err == nil:
		case errors.Is(err, library.ErrWatchQuarantined):
			r.Status = "quarantined"
		case errors.Is(err, library.ErrSourceConflict):
			r.Status = "binding_changed"
		case errors.Is(err, library.ErrRevisionConflict):
			r.Status = "stale_inventory"
		case errors.Is(err, library.ErrInvalidInput):
			r.Status = watcher.Malformed.Error()
		case errors.Is(err, library.ErrWatchInboxFull):
			r.Status = "inbox_full"
		case errors.Is(err, context.DeadlineExceeded):
			r.Status = "timeout"
		default:
			var f watcher.Failure
			if !errors.As(err, &f) {
				return out, err
			}
			r.Status = f.Error()
		}
		if r.Pending, err = st.ReplayLag(ctx, library.ReplayTurn{WatchLink: w}); err != nil {
			return out, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *Service) replayOne(ctx context.Context, st *library.Store, c WatchReader, w library.WatchLink, r *WatchSync) error {
	t, err := st.BeginReplay(ctx, w)
	if err != nil {
		return err
	}
	// First repair an earlier interruption, even with the producer offline.
	if t.Desired == "active" {
		if err := s.projectMetadata(ctx, st, t, r); err != nil {
			return err
		}
	}
	d, err := c.Show(ctx, w.WatchID)
	if err != nil {
		return err
	}
	if d.Binding != watchBinding(w) || d.Watch.Enabled == nil {
		return watcher.BindingChanged
	}
	state := watchState(d.Watch)
	if _, matched, err := st.ReconcileWatchAction(ctx, t.WatchLink, state, d.Watch.IntervalSeconds); err != nil {
		return err
	} else if matched {
		// A new link revision fences this turn. Begin inventory work on the next tick.
		r.Status = "reconciled"
		return nil
	}
	if t.Desired == "paused" {
		return watcher.Inactive
	}
	if state != "active" || d.Watch.CheckFailed {
		if state == "active" {
			state = "unavailable"
		}
		if _, err := st.SpoolReplay(ctx, t, library.ReplayBatch{State: state, AuditNext: t.AuditCursor}); err != nil {
			return err
		}
		if state == "unavailable" {
			return watcher.ScanFailed
		}
		return watcher.Inactive
	}
	pending, err := st.ReplayLag(ctx, t)
	if err != nil {
		return err
	}
	caughtUp := false
	// Drain a saturated inbox after a late bind before fetching another page.
	if pending <= library.MaxWatchPending-2*eventPageSize {
		batch, done, err := readEventPages(ctx, st, c, d.Binding, t, r)
		if err != nil {
			return err
		}
		t, err = st.SpoolReplay(ctx, t, batch)
		if err != nil {
			return err
		}
		if err := s.projectMetadata(ctx, st, t, r); err != nil {
			return err
		}
		caughtUp = done && !t.AuditRepair
	} else if t.Observed != "active" {
		t, err = st.SpoolReplay(ctx, t, library.ReplayBatch{State: "active", AuditNext: ""})
		if err != nil {
			return err
		}
	}
	binding, err := s.db.GetReleaseBinding(ctx, w.Producer, w.PublicationID)
	if err != nil {
		return err
	}
	if binding == nil {
		r.Status = "unbound"
		return nil
	}
	grant, err := st.WatchInventoryGrant(ctx, t.WatchLink)
	if err != nil {
		return err
	}
	if d.Watch.Complete != nil && !*d.Watch.Complete {
		return watcher.Partial
	}
	delta, err := s.acquisition.ReconcileWatch(ctx, c, t.WatchLink)
	if err != nil {
		return err
	}
	t.WatchLink = delta.Link
	r.Generation = t.Generation
	r.JobID, err = st.FinishReplay(ctx, t, grant, caughtUp)
	if err == nil && !caughtUp {
		r.Status = "catching_up"
	}
	return err
}

func readEventPages(ctx context.Context, st *library.Store, c WatchReader, b watcher.Binding, t library.ReplayTurn, r *WatchSync) (library.ReplayBatch, bool, error) {
	var batch library.ReplayBatch
	read := func(after string) (watcher.EventPage, error) {
		page, err := c.Events(ctx, b, after, eventPageSize)
		if after != "" && errors.Is(err, watcher.CursorLost) {
			r.Resets++
			// Persist the restart before trying the producer again. It may
			// disconnect and later accept the previously lost cursor.
			if err := st.RestartAudit(ctx, t); err != nil {
				return page, err
			}
			page, err = c.Events(ctx, b, "", eventPageSize)
		}
		if err == nil && (page.Next == nil || len(page.Events) > eventPageSize || len(page.Events) == 0 && *page.Next != "") {
			return page, watcher.Malformed
		}
		return page, err
	}
	live, err := read(t.Cursor)
	if err != nil {
		return batch, false, err
	}
	audit := live
	batch = library.ReplayBatch{State: "active", Next: *live.Next, Events: live.Events}
	if t.Cursor != t.AuditCursor && r.Resets == 0 {
		if len(live.Events) > 0 {
			// Persist each successful network response before another RPC.
			// The final transaction rechecks these IDs and commits both
			// cursors. A disconnect here leaves replay safe from either end.
			if _, err := st.SpoolReplay(ctx, t, library.ReplayBatch{State: "active", StageLiveOnly: true, Events: live.Events}); err != nil {
				return batch, false, err
			}
		}
		audit, err = read(t.AuditCursor)
		if err != nil {
			return batch, false, err
		}
		batch.Events = append(batch.Events, audit.Events...)
	}
	batch.AuditChecked, batch.CursorReset = true, r.Resets > 0
	// Empty live pages keep the checkpoint. The independent pass restarts
	// on a short page, so even a valid tail cursor cannot hide a late insert.
	if len(audit.Events) == eventPageSize {
		batch.AuditNext = *audit.Next
	}
	return batch, len(live.Events) < eventPageSize, nil
}

func (s *Service) projectMetadata(ctx context.Context, st *library.Store, t library.ReplayTurn, r *WatchSync) error {
	for range library.MaxWatchPending {
		item, err := st.NextMetadata(ctx, t)
		if err != nil {
			return err
		}
		if item.EventID == "" {
			return nil
		}
		result, err := s.ImportEvents(ctx, ImportRequest{Raw: item.Envelope(), Namespace: t.Producer, MaxEvents: 1})
		if err != nil {
			var ae *AppError
			if errors.As(err, &ae) && ae.Code == ErrInvalidArgument {
				return watcher.Malformed
			}
			return err
		}
		if err := st.AcknowledgeMetadata(ctx, t, item); err != nil {
			return err
		}
		r.Imported += result.Imported
		r.Replayed += result.Replayed
	}
	return nil
}
