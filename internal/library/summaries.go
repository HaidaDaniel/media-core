package library

import (
	"context"
	"fmt"
	"path/filepath"
)

// RevisionSummary is a revision's identity and size without chapter bodies.
type RevisionSummary struct {
	RevisionID      string `json:"revision_id"`
	InventorySHA256 string `json:"inventory_sha256"`
	ChapterCount    int    `json:"chapter_count"`
	PublishedAt     string `json:"published_at"`
}

// SourcesForEdition lists the sources explicitly bound to an edition.
func (s *Store) SourcesForEdition(ctx context.Context, editionID string) ([]Source, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM content_sources WHERE edition_id = ? ORDER BY created_at, id`, editionID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]Source, 0, len(ids))
	for _, id := range ids {
		src, err := s.sourceByID(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, src)
	}
	return out, nil
}

// ListSourceRevisions lists a source's immutable revisions newest first.
func (s *Store) ListSourceRevisions(ctx context.Context, provider, externalID string) ([]RevisionSummary, error) {
	src, err := s.Source(ctx, provider, externalID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT revision_id, inventory_sha256, chapter_count, published_at
		FROM content_revisions WHERE source_id = ? ORDER BY published_at DESC, revision_id`, src.SourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RevisionSummary{}
	for rows.Next() {
		var r RevisionSummary
		if err := rows.Scan(&r.RevisionID, &r.InventorySHA256, &r.ChapterCount, &r.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetInventory returns a verified revision manifest, defaulting to the current
// revision when revision is empty.
func (s *Store) GetInventory(ctx context.Context, provider, externalID, revision string) (Inventory, error) {
	src, err := s.Source(ctx, provider, externalID)
	if err != nil {
		return Inventory{}, err
	}
	if revision == "" {
		revision = src.CurrentRevision
	}
	if revision == "" {
		return Inventory{}, ErrRevisionNotFound
	}
	if !validSHA(revision) {
		return Inventory{}, fmt.Errorf("%w: invalid revision id %q", ErrUnsafePath, revision)
	}
	srcDir, err := s.layout.sourceDir(provider, externalID)
	if err != nil {
		return Inventory{}, err
	}
	inv, err := s.readVerifiedInventory(filepath.Join(srcDir, "revisions", revision), revision)
	if err != nil {
		return Inventory{}, fmt.Errorf("library: source needs reconcile: %w", err)
	}
	return inv, nil
}
