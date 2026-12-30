package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// ErrSourceNotFound is returned when a source identity is not bound.
var ErrSourceNotFound = errors.New("library: source not found")

// ErrRevisionNotFound is returned when a revision or chapter does not exist.
var ErrRevisionNotFound = errors.New("library: revision not found")

// Store is the canonical content store. Callers must hold an open store
// database; the store never migrates or opens files across a network share.
type Store struct {
	db     *sql.DB
	layout rootLayout
}

// New validates the library root, creates its fixed layout, and returns a
// store backed by db.
func New(db *sql.DB, root string) (*Store, error) {
	return (*Mount)(nil).NewStore(db, root)
}

// Root returns the resolved library root.
func (s *Store) Root() string {
	if m := s.layout.mount; m != nil {
		return m.root
	}
	return s.layout.root
}

// BindSource explicitly binds a provider identity to an edition.
func (s *Store) BindSource(ctx context.Context, provider, externalID, editionID, language, title string) (Source, error) {
	return s.bindSource(ctx, provider, externalID, editionID, language, title, nil)
}

// BindBookSource additionally checks the chosen work and edition in the
// transaction that records the binding.
func (s *Store) BindBookSource(ctx context.Context, d BookDestination, provider, externalID, language, title string) (Source, error) {
	return s.bindSource(ctx, provider, externalID, d.EditionID, language, title, &d)
}

func (s *Store) bindSource(ctx context.Context, provider, externalID, editionID, language, title string, target *BookDestination) (Source, error) {
	if err := s.CheckStorage(); err != nil {
		return Source{}, err
	}
	if !validSourceID(provider) || !validSourceID(externalID) {
		return Source{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, externalID)
	}
	if editionID == "" || language == "" || title == "" {
		return Source{}, fmt.Errorf("%w: edition, language and title are required", ErrInvalidInput)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Source{}, err
	}
	defer tx.Rollback()
	if err := target.check(ctx, tx, editionID); err != nil {
		return Source{}, err
	}
	stage := "bound"
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM editions WHERE id = ?`, editionID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Source{}, fmt.Errorf("%w: edition %q does not exist", ErrEditionNotFound, editionID)
		}
		return Source{}, err
	}
	now := nowUTC()
	var id string
	err = tx.QueryRowContext(ctx, `SELECT id FROM content_sources WHERE provider = ? AND external_id = ?`, provider, externalID).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		id, err = domain.NewUUID()
		if err != nil {
			return Source{}, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO content_sources
			(id, provider, external_id, edition_id, language, title, current_revision, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, NULL, ?, ?)`, id, provider, externalID, editionID, language, title, now, now)
		if err != nil {
			return Source{}, err
		}
	case err != nil:
		return Source{}, err
	default:
		var currentEdition, currentLang, currentTitle string
		if err := tx.QueryRowContext(ctx, "SELECT edition_id,language,title FROM content_sources WHERE id=?", id).Scan(&currentEdition, &currentLang, &currentTitle); err != nil {
			return Source{}, err
		}
		if currentEdition != editionID {
			return Source{}, fmt.Errorf("%w: source %s/%s is already bound to edition %s", ErrSourceConflict, provider, externalID, currentEdition)
		}
		if currentLang == language && currentTitle == title {
			tx.Rollback()
			return s.sourceByID(ctx, id)
		}
		stage = "metadata"
		if _, err := tx.ExecContext(ctx, `UPDATE content_sources SET language = ?, title = ?, updated_at = ? WHERE id = ?`, language, title, now, id); err != nil {
			return Source{}, err
		}
	}
	if err := logSource(ctx, tx, id, stage); err != nil {
		return Source{}, err
	}
	if err := tx.Commit(); err != nil {
		return Source{}, err
	}
	return s.sourceByID(ctx, id)
}

