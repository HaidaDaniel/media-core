// Package backup creates consistent SQLite snapshot archives with
// integrity manifests while normal writers may run.
package backup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/buildinfo"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"golang.org/x/sys/unix"
)

// Archive format markers. v2 adds the selected cover bytes next to the
// database; v1 is still accepted by restore.
const (
	ArchiveFormatName = "media-core-snapshot-v2"
	PairedFormatName  = "media-core-snapshot-v3"
	archiveFormatV1   = "media-core-snapshot-v1"
	ArtworkDirName    = artwork.CacheDirName
)

// archiveLockName is a non-archive lock file inside the destination.
const archiveLockName = ".media-core-archive.lock"

// DBFileName is the snapshot database file name inside the archive.
const DBFileName = "media-core.db"

// ManifestFileName is the manifest file name inside the archive.
const ManifestFileName = "manifest.json"

// ErrExists is returned when the target archive already exists and the
// caller did not request an overwrite.
var ErrExists = errors.New("backup: archive already exists; use force to replace it")

// ErrArchiveBusy means another publisher holds the destination lock.
var ErrArchiveBusy = errors.New("backup: archive destination is busy")

// archivePrePublishHook is a test seam for the window between validation and rename.
var archivePrePublishHook func(staged string)

// ErrInvalid is returned when the options are not usable for a backup.
var ErrInvalid = errors.New("backup: invalid backup options")

// Options selects one snapshot archive creation.
type Options struct {
	LibraryIdentity string
	StateDir        string
	DestDir         string
	Name            string
	Overwrite       bool
	LibraryRoot     string // explicit opt-in to offline paired backup
}

// App is the build identity of the binary that created the archive.
type App struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

// DBInfo is the integrity metadata of the archived database file.
type DBInfo struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// ArchivedArtwork is one selected cover file inside a v2 archive.
type ArchivedArtwork struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// ArtworkManifest lists the selected cover bytes and any referenced files
// that were already absent when the backup ran. Missing files are recorded,
// never invented.
type ArtworkManifest struct {
	Files   []ArchivedArtwork `json:"files"`
	Missing []string          `json:"missing"`
}

// Manifest is the archive integrity metadata. It describes the snapshot
// boundary only: every commit made before the VACUUM INTO finished is
// inside the archive, and the manifest never claims anything about commits
// made after that boundary.
type Manifest struct {
	Format    string           `json:"format"`
	CreatedAt time.Time        `json:"created_at"`
	App       App              `json:"app"`
	Schema    int              `json:"schema"`
	DB        DBInfo           `json:"db"`
	Artwork   *ArtworkManifest `json:"artwork,omitempty"`
	Library   *ContentManifest `json:"library,omitempty"`
}

// Result is one published archive.
type Result struct {
	Path     string
	Manifest Manifest
}

