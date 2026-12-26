package backup

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// Validate the staged pair, never initialize or repair the operator's root.
// Counts are descriptive. IDs, provenance, chapter references and user edits
// stay in the exact database identified by the enclosing manifest's DB hash.
func checkReferences(ctx context.Context, snap, root string, m *ContentManifest) error {
	db, err := sql.Open("sqlite", roDSN(snap))
	if err != nil {
		return err
	}
	defer db.Close()
	for _, table := range []string{"content_sources", "content_revisions", "content_chapters", "translation_versions", "translation_chapters"} {
		var count int64
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			return err
		}
		m.Rows[table] = count
	}
	var invalid int
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)
		OR EXISTS(SELECT 1 FROM content_sources AS s WHERE
		(s.current_revision IS NOT NULL OR EXISTS(SELECT 1 FROM content_revisions WHERE source_id=s.id))
		AND NOT EXISTS(SELECT 1 FROM content_revisions WHERE source_id=s.id AND revision_id=s.current_revision))`).Scan(&invalid); err != nil {
		return err
	}
	if invalid != 0 {
		return fmt.Errorf("backup: broken snapshot references")
	}
	lib, err := library.New(db, root)
	if err != nil {
		return err
	}
	report, err := lib.Reconcile(ctx)
	if err != nil {
		return err
	}
	for _, issue := range report.Issues {
		// A new binding may have no publications. Replacing draft text
		// also retains its old blob. Neither permits dropping those bytes.
		if issue.Kind != "missing_current" && issue.Kind != "orphan_blob" {
			return fmt.Errorf("backup: library reconcile: %s: %s", issue.Kind, issue.Detail)
		}
	}
	files := make(map[string]string, len(m.Files))
	for _, f := range m.Files {
		// Reconcile permits unreferenced blobs left by edits. They still
		// have to match their content address in both capture and restore.
		if strings.HasPrefix(f.Name, "blobs/") && (len(f.SHA256) != 64 || f.Name != filepath.Join("blobs", f.SHA256[:2], f.SHA256)) {
			return fmt.Errorf("backup: invalid content address %q", f.Name)
		}
		files[f.Name] = f.SHA256
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := checkRevisions(ctx, db, dir); err != nil {
		return err
	}
	return checkTranslations(ctx, db, dir, files)
}

func checkRevisions(ctx context.Context, db *sql.DB, dir *os.Root) error {
	rows, err := db.QueryContext(ctx, `SELECT s.provider,s.external_id,s.edition_id,r.revision_id,r.inventory_sha256,r.inventory_json,r.provenance_json,r.chapter_count
		FROM content_revisions r JOIN content_sources s ON r.source_id=s.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var provider, id, edition, revision, digest, inventory, provenance string
		var count int
		if err := rows.Scan(&provider, &id, &edition, &revision, &digest, &inventory, &provenance, &count); err != nil {
			return err
		}
		base := filepath.Join("sources", provider, id)
		var source struct {
			Source  library.SourceIdentity `json:"source"`
			Edition string                 `json:"edition_id"`
		}
		raw, err := dir.ReadFile(filepath.Join(base, "source.json"))
		if err != nil {
			return err
		}
		if json.Unmarshal(raw, &source) != nil || source.Source.Provider != provider || source.Source.ID != id || source.Edition != edition {
			return fmt.Errorf("backup: inconsistent source manifest %q", base)
		}
		var inv library.Inventory
		if json.Unmarshal([]byte(inventory), &inv) != nil || inv.Source != source.Source || inv.InventorySHA256 != digest || digest != revision || len(inv.Chapters) != count {
			return fmt.Errorf("backup: inconsistent revision %q", revision)
		}
		for name, want := range map[string]string{"inventory.json": inventory, "provenance.json": provenance} {
			path := filepath.Join(base, "revisions", revision, name)
			raw, err := dir.ReadFile(path)
			if err != nil {
				return err
			}
			var compact bytes.Buffer
			if json.Compact(&compact, raw) != nil || compact.String() != want {
				return fmt.Errorf("backup: inconsistent revision file %q", path)
			}
		}
	}
	return rows.Err()
}

func checkTranslations(ctx context.Context, db *sql.DB, root *os.Root, files map[string]string) error {
	rows, err := db.QueryContext(ctx, `SELECT id,edition_id,source_id,source_revision,language,status,COALESCE(translator_run_id,'')
		FROM translation_versions`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v library.TranslationVersion
		if err := rows.Scan(&v.ID, &v.EditionID, &v.SourceID, &v.SourceRevision, &v.Language, &v.Status, &v.TranslatorRunID); err != nil {
			return err
		}
		raw, err := root.ReadFile(filepath.Join("translations", v.EditionID, v.ID, "translation.json"))
		if err != nil {
			return err
		}
		var disk library.TranslationVersion
		if json.Unmarshal(raw, &disk) != nil || disk.ID != v.ID || disk.EditionID != v.EditionID || disk.SourceID != v.SourceID ||
			disk.SourceRevision != v.SourceRevision || disk.Language != v.Language || disk.Status != v.Status || disk.TranslatorRunID != v.TranslatorRunID {
			return fmt.Errorf("backup: inconsistent translation manifest %q", v.ID)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	// External translations may explicitly have no chapter alignment.
	chapters, err := db.QueryContext(ctx, `SELECT t.blob_sha256,t.source_sha256,COALESCE(c.source_sha256,''),v.origin
		FROM translation_chapters t JOIN translation_versions v ON v.id=t.version_id
		LEFT JOIN content_chapters c ON c.source_id=v.source_id AND c.revision_id=v.source_revision AND c.number=t.number`)
	if err != nil {
		return err
	}
	defer chapters.Close()
	for chapters.Next() {
		var blob, source, original, origin string
		if err := chapters.Scan(&blob, &source, &original, &origin); err != nil {
			return err
		}
		if len(blob) != 64 || files[filepath.Join("blobs", blob[:2], blob)] != blob {
			return fmt.Errorf("backup: missing or corrupt translation blob %q", blob)
		}
		if !(origin == "imported" && source == "") && (source == "" || source != original) {
			return fmt.Errorf("backup: inconsistent translation chapter binding")
		}
	}
	return chapters.Err()
}
