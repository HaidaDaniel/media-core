package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestLibraryReconcileCLIReportsConsistentStore(t *testing.T) {
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")

	mdb, err := store.OpenForMaintenance(state)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(mdb.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := mdb.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}

	db, err := store.Open(state)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.DB().Exec(`INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert work: %v", err)
	}
	if _, err := db.DB().Exec(`INSERT INTO editions (id, work_id, kind, revision, created_at, updated_at) VALUES ('e1', 'w1', 'web_novel', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert edition: %v", err)
	}
	st, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatalf("new library: %v", err)
	}
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "ncli", "e1", "ja", "作品"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if _, err := st.PublishRevision(ctx, library.PublishRequest{
		Provider: "narou", SourceID: "ncli", Language: "ja", Title: "作品",
		Chapters: []library.InputChapter{{Number: 1, Title: "第一話", Text: []byte("本文\n")}},
	}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	var out bytes.Buffer
	if err := runLibrary([]string{"reconcile", "--state-dir", state, "--library-root", root, "--dry-run"}, &out); err != nil {
		t.Fatalf("runLibrary: %v", err)
	}
	var env struct {
		OK   bool `json:"ok"`
		Data struct {
			OK     bool `json:"ok"`
			Issues []struct {
				Kind string `json:"kind"`
			} `json:"issues"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v (%s)", err, out.String())
	}
	if !env.OK || !env.Data.OK || len(env.Data.Issues) != 0 {
		t.Fatalf("unexpected reconcile report: %s", out.String())
	}
}

func TestLibraryReconcileCLIRequiresRoot(t *testing.T) {
	var out bytes.Buffer
	err := runLibrary([]string{"reconcile"}, &out)
	if err == nil {
		t.Fatal("expected an error when no library root is configured")
	}
}
