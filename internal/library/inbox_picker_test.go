package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInboxListingBoundedAndSafe(t *testing.T) {
	s, _, root := newTestStore(t)
	ctx := t.Context()
	list, err := s.ListInbox(ctx)
	if err != nil || list.Entries == nil || len(list.Entries) != 0 || list.Truncated {
		t.Fatalf("empty=%+v err=%v", list, err)
	}
	for _, name := range []string{"story.txt", "作者.epub", "paper.PDF", "skip.zip", ".draft.txt", "spoof\u202e.txt", "hidden\n.txt", "leading\t.txt", " filename.txt"} {
		writeInboxFile(t, root, name, []byte("Private data"))
	}
	writeEntry(t, root, "Sparse book", map[string]string{"0002.txt": "private"})
	path := filepath.Join(root, "inbox")
	if err := os.Symlink(filepath.Join(path, "story.txt"), filepath.Join(path, "link.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(path, "Sparse book"), filepath.Join(path, "directory")); err != nil {
		t.Fatal(err)
	}
	list, err = s.ListInbox(ctx)
	if err != nil || list.Truncated || len(list.Entries) != 4 {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	var labels []string
	for _, e := range list.Entries {
		labels = append(labels, e.Label)
		resolved, err := s.PickInboxEntry(ctx, e.Handle)
		if err != nil || resolved != e.Label {
			t.Fatalf("resolved=%q err=%v", resolved, err)
		}
	}
	if !reflect.DeepEqual(labels, []string{"Sparse book", "paper.PDF", "story.txt", "作者.epub"}) {
		t.Fatal(labels)
	}
	for _, bad := range []string{"", ".", "..", "./story.txt", "story.txt", filepath.Join(path, "story.txt")} {
		if _, err := s.PickInboxEntry(ctx, bad); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("handle %q: %v", bad, err)
		}
	}
	for i := range maxInboxStagedScan + 3 {
		writeInboxFile(t, root, fmt.Sprintf("%03d.txt", i), []byte("empty"))
	}
	list, err = s.ListInbox(ctx)
	if err != nil || !list.Truncated || len(list.Entries) > maxInboxStagedScan || countBlobs(t, root) != 0 {
		t.Fatalf("bounded=%+v err=%v", list, err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".old", path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListInbox(ctx); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("symlinked inbox: %v", err)
	}
}
