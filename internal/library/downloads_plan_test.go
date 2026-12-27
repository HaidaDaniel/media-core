package library

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

type planFixture struct {
	*Store
	db   *sql.DB
	link WatchLink
}

func newDownloadPlanTest(t *testing.T, nums ...int) *planFixture {
	t.Helper()
	s, db, _ := newTestStore(t)
	ctx := t.Context()
	if _, err := s.BindSource(ctx, "narou", "n1234a", "e1", "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at)
 VALUES('grant','release-watcher','pub','e1','active','owner','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	w, err := s.ConfirmWatch(ctx, WatchIdentity{Producer: "release-watcher", WatchID: "watch", PublicationID: "pub", RemoteSourceID: "src", Provider: "narou", SourceID: "n1234a", EditionID: "e1"}, true)
	if err != nil {
		t.Fatal(err)
	}
	w, err = s.ObserveWatch(ctx, w, WatchObservation{State: "active"})
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.ApplyWatchInventory(ctx, w, "grant", observedBook(1, nums...))
	if err != nil {
		t.Fatal(err)
	}
	return &planFixture{s, db.DB(), d.Link}
}

func (f *planFixture) plan(t *testing.T) DownloadPlan {
	t.Helper()
	p, err := f.DownloadPlan(t.Context(), "e1", "n1234a", DownloadPaging{Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (f *planFixture) intent(t *testing.T, id, action string, nums ...int) DownloadIntent {
	t.Helper()
	return DownloadIntent{Confirm: true, Action: action, IntentID: id, PlanID: f.plan(t).PlanID, Chapters: nums}
}

func (f *planFixture) submit(t *testing.T, a DownloadIntent) DownloadReceipt {
	t.Helper()
	r, err := f.RequestDownloads(t.Context(), "e1", "n1234a", a)
	if err != nil {
		t.Fatal(a, err)
	}
	return r
}

func (f *planFixture) publish(t *testing.T, chapters ...InputChapter) PublishResult {
	t.Helper()
	result, err := f.PublishRevision(t.Context(), PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Book", Language: "ja", Chapters: chapters})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func (f *planFixture) fail(t *testing.T, id string) DownloadHistory {
	t.Helper()
	run, _, err := f.ClaimAcquisitionRun(t.Context(), id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.FinishAcquisitionRun(t.Context(), run, "failed", "failed", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	if err := f.FailStagedAttempt(t.Context(), run, "failed"); err != nil {
		t.Fatal(err)
	}
	j := f.plan(t).Jobs[0]
	if j.ID != id || j.FailureID == "" {
		t.Fatal(j)
	}
	return j
}

func TestDownloadPlanSparseOverlapAndIntentReplay(t *testing.T) {
	f := newDownloadPlanTest(t, 1, 3, 5, 9)
	ctx := t.Context()
	f.publish(t, chapter(1, "published"))
	if _, err := f.SetAcquisitionPolicy(ctx, "narou", "n1234a", PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	snap := observedBook(2, 1, 3, 5, 9)
	snap.Chapters[3].Removed = true
	if _, err := f.ApplyWatchInventory(ctx, f.link, "grant", snap); err != nil {
		t.Fatal(err)
	}
	if _, err := f.PlanAcquisitionJob(ctx, DownloadJobInput{Provider: "narou", SourceID: "n1234a", RequestedBy: "watch", MissingChapters: []int{3}, Trigger: "inventory"}); err != nil {
		t.Fatal(err)
	}
	p := f.plan(t)
	if p.Local != 1 || p.Available != 3 || p.Missing != 1 || p.Active != 1 || p.Removed != 1 {
		t.Fatal(p)
	}
	a := f.intent(t, "same", "missing")
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for range 8 {
		wg.Go(func() {
			r, err := f.RequestDownloads(ctx, "e1", "n1234a", a)
			if err != nil || len(r.Jobs) != 1 || r.Active != 1 || r.Present != 1 || r.Unavailable != 1 || r.Queued != 1 {
				t.Error(r, err)
				return
			}
			ids <- r.Jobs[0]
		})
	}
	wg.Wait()
	close(ids)
	id := <-ids
	for other := range ids {
		if other != id {
			t.Fatal(other, id)
		}
	}
	j, err := f.GetDownloadJob(ctx, id)
	if err != nil || !slices.Equal(j.MissingChapters, []int{5}) {
		t.Fatal(j, err)
	}
	if r := f.submit(t, f.intent(t, "other", "all")); r.Active != 2 || r.Queued != 0 {
		t.Fatal(r)
	}
	a.Action = "all"
	if _, err := f.RequestDownloads(ctx, "e1", "n1234a", a); !errors.Is(err, ErrDownloadJobConflict) {
		t.Fatal(err)
	}
	if jobs, err := f.ListDownloadJobs(ctx, "", 20); err != nil || len(jobs) != 2 {
		t.Fatal(jobs, err)
	}
}

func TestDownloadPlanFreshRefreshAndRetainedHistory(t *testing.T) {
	f := newDownloadPlanTest(t, 1)
	ctx := t.Context()
	f.publish(t, chapter(1, "old"))
	previous := ""
	for n := range 12 {
		intent := f.intent(t, fmt.Sprintf("again%d", n), "refresh", 1)
		r := f.submit(t, intent)
		if len(r.Jobs) != 1 || r.Jobs[0] == previous {
			t.Fatal(r)
		}
		previous = r.Jobs[0]
		run, j, err := f.ClaimDispatch(ctx, previous, time.Minute, Dispatch{Scheduled: true})
		if err != nil || !slices.Equal(j.RefreshChapters, []int{1}) {
			t.Fatal(j, err)
		}
		c := chapter(1, "same")
		if _, err := f.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, f.plan(t).Revision, Provenance{RequestSHA256: j.RequestSHA256}); err != nil {
			t.Fatal(err)
		}
		if r := f.submit(t, intent); r.Jobs[0] != previous {
			t.Fatal(r)
		}
	}
	p := f.plan(t)
	if len(p.Jobs) != 10 || len(p.Runs) != 10 || p.NextJobs == "" || p.NextRuns == "" || p.Jobs[0].ID != previous {
		t.Fatal(p)
	}
	f.submit(t, f.intent(t, "still-newer", "refresh", 1))
	next, err := f.DownloadPlan(ctx, "e1", "n1234a", DownloadPaging{Page: 1, JobsBefore: p.NextJobs, RunsBefore: p.NextRuns})
	if err != nil || len(next.Jobs) != 2 || len(next.Runs) != 2 || next.NextJobs != "" || next.NextRuns != "" || next.Jobs[0].ID == p.NextJobs || next.Runs[0].ID == p.NextRuns {
		t.Fatal(next, err)
	}
}

func TestDownloadPlanRetryAfterPartialPublication(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		f := newDownloadPlanTest(t, 1, 4, 7)
		a := f.intent(t, "selected", "selected", 7, 1)
		first := f.submit(t, a)
		failed := f.fail(t, first.Jobs[0])
		f.publish(t, chapter(1, "verified"))
		retry := f.intent(t, "retry", "retry")
		retry.JobID, retry.FailureID = failed.ID, failed.FailureID
		if corrupt {
			path, err := f.layout.blobPath(SHA256([]byte("verified")))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := f.RequestDownloads(t.Context(), "e1", "n1234a", retry); !errors.Is(err, ErrRevisionConflict) {
				t.Fatal(err)
			}
			if p := f.plan(t); len(p.Jobs) != 1 {
				t.Fatal(p)
			}
			continue
		}
		r := f.submit(t, retry)
		if len(r.Jobs) != 1 || r.Present != 1 || r.Queued != 1 {
			t.Fatal(r)
		}
		j, err := f.GetDownloadJob(t.Context(), r.Jobs[0])
		if err != nil || !slices.Equal(j.MissingChapters, []int{7}) {
			t.Fatal(j, err)
		}
		if r2 := f.submit(t, retry); !slices.Equal(r.Jobs, r2.Jobs) {
			t.Fatal(r2)
		}
		retry.IntentID = "another"
		retry.PlanID = f.plan(t).PlanID
		if _, err := f.RequestDownloads(t.Context(), "e1", "n1234a", retry); !errors.Is(err, ErrDownloadJobConflict) {
			t.Fatal(err)
		}
		if p := f.plan(t); p.Jobs[1].FailureID != "" || p.Jobs[1].Reason != "retried" || p.Jobs[1].Status != "failed" {
			t.Fatal(p.Jobs)
		}
	}
}

func TestDownloadPlanStaleAdmission(t *testing.T) {
	for _, scenario := range []string{"before request", "before claim", "before commit", "detach", "pause and resume"} {
		t.Run(scenario, func(t *testing.T) {
			f := newDownloadPlanTest(t, 3)
			ctx := t.Context()
			a := f.intent(t, "select", "selected", 3)
			rebind := func() {
				if _, err := f.db.Exec(`UPDATE import_bindings SET state='revoked' WHERE id='grant';
    INSERT INTO import_bindings(id,namespace,publication_id,edition_id,state,created_by,created_at)
    VALUES('new-grant','release-watcher','pub','e1','active','owner','2026-12-02T00:00:00Z')`); err != nil {
					t.Fatal(err)
				}
			}
			if scenario == "before request" {
				rebind()
				if _, err := f.RequestDownloads(ctx, "e1", "n1234a", a); !errors.Is(err, ErrRevisionConflict) {
					t.Fatal(err)
				}
				return
			}
			id := f.submit(t, a).Jobs[0]
			if scenario == "before claim" {
				rebind()
				if _, _, err := f.ClaimDispatch(ctx, id, time.Minute, Dispatch{Scheduled: true}); !errors.Is(err, ErrDownloadJobConflict) {
					t.Fatal(err)
				}
				if job, err := f.GetDownloadJob(ctx, id); err != nil || job.Attempts != 0 || job.Status != "failed" {
					t.Fatal(job, err)
				}
				return
			}
			run, j, err := f.ClaimDispatch(ctx, id, time.Minute, Dispatch{Scheduled: true})
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "pause and resume" {
				paused, err := f.SetWatchDesired(ctx, f.link, "paused")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.SetWatchDesired(ctx, paused, "active"); err != nil {
					t.Fatal(err)
				}
			} else if scenario == "detach" {
				if _, err := f.SetWatchDesired(ctx, f.link, "detached"); err != nil {
					t.Fatal(err)
				}
			} else {
				rebind()
			}
			c := chapter(3, "no publication")
			if _, err := f.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, "", Provenance{RequestSHA256: j.RequestSHA256}); !errors.Is(err, ErrAcquisitionHeld) {
				t.Fatal(err)
			}
			if src, err := f.Source(ctx, "narou", "n1234a"); err != nil || src.CurrentRevision != "" {
				t.Fatal(src, err)
			}
		})
	}
}

func TestDownloadPlanBatchRollbackAndInput(t *testing.T) {
	nums := make([]int, 111)
	for i := range nums {
		nums[i] = 1 + 3*i
	}
	f := newDownloadPlanTest(t, nums...)
	p, err := f.DownloadPlan(t.Context(), "e1", "n1234a", DownloadPaging{Page: 3})
	if err != nil || p.Pages != 3 || len(p.Chapters) != 11 || p.Chapters[10].Number != 331 {
		t.Fatal(p, err)
	}
	for _, a := range []DownloadIntent{f.intent(t, "bad1", "selected", 2), f.intent(t, "bad2", "refresh", 1), f.intent(t, "bad3", "selected", 1, 1), f.intent(t, "bad4", "all", 2), f.intent(t, "bad5", "remove", 1)} {
		if _, err := f.RequestDownloads(t.Context(), "e1", "n1234a", a); err == nil {
			t.Fatal("accepted", a)
		}
	}
	a := f.intent(t, "all", "all")
	if _, err := f.db.Exec(`CREATE TRIGGER stop_batch BEFORE INSERT ON download_jobs WHEN EXISTS(SELECT 1 FROM download_jobs) BEGIN SELECT RAISE(ABORT,'second batch'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.RequestDownloads(t.Context(), "e1", "n1234a", a); err == nil {
		t.Fatal("did not interrupt")
	}
	if jobs := f.plan(t).Jobs; len(jobs) != 0 {
		t.Fatal(jobs)
	}
	if _, err := f.db.Exec("DROP TRIGGER stop_batch"); err != nil {
		t.Fatal(err)
	}
	r := f.submit(t, a)
	if r.Queued != 111 || len(r.Jobs) != 3 {
		t.Fatal(r)
	}
	for i, n := range []int{50, 50, 11} {
		j, err := f.GetDownloadJob(t.Context(), r.Jobs[i])
		if err != nil || len(j.MissingChapters) != n {
			t.Fatal(j, err)
		}
	}
}

func TestDownloadPlanSeparatesChangedFromMissing(t *testing.T) {
	f := newDownloadPlanTest(t, 1, 3)
	ctx := t.Context()
	f.publish(t, chapter(1, "first"))
	old := f.intent(t, "all1", "all")
	snap := observedBook(2, 1, 3)
	snap.Chapters[0].Title = "edited"
	if _, err := f.ApplyWatchInventory(ctx, f.link, "grant", snap); err != nil {
		t.Fatal(err)
	}
	if _, err := f.RequestDownloads(ctx, "e1", "n1234a", old); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal(err)
	}
	p := f.plan(t)
	if p.Missing != 1 || p.Changed != 1 || p.Chapters[0].Number != 1 || !p.Chapters[0].Changed {
		t.Fatal(p)
	}
	first := f.submit(t, f.intent(t, "only_missing", "missing"))
	second := f.submit(t, f.intent(t, "include_edits", "all"))
	if first.Queued != 1 || first.Present != 1 || second.Active != 1 || second.Queued != 1 {
		t.Fatal(first, second)
	}
	j, err := f.GetDownloadJob(ctx, second.Jobs[0])
	if err != nil || !slices.Equal(j.RefreshChapters, []int{1}) || len(j.MissingChapters) != 0 || len(j.RemoveChapters) != 0 {
		t.Fatal(j, err)
	}
	if _, err := f.SetAcquisitionPolicy(ctx, "narou", "n1234a", "manual", false); err != nil {
		t.Fatal(err)
	}
	if p := f.plan(t); p.State != "paused" || p.PlanID != "" {
		t.Fatal(p)
	}
	if _, _, err := f.ClaimDispatch(ctx, j.ID, time.Minute, Dispatch{Scheduled: true}); !errors.Is(err, ErrAcquisitionHeld) {
		t.Fatal(err)
	}
}

func TestDownloadPlanDoesNotDeduplicateAgainstSkippedWork(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct{ name, action string }{
		{"removed member", "selected"},
		{"restored removal", "selected"},
		{"manual publication", "refresh"},
		{"clean automatic refresh", "refresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDownloadPlanTest(t, 1, 3)
			var old string
			switch tc.name {
			case "removed member":
				old = f.submit(t, f.intent(t, "old", "missing")).Jobs[0]
				snap := observedBook(2, 1, 3)
				snap.Chapters[1].Removed = true
				if _, err := f.ApplyWatchInventory(ctx, f.link, "grant", snap); err != nil {
					t.Fatal(err)
				}
			case "manual publication":
				old = f.submit(t, f.intent(t, "old", "selected", 1)).Jobs[0]
				f.publish(t, chapter(1, "local"))
			default:
				if _, err := f.SetAcquisitionPolicy(ctx, "narou", "n1234a", PolicyAutomatic, true); err != nil {
					t.Fatal(err)
				}
				in := DownloadJobInput{Provider: "narou", SourceID: "n1234a", RequestedBy: "watch", Trigger: "inventory"}
				if tc.name == "restored removal" {
					in.MissingChapters = []int{1}
					in.RemoveChapters = []int{3}
				} else {
					f.publish(t, chapter(1, "local"))
					in.RefreshChapters = []int{1}
				}
				j, err := f.PlanAcquisitionJob(ctx, in)
				if err != nil {
					t.Fatal(err)
				}
				old = j.ID
			}
			fresh := f.intent(t, "new", tc.action, 1)
			r := f.submit(t, fresh)
			if r.Active != 0 || r.Queued != 1 || len(r.Jobs) != 1 || r.Jobs[0] == old {
				t.Fatal(r)
			}
			if _, _, err := f.ClaimDispatch(ctx, old, time.Minute, Dispatch{Scheduled: true}); !errors.Is(err, ErrDownloadJobConflict) {
				t.Fatal(err)
			}
			if replay := f.submit(t, fresh); !slices.Equal(replay.Jobs, r.Jobs) || f.plan(t).Active != 1 {
				t.Fatal(replay)
			}
			_, job, err := f.ClaimDispatch(ctx, r.Jobs[0], time.Minute, Dispatch{Scheduled: true})
			if err != nil || tc.action == "selected" && !slices.Equal(job.MissingChapters, []int{1}) || tc.action == "refresh" && !slices.Equal(job.RefreshChapters, []int{1}) {
				t.Fatal(job, err)
			}
		})
	}
}

func TestDownloadPlanDirectClaimAfterRetry(t *testing.T) {
	f := newDownloadPlanTest(t, 1, 7)
	first := f.submit(t, f.intent(t, "first", "missing"))
	failure := f.fail(t, first.Jobs[0])
	retry := f.intent(t, "retry", "retry")
	retry.JobID, retry.FailureID = failure.ID, failure.FailureID
	receipt := f.submit(t, retry)
	if receipt.Queued != 2 {
		t.Fatal(receipt)
	}
	f.publish(t, chapter(1, "retained"))
	p := f.plan(t)
	if p.Active != 1 || p.Local != 1 {
		t.Fatal(p)
	}
	run, job, err := f.ClaimDispatch(t.Context(), receipt.Jobs[0], time.Minute, Dispatch{ExpectedRevision: &p.Revision})
	if err != nil || !slices.Equal(job.MissingChapters, []int{7}) {
		t.Fatal(job, err)
	}
	// A full staged reply must not replace the byte skipped at claim.
	ch := chapter(7, "fresh")
	wider := []InputChapter{chapter(1, "unexpected"), ch}
	if _, err := f.CommitAcquisition(t.Context(), attemptReceipt(run, ch), wider, nil, p.Revision, Provenance{RequestSHA256: job.RequestSHA256}); !errors.Is(err, ErrRevisionConflict) || f.plan(t).Revision != p.Revision {
		t.Fatal("wider result changed the publication", err)
	}
	if _, err := f.CommitAcquisition(t.Context(), attemptReceipt(run, ch), []InputChapter{ch}, nil, p.Revision, Provenance{RequestSHA256: job.RequestSHA256}); err != nil {
		t.Fatal(err)
	}
	j, err := f.GetDownloadJob(t.Context(), job.ID)
	if err != nil || j.Result == nil || len(j.Result.Chapters) != 2 || j.Result.Chapters[0].SourceSHA256 != SHA256([]byte("retained")) {
		t.Fatal(j, err)
	}
}

func TestDownloadPlanDirectLeaseUnderManualPolicy(t *testing.T) {
	for _, dirty := range []bool{true, false} {
		f := newDownloadPlanTest(t, 3)
		ctx := t.Context()
		f.publish(t, chapter(3, "local"))
		if dirty {
			snap := observedBook(2, 3)
			snap.Chapters[0].Title = "changed"
			if _, err := f.ApplyWatchInventory(ctx, f.link, "grant", snap); err != nil {
				t.Fatal(err)
			}
		}
		j, err := f.PlanAcquisitionJob(ctx, DownloadJobInput{Provider: "narou", SourceID: "n1234a", Trigger: "inventory", RequestedBy: "watch", RefreshChapters: []int{3}})
		if err != nil {
			t.Fatal(err)
		}
		p := f.plan(t)
		if p.Active != 0 || p.Policy.Mode != "manual" {
			t.Fatal(p)
		}
		if _, _, err := f.ClaimDispatch(ctx, j.ID, time.Minute, Dispatch{ExpectedRevision: &p.Revision}); err != nil {
			t.Fatal(err)
		}
		a := f.intent(t, "overlap", "refresh", 3)
		r, err := f.RequestDownloads(ctx, "e1", "n1234a", a)
		if !dirty && errors.Is(err, ErrJobBusy) {
			continue
		}
		if err != nil || r.Queued != 0 || r.Active != 1 || f.plan(t).Jobs[0].Status != "running" {
			t.Fatal(r, err)
		}
	}
}

func TestDownloadPlanChangedOutstandingAtClaim(t *testing.T) {
	for _, action := range []string{"all", "selected", "retry", "refresh"} {
		t.Run(action, func(t *testing.T) {
			f := newDownloadPlanTest(t, 1, 7)
			ctx := t.Context()
			f.publish(t, chapter(1, "local"))
			snap := observedBook(2, 1, 7)
			snap.Chapters[0].Title = "changed"
			if _, err := f.ApplyWatchInventory(ctx, f.link, "grant", snap); err != nil {
				t.Fatal(err)
			}
			a := f.intent(t, "request", action)
			switch action {
			case "selected":
				a.Chapters = []int{1, 7}
			case "refresh":
				a.Chapters = []int{1}
			case "retry":
				failed := f.fail(t, f.submit(t, f.intent(t, "original", "all")).Jobs[0])
				a.JobID, a.FailureID = failed.ID, failed.FailureID
			}
			id := f.submit(t, a).Jobs[0]
			other, err := f.PlanAcquisitionJob(ctx, DownloadJobInput{Provider: "narou", SourceID: "n1234a", Trigger: "event", RequestedBy: "watch", RefreshChapters: []int{1}})
			if err != nil {
				t.Fatal(err)
			}
			base := f.plan(t).Revision
			run, j, err := f.ClaimDispatch(ctx, other.ID, time.Minute, Dispatch{ExpectedRevision: &base})
			if err != nil {
				t.Fatal(err)
			}
			c := chapter(1, "fresh")
			if _, err := f.CommitAcquisition(ctx, attemptReceipt(run, c), []InputChapter{c}, nil, base, Provenance{RequestSHA256: j.RequestSHA256}); err != nil {
				t.Fatal(err)
			}
			p := f.plan(t)
			_, j, err = f.ClaimDispatch(ctx, id, time.Minute, Dispatch{Scheduled: true, ExpectedRevision: &p.Revision})
			if err != nil || p.Active != 1 || p.Chapters[0].Changed {
				t.Fatal(p, j, err)
			}
			if action == "refresh" {
				if !p.Chapters[0].Active || !slices.Equal(j.RefreshChapters, []int{1}) {
					t.Fatal(p, j)
				}
			} else if p.Chapters[0].Active || len(j.RefreshChapters) != 0 || !slices.Equal(j.MissingChapters, []int{7}) {
				t.Fatal(p, j)
			}
		})
	}
}

func TestDownloadPlanExpiredLeaseRequiresRecovery(t *testing.T) {
	f := newDownloadPlanTest(t, 1)
	ctx := t.Context()
	id := f.submit(t, f.intent(t, "old", "missing")).Jobs[0]
	if _, err := f.db.Exec("UPDATE download_jobs SET attempts=max_attempts-1 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.ClaimDispatch(ctx, id, -time.Minute, Dispatch{Scheduled: true}); err != nil {
		t.Fatal(err)
	}
	a := f.intent(t, "new", "selected", 1)
	if _, err := f.RequestDownloads(ctx, "e1", "n1234a", a); !errors.Is(err, ErrJobBusy) {
		t.Fatal("accepted expired overlap", err)
	}
	if p := f.plan(t); p.Active != 0 || p.Jobs[0].Reason != "recovery_pending" {
		t.Fatal(p)
	}
	if n, err := f.RecoverStaleRuns(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if r := f.submit(t, a); r.Queued != 1 || len(r.Jobs) != 1 || r.Jobs[0] == id {
		t.Fatal(r)
	}
}

func TestDownloadPlanLegacyCompletionRequiresPublishedReceipt(t *testing.T) {
	f := newDownloadPlanTest(t, 7)
	ctx := t.Context()
	before := f.publish(t, chapter(7, "old"))
	id := f.submit(t, f.intent(t, "request", "refresh", 7)).Jobs[0]
	run, _, err := f.ClaimAcquisitionRun(ctx, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.FinishAcquisitionRun(ctx, run, "failed", "interrupted", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	inline := DownloadJobResultInput{Status: "completed", Chapters: []DownloadChapterInput{{Number: 7, Text: []byte("fresh")}}}
	for _, in := range []DownloadJobResultInput{{Status: "completed"}, {Status: "failed", Error: "late"}, inline} {
		if _, err := f.SubmitDownloadJobResult(ctx, id, in); !errors.Is(err, ErrDownloadJobConflict) {
			t.Fatal("unleased result", in, err)
		}
	}
	if p := f.plan(t); p.Revision != before.RevisionID || p.Jobs[0].Status != "queued" {
		t.Fatal(p)
	}
	run, j, err := f.ClaimAcquisitionRun(ctx, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ch := chapter(7, "fresh")
	receipt := attemptReceipt(run, ch)
	if err := f.FinishAcquisitionRun(ctx, run, "completed", "", "", "", "", &receipt.Result, ""); !errors.Is(err, ErrDownloadJobConflict) {
		t.Fatal("no publication", err)
	}
	pub, err := f.CommitAcquisition(ctx, receipt, []InputChapter{ch}, nil, before.RevisionID, Provenance{RequestSHA256: j.RequestSHA256})
	if err != nil {
		t.Fatal(err)
	}
	if replay, err := f.SubmitDownloadJobResult(ctx, id, inline); err != nil || replay.PublishedRevision != pub.RevisionID {
		t.Fatal(replay, err)
	}
	inline.Chapters[0].Text = []byte("different")
	if _, err := f.SubmitDownloadJobResult(ctx, id, inline); !errors.Is(err, ErrDownloadJobConflict) {
		t.Fatal(err)
	}
}

func TestDownloadPlanPreservesTerminalFailure(t *testing.T) {
	f := newDownloadPlanTest(t, 1)
	ctx := t.Context()
	id := f.submit(t, f.intent(t, "initial", "missing")).Jobs[0]
	if _, err := f.db.Exec("UPDATE download_jobs SET attempts=max_attempts-1 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	run, _, err := f.ClaimAcquisitionRun(ctx, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.FinishAcquisitionRun(ctx, run, "failed", "exhausted", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	failure := f.plan(t).Jobs[0]
	retry := f.intent(t, "again", "retry")
	retry.JobID, retry.FailureID = id, failure.FailureID
	f.submit(t, retry)
	if err := f.FailStagedAttempt(ctx, run, "late"); !errors.Is(err, ErrRunStale) {
		t.Fatal(err)
	}
	if _, err := f.ResetDownloadJob(ctx, id); !errors.Is(err, ErrDownloadJobConflict) {
		t.Fatal(err)
	}
	if p := f.plan(t); len(p.Jobs) != 2 || p.Jobs[1].Status != "failed" || p.Jobs[1].FailureID != "" || p.Active != 1 {
		t.Fatal(p)
	}
}

func TestDownloadPlanEventCannotUndoConfirmedRemoval(t *testing.T) {
	for _, eventFirst := range []bool{true, false} {
		for _, scheduled := range []bool{true, false} {
			f := newDownloadPlanTest(t, 1, 7)
			ctx := t.Context()
			old := f.submit(t, f.intent(t, "old", "missing")).Jobs[0]
			update := func(g int, removed bool) {
				n, err := f.UpsertRemoteChapters(ctx, "narou", "n1234a", []RemoteChapterUpdate{{Number: 7, ReleaseID: "N1234A/7", Removed: removed, ObservedAt: FormatInstant(observedBook(g).ObservedAt)}})
				if n != 1 || err != nil {
					t.Fatal(n, err)
				}
			}
			if eventFirst {
				update(2, true)
			}
			d, err := f.ApplyWatchInventory(ctx, f.link, "grant", observedBook(3, 1))
			if err != nil || eventFirst && len(d.Removed) != 0 {
				t.Fatal(d, err)
			}
			update(4, false)
			p := f.plan(t)
			if p.Active != 0 || p.Available != 1 || p.Removed != 1 || p.Missing != 1 {
				t.Fatal(p)
			}
			if _, err := f.RequestDownloads(ctx, "e1", "n1234a", f.intent(t, "invalid", "selected", 7)); !errors.Is(err, ErrRevisionConflict) {
				t.Fatal(err)
			}
			if r := f.submit(t, f.intent(t, "one", "selected", 1)); r.Queued != 1 {
				t.Fatal(r)
			}
			if _, _, err := f.ClaimDispatch(ctx, old, time.Minute, Dispatch{Scheduled: scheduled}); !errors.Is(err, ErrDownloadJobConflict) {
				t.Fatal(err)
			}
			if _, err := f.ApplyWatchInventory(ctx, d.Link, "grant", observedBook(5, 1, 7)); err != nil {
				t.Fatal(err)
			}
			if r := f.submit(t, f.intent(t, "restored", "selected", 7)); r.Queued != 1 {
				t.Fatal(r)
			}
		}
	}
}
