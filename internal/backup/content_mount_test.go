//go:build linux

package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestMountPairedBackup(t *testing.T) {
	opts := pairedOptions(t)
	root := opts.LibraryRoot
	marker := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(root, ".media-core-root"), []byte(marker+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var st syscall.Stat_t
	if err := syscall.Stat(root, &st); err != nil {
		t.Fatal(err)
	}
	opts.LibraryIdentity = fmt.Sprintf("%d:%d:%s", st.Dev, st.Ino, marker)
	old := archivePrePublishHook
	defer func() { archivePrePublishHook = old }()
	swapped := false
	archivePrePublishHook = func(string) {
		if err := os.Rename(root, root+".away"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		swapped = true
	}
	if _, err := Create(t.Context(), opts); err == nil || !swapped {
		t.Fatalf("replacement: swapped=%v err=%v", swapped, err)
	}
	archivePrePublishHook = nil
	if _, err := os.Stat(filepath.Join(opts.DestDir, opts.Name)); !os.IsNotExist(err) {
		t.Fatal("archive published")
	}
	if _, err := Create(t.Context(), opts); err == nil {
		t.Fatal("accepted replacement on reopen")
	}
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root+".away", root); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(t.Context(), opts); err != nil {
		t.Fatalf("retry: %v", err)
	}
}
