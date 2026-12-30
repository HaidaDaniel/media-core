package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// UndoUnavailable carries only stable product reasons. Drivers, row contents
// and provider diagnostics never become part of a client error.
type UndoUnavailable string

func (e UndoUnavailable) Error() string { return string(e) }
func (e UndoUnavailable) Unwrap() error { return ErrUndoUnsupported }

func (d *Database) planCatalogUndo(ctx context.Context, tx *sql.Tx, p *undoPlan) error {
	t := p.Target
	if p.Operation == ChangeEntryCreated && t.EditionID != "" {
		return UndoUnavailable("edition_kept")
	}
	if err := d.guardUndoTarget(ctx, tx, t); err != nil {
		return err
	}
	// A child reference or the opposite end of a relation can change
	// independently of the parent revision.
	var changed bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM change_targets t
 JOIN link_changes l ON t.seq=l.seq WHERE t.work_id=? AND t.seq>?
 AND (?='' OR t.edition_id=? OR t.edition_id IS NULL))`, t.WorkID, t.Seq, t.EditionID, t.EditionID).Scan(&changed)
	if err != nil {
		return err
	}
	if changed {
		return ErrUndoStale
	}
	// Match both snapshots to the correction: archiving a creation
	// touches no title rows.
	scope := p.Operation
	if scope == ChangeEntryCreated {
		scope = ChangeArchived
	}
	current, err := readCatalogState(ctx, tx, t.WorkID, t.EditionID, scope)
	if err != nil {
		return err
	}
	var old, expected catalogState
	err = tx.QueryRowContext(ctx, `SELECT before_archived_at,before_kind,before_language,before_label,
 after_archived_at,after_kind,after_language,after_label FROM catalog_changes WHERE seq=?`, t.Seq).Scan(
		&old.archived, &old.kind, &old.language, &old.label, &expected.archived, &expected.kind, &expected.language, &expected.label)
	if errors.Is(err, sql.ErrNoRows) {
		return UndoUnavailable("missing_catalog_history")
	}
	if err != nil {
		return err
	}
	if current.workID != t.WorkID || current.archived != expected.archived || current.kind != expected.kind || current.language != expected.language || current.label != expected.label {
		return ErrUndoStale
	}
	col, id := t.scope()
	p.Current.Archived = current.archived.Valid
	p.Restore.Archived = old.archived.Valid
	var write func(time.Time) error
	var added []TitleInput
	switch p.Operation {
	case ChangeArchived, ChangeUnarchived, ChangeEntryCreated:
		archive := old.archived.Valid
		if p.Operation == ChangeEntryCreated {
			if err = canArchiveNewWork(ctx, tx, t); err != nil {
				return err
			}
			archive = true
			p.Restore.Archived = true
		}
		if archive == current.archived.Valid {
			return ErrUndoUnsupported
		}
		p.Correction = archiveOperation(archive)
		table := "works"
		if t.EditionID != "" {
			table = "editions"
		}
		write = func(now time.Time) error {
			var stamp any
			if archive {
				stamp = instantUTC(now)
			}
			var got string
			return tx.QueryRowContext(ctx, "UPDATE "+table+" SET archived_at=? WHERE id=? RETURNING id", stamp, id).Scan(&got)
		}
	case ChangeMetadata:
		if t.EditionID == "" {
			return ErrUndoUnsupported
		}
		var linked bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM external_identities WHERE edition_id=?1 AND retired_at IS NULL)
 OR EXISTS(SELECT 1 FROM content_sources WHERE edition_id=?1)
 OR EXISTS(SELECT 1 FROM import_bindings WHERE edition_id=?1 AND state='active')
 OR EXISTS(SELECT 1 FROM origin_claims WHERE edition_id=?1 AND state!='revoked')
 OR EXISTS(SELECT 1 FROM media_relations WHERE (from_id=?1 OR to_id=?1) AND state!='revoked')`, id).Scan(&linked)
		if err != nil {
			return err
		}
		if linked {
			return UndoUnavailable("manual_identity")
		}
		nullable := func(x sql.NullString) *string {
			if !x.Valid {
				return nil
			}
			return &x.String
		}
		if domain.ValidateEditionAttrs(domain.EditionKind(old.kind.String), nullable(old.language), nullable(old.label)) != nil {
			return UndoUnavailable("manual_identity")
		}
		if len(old.language.String) > 128 || len(current.language.String) > 128 {
			return ErrUndoUnsupported
		}
		p.Current.Kind, p.Current.Language, p.Current.Label = current.kind.String, current.language.String, current.label.String
		p.Restore.Kind, p.Restore.Language, p.Restore.Label = old.kind.String, old.language.String, old.label.String
		p.Correction = ChangeMetadata
		write = func(now time.Time) error {
			var got string
			return tx.QueryRowContext(ctx, "UPDATE editions SET kind=?,language=?,other_label=? WHERE id=? RETURNING id", old.kind, old.language, old.label, id).Scan(&got)
		}
	case ChangeTitles:
		p.Correction = ChangeTitles
		target := strings.TrimSuffix(col, "_id")
		m, err := planTitleUndo(ctx, tx, p, current, target, id)
		if err != nil {
			return err
		}
		write = func(now time.Time) error {
			added = m.Add
			promote, err := applyTitleMutationTx(tx, ctx, now, target, id, m)
			if err != nil {
				return err
			}
			// Automatic promotion would guess a prior preference. Only the
			// empty edition can have no preference after retiring its first title.
			if promote && target == "work" {
				return ErrUndoUnsupported
			}
			return nil
		}
	default:
		return ErrUndoUnsupported
	}
	p.write = func(now time.Time, _ JournalInput) (Change, error) {
		if err := write(now); err != nil {
			return Change{}, err
		}
		if err := d.bumpTargetRevisionTx(tx, ctx, col, id, t.Revision, now); err != nil {
			return Change{}, err
		}
		return Change{Operation: p.Correction, BeforeKnown: true, BeforeRevision: &t.Revision, AfterRevision: t.Revision + 1}, nil
	}
	p.details = func(seq int64) error {
		after, err := readCatalogState(ctx, tx, t.WorkID, t.EditionID, p.Correction)
		if err != nil {
			return err
		}
		if after.archived.Valid != p.Restore.Archived {
			return ErrUndoStale
		}
		if p.Correction == ChangeMetadata && (after.kind != old.kind || after.language != old.language || after.label != old.label) {
			return ErrUndoStale
		}
		if p.Correction == ChangeTitles {
			if err := verifyTitleUndo(ctx, tx, current, after, p.Titles, added); err != nil {
				return err
			}
			preferred := 0
			for _, v := range after.titles {
				if v == "preferred" {
					preferred++
				}
			}
			if (len(after.titles) > 0 && preferred != 1) || (t.EditionID == "" && len(after.titles) == 0) {
				return ErrUndoUnsupported
			}
		}
		return appendCatalogDetails(ctx, tx, seq, current, after)
	}
	return nil
}

