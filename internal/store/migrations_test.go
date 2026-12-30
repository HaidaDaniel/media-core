package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// openRaw opens an unconfigured driver connection on a temporary database
// file for runner-level tests.
func openRaw(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, DBFileName))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// TestMigrationLoadOrdersAndValidates pins the embedded set's shape; update
// it when a task appends a new migration.
func TestMigrationLoadOrdersAndValidates(t *testing.T) {
	migs, err := loadMigrations()
	if err != nil {
		t.Fatalf("loadMigrations: %v", err)
	}
	if len(migs) != 37 {
		t.Fatalf("embedded migrations = %d, want 37 (0001 baseline, 0002 works/titles, 0003 editions, 0004 identity, 0005 consumption, 0006 progress, 0007 intention/tags, 0008 notes, 0009 ratings, 0010 references, 0011 relations, 0012 imports, 0013 release bindings, 0014 artwork, 0015 library, 0016 library api, 0017 translation version identity, 0018 acquisition, 0019 acquisition refresh token, 0020 import external editions, 0021_watch_links.sql, 0022_chapter_keys.sql, 0023_watch_inventory.sql, 0024_watch_replay.sql, 0025_work_catalog_links.sql, 0026_change_log.sql, 0027_catalog_changes.sql, 0028_link_changes.sql, 0029_artwork_changes.sql, 0030_chapter_publications.sql, 0031_content_changes.sql, 0032_watch_changes.sql, 0033_reading_anchor.sql, 0034_reader_bookmarks.sql, 0035_client_profiles.sql, 0036_write_policy.sql, 0037_change_proposals.sql)", len(migs))
	}
	if migs[0].Version != 1 || migs[0].Name != "0001_schema.sql" {
		t.Fatalf("migration 1 = %+v, want version 1 named 0001_schema.sql", migs[0])
	}
	if migs[1].Version != 2 || migs[1].Name != "0002_works_titles.sql" {
		t.Fatalf("migration 2 = %+v, want version 2 named 0002_works_titles.sql", migs[1])
	}
	if migs[2].Version != 3 || migs[2].Name != "0003_editions.sql" {
		t.Fatalf("migration 3 = %+v, want version 3 named 0003_editions.sql", migs[2])
	}
	if migs[3].Version != 4 || migs[3].Name != "0004_identity.sql" {
		t.Fatalf("migration 4 = %+v, want version 4 named 0004_identity.sql", migs[3])
	}
	if migs[4].Version != 5 || migs[4].Name != "0005_consumption.sql" {
		t.Fatalf("migration 5 = %+v, want version 5 named 0005_consumption.sql", migs[4])
	}
	if migs[5].Version != 6 || migs[5].Name != "0006_progress.sql" {
		t.Fatalf("migration 6 = %+v, want version 6 named 0006_progress.sql", migs[5])
	}
	if migs[6].Version != 7 || migs[6].Name != "0007_intention_tags.sql" {
		t.Fatalf("migration 7 = %+v, want version 7 named 0007_intention_tags.sql", migs[6])
	}
	if migs[7].Version != 8 || migs[7].Name != "0008_notes.sql" {
		t.Fatalf("migration 8 = %+v, want version 8 named 0008_notes.sql", migs[7])
	}
	if migs[8].Version != 9 || migs[8].Name != "0009_ratings.sql" {
		t.Fatalf("migration 9 = %+v, want version 9 named 0009_ratings.sql", migs[8])
	}
	if migs[9].Version != 10 || migs[9].Name != "0010_references.sql" {
		t.Fatalf("migration 10 = %+v, want version 10 named 0010_references.sql", migs[9])
	}
	if migs[10].Version != 11 || migs[10].Name != "0011_relations.sql" {
		t.Fatalf("migration 11 = %+v, want version 11 named 0011_relations.sql", migs[10])
	}
	if migs[11].Version != 12 || migs[11].Name != "0012_imports.sql" {
		t.Fatalf("migration 12 = %+v, want version 12 named 0012_imports.sql", migs[11])
	}
	if migs[12].Version != 13 || migs[12].Name != "0013_release_bindings.sql" {
		t.Fatalf("migration 13 = %+v, want version 13 named 0013_release_bindings.sql", migs[12])
	}
	if migs[13].Version != 14 || migs[13].Name != "0014_artwork.sql" {
		t.Fatalf("migration 14 = %+v, want version 14 named 0014_artwork.sql", migs[13])
	}
	if migs[14].Version != 15 || migs[14].Name != "0015_library.sql" {
		t.Fatalf("migration 15 = %+v, want version 15 named 0015_library.sql", migs[14])
	}
	if migs[15].Version != 16 || migs[15].Name != "0016_library_api.sql" {
		t.Fatalf("migration 16 = %+v, want version 16 named 0016_library_api.sql", migs[15])
	}
	if migs[16].Version != 17 || migs[16].Name != "0017_translation_version_identity.sql" {
		t.Fatalf("migration 17 = %+v, want version 17 named 0017_translation_version_identity.sql", migs[16])
	}
	if migs[17].Version != 18 || migs[17].Name != "0018_acquisition.sql" {
		t.Fatalf("migration 18 = %+v, want version 18 named 0018_acquisition.sql", migs[17])
	}
	if migs[18].Version != 19 || migs[18].Name != "0019_acquisition_refresh_token.sql" {
		t.Fatalf("migration 19 = %+v, want version 19 named 0019_acquisition_refresh_token.sql", migs[18])
	}
	if migs[19].Version != 20 || migs[19].Name != "0020_import_external_editions.sql" {
		t.Fatalf("migration 20 = %+v, want version 20 named 0020_import_external_editions.sql", migs[19])
	}
	if migs[20].Version != 21 || migs[20].Name != "0021_watch_links.sql" {
		t.Fatalf("migration 21 = %+v", migs[20])
	}
	if migs[21].Version != 22 || migs[21].Name != "0022_chapter_keys.sql" {
		t.Fatalf("migration 22 = %+v", migs[21])
	}
	if migs[22].Version != 23 || migs[22].Name != "0023_watch_inventory.sql" {
		t.Fatalf("migration 23 = %+v", migs[22])
	}
	if migs[23].Version != 24 || migs[23].Name != "0024_watch_replay.sql" {
		t.Fatalf("migration 24 = %+v", migs[23])
	}
	if migs[24].Version != 25 || migs[24].Name != "0025_work_catalog_links.sql" || migs[25].Version != 26 || migs[25].Name != "0026_change_log.sql" {
		t.Fatalf("migrations 25 and 26 = %+v", migs[24:])
	}
	if migs[26].Version != 27 || migs[26].Name != "0027_catalog_changes.sql" {
		t.Fatalf("migration 27 = %+v", migs[26])
	}
	if migs[27].Version != 28 || migs[27].Name != "0028_link_changes.sql" {
		t.Fatalf("migration 28 = %+v", migs[27])
	}
	if migs[28].Version != 29 || migs[28].Name != "0029_artwork_changes.sql" {
		t.Fatalf("migration 29 = %+v", migs[28])
	}
	if migs[29].Version != 30 || migs[29].Name != "0030_chapter_publications.sql" {
		t.Fatalf("migration 30 = %+v", migs[29])
	}
	if migs[30].Version != 31 || migs[30].Name != "0031_content_changes.sql" {
		t.Fatalf("migration 31 = %+v", migs[30])
	}
	if migs[31].Version != 32 || migs[31].Name != "0032_watch_changes.sql" {
		t.Fatalf("migration 32 = %+v", migs[31])
	}
	if migs[32].Version != 33 || migs[32].Name != "0033_reading_anchor.sql" {
		t.Fatalf("migration 33 = %+v", migs[32])
	}
	if migs[33].Version != 34 || migs[33].Name != "0034_reader_bookmarks.sql" {
		t.Fatalf("migration 34 = %+v", migs[33])
	}
	if migs[34].Version != 35 || migs[34].Name != "0035_client_profiles.sql" {
		t.Fatalf("migration 35 = %+v", migs[34])
	}
	if migs[35].Version != 36 || migs[35].Name != "0036_write_policy.sql" {
		t.Fatalf("migration 36 = %+v", migs[35])
	}
	if migs[36].Version != 37 || migs[36].Name != "0037_change_proposals.sql" {
		t.Fatalf("migration 37 = %+v", migs[36])
	}
	for _, m := range migs {
		if strings.TrimSpace(m.SQL) == "" {
			t.Fatalf("migration %s SQL is empty", m.Name)
		}
	}
}