func (s *Store) sourceByID(ctx context.Context, id string) (Source, error) {
	var src Source
	var current sql.NullString
	var sourceURL sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id, provider, external_id, edition_id, language, title, current_revision, created_at, updated_at, COALESCE(source_url, '')
		FROM content_sources WHERE id = ?`, id).Scan(
		&src.SourceID, &src.Identity.Provider, &src.Identity.ID, &src.EditionID, &src.Language, &src.Title, &current, &src.CreatedAt, &src.UpdatedAt, &sourceURL)
	if errors.Is(err, sql.ErrNoRows) {
		return Source{}, ErrSourceNotFound
	}
	if err != nil {
		return Source{}, err
	}
	if current.Valid {
		src.CurrentRevision = current.String
	}
	src.SourceURL = sourceURL.String
	return src, nil
}

// Source looks up a bound source by identity. An unsafe identity is rejected
// before any filesystem or database access.
func (s *Store) Source(ctx context.Context, provider, externalID string) (Source, error) {
	if !validSourceID(provider) || !validSourceID(externalID) {
		return Source{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, provider, externalID)
	}
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM content_sources WHERE provider = ? AND external_id = ?`, provider, externalID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Source{}, ErrSourceNotFound
	}
	if err != nil {
		return Source{}, err
	}
	return s.sourceByID(ctx, id)
}

