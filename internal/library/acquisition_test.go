package library

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestStaleRunCannotReopenCompletedJob(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nrun", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	job, err := st.CreateAcquisitionJob(ctx, DownloadJobInput{
		Provider: "narou", SourceID: "nrun", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	runA, _, err := st.ClaimAcquisitionRun(ctx, job.ID, -time.Second)
	if err != nil {
		t.Fatalf("claim A: %v", err)
	}
	if n, err := st.RecoverStaleRuns(ctx); err != nil || n != 1 {
		t.Fatalf("recover = %d %v", n, err)
	}
	runB, _, err := st.ClaimAcquisitionRun(ctx, job.ID, time.Minute)
	if err != nil {
		t.Fatalf("claim B: %v", err)
	}
	view := &DownloadJobResultView{Status: "completed", Chapters: []DownloadJobChapter{}}
	if err := st.FinishAcquisitionRun(ctx, runB, "completed", "", "", "", "rev", view, "hash"); err != nil {
		t.Fatalf("finish B: %v", err)
	}
	if err := st.FinishAcquisitionRun(ctx, runA, "failed", "late failure", "", "", "", nil, ""); !errors.Is(err, ErrRunStale) {
		t.Fatalf("finish stale A error = %v, want ErrRunStale", err)
	}
	final, err := st.GetDownloadJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if final.Status != "completed" {
		t.Fatalf("job status = %q, want completed", final.Status)
	}
}

func TestRecoveryDoesNotReopenCompletedJob(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nrun2", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	job, err := st.CreateAcquisitionJob(ctx, DownloadJobInput{
		Provider: "narou", SourceID: "nrun2", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	run, _, err := st.ClaimAcquisitionRun(ctx, job.ID, time.Minute)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	view := &DownloadJobResultView{Status: "completed", Chapters: []DownloadJobChapter{}}
	if err := st.FinishAcquisitionRun(ctx, run, "completed", "", "", "", "rev", view, "hash"); err != nil {
		t.Fatalf("finish: %v", err)
	}
	// A legacy/racing run row that expired later must not requeue the job.
	if _, err := db.DB().Exec(`INSERT INTO acquisition_runs
		(id, job_id, provider, source_id, status, attempt, lease_until, started_at)
		VALUES ('stale-run', ?, 'narou', 'nrun2', 'running', 2, ?, ?)`,
		job.ID, "2000-01-01T00:00:00Z", "2000-01-01T00:00:00Z"); err != nil {
		t.Fatalf("insert stale run: %v", err)
	}
	if _, err := st.RecoverStaleRuns(ctx); err != nil {
		t.Fatalf("recover: %v", err)
	}
	final, err := st.GetDownloadJob(ctx, job.ID)
	if err != nil || final.Status != "completed" {
		t.Fatalf("job after recovery = %+v %v", final, err)
	}
}

// TestPublishAcquisitionRemovalSupersededByReAdd proves the removal
// tombstone is re-verified inside the publication transaction: a chapter
// re-added remotely after the caller's inventory snapshot aborts the
// publication with ErrRevisionConflict instead of deleting the re-added
// chapter. Pre-fix, the stale snapshot published straight through.
func TestPublishAcquisitionRemovalSupersededByReAdd(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nsupe", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	base, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nsupe", Language: "ja", Title: "t",
		Chapters: []InputChapter{
			{Number: 1, Text: []byte("one")},
			{Number: 2, Text: []byte("two")},
		},
	})
	if err != nil {
		t.Fatalf("base publish: %v", err)
	}
	// Chapter 1 is tombstoned remotely: the engine snapshots this state and
	// schedules its removal...
	if _, err := st.UpsertRemoteChapters(ctx, "narou", "nsupe", []RemoteChapterUpdate{
		{Number: 1, Removed: true},
	}); err != nil {
		t.Fatalf("tombstone: %v", err)
	}
	// ...but a later event re-adds chapter 1 before the removal publishes.
	if _, err := st.UpsertRemoteChapters(ctx, "narou", "nsupe", []RemoteChapterUpdate{
		{Number: 1, Removed: false},
	}); err != nil {
		t.Fatalf("re-add: %v", err)
	}
	// The stale-snapshot removal must abort instead of dropping chapter 1.
	_, err = st.PublishAcquisitionRevision(ctx, "narou", "nsupe",
		[]InputChapter{{Number: 2, Text: []byte("two v2")}}, []int{1}, base.RevisionID, Provenance{})
	if !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("superseded removal publish err = %v, want ErrRevisionConflict", err)
	}
	src, err := st.Source(ctx, "narou", "nsupe")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision != base.RevisionID {
		t.Fatalf("current revision moved to %q, want it held at %q", src.CurrentRevision, base.RevisionID)
	}
	// Chapter 1 survived the aborted publication.
	if _, _, err := st.ReadChapter(ctx, "narou", "nsupe", src.CurrentRevision, 1); err != nil {
		t.Fatalf("chapter 1 must survive the aborted publication: %v", err)
	}
	// A removal whose tombstone is still in force publishes normally.
	if _, err := st.UpsertRemoteChapters(ctx, "narou", "nsupe", []RemoteChapterUpdate{
		{Number: 1, Removed: true},
	}); err != nil {
		t.Fatalf("tombstone 2: %v", err)
	}
	if _, err := st.PublishAcquisitionRevision(ctx, "narou", "nsupe",
		[]InputChapter{{Number: 2, Text: []byte("two")}}, []int{1}, base.RevisionID, Provenance{}); err != nil {
		t.Fatalf("legitimate removal publish: %v", err)
	}
}
