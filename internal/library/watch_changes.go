package library

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/store"
)

// WatchCommand is issued inside the same transaction that consumes the
// link revision. Existing commands permit observation only.
type WatchCommand struct {
	WatchLink
	Seq      int64
	Action   string
	Interval int64
	Existing bool
}

func appendWatch(ctx context.Context, tx *sql.Tx, c WatchCommand, stage, scan string, partial bool) (int64, error) {
	var work, source string
	var rev int64
	if err := tx.QueryRowContext(ctx, `SELECT s.id,e.work_id,e.revision FROM content_sources s JOIN editions e ON e.id=s.edition_id
 WHERE s.provider=? AND s.external_id=? AND s.edition_id=?`, c.Provider, c.SourceID, c.EditionID).Scan(&source, &work, &rev); err != nil {
		return 0, err
	}
	seq, err := store.AppendChange(ctx, tx, time.Now(), store.Change{Operation: store.WatchChanged, WorkID: work, EditionID: c.EditionID, BeforeRevision: &rev, AfterRevision: rev, WatchIntentSeq: c.Seq, Partial: partial || stage == "rejected", Uncertain: stage == "pending" || stage == "uncertain" || stage == "unverified"})
	if err != nil {
		return 0, err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO watch_changes(seq,source_id,intent_seq,producer,watch_id,publication_id,remote_source_id,link_revision,action,stage,desired,observed,interval_seconds,scan_result)
 VALUES(?,?,NULLIF(?,0),?,NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),?,?,?,NULLIF(?,''),NULLIF(?,''),NULLIF(?,0),NULLIF(?,'')) RETURNING seq`,
		seq, source, c.Seq, c.Producer, c.WatchID, c.PublicationID, c.RemoteSourceID, c.Revision, c.Action, stage, c.Desired, c.Observed, c.Interval, scan).Scan(&seq)
	return seq, err
}

// Retain the original intent even if the process exited before a response.
// Only the trusted binding may supply the remote identifiers on a reply.
func pendingWatch(ctx context.Context, tx *sql.Tx, w WatchLink, action string) (WatchCommand, error) {
	c := WatchCommand{WatchLink: w, Action: action}
	var watch, publication, remote string
	err := tx.QueryRowContext(ctx, `SELECT i.seq,COALESCE(i.interval_seconds,0),COALESCE(i.watch_id,''),COALESCE(i.publication_id,''),COALESCE(i.remote_source_id,'')
 FROM unresolved_watch_changes i JOIN content_sources s ON s.id=i.source_id
 WHERE s.provider=? AND s.external_id=? AND s.edition_id=? AND i.producer=? AND i.action=?`, w.Provider, w.SourceID, w.EditionID, w.Producer, action).Scan(&c.Seq, &c.Interval, &watch, &publication, &remote)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if (watch != "" && watch != w.WatchID) || (publication != "" && publication != w.PublicationID) || (remote != "" && remote != w.RemoteSourceID) {
		return c, ErrSourceConflict
	}
	c.Existing = true
	return c, nil
}

func (s *Store) BeginWatchConfirmation(ctx context.Context, id WatchIdentity) (WatchCommand, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchCommand{}, err
	}
	defer tx.Rollback()
	var linked bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watch_links w JOIN content_sources s ON s.id=w.content_source_id WHERE s.provider=? AND s.external_id=?)`, id.Provider, id.SourceID).Scan(&linked); err != nil {
		return WatchCommand{}, err
	}
	if linked {
		return WatchCommand{}, ErrSourceConflict
	}
	c, err := pendingWatch(ctx, tx, WatchLink{WatchIdentity: id}, "confirm")
	if err != nil || c.Existing {
		return c, err
	}
	c.Seq, err = appendWatch(ctx, tx, c, "pending", "", false)
	if err != nil {
		return WatchCommand{}, err
	}
	return c, tx.Commit()
}

// Claim the revision before issuing any write, including interval changes
// and scans which would otherwise leave the local desired state unchanged.
func (s *Store) BeginWatchAction(ctx context.Context, expected WatchLink, action string, interval int64) (WatchCommand, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchCommand{}, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return WatchCommand{}, err
	}
	if !w.Owned || w.Desired == "detached" || action == "scan" && w.Desired != "active" {
		return WatchCommand{}, ErrSourceConflict
	}
	if err := checkImportBinding(ctx, tx, w); err != nil {
		return WatchCommand{}, err
	}
	c, err := pendingWatch(ctx, tx, w, action)
	if err != nil {
		return WatchCommand{}, err
	}

	if err := checkWatchIdle(ctx, tx, w); err != nil {
		return WatchCommand{}, err
	}
	if c.Existing && c.Interval == interval {
		return c, nil
	}
	switch action {
	case "pause":
		w.Desired = "paused"
	case "resume":
		w.Desired = "active"
	case "interval", "scan":
	default:
		return WatchCommand{}, ErrInvalidInput
	}
	c = WatchCommand{WatchLink: w, Action: action, Interval: interval}
	c.Revision++
	c.Seq, err = appendWatch(ctx, tx, c, "pending", "", false)
	if err != nil {
		return WatchCommand{}, err
	}
	c.WatchLink, err = saveWatch(ctx, tx, w)
	return c, err
}

