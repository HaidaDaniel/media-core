package backup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// ContentManifest is bound to the DB digest in the same v3 manifest. File
// names are relative to library/. No absolute host paths or credentials.
type ContentManifest struct {
	Directories []string         `json:"directories"`
	Files       []ContentFile    `json:"files"`
	Rows        map[string]int64 `json:"rows"`
}

type ContentFile struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Only persistent library subtrees. The operator protects configuration
// and credentials separately. In-flight staging must never be replayed.
var contentDirs = []string{"artwork", "blobs", "inbox", "quarantine", "snapshots", "sources", "translations"}

func validateContentPaths(root, state, dest, final string) error {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil || !filepath.IsAbs(root) || root != canonical || root == "/" {
		return fmt.Errorf("%w: require an existing canonical library root", ErrInvalid)
	}
	if insideStateDir(root, state) || insideStateDir(state, root) ||
		insideStateDir(root, dest) || insideStateDir(final, root) {
		return fmt.Errorf("%w: overlapping library, state or archive paths", ErrInvalid)
	}
	return nil
}

type contentSnapshot struct {
	configuredRoot string
	identity       fs.FileInfo
	database       contentEntry
	root           *os.Root
	conn           *sql.Conn // PRAGMA data_version comparisons require the same connection
	version        int64
	entries        []contentEntry
}

type contentEntry struct {
	name string
	info fs.FileInfo
}

func (s *contentSnapshot) close() {
	s.root.Close()
	s.conn.Close()
}

