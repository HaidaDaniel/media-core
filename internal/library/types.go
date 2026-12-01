// Package library owns the canonical content inventory: source identity,
// immutable content-addressed source revisions, chapter bytes in a local blob
// store, and multi-version translations. It never stores chapter text in
// SQLite and never executes external commands.
package library

import "time"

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
	Status          string `json:"status"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	FinalizedAt     string `json:"finalized_at,omitempty"`
}

// TranslationChapter is one chapter inside a translation version.
type TranslationChapter struct {
	Number       int    `json:"number"`
	SourceSHA256 string `json:"source_sha256"`
	BlobSHA256   string `json:"blob_sha256"`
	Status       string `json:"status"`
	UpdatedAt    string `json:"updated_at"`
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }
