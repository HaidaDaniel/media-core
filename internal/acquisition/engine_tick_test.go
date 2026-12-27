package acquisition

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestScheduleManualAndExplicit(t *testing.T) {
	ctx := t.Context()
	d := &fakeDownloader{}
	e, lib, _ := newEngineTest(t, d)
	seedSource(t, lib, "nsync")
	ev := watchEvent("man", "release.added", 1, 7)
	plan, err := e.PlanEvents(ctx, []importer.Event{ev})
	if err != nil || plan.Queued != 1 {
		t.Fatal(plan, err)
	}
	id := plan.Events[0].JobID
	for range 2 {
		drain, err := e.RunScheduled(ctx, 1)
		if err != nil || drain.Summary.Attempted != 0 || len(d.requested()) != 0 {
			t.Fatal(drain, err)
		}
	}
	for range 2 {
		r, err := e.RunJob(ctx, id)
		if err != nil || r.Job.Status != "completed" || len(d.requested()) != 1 {
			t.Fatal(r, err)
		}
	}
	manual, err := lib.CreateDownloadJob(ctx, "narou", "nsync", []int{8}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	drain, err := e.RunScheduled(ctx, 1)
	if err != nil || len(drain.Runs) != 1 || drain.Runs[0].Job.ID != manual.ID || len(d.requested()) != 2 {
		t.Fatal(drain, err)
	}
}

func TestScheduleSourceRotationAndHolds(t *testing.T) {
	d := &fakeDownloader{fail: "broken fixture"}
	e, lib, _ := newEngineTest(t, d)
	ctx := t.Context()
	for _, source := range []string{"npaused", "none", "ntwo"} {
		seedSource(t, lib, source)
		if _, err := lib.SetAcquisitionPolicy(ctx, "narou", source, library.PolicyManual, source != "npaused"); err != nil {
			t.Fatal(err)
		}
		if _, err := lib.CreateDownloadJob(ctx, "narou", source, []int{1}, "owner"); err != nil {
			t.Fatal(err)
		}
	}
	first, err := e.RunScheduled(ctx, 1)
	if err != nil || first.Summary.Attempted != 1 || first.Summary.Failed != 1 || len(d.requested()) != 1 {
		t.Fatal(first, err)
	}
	d.fail = ""
	second, err := e.RunScheduled(ctx, 1)
	if err != nil || len(second.Runs) != 1 || second.Runs[0].Job.SourceID != "ntwo" || len(d.requested()) != 2 {
		t.Fatal(second, err)
	}
	third, err := e.RunScheduled(ctx, 20)
	if err != nil || len(third.Runs) != 1 || third.Runs[0].Job.SourceID != "none" || third.Runs[0].Job.Attempts != 2 || len(d.requested()) != 3 {
		t.Fatal(third, err)
	}
}

func TestScheduleStaleAttemptCannotPublish(t *testing.T) {
	for _, kind := range []string{"policy", "lease", "recovered", "same_bytes"} {
		t.Run(kind, func(t *testing.T) {
			d := &fakeDownloader{}
			e, lib, _ := newEngineTest(t, d)
			ctx := t.Context()
			seedSource(t, lib, "nsync")
			old := publishChapters(t, lib, "nsync", map[int]string{1: "chapter 1\n"})
			if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyAutomatic, true); err != nil {
				t.Fatal(err)
			}
			num := 2
			if kind == "same_bytes" {
				num = 1
			}
			plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("change", "release.updated", num)})
			if err != nil || plan.Queued != 1 || len(d.requested()) != 0 {
				t.Fatal(plan, err)
			}
			d.before = func() {
				if kind == "policy" || kind == "same_bytes" {
					_, err := lib.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyManual, true)
					if err != nil {
						t.Fatal(err)
					}
				}
				if kind == "recovered" {
					if n, err := lib.RecoverStaleRuns(ctx); err != nil || n != 1 {
						t.Fatal(n, err)
					}
				}
			}
			if kind == "lease" || kind == "recovered" {
				e.lease = -time.Second
			}
			out, err := e.RunScheduled(ctx, 1)
			if err != nil || out.Summary.Attempted != 1 || out.Summary.Failed != 1 {
				t.Fatal(out, err)
			}
			src, err := lib.Source(ctx, "narou", "nsync")
			if err != nil || src.CurrentRevision != old {
				t.Fatal(src, err)
			}
			job, err := lib.GetDownloadJob(ctx, plan.Events[0].JobID)
			if err != nil || job.Status != "queued" || job.PublishedRevision != "" || job.Attempts != 1 {
				t.Fatal(job, err)
			}
			if kind == "policy" || kind == "same_bytes" {
				if _, _, err = lib.ClaimDispatch(ctx, job.ID, time.Minute, library.Dispatch{Scheduled: true}); !errors.Is(err, library.ErrAcquisitionHeld) {
					t.Fatal(err)
				}
				d.before = nil
				r, err := e.RunJob(ctx, job.ID)
				if err != nil || r.Job.Status != "completed" || r.Job.Attempts != 2 {
					t.Fatal(r, err)
				}
			}
		})
	}
}

