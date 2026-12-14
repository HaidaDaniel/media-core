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

// seedCLILibrary prepares an edition, a published source revision and
// returns the revision id for CLI-level tests.
func seedCLILibrary(t *testing.T, state, libraryRoot string) string {
	t.Helper()
	cfg, err := config.Resolve(config.Options{StateDir: state, LibraryRoot: libraryRoot})
	if err != nil {
		t.Fatal(err)
	}
	db, err := runtime.OpenDatabase(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := "2026-12-14T00:00:00.000Z"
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
	if _, err := lib.BindSource(context.Background(), "narou", "ncli01ab", "e1", "ja", "CLI Manual"); err != nil {
		t.Fatal(err)
	}
	pub, err := lib.PublishRevision(context.Background(), library.PublishRequest{
		Provider: "narou", SourceID: "ncli01ab", Language: "ja", Title: "CLI Manual",
		Chapters: []library.InputChapter{{Number: 1, Text: []byte("orig")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return pub.RevisionID
}

func TestLibraryImportPreviewSubcommand(t *testing.T) {
	state := t.TempDir()
	libraryRoot := filepath.Join(t.TempDir(), "library")
	if err := os.MkdirAll(filepath.Join(libraryRoot, "inbox"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libraryRoot, "inbox", "story.txt"), []byte("первая строка\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := runCLI(t, "init", "--state-dir", state); code != ExitOK {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	code, out, errw := runCLI(t, "library", "import-preview", "--state-dir", state, "--library-root", libraryRoot,
		"--name", "story.txt")
	if code != ExitOK {
		t.Fatalf("preview exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	if !strings.Contains(out, `"format":"txt"`) || !strings.Contains(out, `"первая строка"`) {
		t.Fatalf("preview output = %s", out)
	}
	// Preview must not publish or quarantine anything.
	if _, err := os.Stat(filepath.Join(libraryRoot, "inbox", "story.txt")); err != nil {
		t.Fatalf("preview consumed the inbox entry: %v", err)
	}
}

func TestLibraryImportTranslationSubcommand(t *testing.T) {
	state := t.TempDir()
	libraryRoot := filepath.Join(t.TempDir(), "library")
	if code, _, errw := runCLI(t, "init", "--state-dir", state); code != ExitOK {
		t.Fatalf("init exit = %d, stderr = %s", code, errw)
	}
	revision := seedCLILibrary(t, state, libraryRoot)
	code, out, errw := runCLI(t, "library", "import-translation", "--state-dir", state, "--library-root", libraryRoot,
		"--edition", "e1", "--source", "narou/ncli01ab", "--revision", revision, "--language", "ru",
		"--chapters", `[{"number":1,"text":"первая"},{"number":2,"text":"вторая"}]`)
	if code != ExitOK {
		t.Fatalf("import-translation exit = %d, stderr = %s, out = %s", code, errw, out)
	}
	if !strings.Contains(out, `"origin":"imported"`) {
		t.Fatalf("import-translation output = %s", out)
	}
	// Usage errors exit non-zero without touching state.
	code, _, _ = runCLI(t, "library", "import-translation", "--state-dir", state, "--library-root", libraryRoot,
		"--edition", "e1")
	if code == ExitOK {
		t.Fatal("missing required flags must fail")
	}
	// A non-existent revision must fail with a library error.
	code, out, _ = runCLI(t, "library", "import-translation", "--state-dir", state, "--library-root", libraryRoot,
		"--edition", "e1", "--source", "narou/ncli01ab", "--revision", strings.Repeat("f", 64), "--language", "ru",
		"--chapters", `["первая"]`)
	if code == ExitOK {
		t.Fatalf("non-existent revision must fail: %s", out)
	}
}

func TestLibraryParseTranslationChapters(t *testing.T) {
	chapters, err := parseTranslationChapters(`["a","b"]`)
	if err != nil || len(chapters) != 2 || chapters[0].Number != 1 || chapters[1].Number != 2 {
		t.Fatalf("plain list = %+v, err = %v", chapters, err)
	}
	chapters, err = parseTranslationChapters(`[{"number":3,"text":"c"}]`)
	if err != nil || len(chapters) != 1 || chapters[0].Number != 3 {
		t.Fatalf("objects = %+v, err = %v", chapters, err)
	}
	if _, err := parseTranslationChapters(``); err == nil {
		t.Fatal("empty chapters must fail")
	}
	if _, err := parseTranslationChapters(`not json`); err == nil {
		t.Fatal("malformed chapters must fail")
	}
}
