package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const (
	ReadingPositionSet ChangeOperation = "reading_position_set"
	ChapterCompleted   ChangeOperation = "chapter_completed"
)

var ErrAnchorChanged = errors.New("reading location changed")
var ErrAnchorBackward = errors.New("explicit reread required")
var ErrAnchorRelocate = errors.New("text changed, relocate to the beginning")

type ReadingAnchor struct {
	Provider        string `json:"provider"`
	SourceID        string `json:"source_id"`
	ContentRevision string `json:"content_revision"`
	Chapter         int    `json:"chapter"`
	ChapterKey      string `json:"chapter_key"`
	TextSHA256      string `json:"text_sha256"`
	Language        string `json:"language,omitempty"`
	Selection       int64  `json:"selection,omitempty"`
	VersionID       string `json:"version_id,omitempty"`
	Paragraph       int    `json:"paragraph"`
	Offset          int    `json:"offset"`
}

type ReadingStatus struct {
	Revision           int64          `json:"revision"`
	EditionRevision    int64          `json:"edition_revision"`
	Anchor             *ReadingAnchor `json:"anchor"`
	Completed          int            `json:"completed"`
	RelocationRequired bool           `json:"relocation_required"`
}

type AnchorUpdate struct {
	Anchor           ReadingAnchor `json:"anchor"`
	ExpectedRevision *int64        `json:"expected_revision"`
	Complete         bool          `json:"complete,omitempty"`
	EditionRevision  *int64        `json:"edition_revision,omitempty"`
	Reread           bool          `json:"reread,omitempty"`
	Relocate         bool          `json:"relocate,omitempty"`
}

// AnchorScope is optional. Even a scoped location uses the edition-wide
// revision so that an older tab cannot replace a newer resume target.
type AnchorScope struct {
	Provider, SourceID string
	Selection          int64
}

func loadReadingStatus(ctx context.Context, tx *sql.Tx, id string, scope *AnchorScope) (ReadingStatus, error) {
	var out ReadingStatus
	err := tx.QueryRowContext(ctx, `SELECT e.revision,
 COALESCE((SELECT MAX(revision) FROM reading_anchors WHERE edition_id=e.id),0),
 (SELECT count(*) FROM completed_chapters WHERE edition_id=e.id)
 FROM editions e WHERE e.id=? AND e.kind IN ('book','light_novel','web_novel')`, id).Scan(&out.EditionRevision, &out.Revision, &out.Completed)
	if err != nil {
		return out, err
	}
	var a ReadingAnchor
	clause := " AND a.revision=?"
	args := []any{id, out.Revision}
	if scope != nil {
		clause = " AND s.provider=? AND s.external_id=? AND a.selection=?"
		args = []any{id, scope.Provider, scope.SourceID, scope.Selection}
	}
	err = tx.QueryRowContext(ctx, `SELECT s.provider,s.external_id,a.content_revision,a.number,a.chapter_key,a.text_sha256,
 COALESCE(p.language,''),a.selection,COALESCE(p.version_id,''),a.paragraph,a.offset,live.source_sha256 IS NOT original.source_sha256
 FROM reading_anchors a JOIN content_sources s ON s.id=a.source_id AND s.edition_id=a.edition_id
 JOIN content_chapters original ON original.source_id=s.id AND original.revision_id=a.content_revision AND original.number=a.number
 LEFT JOIN content_chapters live ON live.source_id=s.id AND live.revision_id=s.current_revision AND live.number=a.number
 LEFT JOIN chapter_publications p ON p.seq=a.selection AND p.source_id=s.id AND p.edition_id=s.edition_id AND p.chapter_key=a.chapter_key
 WHERE a.edition_id=?`+clause, args...).Scan(&a.Provider, &a.SourceID, &a.ContentRevision, &a.Chapter, &a.ChapterKey, &a.TextSHA256, &a.Language, &a.Selection, &a.VersionID, &a.Paragraph, &a.Offset, &out.RelocationRequired)
	if errors.Is(err, sql.ErrNoRows) && (scope != nil || out.Revision == 0) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if a.Selection != 0 && a.VersionID == "" {
		return out, ErrAnchorRelocate
	}
	out.Anchor = &a
	return out, nil
}
func (d *Database) ReadingStatus(ctx context.Context, id string, scope *AnchorScope) (ReadingStatus, error) {
	tx, err := d.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ReadingStatus{}, err
	}
	defer tx.Rollback()
	return loadReadingStatus(ctx, tx, id, scope)
}

