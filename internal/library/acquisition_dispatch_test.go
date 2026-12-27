package library

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func attemptReceipt(run AcquisitionRun, c InputChapter) AcquisitionReceipt {
	return AcquisitionReceipt{Run: run, Result: DownloadJobResultView{Status: "completed", Chapters: []DownloadJobChapter{
		{Number: c.Number, Filename: CanonicalFileName(c.Number), SourceSHA256: SHA256(c.Text)},
	}}}
}

func TestAcquisitionReceiptTransaction(t *testing.T) {
	for _, kind := range []string{"interrupt", "pause", "regrant", "permission", "archived", "replaced", "post_commit"} {
		t.Run(kind, func(t *testing.T) {
			s, db, w := inventoryFixture(t)
			ctx := t.Context()
			job, err := s.CreateDownloadJob(ctx, w.Provider, w.SourceID, []int{7}, "owner")
			if err != nil {
				t.Fatal(err)
			}
			allowed := true
			dispatch := Dispatch{Scheduled: true, Authorize: func() error {
				if !allowed {
					return ErrAcquisitionHeld
				}
				return nil
			}}
			run, _, err := s.ClaimDispatch(ctx, job.ID, time.Minute, dispatch)
			if err != nil {
				t.Fatal(err)
			}
			c := chapter(7, "exact chapter")
			prov := Provenance{RequestSHA256: job.RequestSHA256, FetchedAt: run.StartedAt}
			switch kind {
			case "interrupt":
				_, err = db.Exec(`CREATE TRIGGER fail_receipt BEFORE UPDATE OF status ON download_jobs WHEN NEW.status='completed' BEGIN SELECT RAISE(ABORT,'power loss'); END`)
			case "pause":
				_, err = s.SetWatchDesired(ctx, w, "paused")
			case "regrant":
				_, err = db.Exec(`UPDATE import_bindings SET state='revoked' WHERE id='grant';
					INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at) VALUES('new',?,?,?,'active','owner','later')`, w.Producer, w.PublicationID, w.EditionID)
			case "permission":
				allowed = false
			case "archived":
				_, err = db.Exec("UPDATE works SET archived_at='now'")
			case "replaced":
				if _, err = db.Exec("UPDATE acquisition_runs SET lease_until='2000-01-01'"); err != nil {
					t.Fatal(err)
				}
				if _, err = s.RecoverStaleRuns(ctx); err != nil {
					t.Fatal(err)
				}
				_, _, err = s.ClaimDispatch(ctx, job.ID, time.Minute, dispatch)
			case "post_commit":
				var dir string
				dir, err = s.layout.ensureSourceDir(w.Provider, w.SourceID)
				if err == nil {
					err = os.Mkdir(filepath.Join(dir, "current"), 0700)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, "", prov); err == nil {
				t.Fatal("expected interruption")
			}
			src, err := s.Source(ctx, w.Provider, w.SourceID)
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.GetDownloadJob(ctx, job.ID)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "post_commit" {
				// The optional filesystem pointer failed after the DB commit.
				if got.Status != "completed" || got.PublishedRevision == "" || got.PublishedRevision != src.CurrentRevision || got.ActiveRun != nil || got.Result == nil || got.Attempts != 1 {
					t.Fatal(got, src)
				}
				if n, err := s.RecoverStaleRuns(ctx); err != nil || n != 0 {
					t.Fatal(n, err)
				}
				if _, _, err := s.ClaimDispatch(ctx, job.ID, time.Minute, dispatch); !errors.Is(err, ErrDownloadJobConflict) {
					t.Fatal("reclaimed finished job", err)
				}
				if data, _, err := s.ReadChapter(ctx, w.Provider, w.SourceID, src.CurrentRevision, 7); err != nil || string(data) != "exact chapter" {
					t.Fatal("lost content", err)
				}
				return
			}
			if src.CurrentRevision != "" || got.Status != "queued" || got.Result != nil || got.ActiveRun == nil {
				t.Fatal(got, src)
			}
			if kind == "replaced" && got.ActiveRun.ID == run.ID {
				t.Fatal("late result displaced the new lease")
			}
			var rows int
			if err := db.QueryRow("SELECT COUNT(*) FROM content_revisions").Scan(&rows); err != nil || rows != 0 {
				t.Fatal(rows, err)
			}
			if kind == "interrupt" {
				if _, err := db.Exec("DROP TRIGGER fail_receipt"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, "", prov); err != nil {
					t.Fatal(err)
				}
				if got, err = s.GetDownloadJob(ctx, job.ID); err != nil || got.Status != "completed" || got.Attempts != 1 {
					t.Fatal(got, err)
				}
			}
		})
	}
}

func TestAcquisitionClaimAfterPause(t *testing.T) {
	s, _, w := inventoryFixture(t)
	ctx := t.Context()
	job, err := s.CreateDownloadJob(ctx, w.Provider, w.SourceID, []int{1}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	bound, err := s.ScheduleBoundary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.ScheduledJobs(ctx, bound, ScheduledJob{})
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	if _, err := s.SetWatchDesired(ctx, w, "paused"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ClaimDispatch(ctx, rows[0].ID, time.Minute, Dispatch{Scheduled: true}); !errors.Is(err, ErrAcquisitionHeld) {
		t.Fatal(err)
	}
	if j, err := s.GetDownloadJob(ctx, job.ID); err != nil || j.Attempts != 0 {
		t.Fatal(j, err)
	}
}

func TestAcquisitionLegacyReceiptRejectsMissingBlob(t *testing.T) {
	s, _, w := inventoryFixture(t)
	ctx := t.Context()
	job, err := s.CreateDownloadJob(ctx, w.Provider, w.SourceID, []int{3}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := s.ClaimAcquisitionRun(ctx, job.ID, -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	c := chapter(3, "original")
	_, err = s.PublishAcquisitionRevision(ctx, w.Provider, w.SourceID, []InputChapter{c}, nil, "", Provenance{RequestSHA256: job.RequestSHA256, Downloader: "narou-text-downloader", Publisher: "media-core-acquisition", FetchedAt: run.StartedAt})
	if err != nil {
		t.Fatal(err)
	}
	path, err := s.layout.blobPath(SHA256(c.Text))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".offline"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverStaleRuns(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	j, err := s.GetDownloadJob(ctx, job.ID)
	if err != nil || j.Status != "failed" || j.ActiveRun != nil || j.Result != nil || j.LastError != "interrupted publication needs integrity review" {
		t.Fatal(j, err)
	}
}

func TestAcquisitionEditWhileClockIsBehindLease(t *testing.T) {
	ctx := t.Context()
	s, db, w := inventoryFixture(t)
	j, err := s.CreateDownloadJob(ctx, w.Provider, w.SourceID, []int{1}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := s.ClaimDispatch(ctx, j.ID, time.Minute, Dispatch{Scheduled: true})
	if err != nil {
		t.Fatal(err)
	}
	// Deterministic worst case: an observation arrives after the lease,
	// but at a wall clock reading even earlier than its start.
	run.StartedAt = FormatInstant(time.Now().Add(5 * time.Second))
	if _, err := db.Exec("UPDATE acquisition_runs SET started_at=? WHERE id=?", run.StartedAt, run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertRemoteChapters(ctx, w.Provider, w.SourceID, []RemoteChapterUpdate{{Number: 1, Dirty: true}}); err != nil {
		t.Fatal(err)
	}
	c := chapter(1, "obsolete")
	if _, err := s.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, "", Provenance{RequestSHA256: j.RequestSHA256}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal(err)
	}
	if _, ns, err := s.CurrentRevisionNumbers(ctx, w.Provider, w.SourceID); err != nil || len(ns) != 0 {
		t.Fatal(ns, err)
	}
	rows, err := s.ListRemoteChapters(ctx, w.Provider, w.SourceID, false)
	if err != nil || len(rows) != 1 || !rows[0].Dirty || rows[0].UpdatedAt <= run.StartedAt {
		t.Fatal(rows, err)
	}
	if err := s.FinishAcquisitionRun(ctx, run, "failed", "edited", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	retry, _, err := s.ClaimDispatch(ctx, j.ID, time.Minute, Dispatch{Scheduled: true})
	if err != nil || retry.StartedAt < rows[0].UpdatedAt {
		t.Fatal(retry, err)
	}
	fresh := chapter(1, "fresh")
	if _, err := s.CommitAcquisition(ctx, attemptReceipt(retry, fresh), []InputChapter{fresh}, nil, "", Provenance{RequestSHA256: j.RequestSHA256}); err != nil {
		t.Fatal(err)
	}
}

func TestAcquisitionLegacyResultCannotStealLease(t *testing.T) {
	ctx := t.Context()
	s, _, w := inventoryFixture(t)
	job, err := s.CreateDownloadJob(ctx, w.Provider, w.SourceID, []int{2}, "reader")
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := s.ClaimDispatch(ctx, job.ID, time.Minute, Dispatch{Scheduled: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range []DownloadJobResultInput{{Status: "failed", Error: "other adapter"}, {Status: "completed", Chapters: []DownloadChapterInput{{Number: 2, Text: []byte("other")}}}} {
		if _, err := s.SubmitDownloadJobResult(ctx, job.ID, result); !errors.Is(err, ErrDownloadJobConflict) {
			t.Fatal(err)
		}
	}
	if err := s.FinishAcquisitionRun(ctx, run, "failed", "retry", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	next, _, err := s.ClaimDispatch(ctx, job.ID, time.Minute, Dispatch{Scheduled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FailStagedAttempt(ctx, run, "late failure"); !errors.Is(err, ErrRunStale) {
		t.Fatal(err)
	}
	c := chapter(2, "owned bytes")
	if _, err := s.CommitAcquisition(ctx, attemptReceipt(next, c), []InputChapter{c}, nil, "", Provenance{RequestSHA256: job.RequestSHA256}); err != nil {
		t.Fatal(err)
	}
	if err := s.FailStagedAttempt(ctx, run, "late failure"); !errors.Is(err, ErrRunStale) {
		t.Fatal(err)
	}
	if got, err := s.GetDownloadJob(ctx, job.ID); err != nil || got.Status != "completed" || got.ActiveRun != nil {
		t.Fatal(got, err)
	}
}
