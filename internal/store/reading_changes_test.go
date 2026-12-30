package store

import (
	"errors"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestReadingChangesEffectiveRows(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	ctx := domain.Command(t.Context(), domain.MCPStdio)
	w := mustWork(t, db, now, "Changes")
	e, w := mustEdition(t, db, now, w, domain.KindManga)
	anime, _ := mustEdition(t, db, now, w, domain.KindAnime)
	record := func(unit domain.ProgressUnit, pos string, observed time.Time) {
		t.Helper()
		next, err := db.RecordProgress(ctx, now, e.ID, e.Revision, ProgressInput{Unit: unit, Position: pos, ObservedAt: observed}, progressActor(), nil)
		if err != nil {
			t.Fatal(err)
		}
		e = next
	}
	retract := func(id string) {
		t.Helper()
		next, err := db.RetractProgress(ctx, now, e.ID, e.Revision, id, "correction", progressActor(), nil)
		if err != nil {
			t.Fatal(err)
		}
		e = next
	}
	record(domain.UnitChapter, "42", now)
	record(domain.UnitChapter, "142", now)
	rows := progressRows(t, db, e.ID)
	retract(rows[1].ID)
	if *e.Progress[0].Position != "42" {
		t.Fatal("failed to restore 42")
	}
	record(domain.UnitChapter, "3", now.Add(-time.Hour))
	retract(progressRows(t, db, e.ID)[0].ID)
	record(domain.UnitPage, "1", now)
	record(domain.UnitChapter, "1", now)
	record(domain.UnitChapter, "1", now)
	if _, err := db.RecordProgress(ctx, now, e.ID, 0, ProgressInput{Unit: domain.UnitChapter, Position: "8"}, progressActor(), nil); !errors.Is(err, ErrRevisionMismatch) {
		t.Fatalf("stale: %v", err)
	}
	anime = mustSetConsumption(t, db, now, anime, anime.Revision, ConsumptionInput{Value: string(domain.ConsumptionCompleted)})
	e = mustSetIntention(t, db, now, e, e.Revision, IntentionInput{Value: string(domain.IntentionSaved)})
	if anime.Revision != 1 || e.Revision != 8 {
		t.Fatal(anime.Revision, e.Revision)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	events, err := db.DB().Query(`SELECT e.before_revision,e.after_revision,r.unit,coalesce(r.reason,''),coalesce(b.position,''),coalesce(a.position,'')
 FROM change_log e JOIN progress_observations r ON r.id=e.record_id
 LEFT JOIN progress_observations b ON b.id=e.before_id LEFT JOIN progress_observations a ON a.id=e.after_id
 WHERE e.edition_id=? AND e.work_id=? AND e.channel='mcp_stdio' AND e.actor='shared_owner' AND e.before_known ORDER BY e.seq`, e.ID, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer events.Close()
	for i, want := range []string{"chapter:>42", "chapter:42>142", "chapter:142>42correction", "chapter:42>42", "chapter:42>42correction", "page:>1", "chapter:42>1"} {
		var prev, next int
		var unit, reason, before, after string
		if !events.Next() {
			t.Fatal("missing", i, events.Err())
		}
		if err := events.Scan(&prev, &next, &unit, &reason, &before, &after); err != nil {
			t.Fatal(err)
		}
		if got := unit + ":" + before + ">" + after + reason; got != want || prev != i || next != i+1 {
			t.Fatalf("event %d: got %s (%d->%d), want %s", i, got, prev, next, want)
		}
	}
	if events.Next() || events.Err() != nil {
		t.Fatal("unexpected progress event", events.Err())
	}
	var n int
	if err := db.DB().QueryRow(`SELECT count(*) FROM change_log c
 LEFT JOIN consumption_observations v ON v.id=c.after_id
 LEFT JOIN intention_observations i ON i.id=c.after_id
 WHERE (c.edition_id=? AND v.value='completed' AND c.operation='consumption_set')
 OR (c.edition_id=? AND i.value='saved' AND c.operation='intention_set')`, anime.ID, e.ID).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}
func TestReadingChangeFailure(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Rollback")
	e, _ := mustEdition(t, db, now, w, domain.KindManga)
	if _, err := db.DB().Exec("CREATE TRIGGER reject_progress BEFORE INSERT ON change_log BEGIN SELECT RAISE(ABORT,'no event'); END"); err != nil {
		t.Fatal(err)
	}
	_, err := db.RecordProgress(t.Context(), now, e.ID, 0, ProgressInput{Unit: domain.UnitChapter, Position: "42"}, progressActor(), &JournalInput{RequestID: "retry", RequestHash: "hash", Operation: "record_progress"})
	if err == nil {
		t.Fatal("accepted progress without event")
	}
	fresh, err := db.GetEdition(t.Context(), e.ID)
	if err != nil || fresh.Revision != 0 || len(fresh.Progress) != 0 {
		t.Fatal(fresh.Revision, err)
	}
	if j, err := db.LookupJournal(t.Context(), "retry"); err != nil || j != nil {
		t.Fatal(j, err)
	}
}

func TestReadingChangeCorrection(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	w := mustWork(t, db, now, "Correction")
	e, _ := mustEdition(t, db, now, w, domain.KindManga)
	e = mustRecordProgress(t, db, now, e, 0, ProgressInput{Unit: domain.UnitChapter, Position: "5"})
	original := e.Progress[0].ID
	e = mustRecordProgress(t, db, now, e, 1, ProgressInput{Unit: domain.UnitChapter, Position: "4", SupersedesID: &original})
	corrected := e.Progress[0].ID
	e = mustSetConsumption(t, db, now, e, 2, ConsumptionInput{Value: "in_progress"})
	e = mustSetConsumption(t, db, now, e, 3, ConsumptionInput{Value: ConsumptionUnknown})
	e = mustSetIntention(t, db, now, e, 4, IntentionInput{Value: "saved"})
	mustSetIntention(t, db, now, e, 5, IntentionInput{Value: IntentionNone})
	var n int
	err := db.DB().QueryRow(`SELECT count(*) FROM change_log c WHERE c.edition_id=? AND (
 (c.operation='progress_recorded' AND c.before_id=? AND c.after_id=? AND c.record_id=c.after_id)
 OR (c.operation='intention_set' AND c.before_id IS NOT NULL AND c.after_id IN (SELECT id FROM intention_observations WHERE value='none'))
 OR (c.operation='consumption_set' AND c.before_id IS NOT NULL AND c.after_id IN (SELECT id FROM consumption_observations WHERE value='unknown')))`, e.ID, original, corrected).Scan(&n)
	if err != nil || n != 3 {
		t.Fatal(n, err)
	}
}