func TestScheduleRecognizesInterruptedLegacyPublication(t *testing.T) {
	ctx := t.Context()
	d := &fakeDownloader{}
	e, lib, _ := newEngineTest(t, d)
	seedSource(t, lib, "nsync")
	job, err := lib.CreateDownloadJob(ctx, "narou", "nsync", []int{3}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := lib.ClaimAcquisitionRun(ctx, job.ID, -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the old gap: immutable revision committed, no job finish.
	pub, err := lib.PublishAcquisitionRevision(ctx, "narou", "nsync", []library.InputChapter{{Number: 3, Text: []byte("kept")}}, nil, "", library.Provenance{
		RequestSHA256: job.RequestSHA256, Downloader: "narou-text-downloader", Publisher: "media-core-acquisition", FetchedAt: run.StartedAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := e.Recover(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	for range 2 {
		result, err := e.RunJob(ctx, job.ID)
		if err != nil || result.Job.Status != "completed" || result.Job.Attempts != 1 || result.Revision != pub.RevisionID || result.Job.Result == nil || len(result.Job.Result.Chapters) != 1 ||
			result.Job.Result.Chapters[0].SourceSHA256 != library.SHA256([]byte("kept")) || len(d.requested()) != 0 {
			t.Fatal(result, err)
		}
	}
}

type selectiveDownloader struct{ *fakeDownloader }

func (d selectiveDownloader) AllowsText(provider, id string) bool { return id == "nallowed" }

func TestScheduleSkipsPageOfBlockedSources(t *testing.T) {
	d := selectiveDownloader{&fakeDownloader{}}
	e, lib, _ := newEngineTest(t, d)
	ctx := t.Context()
	for i := range 67 {
		id := "nblocked" + itoa(i)
		if i == 66 {
			id = "nallowed"
		}
		seedSource(t, lib, id)
		if _, err := lib.CreateDownloadJob(ctx, "narou", id, []int{3}, "owner"); err != nil {
			t.Fatal(err)
		}
	}
	out, err := e.RunScheduled(ctx, 1)
	if err != nil || out.Summary.Attempted != 1 || out.Summary.Held != 66 || len(out.Summary.Issues) != 20 ||
		len(d.requested()) != 1 || len(out.Runs) != 1 || out.Runs[0].Job.SourceID != "nallowed" {
		t.Fatal(out.Summary, err)
	}
}

func TestScheduleExplicitIntentOnExistingRequest(t *testing.T) {
	for _, trigger := range []string{"manual", "baseline"} {
		t.Run(trigger, func(t *testing.T) {
			ctx := t.Context()
			d := &fakeDownloader{}
			e, lib, _ := newEngineTest(t, d)
			seedSource(t, lib, "nsync")
			plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("first", "release.added", 1)})
			if err != nil || plan.Queued != 1 {
				t.Fatal(plan, err)
			}
			j, err := lib.CreateAcquisitionJob(ctx, library.DownloadJobInput{Provider: "narou", SourceID: "nsync", MissingChapters: []int{1}, RequestedBy: "owner", Trigger: trigger})
			if err != nil || j.Trigger != trigger || j.RequestedBy != "owner" || j.ID != plan.Events[0].JobID {
				t.Fatal(j, err)
			}
			for i := range 2 {
				if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Attempted != 1-i || len(d.requested()) != 1 {
					t.Fatal(r, d.requested(), err)
				}
			}
		})
	}
}

func TestScheduleEventCannotResetFailure(t *testing.T) {
	ctx := t.Context()
	d := &fakeDownloader{fail: "fixture failure"}
	e, lib, _ := newEngineTest(t, d)
	seedSource(t, lib, "nsync")
	j, err := lib.CreateAcquisitionJob(ctx, library.DownloadJobInput{Provider: "narou", SourceID: "nsync", MissingChapters: []int{1}, RequestedBy: "owner", Trigger: "manual", MaxAttempts: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Failed != 1 {
		t.Fatal(r, err)
	}
	d.fail = ""
	if p, err := e.PlanEvents(ctx, []importer.Event{watchEvent("first", "release.added", 1)}); err != nil || p.Ignored != 1 {
		t.Fatal(p, err)
	}
	if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Attempted != 0 || len(d.requested()) != 1 {
		t.Fatal(r, err)
	}
	if got, err := lib.GetDownloadJob(ctx, j.ID); err != nil || got.Status != "failed" || got.Attempts != 1 {
		t.Fatal(got, err)
	}
}

func TestScheduleOverlappingRequests(t *testing.T) {
	for _, kind := range []string{"batch", "removed", "overlap"} {
		t.Run(kind, func(t *testing.T) {
			ctx := t.Context()
			d := &fakeDownloader{}
			e, lib, _ := newEngineTest(t, d)
			seedSource(t, lib, "nsync")
			if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyAutomatic, true); err != nil {
				t.Fatal(err)
			}
			second := watchEvent("second", "release.added", 2)
			if kind == "removed" {
				second = watchEvent("second", "release.removed", 1)
			}
			plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("first", "release.added", 1), second})
			if err != nil {
				t.Fatal(err)
			}
			if kind == "overlap" {
				if _, err := lib.CreateDownloadJob(ctx, "narou", "nsync", []int{1, 7}, "owner"); err != nil {
					t.Fatal(err)
				}
			}
			for range 3 {
				if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Failed != 0 {
					t.Fatal(r, err)
				}
			}
			old, err := lib.GetDownloadJob(ctx, plan.Events[0].JobID)
			if err != nil || old.Attempts != 0 {
				t.Fatal(old, err)
			}
			if kind == "removed" {
				if len(d.requested()) != 0 || old.Status != "failed" || old.LastError != library.SupersededJob {
					t.Fatal(old, d.requested())
				}
				if _, err := e.PlanEvents(ctx, []importer.Event{watchEvent("return", "release.added", 1)}); err != nil {
					t.Fatal(err)
				}
				if r, err := e.RunScheduled(ctx, 1); err != nil || len(r.Runs) != 1 || len(d.requested()) != 1 {
					t.Fatal(r, err)
				}
				return
			}
			if old.Status != "completed" || old.Result == nil || len(old.Result.Chapters) != 1 || old.Result.Chapters[0].Number != 1 {
				t.Fatal(old)
			}
			got := d.requested()
			if kind == "overlap" {
				if len(got) != 2 || len(got[0]) != 2 || got[0][0] != 1 || got[0][1] != 7 || len(got[1]) != 1 || got[1][0] != 2 {
					t.Fatal(got)
				}
			} else if len(got) != 1 || len(got[0]) != 2 || got[0][0] != 1 || got[0][1] != 2 {
				t.Fatal(got)
			}
		})
	}
}

func TestScheduleRecoveredRefreshPreservesLaterEdit(t *testing.T) {
	for _, newer := range []bool{false, true} {
		ctx := t.Context()
		d := &fakeDownloader{}
		e, lib, _ := newEngineTest(t, d)
		seedSource(t, lib, "nsync")
		if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyAutomatic, true); err != nil {
			t.Fatal(err)
		}
		base := publishChapters(t, lib, "nsync", map[int]string{1: "before"})
		plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("update", "release.updated", 1)})
		if err != nil {
			t.Fatal(err)
		}
		run, j, err := lib.ClaimAcquisitionRun(ctx, plan.Events[0].JobID, -time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lib.PublishAcquisitionRevision(ctx, "narou", "nsync", []library.InputChapter{{Number: 1, Text: []byte("changed")}}, nil, base, library.Provenance{RequestSHA256: j.RequestSHA256, FetchedAt: run.StartedAt}); err != nil {
			t.Fatal(err)
		}
		if newer {
			if _, err := lib.UpsertRemoteChapters(ctx, "narou", "nsync", []library.RemoteChapterUpdate{{Number: 1, Dirty: true}}); err != nil {
				t.Fatal(err)
			}
		}
		if n, err := e.Recover(ctx); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		if _, err := e.PlanEvents(ctx, []importer.Event{watchEvent("next", "release.added", 2)}); err != nil {
			t.Fatal(err)
		}
		if r, err := e.RunScheduled(ctx, 1); err != nil || len(r.Runs) != 1 || len(d.requested()) != 1 {
			t.Fatal(r, err)
		}
		got := d.requested()[0]
		if newer && (len(got) != 2 || got[0] != 1 || got[1] != 2) || !newer && (len(got) != 1 || got[0] != 2) {
			t.Fatal(newer, got)
		}
	}
}