func TestMigrationParseName(t *testing.T) {
	cases := []struct {
		name string
		want int
		ok   bool
	}{
		{"0001_schema.sql", 1, true},
		{"0012_works.sql", 12, true},
		{"12345_x.sql", 0, false},
		{"0001.sql", 0, false},
		{"0001_.sql", 0, false},
		{"0000_a.sql", 0, false},
		{"abcd_a.sql", 0, false},
		{"readme.md", 0, false},
	}
	for _, c := range cases {
		got, ok := parseMigrationName(c.name)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("parseMigrationName(%q) = (%d, %v), want (%d, %v)", c.name, got, ok, c.want, c.ok)
		}
	}
}

// TestMigrationRunAppliesOnce proves a fresh database ends at the current
// schema version with complete, well-formed ledger rows.
func TestMigrationRunAppliesOnce(t *testing.T) {
	db := openRaw(t, t.TempDir())
	version, err := RunMigrations(db)
	if err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if version != 37 {
		t.Fatalf("schema version = %d, want 37", version)
	}
	for _, want := range []struct {
		version int
		name    string
	}{
		{1, "0001_schema.sql"},
		{2, "0002_works_titles.sql"},
		{3, "0003_editions.sql"},
		{4, "0004_identity.sql"},
		{5, "0005_consumption.sql"},
		{6, "0006_progress.sql"},
		{7, "0007_intention_tags.sql"},
		{8, "0008_notes.sql"},
		{9, "0009_ratings.sql"},
		{10, "0010_references.sql"},
		{11, "0011_relations.sql"},
		{12, "0012_imports.sql"},
		{13, "0013_release_bindings.sql"},
		{14, "0014_artwork.sql"},
		{15, "0015_library.sql"},
		{16, "0016_library_api.sql"},
		{17, "0017_translation_version_identity.sql"},
		{18, "0018_acquisition.sql"},
		{19, "0019_acquisition_refresh_token.sql"},
		{20, "0020_import_external_editions.sql"},
		{21, "0021_watch_links.sql"},
		{22, "0022_chapter_keys.sql"},
		{23, "0023_watch_inventory.sql"},
		{24, "0024_watch_replay.sql"},
		{25, "0025_work_catalog_links.sql"},
		{26, "0026_change_log.sql"},
		{27, "0027_catalog_changes.sql"},
		{28, "0028_link_changes.sql"},
		{29, "0029_artwork_changes.sql"},
		{30, "0030_chapter_publications.sql"},
		{31, "0031_content_changes.sql"},
		{32, "0032_watch_changes.sql"},
		{33, "0033_reading_anchor.sql"},
		{34, "0034_reader_bookmarks.sql"},
		{35, "0035_client_profiles.sql"},
		{36, "0036_write_policy.sql"},
		{37, "0037_change_proposals.sql"},
	} {
		var name, appliedAt string
		if err := db.QueryRow(`SELECT name, applied_at FROM schema_migrations WHERE version = ?`, want.version).Scan(&name, &appliedAt); err != nil {
			t.Fatalf("read ledger row %d: %v", want.version, err)
		}
		if name != want.name {
			t.Errorf("ledger name for %d = %q, want %s", want.version, name, want.name)
		}
		if _, err := time.Parse(time.RFC3339, appliedAt); err != nil {
			t.Errorf("ledger applied_at %q is not RFC3339: %v", appliedAt, err)
		}
	}
}

