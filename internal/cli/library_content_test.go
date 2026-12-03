package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/runtime"
)

func TestLibraryImportDryRunAndApply(t *testing.T) {
	state := t.TempDir()
	base := t.TempDir()
	libraryRoot := filepath.Join(base, "library")
	inbox := filepath.Join(libraryRoot, "inbox", "book")
	if err := os.MkdirAll(inbox, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inbox, "0001.txt"), []byte("chapter one\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := runCLI(t, "init", "--state-dir", state); code != ExitOK {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	args := []string{"library", "import", "--state-dir", state, "--library-root", libraryRoot,
		"--name", "book", "--source", "narou/n9000ab", "--language", "ja", "--title", "Manual"}
	code, out, errw := runCLI(t, append(append([]string{}, args...), "--dry-run")...)
	if code != ExitOK {
		t.Fatalf("dry-run exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	if !strings.Contains(out, `"validated"`) {
		t.Fatalf("dry-run output = %s", out)
	}
	cfg, err := config.Resolve(config.Options{StateDir: state, LibraryRoot: libraryRoot})
	if err != nil {
		t.Fatal(err)
	}
	db, err := runtime.OpenDatabase(cfg)
	if err != nil {
		t.Fatal(err)
	}
	now := "2026-12-02T00:00:00.000Z"
	if _, err := db.DB().Exec(`INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO editions (id, work_id, kind, revision, created_at, updated_at) VALUES ('e1', 'w1', 'web_novel', 0, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	lib, err := library.New(db.DB(), libraryRoot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	code, out, errw = runCLI(t, append(append([]string{}, args...), "--apply")...)
	if code != ExitOK {
		t.Fatalf("apply exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	if !strings.Contains(out, `"revision_id"`) {
		t.Fatalf("apply output = %s", out)
	}
}

func TestLibraryImportRejectsTraversal(t *testing.T) {
	state := t.TempDir()
	libraryRoot := filepath.Join(t.TempDir(), "library")
	if code, _, errw := runCLI(t, "init", "--state-dir", state); code != ExitOK {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	code, out, _ := runCLI(t, "library", "import", "--state-dir", state, "--library-root", libraryRoot,
		"--name", "../escape", "--source", "narou/n9000ab", "--language", "ja", "--title", "Manual")
	if code == ExitOK {
		t.Fatalf("traversal must be rejected: %s", out)
	}
}
