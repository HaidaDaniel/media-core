package library

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func setupBoundInbox(t *testing.T) (*Store, string) {
	t.Helper()
	s, _, root := newTestStore(t)
	if _, err := s.BindSource(t.Context(), "local", "one", "e1", "ja", "Manual"); err != nil {
		t.Fatal(err)
	}
	return s, root
}

func reviewedImport(t *testing.T, s *Store, name string) InboxImportRequest {
	t.Helper()
	v, err := s.PreviewBoundInbox(t.Context(), name, "local", "one")
	if err != nil {
		t.Fatal(err)
	}
	// Confirm the values a browser would see after encoding over the wire.
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var wire BoundInboxPreview
	if err = json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	return InboxImportRequest{Name: wire.Name, Provider: wire.Provider, SourceID: wire.SourceID,
		EditionID: wire.EditionID, BaseRevision: wire.BaseRevision, PreviewID: wire.PreviewID,
		Language: wire.Language, Title: wire.Title, OverrideDuplicates: len(wire.Duplicates) > 0}
}

func TestBoundInboxEntryAndDuplicateConsent(t *testing.T) {
	s, root := setupBoundInbox(t)
	ctx := t.Context()
	raw := []byte("\n" + strings.Repeat("章", 101) + "\n本文")
	writeInboxFile(t, root, "a.txt", raw)
	writeInboxFile(t, root, "b.txt", raw)
	req := reviewedImport(t, s, "a.txt")
	if !req.OverrideDuplicates || !utf8.ValidString(req.Title) || req.Title != strings.Repeat("章", 66) {
		t.Fatalf("review = %+v", req)
	}
	other := req
	other.Name = "b.txt"
	if _, err := s.ConfirmInboxImport(ctx, other); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("other name: %v", err)
	}
	unchecked := req
	unchecked.OverrideDuplicates = false
	if _, err := s.ConfirmInboxImport(ctx, unchecked); !errors.Is(err, ErrSourceConflict) {
		t.Fatalf("unchecked: %v", err)
	}
	writeInboxFile(t, root, "c.txt", raw)
	if _, err := s.ConfirmInboxImport(ctx, req); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("new duplicate: %v", err)
	}
	fresh := reviewedImport(t, s, "a.txt")
	fresh.DryRun = true
	if out, err := s.ConfirmInboxImport(ctx, fresh); err != nil || out.Status != "validated" {
		t.Fatalf("dry run=%+v %v", out, err)
	}
	if n := countBlobs(t, root); n != 0 {
		t.Fatalf("wrote %d blobs", n)
	}
	fresh.DryRun = false
	if _, err := s.BindSource(ctx, "local", "one", "e1", "ja", "Renamed"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmInboxImport(ctx, fresh); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("renamed target: %v", err)
	}
	if _, err := s.ConfirmInboxImport(ctx, reviewedImport(t, s, "a.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestBoundInboxContainerAndInvalidReplacement(t *testing.T) {
	s, root := setupBoundInbox(t)
	ctx := t.Context()
	raw := buildEPUB(t, "小説", "Author", "")
	writeInboxFile(t, root, "book.epub", raw)
	req := reviewedImport(t, s, "book.epub")
	// Change only the ZIP comment. The spine, metadata and text are identical.
	raw[len(raw)-2] = 1
	raw = append(raw, 'x')
	writeInboxFile(t, root, "book.epub", raw)
	again := reviewedImport(t, s, "book.epub")
	if req.PreviewID == again.PreviewID || req.Title != again.Title {
		t.Fatalf("old=%+v new=%+v", req, again)
	}
	if _, err := s.ConfirmInboxImport(ctx, req); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("container changed: %v", err)
	}
	writeInboxFile(t, root, "book.epub", []byte("unfinished"))
	if _, err := s.ConfirmInboxImport(ctx, again); err == nil {
		t.Fatal("partial replacement accepted")
	}
	data, err := os.ReadFile(filepath.Join(root, "inbox", "book.epub"))
	if err != nil || string(data) != "unfinished" || countBlobs(t, root) != 0 {
		t.Fatalf("entry=%q err=%v", data, err)
	}
}