func canArchiveNewWork(ctx context.Context, tx *sql.Tx, t UndoTarget) error {
	var used bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM editions WHERE work_id=?1)
 OR EXISTS(SELECT 1 FROM change_targets WHERE work_id=?1 AND seq>?2)
 OR EXISTS(SELECT 1 FROM notes WHERE work_id=?1)
 OR EXISTS(SELECT 1 FROM work_artwork WHERE work_id=?1)
 OR EXISTS(SELECT 1 FROM work_catalog_links WHERE work_id=?1)
 OR EXISTS(SELECT 1 FROM work_titles WHERE work_id=?1 AND provenance!='manual')`, t.WorkID, t.Seq).Scan(&used)
	if err != nil {
		return err
	}
	if used {
		return UndoUnavailable("work_in_use")
	}
	var dup bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_titles a JOIN work_titles b USING(search_key)
 WHERE a.work_id=?1 AND b.work_id!=?1 AND b.retired_at IS NULL)
 OR EXISTS(SELECT 1 FROM work_titles a JOIN edition_titles b USING(search_key) WHERE a.work_id=?1 AND b.retired_at IS NULL)`, t.WorkID).Scan(&dup)
	if err != nil {
		return err
	}
	if dup {
		return UndoUnavailable("duplicate_title")
	}
	return nil
}

