package library

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"unicode/utf8"
)

// ExportIndex pairs the verified inventory with the confirmed reading order.
// Only published rows from one exact version can contribute translated text.
type ExportIndex struct {
	Title, Language, Modified string
	Generation                int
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

func (s *Store) ExportIndex(ctx context.Context, edition, provider, external, revision, version, lang string) (ExportIndex, error) {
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
	type published struct {
		seq            int64
		original, text string
	}
	choices := map[string]published{}
	if version != "" {
		index.Language = lang
		rows, err := tx.QueryContext(ctx, `SELECT chapter_key,seq,source_sha256,blob_sha256 FROM chapter_publications
   WHERE edition_id=? AND source_id=? AND language=? AND version_id=? ORDER BY seq`, edition, source, lang, version)
		if err != nil {
			return index, err
		}
		defer rows.Close()
		for rows.Next() {
			var key string
			var c published
			if err := rows.Scan(&key, &c.seq, &c.original, &c.text); err != nil {
				return index, err
			}
			choices[key] = c
		}
		if err := rows.Err(); err != nil {
			return index, err
		}
		if len(choices) == 0 {
			return index, ErrTranslationNotFound
		}
	}
	index.store = s
	index.digests = make(map[string][2]string, len(chapters))
	for _, e := range order.Entries {
		c, ok := byNumber[e.Number]
		if !ok {
			return index, errReaderContent
		}
		part := ExportEntry{Number: e.Number, Key: e.Key, Label: e.Label, Title: c.Title, TextSHA256: c.SourceSHA256}
		if version != "" {
			p, ok := choices[e.Key]
			if !ok || p.original != c.SourceSHA256 {
				part.Missing = true
				part.TextSHA256 = ""
			} else {
				part.Selection = p.seq
				part.TextSHA256 = p.text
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
