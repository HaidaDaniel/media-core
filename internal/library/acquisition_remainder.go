package library

import (
	"context"
	"database/sql"
	"errors"
)

// SupersededJob is a terminal disposition, not an exhausted download. A
// later observation may legitimately need the same numbers again.
const SupersededJob = "request superseded by current inventory"

// Recheck under the claim lock. Keep the original request and its hash
// intact, and send only the outstanding subset to the typed downloader.
// Reading a snapshot before the lease would allow two overlapping jobs to
// fetch the same chapters even though their attempts never ran concurrently.
func (s *Store) scheduledRemainder(ctx context.Context, tx *sql.Tx, source string, j *DownloadJob, expected *string) (bool, error) {
	var revision, missing, refresh, remove string
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(s.current_revision,''),j.missing_chapters_json,j.refresh_chapters_json,j.remove_chapters_json
 FROM download_jobs j JOIN content_sources s ON s.id=? WHERE j.id=? AND j.trigger=? AND j.status='queued' AND j.attempts=? AND j.request_sha256=?`,
		source, j.ID, j.Trigger, j.Attempts, j.RequestSHA256).Scan(&revision, &missing, &refresh, &remove)
	if errors.Is(err, sql.ErrNoRows) || err == nil && expected != nil && *expected != revision {
		return false, ErrRunStale
	}
	if err != nil {
		return false, err
	}

	// Re-read membership at the current pointer. An explicit refresh remains
	// intentional even when the remote dirty flag has already been cleared.
	rows, err := tx.QueryContext(ctx, `WITH wanted(n,op) AS (
 SELECT value,'missing' FROM json_each(?) UNION ALL SELECT value,'refresh' FROM json_each(?)
 UNION ALL SELECT value,'remove' FROM json_each(?))
 SELECT w.n,w.op,c.number IS NOT NULL,r.number IS NOT NULL,r.removed_at IS NOT NULL,COALESCE(r.dirty,0)
 FROM wanted w LEFT JOIN content_chapters c ON c.source_id=? AND c.revision_id=? AND c.number=w.n
 LEFT JOIN acquisition_remote_chapters r ON r.provider=? AND r.source_id=? AND r.number=w.n ORDER BY w.n`,
		missing, refresh, remove, source, revision, j.Provider, j.SourceID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	j.MissingChapters, j.RefreshChapters, j.RemoveChapters = nil, nil, nil
	explicit := j.Trigger == "baseline" || j.Trigger == "manual"
	obsolete := false
	for rows.Next() {
		var n int
		var op string
		var present, known, removed, dirty bool
		if err := rows.Scan(&n, &op, &present, &known, &removed, &dirty); err != nil {
			return false, err
		}
		switch {
		case op == "remove":
			if known && !removed {
				obsolete = true
			} else if present {
				j.RemoveChapters = append(j.RemoveChapters, n)
			}
		case removed:
			obsolete = true
		case op == "refresh":
			if explicit || !present || !known || dirty {
				j.RefreshChapters = append(j.RefreshChapters, n)
			}
		case !present:
			j.MissingChapters = append(j.MissingChapters, n)
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if !obsolete && len(j.MissingChapters)+len(j.RefreshChapters)+len(j.RemoveChapters) > 0 {
		return true, nil
	}

	// No attempt or synthetic publisher. A compatible outcome can only be
	// acknowledged after verifying the immutable revision already on disk.
	reason := SupersededJob
	if !obsolete && revision != "" {
		identity := AcquisitionRun{Provider: j.Provider, SourceID: j.SourceID}
		view, ok := s.verifiedAcquisitionResult(ctx, tx, identity, source, revision, missing, refresh, remove)
		if ok {
			raw, err := jsonMarshal(view)
			if err != nil {
				return false, err
			}
			return false, recordAcquisitionResult(ctx, tx, j.ID, raw, SHA256([]byte(raw)), revision, nowUTC())
		}
		reason = "current publication needs integrity review"
	}
	_, err = tx.ExecContext(ctx, `UPDATE download_jobs SET status='failed',last_error=?,updated_at=? WHERE id=? AND status='queued'`, reason, nowUTC(), j.ID)
	return false, err
}
