package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/store"
)

func watchFixture(t *testing.T) (*Store, *store.Database, WatchLink) {
	t.Helper()
	s, db, _ := newTestStore(t)
	if _, err := s.BindSource(t.Context(), "narou", "n1234a", "e1", "ja", "Example"); err != nil {
		t.Fatal(err)
	}
	w, err := s.ConfirmWatch(t.Context(), WatchIdentity{Producer: " Watcher ", WatchID: "watch", PublicationID: "pub", RemoteSourceID: "src", Provider: "Narou", SourceID: "N1234A", EditionID: "e1"}, false)
	if err != nil || w.Owned || w.Desired != "active" || w.Observed != "unknown" || w.Producer != "watcher" || w.SourceID != "n1234a" {
		t.Fatalf("confirmation %+v %v", w, err)
	}
	return s, db, w
}

func watchRaw(id int) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"schema_version":"1.0","event_id":"event_%d","watch_id":"watch","publication_id":"pub","source_id":"src","external_work_reference":"ncode:N1234A"}`, id))
}

func TestWatchLinkLifecycle(t *testing.T) {
	s, db, w := watchFixture(t)
	ctx := t.Context()
	if dup, err := s.ConfirmWatch(ctx, w.WatchIdentity, false); err != nil || dup != w {
		t.Fatalf("duplicate: %+v %v", dup, err)
	}
	if _, err := s.ConfirmWatch(ctx, w.WatchIdentity, true); !errors.Is(err, ErrSourceConflict) {
		t.Fatalf("ownership escalation: %v", err)
	}
	for _, field := range []string{"edition", "producer", "watch", "source", "remote", "publication"} {
		id := w.WatchIdentity
		switch field {
		case "edition":
			id.EditionID = "other"
		case "producer":
			id.Producer = "other"
		case "watch":
			id.WatchID = "other"
		case "source":
			id.SourceID = "other"
		case "remote":
			id.RemoteSourceID = "other"
		case "publication":
			id.PublicationID = "other"
		}
		if _, err := s.ConfirmWatch(ctx, id, false); !errors.Is(err, ErrSourceConflict) {
			t.Fatalf("conflicting %s accepted: %v", field, err)
		}
	}
	if _, err := s.SetAcquisitionPolicy(ctx, "narou", "n1234a", PolicyAutomatic, true); err != nil {
		t.Fatal(err)
	}
	page := WatchObservation{State: "active", Generation: "g2", NextCursor: "event_1", Events: []json.RawMessage{watchRaw(1), watchRaw(1)}}
	current, err := s.ObserveWatch(ctx, w, page)
	if err != nil || current.Cursor != "event_1" || current.Generation != "g2" {
		t.Fatalf("observe %+v %v", current, err)
	}
	paused, err := s.SetWatchDesired(ctx, current, "paused")
	if err != nil || paused.Desired != "paused" || paused.Observed != "active" {
		t.Fatalf("desired vs observed: %+v %v", paused, err)
	}
	if _, err := s.ObserveWatch(ctx, current, page); !errors.Is(err, ErrSourceConflict) {
		t.Fatal("stale revision accepted")
	}
	next, err := s.ObserveWatch(ctx, paused, WatchObservation{State: "unavailable", NextCursor: "different"})
	if err != nil || next.Cursor != current.Cursor || next.Generation != "g2" {
		t.Fatalf("lost checkpoint %+v %v", next, err)
	}
	detached, err := s.SetWatchDesired(ctx, next, "detached")
	if err != nil {
		t.Fatal(err)
	}
	state, root := filepath.Dir(db.Path()), s.Root()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err = New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	if dup, err := s.ConfirmWatch(ctx, w.WatchIdentity, false); err != nil || dup != detached {
		t.Fatalf("stale confirmation %+v %v", dup, err)
	}
	if _, err := s.ObserveWatch(ctx, detached, page); !errors.Is(err, ErrSourceConflict) {
		t.Fatal("detached watch consumed event")
	}
	if got, err := s.WatchForSource(ctx, w.Provider, w.SourceID); err != nil || got != detached {
		t.Fatalf("lost link %+v %v", got, err)
	}
	policy, err := s.GetAcquisitionPolicy(ctx, w.Provider, w.SourceID)
	if err != nil || policy.Enabled {
		t.Fatal("reactivated automation")
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_inbox WHERE metadata_done=0 AND acquisition_done=0").Scan(&n); err != nil || n != 1 {
		t.Fatalf("pending %d %v", n, err)
	}
}

func TestWatchLinkPageAtomicity(t *testing.T) {
	s, db, w := watchFixture(t)
	ctx := t.Context()
	page := WatchObservation{State: "active", Generation: "g1", NextCursor: "one", Events: []json.RawMessage{watchRaw(1)}}
	w, err := s.ObserveWatch(ctx, w, page)
	if err != nil {
		t.Fatal(err)
	}
	page.Events = []json.RawMessage{append(watchRaw(1), ' ')}
	w, err = s.ObserveWatch(ctx, w, page)
	if err != nil {
		t.Fatal(err)
	}
	raw := watchRaw(1)
	bad := append(raw[:len(raw)-1], `,"count_delta":1}`...)
	for _, test := range []struct {
		event json.RawMessage
		want  error
	}{
		{bad, ErrSourceConflict}, {json.RawMessage(`{"schema_version":"1.0","event_id":"e","watch_id":"wrong"}`), ErrSourceConflict},
		{make([]byte, 262145), ErrInvalidInput},
	} {
		page.Events = []json.RawMessage{watchRaw(2), test.event}
		page.NextCursor = "two"
		if _, err := s.ObserveWatch(ctx, w, page); !errors.Is(err, test.want) {
			t.Fatalf("invalid page %v", err)
		}
	}
	page.Events = nil
	for i := 2; i <= MaxWatchPending+1; i++ {
		page.Events = append(page.Events, watchRaw(i))
	}
	if _, err := s.ObserveWatch(ctx, w, page); !errors.Is(err, ErrWatchInboxFull) {
		t.Fatalf("full: %v", err)
	}
	if got, err := s.WatchForSource(ctx, w.Provider, w.SourceID); err != nil || got != w {
		t.Fatalf("cursor moved %+v %v", got, err)
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM watch_inbox").Scan(&n); err != nil || n != 1 {
		t.Fatalf("partial writes %d %v", n, err)
	}
	page.Events = page.Events[:1]
	if got, err := s.ObserveWatch(ctx, w, page); err != nil || got.Cursor != "two" {
		t.Fatalf("retry %+v %v", got, err)
	}
}

func TestWatchLinkNumericReplay(t *testing.T) {
	s, _, w := watchFixture(t)
	observe := func(num string) error {
		raw := watchRaw(1)
		event := append(raw[:len(raw)-1], `,"extension":`+num+"}"...)
		next, err := s.ObserveWatch(t.Context(), w, WatchObservation{State: "active", Events: []json.RawMessage{event}})
		if err == nil {
			w = next
		}
		return err
	}
	for _, n := range []string{"9007199254740992", "9007199254740992.0"} {
		if err := observe(n); err != nil {
			t.Fatal(err)
		}
	}
	if err := observe("9007199254740993"); !errors.Is(err, ErrSourceConflict) {
		t.Fatal(err)
	}
}
