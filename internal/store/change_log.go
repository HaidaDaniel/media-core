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
	WatchChanged             ChangeOperation = "watch_changed"
	SourceChanged            ChangeOperation = "source_changed"
	RevisionChanged          ChangeOperation = "revision_changed"
	TranslationChanged       ChangeOperation = "translation_changed"
	DownloadChanged          ChangeOperation = "download_changed"
	AcquisitionPolicyChanged ChangeOperation = "acquisition_policy_changed"
	ChangeEntryCreated       ChangeOperation = "entry_created"
	ChangeEditionAdded       ChangeOperation = "edition_added"
	ProgressRecorded         ChangeOperation = "progress_recorded"
	ProgressRetracted        ChangeOperation = "progress_retracted"
	ConsumptionSet           ChangeOperation = "consumption_set"
	IntentionSet             ChangeOperation = "intention_set"
	RatingSet                ChangeOperation = "rating_set"
	TagAttached              ChangeOperation = "tag_attached"
	TagDetached              ChangeOperation = "tag_detached"
	NoteCreated              ChangeOperation = "note_created"
	NoteEdited               ChangeOperation = "note_edited"
	NoteRetracted            ChangeOperation = "note_retracted"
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
	Partial           bool
	Uncertain         bool
	// Continue the group of a persisted watch intent, retaining the new request and actor.
	WatchIntentSeq int64
}

var changeUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type groupKey struct{}
type confirmationKey struct{}

// WatchConfirmation correlates a release binding made while finishing a
// prior add. The actual group is resolved under the binding write lock.
func WatchConfirmation(ctx context.Context, intent int64) context.Context {
	return context.WithValue(ctx, confirmationKey{}, intent)
}

// ChangeGroup gives a multi-part command with no adapter a single group.
// It never assigns an identity or overrides a trusted channel.
func ChangeGroup(ctx context.Context) context.Context {
	if domain.ChangeFrom(ctx).RequestID != "" || ctx.Value(groupKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, groupKey{}, [2]string{rand.Text()[:26], rand.Text()[:26]})
}

// AppendChange uses the caller's open SQLite transaction. Propagate errors
// before commit. BEGIN IMMEDIATE serializes allocation of each request part.
// Server request IDs are distinct from the client's replay key.
func AppendChange(ctx context.Context, tx *sql.Tx, now time.Time, e Change) (int64, error) {
	if tx == nil || now.IsZero() {
		return 0, fmt.Errorf("store: missing change transaction or time")
	}
	var revision any = e.AfterRevision
	switch e.Operation {
	case ReleaseBound, ReleaseRebound, ReleaseRevoked, ReleaseImported, RelationReplaced, OriginReplaced:
		revision = nil
	case ReferenceAdded, ReferenceRetired, RelationCreated, RelationConfirmed, RelationRevoked, OriginCreated, OriginConfirmed, OriginRevoked, PublicationRecorded:
	case ReadingPositionSet, ChapterCompleted, BookmarkAdded, BookmarkRetired, WatchChanged, SourceChanged, RevisionChanged, TranslationChanged, DownloadChanged, AcquisitionPolicyChanged:
	case CoverSelected, CoverRetired, CatalogDiscovered, ChangeTitles, ChangeMetadata, ChangeArchived, ChangeUnarchived,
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
		ids := ChangeGroup(ctx).Value(groupKey{}).([2]string)
		c.RequestID, c.GroupID = ids[0], ids[1]
	}
	if id, client := strings.CutPrefix(c.Actor, "mcp_client/"); client && (c.Channel != domain.MCPHTTP || !changeUUID.MatchString(id)) {
		return 0, fmt.Errorf("store: invalid MCP client identifier")
	}
	if c.Channel == domain.MachineAPI && !changeUUID.MatchString(strings.TrimPrefix(c.Actor, "api_key/")) {
		return 0, fmt.Errorf("store: invalid machine key identifier")
	}
	if e.Operation == ReleaseBound {
		if intent, ok := ctx.Value(confirmationKey{}).(int64); ok {
			if err := tx.QueryRowContext(ctx, `SELECT group_id FROM change_log c JOIN unresolved_watch_changes i USING(seq)
 WHERE seq=? AND work_id=? AND edition_id=? AND i.action='confirm'`, intent, e.WorkID, e.EditionID).Scan(&c.GroupID); err != nil {
				return 0, err
			}
		}
	}
	if e.WatchIntentSeq != 0 {
		if e.Operation != WatchChanged {
			return 0, fmt.Errorf("store: invalid watch continuation")
		}
		if err := tx.QueryRowContext(ctx, `SELECT group_id FROM change_log c JOIN watch_changes w USING(seq)
 WHERE seq=? AND work_id=? AND edition_id=? AND operation='watch_changed' AND w.stage='pending'`, e.WatchIntentSeq, e.WorkID, e.EditionID).Scan(&c.GroupID); err != nil {
			return 0, err
		}
	}
	undo := "unavailable"
	if e.ReversesSeq != nil {
		undo = "reversal"
	}
	outcome := "applied"
	if e.Uncertain {
		outcome = "uncertain"
	} else if e.Partial {
		outcome = "partial"
	}
	var seq int64
	err := tx.QueryRowContext(ctx, `
 INSERT INTO change_log(format, recorded_at, channel, actor, origin, request_id, group_id, part,
   operation, work_id, edition_id, before_revision, after_revision, record_id, before_known, before_id, after_id,
   outcome, undo, reverses_seq)
 VALUES(1,?,?,?,?,?,?,(SELECT coalesce(max(part),0)+1 FROM change_log WHERE request_id=?),
   ?,nullif(?,''),nullif(?,''),?,?,nullif(?,''),?,nullif(?,''),nullif(?,''),
   ?,?,?)
 RETURNING seq`, instantUTC(now), c.Channel, c.Actor, c.Origin, c.RequestID, c.GroupID, c.RequestID,
		e.Operation, e.WorkID, e.EditionID, e.BeforeRevision, revision, e.RecordID, e.BeforeKnown, e.BeforeID, e.AfterID,
		outcome, undo, e.ReversesSeq).Scan(&seq)
	if err != nil {
		return 0, fmt.Errorf("store: append change: %w", err)
	}
	return seq, nil
}
