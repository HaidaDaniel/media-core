package store

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAPIKeyLifecycle(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := context.Background()

	secret, err := db.CreateAPIKey(ctx, "translator", []string{ScopeLibraryWrite, ScopeLibraryRead, ScopeLibraryRead})
	if err != nil {
		t.Fatalf("CreateAPIKey: %v", err)
	}
	if !strings.HasPrefix(secret.Key, "mc_") || len(secret.Key) < 40 {
		t.Fatalf("key = %q, want an mc_ bearer token", secret.Key)
	}
	if len(secret.Scopes) != 2 || secret.Scopes[0] != ScopeLibraryRead || secret.Scopes[1] != ScopeLibraryWrite {
		t.Fatalf("scopes = %v, want normalized read/write", secret.Scopes)
	}
	var stored string
	if err := db.DB().QueryRow(`SELECT key_sha256 FROM api_keys WHERE id = ?`, secret.ID).Scan(&stored); err != nil {
		t.Fatalf("read stored hash: %v", err)
	}
	if stored == secret.Key || len(stored) != 64 {
		t.Fatalf("stored key = %q, want a 64-char hash distinct from the token", stored)
	}

	auth, err := db.AuthenticateAPIKey(ctx, secret.Key)
	if err != nil || auth == nil || auth.ID != secret.ID {
		t.Fatalf("AuthenticateAPIKey = %+v, %v", auth, err)
	}
	if auth, err := db.AuthenticateAPIKey(ctx, "mc_wrong"); err != nil || auth != nil {
		t.Fatalf("wrong key = %+v, %v", auth, err)
	}
	if _, err := db.RevokeAPIKey(ctx, secret.ID); err != nil {
		t.Fatalf("RevokeAPIKey: %v", err)
	}
	if auth, err := db.AuthenticateAPIKey(ctx, secret.Key); err != nil || auth != nil {
		t.Fatalf("revoked key = %+v, %v", auth, err)
	}
	revoked, err := db.RevokeAPIKey(ctx, secret.ID)
	if err != nil {
		t.Fatalf("re-revoke: %v", err)
	}
	if revoked.RevokedAt == nil {
		t.Fatal("revoked key has no revocation instant")
	}
}

func TestAPIKeyRejectsUnknownScope(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	_, err := db.CreateAPIKey(context.Background(), "bad", []string{"library:admin"})
	if !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("error = %v, want ErrInvalidScope", err)
	}
}

func TestAPIAuditAppend(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := context.Background()
	if err := db.RecordAPIAudit(ctx, APIAuditInput{
		Scope: ScopeLibraryRead, Method: "GET", Path: "/api/v1/library/works/x",
		Status: 200, Outcome: "ok", RequestID: "req-1",
	}); err != nil {
		t.Fatalf("RecordAPIAudit: %v", err)
	}
	var count int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM api_audit WHERE request_id = 'req-1'`).Scan(&count); err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if count != 1 {
		t.Fatalf("audit rows = %d, want 1", count)
	}
	var keyID *string
	if err := db.DB().QueryRow(`SELECT api_key_id FROM api_audit WHERE request_id = 'req-1'`).Scan(&keyID); err != nil {
		t.Fatalf("read audit key id: %v", err)
	}
	if keyID != nil {
		t.Fatalf("api_key_id = %v, want NULL for an unauthenticated request", *keyID)
	}
}
