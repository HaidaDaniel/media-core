package library

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// SupersededJob is a terminal disposition, not an exhausted download. A
// later observation may legitimately need the same numbers again.
const SupersededJob = "request superseded by current inventory"

// Browser gap and retry requests reconcile with current bytes at claim.
// Only an explicit refresh still asks for clean chapters. Preserve the
// original behavior of manual and baseline requests from legacy clients.
const explicitRefresh = `(j.trigger IN ('manual','baseline') AND
 COALESCE(j.refresh_token,'') NOT GLOB 'browser-v1/*/reconcile/*')`

// An event alone cannot qualify a number or undo a removal in the
// last complete inventory. Both the browser and its later dispatch
// use this same set, even if the live remote row has since changed.
const confirmedDownloadInventory = `WITH confirmed AS (
 SELECT h.source_id,h.number,h.position,h.change FROM watch_inventory_changes h
 WHERE h.producer='release-watcher' AND h.watch_id=? AND h.source_id=? AND h.generation IS NOT NULL
 AND h.seq=(SELECT MAX(seq) FROM watch_inventory_changes WHERE producer=h.producer AND watch_id=h.watch_id AND number=h.number AND generation IS NOT NULL)
 ), pending(id,explicit,browser,missing,refresh,removals) AS (`

// Shared by the download preview and the scheduler. A pending job
// covers only the work it would still do under the current revision.
// One obsolete member retires its entire job at the next claim.
const acquisitionRemainders = `, wanted(id,explicit,browser,n,op) AS (
 SELECT p.id,p.explicit,p.browser,value,'missing' FROM pending p,json_each(p.missing)
 UNION ALL SELECT p.id,p.explicit,p.browser,value,'refresh' FROM pending p,json_each(p.refresh)
 UNION ALL SELECT p.id,p.explicit,p.browser,value,'remove' FROM pending p,json_each(p.removals)
 ), remainder AS (
 SELECT w.id,w.n,CASE
  WHEN w.browser AND (r.number IS NULL OR NOT EXISTS(
    SELECT 1 FROM confirmed h WHERE h.number=w.n AND h.change<>'removed')) THEN 'obsolete'
  WHEN w.op='remove' AND r.number IS NOT NULL AND r.removed_at IS NULL THEN 'obsolete'
  WHEN w.op='remove' THEN CASE WHEN c.number IS NOT NULL THEN 'remove' END
  WHEN r.removed_at IS NOT NULL THEN 'obsolete'
  WHEN c.number IS NULL THEN w.op
  WHEN w.op='refresh' AND (w.explicit OR r.number IS NULL OR r.dirty) THEN 'refresh'
 END AS action
 FROM wanted w LEFT JOIN content_chapters c ON c.source_id=? AND c.revision_id=? AND c.number=w.n
 LEFT JOIN acquisition_remote_chapters r ON r.provider=? AND r.source_id=? AND r.number=w.n
 )`

// Recheck under the claim lock. Keep the original request and its hash
// intact, and send only the outstanding subset to the typed downloader.
// Reading a snapshot before the lease would allow two overlapping jobs to
// fetch the same chapters even though their attempts never ran concurrently.
func (s *Store) scheduledRemainder(ctx context.Context, tx *sql.Tx, binding dispatchBinding, j *DownloadJob, expected *string) (bool, error) {
	source := binding.source
	var revision, missing, refresh, remove string
	var explicit bool
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(s.current_revision,''),j.missing_chapters_json,j.refresh_chapters_json,j.remove_chapters_json,`+explicitRefresh+`
 FROM download_jobs j JOIN content_sources s ON s.id=? WHERE j.id=? AND j.trigger=? AND j.status='queued' AND j.attempts=? AND j.request_sha256=?`,
		source, j.ID, j.Trigger, j.Attempts, j.RequestSHA256).Scan(&revision, &missing, &refresh, &remove, &explicit)
	if errors.Is(err, sql.ErrNoRows) || err == nil && expected != nil && *expected != revision {
		return false, ErrRunStale
	}
	if err != nil {
		return false, err
	}

	// Re-read membership at the current pointer. An explicit refresh remains
	// intentional even when the remote dirty flag has already been cleared.
	rows, err := tx.QueryContext(ctx, confirmedDownloadInventory+` VALUES (?,?,?,?,?,?))`+acquisitionRemainders+` SELECT n,action FROM remainder WHERE action IS NOT NULL ORDER BY n`,
		binding.watch, source, j.ID, explicit, strings.HasPrefix(j.RefreshToken, browserGrantPrefix), missing, refresh, remove, source, revision, j.Provider, j.SourceID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	j.MissingChapters, j.RefreshChapters, j.RemoveChapters = nil, nil, nil
	obsolete := false
	for rows.Next() {
		var n int
		var op string
		if err := rows.Scan(&n, &op); err != nil {
			return false, err
		}
		switch op {
		case "obsolete":
			obsolete = true
		case "remove":
			j.RemoveChapters = append(j.RemoveChapters, n)
		case "refresh":
			j.RefreshChapters = append(j.RefreshChapters, n)
		case "missing":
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
