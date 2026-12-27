package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// Cursors name the last displayed row. Restrict the lookup to this same
// source so a cursor from another edition cannot select or skip its jobs.
func downloadBefore(ctx context.Context, tx *sql.Tx, code, cursor string, runs bool) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	if !validSourceID(cursor) {
		return 0, ErrInvalidInput
	}
	q := "SELECT rowid FROM download_jobs WHERE provider='narou' AND source_id=? AND id=?"
	if runs {
		q = "SELECT rowid FROM acquisition_runs WHERE provider='narou' AND source_id=? AND id=?"
	}
	var seq int64
	if err := tx.QueryRowContext(ctx, q, code, cursor).Scan(&seq); errors.Is(err, sql.ErrNoRows) {
		return 0, ErrInvalidInput
	} else if err != nil {
		return 0, err
	}
	return seq, nil
}

const historyQuery = `SELECT j.id,j.status,j.attempts,j.max_attempts,j.created_at,COALESCE(j.published_revision,''),
 COALESCE(j.last_error,j.error,''),j.updated_at,j.request_sha256,COALESCE(j.result_sha256,''),
 COALESCE((SELECT id FROM acquisition_runs a WHERE a.job_id=j.id ORDER BY a.rowid DESC LIMIT 1),''),
 json_array_length(j.missing_chapters_json)+json_array_length(j.refresh_chapters_json),json_array_length(j.remove_chapters_json),
 COALESCE(j.lease_until,''),COALESCE(j.refresh_token,'')
 FROM download_jobs j WHERE j.provider='narou' AND j.source_id=?`

func scanDownloadHistory(row interface{ Scan(...any) error }, prefix string) (DownloadHistory, error) {
	var j DownloadHistory
	var message, updated, request, result, run, token string
	var removed int
	var lease string
	if err := row.Scan(&j.ID, &j.Status, &j.Attempts, &j.MaxAttempts, &j.CreatedAt, &j.PublishedRevision, &message, &updated, &request, &result, &run, &j.Count, &removed, &lease, &token); err != nil {
		return j, err
	}
	if j.Status == "queued" && lease != "" {
		if lease <= nowUTC() {
			j.Reason = "recovery_pending"
			return j, nil
		}
		j.Status = "running"
	}
	if j.Status == "failed" || j.Status == "queued" {
		switch {
		case message == SupersededJob || strings.HasPrefix(token, browserGrantPrefix) && !strings.HasPrefix(token, prefix):
			j.Reason = "superseded"
		case strings.Contains(message, "integrity review"):
			j.Reason = "integrity_review"
		case j.Status == "failed":
			j.Reason = "failed"
			if removed == 0 && j.Count > 0 && j.Count <= MaxWatchInventory && lease == "" {
				raw, err := json.Marshal([]any{j.ID, j.Attempts, request, updated, run, result})
				if err != nil {
					return j, err
				}
				j.FailureID = SHA256(raw)
			}
		case message != "":
			j.Reason = "attempt_failed"
		}
	}
	return j, nil
}

func (p *DownloadPlan) jobHistory(ctx context.Context, tx *sql.Tx, cursor, prefix string) error {
	before, err := downloadBefore(ctx, tx, p.SourceID, cursor, false)
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, historyQuery+" AND (?=0 OR j.rowid<?) ORDER BY j.rowid DESC LIMIT ?", p.SourceID, before, before, downloadHistoryPage+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	p.Jobs = []DownloadHistory{}
	for rows.Next() {
		if len(p.Jobs) == downloadHistoryPage {
			p.NextJobs = p.Jobs[len(p.Jobs)-1].ID
			break
		}
		j, err := scanDownloadHistory(rows, prefix)
		if err != nil {
			return err
		}
		p.Jobs = append(p.Jobs, j)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for i, j := range p.Jobs {
		if j.FailureID == "" {
			continue
		}
		var used bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM mutation_journal WHERE request_id=?)", retryMarker(j.FailureID)).Scan(&used); err != nil {
			return err
		}
		if used {
			p.Jobs[i].FailureID = ""
			p.Jobs[i].Reason = "retried"
		}
	}
	return nil
}

func (p *DownloadPlan) runHistory(ctx context.Context, tx *sql.Tx, cursor string) error {
	before, err := downloadBefore(ctx, tx, p.SourceID, cursor, true)
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,job_id,status,attempt,started_at,COALESCE(finished_at,'') FROM acquisition_runs
 WHERE provider='narou' AND source_id=? AND (?=0 OR rowid<?) ORDER BY rowid DESC LIMIT ?`, p.SourceID, before, before, downloadHistoryPage+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	p.Runs = []DownloadAttempt{}
	for rows.Next() {
		if len(p.Runs) == downloadHistoryPage {
			p.NextRuns = p.Runs[len(p.Runs)-1].ID
			break
		}
		var r DownloadAttempt
		if err := rows.Scan(&r.ID, &r.JobID, &r.Status, &r.Attempt, &r.StartedAt, &r.FinishedAt); err != nil {
			return err
		}
		p.Runs = append(p.Runs, r)
	}
	return rows.Err()
}