// PublishRevision validates, stages and atomically publishes an immutable
// source revision. Unchanged chapter bytes are reused from the blob store.
func (s *Store) PublishRevision(ctx context.Context, req PublishRequest) (PublishResult, error) {
	if err := s.CheckStorage(); err != nil {
		return PublishResult{}, err
	}
	if !validSourceID(req.Provider) || !validSourceID(req.SourceID) {
		return PublishResult{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, req.Provider, req.SourceID)
	}
	if req.Language == "" || req.Title == "" {
		return PublishResult{}, fmt.Errorf("%w: language and title are required", ErrInvalidInput)
	}
	if len(req.Chapters) == 0 {
		return PublishResult{}, fmt.Errorf("%w: at least one chapter is required", ErrInvalidInput)
	}
	chapters := make([]Chapter, len(req.Chapters))
	byNumber := make(map[int][]byte, len(req.Chapters))
	for i, in := range req.Chapters {
		if in.Number < 1 {
			return PublishResult{}, fmt.Errorf("%w: chapter numbers must be positive", ErrInvalidInput)
		}
		if _, dup := byNumber[in.Number]; dup {
			return PublishResult{}, fmt.Errorf("%w: duplicate chapter number %d", ErrInvalidInput, in.Number)
		}
		if len(in.Text) == 0 {
			return PublishResult{}, fmt.Errorf("%w: chapter %d is empty", ErrInvalidInput, in.Number)
		}
		byNumber[in.Number] = in.Text
		chapters[i] = Chapter{Number: in.Number, Filename: CanonicalFileName(in.Number), SourceSHA256: SHA256(in.Text), Title: in.Title}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapters[i].Number < chapters[j].Number })
	digest, err := inventoryDigest(chapters)
	if err != nil {
		return PublishResult{}, err
	}
	src, err := s.Source(ctx, req.Provider, req.SourceID)
	if err != nil {
		if errors.Is(err, ErrSourceNotFound) {
			return PublishResult{}, fmt.Errorf("library: bind source %s/%s before publishing", req.Provider, req.SourceID)
		}
		return PublishResult{}, err
	}
	result := PublishResult{
		Status:          "published",
		SourceID:        src.SourceID,
		Source:          src.Identity,
		RevisionID:      digest,
		InventorySHA256: digest,
		ChapterNumbers:  chapterNumbers(chapters),
	}
	if existing, found, err := s.revisionExists(ctx, src.SourceID, digest); err != nil {
		return PublishResult{}, err
	} else if found {
		if existing != digest {
			return PublishResult{}, fmt.Errorf("library: revision hash mismatch")
		}
		if req.PostCASGuard == nil {
			result.Status = "already_present"
			return result, nil
		}
		// Even identical bytes must check the lease and commit the run
		// receipt with the pointer. Historical revisions stay immutable.
		result.Status = "already_present"
	}
	expected := src.CurrentRevision
	if req.ExpectedRevision != nil {
		expected = *req.ExpectedRevision
	}
	if expected != src.CurrentRevision {
		return PublishResult{}, fmt.Errorf("%w: source %s/%s is at revision %q, not %q", ErrRevisionConflict, req.Provider, req.SourceID, src.CurrentRevision, expected)
	}

	srcDir, err := s.layout.ensureSourceDir(req.Provider, req.SourceID)
	if err != nil {
		return PublishResult{}, err
	}
	revisionsDir := filepath.Join(srcDir, "revisions")
	revisionDir := filepath.Join(revisionsDir, digest)
	requestedInventory := Inventory{Version: 1, Source: SourceIdentity{Provider: req.Provider, ID: req.SourceID}, Language: req.Language, Title: req.Title, Chapters: chapters, InventorySHA256: digest}
	requestedProvenance := req.Provenance
	if requestedProvenance.Version == 0 {
		requestedProvenance.Version = 1
	}
	if requestedProvenance.PublishedAt == "" {
		requestedProvenance.PublishedAt = nowUTC()
	}
	if requestedProvenance.Publisher == "" {
		requestedProvenance.Publisher = "media-core"
	}
	if result.Status == "already_present" {
		// A digest alone says nothing about the continued readability of
		// the historical revision. Check it before switching the pointer.
		if err := s.checkRevisionDir(ctx, src.SourceID, revisionDir, digest); err != nil {
			return PublishResult{}, fmt.Errorf("library: stored revision needs reconcile: %w", err)
		}
	}
	createdRevision := false
	if _, statErr := os.Stat(revisionDir); statErr == nil {
		if err := s.validateRevisionDir(revisionDir, digest, chapters); err != nil {
			return PublishResult{}, err
		}
	} else if !os.IsNotExist(statErr) {
		return PublishResult{}, statErr
	} else {
		stage, err := s.NewAcquisitionStagingDir("rev-")
		if err != nil {
			return PublishResult{}, fmt.Errorf("library: create staging: %w", err)
		}
		defer os.RemoveAll(stage)
		for _, c := range chapters {
			if err := s.putBlob(byNumber[c.Number]); err != nil {
				return PublishResult{}, err
			}
		}
		if err := s.writeJSON(filepath.Join(stage, "inventory.json"), requestedInventory); err != nil {
			return PublishResult{}, err
		}
		if err := s.writeJSON(filepath.Join(stage, "provenance.json"), requestedProvenance); err != nil {
			return PublishResult{}, err
		}
		if err := s.layout.secureMkdirAll(revisionsDir); err != nil {
			return PublishResult{}, err
		}
		if err := s.CheckStorage(); err != nil {
			return PublishResult{}, err
		}
		if err := os.Rename(stage, revisionDir); err != nil {
			if !os.IsExist(err) && !isRenameConflict(err) {
				return PublishResult{}, fmt.Errorf("library: publish revision: %w", err)
			}
			if err := s.validateRevisionDir(revisionDir, digest, chapters); err != nil {
				return PublishResult{}, err
			}
		} else {
			createdRevision = true
		}
	}
	if err := syncDir(revisionsDir); err != nil {
		return PublishResult{}, err
	}
	inv, prov, err := s.readRevisionManifests(revisionDir)
	if err != nil {
		return PublishResult{}, err
	}
	reusedStaging := ""
	if req.PostCASGuard != nil {
		if inv.Version != 1 || inv.Source != src.Identity {
			return PublishResult{}, fmt.Errorf("library: revision identity mismatch")
		}
		if !createdRevision && result.Status != "already_present" {
			// A prior failed transaction may have left the finalized
			// directory without a database record. Check every referenced
			// blob and defer adoption until the writer wins the CAS.
			for _, c := range chapters {
				path, err := s.layout.blobPath(c.SourceSHA256)
				if err != nil {
					return PublishResult{}, err
				}
				data, err := s.secureReadFile(path)
				if err != nil || SHA256(data) != c.SourceSHA256 {
					return PublishResult{}, fmt.Errorf("library: unverified staged blob for chapter %d", c.Number)
				}
			}
			inv, prov = requestedInventory, requestedProvenance
			reusedStaging = revisionDir
		}
	}
	if err := s.writeSourceManifest(srcDir, src, req); err != nil {
		return PublishResult{}, err
	}
	// The database is authoritative and is committed before the filesystem
	// `current` pointer is replaced. A crash or DB failure between the two
	// leaves the previous pointer untouched; reconcile then reports the
	// mismatch instead of serving a revision the database never accepted.
	alreadyPresent, err := s.recordRevision(ctx, src.SourceID, digest, expected, inv, prov, chapters, req.PostCASGuard, reusedStaging)
	if err != nil {
		if createdRevision && req.PostCASGuard == nil && errors.Is(err, ErrRevisionConflict) {
			_ = os.RemoveAll(revisionDir)
		}
		return PublishResult{}, err
	}
	if alreadyPresent {
		result.Status = "already_present"
		return result, nil
	}
	if err := s.writeCurrent(srcDir, digest); err != nil {
		return PublishResult{}, err
	}
	return result, nil
}