// TestMigrationRunRepeatIsNoop proves an already-applied migration set is
// left untouched: the ledger row count does not grow.
func TestMigrationRunRepeatIsNoop(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if _, err := RunMigrations(db); err != nil {
		t.Fatalf("first RunMigrations: %v", err)
	}
	version, err := RunMigrations(db)
	if err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	if version != 37 {
		t.Fatalf("schema version = %d, want 37", version)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	if count != 37 {
		t.Fatalf("ledger rows = %d, want 37", count)
	}
}

// TestMigrationRunRollsBackInvalid proves a failing migration rolls back
// everything it started: no partial tables survive and the ledger is
// unchanged, so the previous schema and data stay intact.
func TestMigrationRunRollsBackInvalid(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if _, err := RunMigrations(db); err != nil {
		t.Fatalf("baseline RunMigrations: %v", err)
	}
	bad := migration{
		Version: 29,
		Name:    "0029_bad.sql",
		SQL:     "CREATE TABLE rollback_probe (x INTEGER); INSERT INTO rollback_probe VALUES (1); SELECT * FROM no_such_table;",
	}
	if err := applyMigration(db, bad); err == nil {
		t.Fatal("invalid migration: want error, got nil")
	}
	var probe int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'rollback_probe'`).Scan(&probe); err != nil {
		t.Fatalf("probe table check: %v", err)
	}
	if probe != 0 {
		t.Fatal("rollback_probe survived the failed migration")
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	if count != 37 {
		t.Fatalf("ledger rows = %d, want 37 (failed migration must not be recorded)", count)
	}
}

// TestMigrationRunRejectsNewerLedger proves the runner never downgrades or
// silently accepts a ledger from a newer build.
func TestMigrationRunRejectsNewerLedger(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if _, err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations (version, name, applied_at) VALUES (99, '0099_future.sql', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert future ledger row: %v", err)
	}
	if _, err := RunMigrations(db); !errors.Is(err, ErrSchemaNewer) {
		t.Fatalf("RunMigrations on newer ledger: err = %v, want ErrSchemaNewer", err)
	}
}

func TestMigrationCheckSchemaFreshMissing(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if err := CheckSchema(db); !errors.Is(err, ErrSchemaMissing) {
		t.Fatalf("CheckSchema on fresh database: err = %v, want ErrSchemaMissing", err)
	}
}

func TestMigrationCheckSchemaCurrent(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if _, err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if err := CheckSchema(db); err != nil {
		t.Fatalf("CheckSchema on current database: err = %v, want nil", err)
	}
}

func TestMigrationCheckSchemaNewer(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if _, err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations (version, name, applied_at) VALUES (99, '0099_future.sql', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert future ledger row: %v", err)
	}
	if err := CheckSchema(db); !errors.Is(err, ErrSchemaNewer) {
		t.Fatalf("CheckSchema on newer schema: err = %v, want ErrSchemaNewer", err)
	}
}

// TestSchemaStateError pins the boundary decision for every ledger state.
func TestSchemaStateError(t *testing.T) {
	migs := []migration{{Version: 1}, {Version: 2}, {Version: 3}}
	set := func(versions ...int) map[int]bool {
		out := map[int]bool{}
		for _, v := range versions {
			out[v] = true
		}
		return out
	}
	cases := []struct {
		name    string
		applied map[int]bool
		want    error
	}{
		{"missing", set(), ErrSchemaMissing},
		{"pending", set(1, 2), ErrSchemaPending},
		{"newer", set(1, 2, 3, 5), ErrSchemaNewer},
		{"current", set(1, 2, 3), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := schemaStateError(c.applied, migs); !errors.Is(err, c.want) {
				t.Fatalf("schemaStateError(%v) = %v, want %v", c.applied, err, c.want)
			}
		})
	}
	// A ledger whose maximum equals the current version but which is missing
	// an earlier migration must be rejected as pending.
	if err := schemaStateError(set(1, 3), migs); !errors.Is(err, ErrSchemaPending) {
		t.Fatalf("ledger with a gap = %v, want ErrSchemaPending", err)
	}
}

func TestMigrationCheckSchemaRejectsIncompleteLedger(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if err := ensureLedger(db); err != nil {
		t.Fatalf("ensureLedger: %v", err)
	}
	current, err := currentSchemaVersion()
	if err != nil {
		t.Fatalf("currentSchemaVersion: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, 'latest_only.sql', '2026-01-01T00:00:00Z')`, current); err != nil {
		t.Fatalf("insert latest-only ledger row: %v", err)
	}
	if err := CheckSchema(db); !errors.Is(err, ErrSchemaPending) {
		t.Fatalf("CheckSchema on a latest-only ledger: %v, want ErrSchemaPending", err)
	}
}
