package store

import (
	"errors"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"testing"
	"time"
)

func TestWritePolicyUpgrade(t *testing.T) {
	dir := t.TempDir()
	db := openRaw(t, dir)
	if err := ensureLedger(db); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:35] {
		if err := applyMigration(db, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES('series',1,'then','then');
 INSERT INTO editions(id,work_id,kind,revision,created_at,updated_at) VALUES('episodes','series','anime',8,'then','then');
 INSERT INTO progress_observations(id,edition_id,unit,position,observed_at,recorded_at,actor) VALUES('prior','episodes','episode','4','then','then','{}');
  CREATE TABLE write_policy_probe(probe TEXT); CREATE INDEX mcp_audit_recent ON write_policy_probe(probe);`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunMigrations(db); err == nil {
		t.Fatal("conflicting index should abort migration")
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='mcp_policy'").Scan(&n); err != nil || n != 0 {
		t.Fatal("partial DDL", n, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&n); err != nil || n != 35 {
		t.Fatal(n, err)
	}
	if _, err := db.Exec("DROP TABLE write_policy_probe"); err != nil {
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
 AND EXISTS(SELECT 1 FROM mcp_policy WHERE revision=0 AND paused=0) AND NOT EXISTS(SELECT 1 FROM completed_chapters)`).Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
}

func TestPolicyWaitsForFence(t *testing.T) {
	dir := t.TempDir()
	d := openMigrated(t, dir)
	defer d.Close()
	other, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	owner := domain.Command(t.Context(), domain.CLI)
	cli, _, err := d.ManageClient(owner, "issue", ClientProfile{Name: "worker"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithClient(domain.ClientCommand(t.Context(), cli.ID), cli)
	job := AccessRequest{Tool: "create_download_job"}
	fence, err := other.policyFence(true)
	if err != nil {
		t.Fatal(err)
	}
	pending := make(chan error, 1)
	go func() {
		release, err := d.PermitMCP(ctx, job)
		if err == nil {
			release()
		}
		pending <- err
	}()
	select {
	case <-pending:
		fence()
		t.Fatal("job crossed active fence")
	case <-time.After(60 * time.Millisecond):
	}
	if _, err := other.DB().Exec("UPDATE mcp_policy SET paused=1,revision=revision+1"); err != nil {
		fence()
		t.Fatal(err)
	}
	fence()
	if err := <-pending; !errors.Is(err, ErrPolicyDenied) {
		t.Fatal("queued job used stale policy", err)
	}
	t.Log("queued request across two DB handles denied after pause")
}
