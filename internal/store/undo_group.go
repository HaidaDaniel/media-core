package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const MaxEdits = 16

// All members on one edition name the revision before the first edit.
type PersonalEdit struct {
	EditionID    string              `json:"edition_id"`
	BaseRevision *int64              `json:"base_revision"`
	Operation    ChangeOperation     `json:"operation"`
	Unit         domain.ProgressUnit `json:"unit,omitempty"`
	Position     string              `json:"position,omitempty"`
	Rating       *int                `json:"rating,omitempty"`
}

type EditIntent struct {
	Edits   []PersonalEdit `json:"edits,omitempty"`
	GroupID string         `json:"group_id,omitempty"`
	Seq     int64          `json:"seq,omitempty"`
}

func (in EditIntent) Operation() string {
	switch {
	case in.Seq > 0 && in.GroupID == "" && in.Edits == nil:
		return "reverse_edit"
	case in.GroupID != "" && len(in.GroupID) == 26 && in.Seq == 0 && in.Edits == nil:
		return "reverse_batch"
	case len(in.Edits) > 0 && len(in.Edits) <= MaxEdits && in.Seq == 0 && in.GroupID == "":
		bases := map[string]int64{}
		for _, m := range in.Edits {
			if m.BaseRevision == nil || *m.BaseRevision < 0 || !changeUUID.MatchString(m.EditionID) {
				return ""
			}
			if v, ok := bases[m.EditionID]; ok && v != *m.BaseRevision {
				return ""
			}
			bases[m.EditionID] = *m.BaseRevision
			switch m.Operation {
			case ProgressRecorded:
				if !m.Unit.Valid() || len(m.Position) > 64 || ValidateProgressValues(m.Unit, m.Position, nil) != nil || m.Rating != nil {
					return ""
				}
			case RatingSet:
				if m.Rating == nil || validateRatingInput(RatingInput{Value: m.Rating}) != nil || m.Position != "" || m.Unit != "" {
					return ""
				}
			default:
				return ""
			}
		}
		return "apply_batch"
	}
	return ""
}

type BlockedMember struct {
	Seq       int64           `json:"seq"`
	Operation ChangeOperation `json:"operation"`
	Reason    string          `json:"reason"`
}

type EditPlan struct {
	Members     []UndoPreview   `json:"members"`
	Blocked     []BlockedMember `json:"blocked,omitempty"`
	Independent []int64         `json:"independent,omitempty"`
}

type EditReceipt struct {
	GroupID string        `json:"group_id"`
	Members []UndoReceipt `json:"members"`
}

// Preview and confirmation use identical guarded writes. Preview always
// rolls back. Only a checked confirmation can publish the transaction.
func (d *Database) PreviewEdits(ctx context.Context, now time.Time, in EditIntent) (EditPlan, error) {
	p, _, err := d.runEdits(ctx, now, in, JournalInput{Actor: domain.ChangeFrom(ctx).Actor}, nil)
	if err != nil {
		return EditPlan{}, err
	}
	return p, nil
}

func (d *Database) ConfirmEdits(ctx context.Context, now time.Time, in EditIntent, j JournalInput, check func(EditPlan) error) (EditReceipt, error) {
	if check == nil || j.Operation != in.Operation() || j.RequestID == "" || j.RequestHash == "" || j.Actor != domain.ChangeFrom(ctx).Actor {
		return EditReceipt{}, ErrUndoReplay
	}
	_, r, err := d.runEdits(ctx, now, in, j, check)
	if err != nil {
		return EditReceipt{}, err
	}
	return r, nil
}

