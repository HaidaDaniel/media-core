package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const (
	ChangeTitles     ChangeOperation = "titles_changed"
	ChangeMetadata   ChangeOperation = "metadata_changed"
	ChangeArchived   ChangeOperation = "archived"
	ChangeUnarchived ChangeOperation = "unarchived"
)

type catalogTitleKey struct{ target, id string }
type catalogState struct {
	workID, editionID               string
	archived, kind, language, label sql.NullString
	titles                          map[catalogTitleKey]string
}

// readCatalogState reads only the affected scope on the caller's transaction.
// A combined creation has both sets of titles and a single parent event.
func readCatalogState(ctx context.Context, tx *sql.Tx, workID, editionID string, op ChangeOperation) (catalogState, error) {
	s := catalogState{workID: workID, editionID: editionID}
	var err error
	if editionID != "" {
		err = tx.QueryRowContext(ctx, "SELECT work_id,archived_at,kind,language,other_label FROM editions WHERE id=?", editionID).Scan(&s.workID, &s.archived, &s.kind, &s.language, &s.label)
	} else {
		err = tx.QueryRowContext(ctx, "SELECT archived_at FROM works WHERE id=?", workID).Scan(&s.archived)
	}
	if err != nil {
		return catalogState{}, fmt.Errorf("store: read catalog state: %w", err)
	}
	if op == ChangeTitles || op == ChangeEntryCreated || op == ChangeEditionAdded {
		s.titles = make(map[catalogTitleKey]string)
		if editionID == "" || op == ChangeEntryCreated {
			if err := s.loadActive(ctx, tx, "work", s.workID); err != nil {
				return catalogState{}, err
			}
		}
		if editionID != "" {
			if err := s.loadActive(ctx, tx, "edition", editionID); err != nil {
				return catalogState{}, err
			}
		}
	}
	return s, nil
}

func (s *catalogState) loadActive(ctx context.Context, tx *sql.Tx, target, id string) error {
	query := "SELECT id,preferred FROM work_titles WHERE work_id=? AND retired_at IS NULL"
	if target == "edition" {
		query = "SELECT id,preferred FROM edition_titles WHERE edition_id=? AND retired_at IS NULL"
	}
	rows, err := tx.QueryContext(ctx, query, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var title string
		var preferred bool
		if err := rows.Scan(&title, &preferred); err != nil {
			return err
		}
		state := "active"
		if preferred {
			state = "preferred"
		}
		s.titles[catalogTitleKey{target, title}] = state
	}
	return rows.Err()
}

func archiveOperation(archived bool) ChangeOperation {
	if archived {
		return ChangeArchived
	}
	return ChangeUnarchived
}

// Catalog creation records the work revision, even for a new edition.
// Corrections record the revision of the edited work or edition.
func appendCatalog(ctx context.Context, tx *sql.Tx, now time.Time, event Change, before catalogState) error {
	after, err := readCatalogState(ctx, tx, event.WorkID, event.EditionID, event.Operation)
	if err != nil {
		return err
	}
	event.WorkID = after.workID
	event.BeforeKnown = true
	seq, err := AppendChange(ctx, tx, now, event)
	if err != nil {
		return err
	}
	return appendCatalogDetails(ctx, tx, seq, before, after)
}

func appendCatalogDetails(ctx context.Context, tx *sql.Tx, seq int64, before, after catalogState) error {
	var saved int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO catalog_changes
 (seq,before_archived_at,after_archived_at,before_kind,after_kind,before_language,after_language,before_label,after_label)
 VALUES(?,?,?,?,?,?,?,?,?) RETURNING seq`, seq, before.archived, after.archived, before.kind, after.kind, before.language, after.language, before.label, after.label).Scan(&saved); err != nil {
		return fmt.Errorf("store: append catalog detail: %w", err)
	}
	record := func(k catalogTitleKey, from, to string) error {
		return tx.QueryRowContext(ctx, `INSERT INTO catalog_title_changes(seq,target,title_id,before_state,after_state) VALUES(?,?,?,?,?) RETURNING seq`, seq, k.target, k.id, from, to).Scan(&saved)
	}
	for k, from := range before.titles {
		to, ok := after.titles[k]
		if !ok {
			to = "retired"
		}
		if from != to {
			if err := record(k, from, to); err != nil {
				return err
			}
		}
	}
	for k, to := range after.titles {
		if _, ok := before.titles[k]; !ok {
			if err := record(k, "absent", to); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s catalogState) changed(ctx context.Context, tx *sql.Tx, now time.Time, op ChangeOperation, revision int64) error {
	return appendCatalog(ctx, tx, now, Change{Operation: op, WorkID: s.workID, EditionID: s.editionID, BeforeRevision: &revision, AfterRevision: revision + 1}, s)
}
