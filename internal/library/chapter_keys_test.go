package library

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestChapterKeysOrderAndReplay(t *testing.T) {
	s, db, root := newTestStore(t)
	ctx := t.Context()
	src, err := s.BindSource(ctx, "narou", "n1234a", "e1", "ja", "Example")
	if err != nil {
		t.Fatal(err)
	}
	pub := func(inputs ...InputChapter) PublishResult {
		r, err := s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Example", Language: "ja", Chapters: inputs})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := pub(chapter(1, "one"), chapter(3, "three"), chapter(8, "half"), chapter(9, "extra"), chapter(15, "before"), chapter(16, "II"))
	manifest := func() []byte {
		inv, err := s.GetInventory(ctx, "narou", "n1234a", first.RevisionID)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(inv)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := manifest()
	load := func(rev string, gen int) ChapterOrder {
		o, err := s.ChapterOrder(ctx, src.SourceID, rev, gen)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	original := load(first.RevisionID, 0)
	a := slices.Clone(original.Entries)
	if len(a) != 6 || a[0].Number != 1 || a[1].Number != 3 || a[0].Key == "" || a[0].Key == a[1].Key {
		t.Fatal(original)
	}
	a[0].ExternalID = "N1234A/1"
	a[2].Kind, a[2].Label, a[2].ExternalID = "fractional", "1.5", "N1234A/1.5"
	a[3].Kind, a[3].Label = "extra", "Extra A"
	a[4].Kind, a[4].Label = "prologue", "Start"
	a[5].Kind, a[5].Label = "volume", "Volume II"
	confirmed := original
	confirmed.Entries = []ChapterPlacement{a[4], a[0], a[2], a[3], a[5], a[1]}
	for i := 0; i < 2; i++ {
		saved, err := s.ConfirmChapterOrder(ctx, confirmed)
		if err != nil || saved.Generation != 2 || !reflect.DeepEqual(saved, load(first.RevisionID, 0)) {
			t.Fatalf("confirm %d: %+v %v", i, saved, err)
		}
	}
	if !reflect.DeepEqual(original, load(first.RevisionID, 1)) {
		t.Fatal("old order mutated")
	}
	if _, err := s.ConfirmChapterOrder(ctx, original); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("stale order accepted", err)
	}
	second := load(first.RevisionID, 2)
	second.Entries[2], second.Entries[3] = second.Entries[3], second.Entries[2]
	third, err := s.ConfirmChapterOrder(ctx, second)
	if err != nil || third.Generation != 3 || third.Entries[3] != a[2] || third.Entries[2] != a[3] {
		t.Fatalf("resort %v %v", third, err)
	}
	if !bytes.Equal(before, manifest()) {
		t.Fatal("changed inventory wire bytes")
	}
	data, record, err := s.ReadChapter(ctx, "narou", "n1234a", first.RevisionID, 8)
	if err != nil || string(data) != "half" || record.Filename != "0008.txt" {
		t.Fatalf("integer read: %q %+v %v", data, record, err)
	}
	if _, _, err := s.ReadChapter(ctx, "narou", "n1234a", first.RevisionID, 2); !errors.Is(err, ErrRevisionNotFound) {
		t.Fatal("synthesized gap")
	}
	if countBlobs(t, root) != 6 {
		t.Fatal("created content")
	}
	conflict := third
	conflict.Entries = slices.Clone(third.Entries)
	conflict.Entries[0].ExternalID = "new-before"
	conflict.Entries[1].ExternalID = "replacement"
	if _, err := s.ConfirmChapterOrder(ctx, conflict); !errors.Is(err, ErrSourceConflict) {
		t.Fatal("replaced external ID", err)
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM chapter_keys WHERE external_id='new-before'").Scan(&n); err != nil || n != 0 {
		t.Fatal("partial confirmation", n, err)
	}
	conflict.Entries[1] = a[0]
	conflict.Entries[5].ExternalID = a[0].ExternalID
	if _, err := s.ConfirmChapterOrder(ctx, conflict); !errors.Is(err, ErrSourceConflict) {
		t.Fatal("renumbered", err)
	}
	if !reflect.DeepEqual(third, load(first.RevisionID, 0)) {
		t.Fatal("failed confirmations wrote an order")
	}
	pub(chapter(1, "edited"))
	newer := pub(chapter(1, "edited"), chapter(8, "more"))
	after := load(newer.RevisionID, 0)
	if after.Entries[0] != a[0] || after.Entries[1] != a[2] {
		t.Fatalf("lost identity on reappearance: %+v", after)
	}
	if _, err := s.ConfirmChapterOrder(ctx, third); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("obsolete revision edited", err)
	}
}

func TestChapterKeysRejectUnknownPlacement(t *testing.T) {
	s, _, _ := newTestStore(t)
	ctx := t.Context()
	src, err := s.BindSource(ctx, "local", "story", "e1", "ja", "Example")
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.PublishRevision(ctx, PublishRequest{Provider: "local", SourceID: "story", Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(1, "I"), chapter(2, "II")}})
	if err != nil {
		t.Fatal(err)
	}
	order, err := s.ChapterOrder(ctx, src.SourceID, r.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []func([]ChapterPlacement){
		func(es []ChapterPlacement) { es[0].Key = "unknown" },
		func(es []ChapterPlacement) { es[1] = es[0] },
		func(es []ChapterPlacement) { es[0].Label = "1.5" },
		func(es []ChapterPlacement) { es[0].Kind = "unknown" },
		func(es []ChapterPlacement) { es[0].ExternalID = "bad\x00id" },
	} {
		test := order
		test.Entries = slices.Clone(order.Entries)
		change(test.Entries)
		if _, err := s.ConfirmChapterOrder(ctx, test); err == nil {
			t.Fatalf("accepted %+v", test)
		}
	}
}

func TestChapterKeysRollback(t *testing.T) {
	s, _, _ := newTestStore(t)
	ctx := t.Context()
	src, err := s.BindSource(ctx, "narou", "n1234a", "e1", "ja", "Example")
	if err != nil {
		t.Fatal(err)
	}
	pub := func(text string) string {
		t.Helper()
		r, err := s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(3, text)}})
		if err != nil {
			t.Fatal(err)
		}
		return r.RevisionID
	}
	get := func(r string) ChapterOrder {
		o, err := s.ChapterOrder(ctx, src.SourceID, r, 0)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	a := pub("a")
	b := pub("b")
	reviewed := get(b)
	reviewed.Entries[0].Kind = "extra"
	reviewed.Entries[0].Label = "Extra A"
	reviewed.Entries[0].ExternalID = "N1234A/3"
	if _, err = s.ConfirmChapterOrder(ctx, reviewed); err != nil {
		t.Fatal(err)
	}
	if _, ok := get(b).Entries[0].NarouNumber("n1234a"); ok {
		t.Fatal("granted on b")
	}
	if _, err = s.RollbackRevision(ctx, "narou", "n1234a", a); err != nil {
		t.Fatal(err)
	}
	if _, ok := get(a).Entries[0].NarouNumber("n1234a"); ok {
		t.Fatal("granted on a")
	}
	c := pub("c")
	if got := get(c).Entries[0]; got != get(a).Entries[0] {
		t.Fatalf("mixed placement after rollback: %+v", got)
	}
	mismatched := get(c)
	mismatched.Entries[0].ExternalID = "another"
	if _, err := s.ConfirmChapterOrder(ctx, mismatched); !errors.Is(err, ErrSourceConflict) {
		t.Fatal("forgot external binding after rollback", err)
	}
	if n, ok := get(c).Entries[0].NarouNumber("n1234a"); ok {
		t.Fatalf("eligible for fetch as chapter %d without any confirmed numeric chapter", n)
	}
}

func TestChapterKeysPostCASRollback(t *testing.T) {
	s, db, _ := newTestStore(t)
	ctx := t.Context()
	_, err := s.BindSource(ctx, "narou", "n1234a", "e1", "ja", "Example")
	if err != nil {
		t.Fatal(err)
	}
	reject := errors.New("CAS guard failure")
	_, err = s.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Example", Language: "ja", Chapters: []InputChapter{chapter(2, "A")}, PostCASGuard: func(*sql.Tx) error { return reject }})
	if !errors.Is(err, reject) {
		t.Fatal(err)
	}
	for _, table := range []string{"chapter_keys", "chapter_order", "content_chapters"} {
		var n int
		if err := db.DB().QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatal(table, n, err)
		}
	}
}