// Restore retired text by creating a fresh sourced row. Preserve the
// original retirement, all aliases outside the delta, and preference IDs
// for titles that remain active.
func planTitleUndo(ctx context.Context, tx *sql.Tx, p *undoPlan, current catalogState, target, id string) (TitleMutation, error) {
	var m TitleMutation
	rows, err := tx.QueryContext(ctx, `SELECT target,title_id,before_state,after_state
 FROM catalog_title_changes WHERE seq=? ORDER BY title_id LIMIT 33`, p.Target.Seq)
	if err != nil {
		return m, err
	}
	defer rows.Close()
	for rows.Next() {
		var delta TitleDelta
		if err = rows.Scan(&delta.Target, &delta.ID, &delta.After, &delta.Before); err != nil {
			return m, err
		}
		p.Titles = append(p.Titles, delta)
	}
	if err = rows.Err(); err != nil {
		return m, err
	}
	if len(p.Titles) == 0 || len(p.Titles) > 32 {
		return m, UndoUnavailable("manual_titles")
	}
	for i := range p.Titles {
		delta := &p.Titles[i]
		if delta.Target != target {
			return m, ErrUndoUnsupported
		}
		state := current.titles[catalogTitleKey{target, delta.ID}]
		if state == "" {
			state = "retired"
		}
		if state != delta.Before {
			return m, ErrUndoStale
		}
		var title TitleInput
		query := "SELECT text,language,kind,provenance FROM " + target + "_titles WHERE id=? AND " + target + "_id=?"
		err = tx.QueryRowContext(ctx, query, delta.ID, id).Scan(&title.Text, &title.Language, &title.Kind, &title.Provenance)
		if errors.Is(err, sql.ErrNoRows) {
			return m, ErrUndoUnsupported
		}
		if err != nil {
			return m, err
		}
		if validateTitleInput(title) != nil || len(title.Text) > 1024 {
			return m, UndoUnavailable("manual_titles")
		}
		if title.Provenance != "manual" {
			return m, UndoUnavailable("manual_provider")
		}
		delta.Text = title.Text
		if state == "preferred" {
			p.Current.Value = title.Text
		}
		if delta.After == "preferred" {
			p.Restore.Value = title.Text
		}
		if state == "retired" || delta.After == "preferred" {
			candidates, err := titleCandidatesOn(ctx, tx, domain.SearchKey(title.Text))
			if err != nil {
				return m, err
			}
			for _, c := range candidates {
				if c.WorkID != p.Target.WorkID {
					return m, UndoUnavailable("duplicate_title")
				}
			}
		}
		switch {
		case delta.After == "absent":
			m.Retire = append(m.Retire, delta.ID)
			delta.After = "retired"
		case state == "retired":
			title.Preferred = delta.After == "preferred"
			m.Add = append(m.Add, title)
		case delta.After == "preferred":
			m.Preferred = &delta.ID
		}
	}
	if m.empty() {
		return m, UndoUnavailable("manual_titles")
	}
	// A titleless edition inherits the work's preferred title. Include
	// the parent revision in the confirmation guard on either transition.
	active := len(current.titles)
	restored := active - len(m.Retire) + len(m.Add)
	p.Current.Kind, p.Restore.Kind = target, target
	if target == "edition" && (active == 0 || restored == 0) {
		var inherited string
		err = tx.QueryRowContext(ctx, `SELECT w.revision,t.text FROM works w JOIN work_titles t ON t.work_id=w.id
 WHERE w.id=? AND t.preferred=1 AND t.retired_at IS NULL`, p.Target.WorkID).Scan(&p.Target.ParentRevision, &inherited)
		if errors.Is(err, sql.ErrNoRows) || len(inherited) > 1024 {
			return m, UndoUnavailable("manual_titles")
		}
		if err != nil {
			return m, err
		}
		if active == 0 {
			p.Current.Value, p.Current.Kind = inherited, "work"
		}
		if restored == 0 {
			p.Restore.Value, p.Restore.Kind = inherited, "work"
		}
	}
	// A change to an alias alone leaves the display title intact.
	if p.Current.Value == "" || p.Restore.Value == "" {
		var preferred string
		query := "SELECT text FROM " + target + "_titles WHERE " + target + "_id=? AND retired_at IS NULL AND preferred=1"
		err = tx.QueryRowContext(ctx, query, id).Scan(&preferred)
		if errors.Is(err, sql.ErrNoRows) || len(preferred) > 1024 {
			return m, UndoUnavailable("manual_titles")
		}
		if err != nil {
			return m, err
		}
		if p.Current.Value == "" {
			p.Current.Value = preferred
		}
		if p.Restore.Value == "" {
			p.Restore.Value = preferred
		}
	}
	return m, nil
}

// Verify the whole target before committing. A silently ignored UPDATE
// or INSERT must roll back the other title transitions and the receipt.
func verifyTitleUndo(ctx context.Context, tx *sql.Tx, current, after catalogState, deltas []TitleDelta, added []TitleInput) error {
	expected := make(map[catalogTitleKey]string, len(current.titles))
	for k, v := range current.titles {
		expected[k] = v
	}
	for _, d := range deltas {
		k := catalogTitleKey{d.Target, d.ID}
		if d.After == "retired" {
			delete(expected, k)
		} else if d.Before != "retired" {
			expected[k] = d.After
		}
	}
	if len(after.titles) != len(expected)+len(added) {
		return ErrUndoStale
	}
	for k, v := range expected {
		if after.titles[k] != v {
			return ErrUndoStale
		}
	}
	pending := append([]TitleInput(nil), added...)
	for k, v := range after.titles {
		if _, ok := expected[k]; ok {
			continue
		}
		var got TitleInput
		got.Preferred = v == "preferred"
		query := "SELECT text,language,kind,provenance FROM " + k.target + "_titles WHERE id=? AND retired_at IS NULL"
		if err := tx.QueryRowContext(ctx, query, k.id).Scan(&got.Text, &got.Language, &got.Kind, &got.Provenance); err != nil {
			return err
		}
		matched := false
		for i, want := range pending {
			if want.Kind == got.Kind && want.Text == got.Text && sameProgressAttr(want.Language, got.Language) && want.Provenance == got.Provenance && want.Preferred == got.Preferred {
				pending = append(pending[:i], pending[i+1:]...)
				matched = true
				break
			}
		}
		if !matched {
			return ErrUndoStale
		}
	}
	return nil
}
