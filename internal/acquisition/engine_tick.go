package acquisition

import (
	"context"
	"errors"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// TickSummary counts attempts, including failed calls. A missing admission
// or paused binding costs no attempt. Bound the sample of withheld jobs.
type TickSummary struct {
	Attempted int         `json:"attempted"`
	Failed    int         `json:"failed"`
	Held      int         `json:"held"`
	Issues    []TickIssue `json:"issues,omitempty"`
}
type TickIssue struct {
	JobID  string `json:"job_id"`
	Reason string `json:"reason"`
}

type TickDrain struct {
	Runs    []RunResult
	Summary TickSummary
}

func (s *TickSummary) issue(id, reason string) {
	if len(s.Issues) < 20 {
		s.Issues = append(s.Issues, TickIssue{id, reason})
	}
}

// RunScheduled is separate from deliberate CLI execution. A bad source
// cannot block the rest of a cycle. Source rotation survives process exits.
func (e *Engine) RunScheduled(ctx context.Context, limit int) (TickDrain, error) {
	drain := TickDrain{Runs: []RunResult{}}
	if limit < 1 || limit > 500 {
		return drain, library.ErrInvalidInput
	}
	boundary, err := e.lib.ScheduleBoundary(ctx)
	if err != nil {
		return drain, err
	}
	s := &drain.Summary
	var after library.ScheduledJob
	for s.Attempted < limit {
		rows, err := e.lib.ScheduledJobs(ctx, boundary, after)
		if err != nil {
			return drain, err
		}
		if len(rows) == 0 {
			break
		}
		for _, j := range rows {
			after = j
			result, err := e.runJob(ctx, j.ID, true)
			if result.Run.ID != "" {
				s.Attempted++
			}
			switch {
			case ctx.Err() != nil:
				return drain, ctx.Err()
			case err == nil:
				if result.Run.ID != "" {
					drain.Runs = append(drain.Runs, result)
				}
			case result.Run.ID != "":
				s.Failed++
				s.issue(j.ID, "acquisition attempt failed")
			case errors.Is(err, library.ErrNotReady), errors.Is(err, library.ErrJobBusy), errors.Is(err, library.ErrRunStale), errors.Is(err, library.ErrDownloadJobConflict), errors.Is(err, library.ErrJobExhausted):
				s.Held++
				reason := "not eligible for scheduled acquisition"
				if errors.Is(err, ErrTextPermission) {
					reason = "Narou text permission unavailable"
				}
				if errors.Is(err, ErrDownloaderUnavailable) {
					reason = "Narou downloader unavailable"
				}
				s.issue(j.ID, reason)
			default:
				return drain, err
			}
			if s.Attempted >= limit {
				break
			}
		}
	}
	return drain, nil
}
