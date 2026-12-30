package library

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// DownloadJob is one typed acquisition request. It carries only a provider,
// a canonical source identity and positive chapter numbers; it has no command,
// argv or filesystem path.
type DownloadJob struct {
	ID                string                 `json:"id"`
	Provider          string                 `json:"provider"`
	SourceID          string                 `json:"source_id"`
	MissingChapters   []int                  `json:"missing_chapters"`
	RefreshChapters   []int                  `json:"refresh_chapters"`
	RemoveChapters    []int                  `json:"remove_chapters"`
	Status            string                 `json:"status"`
	RequestSHA256     string                 `json:"request_sha256"`
	ResultSHA256      string                 `json:"result_sha256,omitempty"`
	Result            *DownloadJobResultView `json:"result,omitempty"`
	Error             string                 `json:"error,omitempty"`
	RequestedBy       string                 `json:"requested_by"`
	Trigger           string                 `json:"trigger"`
	RefreshToken      string                 `json:"refresh_token,omitempty"`
	Attempts          int                    `json:"attempts"`
	MaxAttempts       int                    `json:"max_attempts"`
	LeaseUntil        string                 `json:"lease_until,omitempty"`
	LastError         string                 `json:"last_error,omitempty"`
	PublishedRevision string                 `json:"published_revision,omitempty"`
	ActiveRun         *AcquisitionRun        `json:"active_run,omitempty"`
	CreatedAt         string                 `json:"created_at"`
	UpdatedAt         string                 `json:"updated_at"`
	CompletedAt       string                 `json:"completed_at,omitempty"`
}

// DownloadJobResultView is the validated completion manifest. It records
// chapter numbers, canonical filenames and content hashes; chapter text never
// enters SQLite.
type DownloadJobResultView struct {
	Status   string               `json:"status"`
	Chapters []DownloadJobChapter `json:"chapters"`
	Error    string               `json:"error,omitempty"`
}

// DownloadJobChapter is one validated chapter manifest entry.
type DownloadJobChapter struct {
	Number       int    `json:"number"`
	Filename     string `json:"filename"`
	SourceSHA256 string `json:"source_sha256"`
}

// DownloadChapterInput is one chapter supplied by the downloader. Text is
// validated and hashed, then discarded; only the hash is stored.
type DownloadChapterInput struct {
	Number       int
	Filename     string
	Text         []byte
	SourceSHA256 string
}

// DownloadJobResultInput is one result submission.
type DownloadJobResultInput struct {
	Status   string
	Error    string
	Chapters []DownloadChapterInput
}

// DownloadJobInput is one typed acquisition request. RefreshChapters are
// fetched even when present because the producer reported a change;
// RemoveChapters are omitted from the next publication.
type DownloadJobInput struct {
	Provider        string
	SourceID        string
	MissingChapters []int
	RefreshChapters []int
	RemoveChapters  []int
	RequestedBy     string
	Trigger         string
	RefreshToken    string
	MaxAttempts     int
}

// CreateDownloadJob creates an idempotent missing-only job for a bound
// source. It is the backward-compatible shape of CreateAcquisitionJob.
func (s *Store) CreateDownloadJob(ctx context.Context, provider, sourceID string, missing []int, requestedBy string) (DownloadJob, error) {
	return s.CreateAcquisitionJob(ctx, DownloadJobInput{
		Provider: provider, SourceID: sourceID, MissingChapters: missing, RequestedBy: requestedBy, Trigger: "manual",
	})
}

// CreateAcquisitionJob creates an idempotent typed acquisition job for a
// bound source. An identical canonical request returns the existing job.
func (s *Store) CreateAcquisitionJob(ctx context.Context, in DownloadJobInput) (DownloadJob, error) {
	return s.createAcquisitionJob(ctx, in, true)
}

