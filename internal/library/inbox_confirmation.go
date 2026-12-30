package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// BoundInboxPreview is a review of one existing source and one named entry.
// PreviewID is a consistency check. Session and write permission remain
// mandatory regardless of how the caller obtained a digest.
type BoundInboxPreview struct {
	InboxPreview
	Provider     string `json:"provider"`
	SourceID     string `json:"source_id"`
	EditionID    string `json:"edition_id"`
	BaseRevision string `json:"base_revision"`
	PreviewID    string `json:"preview_id"`
}

type inboxSnapshot struct {
	view     BoundInboxPreview
	source   Source
	chapters []InputChapter
	revision string
}

func (s *Store) PreviewBoundInbox(ctx context.Context, name, provider, id string) (BoundInboxPreview, error) {
	snapshot, err := s.boundInbox(ctx, name, provider, id, nil)
	return snapshot.view, err
}

func (s *Store) boundInbox(ctx context.Context, name, provider, id string, base *string) (inboxSnapshot, error) {
	src, err := s.Source(ctx, provider, id)
	if err != nil {
		return inboxSnapshot{}, err
	}
	work, err := s.inspectInbox(name)
	if err != nil {
		return inboxSnapshot{}, err
	}
	if len(work.Chapters) > maxInboxChapters {
		return inboxSnapshot{}, fmt.Errorf("%w: too many inbox chapters", ErrInvalidInput)
	}
	if work.Title == "" {
		work.Title = src.Title
	}
	if work.Language == "" {
		work.Language = src.Language
	}
	preview, err := s.inboxPreview(ctx, name, work)
	if err != nil {
		return inboxSnapshot{}, err
	}
	if len(preview.Title) > 4096 || len(preview.Creator) > 4096 || len(preview.Language) > 128 {
		return inboxSnapshot{}, fmt.Errorf("%w: inbox metadata exceeds the preview limit", ErrInvalidInput)
	}
	for _, d := range preview.Duplicates {
		if len(d.Title) > 4096 {
			return inboxSnapshot{}, fmt.Errorf("%w: duplicate metadata exceeds the preview limit", ErrInvalidInput)
		}
	}
	view := BoundInboxPreview{InboxPreview: preview, Provider: provider, SourceID: id, EditionID: src.EditionID, BaseRevision: src.CurrentRevision}
	// Recompute with the base the user saw, even for an exact retry that
	// already advanced this source to the inspected revision.
	if base != nil {
		view.BaseRevision = *base
	}
	entries := make([]Chapter, len(work.Chapters))
	for i, c := range work.Chapters {
		if len(c.Text) == 0 {
			return inboxSnapshot{}, fmt.Errorf("%w: empty inbox chapter", ErrInvalidInput)
		}
		entries[i] = Chapter{Number: c.Number, Filename: CanonicalFileName(c.Number), SourceSHA256: SHA256(c.Text)}
	}
	revision, err := inventoryDigest(entries)
	if err != nil {
		return inboxSnapshot{}, err
	}
	// Canonical filenames and ordered chapter hashes identify a directory.
	// Also include the raw container so equal extracted EPUB/PDF text cannot
	// authorize a different file. Bind the duplicate set and source row.
	raw, err := json.Marshal([]any{
		"inbox-preview-v1", view, src.SourceID, src.Language, src.Title,
		work.FileSHA256, revision,
	})
	if err != nil {
		return inboxSnapshot{}, err
	}
	view.PreviewID = SHA256(raw)
	return inboxSnapshot{view: view, source: src, chapters: work.Chapters, revision: revision}, nil
}

