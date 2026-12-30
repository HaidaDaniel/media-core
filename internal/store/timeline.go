package store

import (
	"context"
	"database/sql"
	"strings"
)

// Timeline uses sequence order, including when clocks tie or go backwards.
// All scalar metadata is bounded. Never join observation bodies, provenance,
// request payloads, source URLs, provider diagnostics or filesystem paths.
type TimelineFilter struct {
	WorkID, EditionID, Channel, Actor, Operation, GroupID, From, Until, JobID string
	High, Before, Exact                                                       int64
	Limit                                                                     int
}

type ChangeValue struct {
	Revision *int64 `json:"revision,omitempty"`
	ID       string `json:"id,omitempty"`
	Value    string `json:"value,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Language string `json:"language,omitempty"`
	Label    string `json:"label,omitempty"`
	Archived bool   `json:"archived,omitempty"`
}

type ChangeItem struct {
	Seq            int64       `json:"seq"`
	GroupID        string      `json:"group_id"`
	RecordedAt     string      `json:"recorded_at"`
	Channel        string      `json:"channel"`
	Actor          string      `json:"actor"`
	Origin         string      `json:"origin"`
	Operation      string      `json:"operation"`
	WorkID         string      `json:"work_id,omitempty"`
	EditionID      string      `json:"edition_id,omitempty"`
	Archived       bool        `json:"archived"`
	OtherWorkID    string      `json:"other_work_id,omitempty"`
	OtherEditionID string      `json:"other_edition_id,omitempty"`
	RecordID       string      `json:"record_id,omitempty"`
	BeforeKnown    bool        `json:"before_known"`
	Before         ChangeValue `json:"before"`
	After          ChangeValue `json:"after"`
	Outcome        string      `json:"outcome"`
	Undo           string      `json:"undo"`
	Reason         string      `json:"undo_reason,omitempty"`
	Correction     string      `json:"correction,omitempty"`
	Reverses       *int64      `json:"reverses_seq,omitempty"`
	ReversedBy     *int64      `json:"reversed_by_seq,omitempty"`
	Stage          string      `json:"stage,omitempty"`
	Action         string      `json:"action,omitempty"`
	Status         string      `json:"status,omitempty"`
	SourceID       string      `json:"source_id,omitempty"`
	JobID          string      `json:"job_id,omitempty"`
	Count          *int        `json:"item_count,omitempty"`
}

type TitleDelta struct {
	Target    string `json:"target"`
	ID        string `json:"id"`
	Text      string `json:"text"`
	Before    string `json:"before"`
	After     string `json:"after"`
	Truncated bool   `json:"truncated,omitempty"`
}

type ChangeDetail struct {
	Change          ChangeItem   `json:"change"`
	Titles          []TitleDelta `json:"titles"`
	Truncated       bool         `json:"truncated"`
	RunID           string       `json:"run_id,omitempty"`
	Attempt         *int         `json:"attempt,omitempty"`
	VersionID       string       `json:"version_id,omitempty"`
	Number          *int         `json:"number,omitempty"`
	SelectionSeq    *int64       `json:"selection_seq,omitempty"`
	Mode            string       `json:"mode,omitempty"`
	Enabled         *bool        `json:"enabled,omitempty"`
	Desired         string       `json:"desired,omitempty"`
	Observed        string       `json:"observed,omitempty"`
	WatchID         string       `json:"watch_id,omitempty"`
	LinkRevision    *int64       `json:"link_revision,omitempty"`
	IntentSeq       *int64       `json:"intent_seq,omitempty"`
	IntervalSeconds *int64       `json:"interval_seconds,omitempty"`
	ScanResult      string       `json:"scan_result,omitempty"`
}

// Values come from retained row IDs, never from the current effective
// observation. Only controlled column names are interpolated.
func timelineValue(side string) string {
	revision := "b.revision"
	if side == "before" {
		revision = "b.previous_revision"
	}
	return strings.ReplaceAll(`COALESCE(l.@_state,`+revision+`,
 CASE
 WHEN c.operation IN ('progress_recorded','progress_retracted') THEN
   (SELECT unit||' '||substr(position,1,64)||coalesce('/'||substr(total,1,64),'') FROM progress_observations WHERE id=c.@_id)
 WHEN c.operation='consumption_set' THEN (SELECT value FROM consumption_observations WHERE id=c.@_id)
 WHEN c.operation='intention_set' THEN (SELECT value FROM intention_observations WHERE id=c.@_id)
 WHEN c.operation='publication_recorded' THEN (SELECT value FROM publication_observations WHERE id=c.@_id)
 WHEN c.operation='rating_set' THEN (SELECT cast(value AS TEXT) FROM rating_observations WHERE id=c.@_id)
 WHEN c.operation IN ('tag_attached','tag_detached') THEN (SELECT t.name FROM tag_assignments a JOIN tags t ON a.tag_id=t.id WHERE a.id=c.@_id)
 END,'')`, "@", side)
}

func (d *Database) TimelineBoundary(ctx context.Context) (high int64, since string, err error) {
	err = d.db.QueryRowContext(ctx, "SELECT coalesce(max(seq),0),(SELECT applied_at FROM schema_migrations WHERE version=32) FROM change_log").Scan(&high, &since)
	return
}

func (d *Database) Timeline(ctx context.Context, f TimelineFilter) ([]ChangeItem, error) {
	var where strings.Builder
	args := []any{f.High}
	where.WriteString(" WHERE c.seq<=?")
	add := func(expr string, v any) { where.WriteString(" AND " + expr); args = append(args, v) }
	if f.Exact > 0 {
		add("c.seq=?", f.Exact)
	}
	if f.Before > 0 {
		add("c.seq<?", f.Before)
	}
	if f.WorkID != "" || f.EditionID != "" {
		where.WriteString(" AND EXISTS(SELECT 1 FROM change_targets t WHERE t.seq=c.seq")
		if f.WorkID != "" {
			add("t.work_id=?", f.WorkID)
		}
		if f.EditionID != "" {
			add("t.edition_id=?", f.EditionID)
		}
		where.WriteString(")")
	}
	for _, filter := range []struct{ expr, value string }{
		{"c.channel=?", f.Channel}, {"c.actor=?", f.Actor}, {"c.operation=?", f.Operation}, {"c.group_id=?", f.GroupID},
		{"c.recorded_at>=?", f.From}, {"c.recorded_at<?", f.Until}, {"b.job_id=?", f.JobID},
	} {
		if filter.value != "" {
			add(filter.expr, filter.value)
		}
	}
	args = append(args, f.Limit)
	q := `SELECT c.seq,c.group_id,c.recorded_at,c.channel,c.actor,c.origin,c.operation,coalesce(c.work_id,''),coalesce(c.edition_id,''),
 (w.archived_at IS NOT NULL OR e.archived_at IS NOT NULL),coalesce(l.other_work_id,''),coalesce(l.other_edition_id,''),
 coalesce(c.record_id,''),c.before_known,c.before_revision,coalesce(c.before_id,''),` + timelineValue("before") + `,
 coalesce(k.before_kind,''),substr(coalesce(k.before_language,''),1,35),substr(coalesce(k.before_label,''),1,128),k.before_archived_at IS NOT NULL,
 c.after_revision,coalesce(c.after_id,''),` + timelineValue("after") + `,
 coalesce(k.after_kind,''),substr(coalesce(k.after_language,b.language,''),1,35),substr(coalesce(k.after_label,''),1,128),k.after_archived_at IS NOT NULL,
 c.outcome,c.undo,coalesce(l.reason,b.reason,CASE WHEN a.seq IS NOT NULL THEN 'external'
 WHEN c.operation IN ('cover_retired','cover_selected') THEN 'cache_unverified'
 WHEN c.reverses_seq IS NOT NULL THEN 'reversal' ELSE 'not_supported' END),
 coalesce(nullif(l.correction,'none'),''),c.reverses_seq,r.seq,
 coalesce(a.stage,b.stage,''),coalesce(a.action,''),coalesce(b.job_status,a.observed,''),coalesce(a.source_id,b.source_id,''),coalesce(b.job_id,''),b.item_count
 FROM change_log c LEFT JOIN works w ON w.id=c.work_id LEFT JOIN editions e ON e.id=c.edition_id
 LEFT JOIN catalog_changes k ON k.seq=c.seq LEFT JOIN link_changes l ON l.seq=c.seq
 LEFT JOIN content_changes b ON b.seq=c.seq LEFT JOIN watch_changes a ON a.seq=c.seq
 LEFT JOIN change_log r ON r.reverses_seq=c.seq` + where.String() + " ORDER BY c.seq DESC LIMIT ?"
	rows, err := d.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ChangeItem{}
	for rows.Next() {
		var x ChangeItem
		if err := rows.Scan(&x.Seq, &x.GroupID, &x.RecordedAt, &x.Channel, &x.Actor, &x.Origin, &x.Operation, &x.WorkID, &x.EditionID, &x.Archived, &x.OtherWorkID, &x.OtherEditionID, &x.RecordID, &x.BeforeKnown,
			&x.Before.Revision, &x.Before.ID, &x.Before.Value, &x.Before.Kind, &x.Before.Language, &x.Before.Label, &x.Before.Archived,
			&x.After.Revision, &x.After.ID, &x.After.Value, &x.After.Kind, &x.After.Language, &x.After.Label, &x.After.Archived,
			&x.Outcome, &x.Undo, &x.Reason, &x.Correction, &x.Reverses, &x.ReversedBy, &x.Stage, &x.Action, &x.Status, &x.SourceID, &x.JobID, &x.Count); err != nil {
			return nil, err
		}
		result = append(result, x)
	}
	return result, rows.Err()
}

func (d *Database) TimelineDetail(ctx context.Context, seq int64) (ChangeDetail, error) {
	var x ChangeDetail
	items, err := d.Timeline(ctx, TimelineFilter{High: seq, Exact: seq, Limit: 1})
	if err != nil {
		return x, err
	}
	if len(items) == 0 {
		return x, sql.ErrNoRows
	}
	x.Change = items[0]
	x.Titles = []TitleDelta{}
	err = d.db.QueryRowContext(ctx, `SELECT coalesce(b.run_id,''),b.attempt,coalesce(b.version_id,''),b.number,b.selection_seq,coalesce(b.mode,''),b.enabled,
 coalesce(a.desired,''),coalesce(a.observed,''),coalesce(a.watch_id,''),a.link_revision,a.intent_seq,a.interval_seconds,coalesce(a.scan_result,'')
 FROM change_log c LEFT JOIN content_changes b ON b.seq=c.seq LEFT JOIN watch_changes a ON a.seq=c.seq WHERE c.seq=?`, seq).Scan(
		&x.RunID, &x.Attempt, &x.VersionID, &x.Number, &x.SelectionSeq, &x.Mode, &x.Enabled, &x.Desired, &x.Observed, &x.WatchID, &x.LinkRevision, &x.IntentSeq, &x.IntervalSeconds, &x.ScanResult)
	if err != nil {
		return x, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT d.target,d.title_id,substr(coalesce(w.text,e.text,''),1,256),
 d.before_state,d.after_state,length(coalesce(w.text,e.text,''))>256 FROM catalog_title_changes d
 LEFT JOIN work_titles w ON d.target='work' AND w.id=d.title_id
 LEFT JOIN edition_titles e ON d.target='edition' AND e.id=d.title_id
 WHERE d.seq=? ORDER BY (d.before_state='preferred' OR d.after_state='preferred') DESC,d.target,d.title_id LIMIT 33`, seq)
	if err != nil {
		return x, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(x.Titles) == 32 {
			x.Truncated = true
			break
		}
		var title TitleDelta
		if err := rows.Scan(&title.Target, &title.ID, &title.Text, &title.Before, &title.After, &title.Truncated); err != nil {
			return x, err
		}
		x.Titles = append(x.Titles, title)
	}
	return x, rows.Err()
}
