package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

type Proposal struct {
	Seq       int64        `json:"seq"`
	Version   string       `json:"version"`
	Proposer  string       `json:"proposer"`
	Profile   string       `json:"profile"`
	CreatedAt int64        `json:"created_at"`
	ExpiresAt int64        `json:"expires_at"`
	Plan      EditPlan     `json:"plan"`
	Status    string       `json:"status"`
	Reviewer  string       `json:"reviewer,omitempty"`
	DecidedAt int64        `json:"decided_at,omitempty"`
	Reason    string       `json:"reason,omitempty"`
	Receipt   *EditReceipt `json:"receipt,omitempty"`
}

type ProposalQuery struct {
	Before int64  `json:"before,omitempty"`
	Status string `json:"status,omitempty"`
}
type ProposalPage struct {
	Items []Proposal `json:"items"`
	Next  int64      `json:"next,omitempty"`
}

type proposalRow struct {
	Proposal
	edits []PersonalEdit
	grant int64
}

const proposalColumns = "seq,proposer,profile,grant_revision,created_at,expires_at,edits,plan,status,reviewer,decided_at,reason,receipt"

func readProposal(row interface{ Scan(...any) error }, now time.Time) (proposalRow, error) {
	var r proposalRow
	var edits, plan, receipt string
	if err := row.Scan(&r.Seq, &r.Proposer, &r.Profile, &r.grant, &r.CreatedAt, &r.ExpiresAt, &edits, &plan, &r.Status, &r.Reviewer, &r.DecidedAt, &r.Reason, &receipt); err != nil {
		return r, err
	}
	if err := json.Unmarshal([]byte(edits), &r.edits); err != nil {
		return r, err
	}
	if err := json.Unmarshal([]byte(plan), &r.Plan); err != nil {
		return r, err
	}
	if err := json.Unmarshal([]byte(receipt), &r.Receipt); err != nil {
		return r, err
	}
	// Bind a decision to the immutable fields, including the exact before and
	// after values. Retain the version for safe retries after a lost reply.
	sum := sha256.New()
	if err := json.NewEncoder(sum).Encode([]any{r.Seq, r.Proposer, r.Profile, r.grant, r.CreatedAt, r.ExpiresAt, edits, plan}); err != nil {
		return r, err
	}
	r.Version = hex.EncodeToString(sum.Sum(nil))
	if r.Status == "pending" && now.Unix() >= r.ExpiresAt {
		r.Status = "expired"
		r.Reason = "expired"
	}
	return r, nil
}

func (d *Database) ListProposals(ctx context.Context, now time.Time, q ProposalQuery) (ProposalPage, error) {
	page := ProposalPage{Items: []Proposal{}}
	release, err := d.policyFence(false)
	if err != nil {
		return page, err
	}
	defer release()
	role, err := d.effectiveProfile(ctx)
	if err != nil {
		return page, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+proposalColumns+` FROM change_proposals WHERE (? OR proposer=?) AND (?=0 OR seq<?)
 AND (?='' OR CASE WHEN status='pending' AND expires_at<=? THEN 'expired' ELSE status END=?)
 ORDER BY seq DESC LIMIT 11`, FullAccess(role), domain.ChangeFrom(ctx).Actor, q.Before, q.Before, q.Status, now.Unix(), q.Status)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(page.Items) == 10 {
			page.Next = page.Items[9].Seq
			break
		}
		r, err := readProposal(rows, now)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, r.Proposal)
	}
	return page, rows.Err()
}

