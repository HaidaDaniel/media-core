package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
)

// Older binaries could commit the content revision and crash before the job
// receipt. Only the exact current publication from that attempt is evidence.
// Never move a content pointer or start a download as part of recovery.
func (s *Store) recoverCommitted(ctx context.Context, tx *sql.Tx, run AcquisitionRun, now string) (bool, error) {
	var source, revision, request, started, provenance, missing, refresh, remove string
	err := tx.QueryRowContext(ctx, `SELECT s.id,s.current_revision,j.request_sha256,r.started_at,c.provenance_json,
 j.missing_chapters_json,j.refresh_chapters_json,j.remove_chapters_json
 FROM acquisition_runs r JOIN download_jobs j ON j.id=r.job_id AND j.attempts=r.attempt
 JOIN content_sources s ON s.provider=j.provider AND s.external_id=j.source_id
 JOIN content_revisions c ON c.source_id=s.id AND c.revision_id=s.current_revision
 WHERE r.id=? AND j.status='queued' AND c.published_at>=r.started_at AND r.provider=j.provider AND r.source_id=j.source_id`, run.ID).
		Scan(&source, &revision, &request, &started, &provenance, &missing, &refresh, &remove)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var prov Provenance
	if json.Unmarshal([]byte(provenance), &prov) != nil || prov.Publisher != "media-core-acquisition" || prov.Downloader != "narou-text-downloader" ||
		prov.RequestSHA256 != request || prov.FetchedAt < started || !validSHA(request) {
		return false, nil
	}
	// A matching receipt with missing or corrupt bytes needs operator review.
	// Quarantine just this job and let unrelated books make progress.
	view, ok := s.verifiedAcquisitionResult(ctx, tx, run, source, revision, missing, refresh, remove)
	if !ok {
		const reason = "interrupted publication needs integrity review"
		if _, err := tx.ExecContext(ctx, "UPDATE acquisition_runs SET status='interrupted',finished_at=?,error=? WHERE id=?", now, reason, run.ID); err != nil {
			return false, err
		}
		_, err = tx.ExecContext(ctx, "UPDATE download_jobs SET status='failed',lease_until=NULL,updated_at=?,last_error=? WHERE id=?", now, reason, run.JobID)
		return true, err
	}
	// Only acknowledge changes already visible when this attempt began.
	// A second edit after the download still requires a fresh request.
	for _, ch := range view.Chapters {
		if _, err := tx.ExecContext(ctx, `UPDATE acquisition_remote_chapters SET dirty=0,updated_at=?
 WHERE provider=? AND source_id=? AND number=? AND dirty=1 AND updated_at<=?`, now, run.Provider, run.SourceID, ch.Number, started); err != nil {
			return false, err
		}
	}
	raw, err := jsonMarshal(view)
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE acquisition_runs SET status='completed',finished_at=?,published_revision=? WHERE id=? AND status='running'`, now, revision, run.ID)
	if err != nil {
		return false, err
	}
	return true, recordAcquisitionResult(ctx, tx, run.JobID, raw, SHA256([]byte(raw)), revision, now)
}

func (s *Store) verifiedAcquisitionResult(ctx context.Context, tx *sql.Tx, run AcquisitionRun, source, revision, missing, refresh, remove string) (DownloadJobResultView, bool) {
	result := DownloadJobResultView{Status: "completed", Chapters: []DownloadJobChapter{}}
	dir, err := s.layout.sourceDir(run.Provider, run.SourceID)
	if err != nil || !validSHA(revision) {
		return result, false
	}
	inv, err := s.readVerifiedInventory(filepath.Join(dir, "revisions", revision), revision)
	if err != nil || inv.Source != (SourceIdentity{Provider: run.Provider, ID: run.SourceID}) {
		return result, false
	}
	var add, update, del []int
	if json.Unmarshal([]byte(missing), &add) != nil || json.Unmarshal([]byte(refresh), &update) != nil || json.Unmarshal([]byte(remove), &del) != nil {
		return result, false
	}
	need, removed := map[int]bool{}, map[int]bool{}
	for _, n := range append(add, update...) {
		need[n] = true
	}
	for _, n := range del {
		removed[n] = true
	}
	for _, c := range inv.Chapters {
		if removed[c.Number] {
			return result, false
		}
		if !need[c.Number] {
			continue
		}
		var hash string
		err := tx.QueryRowContext(ctx, "SELECT source_sha256 FROM content_chapters WHERE source_id=? AND revision_id=? AND number=?", source, revision, c.Number).Scan(&hash)
		if err != nil || hash != c.SourceSHA256 || c.Filename != CanonicalFileName(c.Number) {
			return result, false
		}
		path, err := s.layout.blobPath(hash)
		if err != nil {
			return result, false
		}
		data, err := s.secureReadFile(path)
		if err != nil || SHA256(data) != hash {
			return result, false
		}
		result.Chapters = append(result.Chapters, DownloadJobChapter{Number: c.Number, Filename: c.Filename, SourceSHA256: hash})
		delete(need, c.Number)
	}
	return result, len(need) == 0
}
