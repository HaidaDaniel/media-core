package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// CreateTranslationRequest starts one independently addressable translation
// version bound to an exact source revision.
type CreateTranslationRequest struct {
	EditionID       string
	Language        string
	SourceID        string
	SourceRevision  string
	TranslatorRunID string
}

// TranslationProgress is the completeness of one version against its bound
// source revision: translated counts any stored chapter, missing counts
// source chapters without a stored translation, stale counts stored chapters
// whose source hash no longer matches the current source revision, and
// approved counts finalized chapters.
type TranslationProgress struct {
	Total      int `json:"total"`
	Translated int `json:"translated"`
	Missing    int `json:"missing"`
	Stale      int `json:"stale"`
	Approved   int `json:"approved"`
}

// TranslationDetail is one version with its chapter list and progress.
type TranslationDetail struct {
	TranslationVersion
	Chapters []TranslationChapter `json:"chapters"`
	Progress TranslationProgress  `json:"progress"`
}

// resolveTranslationSource finds the source a version binds to. With an
// explicit id it must belong to the edition; without one the edition must
// have exactly one bound source.
func (s *Store) resolveTranslationSource(ctx context.Context, editionID, sourceID string) (Source, error) {
	if editionID == "" {
		return Source{}, fmt.Errorf("%w: edition id is required", ErrTranslationConflict)
	}
	if sourceID != "" {
		src, err := s.sourceByID(ctx, sourceID)
		if err != nil {
			return Source{}, err
		}
		if src.EditionID != editionID {
			return Source{}, fmt.Errorf("%w: source is bound to a different edition", ErrTranslationConflict)
		}
		return src, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM content_sources WHERE edition_id = ? ORDER BY created_at, id`, editionID)
	if err != nil {
		return Source{}, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return Source{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return Source{}, err
	}
	switch len(ids) {
	case 0:
		return Source{}, ErrSourceNotFound
	case 1:
		return s.sourceByID(ctx, ids[0])
	default:
		return Source{}, fmt.Errorf("%w: edition has several sources; source_id is required", ErrTranslationConflict)
	}
}

// CreateTranslationVersion creates one draft translation version. A repeated
// identical create (same edition, language, source revision and translator
// run) returns the existing version instead of a duplicate.
func (s *Store) CreateTranslationVersion(ctx context.Context, req CreateTranslationRequest) (TranslationVersion, error) {
	if req.Language == "" {
		return TranslationVersion{}, fmt.Errorf("%w: language is required", ErrTranslationConflict)
	}
	if !validSHA(req.SourceRevision) {
		return TranslationVersion{}, fmt.Errorf("%w: invalid source revision %q", ErrUnsafePath, req.SourceRevision)
	}
	src, err := s.resolveTranslationSource(ctx, req.EditionID, req.SourceID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if _, found, err := s.revisionExists(ctx, src.SourceID, req.SourceRevision); err != nil {
		return TranslationVersion{}, err
	} else if !found {
		return TranslationVersion{}, ErrRevisionNotFound
	}
	if existing, err := s.findTranslationVersion(ctx, req, src.SourceID); err != nil {
		return TranslationVersion{}, err
	} else if existing != nil {
		return *existing, nil
	}
	id, err := domain.NewUUID()
	if err != nil {
		return TranslationVersion{}, err
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TranslationVersion{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO translation_versions
		(id, edition_id, language, source_id, source_revision, translator_run_id, origin, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), 'machine', 'draft', ?, ?)`,
		id, req.EditionID, req.Language, src.SourceID, req.SourceRevision, req.TranslatorRunID, now, now); err != nil {
		_ = tx.Rollback()
		// A concurrent identical create won the unique identity; return it
		// instead of surfacing a constraint error.
		if existing, lookupErr := s.findTranslationVersion(ctx, req, src.SourceID); lookupErr == nil && existing != nil {
			return *existing, nil
		}
		return TranslationVersion{}, fmt.Errorf("library: insert translation version: %w", err)
	}
	v := TranslationVersion{
		ID: id, EditionID: req.EditionID, Language: req.Language, SourceID: src.SourceID,
		SourceRevision: req.SourceRevision, TranslatorRunID: req.TranslatorRunID,
		Origin: "machine", Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	return s.commitNewDraft(ctx, tx, v)
}

// Keep the draft and any imported chapters invisible until the manifest
// is durable. A retry must never find committed rows with no manifest.
func (s *Store) commitNewDraft(ctx context.Context, tx *sql.Tx, v TranslationVersion) (TranslationVersion, error) {
	stage := "draft"
	if v.Origin == "imported" {
		stage = "imported_draft"
	}
	if err := logTranslation(ctx, tx, v.ID, stage, 0, 0); err != nil {
		return TranslationVersion{}, err
	}
	dir, err := s.layout.ensureTranslationDir(v.EditionID, v.ID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if err = s.writeTranslationManifest(dir, v); err == nil {
		err = s.CheckStorage()
	}
	if err != nil {
		// This UUID belongs to the uncommitted insert. Cleanup stays on the
		// pinned volume even if the configured path has been replaced.
		if s.layout.mount.checkAnchor() == nil {
			_ = os.RemoveAll(dir)
		}
		return TranslationVersion{}, err
	}
	// Preserve the manifest if the database commit outcome is uncertain.
	if err := tx.Commit(); err != nil {
		return TranslationVersion{}, err
	}
	return v, nil
}

func (s *Store) findTranslationVersion(ctx context.Context, req CreateTranslationRequest, sourceID string) (*TranslationVersion, error) {
	var v TranslationVersion
	var run, finalized sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id, edition_id, language, source_id, source_revision,
		COALESCE(translator_run_id, ''), origin, status, created_at, updated_at, finalized_at
		FROM translation_versions
		WHERE edition_id = ? AND language = ? AND source_id = ? AND source_revision = ? AND COALESCE(translator_run_id, '') = ? AND origin = 'machine'
		ORDER BY created_at, id LIMIT 1`,
		req.EditionID, req.Language, sourceID, req.SourceRevision, req.TranslatorRunID).Scan(
		&v.ID, &v.EditionID, &v.Language, &v.SourceID, &v.SourceRevision, &run, &v.Origin, &v.Status, &v.CreatedAt, &v.UpdatedAt, &finalized)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	v.TranslatorRunID = run.String
	if finalized.Valid {
		v.FinalizedAt = finalized.String
	}
	return &v, nil
}

// translationVersionByID loads one version row.
func (s *Store) translationVersionByID(ctx context.Context, id string) (TranslationVersion, error) {
	if !validSourceID(id) {
		return TranslationVersion{}, fmt.Errorf("%w: invalid translation version id %q", ErrUnsafePath, id)
	}
	return loadTranslationVersion(ctx, s.db, id)
}

func loadTranslationVersion(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) (TranslationVersion, error) {
	var v TranslationVersion
	var run, finalized sql.NullString
	err := q.QueryRowContext(ctx, `SELECT id, edition_id, language, source_id, source_revision,
		COALESCE(translator_run_id, ''), origin, status, created_at, updated_at, finalized_at
		FROM translation_versions WHERE id = ?`, id).Scan(
		&v.ID, &v.EditionID, &v.Language, &v.SourceID, &v.SourceRevision, &run, &v.Origin, &v.Status, &v.CreatedAt, &v.UpdatedAt, &finalized)
	if errors.Is(err, sql.ErrNoRows) {
		return TranslationVersion{}, ErrTranslationNotFound
	}
	if err != nil {
		return TranslationVersion{}, err
	}
	v.TranslatorRunID = run.String
	if finalized.Valid {
		v.FinalizedAt = finalized.String
	}
	return v, nil
}

// ListTranslationVersions lists an edition's versions in creation order.
func (s *Store) ListTranslationVersions(ctx context.Context, editionID string) ([]TranslationVersion, error) {
	if editionID == "" {
		return nil, fmt.Errorf("%w: edition id is required", ErrTranslationConflict)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, edition_id, language, source_id, source_revision,
		COALESCE(translator_run_id, ''), origin, status, created_at, updated_at, finalized_at
		FROM translation_versions WHERE edition_id = ? ORDER BY created_at, id`, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TranslationVersion{}
	for rows.Next() {
		var v TranslationVersion
		var run, finalized sql.NullString
		if err := rows.Scan(&v.ID, &v.EditionID, &v.Language, &v.SourceID, &v.SourceRevision,
			&run, &v.Origin, &v.Status, &v.CreatedAt, &v.UpdatedAt, &finalized); err != nil {
			return nil, err
		}
		v.TranslatorRunID = run.String
		if finalized.Valid {
			v.FinalizedAt = finalized.String
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// PutTranslationChapter publishes one translated chapter for a draft version.
// The write is rejected once the bound source revision is no longer the
// source's current revision, or when the caller's source hash does not match
// the bound revision, so a stale translation is never silently written.
func (s *Store) PutTranslationChapter(ctx context.Context, versionID string, number int, text []byte, sourceSHA string) (TranslationChapter, error) {
	if number < 1 {
		return TranslationChapter{}, fmt.Errorf("%w: chapter numbers must be positive", ErrTranslationConflict)
	}
	if len(text) == 0 {
		return TranslationChapter{}, fmt.Errorf("%w: chapter text is empty", ErrTranslationConflict)
	}
	v, err := s.translationVersionByID(ctx, versionID)
	if err != nil {
		return TranslationChapter{}, err
	}
	if v.Status != "draft" {
		return TranslationChapter{}, fmt.Errorf("%w: version is %s", ErrTranslationConflict, v.Status)
	}
	var current sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT current_revision FROM content_sources WHERE id = ?`, v.SourceID).Scan(&current); err != nil {
		return TranslationChapter{}, err
	}
	if !current.Valid || current.String != v.SourceRevision {
		return TranslationChapter{}, fmt.Errorf("%w: source advanced past the translation's bound revision", ErrRevisionConflict)
	}
	var expected string
	err = s.db.QueryRowContext(ctx, `SELECT source_sha256 FROM content_chapters
		WHERE source_id = ? AND revision_id = ? AND number = ?`, v.SourceID, v.SourceRevision, number).Scan(&expected)
	if errors.Is(err, sql.ErrNoRows) {
		return TranslationChapter{}, ErrRevisionNotFound
	}
	if err != nil {
		return TranslationChapter{}, err
	}
	if sourceSHA != "" && sourceSHA != expected {
		return TranslationChapter{}, fmt.Errorf("%w: chapter source hash changed", ErrRevisionConflict)
	}
	blobSHA := SHA256(text)
	if err := s.putBlob(text); err != nil {
		return TranslationChapter{}, err
	}
	if err := s.CheckStorage(); err != nil {
		return TranslationChapter{}, err
	}
	return s.commitTranslationChapter(ctx, v, number, expected, blobSHA)
}

// The blob is staged. The earlier version and hash checks were advisory.
func (s *Store) commitTranslationChapter(ctx context.Context, v TranslationVersion, number int, expected, blobSHA string) (TranslationChapter, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TranslationChapter{}, err
	}
	defer tx.Rollback()
	current, err := lockedTranslation(ctx, tx, v)
	if err != nil {
		return TranslationChapter{}, err
	}
	if current.Status != "draft" {
		return TranslationChapter{}, fmt.Errorf("%w: version is %s", ErrTranslationConflict, current.Status)
	}
	var hash string
	if err = tx.QueryRowContext(ctx, `SELECT source_sha256 FROM content_chapters
  WHERE source_id=? AND revision_id=? AND number=?`, current.SourceID, current.SourceRevision, number).Scan(&hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TranslationChapter{}, ErrRevisionNotFound
		}
		return TranslationChapter{}, err
	}
	if hash != expected {
		return TranslationChapter{}, ErrRevisionConflict
	}
	var previous TranslationChapter
	err = tx.QueryRowContext(ctx, `SELECT number,source_sha256,blob_sha256,status,updated_at
 FROM translation_chapters WHERE version_id=? AND number=?`, v.ID, number).Scan(&previous.Number, &previous.SourceSHA256, &previous.BlobSHA256, &previous.Status, &previous.UpdatedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return TranslationChapter{}, err
	}
	if err == nil && previous.Status == "draft" && previous.SourceSHA256 == expected && previous.BlobSHA256 == blobSHA {
		return previous, nil
	}
	var published bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM chapter_publications WHERE version_id=? AND number=?)", v.ID, number).Scan(&published); err != nil {
		return TranslationChapter{}, err
	}
	if published {
		return TranslationChapter{}, ErrTranslationConflict
	}
	now := nowUTC()
	var updated int
	if err := tx.QueryRowContext(ctx, `INSERT INTO translation_chapters
		(version_id, number, source_sha256, blob_sha256, status, updated_at)
		VALUES (?, ?, ?, ?, 'draft', ?)
		ON CONFLICT (version_id, number) DO UPDATE SET
			source_sha256 = excluded.source_sha256,
			blob_sha256 = excluded.blob_sha256,
			status = 'draft',
			updated_at = excluded.updated_at RETURNING number`,
		v.ID, number, expected, blobSHA, now).Scan(&updated); err != nil {
		return TranslationChapter{}, fmt.Errorf("library: store translation chapter: %w", err)
	}
	var id string
	if err := tx.QueryRowContext(ctx, `UPDATE translation_versions SET updated_at = ? WHERE id = ? AND status='draft' RETURNING id`, now, v.ID).Scan(&id); err != nil {
		return TranslationChapter{}, err
	}
	if err := logTranslation(ctx, tx, v.ID, "chapter", number, 0); err != nil {
		return TranslationChapter{}, err
	}
	if err := s.commitOnStorage(tx); err != nil {
		return TranslationChapter{}, err
	}
	return TranslationChapter{Number: number, SourceSHA256: expected, BlobSHA256: blobSHA, Status: "draft", UpdatedAt: now}, nil
}

// translationChapterRows lists a version's stored chapters ordered by number.
func (s *Store) translationChapterRows(ctx context.Context, versionID string) ([]TranslationChapter, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT number, source_sha256, blob_sha256, status, updated_at
		FROM translation_chapters WHERE version_id = ? ORDER BY number`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TranslationChapter{}
	for rows.Next() {
		var c TranslationChapter
		if err := rows.Scan(&c.Number, &c.SourceSHA256, &c.BlobSHA256, &c.Status, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// translationProgress computes a version's progress against the source's
// current revision so a superseded translation reports stale chapters.
func (s *Store) translationProgress(ctx context.Context, v TranslationVersion) (TranslationProgress, error) {
	var progress TranslationProgress
	var current sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT current_revision FROM content_sources WHERE id = ?`, v.SourceID).Scan(&current); err != nil {
		return progress, err
	}
	base := v.SourceRevision
	if current.Valid && current.String != "" {
		base = current.String
	}
	sourceHashes := map[int]string{}
	rows, err := s.db.QueryContext(ctx, `SELECT number, source_sha256 FROM content_chapters
		WHERE source_id = ? AND revision_id = ?`, v.SourceID, base)
	if err != nil {
		return progress, err
	}
	for rows.Next() {
		var number int
		var hash string
		if err := rows.Scan(&number, &hash); err != nil {
			rows.Close()
			return progress, err
		}
		sourceHashes[number] = hash
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return progress, err
	}
	progress.Total = len(sourceHashes)
	chapters, err := s.translationChapterRows(ctx, v.ID)
	if err != nil {
		return progress, err
	}
	for _, c := range chapters {
		progress.Translated++
		if c.Status == "approved" {
			progress.Approved++
		}
		if hash, ok := sourceHashes[c.Number]; !ok || hash != c.SourceSHA256 {
			progress.Stale++
		}
	}
	progress.Missing = progress.Total - progress.Translated
	if progress.Missing < 0 {
		progress.Missing = 0
	}
	return progress, nil
}

// GetTranslation returns one version with its chapters and progress.
func (s *Store) GetTranslation(ctx context.Context, editionID, versionID string) (TranslationDetail, error) {
	v, err := s.translationVersionByID(ctx, versionID)
	if err != nil {
		return TranslationDetail{}, err
	}
	if editionID != "" && v.EditionID != editionID {
		return TranslationDetail{}, ErrTranslationNotFound
	}
	chapters, err := s.translationChapterRows(ctx, v.ID)
	if err != nil {
		return TranslationDetail{}, err
	}
	progress, err := s.translationProgress(ctx, v)
	if err != nil {
		return TranslationDetail{}, err
	}
	return TranslationDetail{TranslationVersion: v, Chapters: chapters, Progress: progress}, nil
}

// ReadTranslationChapter returns verified translated chapter bytes.
func (s *Store) ReadTranslationChapter(ctx context.Context, editionID, versionID string, number int) ([]byte, TranslationChapter, error) {
	v, err := s.translationVersionByID(ctx, versionID)
	if err != nil {
		return nil, TranslationChapter{}, err
	}
	if editionID != "" && v.EditionID != editionID {
		return nil, TranslationChapter{}, ErrTranslationNotFound
	}
	var c TranslationChapter
	err = s.db.QueryRowContext(ctx, `SELECT number, source_sha256, blob_sha256, status, updated_at
		FROM translation_chapters WHERE version_id = ? AND number = ?`, v.ID, number).Scan(
		&c.Number, &c.SourceSHA256, &c.BlobSHA256, &c.Status, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, TranslationChapter{}, ErrTranslationNotFound
	}
	if err != nil {
		return nil, TranslationChapter{}, err
	}
	path, err := s.layout.blobPath(c.BlobSHA256)
	if err != nil {
		return nil, TranslationChapter{}, err
	}
	data, err := s.secureReadFile(path)
	if err != nil {
		return nil, TranslationChapter{}, fmt.Errorf("library: read translation blob: %w", err)
	}
	if SHA256(data) != c.BlobSHA256 {
		return nil, TranslationChapter{}, fmt.Errorf("library: translation blob hash mismatch")
	}
	return data, c, nil
}

// FinalizeTranslationVersion atomically marks one complete draft version
// approved. Finalizing an already-approved version is idempotent; a version
// bound to a superseded source revision cannot finalize.
func (s *Store) FinalizeTranslationVersion(ctx context.Context, editionID, versionID string) (TranslationVersion, error) {
	v, err := s.translationVersionByID(ctx, versionID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if editionID != "" && v.EditionID != editionID {
		return TranslationVersion{}, ErrTranslationNotFound
	}
	if v.Status == "approved" || v.Status == "published" {
		return v, nil
	}
	if v.Status != "draft" {
		return TranslationVersion{}, fmt.Errorf("%w: version is %s", ErrTranslationConflict, v.Status)
	}
	return s.approveDraft(ctx, v)
}

// The store opens immediate transactions. Read the winning row and
// bound source under the same write lock as the chapter or approval.
// A completed approval is replayable even after a later source update.
func lockedTranslation(ctx context.Context, tx *sql.Tx, snapshot TranslationVersion) (TranslationVersion, error) {
	v, err := loadTranslationVersion(ctx, tx, snapshot.ID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if v.EditionID != snapshot.EditionID || v.SourceID != snapshot.SourceID || v.SourceRevision != snapshot.SourceRevision {
		return TranslationVersion{}, ErrRevisionConflict
	}
	if v.Status == "draft" {
		var current sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT current_revision FROM content_sources WHERE id=? AND edition_id=?`, v.SourceID, v.EditionID).Scan(&current); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return TranslationVersion{}, ErrRevisionConflict
			}
			return TranslationVersion{}, err
		}
		if !current.Valid || current.String != v.SourceRevision {
			return TranslationVersion{}, fmt.Errorf("%w: source advanced past the translation's bound revision", ErrRevisionConflict)
		}
	}
	return v, nil
}

func (s *Store) approveDraft(ctx context.Context, snapshot TranslationVersion) (TranslationVersion, error) {
	dir, err := s.layout.ensureTranslationDir(snapshot.EditionID, snapshot.ID)
	if err != nil {
		return TranslationVersion{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TranslationVersion{}, err
	}
	defer tx.Rollback()
	v, err := lockedTranslation(ctx, tx, snapshot)
	if err != nil {
		return TranslationVersion{}, err
	}
	if v.Status == "approved" || v.Status == "published" {
		return v, nil
	}
	if v.Status != "draft" {
		return TranslationVersion{}, ErrTranslationConflict
	}

	// Match both cardinalities and every (number, source hash) pair. Numbers
	// may be sparse. A missing or extra chapter prevents whole-book approval.
	var complete bool
	var count int64
	err = tx.QueryRowContext(ctx, `SELECT r.chapter_count,r.chapter_count=(SELECT COUNT(*) FROM content_chapters WHERE source_id=r.source_id AND revision_id=r.revision_id)
 AND r.chapter_count=(SELECT COUNT(*) FROM translation_chapters WHERE version_id=?)
 AND r.chapter_count=(SELECT COUNT(*) FROM content_chapters c JOIN translation_chapters t
 ON c.number=t.number AND c.source_sha256=t.source_sha256
 WHERE c.source_id=r.source_id AND c.revision_id=r.revision_id AND t.version_id=? AND t.status='draft')
 FROM content_revisions r WHERE r.source_id=? AND r.revision_id=?`, v.ID, v.ID, v.SourceID, v.SourceRevision).Scan(&count, &complete)
	if err != nil {
		return TranslationVersion{}, err
	}
	if !complete {
		return TranslationVersion{}, fmt.Errorf("%w: translation does not match the complete source inventory", ErrNotReady)
	}
	now := nowUTC()
	approved := v
	approved.Status = "approved"
	approved.UpdatedAt = now
	approved.FinalizedAt = now
	var id string
	if err = tx.QueryRowContext(ctx, `UPDATE translation_versions SET status='approved',finalized_at=?,updated_at=?
 WHERE id=? AND status='draft' RETURNING id`, now, now, v.ID).Scan(&id); err != nil {
		return TranslationVersion{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE translation_chapters SET status = 'approved', updated_at = ?
		WHERE version_id = ? AND status = 'draft'`, now, v.ID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return TranslationVersion{}, err
	} else if n != count {
		return TranslationVersion{}, ErrNotReady
	}
	if err := logTranslation(ctx, tx, v.ID, "approved", 0, 0); err != nil {
		return TranslationVersion{}, err
	}
	if err := s.writeTranslationManifest(dir, approved); err != nil {
		// The rename can succeed just before a storage check fails.
		_ = tx.Rollback()
		s.restoreDraftManifestIfDraft(context.WithoutCancel(ctx), dir, v)
		return TranslationVersion{}, err
	}
	if err := s.commitOnStorage(tx); err != nil {
		s.restoreDraftManifestIfDraft(context.WithoutCancel(ctx), dir, v)
		return TranslationVersion{}, err
	}
	return approved, nil
}

// restoreDraftManifestIfDraft acquires the database write lock, re-checks
// that the version is still draft, and only then rewrites the derived draft
// manifest. A concurrent winner that already approved the version (including
// one racing this failed commit) is never reverted.
func (s *Store) restoreDraftManifestIfDraft(ctx context.Context, dir string, v TranslationVersion) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE translation_versions SET updated_at = updated_at
		WHERE id = ? AND status = 'draft'`, v.ID)
	if err != nil {
		return
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return
	}
	// Restrict compensation to this version on the original directory.
	// The database write lock prevents replacing a concurrent winner.
	pinned, err := s.layout.translationDir(v.EditionID, v.ID)
	if err != nil || pinned != dir {
		return
	}
	v, err = loadTranslationVersion(ctx, tx, v.ID)
	if err != nil || v.Status != "draft" {
		return
	}
	if err := writeCheckedJSON(filepath.Join(pinned, "translation.json"), translationManifest(v), s.layout.mount.checkAnchor); err != nil {
		return
	}
	_ = tx.Commit()
}

// writeTranslationManifest writes the self-describing version manifest.
func (s *Store) writeTranslationManifest(dir string, v TranslationVersion) error {
	return s.writeJSON(filepath.Join(dir, "translation.json"), translationManifest(v))
}

func translationManifest(v TranslationVersion) map[string]any {
	return map[string]any{
		"version":           1,
		"id":                v.ID,
		"edition_id":        v.EditionID,
		"language":          v.Language,
		"source_id":         v.SourceID,
		"source_revision":   v.SourceRevision,
		"translator_run_id": v.TranslatorRunID,
		"status":            v.Status,
		"created_at":        v.CreatedAt,
		"updated_at":        v.UpdatedAt,
		"finalized_at":      v.FinalizedAt,
	}
}

// ensureTranslationDir securely creates the version directory tree.
func (l rootLayout) ensureTranslationDir(editionID, versionID string) (string, error) {
	if !validSourceID(editionID) || !validSourceID(versionID) {
		return "", fmt.Errorf("%w: invalid translation identity %q/%q", ErrUnsafePath, editionID, versionID)
	}
	dir := filepath.Join(l.translations, editionID, versionID)
	if err := l.secureMkdirAll(filepath.Join(dir, "chapters")); err != nil {
		return "", err
	}
	if err := l.secureMkdirAll(filepath.Join(dir, "exports")); err != nil {
		return "", err
	}
	return dir, nil
}

// translationDir returns the version directory after containment validation.
func (l rootLayout) translationDir(editionID, versionID string) (string, error) {
	if !validSourceID(editionID) || !validSourceID(versionID) {
		return "", fmt.Errorf("%w: invalid translation identity %q/%q", ErrUnsafePath, editionID, versionID)
	}
	return filepath.Join(l.translations, editionID, versionID), nil
}

// LatestTranslationVersions returns the newest version per language.
func LatestTranslationVersions(versions []TranslationVersion) []TranslationVersion {
	latest := map[string]TranslationVersion{}
	for _, v := range versions {
		current, ok := latest[v.Language]
		if !ok || v.CreatedAt > current.CreatedAt || (v.CreatedAt == current.CreatedAt && v.ID > current.ID) {
			latest[v.Language] = v
		}
	}
	out := make([]TranslationVersion, 0, len(latest))
	for _, v := range latest {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Language < out[j].Language })
	return out
}

// EditionTranslationProgress aggregates the newest version of each language
// for an edition. Counts are summed per language, so a single-source,
// single-language edition reports exact chapter counts.
func (s *Store) EditionTranslationProgress(ctx context.Context, editionID string) (TranslationProgress, error) {
	versions, err := s.ListTranslationVersions(ctx, editionID)
	if err != nil {
		return TranslationProgress{}, err
	}
	latest := LatestTranslationVersions(versions)
	var total TranslationProgress
	for _, v := range latest {
		detail, err := s.GetTranslation(ctx, editionID, v.ID)
		if err != nil {
			return TranslationProgress{}, err
		}
		total.Total += detail.Progress.Total
		total.Translated += detail.Progress.Translated
		total.Missing += detail.Progress.Missing
		total.Stale += detail.Progress.Stale
		total.Approved += detail.Progress.Approved
	}
	return total, nil
}
