package library

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// rootLayout resolves the fixed subdirectories of a library root.
type rootLayout struct {
	mount        *Mount
	root         string
	blobs        string
	sources      string
	translations string
	artwork      string
	staging      string
	inbox        string
	quarantine   string
	snapshots    string
}

// resolveRoot validates an absolute, non-symlinked library root and returns
// its layout. It does not create anything; EnsureLayout does that only when a
// command explicitly needs it.
func resolveRoot(root string) (rootLayout, error) {
	if strings.TrimSpace(root) == "" {
		return rootLayout{}, fmt.Errorf("library root is required")
	}
	if !filepath.IsAbs(root) {
		return rootLayout{}, fmt.Errorf("library root %q must be an absolute path", root)
	}
	abs := filepath.Clean(root)
	if abs == string(filepath.Separator) {
		return rootLayout{}, fmt.Errorf("library root must not be the filesystem root")
	}
	if info, err := os.Lstat(abs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return rootLayout{}, fmt.Errorf("library root %q must not be a symlink", abs)
		}
		if !info.IsDir() {
			return rootLayout{}, fmt.Errorf("library root %q is not a directory", abs)
		}
	} else if !os.IsNotExist(err) {
		return rootLayout{}, fmt.Errorf("library root: %w", err)
	}
	for parent := filepath.Dir(abs); parent != abs && parent != string(filepath.Separator); parent = filepath.Dir(parent) {
		if info, err := os.Lstat(parent); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return rootLayout{}, fmt.Errorf("library root parent %q must not be a symlink", parent)
		}
	}
	return layoutAt(abs, nil), nil
}

func layoutAt(abs string, m *Mount) rootLayout {
	return rootLayout{
		mount:        m,
		root:         abs,
		blobs:        filepath.Join(abs, "blobs"),
		sources:      filepath.Join(abs, "sources"),
		translations: filepath.Join(abs, "translations"),
		artwork:      filepath.Join(abs, "artwork"),
		staging:      filepath.Join(abs, "staging"),
		inbox:        filepath.Join(abs, "inbox"),
		quarantine:   filepath.Join(abs, "quarantine"),
		snapshots:    filepath.Join(abs, "snapshots"),
	}
}

// Read requests must validate the same directories without bootstrapping
// an empty replacement tree when the configured volume disappears.
func (l rootLayout) checkLayout(create bool) error {
	for _, dir := range []string{l.root, l.blobs, l.sources, l.translations, l.artwork, l.staging, l.inbox, l.quarantine, l.snapshots} {
		if err := l.mount.Check(); err != nil {
			return err
		}
		if l.mount != nil && dir == l.root {
			continue
		}
		if create {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return fmt.Errorf("library: create %q: %w", dir, err)
			}
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return fmt.Errorf("library: stat %q: %w", dir, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %q must not be a symlink", ErrUnsafePath, dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("library: %q is not a directory", dir)
		}
	}
	if err := sameFilesystem(l.staging, l.sources); err != nil {
		return err
	}
	if err := sameFilesystem(l.staging, l.blobs); err != nil {
		return err
	}
	return l.mount.Check()
}

// sameFilesystem reports whether two existing paths live on one filesystem;
// atomic rename requires it.
func sameFilesystem(a, b string) error {
	same, err := sameDevice(a, b)
	if err != nil {
		return fmt.Errorf("library: compare filesystems: %w", err)
	}
	if !same {
		return fmt.Errorf("library: %q and %q must share one filesystem for atomic publication", a, b)
	}
	return nil
}

// sourceDir returns the canonical source directory after validating identity.
func (l rootLayout) sourceDir(provider, sourceID string) (string, error) {
	if !validSourceID(provider) || !validSourceID(sourceID) {
		return "", fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, sourceID)
	}
	return filepath.Join(l.sources, provider, sourceID), nil
}

// blobPath returns the content-addressed blob path for a validated hash.
func (l rootLayout) blobPath(digest string) (string, error) {
	if !validSHA(digest) {
		return "", fmt.Errorf("%w: invalid blob hash %q", ErrUnsafePath, digest)
	}
	return filepath.Join(l.blobs, digest[:2], digest), nil
}

// secureMkdirAll creates target and its missing components strictly below
// root, refusing to traverse an existing symlink or non-directory component.
func (l rootLayout) secureMkdirAll(target string) error {
	if err := l.mount.Check(); err != nil {
		return err
	}
	rel, err := filepath.Rel(l.root, target)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: %q escapes the library root", ErrUnsafePath, target)
	}
	cur := l.root
	if info, err := os.Lstat(cur); l.mount == nil && err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %q must not be a symlink", ErrUnsafePath, cur)
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		switch {
		case err == nil:
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("%w: %q must not be a symlink", ErrUnsafePath, cur)
			}
			if !info.IsDir() {
				return fmt.Errorf("library: %q is not a directory", cur)
			}
		case os.IsNotExist(err):
			if err := l.mount.Check(); err != nil {
				return err
			}
			if err := os.Mkdir(cur, 0o700); err != nil && !os.IsExist(err) {
				return fmt.Errorf("library: create %q: %w", cur, err)
			}
			if info, err := os.Lstat(cur); err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return fmt.Errorf("%w: %q changed while creating", ErrUnsafePath, cur)
			}
		default:
			return fmt.Errorf("library: stat %q: %w", cur, err)
		}
	}
	return nil
}

// ensureSourceDir securely creates and returns a source directory.
func (l rootLayout) ensureSourceDir(provider, sourceID string) (string, error) {
	dir, err := l.sourceDir(provider, sourceID)
	if err != nil {
		return "", err
	}
	if err := l.secureMkdirAll(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// ensureBlobDir securely creates the two-level blob prefix directory.
func (l rootLayout) ensureBlobDir(digest string) (string, error) {
	path, err := l.blobPath(digest)
	if err != nil {
		return "", err
	}
	if err := l.secureMkdirAll(filepath.Dir(path)); err != nil {
		return "", err
	}
	return path, nil
}

// secureReadFile reads a regular file strictly below the library root without
// following any symlink component. A path outside the root, a symlink at any
// level, or a non-regular target is reported as ErrUnsafePath.
func (s *Store) secureReadFile(path string) ([]byte, error) {
	if err := s.CheckStorage(); err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(s.layout.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("%w: %q is outside the library root", ErrUnsafePath, path)
	}
	cur := s.layout.root
	parts := strings.Split(rel, string(filepath.Separator))
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: %q is a symlink", ErrUnsafePath, cur)
		}
		if i == len(parts)-1 {
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%w: %q is not a regular file", ErrUnsafePath, cur)
			}
		} else if !info.IsDir() {
			return nil, fmt.Errorf("%w: %q is not a directory", ErrUnsafePath, cur)
		}
	}
	return os.ReadFile(path)
}