// CompleteWatchAction records the response without crossing a later
// decision. A failed acknowledgement leaves the original intent pending.
func (s *Store) CompleteWatchAction(ctx context.Context, c WatchCommand, stage, state, scan string, partial bool) (WatchLink, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchLink{}, err
	}
	defer tx.Rollback()
	if c.Seq == 0 {
		return WatchLink{}, ErrInvalidInput
	}
	if c.Action != "confirm" {
		w, err := loadWatchForUpdate(ctx, tx, c.WatchLink)
		if err != nil {
			return WatchLink{}, err
		}
		if err := checkImportBinding(ctx, tx, w); err != nil {
			return WatchLink{}, err
		}
		c.WatchLink = w
	}
	active, err := pendingWatch(ctx, tx, c.WatchLink, c.Action)
	if err != nil {
		return WatchLink{}, err
	}
	if active.Seq != c.Seq || active.Interval != c.Interval {
		return WatchLink{}, ErrSourceConflict
	}
	if c.Action == "scan" && stage == "unverified" {
		// An explicit acknowledgement closes a lost scan as unknown. Consume
		// its revision so that replay cannot turn into another scan.
		w := c.WatchLink
		c.Revision++
		if _, err := appendWatch(ctx, tx, c, stage, "unknown", false); err != nil {
			return WatchLink{}, err
		}
		return saveWatch(ctx, tx, w)
	}
	if c.Action == "scan" || c.Action == "confirm" {
		if _, err := appendWatch(ctx, tx, c, stage, scan, partial); err != nil {
			return WatchLink{}, err
		}
		return c.WatchLink, tx.Commit()
	}
	return finishObservation(ctx, tx, c, state, stage)
}

func finishObservation(ctx context.Context, tx *sql.Tx, c WatchCommand, state, stage string) (WatchLink, error) {
	w := c.WatchLink
	w.Observed = state
	c.WatchLink = w
	c.Revision++
	if _, err := appendWatch(ctx, tx, c, stage, "", false); err != nil {
		return WatchLink{}, err
	}
	return saveWatch(ctx, tx, w)
}

// ReconcileWatchAction relates only observed desired state or an exact
// schedule to a command. Passive scans cannot prove which request ran.
func (s *Store) ReconcileWatchAction(ctx context.Context, expected WatchLink, state string, interval int64) (WatchLink, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchLink{}, false, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return WatchLink{}, false, err
	}
	if w.Desired == "detached" {
		return w, false, ErrSourceConflict
	}
	if err := checkImportBinding(ctx, tx, w); err != nil {
		return w, false, err
	}
	if state != "active" && state != "paused" {
		return w, false, nil
	}
	matched := false
	for _, action := range []string{"pause", "resume", "interval"} {
		if action == "pause" && state != "paused" || action == "resume" && state != "active" {
			continue
		}
		c, err := pendingWatch(ctx, tx, w, action)
		if err != nil {
			return w, false, err
		}
		if !c.Existing || action == "interval" && interval != c.Interval {
			continue
		}
		c.Observed = state
		c.Revision++
		if _, err := appendWatch(ctx, tx, c, "reconciled", "", false); err != nil {
			return w, false, err
		}
		matched = true
	}
	if !matched {
		return w, false, nil
	}
	w.Observed = state
	w, err = saveWatch(ctx, tx, w)
	return w, err == nil, err
}

// Coordinate separate processes until a response or the end of the
// bounded RPC window. A retry for the same command only reads back.
func checkWatchIdle(ctx context.Context, tx *sql.Tx, w WatchLink) error {
	var busy bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM unresolved_watch_changes i JOIN change_log l USING(seq)
 WHERE i.producer=? AND i.watch_id=? AND i.lost=0 AND julianday(l.recorded_at)>julianday('now','-30 seconds'))`, w.Producer, w.WatchID).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return ErrSourceConflict
	}
	return nil
}
