package acquisition

import (
	"context"
	"sync"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
)

func watchEvent(id, typ string, numbers ...int) importer.Event {
	ref := "ncode:NSYNC"
	ev := importer.Event{
		SchemaVersion: "1.0", EventID: id, EventType: typ,
		ExternalWorkRef: &ref,
		Publication:     &importer.Publication{SourceType: "naro", OriginalURL: "https://ncode.syosetu.com/nsync/"},
		ReleaseIDs:      []string{},
		Releases:        []importer.Release{},
	}
	for _, n := range numbers {
		number := itoa(n)
		rel := importer.Release{ExternalID: "NSYNC/" + number, Kind: "chapter", Number: &number}
		if typ == "release.removed" {
			removed := "2026-12-01T00:00:00Z"
			rel.RemovedAt = &removed
		}
		ev.ReleaseIDs = append(ev.ReleaseIDs, rel.ExternalID)
		ev.Releases = append(ev.Releases, rel)
	}
	return ev
}

func TestSyncBaselineThenIncrementalChapters(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	baseline := make([]int, 10)
	for i := range baseline {
		baseline[i] = i + 1
	}
	report, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-base", "release.added", baseline...)})
	if err != nil {
		t.Fatalf("baseline sync: %v", err)
	}
	if report.Completed != 1 {
		t.Fatalf("baseline report = %+v", report)
	}
	first, err := lib.Source(context.Background(), "narou", "nsync")
	if err != nil || first.CurrentRevision == "" {
		t.Fatalf("baseline source = %+v %v", first, err)
	}
	requests := dl.requested()
	if len(requests) != 1 || len(requests[0]) != 10 {
		t.Fatalf("baseline requests = %v", requests)
	}

	report, err = engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-new", "release.added", 11, 12, 13)})
	if err != nil {
		t.Fatalf("incremental sync: %v", err)
	}
	if report.Completed != 1 {
		t.Fatalf("incremental report = %+v", report)
	}
	requests = dl.requested()
	if len(requests) != 2 || len(requests[1]) != 3 || requests[1][0] != 11 || requests[1][2] != 13 {
		t.Fatalf("incremental requests = %v, want only 11-13", requests)
	}
	second, _ := lib.Source(context.Background(), "narou", "nsync")
	if second.CurrentRevision == first.CurrentRevision {
		t.Fatal("incremental sync did not publish a new revision")
	}
	if _, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", first.CurrentRevision, 10); err != nil {
		t.Fatalf("old revision lost: %v", err)
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", second.CurrentRevision, 13); err != nil || string(data) != "chapter 13\n" {
		t.Fatalf("new chapter = %q %v", data, err)
	}

	// A replayed event is a no-op.
	report, err = engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-new", "release.added", 11, 12, 13)})
	if err != nil || report.Replayed != 1 {
		t.Fatalf("replay report = %+v %v", report, err)
	}
	if got := dl.requested(); len(got) != 2 {
		t.Fatalf("replay downloaded again: %v", got)
	}
}

func TestSyncManualPolicyLeavesJobQueued(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyManual, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	report, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-manual", "release.added", 1, 2)})
	if err != nil || report.Queued != 1 {
		t.Fatalf("manual report = %+v %v", report, err)
	}
	if len(dl.requested()) != 0 {
		t.Fatal("manual policy executed the downloader")
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	if src.CurrentRevision != "" {
		t.Fatal("manual policy published a revision")
	}
}

func TestSyncUnboundSourceDoesNotGuessEdition(t *testing.T) {
	engine, _, _ := newEngineTest(t, &fakeDownloader{})
	report, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-unbound", "release.added", 1)})
	if err != nil || report.Unbound != 1 {
		t.Fatalf("unbound report = %+v %v", report, err)
	}
}

func TestSyncChangedAndRemovedChapters(t *testing.T) {
	dl := &fakeDownloader{texts: map[int]string{2: "changed\n"}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	publishChapters(t, lib, "nsync", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-update", "release.updated", 2)}); err != nil {
		t.Fatalf("update sync: %v", err)
	}
	afterUpdate, _ := lib.Source(context.Background(), "narou", "nsync")
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", afterUpdate.CurrentRevision, 2); err != nil || string(data) != "changed\n" {
		t.Fatalf("updated chapter = %q %v", data, err)
	}
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-remove", "release.removed", 3)}); err != nil {
		t.Fatalf("remove sync: %v", err)
	}
	afterRemove, _ := lib.Source(context.Background(), "narou", "nsync")
	if _, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", afterRemove.CurrentRevision, 3); err == nil {
		t.Fatal("removed chapter still present in the new revision")
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", afterRemove.CurrentRevision, 1); err != nil || string(data) != "a\n" {
		t.Fatalf("unchanged chapter = %q %v", data, err)
	}
}

