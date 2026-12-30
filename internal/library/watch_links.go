package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// WatchIdentity separates the two source namespaces. SourceID is the
// external book key in Media Core, RemoteSourceID belongs to the producer.
type WatchIdentity struct {
	Producer       string `json:"producer"`
	WatchID        string `json:"watch_id"`
	PublicationID  string `json:"publication_id"`
	RemoteSourceID string `json:"remote_source_id"`
	Provider       string `json:"provider"`
	SourceID       string `json:"source_id"`
	EditionID      string `json:"edition_id"`
}

type WatchLink struct {
	WatchIdentity
	Owned      bool   `json:"owned"`
	Desired    string `json:"desired"`
	Observed   string `json:"observed"`
	Generation string `json:"generation"`
	Cursor     string `json:"event_cursor"`
	Revision   int64  `json:"revision"`
	UpdatedAt  string `json:"updated_at"`
}

var ErrWatchNotFound = errors.New("library: watch link not found")
var ErrWatchInboxFull = errors.New("library: watch inbox full")

const watchQuery = `SELECT w.producer,w.watch_id,w.publication_id,w.remote_source_id,
 s.provider,s.external_id,w.edition_id,w.owned,w.desired,w.observed,
 w.generation,w.event_cursor,w.revision,w.updated_at
 FROM watch_links w JOIN content_sources s ON s.id=w.content_source_id`

func readWatch(row interface{ Scan(...any) error }) (WatchLink, error) {
	var w WatchLink
	err := row.Scan(&w.Producer, &w.WatchID, &w.PublicationID, &w.RemoteSourceID, &w.Provider, &w.SourceID,
		&w.EditionID, &w.Owned, &w.Desired, &w.Observed, &w.Generation, &w.Cursor, &w.Revision, &w.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return WatchLink{}, ErrWatchNotFound
	}
	return w, err
}

func (s *Store) WatchForSource(ctx context.Context, provider, sourceID string) (WatchLink, error) {
	return readWatch(s.db.QueryRowContext(ctx, watchQuery+" WHERE s.provider=? AND s.external_id=?", provider, sourceID))
}

// ConfirmWatch requires a previously verified content binding. Even a
// duplicate add after a lost reply cannot elevate ownership or change state.
func (s *Store) ConfirmWatch(ctx context.Context, id WatchIdentity, owned bool) (WatchLink, error) {
	return s.CommitWatchConfirmation(ctx, id, owned, 0, false, "")
}