// Resolve the source again under the writer lock. The immutable bytes were
// checked by the application before starting this short database transaction.
func anchorSource(ctx context.Context, tx *sql.Tx, id string, a ReadingAnchor) (string, error) {
	var source string
	err := tx.QueryRowContext(ctx, `SELECT s.id FROM content_sources s
 JOIN chapter_keys k ON k.source_id=s.id AND k.number=? AND k.chapter_key=?
 JOIN content_chapters c ON c.source_id=s.id AND c.revision_id=? AND c.number=k.number
 JOIN content_chapters live ON live.source_id=s.id AND live.revision_id=s.current_revision AND live.number=k.number AND live.source_sha256=c.source_sha256
 WHERE s.edition_id=? AND s.provider=? AND s.external_id=? AND
 ((?=0 AND c.source_sha256=?) OR EXISTS(SELECT 1 FROM chapter_publications p
 WHERE p.seq=? AND p.source_id=s.id AND p.edition_id=s.edition_id AND p.chapter_key=k.chapter_key AND p.number=k.number
 AND p.source_sha256=c.source_sha256 AND p.blob_sha256=? AND p.version_id=? AND p.language=?))`,
		a.Chapter, a.ChapterKey, a.ContentRevision, id, a.Provider, a.SourceID, a.Selection, a.TextSHA256, a.Selection, a.TextSHA256, a.VersionID, a.Language).Scan(&source)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrAnchorRelocate
	}
	return source, err
}