func planContent(ctx context.Context, db *sql.DB, srcPath, root, configuredRoot, staging string) (*contentSnapshot, error) {
	// data_version is scoped to the open SQLite database. Also pin the
	// actual file, since a replacement can leave that connection unchanged.
	dbInfo, err := os.Lstat(srcPath)
	if err != nil {
		return nil, err
	}
	if !dbInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: invalid source database", ErrInvalid)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	identity, err := dir.Stat(".")
	if err != nil {
		dir.Close()
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		dir.Close()
		return nil, err
	}
	s := &contentSnapshot{configuredRoot: configuredRoot, root: dir, identity: identity, database: contentEntry{srcPath, dbInfo}, conn: conn}
	if err = conn.QueryRowContext(ctx, "PRAGMA data_version").Scan(&s.version); err == nil {
		s.entries, err = scanContent(ctx, dir)
	}
	if err == nil {
		err = checkCapacity(staging, s.entries)
	}
	if err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func scanContent(ctx context.Context, root *os.Root) ([]contentEntry, error) {
	return scanTrees(ctx, root, contentDirs)
}

func scanTrees(ctx context.Context, root *os.Root, dirs []string) ([]contentEntry, error) {
	var entries []contentEntry
	for _, dir := range dirs {
		info, err := root.Lstat(dir)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%w: invalid library directory %q", ErrInvalid, dir)
		}
		err = fs.WalkDir(root.FS(), dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !utf8.ValidString(name) || (!info.IsDir() && !info.Mode().IsRegular()) {
				return fmt.Errorf("%w: invalid library entry %q", ErrInvalid, name)
			}
			if stat, ok := info.Sys().(*syscall.Stat_t); ok && !info.IsDir() && stat.Nlink != 1 {
				return fmt.Errorf("%w: linked library file %q", ErrInvalid, name)
			}
			if name != "." {
				entries = append(entries, contentEntry{name, info})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return entries, nil
}

// Lower bound in allocated blocks. The DB and manifest can require more.
// A later ENOSPC is still fatal and never publishes a partial archive.
func checkCapacity(staging string, entries []contentEntry) error {
	var stat unix.Statfs_t
	if err := unix.Statfs(staging, &stat); err != nil {
		return err
	}
	return requireBlocks(entries, uint64(stat.Bavail), uint64(stat.Bsize))
}

func requireBlocks(entries []contentEntry, available, blockSize uint64) error {
	if blockSize == 0 {
		return errors.New("backup: unknown destination block size")
	}
	for _, entry := range entries {
		blocks := uint64(1)
		if !entry.info.IsDir() && entry.info.Size() > 0 {
			blocks += (uint64(entry.info.Size()) - 1) / blockSize
		}
		if blocks > available {
			return fmt.Errorf("backup: insufficient library space: %w", unix.ENOSPC)
		}
		available -= blocks
	}
	return nil
}

func (e contentEntry) matches(info fs.FileInfo) bool {
	return os.SameFile(e.info, info) && e.info.Mode() == info.Mode() &&
		e.info.Size() == info.Size() && e.info.ModTime().Equal(info.ModTime())
}

func (s *contentSnapshot) capture(ctx context.Context, snapPath, staging string) (*ContentManifest, error) {
	root := filepath.Join(staging, "library")
	if err := os.Mkdir(root, 0700); err != nil {
		return nil, err
	}
	manifest := &ContentManifest{Files: []ContentFile{}, Rows: map[string]int64{}}
	for _, e := range s.entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		target := filepath.Join(root, e.name)
		if e.info.IsDir() {
			manifest.Directories = append(manifest.Directories, e.name)
			if err := os.Mkdir(target, 0700); err != nil {
				return nil, err
			}
			continue
		}
		file, err := e.copyFile(ctx, s.root, target)
		if err != nil {
			return nil, err
		}
		manifest.Files = append(manifest.Files, file)
	}
	if err := checkReferences(ctx, snapPath, root, manifest); err != nil {
		return nil, err
	}
	return manifest, nil
}

func (e contentEntry) copyFile(ctx context.Context, root *os.Root, target string) (ContentFile, error) {
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return ContentFile{}, err
	}
	file, err := e.transfer(ctx, root, out)
	if err == nil {
		err = out.Sync()
	}
	return file, errors.Join(err, out.Close())
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func (e contentEntry) transfer(ctx context.Context, root *os.Root, out io.Writer) (ContentFile, error) {
	in, err := root.OpenFile(e.name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return ContentFile{}, err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil || !e.matches(info) {
		return ContentFile{}, fmt.Errorf("backup: library changed at %q", e.name)
	}
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(out, h), cancelReader{ctx, io.LimitReader(in, info.Size()+1)})
	if err != nil {
		return ContentFile{}, err
	}
	if size != info.Size() {
		return ContentFile{}, fmt.Errorf("backup: library size changed at %q", e.name)
	}
	return ContentFile{e.name, size, hex.EncodeToString(h.Sum(nil))}, nil
}

// Re-read the source even on filesystems with coarse timestamps. The
// exclusive lock cannot by itself stop a separate operator inbox writer.
func (s *contentSnapshot) validate(ctx context.Context, staging string, m Manifest) error {
	if err := verifyStaging(staging, m); err != nil {
		return err
	}
	files := m.Library.Files
	for _, e := range s.entries {
		if e.info.IsDir() {
			continue
		}
		f, err := e.transfer(ctx, s.root, io.Discard)
		if err != nil {
			return err
		}
		if len(files) == 0 || f != files[0] {
			return fmt.Errorf("backup: source changed at %q", e.name)
		}
		files = files[1:]
		h, err := hashFile(filepath.Join(staging, "library", e.name))
		if err != nil || h != f.SHA256 {
			return fmt.Errorf("backup: incomplete staged file %q", e.name)
		}
	}
	info, err := os.Lstat(s.configuredRoot)
	if err != nil || !os.SameFile(info, s.identity) {
		return errors.New("backup: library root was replaced")
	}
	current, err := scanContent(ctx, s.root)
	if err != nil {
		return err
	}
	if !slices.EqualFunc(s.entries, current, func(a, b contentEntry) bool { return a.name == b.name && a.matches(b.info) }) {
		return errors.New("backup: library tree changed during backup")
	}
	var version int64
	if err := s.conn.QueryRowContext(ctx, "PRAGMA data_version").Scan(&version); err != nil {
		return err
	}
	if version != s.version {
		return errors.New("backup: database changed during backup")
	}
	dbInfo, err := os.Lstat(s.database.name)
	if err != nil || !s.database.matches(dbInfo) {
		return errors.New("backup: source database file changed during backup")
	}
	return ctx.Err()
}

// Sync the v3 files and directories from the leaves up before publication.
// VACUUM INTO does not itself promise a synced destination file.
func verifyStaging(staging string, m Manifest) error {
	data, err := os.ReadFile(filepath.Join(staging, ManifestFileName))
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(m, "", "  ")
	if err != nil || !bytes.Equal(data, append(encoded, '\n')) {
		return errors.New("backup: staged manifest changed")
	}
	artworkDir := ""
	if len(m.Artwork.Files) > 0 {
		artworkDir = filepath.Join(staging, ArtworkDirName)
	}
	if _, err := validateArtwork(artworkDir, m.Artwork); err != nil {
		return err
	}
	expected := map[string]bool{ManifestFileName: true, DBFileName: true}
	for _, entry := range m.Artwork.Files {
		expected[filepath.Join(ArtworkDirName, entry.Name)] = true
	}
	for _, entry := range m.Library.Files {
		expected[filepath.Join("library", entry.Name)] = true
	}
	digest, err := hashFile(filepath.Join(staging, DBFileName))
	if err != nil || digest != m.DB.SHA256 {
		return errors.New("backup: staged database changed")
	}
	// library.New initializes an empty staging directory. No in-flight
	// inputs are part of the inventory.
	expectedDirs := map[string]bool{".": true, "library": true, "library/staging": true}
	if artworkDir != "" {
		expectedDirs[ArtworkDirName] = true
	}
	for _, name := range m.Library.Directories {
		expectedDirs[filepath.Join("library", name)] = true
	}
	var dirs []string
	err = filepath.WalkDir(staging, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(staging, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if !expectedDirs[rel] {
				return fmt.Errorf("backup: unexpected staged directory %q", rel)
			}
			delete(expectedDirs, rel)
			dirs = append(dirs, path)
			return nil
		}
		if !expected[rel] || !entry.Type().IsRegular() {
			return fmt.Errorf("backup: unexpected staged file %q", path)
		}
		delete(expected, rel)
		if path == filepath.Join(staging, DBFileName) || path == filepath.Join(staging, ManifestFileName) {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			return f.Sync()
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(expected) != 0 || len(expectedDirs) != 0 {
		return errors.New("backup: missing staged file")
	}
	for _, dir := range slices.Backward(dirs) {
		if err := syncDirectory(dir); err != nil {
			return err
		}
	}
	return nil
}