// The policy fence prevents grant changes, but a credential can also
// expire while waiting for SQLite to become writable.
func checkProposalClient(ctx context.Context, tx *sql.Tx) error {
	c := connection(ctx)
	if c.ID == "" {
		return nil
	}
	var active bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM mcp_clients WHERE id=? AND revision=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>unixepoch()))`, c.ID, c.Revision).Scan(&active); err != nil {
		return err
	}
	if !active {
		return ErrPolicyDenied
	}
	return nil
}

// Check the targets resolved by the batch planner, inside the same write
// transaction. A single protected work prevents the whole proposal.
func proposalAllowed(ctx context.Context, tx *sql.Tx, plan EditPlan) error {
	var paused bool
	if err := tx.QueryRowContext(ctx, "SELECT paused FROM mcp_policy WHERE id=1").Scan(&paused); err != nil {
		return err
	}
	if paused {
		return ErrPolicyDenied
	}
	for _, m := range plan.Members {
		var locked bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM mcp_work_locks WHERE work_id=?)", m.Target.WorkID).Scan(&locked); err != nil {
			return err
		}
		if locked {
			return ErrPolicyDenied
		}
	}
	return nil
}

func (d *Database) ProposeEdits(ctx context.Context, clock func() time.Time, edits []PersonalEdit, key string) (Proposal, error) {
	var out Proposal
	if (EditIntent{Edits: edits}).Operation() != "apply_batch" || len(key) != 64 {
		return out, ErrPolicyInvalid
	}
	release, err := d.policyFence(false)
	if err != nil {
		return out, err
	}
	defer release()
	profile, err := d.effectiveProfile(ctx)
	if err != nil {
		return out, err
	}
	if !FullAccess(profile) && profile != "assistant" && profile != "editor" {
		return out, ErrPolicyDenied
	}
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err = checkProposalClient(ctx, tx); err != nil {
		return out, err
	}
	who := domain.ChangeFrom(ctx)
	now := clock()
	r, err := readProposal(tx.QueryRowContext(ctx, "SELECT "+proposalColumns+" FROM change_proposals WHERE proposer=? AND request_hash=?", who.Actor, key), now)
	if err == nil {
		if !reflect.DeepEqual(edits, r.edits) {
			return out, ErrUndoReplay
		}
		return r.Proposal, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, "SAVEPOINT proposed"); err != nil {
		return out, err
	}
	var plan EditPlan
	j := JournalInput{Actor: who.Actor, Origin: who.Origin}
	if err = d.applyBatch(ctx, tx, now, edits, j, &plan, &EditReceipt{GroupID: who.GroupID}); err != nil {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, "ROLLBACK TO proposed; RELEASE proposed"); err != nil {
		return out, err
	}
	if err = proposalAllowed(ctx, tx, plan); err != nil {
		return out, err
	}
	raw, err := json.Marshal(edits)
	if err != nil {
		return out, err
	}
	diff, err := json.Marshal(plan)
	if err != nil {
		return out, err
	}
	if len(raw) > 8192 || len(diff) > 65536 {
		return out, ErrPolicyInvalid
	}
	r, err = readProposal(tx.QueryRowContext(ctx, `INSERT INTO change_proposals(proposer,profile,grant_revision,request_hash,created_at,expires_at,edits,plan)
 VALUES(?,?,?,?,?,?,?,?) RETURNING `+proposalColumns, who.Actor, profile, connection(ctx).Revision, key, now.Unix(), now.Add(24*time.Hour).Unix(), string(raw), string(diff)), now)
	if err != nil {
		return out, err
	}
	return r.Proposal, tx.Commit()
}

// Approval and refusal serialize with other writers even across processes.
// Only committed decisions are replayable. A stale diff is terminal.
func (d *Database) DecideProposal(ctx context.Context, clock func() time.Time, seq int64, version, action string) (Proposal, error) {
	var out Proposal
	if action != "approve" && action != "reject" {
		return out, ErrPolicyInvalid
	}
	release, err := d.policyFence(false)
	if err != nil {
		return out, err
	}
	defer release()
	role, err := d.effectiveProfile(ctx)
	if err != nil {
		return out, err
	}
	if !FullAccess(role) {
		return out, ErrPolicyDenied
	}
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err = checkProposalClient(ctx, tx); err != nil {
		return out, err
	}
	now := clock()
	who := domain.ChangeFrom(ctx)
	r, err := readProposal(tx.QueryRowContext(ctx, "SELECT "+proposalColumns+" FROM change_proposals WHERE seq=?", seq), now)
	if err != nil {
		return out, err
	}
	if version != r.Version {
		return out, ErrUndoStale
	}
	if !FullAccess(r.Profile) && r.Proposer == who.Actor {
		return out, ErrPolicyDenied
	}
	switch r.Status {
	case "pending":
	case "expired":
		if _, err = tx.ExecContext(ctx, "UPDATE change_proposals SET status='expired',reason='expired' WHERE seq=? AND status='pending'", seq); err != nil {
			return out, err
		}
		return r.Proposal, tx.Commit()
	case "applied", "rejected":
		if (action == "approve") != (r.Status == "applied") {
			return out, ErrUndoStale
		}
		return r.Proposal, nil
	default:
		return r.Proposal, nil
	}
	if action == "approve" || who.Channel == domain.MCPHTTP || who.Channel == domain.MCPStdio {
		if err = proposalAllowed(ctx, tx, r.Plan); err != nil {
			return out, err
		}
	}
	r.Reviewer = who.Actor
	r.DecidedAt = now.Unix()
	r.Status = "rejected"
	if action == "approve" {
		if err = d.approveProposal(ctx, tx, now, &r); err != nil {
			return out, err
		}
	}
	receipt, err := json.Marshal(r.Receipt)
	if err != nil {
		return out, err
	}
	var saved int64
	err = tx.QueryRowContext(ctx, `UPDATE change_proposals SET status=?,reviewer=?,decided_at=?,reason=?,receipt=? WHERE seq=? AND status='pending' RETURNING seq`, r.Status, r.Reviewer, r.DecidedAt, r.Reason, string(receipt), seq).Scan(&saved)
	if err != nil {
		return out, err
	}
	return r.Proposal, tx.Commit()
}

func (d *Database) approveProposal(ctx context.Context, tx *sql.Tx, now time.Time, r *proposalRow) error {
	who := domain.ChangeFrom(ctx)
	if id, named := strings.CutPrefix(r.Proposer, "mcp_client/"); named {
		var current bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM mcp_clients WHERE id=? AND profile=? AND revision=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>unixepoch()))`, id, r.Profile, r.grant).Scan(&current); err != nil {
			return err
		}
		if !current {
			r.Status = "stale"
			r.Reason = "grant_changed"
			return nil
		}
	}
	if (EditIntent{Edits: r.edits}).Operation() != "apply_batch" {
		return ErrPolicyInvalid
	}
	if _, err := tx.ExecContext(ctx, "SAVEPOINT approval"); err != nil {
		return err
	}
	j := JournalInput{Actor: who.Actor, Origin: who.Origin, Operation: "apply_batch", RequestID: who.RequestID, RequestHash: r.Version}
	result := EditReceipt{GroupID: who.GroupID}
	var plan EditPlan
	err := d.applyBatch(ctx, tx, now, r.edits, j, &plan, &result)
	var unavailable UndoUnavailable
	if err != nil && !errors.Is(err, ErrRevisionMismatch) && !errors.Is(err, ErrEditionNotFound) && !errors.Is(err, ErrUndoStale) && !errors.As(err, &unavailable) {
		return err
	}
	if err != nil || !reflect.DeepEqual(r.Plan, plan) {
		r.Status = "stale"
		r.Reason = "target_changed"
		_, err = tx.ExecContext(ctx, "ROLLBACK TO approval; RELEASE approval")
		return err
	}
	if _, err = tx.ExecContext(ctx, "RELEASE approval"); err != nil {
		return err
	}
	if err = recordEditReceipt(ctx, tx, now, j, result); err != nil {
		return err
	}
	r.Status = "applied"
	r.Receipt = &result
	return nil
}