func (d *Database) SaveReadingAnchor(ctx context.Context, now time.Time, id string, u AnchorUpdate, j JournalInput) (ReadingStatus, error) {
	var out ReadingStatus
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if ok, err := replayUndo(ctx, tx, j, &out); err != nil || ok {
		return out, err
	}
	old, err := loadReadingStatus(ctx, tx, id, nil)
	if err != nil {
		return out, err
	}
	if u.ExpectedRevision == nil || *u.ExpectedRevision != old.Revision {
		return out, ErrAnchorChanged
	}
	a := u.Anchor
	source, err := anchorSource(ctx, tx, id, a)
	if err != nil {
		return out, err
	}
	if err := checkReadingMove(ctx, tx, source, old, u); err != nil {
		return out, err
	}
	if b := old.Anchor; b != nil && (b.Provider != a.Provider || b.SourceID != a.SourceID || b.Selection != a.Selection) {
		target, err := loadReadingStatus(ctx, tx, id, &AnchorScope{Provider: a.Provider, SourceID: a.SourceID, Selection: a.Selection})
		if err != nil {
			return out, err
		}
		if err := checkReadingMove(ctx, tx, source, target, u); err != nil {
			return out, err
		}
	}
	if old.Anchor == nil || *old.Anchor != a || u.Complete {
		res, err := tx.ExecContext(ctx, `INSERT INTO reading_anchors(edition_id,source_id,selection,revision,content_revision,chapter_key,number,text_sha256,paragraph,offset) VALUES(?,?,?,?,?,?,?,?,?,?)
 ON CONFLICT(edition_id,source_id,selection) DO UPDATE SET revision=excluded.revision,content_revision=excluded.content_revision,chapter_key=excluded.chapter_key,number=excluded.number,text_sha256=excluded.text_sha256,paragraph=excluded.paragraph,offset=excluded.offset`, id, source, a.Selection, old.Revision+1, a.ContentRevision, a.ChapterKey, a.Chapter, a.TextSHA256, a.Paragraph, a.Offset)
		if err != nil {
			return out, err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return out, ErrAnchorChanged
		}
	}
	if u.Complete {
		if u.EditionRevision == nil || *u.EditionRevision != old.EditionRevision {
			return out, ErrAnchorChanged
		}
		// Progress is a position, not the chapter's immutable alias.
		// Generation one retains the v1 numbering. Confirmed orders assign
		// explicit positions, including when the labels run backwards.
		var position int
		err := tx.QueryRowContext(ctx, `SELECT o.position FROM chapter_order o
 JOIN content_sources s ON s.id=o.source_id AND s.current_revision=o.revision_id
 WHERE o.source_id=? AND o.number=? AND o.generation=(
 SELECT MAX(generation) FROM chapter_order WHERE source_id=s.id AND revision_id=s.current_revision)`, source, a.Chapter).Scan(&position)
		if err != nil {
			return out, err
		}
		current, err := d.currentProgressTx(ctx, tx, id, domain.UnitChapter)
		if err != nil {
			return out, err
		}
		// A new observation has no implicit total or label. If the
		// exact position is already recorded, preserve the manual row.
		var samePosition bool
		if current != nil && current.Position != nil {
			pos, ok := ParseProgressDecimal(*current.Position)
			if !ok {
				return out, ErrInvalidProgress
			}
			if !u.Reread && pos > int64(position)*1000 {
				return out, ErrAnchorBackward
			}
			samePosition = pos == int64(position)*1000
		}
		if !samePosition {
			in := ProgressInput{Unit: domain.UnitChapter, Position: strconv.Itoa(position)}
			if _, err := d.mutateProgressTx(ctx, tx, now, id, old.EditionRevision, in, ProgressActor{Principal: j.Actor, Origin: j.Origin, Identity: j.Identity}); err != nil {
				return out, err
			}
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO completed_chapters VALUES(?,?,?,?) ON CONFLICT(edition_id,source_id,chapter_key) DO UPDATE SET completed_at=excluded.completed_at`, id, source, a.ChapterKey, instantUTC(now))
		if err == nil {
			if n, e := result.RowsAffected(); e != nil || n != 1 {
				return out, ErrAnchorChanged
			}
		}
		if err != nil {
			return out, err
		}
	}
	out, err = loadReadingStatus(ctx, tx, id, nil)
	if err != nil {
		return out, err
	}
	if out.Anchor == nil || *out.Anchor != a {
		return out, ErrAnchorChanged
	}
	// Automatic browser movement coalesces into the current reading anchor.
	// Deliberate commands get a timeline reference without the text or pin.
	channel := domain.ChangeFrom(ctx).Channel
	if out.Revision != old.Revision && (u.Complete || u.Reread || u.Relocate || channel == domain.MCPStdio || channel == domain.MCPHTTP) {
		op := ReadingPositionSet
		if u.Complete {
			op = ChapterCompleted
		}
		var work string
		if err = tx.QueryRowContext(ctx, "SELECT work_id FROM editions WHERE id=?", id).Scan(&work); err != nil {
			return out, err
		}
		if _, err = AppendChange(ctx, tx, now, Change{WorkID: work, EditionID: id, Operation: op, BeforeRevision: &old.Revision, AfterRevision: out.Revision}); err != nil {
			return out, err
		}
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return out, err
	}
	j.ResultJSON = string(raw)
	if err := recordJournalTx(ctx, tx, j, now); err != nil {
		return out, err
	}
	return out, tx.Commit()
}

// Compare both the last edition position and the one we are replacing.
// A chapter number is a legacy alias. Only a confirmed order can tell
// whether a move in the current inventory is forward.
func checkReadingMove(ctx context.Context, tx *sql.Tx, source string, old ReadingStatus, u AnchorUpdate) error {
	a, b := u.Anchor, old.Anchor
	if b == nil || a.Provider != b.Provider || a.SourceID != b.SourceID {
		return nil
	}
	if b.ChapterKey == a.ChapterKey {
		if old.RelocationRequired && (!u.Relocate || a.Paragraph != 0 || a.Offset != 0) {
			return ErrAnchorRelocate
		}
		if !old.RelocationRequired && !u.Reread && a.Selection == b.Selection && a.TextSHA256 == b.TextSHA256 && (a.Paragraph < b.Paragraph || a.Paragraph == b.Paragraph && a.Offset < b.Offset) {
			return ErrAnchorBackward
		}
		return nil
	}
	if u.Reread {
		return nil
	}
	var forward bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM content_sources s
 JOIN chapter_order dst ON dst.source_id=s.id AND dst.revision_id=s.current_revision AND dst.number=?
 JOIN chapter_order prev ON prev.source_id=s.id AND prev.revision_id=dst.revision_id AND prev.generation=dst.generation AND prev.number=?
 WHERE s.id=? AND dst.position>prev.position AND dst.generation=(
 SELECT MAX(generation) FROM chapter_order WHERE source_id=s.id AND revision_id=s.current_revision))`, a.Chapter, b.Chapter, source).Scan(&forward)
	if err != nil {
		return err
	}
	if !forward {
		return ErrAnchorBackward
	}
	return nil
}