// RollbackRevision repoints a source's current revision to an existing older
// revision. History and bytes are retained; only the authoritative pointer
// and the filesystem pointer move.
func (s *Store) RollbackRevision(ctx context.Context, provider, externalID, revision string) (PublishResult, error) {
	if !validSHA(revision) {
		return PublishResult{}, fmt.Errorf("%w: invalid revision id %q", ErrUnsafePath, revision)
	}
	src, err := s.Source(ctx, provider, externalID)
	if err != nil {
		return PublishResult{}, err
	}
	if _, found, err := s.revisionExists(ctx, src.SourceID, revision); err != nil {
		return PublishResult{}, err
	} else if !found {
		return PublishResult{}, ErrRevisionNotFound
	}
	srcDir, err := s.layout.ensureSourceDir(provider, externalID)
	if err != nil {
		return PublishResult{}, err
	}
	if err := s.checkRevisionDir(ctx, src.SourceID, filepath.Join(srcDir, "revisions", revision), revision); err != nil {
		return PublishResult{}, fmt.Errorf("library: revision is not readable: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PublishResult{}, err
	}
	defer tx.Rollback()
	var previous string
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(current_revision,'') FROM content_sources WHERE id=?", src.SourceID).Scan(&previous); err != nil {
		return PublishResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE content_sources SET current_revision = ?, updated_at = ? WHERE id = ?`, revision, nowUTC(), src.SourceID); err != nil {
		return PublishResult{}, err
	}
	if err := logRevision(ctx, tx, src.SourceID, previous, revision, "rollback"); err != nil {
		return PublishResult{}, err
	}
	if err := s.commitOnStorage(tx); err != nil {
		return PublishResult{}, err
	}
	if err := s.writeCurrent(srcDir, revision); err != nil {
		return PublishResult{}, err
	}
	return PublishResult{Status: "rolled_back", SourceID: src.SourceID, Source: src.Identity, RevisionID: revision, InventorySHA256: revision}, nil
}

func (s *Store) readRevisionManifests(dir string) (Inventory, Provenance, error) {
	var inv Inventory
	rawInv, err := s.secureReadFile(filepath.Join(dir, "inventory.json"))
	if err != nil {
		return inv, Provenance{}, err
	}
	if err := json.Unmarshal(rawInv, &inv); err != nil {
		return inv, Provenance{}, err
	}
	var prov Provenance
	rawProv, err := s.secureReadFile(filepath.Join(dir, "provenance.json"))
	if err != nil {
		return inv, prov, err
	}
	if err := json.Unmarshal(rawProv, &prov); err != nil {
		return inv, prov, err
	}
	return inv, prov, nil
}

func (s *Store) revisionExists(ctx context.Context, sourceID, revision string) (string, bool, error) {
	var stored string
	err := s.db.QueryRowContext(ctx, `SELECT inventory_sha256 FROM content_revisions WHERE source_id = ? AND revision_id = ?`, sourceID, revision).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return stored, true, nil
}

func (s *Store) recordRevision(ctx context.Context, sourceID, revision, expected string, inv Inventory, prov Provenance, chapters []Chapter, postCASGuard func(tx *sql.Tx) error, reusedStaging string) (bool, error) {
	invJSON, err := json.Marshal(inv)
	if err != nil {
		return false, err
	}
	provJSON, err := json.Marshal(prov)
	if err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	now := nowUTC()
	inserted, err := tx.ExecContext(ctx, `INSERT INTO content_revisions
		(source_id, revision_id, inventory_sha256, chapter_count, inventory_json, provenance_json, published_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (source_id, revision_id) DO NOTHING`,
		sourceID, revision, inv.InventorySHA256, len(chapters), string(invJSON), string(provJSON), now)
	if err != nil {
		return false, err
	}
	for _, c := range chapters {
		if _, err := tx.ExecContext(ctx, `INSERT INTO content_chapters
			(source_id, revision_id, number, filename, source_sha256, title)
			VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (source_id, revision_id, number) DO NOTHING`,
			sourceID, revision, c.Number, c.Filename, c.SourceSHA256, c.Title); err != nil {
			return false, err
		}
	}
	res, err := tx.ExecContext(ctx, `UPDATE content_sources SET current_revision = ?, updated_at = ?
		WHERE id = ? AND COALESCE(current_revision, '') = ?`, revision, now, sourceID, expected)
	if err != nil {
		return false, err
	}
	if affected, err := res.RowsAffected(); err != nil {
		return false, err
	} else if affected == 0 {
		var current sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT current_revision FROM content_sources WHERE id = ?`, sourceID).Scan(&current); err != nil {
			return false, err
		}
		if current.Valid && current.String == revision && postCASGuard == nil {
			if err := s.commitOnStorage(tx); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, fmt.Errorf("%w: source is now at revision %q", ErrRevisionConflict, current.String)
	}
	if err := logRevision(ctx, tx, sourceID, expected, revision, "revision"); err != nil {
		return false, err
	}
	// The caller's snapshot of remote inventory predates this transaction.
	// Re-verify it inside the same transaction as the compare-and-swap so a
	// superseding change (for example a removal re-added by a later event)
	// aborts the publication instead of being committed.
	if postCASGuard != nil {
		if err := postCASGuard(tx); err != nil {
			return false, err
		}
		if reusedStaging != "" {
			// Only the first authorized writer may finish an uncommitted
			// directory. A concurrent winner or a historical publication
			// owns its original manifests forever.
			n, err := inserted.RowsAffected()
			if err != nil {
				return false, err
			}
			if n == 1 {
				if err := s.writeJSON(filepath.Join(reusedStaging, "inventory.json"), inv); err != nil {
					return false, err
				}
				if err := s.writeJSON(filepath.Join(reusedStaging, "provenance.json"), prov); err != nil {
					return false, err
				}
			}
		}
	}
	if err := s.commitOnStorage(tx); err != nil {
		return false, err
	}
	return false, nil
}

// ReadChapter returns the verified bytes of one chapter in a revision.
func (s *Store) ReadChapter(ctx context.Context, provider, externalID, revision string, number int) ([]byte, Chapter, error) {
	if !validSHA(revision) {
		return nil, Chapter{}, fmt.Errorf("%w: invalid revision id %q", ErrUnsafePath, revision)
	}
	src, err := s.Source(ctx, provider, externalID)
	if err != nil {
		return nil, Chapter{}, err
	}
	srcDir, err := s.layout.sourceDir(provider, externalID)
	if err != nil {
		return nil, Chapter{}, err
	}
	inv, err := s.readVerifiedInventory(filepath.Join(srcDir, "revisions", revision), revision)
	if err != nil {
		return nil, Chapter{}, fmt.Errorf("library: source needs reconcile: %w", err)
	}
	var c Chapter
	err = s.db.QueryRowContext(ctx, `SELECT number, filename, source_sha256, COALESCE(title, '')
		FROM content_chapters WHERE source_id = ? AND revision_id = ? AND number = ?`, src.SourceID, revision, number).Scan(
		&c.Number, &c.Filename, &c.SourceSHA256, &c.Title)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, Chapter{}, ErrRevisionNotFound
	}
	if err != nil {
		return nil, Chapter{}, err
	}
	if !inventoryContains(inv, c.Number, c.SourceSHA256) {
		return nil, Chapter{}, fmt.Errorf("library: source needs reconcile: chapter %d is not in the revision manifest", number)
	}
	path, err := s.layout.blobPath(c.SourceSHA256)
	if err != nil {
		return nil, Chapter{}, err
	}
	data, err := s.secureReadFile(path)
	if err != nil {
		return nil, Chapter{}, fmt.Errorf("library: read blob for chapter %d: %w", number, err)
	}
	if SHA256(data) != c.SourceSHA256 {
		return nil, Chapter{}, fmt.Errorf("library: blob hash mismatch for chapter %d", number)
	}
	return data, c, nil
}