func TestSyncDuplicateEventIsReplayed(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "nsync")
	ev := watchEvent("evt-dup", "release.added", 1)
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{ev, ev}); err != nil {
		t.Fatalf("sync: %v", err)
	}
	report, err := engine.SyncEvents(context.Background(), []importer.Event{ev})
	if err != nil || report.Replayed != 1 {
		t.Fatalf("duplicate report = %+v %v", report, err)
	}
}

func TestSyncOutOfOrderEventsStayConsistent(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-13", "release.added", 13)}); err != nil {
		t.Fatalf("sync 13: %v", err)
	}
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-11-12", "release.added", 11, 12)}); err != nil {
		t.Fatalf("sync 11-12: %v", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	for _, n := range []int{11, 12, 13} {
		if _, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", src.CurrentRevision, n); err != nil {
			t.Fatalf("chapter %d missing after out-of-order sync: %v", n, err)
		}
	}
}

func TestSyncCountOnlyEventInventsNoChapters(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	current := 10
	delta := 1
	ev := importer.Event{
		SchemaVersion: "1.0", EventID: "evt-count", EventType: "release.added",
		ExternalWorkRef: strRef("ncode:NSYNC"),
		Publication:     &importer.Publication{SourceType: "naro", OriginalURL: "https://ncode.syosetu.com/nsync/"},
		CurrentCount:    &current, CountDelta: &delta,
	}
	report, err := engine.SyncEvents(context.Background(), []importer.Event{ev})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if report.Completed != 0 || len(dl.requested()) != 0 {
		t.Fatalf("count-only event downloaded chapters: report=%+v requests=%v", report, dl.requested())
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	if src.CurrentRevision != "" {
		t.Fatal("count-only event published a revision")
	}
}

func strRef(s string) *string { return &s }

func TestSyncRepeatedUpdateCreatesFreshJob(t *testing.T) {
	dl := &fakeDownloader{texts: map[int]string{2: "v1\n"}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	publishChapters(t, lib, "nsync", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-up1", "release.updated", 2)}); err != nil {
		t.Fatalf("first update: %v", err)
	}
	dl.mu.Lock()
	dl.texts[2] = "v2\n"
	dl.mu.Unlock()
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-up2", "release.updated", 2)}); err != nil {
		t.Fatalf("second update: %v", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	data, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", src.CurrentRevision, 2)
	if err != nil || string(data) != "v2\n" {
		t.Fatalf("second update not published: %q %v", data, err)
	}
	requests := dl.requested()
	if len(requests) != 2 || len(requests[0]) != 1 || len(requests[1]) != 1 {
		t.Fatalf("repeated update requests = %v, want two separate chapter-2 refreshes", requests)
	}
}

func TestSyncClearsDirtyAfterRefresh(t *testing.T) {
	dl := &fakeDownloader{texts: map[int]string{2: "changed\n"}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	publishChapters(t, lib, "nsync", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-clean1", "release.updated", 2)}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{watchEvent("evt-clean2", "release.added", 4)}); err != nil {
		t.Fatalf("add: %v", err)
	}
	requests := dl.requested()
	if len(requests) != 2 || len(requests[1]) != 1 || requests[1][0] != 4 {
		t.Fatalf("dirty chapter refetched on the next event: %v", requests)
	}
}

func TestQueuedRemovalSupersededByReAdd(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyManual, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	publishChapters(t, lib, "nsync", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	for _, ev := range []importer.Event{
		watchEvent("evt-remove3", "release.removed", 3),
		watchEvent("evt-readd3", "release.added", 3),
	} {
		if _, err := engine.SyncEvents(context.Background(), []importer.Event{ev}); err != nil {
			t.Fatalf("sync %s: %v", ev.EventID, err)
		}
	}
	jobs, err := lib.ListDownloadJobs(context.Background(), "queued", 10)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("queued jobs = %+v %v", jobs, err)
	}
	if _, err := engine.RunJob(context.Background(), jobs[0].ID); err != nil {
		t.Fatalf("run removal: %v", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", src.CurrentRevision, 3); err != nil || string(data) != "c\n" {
		t.Fatalf("chapter re-added after queued removal was deleted: %q %v", data, err)
	}
}

func TestConcurrentSyncOfOneEventCreatesOneJob(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyManual, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	ev := watchEvent("evt-concurrent", "release.added", 1, 2)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			_, err := engine.SyncEvents(context.Background(), []importer.Event{ev})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent sync: %v", err)
		}
	}
	jobs, err := lib.ListDownloadJobs(context.Background(), "queued", 10)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("concurrent sync jobs = %+v %v, want one", jobs, err)
	}
}

func TestFlatLegacyEventReconciles(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyAutomatic, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	ref := "ncode:NSYNC"
	number := "7"
	releaseID := "NSYNC/7"
	ev := importer.Event{
		SchemaVersion: "1.0", EventID: "evt-flat", EventType: "release.added",
		ExternalWorkRef: &ref, ReleaseNumber: &number, ReleaseID: &releaseID,
	}
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{ev}); err != nil {
		t.Fatalf("flat sync: %v", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "nsync")
	if _, _, err := lib.ReadChapter(context.Background(), "narou", "nsync", src.CurrentRevision, 7); err != nil {
		t.Fatalf("flat legacy chapter not acquired: %v", err)
	}
}

func TestOutOfOrderUpdateDoesNotCreateDuplicateJob(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyManual, true); err != nil {
		t.Fatalf("policy: %v", err)
	}
	publishChapters(t, lib, "nsync", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	newer := watchEvent("evt-newer", "release.updated", 2)
	newerTime := "2026-12-02T00:00:00Z"
	newer.DetectionTime = &newerTime
	older := watchEvent("evt-older", "release.updated", 2)
	olderTime := "2026-12-01T00:00:00Z"
	older.DetectionTime = &olderTime
	if _, err := engine.SyncEvents(context.Background(), []importer.Event{newer}); err != nil {
		t.Fatalf("newer: %v", err)
	}
	report, err := engine.SyncEvents(context.Background(), []importer.Event{older})
	if err != nil {
		t.Fatalf("older: %v", err)
	}
	if report.Ignored != 1 {
		t.Fatalf("older report = %+v, want stale/ignored", report)
	}
	jobs, err := lib.ListDownloadJobs(context.Background(), "queued", 10)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("queued jobs = %+v %v, want one", jobs, err)
	}
}

// TestReleaseNCODE proves URL-shaped and malformed release external ids
// resolve to a safe Narou identity or are rejected, never to a scheme
// fragment such as "https:".
func TestReleaseNCODE(t *testing.T) {
	cases := []struct{ in, want string }{
		{"NSYNC/1", "nsync"},
		{"nsync", "nsync"},
		{"https://ncode.syosetu.com/nbad01/1", "nbad01"},
		{"https://ncode.syosetu.com/nbad01", "nbad01"},
		{"HTTPS://NOVEL18.SYOSU.COM/N1234AB/12/", "n1234ab"},
		{"https:", ""},
		{"https://", ""},
		{"", ""},
		{"ncode:https:bad", ""},
		{"/1", ""},
	}
	for _, c := range cases {
		if got := releaseNCODE(c.in); got != c.want {
			t.Errorf("releaseNCODE(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestEventObservedAtKeepsMilliseconds proves observed instants keep their
// millisecond precision so an out-of-order same-second observation cannot
// overwrite newer inventory.
func TestEventObservedAtKeepsMilliseconds(t *testing.T) {
	ts := "2026-12-14T10:00:05.900Z"
	ev := importer.Event{DetectionTime: &ts}
	if got := eventObservedAt(ev); got != "2026-12-14T10:00:05.900Z" {
		t.Fatalf("eventObservedAt = %q, want millisecond precision preserved", got)
	}
	plain := "2026-12-14T10:00:05Z"
	ev2 := importer.Event{DetectionTime: &plain}
	if got := eventObservedAt(ev2); got != "2026-12-14T10:00:05.000Z" {
		t.Fatalf("eventObservedAt = %q, want fixed-width millisecond form", got)
	}
}

// TestSyncMalformedIdentityDoesNotAbortBatch proves one event with a
// malformed source identity settles as a terminal outcome instead of
// aborting the whole batch and blocking the tick cursor behind it.
func TestSyncMalformedIdentityDoesNotAbortBatch(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nsync")
	if _, err := lib.SetAcquisitionPolicy(context.Background(), "narou", "nsync", library.PolicyManual, true); err != nil {
		t.Fatalf("policy: %v", err)
	}

	bad := watchEvent("evt-bad", "release.added", 1)
	badRef := "ncode:HTTPS:BAD"
	bad.ExternalWorkRef = &badRef
	bad.Releases = []importer.Release{{ExternalID: "https:", Kind: "chapter", Number: itoaPtr(1)}}

	report, err := engine.SyncEvents(context.Background(), []importer.Event{
		bad,
		watchEvent("evt-good", "release.added", 1, 2),
	})
	if err != nil {
		t.Fatalf("sync must not abort the batch on a malformed identity: %v", err)
	}
	if len(report.Events) != 2 {
		t.Fatalf("report events = %+v, want both events settled", report.Events)
	}
	if report.Events[0].Status != "ignored" {
		t.Fatalf("malformed event status = %q (%s), want ignored", report.Events[0].Status, report.Events[0].Detail)
	}
	if report.Events[1].Status != "job_queued" {
		t.Fatalf("later event status = %q, want it processed as job_queued", report.Events[1].Status)
	}
}

func itoaPtr(n int) *string {
	s := itoa(n)
	return &s
}
