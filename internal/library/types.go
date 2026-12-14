// Package library owns the canonical content inventory: source identity,
// immutable content-addressed source revisions, chapter bytes in a local blob
// store, and multi-version translations. It never stores chapter text in
// SQLite and never executes external commands.
package library

import (
	"database/sql"
	"time"
)

// SourceIdentity is a canonical external publication identity.
type SourceIdentity struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// Source is a bound content source.
type Source struct {
	SourceID        string         `json:"source_id"`
	Identity        SourceIdentity `json:"source"`
	EditionID       string         `json:"edition_id"`
	Language        string         `json:"language"`
	Title           string         `json:"title"`
	SourceURL       string         `json:"source_url,omitempty"`
	CurrentRevision string         `json:"current_revision,omitempty"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}

// Chapter is one stable chapter identity inside a revision. The filename is
// canonical and subtitle-independent; the title is metadata only.
type Chapter struct {
	Number       int    `json:"number"`
	Filename     string `json:"filename"`
	SourceSHA256 string `json:"source_sha256"`
	Title        string `json:"title,omitempty"`
}

// Inventory is the self-describing revision manifest written to disk.
type Inventory struct {
	Version         int            `json:"version"`
	Source          SourceIdentity `json:"source"`
	Language        string         `json:"language"`
	Title           string         `json:"title"`
	Chapters        []Chapter      `json:"chapters"`
	InventorySHA256 string         `json:"inventory_sha256"`
}

// Provenance records where a revision came from. It is written next to the
// inventory and never mutated after publication.
type Provenance struct {
	Version         int      `json:"version"`
	RequestSHA256   string   `json:"request_sha256,omitempty"`
	Downloader      string   `json:"downloader,omitempty"`
	SourceURL       string   `json:"source_url,omitempty"`
	FetchedAt       string   `json:"fetched_at,omitempty"`
	ReleaseEventIDs []string `json:"release_event_ids,omitempty"`
	PublishedAt     string   `json:"published_at"`
	Publisher       string   `json:"publisher"`
}

// InputChapter is one chapter supplied for publication.
type InputChapter struct {
	Number int
	Title  string
	Text   []byte
}

// PublishRequest asks the store to publish an immutable source revision.
// ExpectedRevision optionally pins the compare-and-swap base: when set, the
// source's current revision must still equal it or the publication fails with
// ErrRevisionConflict. When nil the revision observed at the start of the
// call is used, so two concurrent different publications still yield exactly
// one winner.
type PublishRequest struct {
	Provider         string
	SourceID         string
	Language         string
	Title            string
	Chapters         []InputChapter
	Provenance       Provenance
	ExpectedRevision *string
	// PostCASGuard, when set, runs inside the publication transaction after
	// the revision compare-and-swap succeeds and before the commit. It
	// re-verifies remote inventory state observed outside the transaction so
	// a change committed after the caller's snapshot (for example a removal
	// superseded by a re-add) aborts the publication instead of being
	// published. A non-nil error rolls the transaction back.
	PostCASGuard func(tx *sql.Tx) error
}

// PublishResult reports the outcome of a revision publication.
type PublishResult struct {
	Status          string         `json:"status"`
	SourceID        string         `json:"source_id"`
	Source          SourceIdentity `json:"source"`
	RevisionID      string         `json:"revision_id"`
	InventorySHA256 string         `json:"inventory_sha256"`
	ChapterNumbers  []int          `json:"chapter_numbers"`
}

// ReconcileIssue is one filesystem/DB inconsistency.
type ReconcileIssue struct {
	Kind     string `json:"kind"`
	SourceID string `json:"source_id,omitempty"`
	Revision string `json:"revision,omitempty"`
	Detail   string `json:"detail"`
}

// ReconcileReport is the read-only result of a reconciliation pass.
type ReconcileReport struct {
	OK      bool             `json:"ok"`
	Checked int              `json:"checked"`
	Issues  []ReconcileIssue `json:"issues"`
}

// TranslationVersion is one independently addressable translation of a source
// revision for an edition and language.
type TranslationVersion struct {
	ID              string `json:"id"`
	EditionID       string `json:"edition_id"`
	Language        string `json:"language"`
	SourceID        string `json:"source_id"`
	SourceRevision  string `json:"source_revision"`
	TranslatorRunID string `json:"translator_run_id,omitempty"`
	// Origin distinguishes machine-generated translation runs from external
	// translations imported through the manual inbox (migration 0020).
	Origin      string `json:"origin"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	FinalizedAt string `json:"finalized_at,omitempty"`
}

// TranslationChapter is one chapter inside a translation version.
type TranslationChapter struct {
	Number       int    `json:"number"`
	SourceSHA256 string `json:"source_sha256"`
	BlobSHA256   string `json:"blob_sha256"`
	Status       string `json:"status"`
	UpdatedAt    string `json:"updated_at"`
}

// ValidSourceID reports whether a provider or source identity is a safe store
// identity. Callers resolving identities from producer events validate with
// it before lookup so a malformed identity settles as a terminal outcome
// instead of reaching the store as an unsafe path.
func ValidSourceID(id string) bool { return validSourceID(id) }

// InstantLayout is the fixed-width millisecond RFC3339 form used for every
// library acquisition instant and shared with internal/store, so instant
// strings compared across the two never mix second and millisecond
// precision (an update event within the same second must not compare older
// than a job created in that second).
const InstantLayout = "2006-01-02T15:04:05.000Z"

// FormatInstant renders t in the canonical fixed-width instant form.
func FormatInstant(t time.Time) string { return t.UTC().Format(InstantLayout) }

func nowUTC() string { return FormatInstant(time.Now()) }
