package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

var (
	ErrUndoStale       = errors.New("undo: target changed")
	ErrUndoReversed    = errors.New("undo: already reversed")
	ErrUndoUnsupported = errors.New("undo: no supported correction")
	ErrUndoReplay      = errors.New("undo: request already used")
)

// Only this selector comes back from the caller. Rebuild the compensation
// from the event and retained rows on every confirmation.
type UndoTarget struct {
	ParentRevision int64  `json:"parent_revision,omitempty"`
	Seq            int64  `json:"seq"`
	WorkID         string `json:"work_id"`
	EditionID      string `json:"edition_id,omitempty"`
	Revision       int64  `json:"revision"`
}

// Use pointer fields for optional progress attributes so an explicitly
// empty label remains distinguishable from an absent label.
type UndoValue struct {
	ChangeValue
	Total         *string `json:"total,omitempty"`
	ProgressLabel *string `json:"progress_label,omitempty"`
	ObservedAt    string  `json:"observed_at,omitempty"`
}

type UndoPreview struct {
	Titles         []TitleDelta        `json:"titles,omitempty"`
	CommentChanged bool                `json:"comment_changed,omitempty"`
	Target         UndoTarget          `json:"target"`
	Operation      ChangeOperation     `json:"operation"`
	Correction     ChangeOperation     `json:"correction"`
	Unit           domain.ProgressUnit `json:"unit,omitempty"`
	Current        UndoValue           `json:"current"`
	Restore        UndoValue           `json:"restore"`
}
type UndoReceipt struct {
	Seq      int64 `json:"seq"`
	Reverses int64 `json:"reverses_seq"`
	Revision int64 `json:"revision"`
}

type undoPlan struct {
	UndoPreview
	record  string
	details func(int64) error
	release func()
	write   func(time.Time, JournalInput) (Change, error)
}

func (d *Database) PreviewUndo(ctx context.Context, seq int64) (UndoPreview, error) {
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return UndoPreview{}, err
	}
	defer tx.Rollback()
	plan, err := d.planUndo(ctx, tx, seq)
	if plan.release != nil {
		defer plan.release()
	}
	if err != nil {
		return UndoPreview{}, err
	}
	return plan.UndoPreview, nil
}

func (d *Database) planUndo(ctx context.Context, tx *sql.Tx, seq int64) (undoPlan, error) {
	return d.planUndoAt(ctx, tx, seq, nil)
}

func (d *Database) planUndoAt(ctx context.Context, tx *sql.Tx, seq int64, cursor *batchCursor) (undoPlan, error) {
	var p undoPlan
	var known, reversed, hasInverse bool
	var result string
	var revision sql.NullInt64
	p.Target.Seq = seq
	err := tx.QueryRowContext(ctx, `SELECT operation,coalesce(work_id,''),coalesce(edition_id,''),after_revision,
 coalesce(record_id,''),before_known,coalesce(before_id,''),coalesce(after_id,''),outcome,
 reverses_seq IS NOT NULL, EXISTS(SELECT 1 FROM change_log WHERE reverses_seq=?)
 FROM change_log WHERE seq=?`, seq, seq).Scan(&p.Operation, &p.Target.WorkID, &p.Target.EditionID, &revision,
		&p.record, &known, &p.Restore.ID, &p.Current.ID, &result, &reversed, &hasInverse)
	if err != nil {
		return p, err
	}
	if hasInverse {
		return p, ErrUndoReversed
	}
	if p.Operation == CatalogDiscovered {
		return p, UndoUnavailable("manual_discovery")
	}
	switch p.Operation {
	case ChangeEditionAdded:
		return p, UndoUnavailable("edition_kept")
	case ReferenceAdded, ReferenceRetired, RelationCreated, RelationConfirmed, RelationReplaced, RelationRevoked, OriginCreated, OriginConfirmed, OriginReplaced, OriginRevoked, ReleaseBound, ReleaseRebound, ReleaseRevoked, ReleaseImported:
		return p, UndoUnavailable("manual_relationship")
	}
	if reversed || !known || result != "applied" || !revision.Valid {
		return p, ErrUndoUnsupported
	}
	p.Target.Revision = revision.Int64
	if cursor != nil {
		if cursor.original != p.Target.Revision {
			return p, ErrUndoStale
		}
		p.Target.Revision = cursor.live
	}
	switch p.Operation {
	case CoverSelected, CoverRetired:
		err = d.planCoverUndo(ctx, tx, &p)
	case ChangeArchived, ChangeUnarchived, ChangeMetadata, ChangeTitles, ChangeEntryCreated:
		err = d.planCatalogUndo(ctx, tx, &p)
	case NoteCreated, NoteEdited, NoteRetracted:
		err = planNoteUndo(ctx, tx, &p)
	case TagAttached, TagDetached:
		err = d.planTagUndo(ctx, tx, &p)
	case RatingSet:
		err = d.planRatingUndo(ctx, tx, &p, cursor)
	case ProgressRecorded, ProgressRetracted, ConsumptionSet, IntentionSet:
		err = d.planReadingUndo(ctx, tx, &p)
	default:
		err = ErrUndoUnsupported
	}
	return p, err
}