func (s *Store) CommitWatchConfirmation(ctx context.Context, id WatchIdentity, owned bool, intent int64, reconciled bool, observed string) (WatchLink, error) {
	id.Producer = strings.ToLower(strings.TrimSpace(id.Producer))
	id.Provider = strings.ToLower(strings.TrimSpace(id.Provider))
	if id.Provider == "narou" {
		id.SourceID = strings.ToLower(strings.TrimSpace(id.SourceID))
	}
	for _, v := range []string{id.Provider, id.SourceID, id.Producer, id.WatchID, id.PublicationID, id.RemoteSourceID, id.EditionID} {
		if !validSourceID(v) {
			return WatchLink{}, ErrInvalidInput
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchLink{}, err
	}
	defer tx.Rollback()
	inserted, err := tx.ExecContext(ctx, `INSERT INTO watch_links
 (producer,watch_id,publication_id,remote_source_id,content_source_id,edition_id,owned,desired,observed,updated_at)
 SELECT ?,?,?,?,id,edition_id,?,'active','unknown',? FROM content_sources
 WHERE provider=? AND external_id=? AND edition_id=?

 ON CONFLICT DO NOTHING`, id.Producer, id.WatchID, id.PublicationID, id.RemoteSourceID, owned, nowUTC(),
		id.Provider, id.SourceID, id.EditionID)
	if err != nil {
		return WatchLink{}, err
	}
	w, err := readWatch(tx.QueryRowContext(ctx, watchQuery+" WHERE w.producer=? AND w.watch_id=?", id.Producer, id.WatchID))
	if err != nil && !errors.Is(err, ErrWatchNotFound) {
		return WatchLink{}, err
	}
	if w.WatchIdentity != id || owned && !w.Owned {
		return WatchLink{}, ErrSourceConflict
	}
	if err := checkImportBinding(ctx, tx, w); err != nil {
		return WatchLink{}, err
	}
	if n, err := inserted.RowsAffected(); err != nil {
		return WatchLink{}, err
	} else if n == 1 {
		stage := "confirmed"
		if reconciled {
			stage = "reconciled"
		}
		// Make the first verified observation part of the same commit.
		// An adopted paused watch never appears active in the journal.
		detail := w
		if observed != "" {
			if observed != "active" && observed != "paused" {
				return WatchLink{}, ErrInvalidInput
			}
			w.Observed = observed
			if !owned {
				w.Desired = observed
			}
			detail = w
			detail.Revision++
		}
		if _, err := appendWatch(ctx, tx, WatchCommand{WatchLink: detail, Seq: intent, Action: "confirm"}, stage, "", false); err != nil {
			return WatchLink{}, err
		}
		if observed != "" {
			return saveWatch(ctx, tx, w)
		}
	}
	return w, tx.Commit()
}

func checkImportBinding(ctx context.Context, tx *sql.Tx, w WatchLink) error {
	var conflict bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM import_bindings WHERE namespace=? AND publication_id=? AND state='active' AND edition_id<>?)`, w.Producer, w.PublicationID, w.EditionID).Scan(&conflict); err != nil {
		return err
	}
	if conflict {
		return ErrSourceConflict
	}
	return nil
}

func loadWatchForUpdate(ctx context.Context, tx *sql.Tx, expected WatchLink) (WatchLink, error) {
	w, err := readWatch(tx.QueryRowContext(ctx, watchQuery+" WHERE w.producer=? AND w.watch_id=?", expected.Producer, expected.WatchID))
	if err != nil {
		return WatchLink{}, err
	}
	if w.WatchIdentity != expected.WatchIdentity || w.Revision != expected.Revision {
		return WatchLink{}, ErrSourceConflict
	}
	return w, nil
}

func saveWatch(ctx context.Context, tx *sql.Tx, w WatchLink) (WatchLink, error) {
	w.UpdatedAt = nowUTC()
	result, err := tx.ExecContext(ctx, `UPDATE watch_links SET desired=?,observed=?,generation=?,event_cursor=?,updated_at=?,revision=revision+1
 WHERE producer=? AND watch_id=? AND revision=?`, w.Desired, w.Observed, w.Generation, w.Cursor, w.UpdatedAt, w.Producer, w.WatchID, w.Revision)
	if err != nil {
		return WatchLink{}, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return WatchLink{}, ErrSourceConflict
	}
	w.Revision++
	return w, tx.Commit()
}

// SetWatchDesired records explicit local intent only. Detaching retires
// automatic acquisition in the same transaction and retains all history.
// A deliberate reconnect never enables downloads on its own.
func (s *Store) SetWatchDesired(ctx context.Context, expected WatchLink, desired string) (WatchLink, error) {
	return s.setWatchDesired(ctx, expected, desired, false)
}

// SetWatchDesiredIfIdle serializes interactive disconnect and reconnect
// against pending remote commands. The underlying store still supports
// superseding a pending intent with an authoritative local decision.
func (s *Store) SetWatchDesiredIfIdle(ctx context.Context, expected WatchLink, desired string) (WatchLink, error) {
	return s.setWatchDesired(ctx, expected, desired, true)
}

func (s *Store) setWatchDesired(ctx context.Context, expected WatchLink, desired string, requireIdle bool) (WatchLink, error) {
	ctx = store.ChangeGroup(ctx)
	if desired != "active" && desired != "paused" && desired != "detached" {
		return WatchLink{}, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchLink{}, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return WatchLink{}, err
	}
	if requireIdle {
		if err := checkWatchIdle(ctx, tx, w); err != nil {
			return WatchLink{}, err
		}
	}
	if w.Desired == desired {
		return w, nil
	}
	if desired == "detached" {
		now := nowUTC()
		res, err := tx.ExecContext(ctx, `INSERT INTO acquisition_policies(provider,source_id,mode,enabled,created_at,updated_at)
  VALUES(?,?,'manual',0,?,?) ON CONFLICT(provider,source_id) DO UPDATE SET enabled=0,updated_at=excluded.updated_at WHERE enabled<>0`, w.Provider, w.SourceID, now, now)
		if err != nil {
			return WatchLink{}, err
		}
		if err := logPolicy(ctx, tx, res, w.Provider, w.SourceID); err != nil {
			return WatchLink{}, err
		}
	}
	if desired == "detached" || w.Desired == "detached" {
		action := "disconnect"
		if desired != "detached" {
			action = "reconnect"
			if err := checkImportBinding(ctx, tx, w); err != nil {
				return WatchLink{}, err
			}
			w.Observed = desired
		}
		cmd := WatchCommand{WatchLink: w, Action: action}
		cmd.Desired = desired
		cmd.Revision++
		if _, err := appendWatch(ctx, tx, cmd, "local", "", false); err != nil {
			return WatchLink{}, err
		}
	}
	w.Desired = desired
	return saveWatch(ctx, tx, w)
}

type WatchObservation struct {
	State      string
	Generation string // trusted inventory only, empty retains prior evidence
	NextCursor string // opaque, per producer and fixed watch filter
	Events     []json.RawMessage
}

const MaxWatchPending = 256

// ObserveWatch commits the per-watch event page and cursor together. Empty
// pages do not advance the checkpoint. A stale worker cannot undo a detach.
func (s *Store) ObserveWatch(ctx context.Context, expected WatchLink, page WatchObservation) (WatchLink, error) {
	switch page.State {
	case "unknown", "active", "paused", "removed", "unavailable":
	default:
		return WatchLink{}, ErrInvalidInput
	}
	if len(page.Events) > MaxWatchPending || len(page.NextCursor) > 4096 || len(page.Generation) > 256 || !utf8.ValidString(page.NextCursor) || !utf8.ValidString(page.Generation) {
		return WatchLink{}, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchLink{}, err
	}
	defer tx.Rollback()
	w, err := loadWatchForUpdate(ctx, tx, expected)
	if err != nil {
		return WatchLink{}, err
	}
	if w.Desired == "detached" {
		return WatchLink{}, ErrSourceConflict
	}
	if err := checkImportBinding(ctx, tx, w); err != nil {
		return WatchLink{}, err
	}
	w.Observed = page.State
	if page.Generation != "" {
		if !advancesGeneration(w.Generation, page.Generation) {
			return WatchLink{}, ErrRevisionConflict
		}
		w.Generation = page.Generation
	}
	if len(page.Events) > 0 {
		if err := spoolWatch(ctx, tx, w, page.Events); err != nil {
			return WatchLink{}, err
		}
		if page.NextCursor != "" {
			w.Cursor = page.NextCursor
		}
	}
	return saveWatch(ctx, tx, w)
}

func watchEventID(w WatchLink, raw json.RawMessage) (string, error) {
	var ev struct {
		Version     string `json:"schema_version"`
		ID          string `json:"event_id"`
		Watch       string `json:"watch_id"`
		Source      string `json:"source_id"`
		Publication string `json:"publication_id"`
		Reference   string `json:"external_work_reference"`
		Alias       string `json:"external_work_ref"`
	}
	if len(raw) > 262144 || !utf8.Valid(raw) || json.Unmarshal(raw, &ev) != nil || ev.Version != "1.0" || !validSourceID(ev.ID) {
		return "", ErrInvalidInput
	}
	if ev.Watch != w.WatchID || ev.Source != w.RemoteSourceID || ev.Publication != w.PublicationID ||
		(w.Provider == "narou" && ev.Reference != "ncode:"+strings.ToUpper(w.SourceID)) ||
		(ev.Alias != "" && ev.Alias != ev.Reference) {
		return "", ErrSourceConflict
	}
	return ev.ID, nil
}

func spoolWatch(ctx context.Context, tx *sql.Tx, w WatchLink, events []json.RawMessage) error {
	for _, raw := range events {
		id, err := watchEventID(w, raw)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO watch_inbox(producer,watch_id,event_id,payload) VALUES(?,?,?,?)
   ON CONFLICT(producer,event_id) DO NOTHING`, w.Producer, w.WatchID, id, string(raw))
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			var old string
			if err := tx.QueryRowContext(ctx, `SELECT payload FROM watch_inbox WHERE producer=? AND event_id=?`, w.Producer, id).Scan(&old); err != nil {
				return err
			}
			if old != string(raw) && !sameWatchEvent([]byte(old), raw) {
				return fmt.Errorf("%w: divergent watch event", ErrSourceConflict)
			}
		}
	}
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM watch_inbox WHERE producer=? AND watch_id=?", w.Producer, w.WatchID).Scan(&count); err != nil {
		return err
	}
	if count > MaxWatchPending {
		return ErrWatchInboxFull
	}
	return nil
}

// Match the metadata projection's equality rule while retaining the first wire payload.
func sameWatchEvent(a, b []byte) bool {
	left, err := importer.CanonicalJSON(a)
	if err != nil {
		return false
	}
	right, err := importer.CanonicalJSON(b)
	return err == nil && left == right
}