// acquirePublishLock serializes archive publication in one destination
// directory. It is independent of the database maintenance lock, so live
// writers holding a shared DB lock never block a backup.
func acquirePublishLock(destDir string) (*os.File, error) {
	path := filepath.Join(destDir, archiveLockName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("backup: open archive lock: %w", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if err != unix.EWOULDBLOCK && err != unix.EAGAIN {
			f.Close()
			return nil, fmt.Errorf("backup: lock archive destination: %w", err)
		}
		if time.Now().After(deadline) {
			f.Close()
			return nil, ErrArchiveBusy
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Create publishes one consistent snapshot archive of the state database
// into DestDir. Without LibraryRoot it holds the shared lock, so writers may
// keep running; the snapshot contains every commit made before the VACUUM
// INTO finished, including WAL commits, and no claim is made about later
// commits. The archive holds the snapshot database, the manifest and only
// the cover files referenced by active artwork rows; nothing else from the
// state directory is ever copied, so owner secrets, sessions and TLS keys
// are excluded by construction. Publishing is atomic:
// the archive appears as a complete directory or not at all, and on failure
// the source is left untouched and no staging remains.
func Create(ctx context.Context, opts Options) (*Result, error) {
	if !filepath.IsAbs(opts.StateDir) {
		return nil, fmt.Errorf("%w: state dir %q must be an absolute path", ErrInvalid, opts.StateDir)
	}
	if !filepath.IsAbs(opts.DestDir) {
		return nil, fmt.Errorf("%w: destination %q must be an absolute path", ErrInvalid, opts.DestDir)
	}
	name, err := archiveName(opts.Name)
	if err != nil {
		return nil, err
	}
	destDir, err := resolveSymlinks(opts.DestDir)
	if err != nil {
		return nil, err
	}
	stateDir := opts.StateDir
	if resolved, err := filepath.EvalSymlinks(stateDir); err == nil {
		stateDir = resolved
	}
	final := filepath.Join(destDir, name)
	mount, err := library.PinMount(opts.LibraryRoot, opts.LibraryIdentity)
	if err != nil {
		return nil, err
	}
	defer mount.Close()
	mode := store.LockShared
	if opts.LibraryRoot != "" {
		if err := validateContentPaths(opts.LibraryRoot, stateDir, destDir, final); err != nil {
			return nil, err
		}
		mode = store.LockExclusive
	}
	if insideStateDir(stateDir, final) || insideStateDir(final, stateDir) {
		return nil, fmt.Errorf("%w: the archive must not be published inside the state directory", ErrInvalid)
	}
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return nil, fmt.Errorf("backup: create destination: %w", err)
	}
	if _, err := os.Lstat(final); err == nil {
		if !opts.Overwrite {
			return nil, fmt.Errorf("%w: %s", ErrExists, final)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("backup: stat target: %w", err)
	}

	lock, err := store.AcquireMaintenanceLock(opts.StateDir, mode)
	if err != nil {
		return nil, err
	}
	defer lock.Release()

	srcPath := filepath.Join(opts.StateDir, store.DBFileName)
	if err := verifySourceFile(srcPath); err != nil {
		return nil, err
	}

	publishLock, err := acquirePublishLock(destDir)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = unix.Flock(int(publishLock.Fd()), unix.LOCK_UN)
		_ = publishLock.Close()
	}()

	// Another publisher can win while we wait for the destination lock.
	// Reject a losing request before doing any staging or validation.
	if !opts.Overwrite {
		if _, err := os.Lstat(final); err == nil {
			return nil, fmt.Errorf("%w: %s", ErrExists, final)
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("backup: stat target: %w", err)
		}
	}
	staging, err := os.MkdirTemp(destDir, ".staging-")
	if err != nil {
		return nil, fmt.Errorf("backup: create staging: %w", err)
	}
	published := false
	setAside := ""
	defer func() {
		if !published {
			if setAside != "" {
				_ = os.Rename(setAside, final)
			}
			_ = os.RemoveAll(staging)
		}
	}()

	db, err := sql.Open("sqlite", roDSN(srcPath))
	if err != nil {
		return nil, fmt.Errorf("backup: open source: %w", err)
	}
	defer db.Close()

	var pair *contentSnapshot
	if opts.LibraryRoot != "" {
		anchor, err := mount.Path(opts.LibraryRoot)
		if err != nil {
			return nil, err
		}
		pair, err = planContent(ctx, db, srcPath, anchor, opts.LibraryRoot, staging)
		if err != nil {
			return nil, err
		}
		defer pair.close()
	}
	if err := store.CheckSchema(db); err != nil {
		return nil, err
	}
	var schema int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&schema); err != nil {
		return nil, fmt.Errorf("backup: read schema ledger: %w", err)
	}

	snapPath := filepath.Join(staging, DBFileName)
	if _, err := db.ExecContext(ctx, "VACUUM INTO "+quoteLiteral(snapPath)); err != nil {
		return nil, fmt.Errorf("backup: snapshot: %w", err)
	}
	if err := os.Chmod(snapPath, 0o600); err != nil {
		return nil, fmt.Errorf("backup: chmod snapshot: %w", err)
	}
	if err := verifySnapshot(ctx, snapPath, schema); err != nil {
		return nil, err
	}

	artworkManifest, err := collectArtwork(ctx, snapPath, opts.StateDir, staging)
	if err != nil {
		return nil, err
	}
	manifest, err := buildManifest(snapPath, schema, artworkManifest)
	if err != nil {
		return nil, err
	}
	if pair != nil {
		manifest.Format = PairedFormatName
		manifest.Library, err = pair.capture(ctx, snapPath, staging)
		if err != nil {
			return nil, err
		}
	}
	manifestPath := filepath.Join(staging, ManifestFileName)
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("backup: encode manifest: %w", err)
	}
	if err := os.WriteFile(manifestPath, append(data, '\n'), 0o600); err != nil {
		return nil, fmt.Errorf("backup: write manifest: %w", err)
	}

	if archivePrePublishHook != nil {
		archivePrePublishHook(staging)
	}

	if pair != nil {
		if err := pair.validate(ctx, staging, manifest); err != nil {
			return nil, err
		}
		if err := mount.Check(); err != nil {
			return nil, err
		}
	}
	if opts.Overwrite {
		if _, err := os.Lstat(final); err == nil {
			setAside, err = setAsideName(destDir, final)
			if err != nil {
				return nil, err
			}
			if err := os.Rename(final, setAside); err != nil {
				return nil, fmt.Errorf("backup: set aside replaced archive: %w", err)
			}
		}
	} else if _, err := os.Lstat(final); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrExists, final)
	}
	if err := os.Rename(staging, final); err != nil {
		if _, statErr := os.Lstat(final); statErr == nil {
			return nil, fmt.Errorf("%w: %s", ErrExists, final)
		}
		return nil, fmt.Errorf("backup: publish: %w", err)
	}
	published = true
	if pair != nil {
		if err := syncDirectory(destDir); err != nil {
			return nil, fmt.Errorf("backup: pair published, destination sync failed: %w", err)
		}
	}
	// The new archive is fully in place, so the set-aside copy of the
	// replaced archive can go; a crash before this point loses neither.
	if setAside != "" {
		if err := os.RemoveAll(setAside); err != nil {
			return nil, fmt.Errorf("backup: remove set-aside archive: %w", err)
		}
	}
	return &Result{Path: final, Manifest: manifest}, nil
}

