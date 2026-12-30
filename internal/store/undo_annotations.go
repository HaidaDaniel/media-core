package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func (t UndoTarget) scope() (string, string) {
	if t.EditionID != "" {
		return "edition_id", t.EditionID
	}
	return "work_id", t.WorkID
}

func (d *Database) guardUndoTarget(ctx context.Context, tx *sql.Tx, t UndoTarget) error {
	column, id := t.scope()
	_, err := d.requireTargetRevisionTx(tx, ctx, column, id, t.Revision)
	if errors.Is(err, ErrRevisionMismatch) {
		return ErrUndoStale
	}
	return err
}

func (d *Database) planTagUndo(ctx context.Context, tx *sql.Tx, p *undoPlan) error {
	if err := d.guardUndoTarget(ctx, tx, p.Target); err != nil {
		return err
	}
	col, id := p.Target.scope()
	var tag, name string
	var detached bool
	err := tx.QueryRowContext(ctx, `SELECT t.id,t.name,a.detached_at IS NOT NULL
 FROM tag_assignments a JOIN tags t ON t.id=a.tag_id WHERE a.id=? AND a.`+col+"=?", p.record, id).Scan(&tag, &name, &detached)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUndoUnsupported
	}
	if err != nil {
		return err
	}
	// The dictionary key was normalized at insertion. A second NFKC
	// pass after case folding can compose a different key.
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxTagNameRunes {
		return ErrUndoUnsupported
	}
	active, err := activeAssignmentTx(ctx, tx, tag, col, id)
	if err != nil {
		return err
	}
	if active.ID != p.Current.ID {
		return ErrUndoStale
	}
	detach := p.Operation == TagAttached
	if detach {
		if detached || p.Current.ID != p.record || p.Restore.ID != "" {
			return ErrUndoUnsupported
		}
		p.Current.Value = name
		p.Correction = TagDetached
	} else {
		if !detached || p.Current.ID != "" || p.Restore.ID != p.record {
			return ErrUndoUnsupported
		}
		p.Restore.Value = name
		p.Correction = TagAttached
	}
	p.write = func(now time.Time, j JournalInput) (Change, error) {
		change, err := d.mutateTagTx(ctx, tx, col, id, p.Target.Revision, name, detach, TagActor{Principal: j.Actor, Origin: j.Origin, Identity: j.Identity}, now)
		if err != nil {
			return Change{}, err
		}
		updated, err := activeAssignmentTx(ctx, tx, tag, col, id)
		if err != nil {
			return Change{}, err
		}
		if change.Operation != p.Correction || change.BeforeID != p.Current.ID || updated.ID != change.AfterID {
			return Change{}, ErrUndoStale
		}
		return change, nil
	}
	return nil
}

func ratingPreview(value *int) string {
	if value == nil {
		return "cleared"
	}
	return strconv.Itoa(*value)
}

func (d *Database) planRatingUndo(ctx context.Context, tx *sql.Tx, p *undoPlan, cursor *batchCursor) error {
	if p.Target.EditionID == "" || p.record == "" || p.record != p.Current.ID || p.Current.ID == p.Restore.ID {
		return ErrUndoUnsupported
	}
	if err := d.guardUndoTarget(ctx, tx, p.Target); err != nil {
		return err
	}
	ed := p.Target.EditionID
	current, err := d.currentRatingTx(ctx, tx, ed)
	if err != nil {
		return err
	}
	if current == nil {
		return ErrUndoStale
	}
	if cursor != nil && cursor.replacement != "" {
		// An earlier inverse in this transaction copied this exact retained
		// observation. Its supersedes_id points to the later rating.
		if cursor.rating != p.record || cursor.replacement != current.ID {
			return ErrUndoStale
		}
	} else {
		if current.ID != p.record {
			return ErrUndoStale
		}
		if current.SupersedesID != nil && *current.SupersedesID != p.Restore.ID {
			return ErrUndoUnsupported
		}
	}
	// Observe the correction at the mistaken observation's time. It must
	// supersede that row even if the local clock has gone backwards.
	in := RatingInput{SupersedesID: &current.ID, ObservedAt: current.ObservedAt}
	if p.Restore.ID != "" {
		err = tx.QueryRowContext(ctx, "SELECT value,comment FROM rating_observations WHERE id=? AND edition_id=?", p.Restore.ID, ed).Scan(&in.Value, &in.Comment)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUndoUnsupported
		}
		if err != nil {
			return err
		}
		if validateRatingInput(in) != nil {
			return ErrUndoUnsupported
		}
	}
	p.Correction = RatingSet
	p.Current.Value = ratingPreview(current.Value)
	p.Restore.Value = ratingPreview(in.Value)
	p.CommentChanged = !sameComment(current.Comment, in.Comment)
	p.write = func(now time.Time, j JournalInput) (Change, error) {
		change, err := d.mutateRatingTx(ctx, tx, now, ed, p.Target.Revision, in, RatingActor{Principal: j.Actor, Origin: j.Origin, Identity: j.Identity})
		if err == nil && (change.Operation != RatingSet || change.BeforeID != current.ID || change.AfterID != change.RecordID) {
			return Change{}, ErrUndoStale
		}
		return change, err
	}
	return nil
}

