//go:build linux

package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestMountRejectsLinkedAncestors(t *testing.T) {
	_, m, root := pinnedStore(t)
	id := m.identity
	expected := fmt.Sprintf("%d:%d:%s", id.device, id.inode, id.marker)
	alias := filepath.Join(t.TempDir(), "parent")
	if err := os.Symlink(filepath.Dir(root), alias); err != nil {
		t.Fatal(err)
	}
	throughAlias := filepath.Join(alias, filepath.Base(root))
	if p, err := PinMount(throughAlias, expected); !errors.Is(err, ErrMountUnavailable) {
		p.Close()
		t.Fatalf("followed linked ancestor: %v", err)
	}
	for _, invalid := range []string{"", ".", "/", "relative", root + "/../" + filepath.Base(root), root + "//"} {
		if fd, err := openMountDir(invalid); err == nil {
			unix.Close(fd)
			t.Fatalf("accepted %q", invalid)
		}
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestMountChecksMarkerDescriptor(t *testing.T) {
	_, m, root := pinnedStore(t)
	dir := int(m.dir.Fd())
	if _, err := readMountMarker(dir, m.identity.mountID+1); !errors.Is(err, ErrMountUnavailable) {
		t.Fatalf("accepted foreign mount: %v", err)
	}
	marker := filepath.Join(root, ".media-core-root")
	extra := filepath.Join(root, "other")
	if err := os.Link(marker, extra); err != nil {
		t.Fatal(err)
	}
	reject := func() {
		t.Helper()
		if err := m.Check(); !errors.Is(err, ErrMountUnavailable) {
			t.Fatalf("accepted invalid marker: %v", err)
		}
	}
	reject()
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extra, marker); err != nil {
		t.Fatal(err)
	}
	reject()
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(marker, 0600); err != nil {
		t.Fatal(err)
	}
	reject()
}
