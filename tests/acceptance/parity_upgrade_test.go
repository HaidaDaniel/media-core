//go:build linux

package acceptance

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

const (
	parityEdition = "00000000-1111-4000-8000-222222222222"
	parityBody    = "Synthetic chapter 1.\n"
)

func upgradeCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Build a populated released schema even when the operator has no old
// executable. The release rehearsal additionally verifies both CLI builds.
func parityLegacy(t *testing.T, state string, initialized bool) {
	t.Helper()
	db, err := store.OpenForMaintenance(state)
	upgradeCheck(t, err)
	defer db.Close()
	sql := db.DB()
	if !initialized {
		_, err = sql.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,name TEXT NOT NULL,applied_at TEXT NOT NULL)")
		upgradeCheck(t, err)
		for i := 1; i <= 25; i++ {
			files, err := filepath.Glob(filepath.Join(hermesRoot(t), "internal/store/migrations", fmt.Sprintf("%04d_*.sql", i)))
			upgradeCheck(t, err)
			if len(files) != 1 {
				t.Fatalf("migration %d missing or ambiguous", i)
			}
			content, err := os.ReadFile(files[0])
			upgradeCheck(t, err)
			_, err = sql.Exec(string(content))
			upgradeCheck(t, err)
			_, err = sql.Exec("INSERT INTO schema_migrations VALUES(?,?,?)", i, filepath.Base(files[0]), "2026-01-01T00:00:00Z")
			upgradeCheck(t, err)
		}
	}
	if !errors.Is(store.CheckSchema(sql), store.ErrSchemaPending) {
		t.Fatal("expected pending upgrade")
	}
	stamp := "2026-01-02T00:00:00.000Z"
	work := "00000000-1111-4000-8000-111111111111"
	_, err = sql.Exec("INSERT INTO works(id,revision,created_at,updated_at) VALUES(?,1,?,?)", work, stamp, stamp)
	upgradeCheck(t, err)
	_, err = sql.Exec("INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES(?,?,'web_novel',2,?,?)", parityEdition, work, stamp, stamp)
	upgradeCheck(t, err)
	_, err = sql.Exec("INSERT INTO content_sources(id,provider,external_id,edition_id,language,title,created_at,updated_at) VALUES(?,'narou','n9000ab',?,'ja','Sample',?,?)", "00000000-1111-4000-8000-333333333333", parityEdition, stamp, stamp)
	upgradeCheck(t, err)
	for i, pos := range []string{"41", "42"} {
		stamp := fmt.Sprintf("2026-01-02T00:00:0%d.000Z", i)
		_, err = sql.Exec(`INSERT INTO progress_observations(id,edition_id,unit,position,observed_at,recorded_at,actor) VALUES(?,?,'chapter',?,?,?,?)`, fmt.Sprintf("00000000-1111-4000-8000-%012d", i+4), parityEdition, pos, stamp, stamp, `{"principal":"legacy","origin":"user"}`)
		upgradeCheck(t, err)
	}
}

