//go:build linux

package acquisition

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestMountDownloader(t *testing.T) {
	_, _, root := newEngineTest(t, nil)
	db, err := store.Open(filepath.Join(filepath.Dir(root), "state"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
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
	lib, err := m.NewStore(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	dl := &fakeDownloader{}
	engine := New(lib, Config{Downloader: dl})
	run := func(id string) error {
		seedSource(t, lib, id)
		job, err := lib.CreateAcquisitionJob(t.Context(), library.DownloadJobInput{Provider: "narou", SourceID: id, MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event"})
		if err != nil {
			t.Fatal(err)
		}
		_, err = engine.RunJob(t.Context(), job.ID)
		return err
	}
	if err = run("n1"); err != nil {
		t.Fatal(err)
	}
	dl.before = func() {
		if err := os.Rename(root, root+".away"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err = run("n2"); !errors.Is(err, library.ErrMountUnavailable) {
		t.Fatalf("unexpected result: %v", err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("fallback writes %v %v", entries, err)
	}
	if src, err := lib.Source(t.Context(), "narou", "n2"); err != nil || src.CurrentRevision != "" {
		t.Fatalf("unexpected publication: %v %v", src, err)
	}
}
