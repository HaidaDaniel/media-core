//go:build linux

package backup

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestStagePairRejectsInvalidArchive(t *testing.T) {
	opts := pairedOptions(t)
	a, err := Create(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "pair")
	if _, err := Restore(t.Context(), RestoreOptions{Archive: a.Path, StateDir: target, Force: true}); !errors.Is(err, ErrArchiveInvalid) {
		t.Fatalf("catalog-only restore accepted v3: %v", err)
	}
	for name, mutate := range map[string]func(m *Manifest){
		"schema":      func(m *Manifest) { m.Schema++ },
		"v2":          func(m *Manifest) { m.Format = ArchiveFormatName },
		"artwork":     func(m *Manifest) { m.Artwork = nil },
		"library":     func(m *Manifest) { m.Library = nil },
		"db-name":     func(m *Manifest) { m.DB.Name = "other" },
		"db-size":     func(m *Manifest) { m.DB.Size++ },
		"db-digest":   func(m *Manifest) { m.DB.SHA256 = "bad" },
		"nonlocal":    func(m *Manifest) { m.Library.Files[0].Name = "../media-core.db" },
		"duplicate":   func(m *Manifest) { m.Library.Files = append(m.Library.Files, m.Library.Files[0]) },
		"size":        func(m *Manifest) { m.Library.Files[0].Size++ },
		"directories": func(m *Manifest) { m.Library.Directories = m.Library.Directories[1:] },
		"counts":      func(m *Manifest) { m.Library.Rows["content_sources"]++ },
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(a.Path, ManifestFileName)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
			}()
			var m Manifest
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			mutate(&m)
			modified, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(modified, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := StagePair(t.Context(), a.Path, target); !errors.Is(err, ErrArchiveInvalid) {
				t.Fatalf("bad archive: %v", err)
			}
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				t.Fatalf("published: %v", err)
			}
		})
	}
}

func TestStagePairInterruptionAndRetry(t *testing.T) {
	opts := pairedOptions(t)
	a, err := Create(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	target := filepath.Join(parent, "fresh")
	original := prePublishHook
	defer func() { prePublishHook = original }()
	for _, kind := range []string{"cancel", "truncate", "lost empty directory", "extra staging", "race"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			expected := ErrArchiveInvalid
			called := false
			prePublishHook = func(stage string) {
				called = true
				switch kind {
				case "cancel":
					expected = context.Canceled
					cancel()
				case "truncate":
					err = os.Truncate(filepath.Join(stage, "library", "inbox", "book"), 1)
				case "lost empty directory":
					err = os.Remove(filepath.Join(stage, "library", "snapshots"))
				case "extra staging":
					err = os.WriteFile(filepath.Join(stage, "library", "staging", "job"), []byte("ignored?"), 0600)
				case "race":
					expected = ErrPairExists
					err = os.Mkdir(target, 0700)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := StagePair(ctx, a.Path, target); !called || !errors.Is(err, expected) {
				t.Fatalf("got %v, want %v", err, expected)
			}
			if kind == "race" {
				// Removal succeeds only if the competing empty directory survived.
				if err := os.Remove(target); err != nil {
					t.Fatal(err)
				}
			}
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
				t.Fatalf("partial pair %v: %v", entries, err)
			}
		})
	}
	prePublishHook = nil
	res, err := StagePair(t.Context(), a.Path, target)
	if err != nil {
		t.Fatal(err)
	}
	if fileHash(t, filepath.Join(res.StateDir, DBFileName)) != a.Manifest.DB.SHA256 || fileHash(t, filepath.Join(res.LibraryRoot, "inbox", "book")) != a.Manifest.Library.Files[0].SHA256 {
		t.Fatal("retry did not restore the same pair")
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 1 {
		t.Fatalf("expected one recovered pair %v: %v", entries, err)
	}
}

func TestStagePairRefusesUnsafePaths(t *testing.T) {
	opts := pairedOptions(t)
	a, err := Create(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	link := filepath.Join(parent, "link")
	if err := os.Symlink(opts.StateDir, link); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"relative", filepath.Join(link, "new"), filepath.Join(opts.StateDir, "new"), filepath.Join(opts.LibraryRoot, "inbox", "new"), filepath.Join(a.Path, "new"), opts.StateDir, parent} {
		if _, err := StagePair(t.Context(), a.Path, target); err == nil {
			t.Fatalf("unsafe target %q", target)
		}
	}
	book := filepath.Join(a.Path, "library", "inbox", "book")
	for _, linkFn := range []func(string, string) error{os.Link, os.Symlink} {
		if err := linkFn(book, book+".linked"); err != nil {
			t.Fatal(err)
		}
		if _, err := StagePair(t.Context(), a.Path, filepath.Join(parent, "new")); !errors.Is(err, ErrArchiveInvalid) {
			t.Fatalf("linked file: %v", err)
		}
		if err := os.Remove(book + ".linked"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStagePairArtworkAndOrphanIntegrity(t *testing.T) {
	opts := pairedOptions(t)
	conn, err := store.Open(opts.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	stateDir, db := opts.StateDir, conn.DB()
	now := "2026-11-24T00:00:00Z"
	mustExec(t, db, `INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now)
	data := []byte("selected cover bytes")
	ref := artwork.Ref("kitsu", "https://kitsu.io/manga/1")
	cacheDir := filepath.Join(stateDir, artwork.CacheDirName)
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, ref), data, 0o600); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO work_artwork
		(id, work_id, provider, external_id, title, source_url, attribution_url, kind, local_ref, mime_type, byte_size, provenance, created_at, updated_at)
		VALUES ('a1', 'w1', 'kitsu', '1', 'Cover', 'https://kitsu.io/manga/1', 'https://kitsu.io/', 'manga', ?, 'image/jpeg', ?, 'artwork-search:kitsu', ?, ?)`,
		ref, len(data), now, now)

	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(opts.LibraryRoot, "blobs", "bad")
	if err := os.WriteFile(bad, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(t.Context(), opts); err == nil {
		t.Fatal("accepted invalid orphan during capture")
	}
	if err := os.Remove(bad); err != nil {
		t.Fatal(err)
	}
	a, err := Create(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "recovery")
	res, err := StagePair(t.Context(), a.Path, target)
	if err != nil {
		t.Fatal(err)
	}
	if res.ArtworkFiles != 1 || fileHash(t, filepath.Join(res.StateDir, ArtworkDirName, ref)) != fileHash(t, filepath.Join(cacheDir, ref)) {
		t.Fatal("selected cover did not survive paired recovery")
	}
}
