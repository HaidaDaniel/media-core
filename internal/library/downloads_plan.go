package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

const (
	downloadChapterPage = 50
	downloadHistoryPage = 10
	downloadBatchSize   = 50
	browserGrantPrefix  = "browser-v1/"
)

// A plan covers a single edition and a complete Narou inventory. Report
// what is on disk separately from what the producer currently offers.
type DownloadPlan struct {
	EditionID  string            `json:"edition_id"`
	SourceID   string            `json:"source_id"`
	State      string            `json:"state"`
	PlanID     string            `json:"plan_id,omitempty"`
	Generation string            `json:"generation,omitempty"`
	ObservedAt string            `json:"observed_at,omitempty"`
	Revision   string            `json:"revision,omitempty"`
	Policy     AcquisitionPolicy `json:"policy"`
	Available  int               `json:"available"`
	Local      int               `json:"local"`
	Removed    int               `json:"removed"`
	Missing    int               `json:"missing"`
	Changed    int               `json:"changed"`
	Active     int               `json:"active"`
	Page       int               `json:"page"`
	Pages      int               `json:"pages"`
	Chapters   []DownloadEntry   `json:"chapters"`
	Jobs       []DownloadHistory `json:"jobs"`
	Runs       []DownloadAttempt `json:"runs"`
	NextJobs   string            `json:"next_jobs,omitempty"`
	NextRuns   string            `json:"next_runs,omitempty"`
}

type DownloadEntry struct {
	Number  int  `json:"number"`
	Local   bool `json:"local"`
	Removed bool `json:"removed"`
	Changed bool `json:"changed"`
	Active  bool `json:"active"`
}

// These projections never include provider errors, argv, manifest bytes,
// staging handles, leases, request tokens or operator-controlled paths.
type DownloadHistory struct {
	ID                string `json:"id"`
	Count             int    `json:"count"`
	Status            string `json:"status"`
	Attempts          int    `json:"attempts"`
	MaxAttempts       int    `json:"max_attempts"`
	CreatedAt         string `json:"created_at"`
	PublishedRevision string `json:"published_revision,omitempty"`
	Reason            string `json:"reason,omitempty"`
	FailureID         string `json:"failure_id,omitempty"`
}

type DownloadAttempt struct {
	ID         string `json:"id"`
	JobID      string `json:"job_id"`
	Status     string `json:"status"`
	Attempt    int    `json:"attempt"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at,omitempty"`
}

type DownloadPaging struct {
	Page                   int
	JobsBefore, RunsBefore string
}

type downloadSnapshot struct {
	DownloadPlan
	source, grant, watch string
	entries              []DownloadEntry
}

// A watch can be rebound to the same edition. A later grant is not
// permission to execute work admitted under a revoked grant.
func browserGrant(source, edition, watch, grant string) string {
	return browserGrantPrefix + SHA256([]byte(strings.Join([]string{source, edition, watch, grant}, "\x00"))) + "/"
}
func (s downloadSnapshot) prefix() string {
	return browserGrant(s.source, s.EditionID, s.watch, s.grant)
}

