package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Reconcile compares the database with the filesystem in both directions and
// reports every inconsistency. It is read-only: it never adopts an untrusted
// directory or blob and never repairs state.
func (s *Store) Reconcile(ctx context.Context) (ReconcileReport, error) {
	report := ReconcileReport{OK: true}
	referenced, err := s.referencedBlobs(ctx)
	if err != nil {
		return report, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, provider, external_id, COALESCE(current_revision, '') FROM content_sources ORDER BY provider, external_id`)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	type sourceRow struct {
		id, provider, externalID, current string
	}
	var sources []sourceRow
	known := map[string]bool{}
	for rows.Next() {
		var r sourceRow
		if err := rows.Scan(&r.id, &r.provider, &r.externalID, &r.current); err != nil {
			return report, err
		}
		sources = append(sources, r)
		known[r.provider+"/"+r.externalID] = true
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
		} else if !validSHA(src.current) {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "corrupt_current", SourceID: src.id, Detail: fmt.Sprintf("invalid current revision %q", src.current)})
		} else {
			s.checkPointer(src, srcDir, &report)
		}
		knownRevisions := map[string]bool{}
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
			knownRevisions[rev] = true
		}
		revRows.Close()
		if err := revRows.Err(); err != nil {
			return report, err
		}
		for rev := range knownRevisions {
			if !validSHA(rev) {
				report.Issues = append(report.Issues, ReconcileIssue{Kind: "corrupt_revision", SourceID: src.id, Revision: rev, Detail: "invalid revision id in database"})
				continue
			}
			if err := s.checkRevisionDir(ctx, src.id, filepath.Join(srcDir, "revisions", rev), rev); err != nil {
				report.Issues = append(report.Issues, ReconcileIssue{Kind: "revision_invalid", SourceID: src.id, Revision: rev, Detail: err.Error()})
			}
		}
		entries, err := os.ReadDir(filepath.Join(srcDir, "revisions"))
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() && !knownRevisions[entry.Name()] {
					report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_revision", SourceID: src.id, Revision: entry.Name(), Detail: "revision directory has no database row"})
					for _, c := range s.chaptersInDir(filepath.Join(srcDir, "revisions", entry.Name())) {
						referenced[c] = true
					}
				}
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return report, err
		}
	}
	if err := s.scanSourceTree(&report, known, referenced); err != nil {
		return report, err
	}
	if err := s.scanBlobs(&report, referenced); err != nil {
		return report, err
	}
	report.OK = len(report.Issues) == 0
	return report, nil
}

func (s *Store) checkPointer(src struct{ id, provider, externalID, current string }, srcDir string, report *ReconcileReport) {
	pointer, err := os.ReadFile(filepath.Join(srcDir, "current"))
	switch {
	case errors.Is(err, os.ErrNotExist):
		report.Issues = append(report.Issues, ReconcileIssue{Kind: "missing_pointer", SourceID: src.id, Revision: src.current, Detail: "current pointer file is missing"})
	case err != nil:
		report.Issues = append(report.Issues, ReconcileIssue{Kind: "pointer_error", SourceID: src.id, Revision: src.current, Detail: err.Error()})
	case normalizeCurrent(pointer) != src.current:
		report.Issues = append(report.Issues, ReconcileIssue{Kind: "pointer_mismatch", SourceID: src.id, Revision: src.current, Detail: fmt.Sprintf("pointer %q differs from database", normalizeCurrent(pointer))})
	}
}

// scanSourceTree reports source directories that no database row owns.
func (s *Store) scanSourceTree(report *ReconcileReport, known map[string]bool, referenced map[string]bool) error {
	providers, err := os.ReadDir(s.layout.sources)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, provider := range providers {
		if !provider.IsDir() || !validSourceID(provider.Name()) {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_source", Detail: "unexpected entry under sources/: " + provider.Name()})
			continue
		}
		ids, err := os.ReadDir(filepath.Join(s.layout.sources, provider.Name()))
		if err != nil {
			return err
		}
		for _, id := range ids {
			if !id.IsDir() || !validSourceID(id.Name()) {
				report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_source", Detail: "unexpected entry under sources/" + provider.Name() + "/: " + id.Name()})
				continue
			}
			if known[provider.Name()+"/"+id.Name()] {
				continue
			}
			base := filepath.Join(s.layout.sources, provider.Name(), id.Name())
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_source", Detail: "source directory has no database row: " + provider.Name() + "/" + id.Name()})
			revisions, err := os.ReadDir(filepath.Join(base, "revisions"))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			for _, rev := range revisions {
				if rev.IsDir() {
					report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_revision", Revision: rev.Name(), Detail: "revision under unowned source: " + provider.Name() + "/" + id.Name()})
					for _, c := range s.chaptersInDir(filepath.Join(base, "revisions", rev.Name())) {
						referenced[c] = true
					}
				}
			}
		}
	}
	return nil
}

// scanBlobs reports blobs not referenced by any chapter row or orphan
// revision directory.
func (s *Store) scanBlobs(report *ReconcileReport, referenced map[string]bool) error {
	prefixes, err := os.ReadDir(s.layout.blobs)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, prefix := range prefixes {
		if !prefix.IsDir() {
			report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_blob", Detail: "unexpected entry under blobs/: " + prefix.Name()})
			continue
		}
		entries, err := os.ReadDir(filepath.Join(s.layout.blobs, prefix.Name()))
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !validSHA(name) || !strings.HasPrefix(name, prefix.Name()) {
				report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_blob", Detail: "invalid blob entry: " + prefix.Name() + "/" + name})
				continue
			}
			if !referenced[name] {
				report.Issues = append(report.Issues, ReconcileIssue{Kind: "orphan_blob", Detail: "blob is not referenced: " + name})
			}
		}
	}
	return nil
}

func (s *Store) referencedBlobs(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT source_sha256 FROM content_chapters UNION SELECT blob_sha256 FROM translation_chapters`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]bool{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		set[hash] = true
	}
	return set, rows.Err()
}