// putBlob writes content bytes once to the content-addressed store.
func (s *Store) putBlob(data []byte) error {
	digest := SHA256(data)
	path, err := s.layout.ensureBlobDir(digest)
	if err != nil {
		return err
	}
	if existing, err := s.secureReadFile(path); err == nil {
		if SHA256(existing) != digest {
			return fmt.Errorf("library: existing blob is corrupt: %s", digest)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return s.writeFileAtomic(path, data)
}

func (s *Store) validateRevisionDir(dir, digest string, chapters []Chapter) error {
	raw, err := s.secureReadFile(filepath.Join(dir, "inventory.json"))
	if err != nil {
		return fmt.Errorf("library: read staged inventory: %w", err)
	}
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return fmt.Errorf("library: parse staged inventory: %w", err)
	}
	if inv.InventorySHA256 != digest {
		return fmt.Errorf("library: staged inventory hash mismatch")
	}
	computed, err := inventoryDigest(inv.Chapters)
	if err != nil {
		return err
	}
	if computed != digest {
		return fmt.Errorf("library: staged inventory does not match its content")
	}
	if len(inv.Chapters) != len(chapters) {
		return fmt.Errorf("library: staged inventory chapter count mismatch")
	}
	for i := range chapters {
		if inv.Chapters[i].Number != chapters[i].Number || inv.Chapters[i].SourceSHA256 != chapters[i].SourceSHA256 {
			return fmt.Errorf("library: staged inventory chapter mismatch at %d", chapters[i].Number)
		}
	}
	return nil
}

func (s *Store) writeSourceManifest(srcDir string, src Source, req PublishRequest) error {
	if err := s.layout.secureMkdirAll(srcDir); err != nil {
		return err
	}
	manifest := map[string]any{
		"version":    1,
		"source":     SourceIdentity{Provider: req.Provider, ID: req.SourceID},
		"edition_id": src.EditionID,
		"language":   req.Language,
		"title":      req.Title,
		"created_at": src.CreatedAt,
		"updated_at": nowUTC(),
	}
	return s.writeJSON(filepath.Join(srcDir, "source.json"), manifest)
}

func (s *Store) writeCurrent(srcDir, revision string) error {
	return s.writeFileAtomic(filepath.Join(srcDir, "current"), []byte(revision+"\n"))
}

func chapterNumbers(chapters []Chapter) []int {
	numbers := make([]int, len(chapters))
	for i, c := range chapters {
		numbers[i] = c.Number
	}
	return numbers
}

func (s *Store) writeJSON(path string, value any) error {
	return writeCheckedJSON(path, value, s.CheckStorage)
}

func writeCheckedJSON(path string, value any, check func() error) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return writeCheckedFile(path, raw, check)
}

func (s *Store) writeFileAtomic(path string, data []byte) error {
	return writeCheckedFile(path, data, s.CheckStorage)
}

func writeCheckedFile(path string, data []byte, check func() error) error {
	if err := check(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := check(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if err := syncDir(dir); err != nil {
		return err
	}
	return check()
}

// syncDir flushes a directory entry after a rename so a crash cannot lose the
// publication. Unsupported sync errors are ignored because they cannot be
// repaired and the file data itself is already durable.
func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	_ = f.Sync()
	return nil
}

func isRenameConflict(err error) bool {
	// os.Rename on Unix replaces an empty target directory only when the
	// source is also a directory; a populated target yields ENOTEMPTY/EEXIST.
	return errors.Is(err, os.ErrExist)
}
