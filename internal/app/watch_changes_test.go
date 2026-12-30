package app

import (
	"context"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

type delayedWatchFeed struct {
	*replayFeed
	wrong, paused bool
	interval      int64
}

func (f *delayedWatchFeed) Show(ctx context.Context, id string) (watcher.Detail, error) {
	d, err := f.replayFeed.Show(ctx, id)
	if f.wrong {
		d.Binding.SourceID = "wrong"
	}
	d.Watch.Enabled = new(!f.paused)
	d.Watch.IntervalSeconds = f.interval
	return d, err
}

func TestWatchChangeDelayedReplay(t *testing.T) {
	f := setupReplay(t, true)
	feed := &delayedWatchFeed{replayFeed: f.replayFeed}
	ctx := domain.Command(t.Context(), domain.Web)
	st, err := f.libraryStore()
	if err != nil {
		t.Fatal(err)
	}
	cmd, err := st.BeginWatchAction(ctx, f.link, "pause", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.CompleteWatchAction(ctx, cmd, "uncertain", "unavailable", "", false); err != nil {
		t.Fatal(err)
	}
	tick := func(want string) {
		t.Helper()
		rows, err := f.ReplayWatches(domain.Command(t.Context(), domain.Runtime), feed)
		if err != nil || want == "" && len(rows) != 0 || want != "" && (len(rows) != 1 || rows[0].Status != want) {
			t.Fatalf("want %q got %+v %v", want, rows, err)
		}
	}
	tick(watcher.Inactive.Error())
	feed.paused, feed.wrong = true, true
	tick(watcher.BindingChanged.Error())
	f.assertCount(t, "watch_changes WHERE action='pause'", 2)
	feed.wrong = false
	tick("reconciled")
	tick("")
	f.assertCount(t, "watch_changes WHERE action='pause' AND stage='reconciled'", 1)
	f.assertCount(t, "download_jobs", 0)
	f.assertCount(t, "watch_inventory_heads", 0)
	w, err := st.WatchForSource(ctx, "narou", "n1234a")
	if err != nil || w.Desired != "paused" || w.Observed != "paused" {
		t.Fatal(w, err)
	}
	cmd, err = st.BeginWatchAction(domain.Command(t.Context(), domain.MCPStdio), w, "interval", 7200)
	if err != nil {
		t.Fatal(err)
	}
	// The scheduler must leave in-flight calls alone. After a lost reply
	// the observation worker can recover the exact requested interval.
	tick("")
	if _, err = st.CompleteWatchAction(ctx, cmd, "uncertain", "unavailable", "", false); err != nil {
		t.Fatal(err)
	}
	feed.interval = 3600
	tick(watcher.Inactive.Error())
	feed.interval = 7200
	tick("reconciled")
	tick("")
	f.assertCount(t, "watch_changes WHERE action='interval' AND stage='reconciled'", 1)
	f.assertCount(t, "watch_changes JOIN change_log USING(seq) WHERE stage='reconciled' AND actor='system'", 2)
}

func TestWatchChangeClaimRollback(t *testing.T) {
	f := setupReplay(t, true)
	st, err := f.libraryStore()
	if err != nil {
		t.Fatal(err)
	}
	f.execSQL(t, "CREATE TRIGGER bad_intent BEFORE INSERT ON watch_changes BEGIN SELECT RAISE(IGNORE); END")
	ctx := t.Context()
	if _, err = st.BeginWatchAction(ctx, f.link, "pause", 0); err == nil {
		t.Fatal("missing intent accepted")
	}
	if _, err = st.SetWatchDesired(ctx, f.link, "detached"); err == nil {
		t.Fatal("missing detach accepted")
	}
	w, err := st.WatchForSource(ctx, "narou", "n1234a")
	if err != nil || w != f.link {
		t.Fatal(w, err)
	}
	f.assertCount(t, "acquisition_policies WHERE enabled=1", 1)
	f.assertCount(t, "watch_changes WHERE action<>'confirm'", 0)
	f.execSQL(t, "DROP TRIGGER bad_intent")
	cmd, err := st.BeginWatchAction(ctx, w, "pause", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.BeginWatchAction(ctx, w, "pause", 0); err == nil {
		t.Fatal("old revision admitted")
	}
	if _, err = st.SetWatchDesired(ctx, cmd.WatchLink, "detached"); err != nil {
		t.Fatal(err)
	}
	if _, err = st.CompleteWatchAction(ctx, cmd, "confirmed", "paused", "", false); err == nil {
		t.Fatal("late reply admitted")
	}
	f.assertCount(t, "unresolved_watch_changes", 0)
	f.assertCount(t, "watch_changes WHERE action='disconnect' AND stage='local'", 1)
	f.assertCount(t, "watch_changes WHERE stage='confirmed' AND action='pause'", 0)
}
func TestWatchChangeScanReplay(t *testing.T) {
	f := setupReplay(t, true)
	ctx := t.Context()
	cmd, err := f.lib.BeginWatchAction(ctx, f.link, "scan", 0)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := f.ReplayWatches(ctx, f.replayFeed)
	if err != nil {
		t.Fatal(err)
	}
	link, err := f.lib.WatchForSource(ctx, f.link.Provider, f.link.SourceID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.lib.CompleteWatchAction(ctx, cmd, "confirmed", "", "unchanged", false)
	if len(rows) != 0 || err != nil {
		t.Fatal(rows, err)
	}
	t.Logf("scan revision=%d replay=%+v latest=%d final=%v", cmd.Revision, rows, link.Revision, err)
	f.assertCount(t, "watch_changes WHERE action='scan' AND stage='confirmed'", 1)
}
