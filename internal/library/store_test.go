package library

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/store"
)

func newTestStore(t *testing.T) (*Store, *store.Database, string) {
	t.Helper()
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")
	mdb, err := store.OpenForMaintenance(state)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(mdb.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := mdb.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.DB().Exec(`INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert work: %v", err)
	}
	if _, err := db.DB().Exec(`INSERT INTO editions (id, work_id, kind, revision, created_at, updated_at) VALUES ('e1', 'w1', 'web_novel', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert edition: %v", err)
	}
	st, err := New(db.DB(), root)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	return st, db, root
}

func chapter(n int, text string) InputChapter {
	return InputChapter{Number: n, Title: "chapter", Text: []byte(text)}
}

func countBlobs(t *testing.T, root string) int {
	t.Helper()
	count := 0
	err := filepath.Walk(filepath.Join(root, "blobs"), func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			count++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk blobs: %v", err)
	}
	return count
}

func TestPublishAndReadRevision(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "n2166fe", "e1", "ja", "作品"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	res, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "n2166fe", Language: "ja", Title: "作品",
		Chapters: []InputChapter{chapter(1, "本文1\n"), chapter(2, "本文2\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if res.Status != "published" || res.RevisionID == "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got := countBlobs(t, root); got != 2 {
		t.Fatalf("blobs = %d, want 2", got)
	}
	data, ch, err := st.ReadChapter(ctx, "narou", "n2166fe", res.RevisionID, 2)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "本文2\n" || ch.Filename != "0002.txt" {
		t.Fatalf("unexpected chapter: %q %q", data, ch.Filename)
	}
	src, err := st.Source(ctx, "narou", "n2166fe")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision != res.RevisionID {
		t.Fatalf("current = %q, want %q", src.CurrentRevision, res.RevisionID)
	}
}

func TestRepublishIsIdempotent(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n1", "e1", "ja", "t")
	req := PublishRequest{Provider: "narou", SourceID: "n1", Language: "ja", Title: "t", Chapters: []InputChapter{chapter(1, "a\n")}}
	if _, err := st.PublishRevision(ctx, req); err != nil {
		t.Fatalf("first: %v", err)
	}
	before := countBlobs(t, root)
	res, err := st.PublishRevision(ctx, req)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if res.Status != "already_present" {
		t.Fatalf("status = %q, want already_present", res.Status)
	}
	if after := countBlobs(t, root); after != before {
		t.Fatalf("blobs changed on republish: %d -> %d", before, after)
	}
}

func TestUnchangedChaptersAreNotDuplicated(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n2", "e1", "ja", "t")
	base := PublishRequest{Provider: "narou", SourceID: "n2", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "a\n"), chapter(2, "b\n"), chapter(3, "c\n")}}
	first, err := st.PublishRevision(ctx, base)
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	if got := countBlobs(t, root); got != 3 {
		t.Fatalf("base blobs = %d, want 3", got)
	}
	next := base
	next.Chapters = []InputChapter{chapter(1, "a\n"), chapter(2, "b\n"), chapter(4, "d\n")}
	res, err := st.PublishRevision(ctx, next)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if got := countBlobs(t, root); got != 4 {
		t.Fatalf("blobs after add = %d, want 4 (only chapter 4 is new)", got)
	}
	if len(res.ChapterNumbers) != 3 || res.ChapterNumbers[2] != 4 {
		t.Fatalf("unexpected chapter numbers: %v", res.ChapterNumbers)
	}
	deleted, _, err := st.ReadChapter(ctx, "narou", "n2", first.RevisionID, 3)
	if err != nil || string(deleted) != "c\n" {
		t.Fatalf("deleted chapter history not retained: %q %v", deleted, err)
	}
}

func TestChangedChapterCreatesNewBlobAndHistoryIsKept(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n3", "e1", "ja", "t")
	first, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n3", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "old\n"), chapter(2, "keep\n")}})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n3", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "changed\n"), chapter(2, "keep\n")}})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if first.RevisionID == second.RevisionID {
		t.Fatal("changed chapter should produce a new revision")
	}
	if got := countBlobs(t, root); got != 3 {
		t.Fatalf("blobs = %d, want 3 (old, keep, changed)", got)
	}
	oldData, _, err := st.ReadChapter(ctx, "narou", "n3", first.RevisionID, 1)
	if err != nil || string(oldData) != "old\n" {
		t.Fatalf("old revision not preserved: %q %v", oldData, err)
	}
}

