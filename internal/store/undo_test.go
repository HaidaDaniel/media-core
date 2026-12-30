package store

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func undoFixture(t *testing.T, db *Database) Edition {
	t.Helper()
	w := mustWork(t, db, libraryNow(), "Reading")
	e, _ := mustEdition(t, db, libraryNow(), w, domain.KindManga)
	return e
}
func lastUndo(t *testing.T, db *Database) UndoTarget {
	t.Helper()
	high, _, err := db.TimelineBoundary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := db.PreviewUndo(t.Context(), high)
	if err != nil {
		t.Fatal(err)
	}
	return plan.Target
}
func undoJournal(key string) JournalInput {
	return JournalInput{RequestID: key, Operation: "undo_change", Actor: "test", RequestHash: "hash"}
}
func checkUndo(t *testing.T, db *Database, key string) Edition {
	t.Helper()
	target := lastUndo(t, db)
	receipt, err := db.ApplyUndo(t.Context(), libraryNow(), target, undoJournal(key))
	if err != nil || receipt.Revision != target.Revision+1 || receipt.Reverses != target.Seq {
		t.Fatal(receipt, err)
	}
	e, err := db.GetEdition(t.Context(), target.EditionID)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestUndoProgress(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	e := undoFixture(t, db)
	e = mustSetConsumption(t, db, now, e, e.Revision, ConsumptionInput{Value: "completed"})
	e = mustSetIntention(t, db, now, e, e.Revision, IntentionInput{Value: "saved"})
	e = mustRecordProgress(t, db, now, e, e.Revision, ProgressInput{Unit: domain.UnitPage, Position: "8"})
	for _, pos := range []string{"42", "142"} {
		e = mustRecordProgress(t, db, now, e, e.Revision, ProgressInput{Unit: domain.UnitChapter, Position: pos})
	}
	target := lastUndo(t, db)
	bad := target
	bad.WorkID = e.ID
	if _, err := db.ApplyUndo(t.Context(), now, bad, undoJournal("typo")); !errors.Is(err, ErrUndoStale) {
		t.Fatal(err)
	}
	receipt, err := db.ApplyUndo(t.Context(), now, target, undoJournal("undo"))
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	again, err := db.ApplyUndo(t.Context(), now, target, undoJournal("undo"))
	if err != nil || again != receipt {
		t.Fatal(again, err)
	}
	if _, err = db.ApplyUndo(t.Context(), now, target, undoJournal("again")); !errors.Is(err, ErrUndoReversed) {
		t.Fatal(err)
	}
	fresh, err := db.GetEdition(t.Context(), e.ID)
	if err != nil || fresh.Revision != 6 || len(fresh.Progress) != 2 || *fresh.Progress[0].Position != "42" || *fresh.Progress[1].Position != "8" || fresh.Consumption.Value != "completed" || fresh.Intention.Value != "saved" || len(progressRows(t, db, e.ID)) != 4 {
		t.Fatal(fresh, err)
	}
	detail, err := db.TimelineDetail(t.Context(), receipt.Seq)
	if err != nil || detail.Change.Reverses == nil || *detail.Change.Reverses != target.Seq || detail.Change.Undo != "reversal" {
		t.Fatal(detail, err)
	}
	t.Log("reopened: chapter 42 -> 142 -> 42, page 8, completed and saved, revision 6, identical receipt")
}
func TestUndoStale(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	e := undoFixture(t, db)
	var target UndoTarget
	for i, pos := range []string{"42", "142", "143", "142"} {
		e = mustRecordProgress(t, db, libraryNow(), e, e.Revision, ProgressInput{Unit: domain.UnitChapter, Position: pos})
		if i == 1 {
			target = lastUndo(t, db)
		}
		if i >= 2 {
			if _, err := db.ApplyUndo(t.Context(), libraryNow(), target, undoJournal("stale")); !errors.Is(err, ErrUndoStale) {
				t.Fatal(err)
			}
			if _, err := db.PreviewUndo(t.Context(), target.Seq); !errors.Is(err, ErrUndoStale) {
				t.Fatal(err)
			}
			t.Log("revision", e.Revision, "keeps", pos)
		}
	}
	if len(progressRows(t, db, e.ID)) != 4 {
		t.Fatal("extra correction")
	}
}
func TestUndoObservationKinds(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	now := libraryNow()
	e := undoFixture(t, db)
	total, label := "45", "part"
	e = mustRecordProgress(t, db, now, e, 0, ProgressInput{Unit: domain.UnitVolume, Position: "4.5", Label: &label, Total: &total})
	e = mustRecordProgress(t, db, now, e, e.Revision, ProgressInput{Unit: domain.UnitVolume, Position: "5", SupersedesID: &e.Progress[0].ID})
	e = checkUndo(t, db, "supersede")
	if *e.Progress[0].Position != "4.5" || *e.Progress[0].Total != total || *e.Progress[0].Label != label {
		t.Fatal(e.Progress)
	}
	if _, err := db.RetractProgress(t.Context(), now, e.ID, e.Revision, e.Progress[0].ID, "mistake", progressActor(), nil); err != nil {
		t.Fatal(err)
	}
	e = checkUndo(t, db, "retract")
	if *e.Progress[0].Position != "4.5" {
		t.Fatal(e.Progress)
	}
	e = mustSetIntention(t, db, now, e, e.Revision, IntentionInput{Value: "saved"})
	e = mustSetIntention(t, db, now, e, e.Revision, IntentionInput{Value: IntentionNone})
	e = checkUndo(t, db, "intent")
	if e.Intention.Value != "saved" {
		t.Fatal(e.Intention)
	}
	e = mustSetConsumption(t, db, now, e, e.Revision, ConsumptionInput{Value: "completed"})
	e = mustSetConsumption(t, db, now, e, e.Revision, ConsumptionInput{Value: ConsumptionUnknown, SupersedesID: &e.Consumption.ID})
	e = checkUndo(t, db, "consumption")
	if e.Consumption.Value != "completed" {
		t.Fatal(e.Consumption)
	}
	e = mustRecordProgress(t, db, now, e, e.Revision, ProgressInput{Unit: domain.UnitVolume, Position: "3", ObservedAt: now.Add(-time.Hour)})
	if _, err := db.PreviewUndo(t.Context(), getHigh(t, db)); !errors.Is(err, ErrUndoUnsupported) {
		t.Fatal(err)
	}
}
func getHigh(t *testing.T, db *Database) int64 {
	t.Helper()
	n, _, err := db.TimelineBoundary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestUndoProcesses(t *testing.T) {
	if dir := os.Getenv("MC_TEST_UNDO_DIR"); dir != "" {
		var target UndoTarget
		if err := json.Unmarshal([]byte(os.Getenv("MC_TEST_UNDO_TARGET")), &target); err != nil {
			t.Fatal(err)
		}
		db, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		_, err = db.ApplyUndo(t.Context(), libraryNow(), target, undoJournal(os.Getenv("MC_TEST_UNDO_KEY")))
		if err == nil {
			t.Log("winner")
		} else if errors.Is(err, ErrUndoReversed) {
			t.Log("loser")
		} else {
			t.Fatal(err)
		}
		return
	}
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer db.Close()
	e := undoFixture(t, db)
	mustRecordProgress(t, db, libraryNow(), e, 0, ProgressInput{Unit: domain.UnitChapter, Position: "42"})
	target := lastUndo(t, db)
	if _, err := db.DB().Exec("CREATE TRIGGER stop_receipt BEFORE INSERT ON mutation_journal BEGIN SELECT RAISE(ABORT,'stop'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ApplyUndo(t.Context(), libraryNow(), target, undoJournal("rollback")); err == nil || getHigh(t, db) != target.Seq || len(progressRows(t, db, e.ID)) != 1 {
		t.Fatal("partial undo")
	}
	if _, err := db.DB().Exec("DROP TRIGGER stop_receipt"); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(target)
	out := make(chan string, 2)
	for _, key := range []string{"p1", "p2"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestUndoProcesses$", "-test.v")
		cmd.Env = append(os.Environ(), "MC_TEST_UNDO_DIR="+dir, "MC_TEST_UNDO_TARGET="+string(b), "MC_TEST_UNDO_KEY="+key)
		go func() {
			v, err := cmd.CombinedOutput()
			if err != nil {
				t.Error(string(v), err)
			}
			out <- string(v)
		}()
	}
	result := (<-out) + (<-out)
	if strings.Count(result, "winner") != 1 || strings.Count(result, "loser") != 1 || getHigh(t, db) != target.Seq+1 {
		t.Fatal(result)
	}
	t.Log("receipt failure rolled back; two processes: one applied, one already reversed")
}

func TestUndoProgressAttributes(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	e := undoFixture(t, db)
	now := libraryNow()
	for _, a := range [][2]string{{"100", "old"}, {"200", "new"}} {
		e = mustRecordProgress(t, db, now, e, e.Revision, ProgressInput{Unit: domain.UnitChapter, Position: "42", Total: &a[0], Label: &a[1]})
	}
	p, err := db.PreviewUndo(t.Context(), getHigh(t, db))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var preview struct {
		Current, Restore struct {
			Value, Total string
			Label        string `json:"progress_label"`
		}
	}
	if err = json.Unmarshal(data, &preview); err != nil {
		t.Fatal(err)
	}
	if preview.Current.Value != "42" || preview.Current.Total != "200" || preview.Current.Label != "new" || preview.Restore.Value != "42" || preview.Restore.Total != "100" || preview.Restore.Label != "old" {
		t.Fatal(string(data))
	}
	e = checkUndo(t, db, "attributes")
	if *e.Progress[0].Total != "100" || *e.Progress[0].Label != "old" {
		t.Fatal(e.Progress)
	}
	t.Log("preview and result: 42/200 new to 42/100 old")
}
