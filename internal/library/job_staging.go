package library

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// jobStageDir returns the bounded staging directory for one job's uploaded
// chapters, creating it securely below the library staging area.
func (s *Store) jobStageDir(jobID string) (string, error) {
	if !validSourceID(jobID) {
		return "", fmt.Errorf("%w: invalid download job id %q", ErrUnsafePath, jobID)
	}
	dir := filepath.Join(s.layout.staging, "results", jobID)
	if err := s.layout.secureMkdirAll(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func (s *Store) jobChapterPath(jobID string, number int) (string, error) {
	if number < 1 {
		return "", fmt.Errorf("%w: chapter numbers must be positive", ErrInvalidInput)
	}
	dir, err := s.jobStageDir(jobID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, CanonicalFileName(number)), nil
}

// StageJobChapter writes one uploaded chapter for a queued or retrying job.
// A repeat with identical bytes is idempotent; different bytes conflict so a
// late upload cannot silently overwrite a validated chapter.
func (s *Store) StageJobChapter(ctx context.Context, jobID string, number int, data []byte, expectedSHA string) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("%w: chapter text is empty", ErrInvalidInput)
	}
	hash := SHA256(data)
	if expectedSHA != "" && expectedSHA != hash {
		return "", fmt.Errorf("%w: chapter source hash does not match the body", ErrRevisionConflict)
	}
	job, err := s.GetDownloadJob(ctx, jobID)
	if err != nil {
		return "", err
	}
	if job.Status == "completed" || job.Status == "failed" {
		return "", fmt.Errorf("%w: job is %s", ErrDownloadJobConflict, job.Status)
	}
	allowed := false
	for _, n := range job.MissingChapters {
		if n == number {
			allowed = true
		}
	}
	for _, n := range job.RefreshChapters {
		if n == number {
			allowed = true
		}
	}
	if !allowed {
		return "", fmt.Errorf("%w: chapter %d was not requested", ErrDownloadJobConflict, number)
	}
	dir, err := s.jobStageDir(jobID)
	if err != nil {
		return "", err
	}
	basePath := filepath.Join(dir, "base-revision")
	if _, statErr := os.Lstat(basePath); errors.Is(statErr, os.ErrNotExist) {
		src, srcErr := s.Source(ctx, job.Provider, job.SourceID)
		if srcErr != nil {
			return "", srcErr
		}
		if err := s.writeFileAtomic(basePath, []byte(src.CurrentRevision+"\n")); err != nil {
			return "", err
		}
	} else if statErr != nil {
		return "", statErr
	}
	path, err := s.jobChapterPath(jobID, number)
	if err != nil {
		return "", err
	}
	if existing, err := s.secureReadFile(path); err == nil {
		if SHA256(existing) == hash {
			return hash, nil
		}
		return "", fmt.Errorf("%w: chapter %d already has different content", ErrDownloadJobConflict, number)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := s.writeFileAtomic(path, data); err != nil {
		return "", err
	}
	return hash, nil
}

// ReadStagedJobChapter returns one staged chapter's verified bytes and hash.
func (s *Store) ReadStagedJobChapter(jobID string, number int) ([]byte, string, error) {
	path, err := s.jobChapterPath(jobID, number)
	if err != nil {
		return nil, "", err
	}
	data, err := s.secureReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", ErrDownloadJobNotFound
		}
		return nil, "", err
	}
	return data, SHA256(data), nil
}

// StagedJobBase returns the source revision captured before the first
// uploaded chapter, so completion can compare-and-swap against it.
func (s *Store) StagedJobBase(ctx context.Context, jobID string) (string, error) {
	dir, err := s.jobStageDir(jobID)
	if err != nil {
		return "", err
	}
	raw, err := s.secureReadFile(filepath.Join(dir, "base-revision"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			job, jobErr := s.GetDownloadJob(ctx, jobID)
			if jobErr != nil {
				return "", jobErr
			}
			src, srcErr := s.Source(ctx, job.Provider, job.SourceID)
			if srcErr != nil {
				return "", srcErr
			}
			return src.CurrentRevision, nil
		}
		return "", err
	}
	return string(raw[:len(raw)-1]), nil
}

// ClearJobStaging removes one job's uploaded chapter files. Publication has
// already copied the bytes into the content-addressed blob store first.
func (s *Store) ClearJobStaging(jobID string) error {
	dir, err := s.jobStageDir(jobID)
	if err != nil {
		return err
	}
	if err := s.CheckStorage(); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}
