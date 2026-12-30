package library

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"
	"unicode/utf8"
)

const MaxExportChapters = 128

// Keep common language, script and region tags. Older source imports can
// carry free-form values, which are not valid EPUB language metadata.
var exportLanguage = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z]{4})?(-[a-zA-Z]{2}|-[0-9]{3})?$`)

// ExportIndex pairs the verified inventory with the confirmed reading order.
// Only published rows from one exact version can contribute translated text.
type ExportIndex struct {
	Title, Language, Modified string
	Generation, Total         int
	Entries                   []ExportEntry
	store                     *Store
	digests                   map[string][2]string
}
type ExportEntry struct {
	Number     int    `json:"number"`
	Key        string `json:"key"`
	Label      string `json:"label"`
	Title      string `json:"title,omitempty"`
	Selection  int64  `json:"selection,omitempty"`
	Missing    bool   `json:"missing,omitempty"`
	TextSHA256 string `json:"text_sha256,omitempty"`
}

func (s *Store) ExportIndex(ctx context.Context, edition, provider, external, revision, version, lang string, first, last int) (ExportIndex, error) {
	var index ExportIndex
	if (version == "") != (lang == "") || len(version) > 128 || len(lang) > 35 || lang != "" && !readerLanguage.MatchString(lang) {
		return index, ErrInvalidInput
	}
	chapters, _, err := s.layout.mount.OriginalSnapshot(ctx, s.db, s.Root(), edition, provider, external, revision, 0)
	if err != nil {
		return index, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return index, err
	}
	defer tx.Rollback()
	var source, current string
	err = tx.QueryRowContext(ctx, `SELECT id,COALESCE(current_revision,''),title,language FROM content_sources WHERE edition_id=? AND provider=? AND external_id=?`, edition, provider, external).Scan(&source, &current, &index.Title, &index.Language)
	if errors.Is(err, sql.ErrNoRows) {
		return index, ErrRevisionNotFound
	}
	if err != nil {
		return index, err
	}
	if current != revision {
		return index, ErrRevisionConflict
	}
	order, err := loadChapterOrder(ctx, tx, source, revision, 0)
	if err != nil {
		return index, err
	}
	index.Generation = order.Generation
	var publishedAt string
	if err = tx.QueryRowContext(ctx, "SELECT published_at FROM content_revisions WHERE source_id=? AND revision_id=?", source, revision).Scan(&publishedAt); err != nil {
		return index, err
	}
	stamp, err := time.Parse(time.RFC3339Nano, publishedAt)
	if err != nil {
		return index, errReaderContent
	}
	index.Modified = stamp.UTC().Format("2006-01-02T15:04:05Z")
	byNumber := make(map[int]Chapter, len(chapters))
	for _, c := range chapters {
		byNumber[c.Number] = c
	}
	index.Total = len(order.Entries)
	if first == 0 {
		first = 1
	}
	if last == 0 {
		last = index.Total
	}
	if first < 1 || last < first || last > index.Total || last-first >= MaxExportChapters {
		return index, ErrInvalidInput
	}
	if version != "" {
		index.Language = lang
		var published bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM translation_versions
   WHERE id=? AND edition_id=? AND source_id=? AND language=?
   AND EXISTS (SELECT 1 FROM chapter_publications WHERE version_id=?))`, version, edition, source, lang, version).Scan(&published)
		if err != nil {
			return index, err
		}
		if !published {
			return index, ErrTranslationNotFound
		}
	}
	if !exportLanguage.MatchString(index.Language) {
		index.Language = "und"
	}
	index.store = s
	index.digests = make(map[string][2]string, last-first+1)
	for _, e := range order.Entries[first-1 : last] {
		c, ok := byNumber[e.Number]
		if !ok {
			return index, errReaderContent
		}
		part := ExportEntry{Number: e.Number, Key: e.Key, Label: e.Label, Title: c.Title, TextSHA256: c.SourceSHA256}
		if version != "" {
			// The published (version, number) pair is immutable. Seek its
			// latest re-selection using the index and rowid, then verify
			// identity and the source hash against the current inventory.
			err = tx.QueryRowContext(ctx, `SELECT seq,blob_sha256 FROM chapter_publications
    WHERE seq=(SELECT seq FROM chapter_publications WHERE version_id=? AND number=? ORDER BY seq DESC LIMIT 1)
    AND edition_id=? AND source_id=? AND chapter_key=? AND language=? AND source_sha256=?`,
				version, e.Number, edition, source, e.Key, lang, c.SourceSHA256).Scan(&part.Selection, &part.TextSHA256)
			if errors.Is(err, sql.ErrNoRows) {
				part.Missing = true
				part.TextSHA256 = ""
			} else if err != nil {
				return index, err
			}
		}
		if !part.Missing {
			index.digests[e.Key] = [2]string{c.SourceSHA256, part.TextSHA256}
		}
		index.Entries = append(index.Entries, part)
	}
	return index, nil
}

// Read only by a key already resolved from the immutable inventory. Verify
// each selected blob once, without re-reading a whole novel per chapter.
func (i ExportIndex) Read(ctx context.Context, key string) ([]byte, error) {
	hashes, ok := i.digests[key]
	if !ok {
		return nil, ErrRevisionNotFound
	}
	var data []byte
	for n, hash := range hashes {
		if n == 1 && hash == hashes[0] {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path, err := i.store.layout.blobPath(hash)
		if err != nil {
			return nil, errReaderContent
		}
		data, err = i.store.layout.readerFile(path, 2<<20)
		if err != nil || len(data) == 0 || !utf8.Valid(data) || SHA256(data) != hash {
			return nil, errReaderContent
		}
	}
	return data, i.store.CheckStorage()
}
