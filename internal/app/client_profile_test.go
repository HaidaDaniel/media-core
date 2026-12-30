package app

import (
	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"path/filepath"
	"strings"
	"testing"
)

func TestClientProfileRecovery(t *testing.T) {
	s := newTestService(t)
	ctx := t.Context()
	seedExportHistory(t, s)
	dir := filepath.Dir(s.db.Path())
	root := t.TempDir()
	if _, err := library.New(s.db.DB(), root); err != nil {
		t.Fatal(err)
	}
	c, key, err := s.db.ManageClient(ctx, "issue", store.ClientProfile{Name: "private-label", Profile: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	_, raw := exportDocument(t, s)
	if strings.Contains(raw, key) || strings.Contains(raw, "private-label") || strings.Contains(raw, "verifier") || !strings.Contains(raw, c.ID) {
		t.Fatal("credential metadata projection")
	}
	if err = s.db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := db.AuthenticateClient(ctx, key); err != nil || got.ID != c.ID {
		t.Fatal("restart lost credential")
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	copy, err := backup.Create(ctx, backup.Options{StateDir: dir, LibraryRoot: root, DestDir: t.TempDir(), Name: "clients"})
	if err != nil {
		t.Fatal(err)
	}
	pair, err := backup.StagePair(ctx, copy.Path, filepath.Join(t.TempDir(), "pair"))
	if err != nil {
		t.Fatal(err)
	}
	restored, err := store.Open(pair.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if _, err = restored.AuthenticateClient(ctx, key); err == nil {
		t.Fatal("restored credential active")
	}
	next, token, err := restored.ManageClient(ctx, "rotate", store.ClientProfile{ID: c.ID})
	if err != nil || next.ID != c.ID {
		t.Fatal("rotation after restore failed", err)
	}
	if _, err = restored.AuthenticateClient(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err = restored.AuthenticateClient(ctx, key); err == nil {
		t.Fatal("old credential accepted after rotation")
	}
	t.Log("populated export redacted, restart accepted, staged pair denied original, rotation accepted")
}

func TestClientProfileInPlaceRestore(t *testing.T) {
	s := newTestService(t)
	ctx := t.Context()
	dir := filepath.Dir(s.db.Path())
	c, token, err := s.db.ManageClient(ctx, "issue", store.ClientProfile{Name: "old"})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := backup.Create(ctx, backup.Options{StateDir: dir, DestDir: t.TempDir(), Name: "before-revoke"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.db.ManageClient(ctx, "revoke", store.ClientProfile{ID: c.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.AuthenticateClient(ctx, token); err == nil {
		t.Fatal("revocation ineffective")
	}
	if err = s.db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = backup.Restore(ctx, backup.RestoreOptions{Archive: snap.Path, StateDir: dir, Force: true}); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.AuthenticateClient(ctx, token); err == nil {
		t.Fatal("revoked key revived by restore")
	}
	if _, _, err = db.ManageClient(ctx, "issue", store.ClientProfile{Name: "fresh"}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.AuthenticateClient(ctx, token); err == nil {
		t.Fatal("old key active after fresh issue")
	}
	t.Log("revoked token denied before and after forced restore, including after issuing a new key")
}