// ConfirmInboxImport never moves an operator's staged entry. A stale or
// malformed replacement must stay available for inspection. CLI imports
// keep their explicit quarantine path.
func (s *Store) ConfirmInboxImport(ctx context.Context, req InboxImportRequest) (InboxImportResult, error) {
	ctx = inboxContext(ctx)
	if err := req.Destination.check(ctx, s.db, req.EditionID); err != nil {
		return InboxImportResult{}, err
	}
	if !validSHA(req.PreviewID) || req.EditionID == "" || (req.BaseRevision != "" && !validSHA(req.BaseRevision)) {
		return InboxImportResult{}, fmt.Errorf("%w: preview this entry for the target edition before confirming", ErrInvalidInput)
	}
	snapshot, err := s.boundInbox(ctx, req.Name, req.Provider, req.SourceID, &req.BaseRevision)
	if err != nil {
		return InboxImportResult{}, err
	}
	v, src := snapshot.view, snapshot.source
	if v.EditionID != req.EditionID || v.PreviewID != req.PreviewID || v.Language != req.Language || v.Title != req.Title {
		return InboxImportResult{}, ErrRevisionConflict
	}
	if req.OverrideDuplicates != (len(v.Duplicates) > 0) {
		return InboxImportResult{}, fmt.Errorf("%w: review the current duplicate candidates before confirming", ErrSourceConflict)
	}
	result := InboxImportResult{Name: req.Name, Status: "validated", Chapters: len(snapshot.chapters)}
	if src.CurrentRevision != req.BaseRevision && src.CurrentRevision != snapshot.revision {
		return InboxImportResult{}, ErrRevisionConflict
	}
	if req.DryRun {
		return result, nil
	}
	if src.CurrentRevision == snapshot.revision {
		return s.confirmedInboxReplay(ctx, snapshot)
	}
	// A stale confirmation cannot roll the source back to a historical
	// revision, even if the user or a worker restored the original base.
	if _, found, err := s.revisionExists(ctx, src.SourceID, snapshot.revision); err != nil {
		return InboxImportResult{}, err
	} else if found {
		return s.confirmedInboxReplay(ctx, snapshot)
	}
	publisher := "manual-inbox-file"
	if v.Format == "chapters" {
		publisher = "manual-inbox"
	}
	pub, err := s.PublishRevision(ctx, PublishRequest{
		Provider: v.Provider, SourceID: v.SourceID, Language: v.Language, Title: v.Title,
		Chapters: snapshot.chapters, ExpectedRevision: &req.BaseRevision,
		Provenance: Provenance{Version: 1, Publisher: publisher, RequestSHA256: v.PreviewID, PublishedAt: nowUTC()},
		PostCASGuard: func(tx *sql.Tx) error {
			if err := req.Destination.check(ctx, tx, req.EditionID); err != nil {
				return err
			}
			return snapshot.checkTarget(ctx, tx)
		},
	})
	if errors.Is(err, ErrRevisionConflict) {
		if err := req.Destination.check(ctx, s.db, req.EditionID); err != nil {
			return InboxImportResult{}, err
		}
		return s.confirmedInboxReplay(ctx, snapshot)
	}
	if err != nil {
		return InboxImportResult{}, err
	}
	result.Status = "imported"
	result.RevisionID = pub.RevisionID
	return result, nil
}

// Recheck the actual binding and library candidates inside the same commit
// as the source pointer. Staged inputs can change independently of SQLite.
// Publication always uses the exact byte slices checked above.
func (b inboxSnapshot) checkTarget(ctx context.Context, tx *sql.Tx) error {
	return b.checkSource(ctx, tx, b.revision)
}

func (b inboxSnapshot) checkSource(ctx context.Context, tx *sql.Tx, current string) error {
	var ok int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM content_sources
 WHERE id=? AND provider=? AND external_id=? AND edition_id=? AND language=? AND title=? AND current_revision=?`,
		b.source.SourceID, b.view.Provider, b.view.SourceID, b.view.EditionID, b.source.Language, b.source.Title, current).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrRevisionConflict
	}
	if err != nil {
		return err
	}
	if key := domain.SearchKey(b.view.Title); b.view.Format != "chapters" && key != "" {
		actual, err := libraryDuplicates(ctx, tx, key)
		if err != nil {
			return err
		}
		expected := b.view.Duplicates
		end := 0
		for end < len(expected) && expected[end].Where == "library" {
			end++
		}
		if !slices.Equal(actual, expected[:end]) {
			return ErrRevisionConflict
		}
	}
	return nil
}

func (s *Store) confirmedInboxReplay(ctx context.Context, b inboxSnapshot) (InboxImportResult, error) {
	src, err := s.Source(ctx, b.view.Provider, b.view.SourceID)
	if err != nil {
		return InboxImportResult{}, err
	}
	if src.CurrentRevision != b.revision || src.SourceID != b.source.SourceID || src.EditionID != b.view.EditionID || src.Language != b.source.Language || src.Title != b.source.Title {
		return InboxImportResult{}, ErrRevisionConflict
	}
	dir, err := s.layout.sourceDir(src.Identity.Provider, src.Identity.ID)
	if err != nil {
		return InboxImportResult{}, err
	}
	if err = s.checkRevisionDir(ctx, src.SourceID, filepath.Join(dir, "revisions", b.revision), b.revision); err != nil {
		return InboxImportResult{}, ErrNotReady
	}
	return InboxImportResult{Name: b.view.Name, Status: "already_present", Chapters: len(b.chapters), RevisionID: b.revision}, nil
}

// BookDestination binds a reviewed import to one active catalog pair.
// These revisions are server observations, never accepted from the tool.
type BookDestination struct {
	WorkID          string
	EditionID       string
	WorkRevision    int64
	EditionRevision int64
}

type bookReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readDestination(ctx context.Context, q bookReader, work, edition string) (BookDestination, error) {
	d := BookDestination{WorkID: work, EditionID: edition}
	err := q.QueryRowContext(ctx, `SELECT w.revision,e.revision FROM works w JOIN editions e ON e.work_id=w.id
 WHERE w.id=? AND e.id=? AND w.archived_at IS NULL AND e.archived_at IS NULL AND e.kind IN ('book','web_novel','light_novel')`, work, edition).Scan(&d.WorkRevision, &d.EditionRevision)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrRevisionConflict
	}
	return d, err
}
func (s *Store) BookDestination(ctx context.Context, work, edition string) (BookDestination, error) {
	return readDestination(ctx, s.db, work, edition)
}
func (d *BookDestination) check(ctx context.Context, q bookReader, edition string) error {
	if d == nil {
		return nil
	}
	actual, err := readDestination(ctx, q, d.WorkID, edition)
	if err != nil {
		return err
	}
	if actual != *d {
		return ErrRevisionConflict
	}
	return nil
}
