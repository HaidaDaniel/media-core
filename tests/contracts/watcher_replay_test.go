package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// list_events returns EventsResult directly as structuredContent. Only CLI
// wraps this in {schema_version,ok,data}. This adapter stays in tests.
func decodeEventTool(raw []byte) ([]byte, *importer.Decoded, error) {
	var tool struct {
		IsError bool            `json:"isError"`
		Content json.RawMessage `json:"structuredContent"`
	}
	if err := json.Unmarshal(raw, &tool); err != nil {
		return nil, nil, err
	}
	if tool.IsError {
		return nil, nil, errors.New("tool error: reconcile before resuming")
	}
	var data struct {
		Events []json.RawMessage `json:"events"`
		Next   *string           `json:"next_cursor"`
	}
	if err := json.Unmarshal(tool.Content, &data); err != nil || data.Next == nil || data.Events == nil {
		return nil, nil, errors.New("incomplete event page")
	}
	envelope := append(append([]byte(`{"schema_version":"1.0","ok":true,"data":`), tool.Content...), '}')
	decoded, err := importer.DecodeBytes(envelope, 0, 100)
	if err != nil {
		return nil, nil, err
	}
	last := ""
	for _, event := range decoded.Events {
		var binding watchBinding
		if err := json.Unmarshal(event.Raw, &binding); err != nil || binding != fixtureBinding ||
			event.ExternalWorkRef == nil || *event.ExternalWorkRef != binding.Work ||
			event.Publication == nil || event.Publication.SourceType != "naro" ||
			event.Publication.OriginalURL != "https://ncode.syosetu.com/n1234a/" {
			return nil, nil, errors.New("event outside watch binding")
		}
		// Acquisition can fall back to flat chapter fields when arrays
		// are empty. Only the nested producer shape is negotiated here.
		if event.ReleaseID != nil || event.ReleaseNumber != nil || event.ReleaseURL != nil || event.ReleaseTitle != nil {
			return nil, nil, errors.New("flat release fields in nested watcher page")
		}
		if len(event.ReleaseIDs) != len(event.Releases) {
			return nil, nil, errors.New("inconsistent releases")
		}
		for i, r := range event.Releases {
			if r.Number == nil {
				return nil, nil, errors.New("missing chapter number")
			}
			n, err := strconv.Atoi(*r.Number)
			if err != nil || n < 1 || strconv.Itoa(n) != *r.Number || r.Kind != "chapter" ||
				r.ExternalID != "N1234A/"+*r.Number || event.ReleaseIDs[i] != r.ExternalID ||
				r.URL == nil || *r.URL != "https://ncode.syosetu.com/n1234a/"+*r.Number+"/" {
				return nil, nil, fmt.Errorf("unexpected release identity %q", r.ExternalID)
			}
		}
		last = event.EventID
	}
	if *data.Next != last {
		return nil, nil, errors.New("cursor does not match the last event")
	}
	return envelope, decoded, nil
}

func afterAppliedPage(previous string, page *importer.Decoded) string {
	if page == nil || len(page.Events) == 0 || page.NextCursor == nil || *page.NextCursor == "" {
		return previous
	}
	return *page.NextCursor
}

