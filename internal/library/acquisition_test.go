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