// PlanAcquisitionJob records a producer observation without requesting a
// retry. Legacy clients can still explicitly recreate a staged event job.
func (s *Store) PlanAcquisitionJob(ctx context.Context, in DownloadJobInput) (DownloadJob, error) {
	if in.Trigger != "event" && in.Trigger != "inventory" {
		return DownloadJob{}, ErrInvalidInput
	}
	return s.createAcquisitionJob(ctx, in, false)
}

func (s *Store) createAcquisitionJob(ctx context.Context, in DownloadJobInput, retry bool) (DownloadJob, error) {
	if !validSourceID(in.Provider) || !validSourceID(in.SourceID) {
		return DownloadJob{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, in.Provider, in.SourceID)
	}
	if _, err := s.Source(ctx, in.Provider, in.SourceID); err != nil {
		return DownloadJob{}, err
	}
	missing, err := normalizeChapterNumbersAllowEmpty(in.MissingChapters)
	if err != nil {
		return DownloadJob{}, err
	}
	refresh, err := normalizeChapterNumbersAllowEmpty(in.RefreshChapters)
	if err != nil {
		return DownloadJob{}, err
	}
	remove, err := normalizeChapterNumbersAllowEmpty(in.RemoveChapters)
	if err != nil {
		return DownloadJob{}, err
	}
	if len(missing)+len(refresh)+len(remove) == 0 {
		return DownloadJob{}, fmt.Errorf("%w: at least one missing, refreshed or removed chapter is required", ErrInvalidInput)
	}
	requestHash, err := downloadRequestHashDetail(in.Provider, in.SourceID, missing, refresh, remove, in.RefreshToken)
	if err != nil {
		return DownloadJob{}, err
	}
	trigger := strings.TrimSpace(in.Trigger)
	if trigger == "" {
		trigger = "manual"
	}
	if existing, err := s.downloadJobByRequest(ctx, requestHash); err != nil {
		return DownloadJob{}, err
	} else if existing != nil {
		return s.reuseAcquisition(ctx, *existing, trigger, in.RequestedBy, retry)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DownloadJob{}, err
	}
	defer tx.Rollback()
	id, err := insertDownload(ctx, tx, in, trigger, requestHash, missing, refresh, remove)
	if err != nil {
		tx.Rollback()
		// A concurrent identical create won the unique request hash.
		if existing, lookupErr := s.downloadJobByRequest(ctx, requestHash); lookupErr == nil && existing != nil {
			return s.reuseAcquisition(ctx, *existing, trigger, in.RequestedBy, retry)
		}
		return DownloadJob{}, fmt.Errorf("library: create download job: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return DownloadJob{}, err
	}
	return s.GetDownloadJob(ctx, id)
}

// insertDownload shares its caller's transaction. Its
// caller validates identity and supplies sorted, unique chapter sets.
func insertDownload(ctx context.Context, q *sql.Tx, in DownloadJobInput, trigger, requestHash string, missing, refresh, remove []int) (string, error) {
	id, err := domain.NewUUID()
	if err != nil {
		return "", err
	}
	missingRaw, err := json.Marshal(missing)
	if err != nil {
		return "", err
	}
	refreshRaw, err := json.Marshal(refresh)
	if err != nil {
		return "", err
	}
	removeRaw, err := json.Marshal(remove)
	if err != nil {
		return "", err
	}
	maxAttempts := in.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	now := nowUTC()
	_, err = q.ExecContext(ctx, `INSERT INTO download_jobs
		(id, provider, source_id, missing_chapters_json, status, request_sha256, requested_by,
		 trigger, max_attempts, remove_chapters_json, refresh_chapters_json, refresh_token, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'queued', ?, NULLIF(?, ''), ?, ?, ?, ?, NULLIF(?, ''), ?, ?)`,
		id, in.Provider, in.SourceID, string(missingRaw), requestHash, in.RequestedBy, trigger, maxAttempts, string(removeRaw), string(refreshRaw), in.RefreshToken, now, now)
	if err != nil {
		return "", err
	}
	return id, logJob(ctx, q, id, "", "queued")
}

// A canonical request is independent of its initiator. Explicit consent
// promotes an already waiting projection. Replaying a notification cannot
// demote that consent or reopen an exhausted request.
func (s *Store) reuseAcquisition(ctx context.Context, existing DownloadJob, trigger, actor string, retry bool) (DownloadJob, error) {
	explicit := trigger == "manual" || trigger == "baseline"
	if !retry || existing.Status == "completed" || !explicit && trigger != existing.Trigger {
		return existing, nil
	}
	if existing.Status == "failed" {
		return s.resetDownloadJob(ctx, existing.ID, trigger, actor)
	}
	if explicit && (existing.Trigger == "event" || existing.Trigger == "inventory") {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return DownloadJob{}, err
		}
		defer tx.Rollback()
		res, err := tx.ExecContext(ctx, `UPDATE download_jobs SET trigger=?,requested_by=NULLIF(?,''),updated_at=?
 WHERE id=? AND status='queued' AND trigger IN ('event','inventory')`, trigger, actor, nowUTC(), existing.ID)
		if err != nil {
			return DownloadJob{}, err
		}
		if n, err := res.RowsAffected(); err != nil {
			return DownloadJob{}, err
		} else if n > 0 {
			if err := logJob(ctx, tx, existing.ID, "", "promoted"); err != nil {
				return DownloadJob{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return DownloadJob{}, err
		}
		return s.GetDownloadJob(ctx, existing.ID)
	}
	return existing, nil
}

// GetDownloadJob returns one job with its validated result when completed.
func (s *Store) GetDownloadJob(ctx context.Context, id string) (DownloadJob, error) {
	if !validSourceID(id) {
		return DownloadJob{}, fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, id)
	}
	var job DownloadJob
	var missing, refresh, remove, result, errText, completed, lease, lastError, published sql.NullString
	var resultHash sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id, provider, source_id, missing_chapters_json, status,
		request_sha256, result_sha256, result_json, error, COALESCE(requested_by,''), created_at, updated_at, completed_at,
		COALESCE(refresh_chapters_json, '[]'), COALESCE(remove_chapters_json, '[]'), attempts, max_attempts,
		COALESCE(lease_until, ''), COALESCE(last_error, ''), COALESCE(trigger, 'manual'), COALESCE(published_revision, ''), COALESCE(refresh_token, '')
		FROM download_jobs WHERE id = ?`, id).Scan(
		&job.ID, &job.Provider, &job.SourceID, &missing, &job.Status,
		&job.RequestSHA256, &resultHash, &result, &errText, &job.RequestedBy, &job.CreatedAt, &job.UpdatedAt, &completed,
		&refresh, &remove, &job.Attempts, &job.MaxAttempts, &lease, &lastError, &job.Trigger, &published, &job.RefreshToken)
	if errors.Is(err, sql.ErrNoRows) {
		return DownloadJob{}, ErrDownloadJobNotFound
	}
	if err != nil {
		return DownloadJob{}, err
	}
	if err := json.Unmarshal([]byte(missing.String), &job.MissingChapters); err != nil {
		return DownloadJob{}, fmt.Errorf("library: corrupt download job chapters: %w", err)
	}
	if job.MissingChapters == nil {
		job.MissingChapters = []int{}
	}
	if err := json.Unmarshal([]byte(refresh.String), &job.RefreshChapters); err != nil {
		return DownloadJob{}, fmt.Errorf("library: corrupt refresh chapters: %w", err)
	}
	if err := json.Unmarshal([]byte(remove.String), &job.RemoveChapters); err != nil {
		return DownloadJob{}, fmt.Errorf("library: corrupt remove chapters: %w", err)
	}
	if job.RefreshChapters == nil {
		job.RefreshChapters = []int{}
	}
	if job.RemoveChapters == nil {
		job.RemoveChapters = []int{}
	}
	job.LeaseUntil = lease.String
	job.LastError = lastError.String
	job.PublishedRevision = published.String
	if job.MaxAttempts <= 0 {
		job.MaxAttempts = 3
	}
	if job.Trigger == "" {
		job.Trigger = "manual"
	}
	job.ResultSHA256 = resultHash.String
	if errText.Valid {
		job.Error = errText.String
	}
	if completed.Valid {
		job.CompletedAt = completed.String
	}
	if result.Valid && result.String != "" {
		var view DownloadJobResultView
		if err := json.Unmarshal([]byte(result.String), &view); err != nil {
			return DownloadJob{}, fmt.Errorf("library: corrupt download job result: %w", err)
		}
		if view.Chapters == nil {
			view.Chapters = []DownloadJobChapter{}
		}
		job.Result = &view
	}
	runs, err := s.ListAcquisitionRuns(ctx, job.ID)
	if err == nil {
		for i := range runs {
			if runs[i].Status == "running" {
				job.ActiveRun = &runs[i]
				break
			}
		}
	}
	return job, nil
}

func (s *Store) downloadJobByRequest(ctx context.Context, requestHash string) (*DownloadJob, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM download_jobs WHERE request_sha256 = ?`, requestHash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	job, err := s.GetDownloadJob(ctx, id)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// SubmitDownloadJobResult validates and stores one completion or failure
// result. A repeated identical result is idempotent; a different result for
// an already-finished job is a conflict.
func (s *Store) SubmitDownloadJobResult(ctx context.Context, id string, in DownloadJobResultInput) (DownloadJob, error) {
	job, err := s.GetDownloadJob(ctx, id)
	if err != nil {
		return DownloadJob{}, err
	}
	// Browser jobs require a leased acquisition and an immutable
	// publication. Inline results can only replay a completed receipt.
	if strings.HasPrefix(job.RefreshToken, browserGrantPrefix) && job.Status != "completed" {
		return DownloadJob{}, ErrDownloadJobConflict
	}
	view, resultHash, err := validateDownloadResult(job, in)
	if err != nil {
		return DownloadJob{}, err
	}
	if job.Status != "queued" {
		if job.ResultSHA256 == resultHash {
			return job, nil
		}
		return DownloadJob{}, fmt.Errorf("%w: job already finished with a different result", ErrDownloadJobConflict)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		return DownloadJob{}, err
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DownloadJob{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE download_jobs
		SET status = ?, result_sha256 = ?, result_json = ?, error = NULLIF(?, ''), updated_at = ?, completed_at = ?
		WHERE id = ? AND status = 'queued' AND attempts=? AND lease_until IS NULL
		AND NOT EXISTS (SELECT 1 FROM acquisition_runs WHERE job_id=download_jobs.id AND status='running')`,
		view.Status, resultHash, string(raw), view.Error, now, now, id, job.Attempts)
	if err != nil {
		return DownloadJob{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return DownloadJob{}, err
	}
	if affected == 0 {
		var stored string
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(result_sha256, '') FROM download_jobs WHERE id = ?`, id).Scan(&stored); err != nil {
			return DownloadJob{}, err
		}
		if stored == resultHash {
			if err := tx.Commit(); err != nil {
				return DownloadJob{}, err
			}
			return s.GetDownloadJob(ctx, id)
		}
		return DownloadJob{}, fmt.Errorf("%w: job already finished with a different result", ErrDownloadJobConflict)
	}
	if err := logJob(ctx, tx, id, "", "reported"); err != nil {
		return DownloadJob{}, err
	}
	if err := tx.Commit(); err != nil {
		return DownloadJob{}, err
	}
	return s.GetDownloadJob(ctx, id)
}

func validateDownloadResult(job DownloadJob, in DownloadJobResultInput) (DownloadJobResultView, string, error) {
	status := strings.TrimSpace(in.Status)
	if status != "completed" && status != "failed" {
		return DownloadJobResultView{}, "", fmt.Errorf("%w: result status must be completed or failed", ErrDownloadJobConflict)
	}
	view := DownloadJobResultView{Status: status, Chapters: []DownloadJobChapter{}}
	if status == "failed" {
		if strings.TrimSpace(in.Error) == "" {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: a failed result requires an error", ErrDownloadJobConflict)
		}
		if len(in.Chapters) != 0 {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: a failed result cannot carry chapters", ErrDownloadJobConflict)
		}
		view.Error = strings.TrimSpace(in.Error)
		raw, err := json.Marshal(view)
		if err != nil {
			return DownloadJobResultView{}, "", err
		}
		return view, SHA256(raw), nil
	}
	wanted := map[int]bool{}
	for _, number := range job.MissingChapters {
		wanted[number] = true
	}
	if strings.HasPrefix(job.RefreshToken, browserGrantPrefix) {
		for _, n := range job.RefreshChapters {
			wanted[n] = true
		}
	}
	seen := map[int]bool{}
	for _, chapter := range in.Chapters {
		if chapter.Number < 1 || !wanted[chapter.Number] {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: chapter %d was not requested", ErrDownloadJobConflict, chapter.Number)
		}
		if seen[chapter.Number] {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: duplicate chapter %d", ErrDownloadJobConflict, chapter.Number)
		}
		seen[chapter.Number] = true
		if len(chapter.Text) == 0 {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: chapter %d is empty", ErrDownloadJobConflict, chapter.Number)
		}
		hash := SHA256(chapter.Text)
		if chapter.SourceSHA256 != "" && chapter.SourceSHA256 != hash {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: chapter %d hash mismatch", ErrDownloadJobConflict, chapter.Number)
		}
		filename := chapter.Filename
		if filename == "" {
			filename = CanonicalFileName(chapter.Number)
		}
		if filename != CanonicalFileName(chapter.Number) {
			return DownloadJobResultView{}, "", fmt.Errorf("%w: chapter %d filename must be canonical", ErrDownloadJobConflict, chapter.Number)
		}
		view.Chapters = append(view.Chapters, DownloadJobChapter{Number: chapter.Number, Filename: filename, SourceSHA256: hash})
	}
	if len(seen) != len(wanted) {
		return DownloadJobResultView{}, "", fmt.Errorf("%w: result is missing requested chapters", ErrDownloadJobConflict)
	}
	sort.Slice(view.Chapters, func(i, j int) bool { return view.Chapters[i].Number < view.Chapters[j].Number })
	raw, err := json.Marshal(view)
	if err != nil {
		return DownloadJobResultView{}, "", err
	}
	return view, SHA256(raw), nil
}

func normalizeChapterNumbers(numbers []int) ([]int, error) {
	if len(numbers) == 0 {
		return nil, fmt.Errorf("%w: at least one missing chapter is required", ErrDownloadJobConflict)
	}
	return normalizeChapterNumbersAllowEmpty(numbers)
}

func normalizeChapterNumbersAllowEmpty(numbers []int) ([]int, error) {
	seen := map[int]bool{}
	out := make([]int, 0, len(numbers))
	for _, number := range numbers {
		if number < 1 {
			return nil, fmt.Errorf("%w: chapter numbers must be positive", ErrDownloadJobConflict)
		}
		if seen[number] {
			continue
		}
		seen[number] = true
		out = append(out, number)
	}
	sort.Ints(out)
	return out, nil
}

func downloadRequestHash(provider, sourceID string, numbers []int) (string, error) {
	return downloadRequestHashDetail(provider, sourceID, numbers, nil, nil, "")
}

func downloadRequestHashDetail(provider, sourceID string, missing, refresh, remove []int, refreshToken string) (string, error) {
	payload := map[string]any{
		"provider":         provider,
		"source_id":        sourceID,
		"missing_chapters": missing,
	}
	if len(refresh) > 0 {
		payload["refresh_chapters"] = refresh
	}
	if len(remove) > 0 {
		payload["remove_chapters"] = remove
	}
	if strings.TrimSpace(refreshToken) != "" {
		payload["refresh_token"] = strings.TrimSpace(refreshToken)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// ListDownloadJobs lists jobs in one status, oldest first, bounded by limit.
func (s *Store) ListDownloadJobs(ctx context.Context, status string, limit int) ([]DownloadJob, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	query := `SELECT id FROM download_jobs`
	args := []any{}
	if status != "" {
		query += ` WHERE status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY created_at, id LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]DownloadJob, 0, len(ids))
	for _, id := range ids {
		job, err := s.GetDownloadJob(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, nil
}

// ResetDownloadJob reopens a failed job for a fresh acquisition attempt. It
// clears the attempt/result/publication fields and any bounded upload staging
// so the caller can re-stage current chapters.
func (s *Store) ResetDownloadJob(ctx context.Context, id string) (DownloadJob, error) {
	return s.resetDownloadJob(ctx, id, "", "")
}

func (s *Store) resetDownloadJob(ctx context.Context, id, trigger, actor string) (DownloadJob, error) {
	if !validSourceID(id) {
		return DownloadJob{}, fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, id)
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DownloadJob{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE download_jobs SET status = 'queued', attempts = 0,
		lease_until = NULL, last_error = NULL, result_sha256 = NULL, result_json = NULL,
		published_revision = NULL, completed_at = NULL, error = NULL, updated_at = ?,
		trigger = COALESCE(NULLIF(?,''),trigger), requested_by = COALESCE(NULLIF(?,''),requested_by)
		WHERE id = ? AND status = 'failed' AND COALESCE(refresh_token,'') NOT GLOB 'browser-v1/*'`, now, trigger, actor, id)
	if err != nil {
		return DownloadJob{}, fmt.Errorf("library: reset download job: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return DownloadJob{}, err
	} else if n == 0 {
		tx.Rollback()
		job, err := s.GetDownloadJob(ctx, id)
		if err != nil {
			return DownloadJob{}, err
		}
		if job.Status != "queued" {
			return DownloadJob{}, fmt.Errorf("%w: job is %s", ErrDownloadJobConflict, job.Status)
		}
		return job, nil
	}
	if err := logJob(ctx, tx, id, "", "reset"); err != nil {
		return DownloadJob{}, err
	}
	if err := tx.Commit(); err != nil {
		return DownloadJob{}, err
	}
	_ = s.ClearJobStaging(id)
	return s.GetDownloadJob(ctx, id)
}

// FailStagedAttempt invalidates a stale upload only if the same failure is
// still the latest attempt. Never overwrite a replacement lease or receipt.
func (s *Store) FailStagedAttempt(ctx context.Context, run AcquisitionRun, reason string) error {
	if !validSourceID(run.JobID) || !validSourceID(run.ID) {
		return fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, run.JobID)
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE download_jobs SET status = 'failed', attempts = max_attempts,
		lease_until = NULL, last_error = ?, updated_at = ?
		WHERE id = ? AND attempts = ? AND lease_until IS NULL AND status IN ('queued','failed')
		AND (status='queued' OR COALESCE(refresh_token,'') NOT GLOB 'browser-v1/*')
        AND (SELECT id FROM acquisition_runs WHERE job_id=download_jobs.id ORDER BY rowid DESC LIMIT 1)=?
		AND EXISTS(SELECT 1 FROM acquisition_runs WHERE id=? AND status='failed')`, reason, now, run.JobID, run.Attempt, run.ID, run.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrRunStale
	}
	if err := logJob(ctx, tx, run.JobID, run.ID, "staging_failed"); err != nil {
		return err
	}
	return tx.Commit()
}