func TestBoundInboxDirectoryOrderAndHistory(t *testing.T) {
	s, root := setupBoundInbox(t)
	ctx := t.Context()
	dir := writeEntry(t, root, "book", map[string]string{"0003.txt": "third", "0001.txt": "first"})
	req := reviewedImport(t, s, "book")
	if err := os.Rename(filepath.Join(dir, "0003.txt"), filepath.Join(dir, "0005.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmInboxImport(ctx, req); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("renumbered: %v", err)
	}
	req = reviewedImport(t, s, "book")
	pub, err := s.ConfirmInboxImport(ctx, req)
	if err != nil || pub.Chapters != 2 {
		t.Fatalf("publish=%+v err=%v", pub, err)
	}
	if data, _, err := s.ReadChapter(ctx, "local", "one", pub.RevisionID, 5); err != nil || string(data) != "third" {
		t.Fatalf("chapter five=%q err=%v", data, err)
	}
	writeInboxFile(t, root, "latest.txt", []byte("latest"))
	latestReq := reviewedImport(t, s, "latest.txt")
	latest, err := s.ConfirmInboxImport(ctx, latestReq)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []InboxImportRequest{req, reviewedImport(t, s, "book")} {
		if _, err := s.ConfirmInboxImport(ctx, r); !errors.Is(err, ErrRevisionConflict) {
			t.Fatalf("historical replay: %v", err)
		}
	}
	if src, err := s.Source(ctx, "local", "one"); err != nil || src.CurrentRevision != latest.RevisionID {
		t.Fatalf("rolled back: %+v %v", src, err)
	}
	path, err := s.layout.blobPath(SHA256([]byte("latest")))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmInboxImport(ctx, latestReq); !errors.Is(err, ErrNotReady) {
		t.Fatalf("corrupt replay: %v", err)
	}
}

func TestBoundInboxCommitGuardAndRetry(t *testing.T) {
	s, root := setupBoundInbox(t)
	ctx := t.Context()
	writeInboxFile(t, root, "book.txt", []byte("Story\nChapter"))
	req := reviewedImport(t, s, "book.txt")
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER inbox_conflict AFTER UPDATE OF current_revision ON content_sources
      BEGIN UPDATE content_sources SET title='changed' WHERE id=NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmInboxImport(ctx, req); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("target changed at commit: %v", err)
	}
	if src, err := s.Source(ctx, "local", "one"); err != nil || src.CurrentRevision != "" || src.Title != "Manual" {
		t.Fatalf("source=%+v %v", src, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM content_revisions").Scan(&n); err != nil || n != 0 {
		t.Fatalf("count=%d err=%v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, "DROP TRIGGER inbox_conflict"); err != nil {
		t.Fatal(err)
	}
	if result, err := s.ConfirmInboxImport(ctx, req); err != nil || result.Status != "imported" {
		t.Fatalf("retry=%+v err=%v", result, err)
	}
}

func TestBoundInboxConcurrentConfirm(t *testing.T) {
	s, root := setupBoundInbox(t)
	ctx := t.Context()
	writeInboxFile(t, root, "book.txt", []byte("Story\nChapter"))
	req := reviewedImport(t, s, "book.txt")
	start := make(chan struct{})
	type outcome struct {
		result InboxImportResult
		err    error
	}
	done := make(chan outcome, 4)
	for range cap(done) {
		go func() {
			<-start
			r, err := s.ConfirmInboxImport(ctx, req)
			done <- outcome{r, err}
		}()
	}
	close(start)
	counts := map[string]int{}
	var id string
	for range cap(done) {
		out := <-done
		if out.err != nil || out.result.RevisionID == "" || id != "" && out.result.RevisionID != id {
			t.Errorf("confirm=%+v err=%v", out.result, out.err)
		}
		id = out.result.RevisionID
		counts[out.result.Status]++
	}
	if counts["imported"] != 1 || counts["already_present"] != 3 {
		t.Fatalf("outcomes=%v", counts)
	}
}
