package store

import "testing"

func TestChangeProposalsUpgrade(t *testing.T) {
	dir := t.TempDir()
	db := openRaw(t, dir)
	if err := ensureLedger(db); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:36] {
		if err := applyMigration(db, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES('series',1,'then','then');
 INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES('episodes','series','anime',8,'then','then');
 INSERT INTO progress_observations(id,edition_id,unit,position,observed_at,recorded_at,actor) VALUES('prior','episodes','episode','4','then','then','{}');
  CREATE TABLE change_proposal_probe(probe TEXT); CREATE INDEX change_proposals_recent ON change_proposal_probe(probe);`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunMigrations(db); err == nil {
		t.Fatal("conflicting index should abort migration")
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='change_proposals'").Scan(&n); err != nil || n != 0 {
		t.Fatal("partial DDL", n, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&n); err != nil || n != 36 {
		t.Fatal(n, err)
	}
	if _, err := db.Exec("DROP TABLE change_proposal_probe"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := RunMigrations(db); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		db = openRaw(t, dir)
		if err := db.QueryRow(`SELECT count(*) FROM progress_observations p JOIN editions e ON e.id=p.edition_id
 WHERE p.id='prior' AND e.kind='anime' AND e.revision=8 AND p.unit='episode' AND p.position='4'
 AND NOT EXISTS(SELECT 1 FROM change_proposals) AND NOT EXISTS(SELECT 1 FROM completed_chapters)`).Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
}
