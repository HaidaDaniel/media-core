package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// Library API scopes. A credential may carry several scopes; each endpoint
// requires exactly one of them.
const (
	ScopeLibraryRead     = "library:read"
	ScopeLibraryWrite    = "library:write"
	ScopeDownloaderWrite = "downloader:write"
)

// ErrAPIKeyNotFound is returned when no live credential has the id.
var ErrAPIKeyNotFound = errors.New("store: api key not found")

// ErrInvalidScope is returned for an unknown or duplicate scope.
var ErrInvalidScope = errors.New("store: invalid api key scope")

// APIKey is one machine credential. KeySHA256 is the lowercase hex hash of
// the full bearer token; the raw token is never stored.
type APIKey struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"`
	CreatedAt string   `json:"created_at"`
	RevokedAt *string  `json:"revoked_at,omitempty"`
}

// APIKeySecret is the one-time creation result: the visible key metadata and
// the raw bearer token that is shown once and never persisted.
type APIKeySecret struct {
	APIKey
	Key string `json:"key"`
}

// APIAuditInput is one request audit record.
type APIAuditInput struct {
	APIKeyID  string
	KeyName   string
	Scope     string
	Method    string
	Path      string
	Status    int
	Outcome   string
	RequestID string
}

// NormalizeScopes canonicalizes a scope set: known values only, no
// duplicates, sorted for a stable stored representation.
func NormalizeScopes(scopes []string) ([]string, error) {
	seen := make(map[string]bool, len(scopes))
	out := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		switch scope {
		case ScopeLibraryRead, ScopeLibraryWrite, ScopeDownloaderWrite:
		default:
			return nil, fmt.Errorf("%w: %q", ErrInvalidScope, scope)
		}
		if seen[scope] {
			continue
		}
		seen[scope] = true
		out = append(out, scope)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: at least one scope is required", ErrInvalidScope)
	}
	sort.Strings(out)
	return out, nil
}

func splitScopes(raw string) []string {
	parts := strings.Fields(raw)
	sort.Strings(parts)
	return parts
}

func hashAPIKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newAPIKeyToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("store: generate api key: %w", err)
	}
	return "mc_" + hex.EncodeToString(buf[:]), nil
}

// CreateAPIKey stores a fresh scoped credential and returns the raw token
// once. A repeated call always creates a distinct credential.
func (d *Database) CreateAPIKey(ctx context.Context, name string, scopes []string) (APIKeySecret, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return APIKeySecret{}, fmt.Errorf("store: api key name is required")
	}
	normalized, err := NormalizeScopes(scopes)
	if err != nil {
		return APIKeySecret{}, err
	}
	id, err := domain.NewUUID()
	if err != nil {
		return APIKeySecret{}, err
	}
	token, err := newAPIKeyToken()
	if err != nil {
		return APIKeySecret{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = d.db.ExecContext(ctx, `INSERT INTO api_keys (id, name, key_sha256, scopes, created_at)
		VALUES (?, ?, ?, ?, ?)`, id, name, hashAPIKey(token), strings.Join(normalized, " "), now)
	if err != nil {
		return APIKeySecret{}, fmt.Errorf("store: insert api key: %w", err)
	}
	return APIKeySecret{
		APIKey: APIKey{ID: id, Name: name, Scopes: normalized, CreatedAt: now},
		Key:    token,
	}, nil
}

// ListAPIKeys returns every credential, live and revoked, in creation order.
func (d *Database) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT id, name, scopes, created_at, revoked_at
		FROM api_keys ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("store: list api keys: %w", err)
	}
	defer rows.Close()
	out := []APIKey{}
	for rows.Next() {
		var key APIKey
		var scopes string
		var revoked sql.NullString
		if err := rows.Scan(&key.ID, &key.Name, &scopes, &key.CreatedAt, &revoked); err != nil {
			return nil, fmt.Errorf("store: scan api key: %w", err)
		}
		key.Scopes = splitScopes(scopes)
		if revoked.Valid {
			key.RevokedAt = &revoked.String
		}
		out = append(out, key)
	}
	return out, rows.Err()
}

// RevokeAPIKey marks a credential revoked. Revocation is idempotent: an
// already-revoked key keeps its first revocation instant.
func (d *Database) RevokeAPIKey(ctx context.Context, id string) (APIKey, error) {
	if strings.TrimSpace(id) == "" {
		return APIKey{}, ErrAPIKeyNotFound
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := d.db.ExecContext(ctx, `UPDATE api_keys SET revoked_at = COALESCE(revoked_at, ?) WHERE id = ?`, now, id); err != nil {
		return APIKey{}, fmt.Errorf("store: revoke api key: %w", err)
	}
	var key APIKey
	var scopes string
	var revoked sql.NullString
	err := d.db.QueryRowContext(ctx, `SELECT id, name, scopes, created_at, revoked_at FROM api_keys WHERE id = ?`, id).
		Scan(&key.ID, &key.Name, &scopes, &key.CreatedAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return APIKey{}, ErrAPIKeyNotFound
	}
	if err != nil {
		return APIKey{}, fmt.Errorf("store: read api key: %w", err)
	}
	key.Scopes = splitScopes(scopes)
	if revoked.Valid {
		key.RevokedAt = &revoked.String
	}
	return key, nil
}

// AuthenticateAPIKey resolves a bearer token against every live credential
// with a constant-time hash comparison. It returns the credential, or nil
// when the token is missing, unknown or revoked.
func (d *Database) AuthenticateAPIKey(ctx context.Context, token string) (*APIKey, error) {
	if strings.TrimSpace(token) == "" {
		return nil, nil
	}
	provided := []byte(hashAPIKey(token))
	rows, err := d.db.QueryContext(ctx, `SELECT id, name, key_sha256, scopes, created_at
		FROM api_keys WHERE revoked_at IS NULL ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("store: read api keys: %w", err)
	}
	defer rows.Close()
	var match *APIKey
	matchRank := 0
	index := 0
	for rows.Next() {
		var key APIKey
		var stored, scopes string
		if err := rows.Scan(&key.ID, &key.Name, &stored, &scopes, &key.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scan api key: %w", err)
		}
		index++
		equal := subtle.ConstantTimeCompare(provided, []byte(stored))
		// Always compare every row so the loop cost does not reveal which
		// credential matched. The first matching row (creation order) wins.
		if equal == 1 && (match == nil || index < matchRank) {
			key.Scopes = splitScopes(scopes)
			cp := key
			match = &cp
			matchRank = index
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: read api keys: %w", err)
	}
	return match, nil
}

// RecordAPIAudit appends one Library API audit row.
func (d *Database) RecordAPIAudit(ctx context.Context, in APIAuditInput) error {
	id, err := domain.NewUUID()
	if err != nil {
		return err
	}
	_, err = d.db.ExecContext(ctx, `INSERT INTO api_audit
		(id, api_key_id, key_name, scope, method, path, status, outcome, request_id, recorded_at)
		VALUES (?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, NULLIF(?, ''), ?)`,
		id, in.APIKeyID, in.KeyName, in.Scope, in.Method, in.Path, in.Status, in.Outcome, in.RequestID,
		time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("store: record api audit: %w", err)
	}
	return nil
}
