package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/importer"
)

var ErrWatchQuarantined = errors.New("library: divergent event, operator review required")

// A turn fences overlapping invocations without holding a SQLite lock during
// MCP reads. The live cursor is the per-watch cursor on the link itself.
type ReplayTurn struct {
	WatchLink
	Turn        int64
	AuditCursor string
	AuditRepair bool
}

// ReplayTargets includes unbound streams so metadata can remain pending.
// Rotate failing and quarantined watches too. One cannot monopolize a tick.
func (s *Store) ReplayTargets(ctx context.Context, limit int) ([]WatchLink, error) {
	if limit < 1 || limit > 32 {
		return nil, ErrInvalidInput
	}
	rows, err := s.db.QueryContext(ctx, watchQuery+`
 LEFT JOIN watch_replay r USING(producer,watch_id)
 JOIN editions e ON e.id=s.edition_id JOIN works k ON k.id=e.work_id
 WHERE w.producer=? AND s.provider='narou' AND w.desired='active'
 AND k.archived_at IS NULL AND e.archived_at IS NULL
 ORDER BY COALESCE(r.turn,0),w.watch_id LIMIT ?`, importer.DefaultNamespace, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []WatchLink
	for rows.Next() {
		w, err := readWatch(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, rows.Err()
}

func (s *Store) BeginReplay(ctx context.Context, expected WatchLink) (ReplayTurn, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ReplayTurn{}, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return ReplayTurn{}, err
	}
	if w.Desired != "active" || w.Producer != importer.DefaultNamespace || w.Provider != "narou" {
		return ReplayTurn{}, ErrSourceConflict
	}
	// The inventory transaction uses the link revision for its CAS.
	// If this turn replaces an unfinished one, invalidate any still-in-flight
	// snapshot before releasing the writer lock. A normal successful poll
	// keeps its revision when nothing changes.
	var replacing bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM watch_replay WHERE producer=? AND watch_id=? AND ready=0)", w.Producer, w.WatchID).Scan(&replacing); err != nil {
		return ReplayTurn{}, err
	}
	t := ReplayTurn{WatchLink: w}
	err = tx.QueryRowContext(ctx, `INSERT INTO watch_replay(producer,watch_id,turn,last_seq)
 VALUES(?,?,(SELECT COALESCE(MAX(turn),0)+1 FROM watch_replay),
 (SELECT COALESCE((SELECT MAX(seq) FROM watch_inventory_changes WHERE producer=h.producer AND watch_id=h.watch_id),0)
 FROM watch_inventory_heads h WHERE h.producer=? AND h.watch_id=?))
 ON CONFLICT(producer,watch_id) DO UPDATE SET turn=excluded.turn,ready=0
 RETURNING turn,audit_cursor,audit_repair`, w.Producer, w.WatchID, w.Producer, w.WatchID).Scan(&t.Turn, &t.AuditCursor, &t.AuditRepair)
	if err != nil {
		return ReplayTurn{}, err
	}
	var held bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM watch_event_conflicts WHERE producer=? AND watch_id=?)", t.Producer, t.WatchID).Scan(&held)
	if err != nil {
		return ReplayTurn{}, err
	}
	if replacing && !held {
		t.WatchLink, err = saveWatch(ctx, tx, w)
	} else {
		err = tx.Commit()
	}
	if err != nil {
		return ReplayTurn{}, err
	}
	if held {
		return t, ErrWatchQuarantined
	}
	return t, nil
}

func (t ReplayTurn) check(ctx context.Context, tx *sql.Tx) error {
	w, err := loadWatchForUpdate(ctx, tx, t.WatchLink)
	if err != nil {
		return err
	}
	var current bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watch_replay r WHERE r.producer=? AND r.watch_id=? AND r.turn=? AND r.ready=0
 AND NOT EXISTS(SELECT 1 FROM watch_event_conflicts c WHERE c.producer=r.producer AND c.watch_id=r.watch_id))`, t.Producer, t.WatchID, t.Turn).Scan(&current); err != nil {
		return err
	}
	if !current || w.Desired != "active" || w != t.WatchLink {
		return ErrSourceConflict
	}
	return checkImportBinding(ctx, tx, w)
}

// ReplayBatch holds the two bounded reads. Next is empty on an empty
// live page. A short audit page finishes the prefix pass.
type ReplayBatch struct {
	State                     string
	Next, AuditNext           string
	AuditChecked, CursorReset bool
	Events                    []json.RawMessage
}

func (t ReplayTurn) quarantine(ctx context.Context, tx *sql.Tx, id string, old, raw []byte) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO watch_event_conflicts(producer,watch_id,event_id,original_sha256,received_sha256,observed_at)
 VALUES(?,?,?,?,?,?)`, t.Producer, t.WatchID, id, SHA256(old), SHA256(raw), nowUTC())
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return ErrWatchQuarantined
}