// resolveSymlinks resolves the destination through its symlinks so a link
// cannot redirect the publish into the state directory. A missing final
// component (the normal case for a fresh destination) is resolved against
// its longest existing prefix.
func resolveSymlinks(path string) (string, error) {
	path = filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("%w: destination %q", ErrInvalid, path)
	}
	var tail []string
	for p := path; p != "/" && p != ""; p = filepath.Dir(p) {
		if _, err := os.Lstat(p); err == nil {
			prefix, err := filepath.EvalSymlinks(p)
			if err != nil {
				return "", fmt.Errorf("%w: destination %q", ErrInvalid, path)
			}
			return filepath.Join(append([]string{prefix}, tail...)...), nil
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("%w: destination %q", ErrInvalid, path)
		}
		tail = append([]string{filepath.Base(p)}, tail...)
	}
	return path, nil
}

// insideStateDir reports whether path is the state directory itself or
// below it; publishing there could let an overwrite reach a state file.
func insideStateDir(stateDir, path string) bool {
	stateDir = filepath.Clean(stateDir)
	path = filepath.Clean(path)
	if path == stateDir {
		return true
	}
	return strings.HasPrefix(path, stateDir+string(filepath.Separator))
}

// setAsideName chooses a free sibling name for the archive being replaced,
// so a crash between the set-aside and the publish loses neither archive.
func setAsideName(dest, final string) (string, error) {
	stamp := time.Now().UTC().Format("20060102T150405.000000")
	for i := 0; ; i++ {
		var name string
		if i == 0 {
			name = filepath.Base(final) + ".replaced-" + stamp
		} else {
			name = fmt.Sprintf("%s.replaced-%s-%d", filepath.Base(final), stamp, i)
		}
		cand := filepath.Join(dest, name)
		if _, err := os.Lstat(cand); err != nil {
			if os.IsNotExist(err) {
				return cand, nil
			}
			return "", fmt.Errorf("backup: stat set-aside name: %w", err)
		}
	}
}

// verifySourceFile rejects a missing, symlinked or non-regular source
// database before any backup work starts.
func verifySourceFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("backup: source database %s not found; run media-core init", path)
		}
		return fmt.Errorf("backup: stat source: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: source database %s is a symlink", ErrInvalid, path)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("backup: source database %s is not a regular file", path)
	}
	return nil
}

// verifySnapshot opens the fresh snapshot read-only and proves it is a
// complete, valid database at the source's schema version.
func verifySnapshot(ctx context.Context, path string, wantSchema int) error {
	db, err := sql.Open("sqlite", roDSN(path))
	if err != nil {
		return fmt.Errorf("backup: open snapshot: %w", err)
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("backup: snapshot integrity check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("backup: snapshot integrity check failed: %s", result)
	}
	var schema int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&schema); err != nil {
		return fmt.Errorf("backup: read snapshot schema ledger: %w", err)
	}
	if schema != wantSchema {
		return fmt.Errorf("backup: snapshot schema = %d, want %d", schema, wantSchema)
	}
	return nil
}

