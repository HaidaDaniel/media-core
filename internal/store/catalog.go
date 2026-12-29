package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const MaxCatalogLinks = 16

type CatalogLink struct {
	Kind       string `json:"kind"`
	ExternalID string `json:"external_id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Anchor     bool   `json:"anchor"`
}

func (d *Database) CatalogLinks(ctx context.Context, work string) ([]CatalogLink, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT kind,external_id,title,source_url,is_anchor FROM work_catalog_links WHERE work_id=? ORDER BY is_anchor DESC,kind,external_id`, work)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var links []CatalogLink
	for rows.Next() {
		var item CatalogLink
		if err := rows.Scan(&item.Kind, &item.ExternalID, &item.Title, &item.URL, &item.Anchor); err != nil {
			return nil, err
		}
		links = append(links, item)
	}
	return links, rows.Err()
}

type CatalogChanges struct {
	Titles int64 `json:"titles_added"`
	Links  int64 `json:"links_added"`
	Cover  bool  `json:"cover_saved"`
}

// SaveBookCatalog checks the snapshot again after provider IO. Discovery is
// additive, including on retries. Never resurrect a deliberately retired name.
func (d *Database) SaveBookCatalog(ctx context.Context, work string, revision int64, names []TitleInput, links []CatalogLink, cover *ArtworkInput, now time.Time) (CatalogChanges, error) {
	var result CatalogChanges
	tx, err := d.beginImmediate(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if _, err = requireRevision(tx, ctx, work, revision); err != nil {
		return result, err
	}
	var valid bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM works w JOIN editions e ON w.id=e.work_id
    WHERE w.id=? AND w.archived_at IS NULL AND e.archived_at IS NULL AND e.kind IN ('book','web_novel','light_novel'))`, work).Scan(&valid)
	if err != nil {
		return result, err
	}
	if !valid || len(links) == 0 || !links[0].Anchor {
		return result, ErrWorkNotFound
	}
	var kind, id string
	err = tx.QueryRowContext(ctx, `SELECT kind,external_id FROM work_catalog_links WHERE work_id=? AND is_anchor=1`, work).Scan(&kind, &id)
	if err == nil && (kind != links[0].Kind || id != links[0].ExternalID) {
		return result, ErrRevisionMismatch
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM work_catalog_links WHERE work_id=?", work).Scan(&count); err != nil {
		return result, err
	}
	stamp := instantUTC(now)
	for _, link := range links {
		if count+int(result.Links) >= MaxCatalogLinks {
			break
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO work_catalog_links(work_id,kind,external_id,title,source_url,is_anchor,created_at)
    VALUES(?,?,?,?,?,?,?) ON CONFLICT(work_id,kind,external_id) DO NOTHING`, work, link.Kind, link.ExternalID, link.Title, link.URL, link.Anchor, stamp)
		if err != nil {
			return CatalogChanges{}, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return CatalogChanges{}, err
		}
		result.Links += n
	}
	for _, name := range names {
		if err := validateTitleInput(name); err != nil {
			return CatalogChanges{}, err
		}
		id, err := domain.NewUUID()
		if err != nil {
			return CatalogChanges{}, err
		}
		key := domain.SearchKey(name.Text)
		res, err := tx.ExecContext(ctx, `INSERT INTO work_titles(id,work_id,seq,text,search_key,language,kind,preferred,provenance,created_at)
   SELECT ?,?,(SELECT COALESCE(MAX(seq),0)+1 FROM work_titles WHERE work_id=?),?,?,?,?,0,?,?
   WHERE NOT EXISTS(SELECT 1 FROM work_titles WHERE work_id=? AND search_key=?)`, id, work, work, name.Text, key, name.Language, name.Kind, name.Provenance, stamp, work, key)
		if err != nil {
			return CatalogChanges{}, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return CatalogChanges{}, err
		}
		result.Titles += n
	}
	if cover != nil {
		var has bool
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM work_artwork WHERE work_id=? AND retired_at IS NULL)", work).Scan(&has); err != nil {
			return CatalogChanges{}, err
		}
		if !has {
			in := *cover
			in.WorkID = work
			in.EditionID = nil
			if err = validateArtworkInput(in); err != nil {
				return CatalogChanges{}, err
			}
			if _, err = insertArtwork(ctx, tx, in, now, false); err != nil {
				return CatalogChanges{}, err
			}
			result.Cover = true
		}
	}
	if result.Titles+result.Links > 0 || result.Cover {
		if err = bumpWorkRevision(tx, ctx, work, revision, now); err != nil {
			return CatalogChanges{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return CatalogChanges{}, err
	}
	return result, nil
}
