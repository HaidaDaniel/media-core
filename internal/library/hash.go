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
// Struct field order is fixed, so encoding/json produces a deterministic
// compact representation without map ordering ambiguity.
func inventoryDigest(chapters []Chapter) (string, error) {
	type entry struct {
		Number       int    `json:"number"`
		Filename     string `json:"filename"`
		SourceSHA256 string `json:"source_sha256"`
	}
	entries := make([]entry, len(chapters))
	for i, c := range chapters {
		entries[i] = entry{Number: c.Number, Filename: c.Filename, SourceSHA256: c.SourceSHA256}
	}
	raw, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	return SHA256(raw), nil
}

func validSourceID(id string) bool { return safeIDPattern.MatchString(id) }

func validSHA(value string) bool { return sha256Pattern.MatchString(value) }