// Notes carry their own revision. Only revision identifiers and visibility
// leave the transaction. Copy retained bodies and optional fields in SQL.
func planNoteUndo(ctx context.Context, tx *sql.Tx, p *undoPlan) error {
	col, id := p.Target.scope()
	var note, prev string
	var rev, head int64
	var hidden bool
	err := tx.QueryRowContext(ctx, `SELECT n.id,n.revision,r.revision,coalesce(r.prev_id,''),r.retracted
 FROM notes n JOIN note_revisions r ON r.note_id=n.id WHERE r.id=? AND n.`+col+"=?", p.record, id).Scan(&note, &head, &rev, &prev, &hidden)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUndoUnsupported
	}
	if err != nil {
		return err
	}
	if rev != p.Target.Revision || head != rev {
		return ErrUndoStale
	}
	if p.Current.ID != p.record || prev != p.Restore.ID || hidden != (p.Operation == NoteRetracted) {
		return ErrUndoUnsupported
	}
	source := prev
	retract := false
	if p.Operation == NoteCreated {
		if rev != 1 || prev != "" {
			return ErrUndoUnsupported
		}
		source = p.record
		retract = true
	} else {
		err = tx.QueryRowContext(ctx, "SELECT retracted FROM note_revisions WHERE id=? AND note_id=? AND revision=?", prev, note, rev-1).Scan(&retract)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUndoUnsupported
		}
		if err != nil {
			return err
		}
	}
	p.Correction = NoteEdited
	if retract {
		p.Correction = NoteRetracted
	}
	p.Current.Value = "visible"
	if hidden {
		p.Current.Value = "retracted"
	}
	p.Restore.Value = "visible"
	if retract {
		p.Restore.Value = "retracted"
	}
	p.Current.Revision = &rev
	if rev > 1 {
		before := rev - 1
		p.Restore.Revision = &before
	}
	p.write = func(now time.Time, j JournalInput) (Change, error) {
		newID, err := domain.NewUUID()
		if err != nil {
			return Change{}, err
		}
		actor, err := json.Marshal(NoteActor{Principal: j.Actor, Origin: j.Origin, Identity: j.Identity})
		if err != nil {
			return Change{}, err
		}
		var written string
		err = tx.QueryRowContext(ctx, `INSERT INTO note_revisions(id,note_id,revision,prev_id,retracted,text,spoiler,quote,location,reason,recorded_at,actor)
 SELECT ?,note_id,?,?,?,text,spoiler,quote,location,'undo',?,? FROM note_revisions WHERE id=? AND note_id=? RETURNING id`, newID, rev+1, p.record, retract, instantUTC(now), string(actor), source, note).Scan(&written)
		if err != nil {
			return Change{}, err
		}
		if err = bumpNoteRevisionTx(ctx, tx, note, rev); err != nil {
			return Change{}, err
		}
		return Change{Operation: p.Correction, BeforeRevision: &rev, AfterRevision: rev + 1, RecordID: written, BeforeKnown: true, BeforeID: p.record, AfterID: written}, nil
	}
	return nil
}
