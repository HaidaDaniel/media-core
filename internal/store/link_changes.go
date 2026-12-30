package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const (
	ReferenceAdded      ChangeOperation = "reference_added"
	ReferenceRetired    ChangeOperation = "reference_retired"
	RelationCreated     ChangeOperation = "relation_created"
	RelationConfirmed   ChangeOperation = "relation_confirmed"
	RelationRevoked     ChangeOperation = "relation_revoked"
	RelationReplaced    ChangeOperation = "relation_replaced"
	OriginCreated       ChangeOperation = "origin_created"
	OriginConfirmed     ChangeOperation = "origin_confirmed"
	OriginRevoked       ChangeOperation = "origin_revoked"
	OriginReplaced      ChangeOperation = "origin_replaced"
	ReleaseBound        ChangeOperation = "release_bound"
	ReleaseRebound      ChangeOperation = "release_rebound"
	ReleaseRevoked      ChangeOperation = "release_revoked"
	ReleaseImported     ChangeOperation = "release_imported"
	PublicationRecorded ChangeOperation = "publication_recorded"
)

// IDs point at retained rows. The state transition is captured now because
// the referenced relation, claim or binding can later be revoked.
type linkChange struct {
	canBind          bool
	op               ChangeOperation
	record, previous string
	scope            domain.RelationScope
	target, other    string
	revision         *int64
	from, to         string
}

func linkTarget(ctx context.Context, tx *sql.Tx, scope domain.RelationScope, id string) (work, edition string, err error) {
	if scope == domain.ScopeEdition && id != "" {
		err = tx.QueryRowContext(ctx, "SELECT work_id FROM editions WHERE id=?", id).Scan(&work)
		return work, id, err
	}
	return id, "", nil
}

func appendLink(ctx context.Context, tx *sql.Tx, now time.Time, l linkChange) error {
	work, edition, err := linkTarget(ctx, tx, l.scope, l.target)
	if err != nil {
		return err
	}
	otherWork, otherEdition, err := linkTarget(ctx, tx, l.scope, l.other)
	if err != nil {
		return err
	}
	change := Change{Operation: l.op, WorkID: work, EditionID: edition, RecordID: l.record, BeforeKnown: true, BeforeID: l.previous, AfterID: l.record, BeforeRevision: l.revision}
	if l.revision != nil {
		change.AfterRevision = *l.revision + 1
	}
	if l.to == "revoked" || l.to == "retired" {
		change.AfterID = ""
	}
	reason, correction := "retained_history", "none"
	switch l.op {
	case ReferenceAdded:
		correction = "retire"
	case RelationCreated, RelationConfirmed:
		reason, correction = "cross_entity", "revoke"
	case RelationRevoked, RelationReplaced:
		reason = "cross_entity"
	case OriginCreated, OriginConfirmed:
		correction = "revoke"
	case ReleaseBound, ReleaseRebound:
		reason, correction = "cross_entity", "rebind"
	case ReleaseRevoked:
		reason, correction = "cross_entity", "bind"
	case ReleaseImported:
		reason = "external_evidence"
		if l.to == "pending" && l.canBind {
			correction = "bind"
		}
	}
	seq, err := AppendChange(ctx, tx, now, change)
	if err != nil {
		return err
	}
	var saved int64
	return tx.QueryRowContext(ctx, `INSERT INTO link_changes
 (seq,other_work_id,other_edition_id,before_state,after_state,reason,correction)
 VALUES(?,nullif(?,''),nullif(?,''),?,?,?,?) RETURNING seq`, seq, otherWork, otherEdition, l.from, l.to, reason, correction).Scan(&saved)
}

func relationChange(op ChangeOperation, r *RelationInfo, prev string, revision *int64) linkChange {
	l := linkChange{op: op, record: r.ID, scope: r.Scope, target: r.FromID, other: r.ToID, revision: revision, from: prev, to: string(r.State)}
	if prev != "absent" {
		l.previous = r.ID
	}
	if op == RelationReplaced {
		l.to = "revoked"
	}
	return l
}
func originChange(op ChangeOperation, r *OriginInfo, prev string, revision *int64) linkChange {
	l := linkChange{op: op, record: r.ID, scope: domain.ScopeEdition, target: r.EditionID, revision: revision, from: prev, to: string(r.State)}
	if prev != "absent" {
		l.previous = r.ID
	}
	if op == OriginReplaced {
		l.to = "revoked"
	}
	return l
}