// SpoolReplay never changes the first payload or skips over a divergence.
// A quarantined page can retain its valid prefix but neither cursor advances.
func (s *Store) SpoolReplay(ctx context.Context, t ReplayTurn, b ReplayBatch) (ReplayTurn, error) {
	if len(b.Events) > 32 || len(b.Next) > 1024 || len(b.AuditNext) > 1024 {
		return t, ErrInvalidInput
	}
	switch b.State {
	case "active":
	case "removed", "paused", "unavailable":
		if len(b.Events) != 0 || b.Next != "" || b.AuditNext != t.AuditCursor {
			return t, ErrInvalidInput
		}
	default:
		return t, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return t, err
	}
	defer tx.Rollback()
	if err := t.check(ctx, tx); err != nil {
		return t, err
	}
	seen := map[string]bool{"": true}
	for _, raw := range b.Events {
		id, err := watchEventID(t.WatchLink, raw)
		if err != nil {
			return t, err
		}
		seen[id] = true
		var old, ns, status string
		// A completed inbox item has been compacted into the original import
		// plus its acquisition disposition. Recognize both before re-spooling.
		err = tx.QueryRowContext(ctx, `SELECT i.raw_payload,i.namespace,COALESCE(a.status,'')
 FROM import_events i LEFT JOIN acquisition_event_state a USING(event_id) WHERE i.event_id=?`, id).Scan(&old, &ns, &status)
		if err == nil {
			if ns != t.Producer || !sameWatchEvent([]byte(old), raw) {
				return t, t.quarantine(ctx, tx, id, []byte(old), raw)
			}
			if status != "" && status != "unbound" {
				continue
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return t, err
		}
		// An event accepted by MCP can still be unusable by the metadata
		// importer. Validate before moving the checkpoint or storing a poison row.
		msg := ReplayMessage{EventID: id, Raw: raw}
		decoded, err := importer.DecodeBytes(msg.Envelope(), importer.DefaultEnvelopeBytes, 1)
		if err != nil || len(decoded.Events) != 1 || decoded.Events[0].EventID != id {
			return t, ErrInvalidInput
		}
		if err := spoolWatch(ctx, tx, t.WatchLink, []json.RawMessage{raw}); err != nil {
			if errors.Is(err, ErrSourceConflict) {
				if e := tx.QueryRowContext(ctx, "SELECT payload FROM watch_inbox WHERE producer=? AND event_id=?", t.Producer, id).Scan(&old); e != nil {
					return t, e
				}
				return t, t.quarantine(ctx, tx, id, []byte(old), raw)
			}
			return t, err
		}
	}
	if !seen[b.Next] || b.State == "active" && !seen[b.AuditNext] {
		return t, ErrInvalidInput
	}
	// A short live page alone does not prove that the restarted
	// audit pass reached the end. Hold across ticks, pauses and restarts.
	if b.AuditChecked {
		t.AuditRepair = (t.AuditRepair || b.CursorReset) && b.AuditNext != ""
	}
	if _, err := tx.ExecContext(ctx, "UPDATE watch_replay SET audit_cursor=?,audit_repair=? WHERE producer=? AND watch_id=?", b.AuditNext, t.AuditRepair, t.Producer, t.WatchID); err != nil {
		return t, err
	}
	t.AuditCursor = b.AuditNext
	if t.Observed == b.State && (b.Next == "" || b.Next == t.Cursor) {
		return t, tx.Commit()
	}
	t.Observed = b.State
	if b.Next != "" {
		t.Cursor = b.Next
	}
	t.WatchLink, err = saveWatch(ctx, tx, t.WatchLink)
	return t, err
}

type ReplayMessage struct {
	EventID string
	Raw     json.RawMessage
}

// Wrap without re-encoding the event. The canonical import path owns
// equality, the pending queue and the original wire bytes.
func (item ReplayMessage) Envelope() []byte {
	raw := append([]byte(`{"schema_version":"1.0","ok":true,"data":{"events":[`), item.Raw...)
	raw = append(raw, `]}}`...)
	return raw
}

func (s *Store) ReplayLag(ctx context.Context, t ReplayTurn) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM watch_inbox WHERE producer=? AND watch_id=?", t.Producer, t.WatchID).Scan(&n)
	return n, err
}

