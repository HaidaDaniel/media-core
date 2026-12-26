package library

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ChapterPlacement describes an existing inventory member, never a request
// to acquire one. Number is the immutable v1 alias, not a display position.
type ChapterPlacement struct {
	Key        string
	Number     int
	Kind       string
	Label      string
	ExternalID string
}

// ChapterOrder is pinned to both a content revision and a presentation
// generation. Entries are in reading order, including non-numeric labels.
type ChapterOrder struct {
	SourceID   string
	Revision   string
	Generation int
	Entries    []ChapterPlacement
}

var narouChapterSource = regexp.MustCompile(`^n[a-z0-9]{3,20}$`)
var fractionalLabel = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)

func printable(s string, max int) bool {
	return utf8.ValidString(s) && len(s) <= max && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) == -1
}

func (c ChapterPlacement) valid() bool {
	if c.Key == "" || c.Number < 1 || c.Label == "" || !printable(c.Label, 128) || !printable(c.ExternalID, 256) {
		return false
	}
	switch c.Kind {
	case "chapter":
		return c.Label == strconv.Itoa(c.Number)
	case "fractional":
		return fractionalLabel.MatchString(c.Label)
	case "volume", "prologue", "epilogue", "extra":
		return true
	}
	return false
}

// NarouNumber permits a fetch only for the exact confirmed external
// chapter of this publication. A display label is never a downloader ID.
func (c ChapterPlacement) NarouNumber(ncode string) (int, bool) {
	if !narouChapterSource.MatchString(ncode) || c.Kind != "chapter" || !c.valid() ||
		c.ExternalID != strings.ToUpper(ncode)+"/"+strconv.Itoa(c.Number) {
		return 0, false
	}
	return c.Number, true
}

type chapterQuery interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// ChapterOrder returns a specific generation, or the latest for zero.
// A single statement avoids mixing two generations during a concurrent edit.
func (s *Store) ChapterOrder(ctx context.Context, source, revision string, generation int) (ChapterOrder, error) {
	return loadChapterOrder(ctx, s.db, source, revision, generation)
}

func loadChapterOrder(ctx context.Context, db chapterQuery, source, revision string, generation int) (ChapterOrder, error) {
	if source == "" || !validSHA(revision) || generation < 0 {
		return ChapterOrder{}, ErrInvalidInput
	}
	rows, err := db.QueryContext(ctx, `SELECT o.generation,k.chapter_key,o.number,o.kind,o.label,COALESCE(o.external_id,''),r.chapter_count
 FROM chapter_order o JOIN chapter_keys k USING(source_id,number)
 JOIN content_revisions r USING(source_id,revision_id)
 WHERE o.source_id=? AND o.revision_id=? AND o.generation=COALESCE(NULLIF(?,0),
   (SELECT MAX(generation) FROM chapter_order WHERE source_id=? AND revision_id=?))
 ORDER BY o.position`, source, revision, generation, source, revision)
	if err != nil {
		return ChapterOrder{}, err
	}
	defer rows.Close()
	order := ChapterOrder{SourceID: source, Revision: revision}
	var count int
	for rows.Next() {
		var entry ChapterPlacement
		if err := rows.Scan(&order.Generation, &entry.Key, &entry.Number, &entry.Kind, &entry.Label, &entry.ExternalID, &count); err != nil {
			return ChapterOrder{}, err
		}
		order.Entries = append(order.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return ChapterOrder{}, err
	}
	if order.Generation == 0 {
		return ChapterOrder{}, ErrRevisionNotFound
	}
	if len(order.Entries) != count {
		return ChapterOrder{}, ErrNotReady
	}
	return order, nil
}

// ConfirmChapterOrder explicitly confirms every alias/key pair in the
// supplied order. The caller must have reviewed any first external binding.
// Existing bindings can never be repointed, even by stale confirmation.
func (s *Store) ConfirmChapterOrder(ctx context.Context, proposal ChapterOrder) (ChapterOrder, error) {
	if proposal.Generation < 1 || len(proposal.Entries) == 0 {
		return ChapterOrder{}, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChapterOrder{}, err
	}
	defer tx.Rollback()
	// The production store starts an IMMEDIATE transaction, keeping both
	// the current pointer and the latest generation fixed until commit.
	var current sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT current_revision FROM content_sources WHERE id=?`, proposal.SourceID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return ChapterOrder{}, ErrSourceNotFound
	}
	if err != nil {
		return ChapterOrder{}, err
	}
	if !current.Valid || current.String != proposal.Revision {
		return ChapterOrder{}, ErrRevisionConflict
	}
	latest, err := loadChapterOrder(ctx, tx, proposal.SourceID, proposal.Revision, 0)
	if err != nil {
		return ChapterOrder{}, err
	}
	if slices.Equal(proposal.Entries, latest.Entries) && (proposal.Generation == latest.Generation || proposal.Generation == latest.Generation-1) {
		return latest, nil
	}
	if latest.Generation != proposal.Generation {
		return ChapterOrder{}, ErrRevisionConflict
	}
	if len(proposal.Entries) != len(latest.Entries) {
		return ChapterOrder{}, ErrInvalidInput
	}
	members := make(map[int]ChapterPlacement, len(latest.Entries))
	for _, entry := range latest.Entries {
		members[entry.Number] = entry
	}
	for i, entry := range proposal.Entries {
		if !entry.valid() {
			return ChapterOrder{}, ErrInvalidInput
		}
		existing, ok := members[entry.Number]
		if !ok || entry.Key != existing.Key || existing.ExternalID != "" && existing.ExternalID != entry.ExternalID {
			return ChapterOrder{}, ErrSourceConflict
		}
		delete(members, entry.Number)
		if existing.ExternalID == "" && entry.ExternalID != "" {
			if err := bindChapterExternal(ctx, tx, proposal.SourceID, entry); err != nil {
				return ChapterOrder{}, err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO chapter_order
 (source_id,revision_id,generation,position,number,kind,label,external_id) VALUES (?,?,?,?,?,?,?,NULLIF(?,''))`,
			proposal.SourceID, proposal.Revision, proposal.Generation+1, i+1, entry.Number, entry.Kind, entry.Label, entry.ExternalID)
		if err != nil {
			return ChapterOrder{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ChapterOrder{}, err
	}
	proposal.Generation++
	return proposal, nil
}

func bindChapterExternal(ctx context.Context, tx *sql.Tx, source string, entry ChapterPlacement) error {
	var number int
	err := tx.QueryRowContext(ctx, `SELECT number FROM chapter_keys WHERE source_id=? AND external_id=?`, source, entry.ExternalID).Scan(&number)
	if err == nil && number == entry.Number {
		return nil
	}
	if err == nil {
		return ErrSourceConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE chapter_keys SET external_id=? WHERE source_id=? AND number=? AND external_id IS NULL`, entry.ExternalID, source, entry.Number)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrSourceConflict
	}
	return nil
}