// chaptersInDir extracts chapter hashes from an inventory file if readable.
func (s *Store) chaptersInDir(dir string) []string {
	raw, err := os.ReadFile(filepath.Join(dir, "inventory.json"))
	if err != nil {
		return nil
	}
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return nil
	}
	hashes := make([]string, 0, len(inv.Chapters))
	for _, c := range inv.Chapters {
		hashes = append(hashes, c.SourceSHA256)
	}
	return hashes
}

// readVerifiedInventory reads and validates a revision manifest without
// touching chapter blobs. It is the cheap fail-closed gate for reads.
func (s *Store) readVerifiedInventory(dir, digest string) (Inventory, error) {
	var inv Inventory
	raw, err := s.secureReadFile(filepath.Join(dir, "inventory.json"))
	if err != nil {
		return inv, fmt.Errorf("read inventory: %w", err)
	}
	if err := json.Unmarshal(raw, &inv); err != nil {
		return inv, fmt.Errorf("parse inventory: %w", err)
	}
	computed, err := inventoryDigest(inv.Chapters)
	if err != nil {
		return inv, err
	}
	if inv.InventorySHA256 != digest || computed != digest {
		return inv, fmt.Errorf("inventory hash mismatch")
	}
	return inv, nil
}

func inventoryContains(inv Inventory, number int, hash string) bool {
	for _, c := range inv.Chapters {
		if c.Number == number {
			return c.SourceSHA256 == hash
		}
	}
	return false
}

func (s *Store) checkRevisionDir(ctx context.Context, sourceID, dir, digest string) error {
	inv, err := s.readVerifiedInventory(dir, digest)
	if err != nil {
		return err
	}
	dbRows, err := s.db.QueryContext(ctx, `SELECT number, source_sha256 FROM content_chapters WHERE source_id = ? AND revision_id = ?`, sourceID, digest)
	if err != nil {
		return err
	}
	stored := map[int]string{}
	for dbRows.Next() {
		var number int
		var hash string
		if err := dbRows.Scan(&number, &hash); err != nil {
			dbRows.Close()
			return err
		}
		stored[number] = hash
	}
	dbRows.Close()
	if err := dbRows.Err(); err != nil {
		return err
	}
	if len(stored) != len(inv.Chapters) {
		return fmt.Errorf("chapter set differs from database")
	}
	for _, c := range inv.Chapters {
		hash, ok := stored[c.Number]
		if !ok {
			return fmt.Errorf("chapter %d missing from database", c.Number)
		}
		if hash != c.SourceSHA256 {
			return fmt.Errorf("chapter %d hash differs from database", c.Number)
		}
		blob, err := s.layout.blobPath(c.SourceSHA256)
		if err != nil {
			return err
		}
		data, err := s.secureReadFile(blob)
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
