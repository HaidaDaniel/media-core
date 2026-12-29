package library

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrMountUnavailable deliberately omits paths, device numbers and permissions.
var ErrMountUnavailable = errors.New("library: configured storage unavailable or changed")

// Mount is owned by the command, shared by its readers and writers, and
// closed only after they stop. A nil mount preserves local, unguarded use.
type Mount struct {
	root     string
	dir      *os.File
	anchor   string
	identity mountIdentity
	inspect  func(string) (mountIdentity, error)
}

type mountIdentity struct {
	device, inode, mountID uint64
	marker                 string
}

// PinMount never creates the root or learns the expected identity from a
// potentially unmounted path. Hold the actual directory across operations,
// including the downloader child. Rechecking a pathname alone races mkdir.
func PinMount(root, expected string) (*Mount, error) {
	if expected == "" {
		return nil, nil
	}
	if !filepath.IsAbs(root) || root == "/" || filepath.Clean(root) != root {
		return nil, ErrMountUnavailable
	}
	dir, id, err := openMount(root)
	if err != nil {
		return nil, ErrMountUnavailable
	}
	m := &Mount{root: root, dir: dir, identity: id, inspect: inspectMount,
		anchor: fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), dir.Fd())}
	if expected != fmt.Sprintf("%d:%d:%s", id.device, id.inode, id.marker) || m.Check() != nil {
		m.Close()
		return nil, ErrMountUnavailable
	}
	return m, nil
}

func (m *Mount) Close() {
	if m != nil {
		_ = m.dir.Close()
	}
}

// Check rejects a detached, remounted or replaced root. Verify that procfs
// can still resolve the pinned file before using descriptor-relative paths.
func (m *Mount) Check() error {
	if m == nil {
		return nil
	}
	id, err := m.inspect(m.root)
	if err != nil || id != m.identity {
		return ErrMountUnavailable
	}
	return m.checkAnchor()
}

// After detachment only rollback of an uncommitted manifest may still
// use this descriptor. Never reopen the configured pathname for cleanup.
func (m *Mount) checkAnchor() error {
	if m == nil {
		return nil
	}
	pinned, err := m.dir.Stat()
	if err != nil {
		return ErrMountUnavailable
	}
	alias, err := os.Stat(m.anchor)
	if err != nil || !os.SameFile(pinned, alias) {
		return ErrMountUnavailable
	}
	return nil
}

// Path returns a stable directory reference for the supplied configured
// root. The original pathname is never used as a fallback.
func (m *Mount) Path(root string) (string, error) {
	if m == nil {
		return root, nil
	}
	if root != m.root || m.Check() != nil {
		return "", ErrMountUnavailable
	}
	return m.anchor, nil
}

func (m *Mount) layout(root string) (rootLayout, error) {
	if m == nil {
		return resolveRoot(root)
	}
	anchor, err := m.Path(root)
	if err != nil {
		return rootLayout{}, err
	}
	return layoutAt(anchor, m), nil
}

// NewStore validates the mount before initializing any fixed subdirectory.
func (m *Mount) NewStore(db *sql.DB, root string) (*Store, error) {
	return m.openStore(db, root, true)
}

// OpenExisting validates storage without creating directories.
func (m *Mount) OpenExisting(db *sql.DB, root string) (*Store, error) {
	return m.openStore(db, root, false)
}

func (m *Mount) openStore(db *sql.DB, root string, create bool) (*Store, error) {
	if db == nil {
		return nil, fmt.Errorf("library: database is required")
	}
	layout, err := m.layout(root)
	if err != nil {
		return nil, err
	}
	if err := layout.checkLayout(create); err != nil {
		return nil, err
	}
	return &Store{db: db, layout: layout}, nil
}

// CheckStorage also applies to an acquisition engine retaining a Store.
func (s *Store) CheckStorage() error { return s.layout.mount.Check() }

// CanonicalStagingPath supplies the only permitted resolution of a pinned
// output path. Never trust the downloader's proposed resolution.
func (s *Store) CanonicalStagingPath(path string) (string, error) {
	if err := s.CheckStorage(); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(s.layout.staging, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", ErrUnsafePath
	}
	return filepath.Join(s.Root(), "staging", rel), nil
}

func (s *Store) commitOnStorage(tx *sql.Tx) error {
	if err := s.CheckStorage(); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
