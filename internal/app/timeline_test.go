package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestTimelinePaging(t *testing.T) {
	s := newTestService(t)
	instant := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return instant }
	create := func(name string) string {
		r, err := s.CreateLibraryEntry(domain.Command(t.Context(), domain.Web), baseReq(t, name, name))
		if err != nil {
			t.Fatal(err)
		}
		return r.WorkID
	}
	first := create("first")
	second := create("second")
	third := create("third")
	query := TimelineQuery{Limit: 2, Actor: "shared_owner", Channel: "web", Operation: "entry_created", From: "2026-05-02T12:00:00Z", Until: "2026-05-02T12:00:01Z"}
	page, err := s.ListChanges(t.Context(), query)
	if err != nil || len(page.Items) != 2 || page.Items[0].WorkID != third || page.Items[1].WorkID != second || page.NextCursor == "" || page.Items[1].RecordedAt != page.Items[0].RecordedAt {
		t.Fatal(page, err)
	}
	q := query
	q.Cursor = page.NextCursor
	create("newer")
	last, err := s.ListChanges(t.Context(), q)
	if err != nil || len(last.Items) != 1 || last.Items[0].WorkID != first || last.HighWater != page.HighWater || last.NextCursor != "" {
		t.Fatal(last, err)
	}
	for _, alter := range []func(*TimelineQuery){
		func(c *TimelineQuery) { c.WorkID = first }, func(c *TimelineQuery) { c.Limit = 1 }, func(c *TimelineQuery) { c.Channel = "cli" }, func(c *TimelineQuery) { c.Operation = "archived" }, func(c *TimelineQuery) { c.Until = "" }, func(c *TimelineQuery) { c.Cursor += "A" }, func(c *TimelineQuery) { c.GroupID = page.Items[0].GroupID },
	} {
		changed := q
		alter(&changed)
		if _, err := s.ListChanges(t.Context(), changed); err == nil || appError(t, err).Code != ErrInvalidArgument {
			t.Fatal(changed, err)
		}
	}
	group, err := s.ListChanges(t.Context(), TimelineQuery{GroupID: page.Items[0].GroupID})
	if err != nil || len(group.Items) != 1 || group.Items[0].Seq != page.Items[0].Seq {
		t.Fatal(group, err)
	}
}

func TestTimelineRetainedTitles(t *testing.T) {
	s := newTestService(t)
	ctx := domain.Command(t.Context(), domain.Web)
	entry, err := s.CreateLibraryEntry(ctx, baseReq(t, "a", "Original", "Revised"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.db.GetWork(ctx, entry.WorkID)
	if err != nil {
		t.Fatal(err)
	}
	change := titleReq("set", w.ID, w.Revision)
	change.Preferred = &w.Titles[1].ID
	updated, err := s.CorrectWorkTitles(ctx, change)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ArchiveWork(ctx, mustBase(t, "arch", updated.Revision), w.ID, true); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListChanges(ctx, TimelineQuery{WorkID: w.ID, Operation: "titles_changed"})
	if err != nil || len(page.Items) != 1 || !page.Items[0].Archived {
		t.Fatal(page, err)
	}
	detail, err := s.GetChange(ctx, page.Items[0].Seq)
	if err != nil || len(detail.Titles) != 2 {
		t.Fatal(detail, err)
	}
	for _, d := range detail.Titles {
		if d.Before == "preferred" && d.Text != "Original" || d.After == "preferred" && d.Text != "Revised" {
			t.Fatal(d)
		}
	}
	if _, err := s.GetChange(ctx, 9999); err == nil || appError(t, err).Code != ErrNotFound {
		t.Fatal(err)
	}
}

func TestTimelineHiddenDraft(t *testing.T) {
	f := setupReplay(t, true)
	ctx := domain.Command(t.Context(), domain.MCPStdio)
	rev, err := f.lib.PublishRevision(ctx, library.PublishRequest{Provider: "narou", SourceID: "n1234a", Title: "Fixture", Language: "ja", Chapters: []library.InputChapter{{Number: 1, Text: []byte("private-original")}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := f.lib.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: f.link.EditionID, SourceRevision: rev.RevisionID, Language: "ru", TranslatorRunID: "private-run"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.lib.PutTranslationChapter(ctx, v.ID, 1, []byte("private-text"), ""); err != nil {
		t.Fatal(err)
	}
	page, err := f.ListChanges(ctx, TimelineQuery{EditionID: f.link.EditionID, Operation: "translation_changed"})
	if err != nil || len(page.Items) != 2 || page.Items[1].Stage != "draft" {
		t.Fatal(page, err)
	}
	d, err := f.GetChange(ctx, page.Items[0].Seq)
	if err != nil || d.VersionID != v.ID || d.SelectionSeq != nil {
		t.Fatal(d, err)
	}
	b, _ := json.Marshal([]any{page, d})
	if strings.Contains(string(b), "private-") {
		t.Fatal("draft contents disclosed")
	}
}