func loadDownloadSnapshot(ctx context.Context, tx *sql.Tx, edition, code string) (downloadSnapshot, error) {
	var s downloadSnapshot
	if !validSourceID(edition) || !narouChapterSource.MatchString(code) {
		return s, ErrInvalidInput
	}
	s.EditionID, s.SourceID = edition, code
	s.Policy = AcquisitionPolicy{Provider: "narou", SourceID: code}
	var desired, observed, gen, digest string
	var revision int64
	var confirmed, quarantined bool
	err := tx.QueryRowContext(ctx, `SELECT s.id,COALESCE(s.current_revision,''),COALESCE(w.watch_id,''),COALESCE(i.id,''),
 COALESCE(w.desired,''),COALESCE(w.observed,''),COALESCE(w.generation,''),COALESCE(w.revision,0),
 COALESCE(h.generation,''),COALESCE(h.observed_at,''),COALESCE(h.digest,''),
 (r.turn IS NULL OR (r.ready=1 AND r.grant_id IS i.id)),q.watch_id IS NOT NULL,
 COALESCE(p.mode,'manual'),COALESCE(p.enabled,1),
 (SELECT COUNT(*) FROM content_chapters WHERE source_id=s.id AND revision_id=s.current_revision)
 FROM content_sources s JOIN editions e ON e.id=s.edition_id JOIN works k ON k.id=e.work_id
 LEFT JOIN watch_links w ON w.content_source_id=s.id AND w.producer='release-watcher'
 LEFT JOIN import_bindings i ON i.namespace=w.producer AND i.publication_id=w.publication_id AND i.edition_id=s.edition_id AND i.state='active'
 LEFT JOIN watch_inventory_heads h ON h.producer=w.producer AND h.watch_id=w.watch_id
 LEFT JOIN watch_replay r ON r.producer=w.producer AND r.watch_id=w.watch_id
 LEFT JOIN watch_event_conflicts q ON q.producer=w.producer AND q.watch_id=w.watch_id
 LEFT JOIN acquisition_policies p ON p.provider=s.provider AND p.source_id=s.external_id
 WHERE s.provider='narou' AND s.external_id=? AND s.edition_id=? AND e.archived_at IS NULL AND k.archived_at IS NULL
 AND e.kind IN ('web_novel','book','light_novel')`, code, edition).Scan(&s.source, &s.Revision, &s.watch, &s.grant, &desired, &observed, &gen, &revision,
		&s.Generation, &s.ObservedAt, &digest, &confirmed, &quarantined, &s.Policy.Mode, &s.Policy.Enabled, &s.Local)
	if errors.Is(err, sql.ErrNoRows) {
		return s, ErrSourceNotFound
	}
	if err != nil {
		return s, err
	}
	switch {
	case s.watch == "":
		s.State = "unlinked"
	case desired == "detached":
		s.State = "detached"
	case s.grant == "":
		s.State = "unbound"
	case quarantined:
		s.State = "quarantined"
	case desired != "active" || observed == "paused" || !s.Policy.Enabled:
		s.State = "paused"
	case observed == "removed" || observed == "unavailable":
		s.State = "unavailable"
	case s.Generation == "":
		s.State = "awaiting_inventory"
	case observed != "active" || gen != s.Generation || !confirmed:
		s.State = "sync_pending"
	default:
		s.State = "ready"
	}
	if s.Generation == "" {
		s.entries = []DownloadEntry{}
		return s, nil
	}
	// Materialize membership once. A left join to the JSON expansion
	// degenerates into a scan of every queued number for every chapter.
	// Ignore remote numbers that have only appeared in an event. A newer
	// event may withhold an item but cannot make a removed item available.
	rows, err := tx.QueryContext(ctx, `WITH pending(id,explicit,missing,refresh,removals) AS (
 SELECT j.id,`+explicitRefresh+`,j.missing_chapters_json,j.refresh_chapters_json,j.remove_chapters_json FROM download_jobs j
 WHERE provider='narou' AND source_id=? AND status='queued' AND ((lease_until IS NULL AND attempts<max_attempts) OR lease_until>?)
 AND (j.trigger IN ('manual','baseline') OR j.lease_until IS NOT NULL OR (?='automatic' AND j.trigger IN ('inventory','event')))
 AND (j.refresh_token IS NULL OR j.refresh_token NOT GLOB 'browser-v1/*' OR substr(j.refresh_token,1,length(?))=?)
 )`+acquisitionRemainders+`, busy AS (
 SELECT n FROM remainder WHERE action IN ('missing','refresh')
 AND id NOT IN (SELECT id FROM remainder WHERE action='obsolete'))
 SELECT h.number,c.number IS NOT NULL,h.change='removed' OR r.removed_at IS NOT NULL,r.dirty,h.number IN (SELECT n FROM busy)
 FROM watch_inventory_changes h JOIN acquisition_remote_chapters r ON r.provider='narou' AND r.source_id=? AND r.number=h.number
 LEFT JOIN content_chapters c ON c.source_id=h.source_id AND c.revision_id=? AND c.number=h.number
 WHERE h.producer='release-watcher' AND h.watch_id=? AND h.source_id=? AND h.generation IS NOT NULL
 AND h.seq=(SELECT MAX(seq) FROM watch_inventory_changes WHERE producer=h.producer AND watch_id=h.watch_id AND number=h.number AND generation IS NOT NULL)
 ORDER BY h.change='removed',h.position,h.number`, code, nowUTC(), s.Policy.Mode, s.prefix(), s.prefix(),
		s.source, s.Revision, "narou", code, code, s.Revision, s.watch, s.source)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var c DownloadEntry
		if err := rows.Scan(&c.Number, &c.Local, &c.Removed, &c.Changed, &c.Active); err != nil {
			return s, err
		}
		if c.Number < 1 || int64(c.Number) > 1<<53-1 {
			return s, ErrSourceConflict
		}
		c.Changed = c.Changed && c.Local && !c.Removed
		if c.Removed {
			s.Removed++
		} else {
			s.Available++
			switch {
			case c.Active:
				s.Active++
			case !c.Local:
				s.Missing++
			case c.Changed:
				s.Changed++
			}
		}
		s.entries = append(s.entries, c)
	}
	if err := rows.Err(); err != nil {
		return s, err
	}
	if s.Available > MaxWatchInventory {
		return s, ErrSourceConflict
	}
	if s.State == "ready" {
		raw, err := json.Marshal([]any{s.prefix(), revision, digest, s.Generation, s.Revision, s.Policy.Mode, s.entries})
		if err != nil {
			return s, err
		}
		s.PlanID = SHA256(raw)
	}
	return s, nil
}

func (s *Store) DownloadPlan(ctx context.Context, edition, code string, p DownloadPaging) (DownloadPlan, error) {
	if p.Page < 1 || p.Page > 1_000_000 {
		return DownloadPlan{}, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DownloadPlan{}, err
	}
	defer tx.Rollback()
	snap, err := loadDownloadSnapshot(ctx, tx, edition, code)
	if err != nil {
		return DownloadPlan{}, err
	}
	out := snap.DownloadPlan
	out.Page = p.Page
	out.Pages = max(1, (len(snap.entries)+downloadChapterPage-1)/downloadChapterPage)
	if out.Page > out.Pages {
		return DownloadPlan{}, ErrInvalidInput
	}
	start := (out.Page - 1) * downloadChapterPage
	out.Chapters = append([]DownloadEntry{}, snap.entries[start:min(start+downloadChapterPage, len(snap.entries))]...)
	if err := out.jobHistory(ctx, tx, p.JobsBefore, snap.prefix()); err != nil {
		return DownloadPlan{}, err
	}
	if err := out.runHistory(ctx, tx, p.RunsBefore); err != nil {
		return DownloadPlan{}, err
	}
	return out, tx.Commit()
}
