package library

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
)

var (
	sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	safeIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
)

// SHA256 returns the lowercase hex SHA-256 of the bytes.
func SHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// CanonicalFileName is the stable, subtitle-independent chapter filename.
func CanonicalFileName(number int) string {
	return fmt.Sprintf("%04d.txt", number)
}

// inventoryDigest canonicalizes the chapter list and returns its SHA-256.
// Canonical form is compact JSON with object keys sorted lexicographically;
// encoding/json sorts map keys, and no struct-order dependence is allowed so
// independent implementations derive the same revision identity.
// InventoryDigest exposes the canonical revision identity to callers that
// must validate a caller-supplied inventory hash before publication.
func InventoryDigest(chapters []Chapter) (string, error) { return inventoryDigest(chapters) }

func inventoryDigest(chapters []Chapter) (string, error) {
	entries := make([]map[string]any, len(chapters))
	for i, c := range chapters {
		entries[i] = map[string]any{
			"filename":      c.Filename,
			"number":        c.Number,
			"source_sha256": c.SourceSHA256,
		}
	}
	raw, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	return SHA256(raw), nil
}

func validSourceID(id string) bool { return safeIDPattern.MatchString(id) }

func validSHA(value string) bool { return sha256Pattern.MatchString(value) }
