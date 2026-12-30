package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"golang.org/x/sys/unix"
)

var (
	ErrPolicyDenied  = errors.New("MCP action denied by policy")
	ErrPolicyStale   = errors.New("policy changed, refresh the preview")
	ErrPolicyInvalid = errors.New("invalid policy target or transition")
)

type PolicyChange struct {
	Action   string `json:"action"`
	WorkID   string `json:"work_id,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	Profile  string `json:"profile,omitempty"`
}
type PolicyEvent struct {
	PolicyChange
	Seq        int64  `json:"seq"`
	RecordedAt int64  `json:"recorded_at"`
	Actor      string `json:"actor"`
	Channel    string `json:"channel"`
}
type PolicyClient struct {
	ID      string `json:"id"`
	Profile string `json:"profile"`
}
type PolicyState struct {
	Revision    int64          `json:"revision"`
	Paused      bool           `json:"paused"`
	Actor       string         `json:"actor"`
	Profile     string         `json:"profile"`
	WorkID      string         `json:"work_id,omitempty"`
	Locked      bool           `json:"locked"`
	Locks       []string       `json:"locks,omitempty"`
	Clients     []PolicyClient `json:"clients,omitempty"`
	Events      []PolicyEvent  `json:"events,omitempty"`
	MoreClients bool           `json:"more_clients,omitempty"`
	MoreLocks   bool           `json:"more_locks,omitempty"`
}

// Flock a separate stable file, never an SQLite descriptor. Shared leases
// span complete effects, including filesystem and upstream calls. Revocation,
// rotation and policy changes acquire the exclusive side across processes.
func (d *Database) policyFence(exclusive bool) (func(), error) {
	f, err := os.OpenFile(filepath.Join(filepath.Dir(d.path), "mcp-policy.lock"), os.O_RDWR|os.O_CREATE|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, ErrLocked
	}
	flags := unix.LOCK_SH
	if exclusive {
		flags = unix.LOCK_EX
	}
	if err := flockWithDeadline(f, flags, 2*time.Second); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

type authenticatedClient struct{}

// WithClient carries only server-authenticated connection metadata.
func WithClient(ctx context.Context, c ClientProfile) context.Context {
	c.Name = ""
	return context.WithValue(ctx, authenticatedClient{}, c)
}
func connection(ctx context.Context) ClientProfile {
	c, _ := ctx.Value(authenticatedClient{}).(ClientProfile)
	return c
}

func (d *Database) effectiveProfile(ctx context.Context) (string, error) {
	who := domain.ChangeFrom(ctx)
	switch who.Channel {
	case domain.CLI, domain.Web, domain.MCPStdio:
		return "full", nil
	case domain.MCPHTTP:
		c := connection(ctx)
		if c.ID == "" && who.Actor == "shared_owner" {
			return "full", nil
		}
		if who.Actor != "mcp_client/"+c.ID || !supportedClientProfile(c.Profile) {
			return "", ErrPolicyDenied
		}
		var p string
		if err := d.db.QueryRowContext(ctx, "SELECT profile FROM mcp_clients WHERE id=? AND revision=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>?)", c.ID, c.Revision, time.Now().Unix()).Scan(&p); err != nil || p != c.Profile {
			return "", ErrPolicyDenied
		}
		return p, nil
	}
	return "", ErrPolicyDenied
}

func FullAccess(p string) bool { return p == "admin" || p == "full" }

func (d *Database) deny(ctx context.Context, tool, reason string) error {
	who := domain.ChangeFrom(ctx)
	_, err := d.db.ExecContext(ctx, "INSERT INTO mcp_denials(recorded_at,actor,channel,tool,reason) VALUES(unixepoch(),?,?,?,?)", who.Actor, who.Channel, tool, reason)
	if err != nil {
		return err
	}
	return errors.Join(ErrPolicyDenied, errors.New(reason))
}

// Targets come from the decoded handler input, never a parallel parse of
// client JSON. Unresolved multi-work effects are refused while locks exist.
type Targets struct {
	Works, Editions, Notes, Relations, Claims []string
	SourceProvider, SourceID                  string
	Intent                                    EditIntent
	Proposal                                  int64
	NewOnly                                   bool
	Unresolved                                bool
}

func (d *Database) unlocked(ctx context.Context, targets Targets) bool {
	if targets.Unresolved {
		return false
	}
	works := targets.Works
	editions := targets.Editions
	one := func(query string, args ...any) string {
		var id string
		if err := d.db.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
			return ""
		}
		return id
	}
	for _, id := range targets.Notes {
		works = append(works, one("SELECT coalesce(n.work_id,e.work_id) FROM notes n LEFT JOIN editions e ON e.id=n.edition_id WHERE n.id=?", id))
	}
	for _, id := range targets.Claims {
		editions = append(editions, one("SELECT edition_id FROM origin_claims WHERE id=?", id))
	}
	for _, id := range targets.Relations {
		var scope, a, b string
		if err := d.db.QueryRowContext(ctx, "SELECT scope,from_id,to_id FROM media_relations WHERE id=?", id).Scan(&scope, &a, &b); err != nil {
			return false
		}
		if scope == "work" {
			works = append(works, a, b)
		} else {
			editions = append(editions, a, b)
		}
	}
	if targets.SourceProvider != "" || targets.SourceID != "" {
		editions = append(editions, one("SELECT edition_id FROM content_sources WHERE provider=? AND external_id=?", targets.SourceProvider, targets.SourceID))
	}
	if targets.Proposal > 0 {
		var unlocked bool
		err := d.db.QueryRowContext(ctx, `SELECT NOT EXISTS(
 SELECT 1 FROM change_proposals p,json_each(p.plan,'$.members') m
 JOIN mcp_work_locks l ON l.work_id=json_extract(m.value,'$.target.work_id')
 WHERE p.seq=?) AND EXISTS(SELECT 1 FROM change_proposals WHERE seq=?)`, targets.Proposal, targets.Proposal).Scan(&unlocked)
		return err == nil && unlocked
	}
	in := targets.Intent
	for _, edit := range in.Edits {
		editions = append(editions, edit.EditionID)
	}
	if in.Seq != 0 || in.GroupID != "" {
		rows, err := d.db.QueryContext(ctx, `SELECT work_id,other_work_id FROM change_log LEFT JOIN link_changes USING(seq)
   WHERE (seq=? AND ?>0) OR (group_id=? AND ?<>'') LIMIT 17`, in.Seq, in.Seq, in.GroupID, in.GroupID)
		if err != nil {
			return false
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			var a string
			var b sql.NullString
			if err := rows.Scan(&a, &b); err != nil {
				return false
			}
			works = append(works, a)
			if b.Valid {
				works = append(works, b.String)
			}
			count++
		}
		if rows.Err() != nil || count == 0 || count > MaxEdits {
			return false
		}
	}
	for _, ed := range editions {
		works = append(works, one("SELECT work_id FROM editions WHERE id=?", ed))
	}
	for _, w := range works {
		if w == "" || one("SELECT id FROM works WHERE id=? AND NOT EXISTS(SELECT 1 FROM mcp_work_locks WHERE work_id=works.id)", w) != w {
			return false
		}
	}
	return len(works) > 0 || targets.NewOnly
}

type AccessRequest struct {
	Tool           string
	Read, Personal bool
	Resolve        func() Targets
}

func (r AccessRequest) permits(profile string) bool {
	return FullAccess(profile) || profile == "editor" && r.Personal || profile == "assistant" && r.Tool == "propose_edits"
}

func (d *Database) PermitMCP(ctx context.Context, r AccessRequest) (func(), error) {
	// Even if a profile changed after HTTP authentication or while waiting,
	// only the current grant inside the fence can authorize a handler.
	if c := connection(ctx); c.ID != "" && !r.Read && !r.permits(c.Profile) {
		return nil, d.deny(ctx, r.Tool, "profile")
	}
	// The access decision itself rechecks identity and all authorization
	// under the exclusive fence in ApplyPolicy. Do not upgrade a shared lease.
	if r.Read || r.Tool == "confirm_access" {
		if _, err := d.effectiveProfile(ctx); err != nil {
			return nil, d.deny(ctx, r.Tool, "stale_grant")
		}
		return func() {}, nil
	}
	release, err := d.policyFence(false)
	if err != nil {
		return nil, err
	}
	allowed := false
	defer func() {
		if !allowed {
			release()
		}
	}()
	p, err := d.effectiveProfile(ctx)
	if err != nil || !r.permits(p) {
		return nil, d.deny(ctx, r.Tool, "profile")
	}
	var paused, locks bool
	if err := d.db.QueryRowContext(ctx, "SELECT paused,EXISTS(SELECT 1 FROM mcp_work_locks) FROM mcp_policy WHERE id=1").Scan(&paused, &locks); err != nil {
		return nil, err
	}
	if paused {
		return nil, d.deny(ctx, r.Tool, "paused")
	}
	if locks && (r.Resolve == nil || !d.unlocked(ctx, r.Resolve())) {
		return nil, d.deny(ctx, r.Tool, "locked_or_unresolved")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	allowed = true
	return release, nil
}

func (d *Database) Policy(ctx context.Context, work string) (PolicyState, error) {
	release, err := d.policyFence(false)
	if err != nil {
		return PolicyState{}, err
	}
	defer release()
	return d.readPolicy(ctx, work)
}

func (d *Database) readPolicy(ctx context.Context, work string) (PolicyState, error) {
	p, err := d.effectiveProfile(ctx)
	if err != nil {
		return PolicyState{}, err
	}
	v := PolicyState{Actor: domain.ChangeFrom(ctx).Actor, Profile: p, WorkID: work}
	var exists bool
	if err := d.db.QueryRowContext(ctx, `SELECT revision,paused,EXISTS(SELECT 1 FROM mcp_work_locks WHERE work_id=?),EXISTS(SELECT 1 FROM works WHERE id=?) FROM mcp_policy WHERE id=1`, work, work).Scan(&v.Revision, &v.Paused, &v.Locked, &exists); err != nil {
		return PolicyState{}, err
	}
	if work != "" && !exists {
		return PolicyState{}, ErrPolicyInvalid
	}
	if !FullAccess(p) {
		return v, nil
	}
	rows, err := d.db.QueryContext(ctx, "SELECT id,profile FROM mcp_clients WHERE revoked_at IS NULL AND (expires_at IS NULL OR expires_at>unixepoch()) ORDER BY id LIMIT 101")
	if err != nil {
		return PolicyState{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var c PolicyClient
		if err := rows.Scan(&c.ID, &c.Profile); err != nil {
			return PolicyState{}, err
		}
		if len(v.Clients) == 100 {
			v.MoreClients = true
		} else {
			v.Clients = append(v.Clients, c)
		}
	}
	if err := rows.Err(); err != nil {
		return PolicyState{}, err
	}
	rows, err = d.db.QueryContext(ctx, "SELECT work_id FROM mcp_work_locks ORDER BY work_id LIMIT 101")
	if err != nil {
		return PolicyState{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return PolicyState{}, err
		}
		if len(v.Locks) == 100 {
			v.MoreLocks = true
		} else {
			v.Locks = append(v.Locks, id)
		}
	}
	if err := rows.Err(); err != nil {
		return PolicyState{}, err
	}
	rows, err = d.db.QueryContext(ctx, "SELECT seq,recorded_at,actor,channel,action,work_id,client_id,profile FROM mcp_policy_events WHERE (?='' OR work_id='' OR work_id=?) ORDER BY seq DESC LIMIT 50", work, work)
	if err != nil {
		return PolicyState{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var e PolicyEvent
		if err := rows.Scan(&e.Seq, &e.RecordedAt, &e.Actor, &e.Channel, &e.Action, &e.WorkID, &e.ClientID, &e.Profile); err != nil {
			return PolicyState{}, err
		}
		v.Events = append(v.Events, e)
	}
	return v, rows.Err()
}

func (d *Database) checkPolicy(ctx context.Context, c PolicyChange) (PolicyState, error) {
	v, err := d.readPolicy(ctx, c.WorkID)
	if err != nil {
		return PolicyState{}, err
	}
	who := domain.ChangeFrom(ctx)
	mcp := who.Channel == domain.MCPHTTP || who.Channel == domain.MCPStdio
	if !FullAccess(v.Profile) || mcp && (v.Paused || c.Action == "unlock" || c.Action == "resume" || c.ClientID != "" && who.Actor == "mcp_client/"+c.ClientID) {
		return PolicyState{}, d.deny(ctx, "change_access", "owner_recovery")
	}
	switch c.Action {
	case "lock", "unlock":
		if c.WorkID != "" && c.Profile == "" && c.ClientID == "" && v.Locked == (c.Action == "unlock") {
			return v, nil
		}
	case "pause", "resume":
		if c.WorkID == "" && c.Profile == "" && c.ClientID == "" && v.Paused == (c.Action == "resume") {
			return v, nil
		}
	case "assign":
		var active bool
		if c.WorkID == "" && supportedClientProfile(c.Profile) && d.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM mcp_clients WHERE id=? AND revoked_at IS NULL AND profile<>? AND (expires_at IS NULL OR expires_at>unixepoch()))", c.ClientID, c.Profile).Scan(&active) == nil && active {
			return v, nil
		}
	}
	return PolicyState{}, ErrPolicyInvalid
}

func (d *Database) PreviewPolicy(ctx context.Context, c PolicyChange) (PolicyState, error) {
	release, err := d.policyFence(false)
	if err != nil {
		return PolicyState{}, err
	}
	defer release()
	return d.checkPolicy(ctx, c)
}

func (d *Database) ApplyPolicy(ctx context.Context, c PolicyChange, version int64) (PolicyEvent, error) {
	release, err := d.policyFence(true)
	if err != nil {
		return PolicyEvent{}, err
	}
	defer release()
	v, err := d.checkPolicy(ctx, c)
	if err != nil {
		return PolicyEvent{}, err
	}
	if v.Revision != version {
		return PolicyEvent{}, ErrPolicyStale
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return PolicyEvent{}, err
	}
	defer tx.Rollback()
	next := v.Paused
	switch c.Action {
	case "pause", "resume":
		next = c.Action == "pause"
	case "lock":
		_, err = tx.ExecContext(ctx, "INSERT INTO mcp_work_locks(work_id) VALUES(?)", c.WorkID)
	case "unlock":
		_, err = tx.ExecContext(ctx, "DELETE FROM mcp_work_locks WHERE work_id=?", c.WorkID)
	case "assign":
		var id string
		err = tx.QueryRowContext(ctx, "UPDATE mcp_clients SET profile=?,revision=revision+1 WHERE id=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>unixepoch()) RETURNING id", c.Profile, c.ClientID).Scan(&id)
	}
	if err != nil {
		return PolicyEvent{}, err
	}
	var revision int64
	if err = tx.QueryRowContext(ctx, "UPDATE mcp_policy SET revision=revision+1,paused=? WHERE id=1 AND revision=? RETURNING revision", next, v.Revision).Scan(&revision); err != nil {
		return PolicyEvent{}, err
	}
	who := domain.ChangeFrom(ctx)
	e := PolicyEvent{PolicyChange: c, Actor: who.Actor, Channel: string(who.Channel), RecordedAt: time.Now().Unix()}
	err = tx.QueryRowContext(ctx, "INSERT INTO mcp_policy_events(recorded_at,actor,channel,action,work_id,client_id,profile) VALUES(?,?,?,?,?,?,?) RETURNING seq", e.RecordedAt, e.Actor, e.Channel, c.Action, c.WorkID, c.ClientID, c.Profile).Scan(&e.Seq)
	if err != nil {
		return PolicyEvent{}, err
	}
	return e, tx.Commit()
}
