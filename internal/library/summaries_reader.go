package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// OriginalSnapshot reads an explicitly published revision. Unlike New, this
// path never creates directories if the operator's content volume disappears.
// Number zero requests only the TOC. The stored inventory order is canonical.
func OriginalSnapshot(ctx context.Context, db *sql.DB, root, edition, provider, externalID, revision string, number int) ([]Chapter, []byte, error) {
	return (*Mount)(nil).OriginalSnapshot(ctx, db, root, edition, provider, externalID, revision, number)
}

func (m *Mount) OriginalSnapshot(ctx context.Context, db *sql.DB, root, edition, provider, externalID, revision string, number int) ([]Chapter, []byte, error) {
	if !validSHA(revision) || !validSourceID(provider) || !validSourceID(externalID) || !validSourceID(edition) || number < 0 {
		return nil, nil, ErrInvalidInput
	}
	layout, err := m.layout(root)
	if err != nil {
		return nil, nil, err
	}
	var source string
	var count int
	err = db.QueryRowContext(ctx, `SELECT s.id,r.chapter_count FROM content_sources s
 JOIN editions e ON e.id=s.edition_id AND e.kind IN ('web_novel','light_novel','book')
 JOIN content_revisions r ON s.id=r.source_id
 WHERE s.edition_id=? AND s.provider=? AND s.external_id=? AND r.revision_id=? AND r.inventory_sha256=?`,
		edition, provider, externalID, revision, revision).Scan(&source, &count)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrRevisionNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	dir, err := layout.sourceDir(provider, externalID)
	if err != nil {
		return nil, nil, err
	}
	raw, err := layout.readerFile(filepath.Join(dir, "revisions", revision, "inventory.json"), 16<<20)
	if err != nil {
		return nil, nil, err
	}
	var inv Inventory
	if err = json.Unmarshal(raw, &inv); err != nil {
		return nil, nil, err
	}
	digest, err := inventoryDigest(inv.Chapters)
	if err != nil || inv.Version != 1 || inv.Source != (SourceIdentity{Provider: provider, ID: externalID}) || len(inv.Chapters) != count || inv.InventorySHA256 != revision || digest != revision {
		return nil, nil, errReaderContent
	}
	rows, err := db.QueryContext(ctx, `SELECT number,filename,source_sha256,COALESCE(title,'') FROM content_chapters
 WHERE source_id=? AND revision_id=? ORDER BY number`, source, revision)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	i := 0
	for rows.Next() {
		var c Chapter
		if err := rows.Scan(&c.Number, &c.Filename, &c.SourceSHA256, &c.Title); err != nil {
			return nil, nil, err
		}
		if i >= count || c != inv.Chapters[i] || c.Number < 1 || int64(c.Number) > 1<<53-1 || !validSHA(c.SourceSHA256) || c.Filename != CanonicalFileName(c.Number) {
			return nil, nil, errReaderContent
		}
		i++
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if i != count {
		return nil, nil, errReaderContent
	}
	if number == 0 {
		if err := m.Check(); err != nil {
			return nil, nil, err
		}
		return inv.Chapters, nil, nil
	}
	idx := slices.IndexFunc(inv.Chapters, func(c Chapter) bool { return c.Number == number })
	if idx < 0 {
		return nil, nil, ErrRevisionNotFound
	}
	hash := inv.Chapters[idx].SourceSHA256
	path, err := layout.blobPath(hash)
	if err != nil {
		return nil, nil, err
	}
	data, err := layout.readerFile(path, 2<<20)
	if err != nil || len(data) == 0 || SHA256(data) != hash || !utf8.Valid(data) {
		return nil, nil, errReaderContent
	}
	if err := m.Check(); err != nil {
		return nil, nil, err
	}
	return inv.Chapters, data, nil
}

var errReaderContent = errors.New("reader: cannot verify content")

// VerifyTranslationBlob checks the immutable bytes referenced by a translation
// row, without returning the text or opening any path supplied by a client.
func (s *Store) VerifyTranslationBlob(chapter TranslationChapter, limit int64) (int64, error) {
	if err := s.CheckStorage(); err != nil {
		return 0, err
	}
	path, err := s.layout.blobPath(chapter.BlobSHA256)
	if err != nil || limit <= 0 {
		return 0, errReaderContent
	}
	data, err := s.layout.readerFile(path, min(limit, 2<<20))
	n := int64(len(data))
	if err != nil || n == 0 || !utf8.Valid(data) || SHA256(data) != chapter.BlobSHA256 {
		return n, errReaderContent
	}
	return n, s.CheckStorage()
}

// Only fixed internal layout paths enter here. Keep the existing no-symlink
// policy and bound reads even when the file grows between Stat and Read.
func (l rootLayout) readerFile(path string, limit int64) ([]byte, error) {
	rel, err := filepath.Rel(l.root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, errReaderContent
	}
	root, err := os.OpenRoot(l.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	cur := ""
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		info, err := root.Lstat(cur)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil, errReaderContent
		}
		if cur == rel && (!info.Mode().IsRegular() || info.Size() > limit) {
			return nil, errReaderContent
		}
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(b)) > limit {
		return nil, errReaderContent
	}
	return b, err
}