func (p undoPlan) apply(ctx context.Context, tx *sql.Tx, now time.Time, j JournalInput) (UndoReceipt, error) {
	change, err := p.write(now, j)
	if err != nil {
		return UndoReceipt{}, err
	}
	change.WorkID, change.EditionID = p.Target.WorkID, p.Target.EditionID
	change.ReversesSeq = &p.Target.Seq
	seq, err := AppendChange(ctx, tx, now, change)
	if err != nil {
		return UndoReceipt{}, err
	}
	if p.details != nil {
		if err = p.details(seq); err != nil {
			return UndoReceipt{}, err
		}
	}
	return UndoReceipt{Seq: seq, Reverses: p.Target.Seq, Revision: change.AfterRevision}, nil
}

// Check the journal under the same write lock before evaluating freshness.
// A lost response can be recovered even after a later edit.
func replayUndo(ctx context.Context, tx *sql.Tx, j JournalInput, out any) (bool, error) {
	var op, hash, actor, result string
	err := tx.QueryRowContext(ctx, "SELECT operation,request_hash,actor,result_json FROM mutation_journal WHERE request_id=?", j.RequestID).Scan(&op, &hash, &actor, &result)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if op != j.Operation || hash != j.RequestHash || actor != j.Actor {
		return false, ErrUndoReplay
	}
	return true, json.Unmarshal([]byte(result), out)
}
func (d *Database) ApplyUndo(ctx context.Context, now time.Time, target UndoTarget, j JournalInput) (UndoReceipt, error) {
	var receipt UndoReceipt
	if j.RequestID == "" || j.Operation != "undo_change" || j.RequestHash == "" || j.Actor == "" {
		return receipt, ErrUndoReplay
	}
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return receipt, err
	}
	defer tx.Rollback()
	if found, err := replayUndo(ctx, tx, j, &receipt); err != nil {
		return UndoReceipt{}, err
	} else if found {
		var matches bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM change_log WHERE seq=? AND work_id=? AND coalesce(edition_id,'')=? AND after_revision=?)`, target.Seq, target.WorkID, target.EditionID, target.Revision).Scan(&matches)
		if err != nil {
			return UndoReceipt{}, err
		}
		if !matches || target.Seq != receipt.Reverses {
			return UndoReceipt{}, ErrUndoReplay
		}
		return receipt, nil
	}
	plan, err := d.planUndo(ctx, tx, target.Seq)
	if plan.release != nil {
		defer plan.release()
	}
	if err != nil {
		return receipt, err
	}
	if target != plan.Target {
		return receipt, ErrUndoStale
	}
	result, err := plan.apply(ctx, tx, now, j)
	if err != nil {
		return receipt, err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return receipt, err
	}
	j.ResultJSON = string(encoded)
	if err = recordJournalTx(ctx, tx, j, now); err != nil {
		return receipt, err
	}
	var persisted UndoReceipt
	found, err := replayUndo(ctx, tx, j, &persisted)
	if err != nil {
		return receipt, err
	}
	if !found || persisted != result {
		return receipt, errors.New("undo: missing receipt")
	}
	if err = tx.Commit(); err != nil {
		return receipt, err
	}
	return result, nil
}

// A normal progress append is inverted by retracting that exact row.
// Retracting a correction would expose the wrong fallback, so recreate the
// prior observation in that case, including its original unit, time and total.
type readingRow struct {
	unit                domain.ProgressUnit
	value, total, label *string
	supersedes          string
	observed            string
}

func readingEvidence(ctx context.Context, tx *sql.Tx, op ChangeOperation, edition, id string) (readingRow, error) {
	var r readingRow
	if id == "" {
		return r, nil
	}
	var query string
	switch op {
	case ProgressRecorded, ProgressRetracted:
		query = "SELECT unit,position,total,label,coalesce(supersedes_id,''),observed_at FROM progress_observations"
	case IntentionSet:
		query = "SELECT '',value,NULL,NULL,coalesce(supersedes_id,''),observed_at FROM intention_observations"
	case ConsumptionSet:
		query = "SELECT '',value,NULL,NULL,coalesce(supersedes_id,''),observed_at FROM consumption_observations"
	default:
		return r, ErrUndoUnsupported
	}
	err := tx.QueryRowContext(ctx, query+" WHERE id=? AND edition_id=?", id, edition).Scan(&r.unit, &r.value, &r.total, &r.label, &r.supersedes, &r.observed)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrUndoUnsupported
	}
	return r, err
}

func (d *Database) currentReadingID(ctx context.Context, tx *sql.Tx, op ChangeOperation, edition string, unit domain.ProgressUnit) (string, error) {
	switch op {
	case IntentionSet:
		row, err := d.currentIntentionTx(ctx, tx, edition)
		if row != nil {
			return row.ID, err
		}
		return "", err
	case ConsumptionSet:
		row, err := d.currentConsumptionTx(ctx, tx, edition)
		if row != nil {
			return row.ID, err
		}
		return "", err
	default:
		row, err := d.currentProgressTx(ctx, tx, edition, unit)
		if row != nil {
			return row.ID, err
		}
		return "", err
	}
}
func (d *Database) planReadingUndo(ctx context.Context, tx *sql.Tx, p *undoPlan) error {
	edition := p.Target.EditionID
	if p.record == "" || edition == "" {
		return ErrUndoUnsupported
	}
	if _, err := requireEditionRevision(tx, ctx, edition, p.Target.Revision); err != nil {
		if errors.Is(err, ErrRevisionMismatch) {
			return ErrUndoStale
		}
		return err
	}
	record, err := readingEvidence(ctx, tx, p.Operation, edition, p.record)
	if err != nil {
		return err
	}
	p.Unit = record.unit
	current, err := d.currentReadingID(ctx, tx, p.Operation, edition, p.Unit)
	if err != nil {
		return err
	}
	if current != p.Current.ID {
		return ErrUndoStale
	}
	if p.Current.ID == p.Restore.ID || record.supersedes != "" && record.supersedes != p.Restore.ID {
		return ErrUndoUnsupported
	}
	if p.Operation == ProgressRetracted {
		if record.value != nil || record.supersedes == "" {
			return ErrUndoUnsupported
		}
	} else if p.record != current || record.value == nil {
		return ErrUndoUnsupported
	}
	prior, err := readingEvidence(ctx, tx, p.Operation, edition, p.Restore.ID)
	if err != nil {
		return err
	}
	if p.Restore.ID != "" && (prior.unit != p.Unit || prior.value == nil) {
		return ErrUndoUnsupported
	}
	active, err := readingEvidence(ctx, tx, p.Operation, edition, current)
	if err != nil {
		return err
	}
	if active.label != nil && len(*active.label) > 1024 || prior.label != nil && len(*prior.label) > 1024 {
		return ErrUndoUnsupported
	}
	p.Current.Total, p.Current.ProgressLabel, p.Current.ObservedAt = active.total, active.label, active.observed
	p.Restore.Total, p.Restore.ProgressLabel, p.Restore.ObservedAt = prior.total, prior.label, prior.observed
	if active.value != nil {
		p.Current.Value = *active.value
	}
	if prior.value != nil {
		p.Restore.Value = *prior.value
	}
	p.Correction = p.Operation
	switch p.Operation {
	case ProgressRecorded, ProgressRetracted:
		if !p.Unit.Valid() {
			return ErrUndoUnsupported
		}
		p.Correction = ProgressRecorded
		if record.supersedes == "" {
			p.Correction = ProgressRetracted
		}
		if prior.value != nil && ValidateProgressValues(p.Unit, *prior.value, prior.total) != nil {
			return ErrUndoUnsupported
		}
	case IntentionSet:
		if prior.value == nil {
			p.Restore.Value = IntentionNone
		}
		if !ValidIntentionValue(p.Restore.Value) {
			return ErrUndoUnsupported
		}
	case ConsumptionSet:
		if prior.value == nil {
			p.Restore.Value = ConsumptionUnknown
		}
		if !ValidConsumptionValue(p.Restore.Value) {
			return ErrUndoUnsupported
		}
	}
	p.write = func(now time.Time, j JournalInput) (Change, error) {
		id, err := domain.NewUUID()
		if err != nil {
			return Change{}, err
		}
		actor, err := json.Marshal(ProgressActor{Principal: j.Actor, Origin: j.Origin, Identity: j.Identity})
		if err != nil {
			return Change{}, err
		}
		observed := now
		if prior.observed != "" && p.Correction != ProgressRetracted {
			observed, err = parseInstant(prior.observed)
			if err != nil {
				return Change{}, err
			}
		}
		clock := p.Correction
		if clock == ProgressRetracted {
			clock = ProgressRecorded
		}
		stamp, err := observationTimestamp(ctx, tx, clock, edition, p.Unit, observed, now)
		if err != nil {
			return Change{}, err
		}
		switch p.Correction {
		case ProgressRecorded, ProgressRetracted:
			if err = d.checkProgressSupersede(ctx, tx, edition, p.record, p.Unit); err != nil {
				return Change{}, err
			}
			row := prior
			if p.Correction == ProgressRetracted {
				row = readingRow{}
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO progress_observations(id,edition_id,unit,position,total,label,reason,observed_at,recorded_at,actor,supersedes_id)
 VALUES(?,?,?,?,?,?,'undo',?,?,?,?)`, id, edition, p.Unit, row.value, row.total, row.label, instantUTC(observed), stamp, string(actor), p.record)
		case IntentionSet, ConsumptionSet:
			var table string
			if p.Correction == IntentionSet {
				table = "intention_observations"
				err = d.checkIntentionSupersede(ctx, tx, edition, p.record)
			} else {
				table = "consumption_observations"
				err = d.checkConsumptionSupersede(ctx, tx, edition, p.record)
			}
			if err != nil {
				return Change{}, err
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO "+table+"(id,edition_id,value,reason,observed_at,recorded_at,actor,supersedes_id) VALUES(?,?,?,'undo',?,?,?,?)", id, edition, p.Restore.Value, instantUTC(observed), stamp, string(actor), p.record)
		}
		if err != nil {
			return Change{}, err
		}
		effective, err := d.currentReadingID(ctx, tx, p.Operation, edition, p.Unit)
		if err != nil {
			return Change{}, err
		}
		expected := id
		if p.Correction == ProgressRetracted {
			expected = p.Restore.ID
		}
		if effective != expected {
			return Change{}, ErrUndoStale
		}
		rev := p.Target.Revision
		if err = d.bumpEditionRevision(tx, ctx, edition, rev, now); err != nil {
			return Change{}, err
		}
		return Change{Operation: p.Correction, BeforeRevision: &rev, AfterRevision: rev + 1, BeforeKnown: true, RecordID: id, BeforeID: current, AfterID: effective}, nil
	}
	return nil
}
