package store

import (
	"encoding/json"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"strings"
	"testing"
)

func TestTimelinePrivateFields(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Story")
	e, w := mustEdition(t, db, now, w, domain.KindBook)
	w = mustAddWorkNote(t, db, now, w, strings.Repeat("private-note ", 500))
	ctx := domain.Command(t.Context(), domain.Web)
	a, err := db.SaveArtwork(ctx, ArtworkInput{WorkID: w.ID, EditionID: &e.ID, Provider: "manual", ExternalID: "1", Title: "private-caption", SourceURL: "https://example.org/book", AttributionURL: "https://example.org", Kind: "book", LocalRef: "private-path", MIMEType: "image/jpeg", ByteSize: 1, Provenance: "manual"}, now, false)
	if err != nil {
		t.Fatal(err)
	}
	high, _, err := db.TimelineBoundary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.Timeline(ctx, TimelineFilter{WorkID: w.ID, Limit: 20, High: high})
	if err != nil {
		t.Fatal(err)
	}
	var note, cover bool
	for _, r := range rows {
		d, err := db.TimelineDetail(ctx, r.Seq)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(d)
		if strings.Contains(string(b), "private-") || strings.Contains(string(b), "example.org") || len(b) > 3000 {
			t.Fatal("unbounded or disclosed metadata")
		}
		if r.Operation == string(NoteCreated) {
			note = true
		}
		if r.Operation == string(CoverSelected) && r.RecordID == a.ID && r.Reason == "cache_unverified" && r.Undo == "unavailable" {
			cover = true
		}
	}
	if !note || !cover {
		t.Fatal("missing events", len(rows))
	}
}
