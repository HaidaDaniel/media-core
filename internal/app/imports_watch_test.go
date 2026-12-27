package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

// Simulate the producer's opaque cursor and time-sorted, mutable event
// history independently of the full inventory generation.
type replayFeed struct {
	link                 library.WatchLink
	history              []int
	generation, chapters int
	changed, malformed   int
	offline, partial     bool
	breakReset           bool
	retitle              int64
	beforeReply          func()
	onRead               func()
}

func (f *replayFeed) Show(_ context.Context, id string) (watcher.Detail, error) {
	if f.offline {
		return watcher.Detail{}, watcher.Unavailable
	}
	if id != f.link.WatchID {
		return watcher.Detail{}, watcher.NotFound
	}
	return watcher.Detail{Binding: watchBinding(f.link), Watch: watcher.Watch{Enabled: new(true), Complete: new(!f.partial)}}, nil
}

func (f *replayFeed) Events(_ context.Context, b watcher.Binding, after string, limit int) (watcher.EventPage, error) {
	if f.breakReset {
		if after == "evt_8" {
			return watcher.EventPage{}, watcher.CursorLost
		}
		if after == "" {
			return watcher.EventPage{}, watcher.Unavailable
		}
	}
	if f.onRead != nil {
		f.onRead()
		f.onRead = nil
	}
	i := 0
	if after != "" {
		i = slices.IndexFunc(f.history, func(n int) bool { return after == fmt.Sprintf("evt_%d", n) }) + 1
		if i == 0 {
			return watcher.EventPage{}, watcher.CursorLost
		}
	}
	next := ""
	p := watcher.EventPage{Events: []json.RawMessage{}, Next: &next}
	for _, n := range f.history[i:min(len(f.history), i+limit)] {
		next = fmt.Sprintf("evt_%d", n)
		kind := "release.added"
		if n == f.malformed {
			kind = ""
		}
		p.Events = append(p.Events, fmt.Appendf(nil, `{"schema_version":"1.0","watch_id":%q,"source_id":%q,"publication_id":%q,"external_work_reference":%q,"event_id":%q,"event_type":%q,"extension":%t}`, b.WatchID, b.SourceID, b.PublicationID, b.Reference, next, kind, n == f.changed))
	}
	return p, nil
}

func (f *replayFeed) Inventory(_ context.Context, b watcher.Binding, after, generation string, limit int) (watcher.InventoryPage, error) {
	if after != "" || generation != "" || limit < f.chapters {
		return watcher.InventoryPage{}, watcher.Invalid
	}
	p := watcher.InventoryPage{Binding: b, Canonical: "narou/n1234a", Schema: "1.0", Generation: fmt.Sprintf("g%d", f.generation),
		Observed: new(testNow().Add(time.Duration(f.generation) * time.Hour)), Total: new(int64(f.chapters)), Next: new(""), Complete: new(!f.partial), Items: []watcher.Item{}}
	for i := 1; i <= f.chapters; i++ {
		n := int64(i * 2)
		p.Items = append(p.Items, watcher.Item{Kind: "chapter", Number: &n, Order: n, ExternalID: fmt.Sprintf("N1234A/%d", n), Removed: new(false)})
		if n == f.retitle {
			p.Items[len(p.Items)-1].Title = new("changed before planning")
		}
	}
	if f.beforeReply != nil {
		f.beforeReply()
	}
	return p, nil
}

type replayFixture struct {
	*Service
	*replayFeed
	lib *library.Store
}