func (s *Store) NextMetadata(ctx context.Context, t ReplayTurn) (ReplayMessage, error) {
	var m ReplayMessage
	var payload string
	err := s.db.QueryRowContext(ctx, `SELECT event_id,payload FROM watch_inbox WHERE producer=? AND watch_id=? AND metadata_done=0 ORDER BY seq LIMIT 1`, t.Producer, t.WatchID).Scan(&m.EventID, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return m, nil
	}
	m.Raw = json.RawMessage(payload)
	return m, err
}

// The importer can commit before this acknowledgement. Compare the
// original after a retry, including a race with an independent CLI import.
func (s *Store) AcknowledgeMetadata(ctx context.Context, t ReplayTurn, m ReplayMessage) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := t.check(ctx, tx); err != nil {
		return err
	}
	var raw, ns string
	if err := tx.QueryRowContext(ctx, "SELECT raw_payload,namespace FROM import_events WHERE event_id=?", m.EventID).Scan(&raw, &ns); err != nil {
		return err
	}
	if ns != t.Producer || !sameWatchEvent([]byte(raw), m.Raw) {
		return t.quarantine(ctx, tx, m.EventID, []byte(raw), m.Raw)
	}
	res, err := tx.ExecContext(ctx, `UPDATE watch_inbox SET metadata_done=1 WHERE producer=? AND watch_id=? AND event_id=? AND payload=?`, t.Producer, t.WatchID, m.EventID, string(m.Raw))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrSourceConflict
	}
	return tx.Commit()
}

