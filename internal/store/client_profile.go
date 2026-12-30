package store

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"golang.org/x/sys/unix"
)

const ClientPrefix = "mcp1_"
const clientColumns = "id,name,profile,revision,created_at,expires_at,revoked_at"

var ErrClient = errors.New("invalid or inactive MCP client")

type ClientProfile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Profile   string `json:"profile"`
	Revision  int64  `json:"revision"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt *int64 `json:"expires_at,omitempty"`
	RevokedAt *int64 `json:"revoked_at,omitempty"`
}

func (c *ClientProfile) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&c.ID, &c.Name, &c.Profile, &c.Revision, &c.CreatedAt, &c.ExpiresAt, &c.RevokedAt)
}

func clientName(s string) bool {
	return s != "" && len(s) <= 96 && utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0 && !strings.Contains(s, ClientPrefix)
}

func supportedClientProfile(profile string) bool {
	return profile == "full" || profile == "admin"
}

// A database backup alone cannot reactivate a previously revoked client.
// The private local key is created only by the operator's issue/rotate path.
// Authentication never creates or replaces the file.
func (d *Database) clientVerifier(token string, create bool) ([]byte, error) {
	if !strings.HasPrefix(token, ClientPrefix) || len(token) != len(ClientPrefix)+64 {
		return nil, ErrClient
	}
	path := filepath.Join(filepath.Dir(d.path), "mcp-client.local")
	key := make([]byte, 32)
	if create {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			rand.Read(key)
			_, err = f.Write(key)
			if err == nil {
				err = f.Sync()
			}
			closeErr := f.Close()
			if err != nil || closeErr != nil {
				return nil, ErrClient
			}
		} else if !errors.Is(err, os.ErrExist) {
			return nil, ErrClient
		}
	}
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, ErrClient
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() != int64(len(key)) {
		return nil, ErrClient
	}
	if _, err = io.ReadFull(f, key); err != nil {
		return nil, ErrClient
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(token))
	return mac.Sum(nil), nil
}

func (d *Database) AuthenticateClient(ctx context.Context, token string) (ClientProfile, error) {
	verifier, err := d.clientVerifier(token, false)
	if err != nil {
		return ClientProfile{}, ErrClient
	}
	var c ClientProfile
	err = c.scan(d.db.QueryRowContext(ctx, "SELECT "+clientColumns+" FROM mcp_clients WHERE verifier=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>?)", verifier, time.Now().Unix()))
	if err != nil || !supportedClientProfile(c.Profile) {
		return ClientProfile{}, ErrClient
	}
	return c, nil
}

func (d *Database) Clients(ctx context.Context) ([]ClientProfile, error) {
	rows, err := d.db.QueryContext(ctx, "SELECT "+clientColumns+" FROM mcp_clients ORDER BY created_at,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ClientProfile{}
	for rows.Next() {
		var c ClientProfile
		if err := c.scan(rows); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ManageClient returns the newly issued token separately from listable metadata.
func (d *Database) ManageClient(ctx context.Context, action string, c ClientProfile) (ClientProfile, string, error) {
	empty := ClientProfile{}
	now := time.Now().Unix()
	c.Name = strings.TrimSpace(c.Name)
	switch action {
	case "issue":
		if c.Profile == "" {
			c.Profile = "full"
		}
		if c.ID != "" || !clientName(c.Name) || !supportedClientProfile(c.Profile) || c.ExpiresAt != nil && *c.ExpiresAt <= now {
			return empty, "", ErrClient
		}
		id, err := domain.NewUUID()
		if err != nil {
			return empty, "", err
		}
		c.ID = id
	case "rotate", "revoke":
		if c.ID == "" || c.Profile != "" || c.ExpiresAt != nil || c.Name != "" && (action != "rotate" || !clientName(c.Name)) {
			return empty, "", ErrClient
		}
	default:
		return empty, "", ErrClient
	}
	var out ClientProfile
	var token string
	var row *sql.Row
	if action == "revoke" {
		row = d.db.QueryRowContext(ctx, "UPDATE mcp_clients SET revoked_at=?,verifier=NULL,revision=revision+1 WHERE id=? AND revoked_at IS NULL RETURNING "+clientColumns, now, c.ID)
	} else {
		buf := make([]byte, 32)
		rand.Read(buf)
		token = ClientPrefix + hex.EncodeToString(buf)
		verifier, err := d.clientVerifier(token, true)
		if err != nil {
			return empty, "", err
		}
		if action == "issue" {
			row = d.db.QueryRowContext(ctx, "INSERT INTO mcp_clients(id,name,profile,created_at,expires_at,verifier) VALUES(?,?,?,?,?,?) RETURNING "+clientColumns, c.ID, c.Name, c.Profile, now, c.ExpiresAt, verifier)
		} else {
			row = d.db.QueryRowContext(ctx, "UPDATE mcp_clients SET verifier=?,name=COALESCE(NULLIF(?,''),name),revision=revision+1 WHERE id=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>?) RETURNING "+clientColumns, verifier, c.Name, c.ID, now)
		}
	}
	if err := out.scan(row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return empty, "", ErrClient
		}
		return empty, "", err
	}
	return out, token, nil
}
