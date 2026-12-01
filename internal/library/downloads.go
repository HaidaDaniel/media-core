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
	ID              string                 `json:"id"`
	Provider        string                 `json:"provider"`
	SourceID        string                 `json:"source_id"`
	MissingChapters []int                  `json:"missing_chapters"`
	Status          string                 `json:"status"`
	RequestSHA256   string                 `json:"request_sha256"`
	ResultSHA256    string                 `json:"result_sha256,omitempty"`
	Result          *DownloadJobResultView `json:"result,omitempty"`
	Error           string                 `json:"error,omitempty"`
	RequestedBy     string                 `json:"requested_by"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
	CompletedAt     string                 `json:"completed_at,omitempty"`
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

// CreateDownloadJob creates an idempotent typed acquisition job for a bound
// source. An identical request returns the existing job.
func (s *Store) CreateDownloadJob(ctx context.Context, provider, sourceID string, missing []int, requestedBy string) (DownloadJob, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return DownloadJob{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	if _, err := s.Source(ctx, provider, sourceID); err != nil {
		return DownloadJob{}, err
	}
	numbers, err := normalizeChapterNumbers(missing)
	if err != nil {
		return DownloadJob{}, err
	}
	requestHash, err := downloadRequestHash(provider, sourceID, numbers)
	if err != nil {
		return DownloadJob{}, err
	}
	if existing, err := s.downloadJobByRequest(ctx, requestHash); err != nil {
		return DownloadJob{}, err
	} else if existing != nil {
		return *existing, nil
	}
	id, err := domain.NewUUID()
	if err != nil {
		return DownloadJob{}, err
	}
	raw, err := json.Marshal(numbers)
	if err != nil {
		return DownloadJob{}, err
	}
	now := nowUTC()
	_, err = s.db.ExecContext(ctx, `INSERT INTO download_jobs
		(id, provider, source_id, missing_chapters_json, status, request_sha256, requested_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'queued', ?, NULLIF(?, ''), ?, ?)`,
		id, provider, sourceID, string(raw), requestHash, requestedBy, now, now)
	if err != nil {
		// A concurrent identical create won the unique request hash.
		if existing, lookupErr := s.downloadJobByRequest(ctx, requestHash); lookupErr == nil && existing != nil {
			return *existing, nil
		}
		return DownloadJob{}, fmt.Errorf("library: create download job: %w", err)
	}
	return s.GetDownloadJob(ctx, id)
}

// GetDownloadJob returns one job with its validated result when completed.
func (s *Store) GetDownloadJob(ctx context.Context, id string) (DownloadJob, error) {
	if !validSourceID(id) {
		return DownloadJob{}, fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, id)
	}
	var job DownloadJob
	var missing, result, errText, completed sql.NullString
	var resultHash sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id, provider, source_id, missing_chapters_json, status,
		request_sha256, result_sha256, result_json, error, requested_by, created_at, updated_at, completed_at
		FROM download_jobs WHERE id = ?`, id).Scan(
		&job.ID, &job.Provider, &job.SourceID, &missing, &job.Status,
		&job.RequestSHA256, &resultHash, &result, &errText, &job.RequestedBy, &job.CreatedAt, &job.UpdatedAt, &completed)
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
		WHERE id = ? AND status = 'queued'`,
		view.Status, resultHash, string(raw), view.Error, now, now, id)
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
	raw, err := json.Marshal(map[string]any{
		"provider":         provider,
		"source_id":        sourceID,
		"missing_chapters": numbers,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