func TestReconcileDetectsMissingBlob(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n4", "e1", "ja", "t")
	res, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n4", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "x\n")}})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	digest := SHA256([]byte("x\n"))
	blob, _ := resolveMustRoot(t, root).blobPath(digest)
	if err := os.Remove(blob); err != nil {
		t.Fatalf("remove blob: %v", err)
	}
	report, err := st.Reconcile(ctx)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if report.OK || len(report.Issues) == 0 {
		t.Fatalf("expected reconcile issues, got %+v", report)
	}
	if report.Issues[0].Revision != res.RevisionID {
		t.Fatalf("unexpected issue: %+v", report.Issues[0])
	}
}

func TestReconcileDetectsOrphanRevision(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n5", "e1", "ja", "t")
	if _, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n5", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "x\n")}}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	orphan := filepath.Join(root, "sources", "narou", "n5", "revisions", strings.Repeat("a", 64))
	if err := os.MkdirAll(orphan, 0o700); err != nil {
		t.Fatalf("mkdir orphan: %v", err)
	}
	report, err := st.Reconcile(ctx)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	found := false
	for _, issue := range report.Issues {
		if issue.Kind == "orphan_revision" {
			found = true
		}
	}
	if !found {
		t.Fatalf("orphan revision not reported: %+v", report)
	}
}

func TestConcurrentIdenticalPublish(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n6", "e1", "ja", "t")
	req := PublishRequest{Provider: "narou", SourceID: "n6", Language: "ja", Title: "t", Chapters: []InputChapter{chapter(1, "x\n")}}
	var wg sync.WaitGroup
	results := make([]PublishResult, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = st.PublishRevision(context.Background(), req)
		}(i)
	}
	wg.Wait()
	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("publish %d: %v", i, errs[i])
		}
		if results[i].RevisionID != results[0].RevisionID {
			t.Fatalf("revision mismatch: %v", results)
		}
	}
	_ = ctx
}

func TestUnsafeIdentityRejected(t *testing.T) {
	st, _, _ := newTestStore(t)
	_, err := st.BindSource(context.Background(), "narou", "../escape", "e1", "ja", "t")
	if err == nil {
		t.Fatal("expected unsafe identity rejection")
	}
}

func resolveMustRoot(t *testing.T, root string) rootLayout {
	t.Helper()
	layout, err := resolveRoot(root)
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}
	return layout
}

func TestInventoryDigestUsesSortedKeyCanonicalJSON(t *testing.T) {
	hash := SHA256([]byte("x\n"))
	chapters := []Chapter{{Number: 1, Filename: "0001.txt", SourceSHA256: hash}}
	got, err := inventoryDigest(chapters)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	canonical := `[{"filename":"0001.txt","number":1,"source_sha256":"` + hash + `"}]`
	want := SHA256([]byte(canonical))
	if got != want {
		t.Fatalf("digest = %s, want sorted-key canonical %s", got, want)
	}
}

func TestReadChapterFailsClosedWhenRevisionDirMissing(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n7", "e1", "ja", "t")
	res, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n7", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "x\n")}})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	revDir := filepath.Join(root, "sources", "narou", "n7", "revisions", res.RevisionID)
	if err := os.RemoveAll(revDir); err != nil {
		t.Fatalf("remove revision dir: %v", err)
	}
	if _, _, err := st.ReadChapter(ctx, "narou", "n7", res.RevisionID, 1); err == nil {
		t.Fatal("expected fail-closed read when the revision directory is missing")
	}
}

func TestRollbackRepointsToOlderRevision(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n8", "e1", "ja", "t")
	first, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n8", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "one\n")}})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n8", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "two\n")}})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if _, err := st.RollbackRevision(ctx, "narou", "n8", first.RevisionID); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	src, err := st.Source(ctx, "narou", "n8")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision != first.RevisionID {
		t.Fatalf("current = %s, want rollback target %s", src.CurrentRevision, first.RevisionID)
	}
	data, _, err := st.ReadChapter(ctx, "narou", "n8", first.RevisionID, 1)
	if err != nil || string(data) != "one\n" {
		t.Fatalf("rolled-back revision unreadable: %q %v", data, err)
	}
	_ = second
}

