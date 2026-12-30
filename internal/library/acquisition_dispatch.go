package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/store"
)

// ErrAcquisitionHeld leaves the job available for a deliberate later retry.
var ErrAcquisitionHeld = fmt.Errorf("%w: acquisition paused or not eligible for this dispatch", ErrNotReady)

// Dispatch applies to this one attempt. Authorize may only consult external
// operator state, never re-enter the database holding the claim transaction.
type Dispatch struct {
	Scheduled        bool
	ExpectedRevision *string
	Authorize        func() error
}

type dispatchBinding struct {
	source, edition, watch, grant, mode string
	watchRevision                       int64
}

type dispatchGuard struct {
	dispatch       Dispatch
	binding        dispatchBinding
	browserNumbers []int
}

func checkDispatch(ctx context.Context, tx *sql.Tx, job DownloadJob, d Dispatch) (dispatchBinding, error) {
	var b dispatchBinding
	err := tx.QueryRowContext(ctx, `SELECT s.id,s.edition_id,COALESCE(w.watch_id,''),COALESCE(i.id,''),COALESCE(p.mode,'manual')
 FROM content_sources s JOIN editions e ON e.id=s.edition_id JOIN works k ON k.id=e.work_id
 LEFT JOIN acquisition_policies p ON p.provider=s.provider AND p.source_id=s.external_id
 LEFT JOIN watch_links w ON w.content_source_id=s.id
 LEFT JOIN import_bindings i ON i.namespace=w.producer AND i.publication_id=w.publication_id AND i.edition_id=w.edition_id AND i.state='active'
 WHERE s.provider=? AND s.external_id=? AND e.archived_at IS NULL AND k.archived_at IS NULL
 AND COALESCE(p.enabled,1)=1
 AND (w.watch_id IS NULL OR (i.id IS NOT NULL AND w.desired='active' AND w.observed NOT IN ('paused','removed')))`,
		job.Provider, job.SourceID).Scan(&b.source, &b.edition, &b.watch, &b.grant, &b.mode)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrAcquisitionHeld
	}
	if err != nil {
		return b, err
	}
	// A confirmed browser selection requires a current, trusted watch
	// at both claim and publication. Legacy manual job semantics stay intact.
	if strings.HasPrefix(job.RefreshToken, browserGrantPrefix) {
		err := tx.QueryRowContext(ctx, `SELECT w.revision FROM watch_links w
 JOIN watch_inventory_heads h USING(producer,watch_id)
 LEFT JOIN watch_replay r USING(producer,watch_id)
 WHERE w.content_source_id=? AND w.observed='active' AND h.generation=w.generation
 AND (r.turn IS NULL OR (r.ready=1 AND r.grant_id=?))`, b.source, b.grant).Scan(&b.watchRevision)
		if errors.Is(err, sql.ErrNoRows) {
			return b, ErrAcquisitionHeld
		}
		if err != nil {
			return b, err
		}
	}
	if d.Scheduled {
		switch job.Trigger {
		case "manual", "baseline": // explicit user requests
		case "event", "inventory":
			if b.mode != PolicyAutomatic {
				return b, ErrAcquisitionHeld
			}
			// A failed scan, interrupted page, missing grant or quarantine
			// blocks automatic effects until both projections catch up.
			if b.watch != "" {
				var held bool
				if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watch_links w JOIN watch_replay r USING(producer,watch_id)
 WHERE w.content_source_id=? AND (w.observed<>'active' OR r.ready=0 OR r.grant_id IS NOT ?))`, b.source, b.grant).Scan(&held); err != nil {
					return b, err
				}
				if held {
					return b, ErrAcquisitionHeld
				}
			}
		default:
			return b, ErrAcquisitionHeld
		}
	}
	if d.Authorize != nil {
		err = d.Authorize()
	}
	return b, err
}

// Persist a strict order between the lease and a subsequent change, even
// when the clock stalls or steps backwards. Both writers hold a transaction
// and use the existing fixed-width millisecond timestamps.
func remoteChangeStamp(ctx context.Context, tx *sql.Tx, provider, source string) (string, error) {
	var started string
	err := tx.QueryRowContext(ctx, `SELECT started_at FROM acquisition_runs WHERE provider=? AND source_id=? AND status='running'`, provider, source).Scan(&started)
	stamp := nowUTC()
	if errors.Is(err, sql.ErrNoRows) {
		return stamp, nil
	}
	if err != nil {
		return "", err
	}
	if started >= stamp {
		t, err := time.Parse(InstantLayout, started)
		if err != nil {
			return "", err
		}
		stamp = FormatInstant(t.Add(time.Millisecond))
	}
	return stamp, nil
}

// ClaimDispatch takes the lease, tests eligibility and increments exactly
// one attempt under the same writer lock. The pre-read is just a snapshot.
func (s *Store) ClaimDispatch(ctx context.Context, jobID string, lease time.Duration, d Dispatch) (AcquisitionRun, DownloadJob, error) {
	job, err := s.GetDownloadJob(ctx, jobID)
	if err != nil {
		return AcquisitionRun{}, DownloadJob{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AcquisitionRun{}, job, err
	}
	defer tx.Rollback()
	binding, err := checkDispatch(ctx, tx, job, d)
	if err != nil {
		return AcquisitionRun{}, job, err
	}
	var running bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM acquisition_runs WHERE provider=? AND source_id=? AND status='running')`, job.Provider, job.SourceID).Scan(&running); err != nil {
		return AcquisitionRun{}, job, err
	}
	if running {
		return AcquisitionRun{}, job, ErrJobBusy
	}
	if job.Status != "queued" {
		return AcquisitionRun{}, job, ErrDownloadJobConflict
	}
	if strings.HasPrefix(job.RefreshToken, browserGrantPrefix) && !strings.HasPrefix(job.RefreshToken, browserGrant(binding.source, binding.edition, binding.watch, binding.grant)) {
		// A revoked grant never becomes current again. Retire only this
		// unleased request so it cannot starve the new binding.
		res, err := tx.ExecContext(ctx, "UPDATE download_jobs SET status='failed',last_error=?,updated_at=? WHERE id=? AND status='queued' AND lease_until IS NULL AND request_sha256=?", SupersededJob, nowUTC(), job.ID, job.RequestSHA256)
		if err != nil {
			return AcquisitionRun{}, job, err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return AcquisitionRun{}, job, ErrRunStale
		}
		if err := logJob(ctx, tx, job.ID, "", "superseded"); err != nil {
			return AcquisitionRun{}, job, err
		}
		if err := tx.Commit(); err != nil {
			return AcquisitionRun{}, job, err
		}
		return AcquisitionRun{}, job, ErrDownloadJobConflict
	}
	if job.Attempts >= job.MaxAttempts {
		return AcquisitionRun{}, job, ErrJobExhausted
	}
	// Direct RunJob and RunQueued must honor the same browser intent
	// as the scheduled path, even if the publication moved since submit.
	if d.Scheduled || strings.HasPrefix(job.RefreshToken, browserGrantPrefix) {
		work, err := s.scheduledRemainder(ctx, tx, binding, &job, d.ExpectedRevision)
		if err != nil {
			return AcquisitionRun{}, job, err
		}
		if !work {
			if err := logJob(ctx, tx, job.ID, "", "reconciled"); err != nil {
				return AcquisitionRun{}, job, err
			}
			if err := tx.Commit(); err != nil {
				return AcquisitionRun{}, job, err
			}
			return AcquisitionRun{}, job, ErrDownloadJobConflict
		}
	}
	now := time.Now().UTC()
	stamp, until := FormatInstant(now), FormatInstant(now.Add(lease))
	// A retry may begin within the same clock tick as the edit above.
	// A logical start must include all changes already visible at claim.
	var observed string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(updated_at),'') FROM acquisition_remote_chapters WHERE provider=? AND source_id=?`, job.Provider, job.SourceID).Scan(&observed); err != nil {
		return AcquisitionRun{}, job, err
	}
	if observed > stamp {
		if _, err := time.Parse(InstantLayout, observed); err != nil {
			return AcquisitionRun{}, job, ErrAcquisitionHeld
		}
		stamp = observed
	}
	res, err := tx.ExecContext(ctx, `UPDATE download_jobs SET attempts=attempts+1,lease_until=?,updated_at=?
 WHERE id=? AND status='queued' AND attempts=? AND attempts<max_attempts AND request_sha256=? AND trigger=?`,
		until, stamp, jobID, job.Attempts, job.RequestSHA256, job.Trigger)
	if err != nil {
		return AcquisitionRun{}, job, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return AcquisitionRun{}, job, ErrRunStale
	}
	id, err := newID()
	if err != nil {
		return AcquisitionRun{}, job, err
	}
	job.Attempts++
	_, err = tx.ExecContext(ctx, `INSERT INTO acquisition_runs(id,job_id,provider,source_id,status,attempt,lease_until,started_at)
 VALUES(?,?,?,?,'running',?,?,?)`, id, jobID, job.Provider, job.SourceID, job.Attempts, until, stamp)
	if err != nil {
		return AcquisitionRun{}, job, err
	}
	if err := logJob(ctx, tx, jobID, id, "started"); err != nil {
		return AcquisitionRun{}, job, err
	}
	if err := tx.Commit(); err != nil {
		return AcquisitionRun{}, job, err
	}
	run := AcquisitionRun{ID: id, JobID: jobID, Provider: job.Provider, SourceID: job.SourceID, Status: "running", Attempt: job.Attempts, LeaseUntil: until, StartedAt: stamp,
		guard: &dispatchGuard{dispatch: d, binding: binding}}
	if strings.HasPrefix(job.RefreshToken, browserGrantPrefix) {
		run.guard.browserNumbers = slices.Concat(job.MissingChapters, job.RefreshChapters)
		slices.Sort(run.guard.browserNumbers)
	}
	job.UpdatedAt, job.LeaseUntil, job.ActiveRun = stamp, until, &run
	return run, job, nil
}

// ScheduledJob is a cursor over the oldest eligible request per source.
// Prefer the least recently attempted source. An invocation takes a fixed
// upper bound on run IDs, so retries cannot loop within the same tick.
type ScheduledJob struct {
	ID           string
	lastRun, row int64
}

// ScheduleBoundary excludes jobs and attempts created later, so a busy
// producer cannot extend a scan of withheld sources indefinitely.
type ScheduleBoundary struct{ run, job int64 }

func (s *Store) ScheduleBoundary(ctx context.Context) (ScheduleBoundary, error) {
	var b ScheduleBoundary
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT MAX(rowid) FROM acquisition_runs),0),
 COALESCE((SELECT MAX(rowid) FROM download_jobs),0)`).Scan(&b.run, &b.job)
	return b, err
}

