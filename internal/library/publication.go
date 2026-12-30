package library

import (
	"context"
	"database/sql"
	"errors"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// ChapterChoice is a review snapshot. Key is the persistent source-scoped
// identity, never a chapter label or its current display position.
type ChapterChoice struct {
	EditionID, SourceID, Revision, Key string
	Language, VersionID                string
	SourceSHA256, BlobSHA256           string
	PreviousSeq                        int64
}

type ChapterPublication struct {
	ChapterChoice
	Seq                      int64
	Number                   int
	Layer, Actor, SelectedAt string
}

type publicationQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Zero selects the head. A nonzero sequence is an explicit historical
// selection and must belong to the same edition, source, key and language.
func publication(ctx context.Context, q publicationQuery, edition, source, key, language string, seq int64) (ChapterPublication, error) {
	var p ChapterPublication
	err := q.QueryRowContext(ctx, `SELECT seq,COALESCE(previous_seq,0),edition_id,source_id,revision_id,
 chapter_key,number,language,version_id,source_sha256,blob_sha256,layer,actor,selected_at
 FROM chapter_publications
 WHERE edition_id=? AND source_id=? AND chapter_key=? AND language=? AND (?=0 OR seq=?)
 ORDER BY seq DESC LIMIT 1`, edition, source, key, language, seq, seq).Scan(
		&p.Seq, &p.PreviousSeq, &p.EditionID, &p.SourceID, &p.Revision, &p.Key, &p.Number, &p.Language, &p.VersionID, &p.SourceSHA256, &p.BlobSHA256, &p.Layer, &p.Actor, &p.SelectedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ChapterPublication{}, ErrTranslationNotFound
	}
	return p, err
}

// Check the pinned inventory and original bytes as well as the selected
// output. Do not open paths supplied by the caller or trust mutable labels.
func (s *Store) verifyPublication(ctx context.Context, p ChapterPublication) ([]byte, error) {
	var provider, external string
	err := s.db.QueryRowContext(ctx, `SELECT s.provider,s.external_id FROM content_sources s
 JOIN chapter_keys k ON k.source_id=s.id
 WHERE s.id=? AND s.edition_id=? AND k.chapter_key=? AND k.number=?`, p.SourceID, p.EditionID, p.Key, p.Number).Scan(&provider, &external)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTranslationNotFound
	}
	if err != nil {
		return nil, err
	}
	_, original, err := s.layout.mount.OriginalSnapshot(ctx, s.db, s.Root(), p.EditionID, provider, external, p.Revision, p.Number)
	if err != nil {
		return nil, err
	}
	if SHA256(original) != p.SourceSHA256 {
		return nil, ErrRevisionConflict
	}
	path, err := s.layout.blobPath(p.BlobSHA256)
	if err != nil {
		return nil, errReaderContent
	}
	data, err := s.layout.readerFile(path, 2<<20)
	if err != nil || len(data) == 0 || !utf8.Valid(data) || SHA256(data) != p.BlobSHA256 {
		return nil, errReaderContent
	}
	if err = s.CheckStorage(); err != nil {
		return nil, err
	}
	return data, nil
}

// ReadPublishedChapter never consults the most recent draft. Explicit
// historical reads retain the selected revision even if the source advanced.
func (s *Store) ReadPublishedChapter(ctx context.Context, edition, source, key, language string, seq int64) (ChapterPublication, []byte, error) {
	p, err := publication(ctx, s.db, edition, source, key, language, seq)
	if err != nil {
		return ChapterPublication{}, nil, err
	}
	data, err := s.verifyPublication(ctx, p)
	if err != nil {
		return ChapterPublication{}, nil, err
	}
	return p, data, nil
}

// SelectChapter publishes exactly one reviewed pair of hashes. Reselecting
// an earlier verified version with the current predecessor records rollback.
func (s *Store) SelectChapter(ctx context.Context, choice ChapterChoice) (ChapterPublication, error) {
	var zero ChapterPublication
	if choice.PreviousSeq < 0 || !validSHA(choice.Revision) || !validSHA(choice.BlobSHA256) || !validSHA(choice.SourceSHA256) || choice.Language == "" || choice.Key == "" {
		return zero, ErrInvalidInput
	}
	p := ChapterPublication{ChapterChoice: choice, Actor: domain.ChangeFrom(ctx).Actor}
	err := s.db.QueryRowContext(ctx, "SELECT number FROM chapter_keys WHERE source_id=? AND chapter_key=?", p.SourceID, p.Key).Scan(&p.Number)
	if errors.Is(err, sql.ErrNoRows) {
		return zero, ErrRevisionNotFound
	}
	if err != nil {
		return zero, err
	}
	// Keep slow inventory IO outside the SQLite writer. Only the reviewed
	// bytes can pass the second check inside the transaction.
	if _, err = s.verifyPublication(ctx, p); err != nil {
		return zero, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	var current string
	var sourceHash, blob, status string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(s.current_revision,''),v.origin,t.source_sha256,t.blob_sha256,t.status
 FROM content_sources s JOIN translation_versions v ON v.source_id=s.id AND v.edition_id=s.edition_id
 JOIN translation_chapters t ON t.version_id=v.id JOIN chapter_keys k ON k.source_id=s.id AND k.number=t.number
 WHERE s.id=? AND s.edition_id=? AND v.id=? AND v.language=? AND v.source_revision=? AND k.chapter_key=? AND t.number=?`,
		p.SourceID, p.EditionID, p.VersionID, p.Language, p.Revision, p.Key, p.Number).Scan(&current, &p.Layer, &sourceHash, &blob, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return zero, ErrTranslationNotFound
	}
	if err != nil {
		return zero, err
	}
	if current != p.Revision {
		return zero, ErrRevisionConflict
	}
	if status == "stale" || sourceHash == "" {
		return zero, ErrNotReady
	}
	if blob != p.BlobSHA256 || sourceHash != p.SourceSHA256 {
		return zero, ErrTranslationConflict
	}

	head, err := publication(ctx, tx, p.EditionID, p.SourceID, p.Key, p.Language, 0)
	if err != nil && !errors.Is(err, ErrTranslationNotFound) {
		return zero, err
	}
	if head.Seq != 0 && (head.PreviousSeq == p.PreviousSeq || head.Seq == p.PreviousSeq) {
		same := head.ChapterChoice
		same.PreviousSeq = p.PreviousSeq
		if same == choice {
			return head, nil
		}
	}
	if head.Seq != p.PreviousSeq {
		return zero, ErrTranslationConflict
	}
	p.SelectedAt = nowUTC()
	err = tx.QueryRowContext(ctx, `INSERT INTO chapter_publications
 (previous_seq,edition_id,source_id,revision_id,chapter_key,number,language,version_id,source_sha256,blob_sha256,layer,actor,selected_at)
 VALUES(NULLIF(?,0),?,?,?,?,?,?,?,?,?,?,?,?) RETURNING seq`,
		p.PreviousSeq, p.EditionID, p.SourceID, p.Revision, p.Key, p.Number, p.Language, p.VersionID, p.SourceSHA256, p.BlobSHA256, p.Layer, p.Actor, p.SelectedAt).Scan(&p.Seq)
	if err != nil {
		return zero, err
	}
	if err := logTranslation(ctx, tx, p.VersionID, "selected", p.Number, p.Seq); err != nil {
		return zero, err
	}
	if err = s.commitOnStorage(tx); err != nil {
		return zero, err
	}
	return p, nil
}
