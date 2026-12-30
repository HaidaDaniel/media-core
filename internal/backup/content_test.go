package backup

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"golang.org/x/sys/unix"
)

func pairedOptions(t *testing.T) Options {
	t.Helper()
	opts := Options{StateDir: t.TempDir(), LibraryRoot: t.TempDir(), DestDir: t.TempDir(), Name: "pair"}
	db, err := store.OpenForMaintenance(opts.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := store.RunMigrations(db.DB()); err != nil {
		t.Fatal(err)
	}
	if _, err := library.New(db.DB(), opts.LibraryRoot); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(opts.LibraryRoot, "inbox", "book"), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	return opts
}

func TestPairedBackupRefusesOpenState(t *testing.T) {
	opts := pairedOptions(t)
	db, err := store.Open(opts.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := Create(t.Context(), opts); !errors.Is(err, store.ErrLocked) {
		t.Fatalf("active service: %v", err)
	}
}

func TestPairedAbortBeforePublication(t *testing.T) {
	for _, reason := range []string{"canceled", "truncated", "db drift", "database replacement", "missing directory", "inbox drift", "inbox addition", "root replaced"} {
		t.Run(reason, func(t *testing.T) {
			opts := pairedOptions(t)
			original, err := Create(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			before := fileHash(t, filepath.Join(original.Path, ManifestFileName))
			opts.Overwrite = true
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			old := archivePrePublishHook
			defer func() { archivePrePublishHook = old }()
			called := false
			archivePrePublishHook = func(staging string) {
				called = true
				switch reason {
				case "canceled":
					cancel()
				case "truncated":
					err = os.Truncate(filepath.Join(staging, "library", "inbox", "book"), 1)
				case "database replacement":
					other := pairedOptions(t)
					err = os.Rename(filepath.Join(other.StateDir, DBFileName), filepath.Join(opts.StateDir, DBFileName))
				case "missing directory":
					err = os.Remove(filepath.Join(staging, "library", "translations"))
				case "db drift":
					var writer *sql.DB
					writer, err = sql.Open("sqlite", filepath.Join(opts.StateDir, DBFileName))
					if err != nil {
						t.Fatal(err)
					}
					defer writer.Close()
					_, err = writer.Exec("PRAGMA user_version=7")
				case "inbox drift":
					p := filepath.Join(opts.LibraryRoot, "inbox", "book")
					info, statErr := os.Stat(p)
					if statErr != nil {
						t.Fatal(statErr)
					}
					if err := os.WriteFile(p, []byte("modified"), 0600); err != nil {
						t.Fatal(err)
					}
					err = os.Chtimes(p, info.ModTime(), info.ModTime())
				case "inbox addition":
					err = os.WriteFile(filepath.Join(opts.LibraryRoot, "inbox", "late"), []byte("late"), 0600)
				case "root replaced":
					if err := os.Rename(opts.LibraryRoot, opts.LibraryRoot+".old"); err != nil {
						t.Fatal(err)
					}
					err = os.Mkdir(opts.LibraryRoot, 0700)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Create(ctx, opts); !called || err == nil {
				t.Fatalf("expected %s to block publication, got %v", reason, err)
			}
			if before != fileHash(t, filepath.Join(original.Path, ManifestFileName)) {
				t.Fatal("prior archive changed")
			}
			entries, err := os.ReadDir(opts.DestDir)
			if err != nil || len(entries) != 2 {
				t.Fatalf("staging debris %v: %v", entries, err)
			}
		})
	}
}

func TestPairedPathsAndCapacity(t *testing.T) {
	opts := pairedOptions(t)
	inbox := filepath.Join(opts.LibraryRoot, "inbox")
	info, err := os.Stat(filepath.Join(inbox, "book"))
	if err != nil {
		t.Fatal(err)
	}
	if err := requireBlocks([]contentEntry{{"book", info}}, 1, 4); !errors.Is(err, unix.ENOSPC) {
		t.Fatalf("capacity: %v", err)
	}
	for _, path := range []string{inbox, filepath.Join(opts.LibraryRoot, "new")} {
		bad := opts
		bad.DestDir = path
		if _, err := Create(t.Context(), bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("nested destination: %v", err)
		}
	}
	if err := os.Symlink(opts.StateDir, filepath.Join(inbox, "foreign")); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(t.Context(), opts); !errors.Is(err, ErrInvalid) {
		t.Fatalf("inbox symlink: %v", err)
	}
	if _, err := os.Stat(filepath.Join(opts.DestDir, opts.Name)); !os.IsNotExist(err) {
		t.Fatal("unsafe archive published")
	}
}

func TestChangeLogPairedRecovery(t *testing.T) {
	opts := pairedOptions(t)
	db, err := store.Open(opts.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := db.AttemptEntry(t.Context(), time.Now(), store.EntryAttempt{Titles: []store.TitleInput{{Text: "fixture", Kind: domain.TitleOriginal, Provenance: "manual"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	archive, err := Create(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := StagePair(t.Context(), archive.Path, filepath.Join(t.TempDir(), "restored"))
	if err != nil {
		t.Fatal(err)
	}
	dest, err := store.Open(pair.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer dest.Close()
	var work, channel string
	if err := dest.DB().QueryRow("SELECT work_id,channel FROM change_log WHERE seq=1").Scan(&work, &channel); err != nil || work != entry.Work.ID || channel != "unknown" {
		t.Fatal("lost or invented provenance", err)
	}
}