func checkParityPair(t *testing.T, state, root string, schema int) {
	t.Helper()
	db, err := store.OpenForMaintenance(state)
	upgradeCheck(t, err)
	defer db.Close()
	var n int
	for query, want := range map[string]int{
		"SELECT max(version) FROM schema_migrations":    schema,
		"SELECT count(*) FROM schema_migrations":        schema,
		"SELECT count(*) FROM progress_observations":    2,
		"SELECT count(*) FROM pragma_foreign_key_check": 0,
	} {
		if err := db.DB().QueryRow(query).Scan(&n); err != nil || n != want {
			t.Fatalf("query %s got %d expected %d err=%v", query, n, want, err)
		}
	}
	for i, pos := range []string{"41", "42"} {
		when := fmt.Sprintf("2026-01-02T00:00:0%d.000Z", i)
		id := fmt.Sprintf("00000000-1111-4000-8000-%012d", i+4)
		upgradeCheck(t, db.DB().QueryRow(`SELECT count(*) FROM progress_observations
 WHERE id=? AND edition_id=? AND unit='chapter' AND position=? AND observed_at=? AND recorded_at=? AND actor=?`, id, parityEdition, pos, when, when, `{"principal":"legacy","origin":"user"}`).Scan(&n))
		if n != 1 {
			t.Fatal("legacy observation changed")
		}
	}
	if schema > 25 {
		upgradeCheck(t, store.CheckSchema(db.DB()))
		var paused bool
		upgradeCheck(t, db.DB().QueryRow("SELECT paused OR EXISTS(SELECT 1 FROM mcp_work_locks) FROM mcp_policy WHERE id=1").Scan(&paused))
		if paused {
			t.Fatal("unexpected default MCP restriction")
		}
		upgradeCheck(t, db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='progress_recorded'").Scan(&n))
		if n != 0 {
			t.Fatal("invented pre-migration change events")
		}
	}
	lib, err := library.New(db.DB(), root)
	upgradeCheck(t, err)
	src, err := lib.Source(t.Context(), "narou", "n9000ab")
	upgradeCheck(t, err)
	if src.EditionID != parityEdition || src.CurrentRevision == "" {
		t.Fatal("lost binding")
	}
	got, _, err := lib.ReadChapter(t.Context(), "narou", "n9000ab", src.CurrentRevision, 1)
	upgradeCheck(t, err)
	if string(got) != parityBody {
		t.Fatalf("different chapter bytes, size %d", len(got))
	}
}

func TestParityUpgrade(t *testing.T) {
	ctx := t.Context()
	parent := t.TempDir()
	state, root, archives := filepath.Join(parent, "state"), filepath.Join(parent, "books"), filepath.Join(parent, "archives")
	for _, dir := range []string{state, root, archives} {
		upgradeCheck(t, os.Mkdir(dir, 0700))
	}
	old, next := os.Getenv("MEDIA_CORE_PARITY_OLD"), os.Getenv("MEDIA_CORE_PARITY_NEW")
	if (old == "") != (next == "") {
		t.Fatal("supply both release binaries together")
	}
	run := func(bin string, success bool, args ...string) string {
		t.Helper()
		wait, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(wait, bin, args...)
		cmd.Env = []string{"HOME=" + parent, "TMPDIR=" + parent, "PATH=/usr/bin:/bin"}
		cmd.Dir = parent
		raw, err := cmd.CombinedOutput()
		if (err == nil) != success || wait.Err() != nil {
			t.Fatalf("%s failed expectation %v output %.320s", args[0], err, raw)
		}
		return string(raw)
	}
	var before string
	if old != "" {
		b, err := os.ReadFile(old)
		upgradeCheck(t, err)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != "30b954a9b71a9f42b67046d13358ae053aaafb5ecf4f1d308fce45a9c10355f4" {
			t.Fatal("expected the verified Linux amd64 0193 release")
		}
		run(old, true, "init", "--state-dir", state)
	}
	parityLegacy(t, state, old != "")
	if old != "" {
		dir := filepath.Join(root, "inbox", "book")
		upgradeCheck(t, os.MkdirAll(dir, 0700))
		upgradeCheck(t, os.WriteFile(filepath.Join(dir, "0001.txt"), []byte(parityBody), 0600))
		run(old, true, "library", "import", "--state-dir", state, "--library-root", root, "--name", "book", "--source", "narou/n9000ab", "--language", "ja", "--title", "Sample", "--apply")
		checkParityPair(t, state, root, 25)
		var reply struct {
			Data app.BackupResult `json:"data"`
		}
		raw := run(old, true, "backup", "create", "--with-library", "--state-dir", state, "--library-root", root, "--dest", archives, "--name", "before")
		upgradeCheck(t, json.Unmarshal([]byte(raw), &reply))
		if reply.Data.Schema != 25 || reply.Data.Format != backup.PairedFormatName || reply.Data.Archive == "" {
			t.Fatal("wrong pre-upgrade pair")
		}
		before = reply.Data.Archive
		run(next, true, "migrate", "--state-dir", state)
		out := run(old, false, "migrate", "--state-dir", state)
		if !strings.Contains(out, "newer") {
			t.Fatalf("wrong refusal %.200s", out)
		}
		t.Log("old CLI imported the fixture and captured schema 25, new CLI migrated, old CLI refused the newer ledger")
	}
	db, err := store.OpenForMaintenance(state)
	upgradeCheck(t, err)
	v, err := store.RunMigrations(db.DB())
	upgradeCheck(t, err)
	if v < 37 {
		t.Fatal(v)
	}
	if old == "" {
		lib, err := library.New(db.DB(), root)
		upgradeCheck(t, err)
		_, err = lib.PublishRevision(ctx, library.PublishRequest{Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "Sample", Chapters: []library.InputChapter{{Number: 1, Text: []byte(parityBody)}}})
		upgradeCheck(t, err)
	}
	upgradeCheck(t, db.Close())
	checkParityPair(t, state, root, v)

	capture := func(ctx context.Context, dir, name string) (app.BackupResult, error) {
		return app.CreatePairedBackup(ctx, state, dir, app.BackupRequest{DestDir: archives, Name: name})
	}
	interrupted, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = capture(interrupted, root, "aborted"); err == nil {
		t.Fatal("cancelled capture accepted")
	}
	missing := filepath.Join(parent, "missing")
	if _, err = capture(ctx, missing, "empty"); err == nil {
		t.Fatal("missing storage accepted")
	}
	for _, path := range []string{missing, filepath.Join(archives, "empty"), filepath.Join(archives, "aborted")} {
		if _, err = os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("invalid capture published %s", filepath.Base(path))
		}
	}
	archive, err := capture(ctx, root, "after")
	upgradeCheck(t, err)
	if archive.Format != backup.PairedFormatName || archive.Schema != v {
		t.Fatal("wrong v3 capture")
	}
	for _, path := range []string{state, root} {
		upgradeCheck(t, os.Rename(path, path+".offline"))
	}
	target := filepath.Join(parent, "current")
	manifest := filepath.Join(archive.Archive, backup.ManifestFileName)
	upgradeCheck(t, os.Rename(manifest, manifest+".partial"))
	if _, err := app.StagePair(ctx, archive.Archive, target); err == nil {
		t.Fatal("interrupted archive accepted")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("failed restore published")
	}
	upgradeCheck(t, os.Rename(manifest+".partial", manifest))
	recovered, err := app.StagePair(ctx, archive.Archive, target)
	upgradeCheck(t, err)
	if recovered.Status != "staged" || recovered.DB != archive.DB || recovered.DispatchStarted {
		t.Fatal("unsafe recovery")
	}
	checkParityPair(t, recovered.StateDir, recovered.LibraryRoot, v)
	t.Logf("25 → %d, 2 historical observations, 0 fabricated progress events, unlocked by default, missing storage, cancellation and incomplete archive refused, v3 recovered %d identical bytes", v, len(parityBody))
	if old != "" {
		run(next, true, "library", "reconcile", "--dry-run", "--state-dir", recovered.StateDir, "--library-root", recovered.LibraryRoot)
		previous := filepath.Join(parent, "rollback")
		run(old, true, "restore", before, "--stage-pair", previous)
		previousState, previousRoot := filepath.Join(previous, "state"), filepath.Join(previous, "library")
		checkParityPair(t, previousState, previousRoot, 25)
		run(old, true, "library", "reconcile", "--dry-run", "--state-dir", previousState, "--library-root", previousRoot)
		t.Log("paired rollback with old CLI, schema 25, original two observations and matching chapter bytes, both binaries reconciled")
	}
	for _, path := range []string{state, root} {
		if _, err = os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("offline source recreated")
		}
	}
}
