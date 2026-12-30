package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Acquisition policy modes. Manual leaves reconciled jobs queued for an
// explicit request; automatic executes them through the acquisition engine.
const (
	PolicyManual    = "manual"
	PolicyAutomatic = "automatic"
)

// AcquisitionPolicy is one explicit per-source acquisition choice.
type AcquisitionPolicy struct {
	Provider  string `json:"provider"`
	SourceID  string `json:"source_id"`
	Mode      string `json:"mode"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// RemoteChapter is one producer-observed chapter identity. RemovedAt marks an
// authoritative removal; the row is retained as history, never rewritten.
type RemoteChapter struct {
	Provider   string `json:"provider"`
	SourceID   string `json:"source_id"`
	Number     int    `json:"number"`
	ReleaseID  string `json:"release_id,omitempty"`
	Title      string `json:"title,omitempty"`
	URL        string `json:"url,omitempty"`
	Dirty      bool   `json:"dirty"`
	RemovedAt  string `json:"removed_at,omitempty"`
	ObservedAt string `json:"observed_at"`
	UpdatedAt  string `json:"updated_at"`
}

// RemoteChapterUpdate is one idempotent inventory update from a producer
// event. Removed upserts a tombstone; otherwise an existing tombstone is
// cleared because the chapter is current again.
type RemoteChapterUpdate struct {
	Number     int
	ReleaseID  string
	Title      string
	URL        string
	Dirty      bool
	Removed    bool
	ObservedAt string
}

// AcquisitionRun is one exclusive execution attempt for a source job.
type AcquisitionRun struct {
	guard             *dispatchGuard
	ID                string `json:"id"`
	JobID             string `json:"job_id"`
	Provider          string `json:"provider"`
	SourceID          string `json:"source_id"`
	Status            string `json:"status"`
	Attempt           int    `json:"attempt"`
	LeaseUntil        string `json:"lease_until"`
	StartedAt         string `json:"started_at"`
	FinishedAt        string `json:"finished_at,omitempty"`
	Error             string `json:"error,omitempty"`
	ManifestJSON      string `json:"manifest_json,omitempty"`
	DiagnosticsJSON   string `json:"diagnostics_json,omitempty"`
	PublishedRevision string `json:"published_revision,omitempty"`
}

// SetAcquisitionPolicy stores one explicit per-source policy. The source must
// already be bound; no source identity is inferred here.
func (s *Store) SetAcquisitionPolicy(ctx context.Context, provider, sourceID, mode string, enabled bool) (AcquisitionPolicy, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return AcquisitionPolicy{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	if mode != PolicyManual && mode != PolicyAutomatic {
		return AcquisitionPolicy{}, fmt.Errorf("%w: policy mode must be manual or automatic", ErrInvalidInput)
	}
	if _, err := s.Source(ctx, provider, sourceID); err != nil {
		return AcquisitionPolicy{}, err
	}
	now := nowUTC()
	flag := 0
	if enabled {
		flag = 1
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AcquisitionPolicy{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO acquisition_policies
		(provider, source_id, mode, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (provider, source_id) DO UPDATE SET
			mode = excluded.mode, enabled = excluded.enabled, updated_at = excluded.updated_at WHERE mode<>excluded.mode OR enabled<>excluded.enabled`,
		provider, sourceID, mode, flag, now, now)
	if err != nil {
		return AcquisitionPolicy{}, fmt.Errorf("library: set acquisition policy: %w", err)
	}
	if err := logPolicy(ctx, tx, res, provider, sourceID); err != nil {
		return AcquisitionPolicy{}, err
	}
	if err := tx.Commit(); err != nil {
		return AcquisitionPolicy{}, err
	}
	return s.GetAcquisitionPolicy(ctx, provider, sourceID)
}

