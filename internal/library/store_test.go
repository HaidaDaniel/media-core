package library

import (
	"context"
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
	if _, err := st.PublishRevision(ctx, base); err != nil {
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
