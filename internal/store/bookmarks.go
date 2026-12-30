package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const (
	BookmarkAdded   ChangeOperation = "bookmark_added"
	BookmarkRetired ChangeOperation = "bookmark_retired"
	MaxBookmarks                    = 64
)

var ErrBookmarkLimit = errors.New("bookmark limit reached")

type Bookmark struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Anchor ReadingAnchor `json:"anchor"`
	Stale  bool          `json:"stale"`
}
type BookmarkList struct {
	Revision int64      `json:"revision"`
	Items    []Bookmark `json:"items"`
}
type BookmarkReceipt struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

func bookmarkVersion(ctx context.Context, tx *sql.Tx, edition string) (string, int64, error) {
	var work string
	var revision int64
	err := tx.QueryRowContext(ctx, `SELECT work_id,max(
 COALESCE((SELECT max(created_revision) FROM reader_bookmarks WHERE edition_id=e.id),0),
 COALESCE((SELECT max(retired_revision) FROM reader_bookmarks WHERE edition_id=e.id),0))
 FROM editions e WHERE id=? AND kind IN ('book','web_novel','light_novel')`, edition).Scan(&work, &revision)
	return work, revision, err
}

func (d *Database) ListBookmarks(ctx context.Context, edition string) (BookmarkList, error) {
	list := BookmarkList{Items: []Bookmark{}}
	tx, err := d.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return list, err
	}
	defer tx.Rollback()
	_, list.Revision, err = bookmarkVersion(ctx, tx, edition)
	if err != nil {
		return list, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT b.id,b.name,s.provider,s.external_id,b.content_revision,b.number,b.chapter_key,b.text_sha256,
 b.paragraph,b.offset,b.selection,COALESCE(p.language,''),COALESCE(p.version_id,''),
 live.source_sha256 IS NOT original.source_sha256 OR EXISTS(
 SELECT 1 FROM chapter_publications n WHERE n.source_id=p.source_id AND n.chapter_key=p.chapter_key AND n.language=p.language AND n.seq>p.seq)
 FROM reader_bookmarks b JOIN content_sources s ON s.id=b.source_id AND s.edition_id=b.edition_id
 JOIN content_chapters original ON original.source_id=s.id AND original.revision_id=b.content_revision AND original.number=b.number
 LEFT JOIN content_chapters live ON live.source_id=s.id AND live.revision_id=s.current_revision AND live.number=b.number
 LEFT JOIN chapter_publications p ON p.seq=b.selection AND p.edition_id=b.edition_id AND p.source_id=s.id AND p.chapter_key=b.chapter_key AND p.blob_sha256=b.text_sha256
 WHERE b.edition_id=? AND b.retired_revision IS NULL ORDER BY b.created_revision DESC`, edition)
	if err != nil {
		return list, err
	}
	defer rows.Close()
	for rows.Next() {
		var b Bookmark
		a := &b.Anchor
		if err = rows.Scan(&b.ID, &b.Name, &a.Provider, &a.SourceID, &a.ContentRevision, &a.Chapter, &a.ChapterKey, &a.TextSHA256, &a.Paragraph, &a.Offset, &a.Selection, &a.Language, &a.VersionID, &b.Stale); err != nil {
			return list, err
		}
		if a.Selection != 0 && a.VersionID == "" {
			return list, ErrAnchorRelocate
		}
		list.Items = append(list.Items, b)
	}
	return list, rows.Err()
}

// The transaction owns duplicate detection, the set revision, the receipt,
// and the timeline reference. Bookmark names stay out of the timeline.
func (d *Database) ChangeBookmark(ctx context.Context, now time.Time, edition string, expected int64, b Bookmark, j JournalInput) (BookmarkReceipt, error) {
	var receipt BookmarkReceipt
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return receipt, err
	}
	defer tx.Rollback()
	if ok, err := replayUndo(ctx, tx, j, &receipt); err != nil || ok {
		return receipt, err
	}
	work, rev, err := bookmarkVersion(ctx, tx, edition)
	if err != nil {
		return receipt, err
	}
	if rev != expected {
		return receipt, ErrAnchorChanged
	}
	change := Change{WorkID: work, EditionID: edition, BeforeRevision: &rev, AfterRevision: rev + 1, BeforeKnown: true}
	if b.ID != "" {
		result, err := tx.ExecContext(ctx, "UPDATE reader_bookmarks SET retired_revision=? WHERE id=? AND edition_id=? AND retired_revision IS NULL", rev+1, b.ID, edition)
		if err != nil {
			return receipt, err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return receipt, sql.ErrNoRows
		}
		change.Operation, change.BeforeID = BookmarkRetired, b.ID
	} else {
		a := b.Anchor
		source, err := anchorSource(ctx, tx, edition, a)
		if err != nil {
			return receipt, err
		}
		err = tx.QueryRowContext(ctx, `SELECT id FROM reader_bookmarks WHERE edition_id=? AND source_id=? AND name=? AND content_revision=? AND chapter_key=?
 AND selection=? AND paragraph=? AND offset=? AND retired_revision IS NULL`, edition, source, b.Name, a.ContentRevision, a.ChapterKey, a.Selection, a.Paragraph, a.Offset).Scan(&b.ID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			var count int
			if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM reader_bookmarks WHERE edition_id=? AND retired_revision IS NULL", edition).Scan(&count); err != nil {
				return receipt, err
			}
			if count >= MaxBookmarks {
				return receipt, ErrBookmarkLimit
			}
			b.ID, err = domain.NewUUID()
			if err != nil {
				return receipt, err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO reader_bookmarks(id,edition_id,source_id,name,selection,content_revision,chapter_key,number,text_sha256,paragraph,offset,created_revision)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, b.ID, edition, source, b.Name, a.Selection, a.ContentRevision, a.ChapterKey, a.Chapter, a.TextSHA256, a.Paragraph, a.Offset, rev+1)
			if err != nil {
				return receipt, err
			}
			change.Operation, change.AfterID = BookmarkAdded, b.ID
		case err != nil:
			return receipt, err
		default:
			change.AfterRevision = rev
		}
	}
	if change.Operation != "" {
		change.RecordID = b.ID
		if _, err = AppendChange(ctx, tx, now, change); err != nil {
			return receipt, err
		}
	}
	receipt = BookmarkReceipt{ID: b.ID, Revision: change.AfterRevision}
	raw, err := json.Marshal(receipt)
	if err != nil {
		return receipt, err
	}
	j.ResultJSON = string(raw)
	if err = recordJournalTx(ctx, tx, j, now); err != nil {
		return receipt, err
	}
	return receipt, tx.Commit()
}