// GetAcquisitionPolicy returns the explicit policy or the default manual,
// enabled policy when none was recorded.
func (s *Store) GetAcquisitionPolicy(ctx context.Context, provider, sourceID string) (AcquisitionPolicy, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return AcquisitionPolicy{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	var policy AcquisitionPolicy
	var enabled int
	err := s.db.QueryRowContext(ctx, `SELECT provider, source_id, mode, enabled, created_at, updated_at
		FROM acquisition_policies WHERE provider = ? AND source_id = ?`, provider, sourceID).
		Scan(&policy.Provider, &policy.SourceID, &policy.Mode, &enabled, &policy.CreatedAt, &policy.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		if _, srcErr := s.Source(ctx, provider, sourceID); srcErr != nil {
			return AcquisitionPolicy{}, srcErr
		}
		return AcquisitionPolicy{Provider: provider, SourceID: sourceID, Mode: PolicyManual, Enabled: true}, nil
	}
	if err != nil {
		return AcquisitionPolicy{}, err
	}
	policy.Enabled = enabled == 1
	return policy, nil
}

// UpsertRemoteChapters applies one event's observed chapter set
// idempotently. Removed chapters keep a tombstone; an addition clears it. It
// returns the number of rows actually advanced by the event, so an older
// out-of-order observation is not reconciled into a duplicate job.
func (s *Store) UpsertRemoteChapters(ctx context.Context, provider, sourceID string, updates []RemoteChapterUpdate) (int, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return 0, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	changed, err := remoteChangeStamp(ctx, tx, provider, sourceID)
	if err != nil {
		return 0, err
	}
	now := nowUTC()
	applied := 0
	for _, u := range updates {
		if u.Number < 1 {
			return 0, fmt.Errorf("%w: chapter numbers must be positive", ErrInvalidInput)
		}
		removed := ""
		if u.Removed {
			removed = now
		}
		dirty := 0
		if u.Dirty && !u.Removed {
			dirty = 1
		}
		observed := strings.TrimSpace(u.ObservedAt)
		if observed == "" {
			observed = now
		}
		// Preserve an existing tombstone before another observation can
		// replace either its timestamp or metadata, even on a second removal.
		if err := rememberRemoteTransition(ctx, tx, provider, sourceID, u.Number, true); err != nil {
			return 0, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO acquisition_remote_chapters
			(provider, source_id, number, release_id, title, url, dirty, removed_at, observed_at, updated_at)
			VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''), ?, ?)
			ON CONFLICT (provider, source_id, number) DO UPDATE SET
				release_id = COALESCE(NULLIF(excluded.release_id, ''), acquisition_remote_chapters.release_id),
				title = COALESCE(NULLIF(excluded.title, ''), acquisition_remote_chapters.title),
				url = COALESCE(NULLIF(excluded.url, ''), acquisition_remote_chapters.url),
				-- A tombstone suspends work. It does not acknowledge an edit.
				dirty = MAX(excluded.dirty,acquisition_remote_chapters.dirty),
				removed_at = excluded.removed_at,
				observed_at = excluded.observed_at,
				updated_at = excluded.updated_at
			WHERE excluded.observed_at >= acquisition_remote_chapters.observed_at`,
			provider, sourceID, u.Number, u.ReleaseID, u.Title, u.URL, dirty, removed, observed, changed)
		if err != nil {
			return 0, fmt.Errorf("library: upsert remote chapter: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return 0, err
		} else {
			if n != 0 {
				if err := rememberRemoteTransition(ctx, tx, provider, sourceID, u.Number, u.Removed); err != nil {
					return 0, err
				}
			}
			applied += int(n)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return applied, nil
}

// ListRemoteChapters lists observed chapters in number order.
func (s *Store) ListRemoteChapters(ctx context.Context, provider, sourceID string, includeRemoved bool) ([]RemoteChapter, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return nil, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	query := `SELECT provider, source_id, number, COALESCE(release_id, ''), COALESCE(title, ''),
		COALESCE(url, ''), dirty, COALESCE(removed_at, ''), observed_at, updated_at
		FROM acquisition_remote_chapters WHERE provider = ? AND source_id = ?`
	if !includeRemoved {
		query += ` AND removed_at IS NULL`
	}
	query += ` ORDER BY number`
	rows, err := s.db.QueryContext(ctx, query, provider, sourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RemoteChapter{}
	for rows.Next() {
		var c RemoteChapter
		var dirty int
		if err := rows.Scan(&c.Provider, &c.SourceID, &c.Number, &c.ReleaseID, &c.Title,
			&c.URL, &dirty, &c.RemovedAt, &c.ObservedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Dirty = dirty == 1
		out = append(out, c)
	}
	return out, rows.Err()
}

// ClaimAcquisitionRun claims the exclusive source run for a queued job and
// returns it with the refreshed job. Expired leases are recovered first so a
// crashed process cannot block the source forever.
func (s *Store) ClaimAcquisitionRun(ctx context.Context, jobID string, lease time.Duration) (AcquisitionRun, DownloadJob, error) {
	if _, err := s.RecoverStaleRuns(ctx); err != nil {
		return AcquisitionRun{}, DownloadJob{}, err
	}
	return s.ClaimDispatch(ctx, jobID, lease, Dispatch{})
}

// FinishAcquisitionRun records one terminal run outcome and updates the job
// status. A failed attempt below the retry bound returns the job to queued.
func (s *Store) FinishAcquisitionRun(ctx context.Context, run AcquisitionRun, status, errText, manifestJSON, diagnosticsJSON, publishedRevision string, result *DownloadJobResultView, resultHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Browser completion belongs to the publication transaction in
	// CommitAcquisition. A standalone finish cannot attest to that write.
	if status == "completed" {
		var browser bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM download_jobs WHERE id=? AND refresh_token GLOB 'browser-v1/*')", run.JobID).Scan(&browser); err != nil {
			return err
		}
		if browser {
			return ErrDownloadJobConflict
		}
	}
	if err := finishAcquisition(ctx, tx, run, status, errText, manifestJSON, diagnosticsJSON, publishedRevision, result, resultHash); err != nil {
		return err
	}
	return tx.Commit()
}

func finishAcquisition(ctx context.Context, tx *sql.Tx, run AcquisitionRun, status, errText, manifestJSON, diagnosticsJSON, publishedRevision string, result *DownloadJobResultView, resultHash string) error {
	now := nowUTC()
	res, err := tx.ExecContext(ctx, `UPDATE acquisition_runs SET status = ?, finished_at = ?, error = NULLIF(?, ''),
		manifest_json = NULLIF(?, ''), diagnostics_json = NULLIF(?, ''), published_revision = NULLIF(?, '')
		WHERE id = ? AND status = 'running' AND job_id=? AND attempt=? AND (? <> 'completed' OR lease_until>?)`,
		status, now, errText, manifestJSON, diagnosticsJSON, publishedRevision, run.ID, run.JobID, run.Attempt, status, now)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrRunStale
	}
	switch status {
	case "completed":
		if result == nil {
			return fmt.Errorf("library: completed run has no result manifest")
		}
		raw, err := jsonMarshal(result)
		if err != nil {
			return err
		}
		if err := recordAcquisitionResult(ctx, tx, run.JobID, raw, resultHash, publishedRevision, now); err != nil {
			return err
		}
	case "failed", "interrupted":
		var attempts, maxAttempts int
		if err := tx.QueryRowContext(ctx, `SELECT attempts, max_attempts FROM download_jobs WHERE id = ?`, run.JobID).Scan(&attempts, &maxAttempts); err != nil {
			return err
		}
		nextStatus := "queued"
		if attempts >= maxAttempts {
			nextStatus = "failed"
		}
		jobRes, err := tx.ExecContext(ctx, `UPDATE download_jobs SET status = ?, lease_until = NULL, last_error = ?, updated_at = ?
			WHERE id = ? AND status = 'queued'`, nextStatus, errText, now, run.JobID)
		if err != nil {
			return err
		}
		if n, err := jobRes.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrRunStale
		}
	default:
		return fmt.Errorf("library: unknown acquisition run status %q", status)
	}
	return logJob(ctx, tx, run.JobID, run.ID, "finished")
}

func recordAcquisitionResult(ctx context.Context, tx *sql.Tx, jobID, raw, resultHash, publishedRevision, now string) error {
	jobRes, err := tx.ExecContext(ctx, `UPDATE download_jobs SET status = 'completed', result_sha256 = COALESCE(NULLIF(?, ''), result_sha256),
			result_json = ?, published_revision = NULLIF(?, ''), lease_until = NULL, last_error = NULL, updated_at = ?, completed_at = ?
			WHERE id = ? AND status = 'queued'`, resultHash, raw, publishedRevision, now, now, jobID)
	if err != nil {
		return err
	}
	if n, err := jobRes.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrRunStale
	}
	return nil
}

// RecoverStaleRuns first checks for an existing publication from the old
// two-transaction protocol. Requeue only interrupted work without a receipt.
func (s *Store) RecoverStaleRuns(ctx context.Context) (int, error) {
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id, job_id, attempt,provider,source_id FROM acquisition_runs
		WHERE status = 'running' AND lease_until <= ?`, now)
	if err != nil {
		return 0, err
	}
	var runs []AcquisitionRun
	for rows.Next() {
		var r AcquisitionRun
		if err := rows.Scan(&r.ID, &r.JobID, &r.Attempt, &r.Provider, &r.SourceID); err != nil {
			rows.Close()
			return 0, err
		}
		runs = append(runs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, r := range runs {
		if ok, err := s.recoverCommitted(ctx, tx, r, now); err != nil {
			return 0, err
		} else if ok {
			if err := logJob(ctx, tx, r.JobID, r.ID, "finished"); err != nil {
				return 0, err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE acquisition_runs SET status = 'interrupted', finished_at = ?, error = ?
			WHERE id = ?`, now, "lease expired", r.ID); err != nil {
			return 0, err
		}
		var attempts, maxAttempts int
		if err := tx.QueryRowContext(ctx, `SELECT attempts, max_attempts FROM download_jobs WHERE id = ?`, r.JobID).Scan(&attempts, &maxAttempts); err != nil {
			return 0, err
		}
		status := "queued"
		if attempts >= maxAttempts {
			status = "failed"
		}
		if _, err := tx.ExecContext(ctx, `UPDATE download_jobs SET status = ?, lease_until = NULL, last_error = ?, updated_at = ?
			WHERE id = ? AND status = 'queued'`, status, "interrupted; lease expired", now, r.JobID); err != nil {
			return 0, err
		}
		if err := logJob(ctx, tx, r.JobID, r.ID, "finished"); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(runs), nil
}

// ListAcquisitionRuns lists a job's attempts newest first.
func (s *Store) ListAcquisitionRuns(ctx context.Context, jobID string) ([]AcquisitionRun, error) {
	if !validSourceID(jobID) {
		return nil, fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, jobID)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, job_id, provider, source_id, status, attempt, lease_until,
		started_at, COALESCE(finished_at, ''), COALESCE(error, ''), COALESCE(manifest_json, ''),
		COALESCE(diagnostics_json, ''), COALESCE(published_revision, '')
		FROM acquisition_runs WHERE job_id = ? ORDER BY started_at DESC, id`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AcquisitionRun{}
	for rows.Next() {
		var r AcquisitionRun
		if err := rows.Scan(&r.ID, &r.JobID, &r.Provider, &r.SourceID, &r.Status, &r.Attempt,
			&r.LeaseUntil, &r.StartedAt, &r.FinishedAt, &r.Error, &r.ManifestJSON,
			&r.DiagnosticsJSON, &r.PublishedRevision); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CurrentRevisionChapters returns the current revision id and all chapter
// bytes of a source, read and verified from the immutable store.
func (s *Store) CurrentRevisionChapters(ctx context.Context, provider, sourceID string) (string, []InputChapter, error) {
	src, err := s.Source(ctx, provider, sourceID)
	if err != nil {
		return "", nil, err
	}
	if src.CurrentRevision == "" {
		return "", nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT number, COALESCE(title, '') FROM content_chapters
		WHERE source_id = ? AND revision_id = ? ORDER BY number`, src.SourceID, src.CurrentRevision)
	if err != nil {
		return "", nil, err
	}
	type row struct {
		number int
		title  string
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.number, &r.title); err != nil {
			rows.Close()
			return "", nil, err
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", nil, err
	}
	chapters := make([]InputChapter, 0, len(list))
	for _, r := range list {
		data, _, err := s.ReadChapter(ctx, provider, sourceID, src.CurrentRevision, r.number)
		if err != nil {
			return "", nil, err
		}
		chapters = append(chapters, InputChapter{Number: r.number, Title: r.title, Text: data})
	}
	return src.CurrentRevision, chapters, nil
}

// NewAcquisitionStagingDir creates a bounded temporary directory below the
// library staging area on the same filesystem as publication.
func (s *Store) NewAcquisitionStagingDir(prefix string) (string, error) {
	if prefix == "" || strings.ContainsAny(prefix, "/\\") {
		return "", fmt.Errorf("%w: unsafe staging prefix %q", ErrUnsafePath, prefix)
	}
	if err := s.CheckStorage(); err != nil {
		return "", err
	}
	if s.layout.mount != nil {
		if err := s.layout.secureMkdirAll(s.layout.staging); err != nil {
			return "", err
		}
	}
	dir, err := osMkdirTemp(s.layout.staging, prefix)
	if err != nil {
		return "", err
	}
	if err := s.CheckStorage(); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// StoreBlob writes chapter bytes into the shared content-addressed blob
// store and returns their SHA-256. Used by the bounded upload path.
func (s *Store) StoreBlob(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("%w: chapter text is empty", ErrInvalidInput)
	}
	if err := s.putBlob(data); err != nil {
		return "", err
	}
	return SHA256(data), nil
}

func newID() (string, error) {
	// Keep a single UUID source of truth without importing domain here twice.
	return domainNewUUID()
}

func jsonMarshal(v any) (string, error) {
	raw, err := marshalJSON(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SortedNumbers returns a sorted unique copy of positive chapter numbers.
func SortedNumbers(numbers []int) ([]int, error) {
	seen := map[int]bool{}
	out := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if n < 1 {
			return nil, fmt.Errorf("%w: chapter numbers must be positive", ErrInvalidInput)
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	sort.Ints(out)
	return out, nil
}

// PublishAcquisitionRevision merges downloaded chapters with the source's
// current revision, applies removals and publishes one immutable revision
// with compare-and-swap. Existing chapters keep their title; a downloaded
// chapter replaces the bytes and may carry a new title.
func (s *Store) PublishAcquisitionRevision(ctx context.Context, provider, sourceID string, downloaded []InputChapter, remove []int, expected string, prov Provenance) (PublishResult, error) {
	return s.publishAcquisition(ctx, provider, sourceID, downloaded, remove, expected, prov, nil)
}

func (s *Store) publishAcquisition(ctx context.Context, provider, sourceID string, downloaded []InputChapter, remove []int, expected string, prov Provenance, complete func(*sql.Tx) error) (PublishResult, error) {
	src, err := s.Source(ctx, provider, sourceID)
	if err != nil {
		return PublishResult{}, err
	}
	current, existing, err := s.CurrentRevisionChapters(ctx, provider, sourceID)
	if err != nil {
		return PublishResult{}, err
	}
	if expected != current {
		return PublishResult{}, fmt.Errorf("%w: source moved from %q to %q", ErrRevisionConflict, expected, current)
	}
	byNumber := map[int]InputChapter{}
	for _, c := range existing {
		byNumber[c.Number] = c
	}
	for _, c := range downloaded {
		if c.Number < 1 || len(c.Text) == 0 {
			return PublishResult{}, fmt.Errorf("%w: invalid downloaded chapter %d", ErrInvalidInput, c.Number)
		}
		if old, ok := byNumber[c.Number]; ok && c.Title == "" {
			c.Title = old.Title
		}
		byNumber[c.Number] = c
	}
	for _, number := range remove {
		delete(byNumber, number)
	}
	if len(byNumber) == 0 {
		return PublishResult{}, fmt.Errorf("%w: the merged revision has no chapters", ErrNotReady)
	}
	numbers := make([]int, 0, len(byNumber))
	for n := range byNumber {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	chapters := make([]InputChapter, 0, len(numbers))
	for _, n := range numbers {
		chapters = append(chapters, byNumber[n])
	}
	if prov.Publisher == "" {
		prov.Publisher = "media-core-acquisition"
	}
	if prov.Downloader == "" {
		prov.Downloader = "narou-text-downloader"
	}
	base := expected
	// The engine's remote-inventory snapshot predates this call. Re-verify
	// inside the publication transaction that every chapter scheduled for
	// removal is still tombstoned: a re-add committed after the snapshot
	// aborts the publication with ErrRevisionConflict instead of deleting a
	// chapter the remote inventory has resurrected. The job stays retryable;
	// a re-run re-reads the fresh inventory and converges.
	guard := func(tx *sql.Tx) error {
		for _, n := range remove {
			var removed sql.NullString
			err := tx.QueryRowContext(ctx, `SELECT removed_at FROM acquisition_remote_chapters
				WHERE provider = ? AND source_id = ? AND number = ?`, provider, sourceID, n).Scan(&removed)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			if removed.Valid && removed.String != "" {
				continue
			}
			return fmt.Errorf("%w: chapter %d was re-added remotely after the inventory snapshot", ErrRevisionConflict, n)
		}
		if complete != nil {
			return complete(tx)
		}
		return nil
	}
	return s.PublishRevision(ctx, PublishRequest{
		Provider: provider, SourceID: sourceID, Language: src.Language, Title: src.Title,
		Chapters: chapters, ExpectedRevision: &base, Provenance: prov, PostCASGuard: guard,
	})
}

// SetSourceURL records the producer's canonical URL for a bound source. It
// is an explicit update; callers validate the URL scheme before calling.
func (s *Store) SetSourceURL(ctx context.Context, provider, sourceID, url string) error {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	if _, err := s.Source(ctx, provider, sourceID); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var source string
	err = tx.QueryRowContext(ctx, "UPDATE content_sources SET source_url=NULLIF(?,''),updated_at=? WHERE provider=? AND external_id=? AND COALESCE(source_url,'')<>? RETURNING id", url, nowUTC(), provider, sourceID, url).Scan(&source)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("library: set source url: %w", err)
	}
	if err = logSource(ctx, tx, source, "url"); err != nil {
		return err
	}
	return tx.Commit()
}

// AcquisitionEventState is the idempotency outcome of one consumed producer
// event. Unbound events remain retryable; all other statuses are terminal.
type AcquisitionEventState struct {
	EventID     string `json:"event_id"`
	Status      string `json:"status"`
	JobID       string `json:"job_id,omitempty"`
	Detail      string `json:"detail,omitempty"`
	ProcessedAt string `json:"processed_at"`
}

// GetAcquisitionEventState returns one consumed-event state.
func (s *Store) GetAcquisitionEventState(ctx context.Context, eventID string) (AcquisitionEventState, bool, error) {
	var state AcquisitionEventState
	var jobID, detail sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT event_id, status, job_id, detail, processed_at
		FROM acquisition_event_state WHERE event_id = ?`, eventID).
		Scan(&state.EventID, &state.Status, &jobID, &detail, &state.ProcessedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return AcquisitionEventState{}, false, nil
	}
	if err != nil {
		return AcquisitionEventState{}, false, err
	}
	state.JobID = jobID.String
	state.Detail = detail.String
	return state, true, nil
}

// RecordAcquisitionEventState upserts one consumed-event outcome.
func (s *Store) RecordAcquisitionEventState(ctx context.Context, eventID, status, jobID, detail string) error {
	if strings.TrimSpace(eventID) == "" {
		return fmt.Errorf("%w: event id is required", ErrInvalidInput)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO acquisition_event_state
		(event_id, status, job_id, detail, processed_at) VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), ?)
		ON CONFLICT (event_id) DO UPDATE SET status = excluded.status, job_id = excluded.job_id,
			detail = excluded.detail, processed_at = excluded.processed_at`,
		eventID, status, jobID, detail, nowUTC())
	return err
}

// CurrentRevisionNumbers returns the current revision id and its chapter
// numbers without reading chapter bytes.
func (s *Store) CurrentRevisionNumbers(ctx context.Context, provider, sourceID string) (string, []int, error) {
	src, err := s.Source(ctx, provider, sourceID)
	if err != nil {
		return "", nil, err
	}
	if src.CurrentRevision == "" {
		return "", []int{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT number FROM content_chapters
		WHERE source_id = ? AND revision_id = ? ORDER BY number`, src.SourceID, src.CurrentRevision)
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()
	numbers := []int{}
	for rows.Next() {
		var number int
		if err := rows.Scan(&number); err != nil {
			return "", nil, err
		}
		numbers = append(numbers, number)
	}
	return src.CurrentRevision, numbers, rows.Err()
}

// ClearRemoteDirty clears the producer-changed marker for downloaded chapters
// without overwriting a newer observation (remote updated_at must not be after
// the job that consumed it).
func (s *Store) ClearRemoteDirty(ctx context.Context, provider, sourceID string, numbers []int, before string) error {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	if len(numbers) == 0 {
		return nil
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, number := range numbers {
		if number < 1 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE acquisition_remote_chapters SET dirty = 0, updated_at = ?
			WHERE provider = ? AND source_id = ? AND number = ? AND dirty = 1 AND updated_at <= ?`,
			now, provider, sourceID, number, before); err != nil {
			return fmt.Errorf("library: clear remote dirty: %w", err)
		}
	}
	return tx.Commit()
}