func (d *Database) runEdits(ctx context.Context, now time.Time, in EditIntent, j JournalInput, check func(EditPlan) error) (p EditPlan, r EditReceipt, err error) {
	caller := domain.ChangeFrom(ctx)
	if in.Operation() == "" || caller.GroupID == "" || caller.RequestID == "" {
		return p, r, ErrUndoUnsupported
	}
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return p, r, err
	}
	defer tx.Rollback()
	if check != nil {
		if found, err := replayUndo(ctx, tx, j, &r); err != nil || found {
			return p, r, err
		}
	}
	var used bool
	if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM change_log WHERE group_id=? OR request_id=?)", caller.GroupID, caller.RequestID).Scan(&used); err != nil {
		return p, r, err
	}
	if used {
		return p, r, ErrUndoReplay
	}
	r.GroupID = caller.GroupID
	switch {
	case in.Seq > 0:
		plan, err := d.planUndo(ctx, tx, in.Seq)
		if plan.release != nil {
			defer plan.release()
		}
		if err != nil {
			return p, r, err
		}
		p.Members = []UndoPreview{plan.UndoPreview}
		if check == nil {
			return p, r, nil
		}
		if err = check(p); err != nil {
			return p, r, err
		}
		member, err := plan.apply(ctx, tx, now, j)
		if err != nil {
			return p, r, err
		}
		r.Members = []UndoReceipt{member}
	default:
		if in.GroupID != "" {
			err = d.reverseBatch(ctx, tx, now, in.GroupID, j, &p, &r)
		} else {
			err = d.applyBatch(ctx, tx, now, in.Edits, j, &p, &r)
		}
		if err != nil || check == nil {
			return p, r, err
		}
		if len(p.Blocked) > 0 {
			return p, r, ErrUndoUnsupported
		}
		if err = check(p); err != nil {
			return p, r, err
		}
	}
	if err = recordEditReceipt(ctx, tx, now, j, r); err != nil {
		return p, r, err
	}
	return p, r, tx.Commit()
}

func recordEditReceipt(ctx context.Context, tx *sql.Tx, now time.Time, j JournalInput, r EditReceipt) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	j.ResultJSON = string(data)
	if err = recordJournalTx(ctx, tx, j, now); err != nil {
		return err
	}
	var saved EditReceipt
	if _, err = replayUndo(ctx, tx, j, &saved); err != nil {
		return err
	}
	if !reflect.DeepEqual(saved, r) {
		return errors.New("edits: missing receipt")
	}
	return nil
}

func (d *Database) applyBatch(ctx context.Context, tx *sql.Tx, now time.Time, edits []PersonalEdit, j JournalInput, p *EditPlan, r *EditReceipt) error {
	count := map[string]int64{}
	for i, m := range edits {
		id := m.EditionID
		rev := *m.BaseRevision + count[id]
		switch m.Operation {
		case ProgressRecorded:
			next, err := d.mutateProgressTx(ctx, tx, now, id, rev, ProgressInput{Unit: m.Unit, Position: m.Position}, ProgressActor{Principal: j.Actor, Origin: j.Origin})
			if err != nil {
				return err
			}
			if next != rev+1 {
				return UndoUnavailable("unchanged_member")
			}
		case RatingSet:
			c, err := d.mutateRatingTx(ctx, tx, now, id, rev, RatingInput{Value: m.Rating}, RatingActor{Principal: j.Actor, Origin: j.Origin})
			if err != nil {
				return err
			}
			if c.Operation == "" {
				return UndoUnavailable("unchanged_member")
			}
			if err = appendAnnotation(ctx, tx, now, c); err != nil {
				return err
			}
		}
		var seq int64
		if err := tx.QueryRowContext(ctx, "SELECT seq FROM change_log WHERE group_id=? AND part=?", r.GroupID, i+1).Scan(&seq); err != nil {
			return err
		}
		// Require each new observation to be effective and reversible.
		plan, err := d.planUndo(ctx, tx, seq)
		if err != nil {
			return err
		}
		if plan.Operation != m.Operation || plan.Target.Revision != rev+1 || plan.Target.EditionID != id {
			return ErrUndoStale
		}
		v := plan.UndoPreview
		v.Current, v.Restore = v.Restore, v.Current
		// Tentative row IDs and timestamps are not stable between attempts.
		v.Current.ID, v.Restore.ID, v.Current.ObservedAt, v.Restore.ObservedAt = "", "", "", ""
		v.Target.Seq, v.Target.Revision, v.Correction = 0, rev, m.Operation
		p.Members = append(p.Members, v)
		r.Members = append(r.Members, UndoReceipt{Seq: seq, Revision: rev + 1})
		count[id]++
	}
	return nil
}

