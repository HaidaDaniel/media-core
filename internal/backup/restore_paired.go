package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/HaidaDaniel/media-core/internal/store"
)

var ErrPairExists = errors.New("backup: paired restore requires a new destination")

type StagedPair struct {
	RestoreResult
	LibraryRoot string
}

// StagePair publishes one inactive directory. Both roots become visible
// together. The archive, existing installations and configuration are read-only.
func StagePair(ctx context.Context, archive, target string) (*StagedPair, error) {
	if err := checkPairPaths(archive, target); err != nil {
		return nil, err
	}
	parent := filepath.Dir(target)
	staging, err := os.MkdirTemp(parent, ".restore-pair-")
	if err != nil {
		return nil, err
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(staging)
		}
	}()

	if err := copyPair(ctx, archive, staging); err != nil {
		return nil, err
	}
	if prePublishHook != nil {
		prePublishHook(staging)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m, err := validatePair(ctx, staging)
	if err != nil {
		return nil, err
	}

	state := filepath.Join(staging, "state")
	if err := os.Mkdir(state, 0700); err != nil {
		return nil, err
	}
	if err := os.Rename(filepath.Join(staging, DBFileName), filepath.Join(state, store.DBFileName)); err != nil {
		return nil, err
	}
	if len(m.Artwork.Files) > 0 {
		if err := os.Rename(filepath.Join(staging, ArtworkDirName), filepath.Join(state, ArtworkDirName)); err != nil {
			return nil, err
		}
	}
	if err := syncDirectory(state); err != nil {
		return nil, err
	}
	if err := syncDirectory(staging); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := publishPair(staging, target); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil, ErrPairExists
		}
		return nil, fmt.Errorf("backup: publish staged pair: %w", err)
	}
	published = true
	if err := syncDirectory(parent); err != nil {
		return nil, fmt.Errorf("backup: pair already staged, parent sync failed: %w", err)
	}
	return &StagedPair{
		RestoreResult: RestoreResult{StateDir: filepath.Join(target, "state"), Schema: m.Schema, DB: m.DB, ArtworkFiles: len(m.Artwork.Files)},
		LibraryRoot:   filepath.Join(target, "library"),
	}, nil
}

func checkPairPaths(archive, target string) error {
	for _, name := range []string{archive, target} {
		if !filepath.IsAbs(name) || filepath.Clean(name) != name || name == "/" {
			return fmt.Errorf("%w: require clean absolute archive and destination paths", ErrArchiveInvalid)
		}
		if err := store.VerifyPathChain(name); err != nil {
			return fmt.Errorf("%w: %v", ErrArchiveInvalid, err)
		}
	}
	if insideStateDir(archive, target) || insideStateDir(target, archive) {
		return fmt.Errorf("%w: overlapping archive and destination", ErrArchiveInvalid)
	}
	if _, err := os.Lstat(target); err == nil {
		return ErrPairExists
	} else if !os.IsNotExist(err) {
		return err
	}
	// Reject even a new subdirectory within existing state or library data.
	for dir := filepath.Dir(target); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		for _, marker := range []string{store.DBFileName, "blobs"} {
			if _, err := os.Lstat(filepath.Join(dir, marker)); err == nil {
				return fmt.Errorf("%w: destination inside possible state or library root %q", ErrArchiveInvalid, dir)
			} else if !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func copyPair(ctx context.Context, archive, staging string) error {
	root, err := os.OpenRoot(archive)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrArchiveInvalid, err)
	}
	defer root.Close()
	// Use actual names discovered under the archive root, never paths
	// supplied by the manifest. Reject links and special entries.
	entries, err := scanTrees(ctx, root, []string{"."})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrArchiveInvalid, err)
	}
	if err := checkCapacity(staging, entries); err != nil {
		return err
	}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(staging, e.name)
		if e.info.IsDir() {
			if err := os.Mkdir(path, 0700); err != nil {
				return err
			}
		} else if _, err := e.copyFile(ctx, root, path); err != nil {
			return err
		}
	}
	return nil
}

func validatePair(ctx context.Context, stage string) (*Manifest, error) {
	path := filepath.Join(stage, ManifestFileName)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: missing paired manifest", ErrArchiveInvalid)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if json.Unmarshal(raw, &m) != nil || m.Format != PairedFormatName || m.DB.Name != DBFileName || m.Schema <= 0 || m.Artwork == nil || m.Library == nil {
		return nil, fmt.Errorf("%w: expected complete %s manifest", ErrArchiveInvalid, PairedFormatName)
	}
	db := filepath.Join(stage, DBFileName)
	info, err = os.Lstat(db)
	if err != nil || !info.Mode().IsRegular() || info.Size() != m.DB.Size {
		return nil, fmt.Errorf("%w: missing or wrong size database", ErrArchiveInvalid)
	}
	library := filepath.Join(stage, "library")
	if err := verifyPairFiles(ctx, library, m.Library); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrArchiveInvalid, err)
	}
	// Includes strict archive layout and artwork, database and manifest
	// checks before SQLite can observe any unexpected sidecars.
	if err := verifyStaging(stage, m); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrArchiveInvalid, err)
	}
	if _, err := validateSnapshot(ctx, db, m.Schema); err != nil {
		return nil, err
	}
	observed := ContentManifest{Files: m.Library.Files, Rows: map[string]int64{}}
	if err := checkReferences(ctx, db, library, &observed); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrArchiveInvalid, err)
	}
	if !maps.Equal(observed.Rows, m.Library.Rows) {
		return nil, fmt.Errorf("%w: library counts differ", ErrArchiveInvalid)
	}
	return &m, nil
}

// Rebuild the ordered v3 inventory from the private copy. Exact comparison
// also rejects duplicate, non-local and omitted names, including empty dirs.
func verifyPairFiles(ctx context.Context, library string, m *ContentManifest) error {
	root, err := os.OpenRoot(library)
	if err != nil {
		return err
	}
	defer root.Close()
	entries, err := scanContent(ctx, root)
	if err != nil {
		return err
	}
	var dirs []string
	files := m.Files
	for _, e := range entries {
		if e.info.IsDir() {
			dirs = append(dirs, e.name)
			continue
		}
		f, err := e.transfer(ctx, root, io.Discard)
		if err != nil {
			return err
		}
		if len(files) == 0 || f != files[0] {
			return fmt.Errorf("library inventory mismatch at %q", e.name)
		}
		files = files[1:]
	}
	if len(files) > 0 || !slices.Equal(dirs, m.Directories) {
		return errors.New("incomplete library inventory")
	}
	return nil
}