func TestReconcileReportsOrphanBlobAndSource(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n9", "e1", "ja", "t")
	res, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n9", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "x\n")}})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	// Unreferenced blob.
	orphanBlob := filepath.Join(root, "blobs", "ff", strings.Repeat("f", 64))
	if err := os.MkdirAll(filepath.Dir(orphanBlob), 0o700); err != nil {
		t.Fatalf("mkdir blob: %v", err)
	}
	if err := os.WriteFile(orphanBlob, []byte("orphan"), 0o600); err != nil {
		t.Fatalf("write blob: %v", err)
	}
	// Orphan source tree referencing an existing blob.
	orphanSource := filepath.Join(root, "sources", "narou", "ghost", "revisions", strings.Repeat("b", 64))
	if err := os.MkdirAll(orphanSource, 0o700); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	inv := Inventory{Version: 1, Source: SourceIdentity{Provider: "narou", ID: "ghost"}, Chapters: []Chapter{{Number: 1, Filename: "0001.txt", SourceSHA256: SHA256([]byte("x\n"))}}, InventorySHA256: strings.Repeat("b", 64)}
	raw, _ := json.Marshal(inv)
	if err := os.WriteFile(filepath.Join(orphanSource, "inventory.json"), raw, 0o600); err != nil {
		t.Fatalf("write inventory: %v", err)
	}
	report, err := st.Reconcile(ctx)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	kinds := map[string]bool{}
	for _, issue := range report.Issues {
		kinds[issue.Kind] = true
	}
	for _, want := range []string{"orphan_blob", "orphan_source", "orphan_revision"} {
		if !kinds[want] {
			t.Fatalf("missing %s in %+v", want, report.Issues)
		}
	}
	if report.OK {
		t.Fatal("report should not be OK")
	}
	_ = res
}

func TestNewRejectsSymlinkedLayoutDir(t *testing.T) {
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")
	outside := filepath.Join(base, "outside")
	mdb, err := store.OpenForMaintenance(state)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(mdb.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := mdb.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatalf("mkdir outside: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "sources")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := New(db.DB(), root); err == nil {
		t.Fatal("expected rejection of a symlinked layout directory")
	}
}

func TestDBFailureLeavesCurrentPointerUnchanged(t *testing.T) {
	st, db, root := newTestStore(t)
	ctx := context.Background()
	_, _ = st.BindSource(ctx, "narou", "n10", "e1", "ja", "t")
	first, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n10", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "one\n")}})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := db.DB().Exec(`CREATE TRIGGER abort_publish BEFORE UPDATE OF current_revision ON content_sources BEGIN SELECT RAISE(ABORT, 'boom'); END;`); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	if _, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n10", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "two\n")}}); err == nil {
		t.Fatal("expected publication to fail at the database")
	}
	raw, err := os.ReadFile(filepath.Join(root, "sources", "narou", "n10", "current"))
	if err != nil {
		t.Fatalf("read pointer: %v", err)
	}
	if normalizeCurrent(raw) != first.RevisionID {
		t.Fatalf("current pointer = %q, want unchanged %q", normalizeCurrent(raw), first.RevisionID)
	}
	if _, err := db.DB().Exec(`DROP TRIGGER abort_publish`); err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	if _, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n10", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "two\n")}}); err != nil {
		t.Fatalf("retry after DB recovery: %v", err)
	}
}

func TestPublishRejectsSymlinkedProviderDir(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "n11", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	outside := t.TempDir()
	provider := filepath.Join(root, "sources", "narou")
	if err := os.Symlink(outside, provider); err != nil {
		t.Fatalf("symlink provider: %v", err)
	}
	if _, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n11", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "x\n")}}); err == nil {
		t.Fatal("expected rejection of a symlinked provider directory")
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatalf("read outside: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("publication escaped the library root: %v", entries)
	}
}