func TestScheduleHistoricalIntegrity(t *testing.T) {
	for _, kind := range []string{"missing", "corrupt", "intact"} {
		t.Run(kind, func(t *testing.T) {
			ctx := t.Context()
			d := &fakeDownloader{texts: map[int]string{1: "old"}}
			e, l, root := newEngineTest(t, d)
			seedSource(t, l, "nsync")
			old := publishChapters(t, l, "nsync", map[int]string{1: "old"})
			current := publishChapters(t, l, "nsync", map[int]string{1: "safe"})
			h := library.SHA256([]byte("old"))
			path := filepath.Join(root, "blobs", h[:2], h)
			switch kind {
			case "missing":
				if err := os.Rename(path, path+".offline"); err != nil {
					t.Fatal(err)
				}
			case "corrupt":
				if err := os.WriteFile(path, []byte("unverified"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			j, err := l.CreateAcquisitionJob(ctx, library.DownloadJobInput{Provider: "narou", SourceID: "nsync", RefreshChapters: []int{1}, Trigger: "manual", RequestedBy: "owner"})
			if err != nil {
				t.Fatal(err)
			}
			r, err := e.RunScheduled(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			got, err := l.GetDownloadJob(ctx, j.ID)
			if err != nil {
				t.Fatal(err)
			}
			src, err := l.Source(ctx, "narou", "nsync")
			if err != nil {
				t.Fatal(err)
			}
			data, _, readErr := l.ReadChapter(ctx, "narou", "nsync", src.CurrentRevision, 1)
			if kind == "intact" {
				if len(r.Runs) != 1 || src.CurrentRevision != old || got.Status != "completed" {
					t.Fatal(r, src, got)
				}
			} else if r.Summary.Failed != 1 || src.CurrentRevision != current || got.Status == "completed" {
				t.Fatal(r, src, got)
			}
			if readErr != nil || (got.Status == "completed" && string(data) != "old") || (got.Status != "completed" && src.CurrentRevision != current) {
				t.Fatal("guarded publication selected an unreadable historical revision")
			}
		})
	}
}
func TestScheduleDoesNotAdoptRejectedProvenance(t *testing.T) {
	ctx := t.Context()
	d := &fakeDownloader{texts: map[int]string{1: "same"}}
	e, l, root := newEngineTest(t, d)
	seedSource(t, l, "nsync")
	_, err := l.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyAutomatic, true)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("first", "release.added", 1)})
	if err != nil {
		t.Fatal(err)
	}
	first, err := l.GetDownloadJob(ctx, plan.Events[0].JobID)
	if err != nil {
		t.Fatal(err)
	}
	d.before = func() {
		if _, err := l.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyManual, true); err != nil {
			t.Fatal(err)
		}
	}
	r, err := e.RunScheduled(ctx, 1)
	if err != nil || r.Summary.Failed != 1 {
		t.Fatal(r, err)
	}
	d.before = nil
	second, err := l.CreateAcquisitionJob(ctx, library.DownloadJobInput{Provider: "narou", SourceID: "nsync", RefreshChapters: []int{1}, Trigger: "manual", RequestedBy: "owner"})
	if err != nil || first.RequestSHA256 == second.RequestSHA256 {
		t.Fatal(err)
	}
	r, err = e.RunScheduled(ctx, 1)
	if err != nil || len(r.Runs) != 1 || r.Runs[0].Job.ID != second.ID {
		t.Fatal(r, err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "sources", "narou", "nsync", "revisions", r.Runs[0].Revision, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p library.Provenance
	if err = json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if p.RequestSHA256 != second.RequestSHA256 {
		t.Fatal("publication adopted rejected attempt's provenance")
	}
}

func TestScheduleNeverTurnsFetchIntoRemoval(t *testing.T) {
	for _, restore := range []bool{false, true} {
		ctx := t.Context()
		d := &fakeDownloader{texts: map[int]string{1: "obsolete"}}
		e, lib, _ := newEngineTest(t, d)
		seedSource(t, lib, "nsync")
		base := publishChapters(t, lib, "nsync", map[int]string{1: "keep", 2: "kept too"})
		j, err := lib.CreateAcquisitionJob(ctx, library.DownloadJobInput{Provider: "narou", SourceID: "nsync", RefreshChapters: []int{1}, Trigger: "manual", RequestedBy: "reader"})
		if err != nil {
			t.Fatal(err)
		}
		var removal string
		d.before = func() {
			events := []importer.Event{watchEvent("removed", "release.removed", 1)}
			if restore {
				events = append(events, watchEvent("restored", "release.added", 1))
			}
			plan, err := e.PlanEvents(ctx, events)
			if err != nil || plan.Queued != 1 {
				t.Fatal(plan, err)
			}
			removal = plan.Events[0].JobID
		}
		if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Failed != 1 {
			t.Fatal(r, err)
		}
		if after, ns, err := lib.CurrentRevisionNumbers(ctx, "narou", "nsync"); err != nil || len(ns) != 2 || after != base {
			t.Fatal(after, ns, err)
		}
		if got, err := lib.GetDownloadJob(ctx, removal); err != nil || got.Status != "queued" || got.Attempts != 0 {
			t.Fatal(got, err)
		}
		if got, err := lib.GetDownloadJob(ctx, j.ID); err != nil || got.Result != nil {
			t.Fatal(got, err)
		}
		d.before = nil
		d.texts[1] = "fresh"
		r, err := e.RunScheduled(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !restore {
			if len(d.requested()) != 1 || r.Summary.Attempted != 0 {
				t.Fatal(r, d.requested())
			}
		} else {
			if len(r.Runs) != 1 || r.Runs[0].Job.ID != j.ID {
				t.Fatal(r)
			}
			data, _, err := lib.ReadChapter(ctx, "narou", "nsync", r.Runs[0].Revision, 1)
			if err != nil || string(data) != "fresh" {
				t.Fatal(string(data), err)
			}
		}
	}
}

func TestSchedulePartialOverlapAllowsExactReplay(t *testing.T) {
	ctx := t.Context()
	d := &fakeDownloader{}
	e, lib, _ := newEngineTest(t, d)
	seedSource(t, lib, "nsync")
	publishChapters(t, lib, "nsync", map[int]string{1: "old"})
	j, err := lib.CreateDownloadJob(ctx, "narou", "nsync", []int{1, 2}, "reader")
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.RunScheduled(ctx, 1)
	if err != nil || len(r.Runs) != 1 || len(d.requested()) != 1 || len(d.requested()[0]) != 1 || d.requested()[0][0] != 2 {
		t.Fatal(r, err)
	}
	got := r.Runs[0].Job
	if got.ID != j.ID || got.Result == nil || len(got.Result.Chapters) != 2 {
		t.Fatal(got)
	}
	replay := library.DownloadJobResultInput{Status: "completed", Chapters: []library.DownloadChapterInput{{Number: 1, Text: []byte("old")}, {Number: 2, Text: []byte("chapter 2\n")}}}
	if _, err := lib.SubmitDownloadJobResult(ctx, j.ID, replay); err != nil {
		t.Fatal(err)
	}
	replay.Chapters = replay.Chapters[1:]
	if _, err := lib.SubmitDownloadJobResult(ctx, j.ID, replay); !errors.Is(err, library.ErrDownloadJobConflict) {
		t.Fatal(err)
	}
}

func TestScheduleRetainsUnappliedEditAcrossRemoval(t *testing.T) {
	for _, duringFetch := range []bool{false, true} {
		ctx := t.Context()
		d := &fakeDownloader{texts: map[int]string{1: "fresh"}}
		e, lib, _ := newEngineTest(t, d)
		seedSource(t, lib, "nsync")
		base := publishChapters(t, lib, "nsync", map[int]string{1: "before", 2: "keep"})
		if _, err := lib.SetAcquisitionPolicy(ctx, "narou", "nsync", library.PolicyAutomatic, true); err != nil {
			t.Fatal(err)
		}
		plan, err := e.PlanEvents(ctx, []importer.Event{watchEvent("change", "release.updated", 1)})
		if err != nil || plan.Queued != 1 {
			t.Fatal(plan, err)
		}
		cycle := func() {
			if _, err := e.PlanEvents(ctx, []importer.Event{watchEvent("removed", "release.removed", 1), watchEvent("restored", "release.added", 1)}); err != nil {
				t.Fatal(err)
			}
		}
		if duringFetch {
			d.before = cycle
			d.texts[1] = "obsolete"
		} else {
			cycle()
		}
		for range 4 {
			if r, err := e.RunScheduled(ctx, 1); err != nil || r.Summary.Attempted > 1 {
				t.Fatal(r, err)
			}
			d.before = nil
			d.texts[1] = "fresh"
		}
		rev, _, err := lib.CurrentRevisionNumbers(ctx, "narou", "nsync")
		if err != nil || rev == base {
			t.Fatal(rev, err)
		}
		if data, _, err := lib.ReadChapter(ctx, "narou", "nsync", rev, 1); err != nil || string(data) != "fresh" {
			t.Fatal(string(data), err)
		}
		if n := len(d.requested()); duringFetch && n != 2 || !duringFetch && n != 1 {
			t.Fatal(d.requested())
		}
	}
}