// buildManifest measures the snapshot file and records the snapshot
// boundary metadata.
func buildManifest(path string, schema int, artworkManifest ArtworkManifest) (Manifest, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: stat snapshot: %w", err)
	}
	f, err := os.Open(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: hash snapshot: %w", err)
	}
	h := sha256.New()
	_, hashErr := io.Copy(h, f)
	closeErr := f.Close()
	if hashErr != nil {
		return Manifest{}, fmt.Errorf("backup: hash snapshot: %w", hashErr)
	}
	if closeErr != nil {
		return Manifest{}, fmt.Errorf("backup: close snapshot: %w", closeErr)
	}
	ident := buildinfo.Get()
	return Manifest{
		Format:    ArchiveFormatName,
		CreatedAt: time.Now().UTC(),
		App: App{
			Version:   ident.Version,
			Commit:    ident.Commit,
			BuildTime: ident.BuildTime,
			GoVersion: ident.GoVersion,
		},
		Schema:  schema,
		Artwork: &artworkManifest,
		DB: DBInfo{
			Name:   DBFileName,
			Size:   info.Size(),
			SHA256: hex.EncodeToString(h.Sum(nil)),
		},
	}, nil
}

// collectArtwork copies only the cache files referenced by active selections
// from the snapshot database. Orphan previews and every other state file stay
// outside the archive.
func collectArtwork(ctx context.Context, snapPath, stateDir, staging string) (ArtworkManifest, error) {
	manifest := ArtworkManifest{Files: []ArchivedArtwork{}, Missing: []string{}}
	db, err := sql.Open("sqlite", roDSN(snapPath))
	if err != nil {
		return manifest, fmt.Errorf("backup: open snapshot for artwork: %w", err)
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT local_ref FROM work_artwork WHERE retired_at IS NULL ORDER BY local_ref`)
	if err != nil {
		return manifest, fmt.Errorf("backup: list selected artwork: %w", err)
	}
	refs := []string{}
	for rows.Next() {
		var ref string
		if err := rows.Scan(&ref); err != nil {
			rows.Close()
			return manifest, fmt.Errorf("backup: scan selected artwork: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return manifest, fmt.Errorf("backup: read selected artwork: %w", err)
	}
	rows.Close()
	if len(refs) == 0 {
		return manifest, nil
	}
	destDir := filepath.Join(staging, ArtworkDirName)
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return manifest, fmt.Errorf("backup: create artwork staging: %w", err)
	}
	for _, ref := range refs {
		if !artwork.ValidCacheRef(ref) {
			return manifest, fmt.Errorf("backup: invalid artwork cache reference %q", ref)
		}
		srcPath := filepath.Join(stateDir, ArtworkDirName, ref)
		info, err := os.Lstat(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				manifest.Missing = append(manifest.Missing, ref)
				continue
			}
			return manifest, fmt.Errorf("backup: stat artwork %s: %w", ref, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return manifest, fmt.Errorf("%w: artwork %s is not a regular file", ErrInvalid, ref)
		}
		entry, err := copyArtworkFile(srcPath, filepath.Join(destDir, ref))
		if err != nil {
			return manifest, err
		}
		manifest.Files = append(manifest.Files, entry)
	}
	if len(manifest.Files) == 0 {
		_ = os.Remove(destDir)
	}
	return manifest, nil
}

func copyArtworkFile(src, dest string) (ArchivedArtwork, error) {
	in, err := os.Open(src)
	if err != nil {
		return ArchivedArtwork{}, fmt.Errorf("backup: open artwork: %w", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return ArchivedArtwork{}, fmt.Errorf("backup: create artwork copy: %w", err)
	}
	name := filepath.Base(dest)
	h := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(out, h), in)
	if copyErr == nil {
		copyErr = out.Sync()
	}
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dest)
		return ArchivedArtwork{}, fmt.Errorf("backup: copy artwork %s: %w", name, copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(dest)
		return ArchivedArtwork{}, fmt.Errorf("backup: close artwork %s: %w", name, closeErr)
	}
	return ArchivedArtwork{Name: name, Size: size, SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

// roDSN opens one read-only connection with a bounded busy timeout; reads
// see the WAL, so committed but not-yet-checkpointed data is visible.
func roDSN(path string) string {
	u := &url.URL{Scheme: "file", Path: path}
	return u.String() + "?mode=ro&_pragma=busy_timeout(5000)"
}

// archiveName validates the requested name and supplies the default.
func archiveName(name string) (string, error) {
	if name == "" {
		return "media-core-snapshot-" + time.Now().UTC().Format("20060102T150405Z"), nil
	}
	if name == "." || name == ".." || strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("%w: archive name %q", ErrInvalid, name)
	}
	return name, nil
}

// quoteLiteral renders one SQL string literal for VACUUM INTO, which takes
// an expression rather than a bound parameter.
func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