func watcherDB(t *testing.T, state, root string, seed bool) (*store.Database, *library.Store) {
	t.Helper()
	if seed {
		d, err := store.OpenForMaintenance(state)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.RunMigrations(d.DB()); err != nil {
			d.Close()
			t.Fatal(err)
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	if seed {
		const now = "2026-12-01T00:00:00.000Z"
		if _, err := db.DB().Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES ('w',0,?,?)`, now, now); err != nil {
			t.Fatal(err)
		}
		if _, err := db.DB().Exec(`INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES ('e','w','web_novel',0,?,?)`, now, now); err != nil {
			t.Fatal(err)
		}
		if _, err := lib.BindSource(t.Context(), "narou", "n1234a", "e", "ja", "Example"); err != nil {
			t.Fatal(err)
		}
	}
	return db, lib
}

func importPage(t *testing.T, db *store.Database, raw []byte) app.ImportResult {
	t.Helper()
	report, err := app.NewService(db).ImportEvents(t.Context(), app.ImportRequest{RequestID: "watcher-example",
		Actor: app.Actor{Principal: "local", Origin: domain.OriginUser}, Raw: raw})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func checkWatchState(t *testing.T, db *store.Database, imports, applied, chapters, jobs int) {
	t.Helper()
	for table, want := range map[string]int{"import_events": imports, "acquisition_event_state": applied, "acquisition_remote_chapters": chapters, "download_jobs": jobs} {
		var got int
		if err := db.DB().QueryRow("SELECT count(*) FROM " + table).Scan(&got); err != nil || got != want {
			t.Fatalf("%s rows %d, want %d: %v", table, got, want, err)
		}
	}
}

func TestWatcherInterruptedReplay(t *testing.T) {
	ctx := t.Context()
	state, root := t.TempDir(), t.TempDir()
	db, lib := watcherDB(t, state, root, true)
	wire, page, err := decodeEventTool(watcherFixture(t, "events-mcp"))
	if err != nil {
		t.Fatal(err)
	}
	cli := watcherFixture(t, "events-cli")
	checkWireRoundTrip(t, cli, json.RawMessage(wire))
	if len(page.Events) != 2 || page.Events[0].EventID != "evt_001" || page.Events[1].EventID != "evt_002" ||
		page.Events[0].DetectedAt == nil || page.Events[1].DetectedAt == nil || *page.Events[0].DetectedAt != *page.Events[1].DetectedAt ||
		page.Events[0].CurrentCount == nil || *page.Events[0].CurrentCount != 212 {
		t.Fatalf("bad same-time page: %+v", page)
	}
	report := importPage(t, db, cli)
	if report.Imported != 2 || report.Items[0].EventID != "evt_001" || report.Items[1].EventID != "evt_002" {
		t.Fatalf("first import: %+v", report)
	}
	first, err := acquisition.New(lib, acquisition.Config{}).SyncEvents(ctx, page.Events[:1])
	if err != nil || first.Ignored != 1 || first.Events[0].Status != "count_only" {
		t.Fatalf("count-only: %+v %v", first, err)
	}
	checkWatchState(t, db, 2, 1, 0, 0)
	// Stop between consumers, before checkpoint. Restart both services and
	// replay the entire page rather than guessing which event ran last.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, lib = watcherDB(t, state, root, false)
	checkWatchState(t, db, 2, 1, 0, 0)
	if got := importPage(t, db, wire); got.Replayed != 2 || got.Imported != 0 {
		t.Fatalf("replay: %+v", got)
	}
	engine := acquisition.New(lib, acquisition.Config{})
	resumed, err := engine.SyncEvents(ctx, page.Events)
	if err != nil || resumed.Replayed != 1 || resumed.Queued != 1 || resumed.Events[1].EventID != "evt_002" {
		t.Fatalf("resume: %+v %v", resumed, err)
	}
	job, err := lib.GetDownloadJob(ctx, resumed.Events[1].JobID)
	if err != nil || job.Provider != "narou" || job.SourceID != "n1234a" || !slices.Equal(job.MissingChapters, []int{212}) {
		t.Fatalf("job: %+v %v", job, err)
	}
	again, err := engine.SyncEvents(ctx, page.Events)
	if err != nil || again.Replayed != 2 || again.Queued != 0 || again.Events[1].JobID != job.ID {
		t.Fatalf("again: %+v %v", again, err)
	}
	checkWatchState(t, db, 2, 2, 1, 1)
	cursor := afterAppliedPage("", page)
	_, empty, err := decodeEventTool(watcherFixture(t, "events-empty"))
	if err != nil || cursor != "evt_002" || afterAppliedPage(cursor, empty) != cursor {
		t.Fatalf("empty page reset cursor %q: %v", cursor, err)
	}
	_, lost, err := decodeEventTool(watcherFixture(t, "cursor-lost"))
	if err == nil || lost != nil || afterAppliedPage(cursor, lost) != cursor {
		t.Fatal("lost cursor treated as a success")
	}
	conflict := bytes.Replace(wire, []byte("Part 212"), []byte("Different"), 1)
	if got := importPage(t, db, conflict); got.Conflicts != 1 || got.Replayed != 1 {
		t.Fatalf("conflict: %+v", got)
	}
	if got := importPage(t, db, cli); got.Replayed != 2 {
		t.Fatalf("overwrote original: %+v", got)
	}
	checkWatchState(t, db, 2, 2, 1, 1)

	raw, changes, err := decodeEventTool(watcherFixture(t, "events-reappear"))
	if err != nil || len(changes.Events) != 2 {
		t.Fatalf("changes: %v", err)
	}
	if got := importPage(t, db, raw); got.Imported != 2 {
		t.Fatalf("import changes: %+v", got)
	}
	for i, event := range changes.Events {
		if _, err := engine.SyncEvents(ctx, []importer.Event{event}); err != nil {
			t.Fatal(err)
		}
		chapters, err := lib.ListRemoteChapters(ctx, "narou", "n1234a", true)
		if err != nil || len(chapters) != 1 || chapters[0].ReleaseID != "N1234A/212" || (chapters[0].RemovedAt != "") != (i == 0) {
			t.Fatalf("after %s: %+v %v", event.EventID, chapters, err)
		}
	}
	checkWatchState(t, db, 4, 4, 1, 1)
}

func TestWatcherRejectsIncompatiblePageBeforeEffects(t *testing.T) {
	db, _ := watcherDB(t, t.TempDir(), t.TempDir(), true)
	cli := watcherFixture(t, "events-cli")
	last := bytes.LastIndex(cli, []byte(`"schema_version": "1.0"`))
	if last < 0 {
		t.Fatal("missing event version")
	}
	for _, raw := range [][]byte{
		append(bytes.Clone(cli[:last]), bytes.Replace(cli[last:], []byte("1.0"), []byte("2.0"), 1)...),
		bytes.Replace(watcherFixture(t, "events-cli"), []byte(`"schema_version": "1.0"`), []byte(`"schema_version": "2.0"`), 1),
	} {
		_, err := app.NewService(db).ImportEvents(t.Context(), app.ImportRequest{Raw: raw})
		var appErr *app.AppError
		if !errors.As(err, &appErr) || appErr.Code != app.ErrInvalidArgument {
			t.Fatalf("unsupported major accepted: %v", err)
		}
		checkWatchState(t, db, 0, 0, 0, 0)
	}
	for _, tc := range []struct{ from, to string }{
		{`"external_work_reference":`, `"external_work_ref":"ncode:N7777B","external_work_reference":`},
		{`"release_ids": []`, `"release_number":"301","release_id":"N7777B/301","release_ids":[]`},
		{`"release_ids": []`, `"release_number":"301","release_ids":[]`},
		{`"release_ids": [`, `"release_url":"https://ncode.syosetu.com/n7777b/212/","release_ids":[`},
		{"watch_fixture", "watch_other"}, {"pub_fixture", "pub_other"}, {"src_fixture", "src_other"},
		{"ncode:N1234A", "ncode:N7777B"}, {"n1234a/", "n7777b/"}, {"N1234A/212", "N7777B/212"},
		{"evt_002", "evt_foreign"}, {"1.0", "2.0"},
		{`"number": "212"`, `"number": "213"`},
		{`"structuredContent":`, `"isError":true,"structuredContent":`},
	} {
		raw := watcherFixture(t, "events-mcp")
		// Change just the last occurrence so even a good prefix cannot leak.
		idx := bytes.LastIndex(raw, []byte(tc.from))
		if idx < 0 {
			t.Fatalf("missing %q", tc.from)
		}
		bad := bytes.Replace(raw[idx:], []byte(tc.from), []byte(tc.to), 1)
		if wire, decoded, err := decodeEventTool(append(raw[:idx], bad...)); err == nil || wire != nil || decoded != nil {
			t.Fatalf("accepted %s", tc.to)
		}
		checkWatchState(t, db, 0, 0, 0, 0)
	}
}
