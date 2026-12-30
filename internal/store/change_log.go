package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// ChangeOperation determines the immutable table referenced by the row IDs.
// Never pass a caller-supplied operation name, arbitrary JSON or a journal payload.
type ChangeOperation string

const (
	ChangeEntryCreated ChangeOperation = "entry_created"
	ChangeEditionAdded ChangeOperation = "edition_added"
	ProgressRecorded   ChangeOperation = "progress_recorded"
	ProgressRetracted  ChangeOperation = "progress_retracted"
	ConsumptionSet     ChangeOperation = "consumption_set"
	IntentionSet       ChangeOperation = "intention_set"
	RatingSet          ChangeOperation = "rating_set"
	TagAttached        ChangeOperation = "tag_attached"
	TagDetached        ChangeOperation = "tag_detached"
	NoteCreated        ChangeOperation = "note_created"
	NoteEdited         ChangeOperation = "note_edited"
	NoteRetracted      ChangeOperation = "note_retracted"
)

// Change contains only references and version counters. An absent BeforeID
// means no prior row if BeforeKnown, and unknown otherwise. RecordID names
// the inserted observation even when it did not change the effective row.
type Change struct {
	Operation         ChangeOperation
	WorkID, EditionID string
	BeforeRevision    *int64
	AfterRevision     int64
	RecordID          string
	BeforeKnown       bool
	BeforeID, AfterID string
	ReversesSeq       *int64
}

var changeUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// AppendChange uses the caller's open SQLite transaction. Propagate errors
// before commit. BEGIN IMMEDIATE serializes allocation of each request part.
// Server request IDs are distinct from the client's replay key.
func AppendChange(ctx context.Context, tx *sql.Tx, now time.Time, e Change) (int64, error) {
	if tx == nil || now.IsZero() {
		return 0, fmt.Errorf("store: missing change transaction or time")
	}
	switch e.Operation {
	case ChangeTitles, ChangeMetadata, ChangeArchived, ChangeUnarchived,
		ChangeEntryCreated, ChangeEditionAdded, ProgressRecorded, ProgressRetracted, ConsumptionSet, IntentionSet, RatingSet, TagAttached, TagDetached, NoteCreated, NoteEdited, NoteRetracted:
	default:
		return 0, fmt.Errorf("store: unknown change operation")
	}
	for _, id := range []string{e.RecordID, e.BeforeID, e.AfterID} {
		if id != "" && !changeUUID.MatchString(id) {
			return 0, fmt.Errorf("store: invalid change row reference")
		}
	}
	c := domain.ChangeFrom(ctx)
	if c.RequestID == "" {
		c.RequestID = rand.Text()[:26]
		c.GroupID = rand.Text()[:26]
	}
	if c.Channel == domain.MachineAPI && !changeUUID.MatchString(strings.TrimPrefix(c.Actor, "api_key/")) {
		return 0, fmt.Errorf("store: invalid machine key identifier")
	}
	undo := "unavailable"
	if e.ReversesSeq != nil {
		undo = "reversal"
	}
	var seq int64
	err := tx.QueryRowContext(ctx, `
 INSERT INTO change_log(format, recorded_at, channel, actor, origin, request_id, group_id, part,
   operation, work_id, edition_id, before_revision, after_revision, record_id, before_known, before_id, after_id,
   outcome, undo, reverses_seq)
 VALUES(1,?,?,?,?,?,?,(SELECT coalesce(max(part),0)+1 FROM change_log WHERE request_id=?),
   ?,?,nullif(?,''),?,?,nullif(?,''),?,nullif(?,''),nullif(?,''),
   'applied',?,?)
 RETURNING seq`, instantUTC(now), c.Channel, c.Actor, c.Origin, c.RequestID, c.GroupID, c.RequestID,
		e.Operation, e.WorkID, e.EditionID, e.BeforeRevision, e.AfterRevision, e.RecordID, e.BeforeKnown, e.BeforeID, e.AfterID,
		undo, e.ReversesSeq).Scan(&seq)
	if err != nil {
		return 0, fmt.Errorf("store: append change: %w", err)
	}
	return seq, nil
}