func setupReplay(t *testing.T, bound bool) *replayFixture {
	t.Helper()
	svc := newTestService(t)
	svc.libraryRoot = t.TempDir()
	st, err := svc.libraryStore()
	if err != nil {
		t.Fatal(err)
	}
	svc.acquisition = acquisition.New(st, acquisition.Config{})
	work := mustCreateWork(t, svc, "Replay")
	edition := addEdition(t, svc, work.ID, domain.KindWebNovel, "Book")
	ctx := t.Context()
	if _, err := st.BindSource(ctx, "narou", "n1234a", edition.ID, "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	w, err := st.ConfirmWatch(ctx, library.WatchIdentity{Producer: "release-watcher", WatchID: "watch_fixture", PublicationID: "pub_fixture", RemoteSourceID: "src_fixture", Provider: "narou", SourceID: "n1234a", EditionID: edition.ID}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetAcquisitionPolicy(ctx, w.Provider, w.SourceID, library.PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	f := &replayFixture{svc, &replayFeed{link: w, generation: 1, chapters: 3}, st}
	if bound {
		f.bind(t)
	}
	return f
}

func (f *replayFixture) bind(t *testing.T) {
	t.Helper()
	if _, err := f.BindRelease(t.Context(), bindReq("bind-replay", f.link.PublicationID, f.link.EditionID)); err != nil {
		t.Fatal(err)
	}
}
func (f *replayFixture) tick(t *testing.T, want string) WatchSync {
	t.Helper()
	rows, err := f.ReplayWatches(t.Context(), f.replayFeed)
	if err != nil || len(rows) != 1 || rows[0].Status != want {
		t.Fatalf("want %s, got %+v %v", want, rows, err)
	}
	return rows[0]
}
func (f *replayFixture) execSQL(t *testing.T, q string) {
	t.Helper()
	if _, err := f.db.DB().Exec(q); err != nil {
		t.Fatal(err)
	}
}
func (f *replayFixture) assertCount(t *testing.T, from string, want int) {
	t.Helper()
	var n int
	if err := f.db.DB().QueryRow("SELECT COUNT(*) FROM " + from).Scan(&n); err != nil || n != want {
		t.Fatalf("count %s = %d, want %d: %v", from, n, want, err)
	}
}

func TestReplayRepairsBothInterruptions(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	f.assertCount(t, "download_jobs", 0) // silent baseline
	f.history = []int{1}
	f.generation, f.chapters = 2, 5
	crash := func(where string) {
		t.Helper()
		f.execSQL(t, "CREATE TRIGGER interrupt BEFORE "+where+" BEGIN SELECT RAISE(ABORT,'synthetic interruption'); END")
		if _, err := f.ReplayWatches(t.Context(), f.replayFeed); err == nil || !strings.Contains(err.Error(), "synthetic interruption") {
			t.Fatal(err)
		}
		f.execSQL(t, "DROP TRIGGER interrupt")
		f.assertCount(t, "watch_links WHERE event_cursor='evt_1'", 1)
		f.assertCount(t, "import_events", 1)
		f.assertCount(t, "acquisition_event_state", 0)
		f.assertCount(t, "download_jobs", 0)
		f.assertCount(t, "watch_replay WHERE ready=0", 1)
	}
	crash("UPDATE OF metadata_done ON watch_inbox")
	f.assertCount(t, "watch_inbox WHERE metadata_done=0", 1)
	f.offline = true
	if r := f.tick(t, watcher.Unavailable.Error()); r.Replayed != 1 || r.Pending != 1 {
		t.Fatal(r)
	}
	f.offline = false
	crash("INSERT ON acquisition_event_state")
	f.assertCount(t, "watch_inbox WHERE metadata_done=1", 1)
	f.assertCount(t, "watch_inventory_heads WHERE generation='g2'", 1)
	f.history = nil // historical event already gone at producer
	r := f.tick(t, "ok")
	if r.Resets != 1 || r.Pending != 0 || r.JobID == "" {
		t.Fatal(r)
	}
	j, err := f.lib.GetDownloadJob(t.Context(), r.JobID)
	if err != nil || !slices.Equal(j.MissingChapters, []int{8, 10}) || j.Attempts != 0 {
		t.Fatal(j, err)
	}
	f.tick(t, "ok")
	f.assertCount(t, "download_jobs", 1)
	f.assertCount(t, "import_events", 1)
	f.assertCount(t, "acquisition_event_state WHERE status='inventory_confirmed'", 1)
}

func TestReplayValidTailAndUnknownCursor(t *testing.T) {
	f := setupReplay(t, true)
	for i := 1; i <= 18; i++ {
		f.history = append(f.history, i)
	}
	f.tick(t, "catching_up")
	f.tick(t, "catching_up")
	f.tick(t, "ok")
	f.history = slices.Insert(f.history, 10, 33)
	f.generation, f.chapters = 2, 4
	r := f.tick(t, "ok")
	if r.Resets != 0 || r.JobID == "" {
		t.Fatal(r)
	}
	if r = f.tick(t, "ok"); r.Imported != 1 || r.Resets != 0 || r.JobID != "" {
		t.Fatal(r)
	}
	f.assertCount(t, "watch_links WHERE event_cursor='evt_18'", 1)
	f.assertCount(t, "import_events", 19)
	f.history = []int{33, 11, 23}
	if r = f.tick(t, "ok"); r.Resets == 0 || r.Imported != 1 {
		t.Fatal(r)
	}
	f.tick(t, "ok")
	f.assertCount(t, "acquisition_event_state", 20)
	f.assertCount(t, "download_jobs", 1)
	f.assertCount(t, "watch_links WHERE event_cursor='evt_23'", 1)
}

func TestReplayUnboundPressureAndDrain(t *testing.T) {
	f := setupReplay(t, false)
	for i := 1; i <= 270; i++ {
		f.history = append(f.history, i)
	}
	for range 36 {
		if r := f.tick(t, "unbound"); r.Pending > 256 {
			t.Fatal(r)
		}
	}
	f.assertCount(t, "watch_inbox WHERE metadata_done=1", 248)
	f.assertCount(t, "import_events", 248)
	f.assertCount(t, "watch_inventory_heads", 0)
	f.assertCount(t, "acquisition_event_state", 0)
	f.bind(t)
	for range 3 {
		f.tick(t, "catching_up")
	}
	f.tick(t, "ok")
	f.assertCount(t, "watch_inbox", 0)
	f.assertCount(t, "acquisition_event_state", 270)
	f.assertCount(t, "import_events", 270)
	f.assertCount(t, "download_jobs", 0)
}

func TestReplayQuarantinesDivergentDuplicate(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	f.history = []int{1}
	f.generation, f.chapters = 2, 4
	id := f.tick(t, "ok").JobID
	f.history = []int{1, 2}
	f.changed = 1
	f.tick(t, "quarantined")
	f.changed = 0
	f.tick(t, "quarantined")
	f.assertCount(t, "watch_event_conflicts WHERE event_id='evt_1' AND original_sha256<>received_sha256", 1)
	f.assertCount(t, "watch_links WHERE event_cursor='evt_1'", 1)
	f.assertCount(t, "import_events WHERE raw_payload LIKE '%false%'", 1)
	f.assertCount(t, "acquisition_event_state", 1)
	_, _, err := f.lib.ClaimDispatch(t.Context(), id, time.Minute, library.Dispatch{Scheduled: true})
	if !errors.Is(err, library.ErrAcquisitionHeld) {
		t.Fatal(err)
	}
	f.assertCount(t, "download_jobs WHERE attempts=0", 1)
}

func TestReplayPartialDetachAndMalformed(t *testing.T) {
	f := setupReplay(t, true)
	f.history = []int{1}
	f.malformed = 1
	f.tick(t, watcher.Malformed.Error())
	f.assertCount(t, "watch_links WHERE event_cursor=''", 1)
	f.assertCount(t, "watch_inbox", 0)
	f.malformed = 0
	f.partial = true
	f.tick(t, watcher.Partial.Error())
	f.assertCount(t, "watch_inbox WHERE metadata_done=1", 1)
	f.assertCount(t, "watch_inventory_heads", 0)
	f.assertCount(t, "acquisition_event_state", 0)
	f.partial = false
	f.tick(t, "ok")
	f.history = []int{1, 2}
	f.onRead = func() {
		w, err := f.lib.WatchForSource(t.Context(), "narou", "n1234a")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.lib.SetWatchDesired(t.Context(), w, "detached"); err != nil {
			t.Fatal(err)
		}
	}
	f.tick(t, "binding_changed")
	f.assertCount(t, "import_events", 1)
	if rows, err := f.ReplayWatches(t.Context(), f.replayFeed); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
}

func TestReplayFenceAndBoundedInventory(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	w, err := f.lib.WatchForSource(t.Context(), "narou", "n1234a")
	if err != nil {
		t.Fatal(err)
	}
	first, err := f.lib.BeginReplay(t.Context(), w)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.lib.BeginReplay(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	if _, err := f.lib.SpoolReplay(t.Context(), first, library.ReplayBatch{State: "active"}); !errors.Is(err, library.ErrSourceConflict) {
		t.Fatal(err)
	}
	f.generation, f.chapters = 2, 61
	for _, want := range []int{50, 8} {
		row := f.tick(t, "ok")
		j, err := f.lib.GetDownloadJob(t.Context(), row.JobID)
		if err != nil || len(j.MissingChapters) != want {
			t.Fatal(row, j, err)
		}
	}
	if r := f.tick(t, "ok"); r.JobID != "" {
		t.Fatal(r)
	}
	f.assertCount(t, "download_jobs", 2)
}

func TestReplayLostPrefixHoldsUntilAuditEnd(t *testing.T) {
	for _, changed := range []int{0, 20} {
		f := setupReplay(t, true)
		for n := 1; n <= 23; n++ {
			f.history = append(f.history, n)
		}
		f.tick(t, "catching_up")
		f.tick(t, "catching_up")
		f.tick(t, "ok")
		f.tick(t, "ok")
		f.assertCount(t, "watch_replay WHERE audit_cursor='evt_8'", 1)
		f.history = slices.Delete(f.history, 7, 8)
		f.changed = changed
		f.generation, f.chapters = 2, 4
		if r := f.tick(t, "catching_up"); r.JobID != "" || r.Resets != 1 {
			t.Fatal(r)
		}
		f.offline = true
		f.tick(t, watcher.Unavailable.Error())
		f.offline = false
		f.tick(t, "catching_up")
		f.assertCount(t, "watch_replay WHERE ready=0 AND audit_repair=1", 1)
		f.assertCount(t, "download_jobs", 0)
		if changed == 0 {
			f.tick(t, "ok")
			f.assertCount(t, "download_jobs", 1)
		} else {
			f.tick(t, "quarantined")
			f.assertCount(t, "download_jobs", 0)
		}
	}
}

func TestReplaySupersededSnapshotCannotPublish(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	delayed := *f.replayFeed
	delayed.generation, delayed.chapters = 2, 4
	delayed.beforeReply = func() { f.tick(t, "ok") }
	rows, err := f.ReplayWatches(t.Context(), &delayed)
	if err != nil || len(rows) != 1 || rows[0].Status != "binding_changed" {
		t.Fatal(rows, err)
	}
	f.assertCount(t, "watch_inventory_heads WHERE generation='g1'", 1)
	f.assertCount(t, "acquisition_remote_chapters", 3)
	f.assertCount(t, "watch_replay WHERE ready=1", 1)
	f.tick(t, "ok")
}

func TestReplayInterruptedResetKeepsPrefixObligation(t *testing.T) {
	f := setupReplay(t, true)
	for n := 1; n <= 23; n++ {
		f.history = append(f.history, n)
	}
	for _, s := range []string{"catching_up", "catching_up", "ok", "ok"} {
		f.tick(t, s)
	}
	f.breakReset = true
	if r := f.tick(t, watcher.Unavailable.Error()); r.Resets != 1 {
		t.Fatal(r)
	}
	f.assertCount(t, "watch_replay WHERE audit_cursor='' AND audit_repair=1 AND ready=0", 1)
	f.breakReset = false
	f.generation, f.chapters = 2, 4
	f.changed = 4
	f.tick(t, "quarantined")
	f.assertCount(t, "download_jobs", 0)
}

func TestReplayDiscoverySurvivesEditedBatchBoundary(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	f.generation, f.chapters = 2, 61
	f.history = []int{1, 2, 3, 4, 5, 6, 7, 8}
	f.tick(t, "catching_up")
	f.generation, f.retitle = 3, 8
	for range 3 {
		f.tick(t, "ok")
	}
	f.assertCount(t, "watch_download_targets WHERE job_id IS NOT NULL", 58)
	f.assertCount(t, "download_jobs j,json_each(j.missing_chapters_json)", 58)
	f.assertCount(t, "download_jobs j,json_each(j.missing_chapters_json) m WHERE m.value=8", 1)
}

func TestReplayReplansSurvivorsWithoutReopeningFailure(t *testing.T) {
	f := setupReplay(t, true)
	f.tick(t, "ok")
	f.generation, f.chapters = 2, 5
	id := f.tick(t, "ok").JobID
	f.generation, f.chapters = 3, 4
	f.tick(t, "ok")
	if _, _, err := f.lib.ClaimDispatch(t.Context(), id, time.Minute, library.Dispatch{Scheduled: true}); !errors.Is(err, library.ErrDownloadJobConflict) {
		t.Fatal(err)
	}
	r := f.tick(t, "ok")
	j, err := f.lib.GetDownloadJob(t.Context(), r.JobID)
	if err != nil || !slices.Equal(j.MissingChapters, []int{8}) {
		t.Fatal(j, err)
	}
	f.execSQL(t, "UPDATE download_jobs SET status='failed',last_error='exhausted',attempts=max_attempts WHERE status='queued'")
	f.tick(t, "ok")
	f.assertCount(t, "download_jobs", 2)
	f.generation, f.chapters = 4, 5
	r = f.tick(t, "ok")
	j, err = f.lib.GetDownloadJob(t.Context(), r.JobID)
	if err != nil || !slices.Equal(j.MissingChapters, []int{10}) {
		t.Fatal(j, err)
	}
	f.tick(t, "ok")
	f.assertCount(t, "download_jobs", 3)
}

type prefixDisconnect struct {
	*replayFeed
	received bool
}

func (p *prefixDisconnect) Events(ctx context.Context, b watcher.Binding, after string, limit int) (watcher.EventPage, error) {
	if p.received && after == "" {
		return watcher.EventPage{}, watcher.Unavailable
	}
	page, err := p.replayFeed.Events(ctx, b, after, limit)
	p.received = err == nil && len(page.Events) > 0
	return page, err
}

func TestReplayLiveReceiptPrecedesPrefixRead(t *testing.T) {
	for _, scenario := range []string{"truncated", "changed", "previously_imported"} {
		t.Run(scenario, func(t *testing.T) {
			bound := scenario != "truncated"
			f := setupReplay(t, bound)
			f.history = []int{1}
			if scenario == "previously_imported" {
				f.history = []int{1, 2}
			}
			if bound {
				f.tick(t, "ok")
			} else {
				f.tick(t, "unbound")
			}
			f.history = []int{1, 2}
			if scenario == "previously_imported" {
				f.history = []int{2, 1}
				f.changed = 1
			}
			p := &prefixDisconnect{replayFeed: f.replayFeed}
			r, err := f.ReplayWatches(t.Context(), p)
			if !p.received || err != nil || len(r) != 1 {
				t.Fatal(r, err)
			}
			f.assertCount(t, "watch_replay WHERE ready=0", 1)
			if scenario == "previously_imported" {
				if r[0].Status != "quarantined" {
					t.Fatal(r)
				}
				f.changed = 0
			} else {
				if r[0].Status != watcher.Unavailable.Error() {
					t.Fatal(r)
				}
				f.assertCount(t, "watch_inbox WHERE event_id='evt_2'", 1)
				f.assertCount(t, "watch_links WHERE event_cursor='evt_1'", 1)
			}
			if !bound {
				f.history = []int{1}
				f.bind(t)
				f.tick(t, "ok")
				f.assertCount(t, "import_events", 2)
				f.assertCount(t, "acquisition_event_state", 2)
			} else {
				if scenario == "changed" {
					f.changed = 2
				}
				f.generation, f.chapters = 2, 4
				f.tick(t, "quarantined")
				f.assertCount(t, "watch_event_conflicts", 1)
			}
			f.assertCount(t, "download_jobs", 0)
		})
	}
}

type changedPrefix struct {
	*replayFeed
	neighbor bool
}

func (p changedPrefix) Events(ctx context.Context, b watcher.Binding, after string, limit int) (watcher.EventPage, error) {
	f := *p.replayFeed
	if after == "" {
		f.malformed = 2
		if p.neighbor {
			f.history = []int{0, 1, 2}
		}
	}
	page, err := f.Events(ctx, b, after, limit)
	if after == "" && p.neighbor && err == nil {
		page.Events[0] = json.RawMessage(strings.Replace(string(page.Events[0]), "release.added", "", 1))
	}
	return page, err
}

func TestReplayMalformedDuplicateComparesStagedOriginal(t *testing.T) {
	for _, neighbor := range []bool{false, true} {
		f := setupReplay(t, true)
		f.history = []int{1}
		f.tick(t, "ok")
		f.history = []int{1, 2}
		f.generation, f.chapters = 2, 4
		r, err := f.ReplayWatches(t.Context(), changedPrefix{f.replayFeed, neighbor})
		if err != nil || len(r) != 1 || r[0].Status != "quarantined" {
			t.Fatal(r, err)
		}
		f.history = []int{1}
		f.tick(t, "quarantined")
		f.assertCount(t, "watch_inbox WHERE event_id='evt_2' AND payload LIKE '%release.added%'", 1)
		f.assertCount(t, "watch_inbox WHERE event_id='evt_0'", 0)
		f.assertCount(t, "watch_event_conflicts WHERE event_id='evt_2' AND original_sha256<>received_sha256", 1)
		f.assertCount(t, "download_jobs", 0)
	}
}