type batchEvent struct {
	seq, revision                    int64
	operation                        ChangeOperation
	edition, request, actor, outcome string
}

func batchEvents(ctx context.Context, tx *sql.Tx, group string) ([]batchEvent, error) {
	rows, err := tx.QueryContext(ctx, `SELECT seq,coalesce(after_revision,-1),operation,coalesce(edition_id,''),request_id,actor,outcome
 FROM change_log WHERE group_id=? ORDER BY seq DESC LIMIT ?`, group, MaxEdits+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []batchEvent
	for rows.Next() {
		var e batchEvent
		if err = rows.Scan(&e.seq, &e.revision, &e.operation, &e.edition, &e.request, &e.actor, &e.outcome); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, sql.ErrNoRows
	}
	if len(events) > MaxEdits {
		return nil, UndoUnavailable("group_too_large")
	}
	return events, nil
}

// The inverse may have already restored a rating by appending a new
// observation. Carry both the retained ID and its exact replacement.
type batchCursor struct {
	original, live      int64
	rating, replacement string
}

func (d *Database) reverseBatch(ctx context.Context, tx *sql.Tx, now time.Time, group string, j JournalInput, p *EditPlan, r *EditReceipt) error {
	events, err := batchEvents(ctx, tx, group)
	if err != nil {
		return err
	}
	for _, e := range events {
		reason := ""
		switch {
		case e.outcome != "applied":
			reason = e.outcome
		case e.operation != ProgressRecorded && e.operation != RatingSet:
			reason = "unsupported"
		case e.request != events[0].request || e.actor != events[0].actor:
			reason = "separate_command"
		}
		if reason != "" {
			p.Blocked = append(p.Blocked, BlockedMember{e.seq, e.operation, reason})
		}
	}
	if len(p.Blocked) > 0 {
		for _, e := range events {
			plan, err := d.planUndo(ctx, tx, e.seq)
			if plan.release != nil {
				plan.release()
			}
			if err == nil {
				p.Independent = append(p.Independent, e.seq)
			}
		}
		return nil
	}
	// Only an explicit batch journal can authorize a whole-group inverse.
	var data string
	err = tx.QueryRowContext(ctx, `SELECT result_json FROM mutation_journal WHERE operation='apply_batch' AND actor=? AND json_valid(result_json) AND json_extract(result_json,'$.group_id')=?`, events[0].actor, group).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return UndoUnavailable("not_a_batch")
	}
	if err != nil {
		return err
	}
	var original EditReceipt
	if err = json.Unmarshal([]byte(data), &original); err != nil {
		return err
	}
	if len(original.Members) != len(events) {
		return ErrUndoUnsupported
	}
	cursors := map[string]*batchCursor{}
	for i, e := range events {
		m := original.Members[len(events)-1-i]
		if m.Seq != e.seq || m.Revision != e.revision {
			return ErrUndoUnsupported
		}
		c := cursors[e.edition]
		if c == nil {
			c = &batchCursor{original: e.revision, live: e.revision}
			cursors[e.edition] = c
		}
		plan, err := d.planUndoAt(ctx, tx, e.seq, c)
		if err != nil {
			return err
		}
		receipt, err := plan.apply(ctx, tx, now, j)
		if err != nil {
			return err
		}
		if receipt.Revision != c.live+1 {
			return ErrUndoStale
		}
		c.live = receipt.Revision
		c.original--
		if e.operation == RatingSet {
			c.rating = plan.Restore.ID
			if err = tx.QueryRowContext(ctx, "SELECT after_id FROM change_log WHERE seq=?", receipt.Seq).Scan(&c.replacement); err != nil {
				return err
			}
		}
		p.Members = append(p.Members, plan.UndoPreview)
		r.Members = append(r.Members, receipt)
	}
	return nil
}
