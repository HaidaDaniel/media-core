//go:build linux

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
)

func TestLibraryMountCachedService(t *testing.T) {
	_, db, _, root := newLibraryService(t)
	defer db.Close()
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	marker := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(root, ".media-core-root"), []byte(marker+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var stat syscall.Stat_t
	if err := syscall.Stat(root, &stat); err != nil {
		t.Fatal(err)
	}
	m, err := library.PinMount(root, fmt.Sprintf("%d:%d:%s", stat.Dev, stat.Ino, marker))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	svc := NewService(db, WithMountedLibrary(root, m))
	ctx := t.Context()
	_, edition := librarySeedEntry(t, svc, "guard")
	if _, err = svc.BindLibrarySource(ctx, BindSourceRequest{Provider: "narou", SourceID: "n1", EditionID: edition, Language: "ja", Title: "Book"}); err != nil {
		t.Fatal(err)
	}
	req := PublishRevisionRequest{Provider: "narou", SourceID: "n1", Language: "ja", Title: "Book", Chapters: []PublishChapter{{Number: 1, Text: "one"}}}
	first, err := svc.PublishLibraryRevision(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	read := func() (ReaderPage, error) {
		return svc.ReadOriginal(ctx, edition, "narou", "n1", first.RevisionID, 1, 0, 10)
	}
	unavailable := func(err error) {
		t.Helper()
		var e *AppError
		if !errors.As(err, &e) || e.Code != ErrStorageError || strings.Contains(e.Message, root) {
			t.Fatalf("unexpected public response %v", err)
		}
	}
	if err = os.Rename(root, root+".away"); err != nil {
		t.Fatal(err)
	}
	_, err = read()
	unavailable(err)
	if _, err = os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("reader initialized missing storage")
	}
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	req.Chapters[0].Text = "two"
	_, err = svc.PublishLibraryRevision(ctx, req)
	unavailable(err)
	if entries, err := os.ReadDir(root); err != nil || len(entries) > 0 {
		t.Fatalf("unexpected fallback writes %v %v", entries, err)
	}
	if err = os.Remove(root); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(root+".away", root); err != nil {
		t.Fatal(err)
	}
	if p, err := read(); err != nil || p.Text != "one" {
		t.Fatalf("reader retry %v %v", p, err)
	}
	second, err := svc.PublishLibraryRevision(ctx, req)
	if err != nil || first.RevisionID == second.RevisionID {
		t.Fatalf("publish retry %v %v", second, err)
	}
	if _, err = svc.PublishLibraryRevision(ctx, req); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.DB().QueryRow("SELECT count(*) FROM content_revisions").Scan(&count); err != nil || count != 2 {
		t.Fatalf("revisions %v, %v", count, err)
	}
	if _, err := os.Stat(filepath.Join(root, "sources", "narou", "n1", "current")); err != nil {
		t.Fatal(err)
	}
}