// FinishReplay records the acquisition disposition and request in one
// transaction. Raw payloads remain in import_events. Compact only rows with
// both immutable metadata and an acquisition receipt. A cursor repair or
// inbox drain may reconcile without authorizing any side effect yet.
func (s *Store) FinishReplay(ctx context.Context, t ReplayTurn, grant string, caughtUp bool) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err := t.check(ctx, tx); err != nil {
		return "", err
	}
	source, live, err := inventoryGrant(ctx, tx, t.WatchLink)
	if err != nil {
		return "", err
	}
	if grant == "" || live != grant || t.Observed != "active" {
		return "", ErrSourceConflict
	}
	var seq int64
	var pending, automatic bool
	err = tx.QueryRowContext(ctx, `SELECT r.last_seq,EXISTS(SELECT 1 FROM watch_inbox b
 LEFT JOIN import_events i ON i.event_id=b.event_id AND i.namespace=b.producer AND i.publication_id=?
 WHERE b.producer=r.producer AND b.watch_id=r.watch_id AND (b.metadata_done=0 OR i.id IS NULL)),
 EXISTS(SELECT 1 FROM acquisition_policies WHERE provider=? AND source_id=? AND enabled=1 AND mode='automatic')
 FROM watch_replay r JOIN watch_inventory_heads h USING(producer,watch_id)
 WHERE r.producer=? AND r.watch_id=? AND h.generation=? AND r.last_seq IS NOT NULL AND (r.audit_repair=0 OR NOT ?)`, t.PublicationID, t.Provider, t.SourceID, t.Producer, t.WatchID, t.Generation, caughtUp).Scan(&seq, &pending, &automatic)
	if errors.Is(err, sql.ErrNoRows) || pending {
		return "", ErrSourceConflict
	}
	if err != nil {
		return "", err
	}
	job := ""
	if caughtUp {
		job, seq, err = t.planInventory(ctx, tx, source, seq, automatic)
		if err != nil {
			return "", err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO acquisition_event_state(event_id,status,job_id,detail,processed_at)
 SELECT event_id,'inventory_confirmed',NULLIF(?,''),?,? FROM watch_inbox
 WHERE producer=? AND watch_id=? AND metadata_done=1
 ON CONFLICT(event_id) DO UPDATE SET status=excluded.status,job_id=excluded.job_id,detail=excluded.detail,processed_at=excluded.processed_at
 WHERE acquisition_event_state.status='unbound'`, job, t.Generation, nowUTC(), t.Producer, t.WatchID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM watch_inbox WHERE producer=? AND watch_id=? AND metadata_done=1
 AND EXISTS(SELECT 1 FROM acquisition_event_state a WHERE a.event_id=watch_inbox.event_id AND a.status<>'unbound')`, t.Producer, t.WatchID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE watch_replay SET last_seq=?,ready=?,grant_id=? WHERE producer=? AND watch_id=?`, seq, caughtUp, grant, t.Producer, t.WatchID); err != nil {
		return "", err
	}
	return job, tx.Commit()
}

// The first snapshot sets last_seq. Only later discoveries and changed
// published originals can enter this queue. Remote removals are retained
// as observations and never implicitly delete a local chapter. Drain at
// most fifty changed keys in one request. Use monotonically increasing
// sequence numbers, never chapter arithmetic or wall-clock ordering.
func (t ReplayTurn) planInventory(ctx context.Context, tx *sql.Tx, source string, after int64, automatic bool) (string, int64, error) {
	var high int64
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq),0) FROM watch_inventory_changes WHERE producer=? AND watch_id=? AND generation IS NOT NULL`, t.Producer, t.WatchID).Scan(&high)
	if err != nil {
		return "", 0, err
	}
	if !automatic || high <= after {
		return "", max(high, after), nil
	}
	rows, err := tx.QueryContext(ctx, `WITH changes AS (
 SELECT number,MAX(seq) AS last,MAX(change='discovered') AS discovered,MAX(change IN ('changed','restored')) AS edited
 FROM watch_inventory_changes WHERE producer=? AND watch_id=? AND seq>? AND generation IS NOT NULL GROUP BY number)
 SELECT h.number,h.last,c.number IS NOT NULL
 FROM changes h JOIN acquisition_remote_chapters r ON r.provider=? AND r.source_id=? AND r.number=h.number
 JOIN content_sources s ON s.id=?
 LEFT JOIN content_chapters c ON c.source_id=s.id AND c.revision_id=s.current_revision AND c.number=h.number
 WHERE r.removed_at IS NULL AND ((c.number IS NULL AND h.discovered) OR (c.number IS NOT NULL AND h.edited AND r.dirty))
 ORDER BY h.last LIMIT 51`, t.Producer, t.WatchID, after, t.Provider, t.SourceID, source)
	if err != nil {
		return "", 0, err
	}
	defer rows.Close()
	missing, refresh := []int{}, []int{}
	var end int64
	for rows.Next() {
		var n int
		var present bool
		if len(missing)+len(refresh) == 50 {
			high = end
			break
		}
		if err := rows.Scan(&n, &end, &present); err != nil {
			return "", 0, err
		}
		if present {
			refresh = append(refresh, n)
		} else {
			missing = append(missing, n)
		}
	}
	if err := rows.Err(); err != nil {
		return "", 0, err
	}
	if err := rows.Close(); err != nil {
		return "", 0, err
	}
	if len(missing)+len(refresh) == 0 {
		return "", high, nil
	}
	slices.Sort(missing)
	slices.Sort(refresh)
	token := "inventory/" + t.WatchID + "/" + strconv.FormatInt(end, 10)
	in := DownloadJobInput{Provider: t.Provider, SourceID: t.SourceID, RequestedBy: t.Producer, Trigger: "inventory", RefreshToken: token}
	hash, err := downloadRequestHashDetail(t.Provider, t.SourceID, missing, refresh, []int{}, token)
	if err != nil {
		return "", 0, err
	}
	id, err := insertDownload(ctx, tx, in, in.Trigger, hash, missing, refresh, []int{})
	return id, high, err
}
