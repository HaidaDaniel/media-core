package library

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
)

// A selectable entry always refers to a publication, even if the same
// language now has a newer approved version or a pending draft.
type ReaderPublication struct {
	Selection    int64  `json:"selection"`
	Language     string `json:"language"`
	VersionID    string `json:"version_id"`
	Revision     string `json:"revision"`
	Layer        string `json:"layer"`
	SourceSHA256 string `json:"source_sha256"`
	BlobSHA256   string `json:"blob_sha256"`
	Historical   bool   `json:"historical"`
}
type ReaderSelection struct {
	Key        string
	PinnedSHA  string
	CurrentSHA string
	SourceID   string
	Pending    bool
	Choices    []ReaderPublication
	More       bool
	Selected   *ReaderPublication
}

var readerLanguage = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)

// ResolveReaderSelection reads only identities in one snapshot. The caller
// verifies the pinned inventory and exact publication before returning bytes.
func (s *Store) ResolveReaderSelection(ctx context.Context, edition, provider, external, revision string, number int, language string, seq int64) (ReaderSelection, error) {
	var out ReaderSelection
	if !validSHA(revision) || !validSourceID(edition) || !validSourceID(provider) || !validSourceID(external) || number < 1 || int64(number) > 1<<53-1 || seq < 0 || seq > 1<<53-1 || seq != 0 && language == "" || language != "" && (!readerLanguage.MatchString(language) || len(language) > 35) {
		return out, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT s.id,k.chapter_key,coalesce(bound.source_sha256,''),coalesce(live.source_sha256,'')
 FROM content_sources s JOIN editions e ON e.id=s.edition_id AND e.kind IN ('book','web_novel','light_novel')
 JOIN chapter_keys k ON k.source_id=s.id AND k.number=?
 JOIN content_revisions r ON r.source_id=s.id AND r.revision_id=? AND r.inventory_sha256=r.revision_id
 LEFT JOIN content_chapters bound ON bound.source_id=s.id AND bound.revision_id=r.revision_id AND bound.number=k.number
 LEFT JOIN content_chapters live ON live.source_id=s.id AND live.revision_id=s.current_revision AND live.number=k.number
 WHERE s.edition_id=? AND s.provider=? AND s.external_id=?`, number, revision, edition, provider, external).Scan(&out.SourceID, &out.Key, &out.PinnedSHA, &out.CurrentSHA)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrRevisionNotFound
	}
	if err != nil {
		return out, err
	}
	if out.PinnedSHA == "" && out.CurrentSHA != "" {
		return out, ErrRevisionNotFound
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.seq,a.language,a.version_id,a.revision_id,a.layer,a.source_sha256,a.blob_sha256,
 EXISTS(SELECT 1 FROM chapter_publications b WHERE b.source_id=a.source_id AND b.edition_id=a.edition_id AND b.chapter_key=a.chapter_key AND b.language=a.language AND b.seq>a.seq)
 FROM chapter_publications a WHERE a.edition_id=? AND a.source_id=? AND a.chapter_key=? AND a.number=?
 ORDER BY a.seq DESC LIMIT 51`, edition, out.SourceID, out.Key, number)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	out.Choices = []ReaderPublication{}
	for rows.Next() {
		var a ReaderPublication
		if err = rows.Scan(&a.Selection, &a.Language, &a.VersionID, &a.Revision, &a.Layer, &a.SourceSHA256, &a.BlobSHA256, &a.Historical); err != nil {
			return out, err
		}
		if len(out.Choices) == 50 {
			out.More = true
			break
		}
		if len(a.Language) <= 35 && readerLanguage.MatchString(a.Language) {
			out.Choices = append(out.Choices, a)
		}
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	if err = rows.Close(); err != nil {
		return out, err
	}
	if language == "" {
		return out, nil
	}
	latest, err := publication(ctx, tx, edition, out.SourceID, out.Key, language, 0)
	if errors.Is(err, ErrTranslationNotFound) && seq == 0 {
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM translation_versions v
 JOIN translation_chapters c ON c.version_id=v.id WHERE v.edition_id=? AND v.source_id=?
 AND v.language=? AND v.source_revision=? AND c.number=? AND c.source_sha256=?)`, edition, out.SourceID, language, revision, number, out.PinnedSHA).Scan(&out.Pending)
		return out, err
	}
	if err != nil {
		return out, err
	}
	choice := latest
	if seq > 0 && seq != latest.Seq {
		choice, err = publication(ctx, tx, edition, out.SourceID, out.Key, language, seq)
		if err != nil {
			return out, err
		}
	}
	if choice.Number != number {
		return out, ErrTranslationNotFound
	}
	out.Selected = &ReaderPublication{Selection: choice.Seq, Language: choice.Language, VersionID: choice.VersionID, Revision: choice.Revision, Layer: choice.Layer, SourceSHA256: choice.SourceSHA256, BlobSHA256: choice.BlobSHA256, Historical: choice.Seq != latest.Seq}
	return out, nil
}