func (s *Store) ScheduledJobs(ctx context.Context, boundary ScheduleBoundary, after ScheduledJob) ([]ScheduledJob, error) {
	rows, err := s.db.QueryContext(ctx, `WITH pending AS (
 SELECT j.id,j.rowid AS seq,j.provider,j.source_id,
 ROW_NUMBER() OVER(PARTITION BY j.provider,j.source_id ORDER BY j.trigger IN ('manual','baseline') DESC,j.attempts,
 CASE WHEN j.trigger IN ('manual','baseline') THEN j.rowid ELSE -j.rowid END) AS pos
 FROM download_jobs j LEFT JOIN acquisition_policies p ON p.provider=j.provider AND p.source_id=j.source_id
 WHERE j.rowid<=? AND j.status='queued' AND j.attempts<j.max_attempts AND COALESCE(p.enabled,1)=1
 AND (j.trigger IN ('manual','baseline') OR (j.trigger IN ('event','inventory') AND p.mode='automatic'))
 ), recent AS (SELECT provider,source_id,MAX(rowid) AS latest,MAX(status='running') AS busy FROM acquisition_runs GROUP BY provider,source_id)
 SELECT j.id,COALESCE(r.latest,0),j.seq FROM pending j LEFT JOIN recent r USING(provider,source_id)
 WHERE j.pos=1 AND COALESCE(r.busy,0)=0 AND COALESCE(r.latest,0)<=? AND (COALESCE(r.latest,0),j.seq)>(?,?)
 ORDER BY COALESCE(r.latest,0),j.seq LIMIT 64`, boundary.job, boundary.run, after.lastRun, after.row)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScheduledJob
	for rows.Next() {
		var j ScheduledJob
		if err := rows.Scan(&j.ID, &j.lastRun, &j.row); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// AcquisitionReceipt contains only the outcome of the validated attempt.
// The publication transaction records the revision and this receipt together.
type AcquisitionReceipt struct {
	Run                   AcquisitionRun
	Manifest, Diagnostics string
	Result                DownloadJobResultView
}

func (s *Store) CommitAcquisition(ctx context.Context, receipt AcquisitionReceipt, downloaded []InputChapter, remove []int, expected string, prov Provenance) (PublishResult, error) {
	run := receipt.Run
	if run.guard == nil || receipt.Result.Status != "completed" {
		return PublishResult{}, ErrRunStale
	}
	// A staged manifest is validated against the original job before
	// claim. Once narrowed, even that path must not overwrite a chapter
	// that appeared locally between confirmation and dispatch.
	if want := run.guard.browserNumbers; want != nil {
		got := make([]int, len(downloaded))
		for i, c := range downloaded {
			got[i] = c.Number
		}
		slices.Sort(got)
		if len(remove) > 0 || !slices.Equal(want, got) {
			return PublishResult{}, ErrRevisionConflict
		}
	}
	ctx = store.ChangeGroup(ctx)
	complete := func(tx *sql.Tx) error {
		job := DownloadJob{ID: run.JobID, Provider: run.Provider, SourceID: run.SourceID}
		var revision, missing, refresh, removals, started string
		err := tx.QueryRowContext(ctx, `SELECT j.trigger,COALESCE(j.refresh_token,''),s.current_revision,j.missing_chapters_json,j.refresh_chapters_json,j.remove_chapters_json,r.started_at FROM download_jobs j
 JOIN content_sources s ON s.provider=j.provider AND s.external_id=j.source_id
 JOIN acquisition_runs r ON r.job_id=j.id AND r.attempt=j.attempts AND r.lease_until=j.lease_until
 WHERE r.id=? AND r.status='running' AND j.id=? AND j.status='queued' AND j.request_sha256=?
 AND s.id=? AND j.attempts=? AND r.lease_until>?`, run.ID, run.JobID, prov.RequestSHA256, run.guard.binding.source, run.Attempt, nowUTC()).Scan(&job.Trigger, &job.RefreshToken, &revision, &missing, &refresh, &removals, &started)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRunStale
		}
		if err != nil {
			return err
		}
		binding, err := checkDispatch(ctx, tx, job, run.guard.dispatch)
		if err != nil {
			return err
		}
		if binding != run.guard.binding {
			return ErrAcquisitionHeld
		}
		// Include retained members in the fence. A remove followed by a
		// restoration is a different observation even without a dirty bit.
		var changed bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM acquisition_remote_chapters WHERE provider=? AND source_id=?
 AND number IN (SELECT value FROM json_each(?) UNION SELECT value FROM json_each(?))
 AND (removed_at IS NOT NULL OR updated_at>?))`, job.Provider, job.SourceID, missing, refresh, started).Scan(&changed); err != nil {
			return err
		}
		if changed {
			return ErrRevisionConflict
		}

		// The adapter answers for the actual fetch. The durable receipt
		// answers for the entire canonical request, including retained
		// chapters. Old clients must be able to replay that exact result.
		if !run.guard.dispatch.Scheduled {
			// An explicit legacy removal can have been superseded by
			// a restoration, in which case the existing CLI preserves it.
			removals = "[]"
		}
		view, ok := s.verifiedAcquisitionResult(ctx, tx, run, binding.source, revision, missing, refresh, removals)
		if !ok {
			return ErrRevisionConflict
		}
		raw, err := jsonMarshal(&view)
		if err != nil {
			return err
		}
		for _, ch := range downloaded {
			if _, err := tx.ExecContext(ctx, `UPDATE acquisition_remote_chapters SET dirty=0,updated_at=? WHERE provider=? AND source_id=? AND number=? AND dirty=1`, nowUTC(), job.Provider, job.SourceID, ch.Number); err != nil {
				return err
			}
		}
		return finishAcquisition(ctx, tx, run, "completed", "", receipt.Manifest, receipt.Diagnostics, revision, &view, SHA256([]byte(raw)))
	}
	return s.publishAcquisition(ctx, run.Provider, run.SourceID, downloaded, remove, expected, prov, complete)
}
