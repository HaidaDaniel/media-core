package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Reconcile compares the database's intended current revisions with the
// filesystem and reports every inconsistency. It is read-only in this
// milestone: it never adopts an untrusted directory and never repairs state.
func (s *Store) Reconcile(ctx context.Context) (ReconcileReport, error) {
	report := ReconcileReport{OK: true}
	rows, err := s.db.QueryContext(ctx, `SELECT id, provider, external_id, COALESCE(current_revision, '') FROM content_sources ORDER BY provider, external_id`)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	type sourceRow struct {
		id, provider, externalID, current string
	}
	var sources []sourceRow
	for rows.Next() {
		var r sourceRow
		if err := rows.Scan(&r.id, &r.provider, &r.externalID, &r.current); err != nil {
			return report, err
		}
		sources = append(sources, r)
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	for _, src := range sources {
		report.Checked++
		srcDir, err := s.layout.sourceDir(src.provider, src.externalID)
		if err != nil {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "unsafe_identity", SourceID: src.id, Detail: err.Error()})
			continue
		}
		if src.current == "" {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "missing_current", SourceID: src.id, Detail: "source has no current revision"})
			continue
		}
		pointer, err := os.ReadFile(filepath.Join(srcDir, "current"))
		switch {
		case errors.Is(err, os.ErrNotExist):
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "missing_pointer", SourceID: src.id, Revision: src.current, Detail: "current pointer file is missing"})
		case err != nil:
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "pointer_error", SourceID: src.id, Revision: src.current, Detail: err.Error()})
		case normalizeCurrent(pointer) != src.current:
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "pointer_mismatch", SourceID: src.id, Revision: src.current, Detail: fmt.Sprintf("pointer %q differs from database", normalizeCurrent(pointer))})
		}
		var dbRevision string
		err = s.db.QueryRowContext(ctx, `SELECT revision_id FROM content_revisions WHERE source_id = ? AND revision_id = ?`, src.id, src.current).Scan(&dbRevision)
		if errors.Is(err, sql.ErrNoRows) {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "missing_revision_row", SourceID: src.id, Revision: src.current, Detail: "database has no row for the current revision"})
			continue
		}
		if err != nil {
			return report, err
		}
		revisionDir := filepath.Join(srcDir, "revisions", src.current)
		if err := s.checkRevisionDir(ctx, src.id, revisionDir, src.current); err != nil {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "revision_invalid", SourceID: src.id, Revision: src.current, Detail: err.Error()})
		}
		known := map[string]bool{}
		revRows, err := s.db.QueryContext(ctx, `SELECT revision_id FROM content_revisions WHERE source_id = ?`, src.id)
		if err != nil {
			return report, err
		}
		for revRows.Next() {
			var rev string
			if err := revRows.Scan(&rev); err != nil {
				revRows.Close()
				return report, err
			}
			known[rev] = true
		}
		revRows.Close()
		entries, err := os.ReadDir(filepath.Join(srcDir, "revisions"))
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() && !known[entry.Name()] {
					report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_revision", SourceID: src.id, Revision: entry.Name(), Detail: "revision directory has no database row"})
				}
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return report, err
		}
	}
	report.OK = len(report.Issues) == 0
	return report, nil
}

func (s *Store) checkRevisionDir(ctx context.Context, sourceID, dir, digest string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "inventory.json"))
	if err != nil {
		return fmt.Errorf("read inventory: %w", err)
	}
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return fmt.Errorf("parse inventory: %w", err)
	}
	computed, err := inventoryDigest(inv.Chapters)
	if err != nil {
		return err
	}
	if inv.InventorySHA256 != digest || computed != digest {
		return fmt.Errorf("inventory hash mismatch")
	}
	for _, c := range inv.Chapters {
		var stored string
		err := s.db.QueryRowContext(ctx, `SELECT source_sha256 FROM content_chapters WHERE source_id = ? AND revision_id = ? AND number = ?`, sourceID, digest, c.Number).Scan(&stored)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("chapter %d missing from database", c.Number)
		}
		if err != nil {
			return err
		}
		if stored != c.SourceSHA256 {
			return fmt.Errorf("chapter %d hash differs from database", c.Number)
		}
		blob, err := s.layout.blobPath(c.SourceSHA256)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(blob)
		if err != nil {
			return fmt.Errorf("chapter %d blob missing: %w", c.Number, err)
		}
		if SHA256(data) != c.SourceSHA256 {
			return fmt.Errorf("chapter %d blob corrupt", c.Number)
		}
	}
	return nil
}

func normalizeCurrent(raw []byte) string {
	value := string(raw)
	for len(value) > 0 && (value[len(value)-1] == '\n' || value[len(value)-1] == '\r') {
		value = value[:len(value)-1]
	}
	return value
}
