package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const MaxCatalogLinks = 16

// A link identifies the local source. It does not prove that the remote
// subscription is currently enabled. Only expose active bindings.
type WatchRef struct {
	WorkID        string `json:"work_id"`
	EditionID     string `json:"edition_id"`
	SourceID      string `json:"source_id"`
	WatchID       string `json:"watch_id"`
	PublicationID string `json:"-"`
	LocalName     string `json:"-"`
}

const activeWatchJoin = ` FROM watch_links w
 JOIN content_sources s ON s.id=w.content_source_id AND s.edition_id=w.edition_id
 JOIN editions e ON e.id=w.edition_id AND e.archived_at IS NULL
 JOIN works b ON b.id=e.work_id AND b.archived_at IS NULL
 JOIN import_bindings i ON i.namespace=w.producer AND i.publication_id=w.publication_id
  AND i.edition_id=w.edition_id AND i.state='active'
 WHERE w.producer='release-watcher' AND s.provider='narou' AND w.desired!='detached' `

func (d *Database) WatchRefs(ctx context.Context, work string, watches []string) ([]WatchRef, error) {
	filter, args := " AND e.work_id=?", []any{work}
	if work == "" {
		if len(watches) == 0 {
			return nil, nil
		}
		filter = " AND w.watch_id IN (" + placeholders(len(watches)) + ")"
		args = nil
		for _, id := range watches {
			args = append(args, id)
		}
	}
	rows, err := d.db.QueryContext(ctx, `SELECT e.work_id,e.id,s.external_id,w.watch_id,w.publication_id,
	 COALESCE((SELECT t.text FROM work_titles t WHERE t.work_id=e.work_id AND t.retired_at IS NULL
	 ORDER BY CASE lower(t.language) WHEN 'ru' THEN 0 WHEN 'en' THEN 1 WHEN 'ja-latn' THEN 2 ELSE 3 END,
	 t.preferred DESC,t.seq LIMIT 1),'')`+activeWatchJoin+filter+" ORDER BY e.id,s.external_id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WatchRef
	for rows.Next() {
		var r WatchRef
		if err := rows.Scan(&r.WorkID, &r.EditionID, &r.SourceID, &r.WatchID, &r.PublicationID, &r.LocalName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Card labels are derived locally in a single query per library page.
// They do not participate in the user's editable tags or tag filters.
func (d *Database) CardLabels(ctx context.Context, ids []string) (map[string][]string, error) {
	out := map[string][]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var args []any
	for _, id := range ids {
		args = append(args, id)
	}
	in := " IN (" + placeholders(len(ids)) + ")"
	rows, err := d.db.QueryContext(ctx, `SELECT work_id,kind FROM work_catalog_links WHERE work_id`+in+
		` UNION SELECT e.work_id,'watcher'`+activeWatchJoin+" AND e.work_id"+in+" ORDER BY 1,2", append(args, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, kind string
		if err := rows.Scan(&id, &kind); err != nil {
			return nil, err
		}
		out[id] = append(out[id], kind)
	}
	return out, rows.Err()
}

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
	Titles  int64 `json:"titles_added"`
	Links   int64 `json:"links_added"`
	Cover   bool  `json:"cover_saved"`
	Partial bool  `json:"partial,omitempty"`
}

// SaveBookCatalog checks the snapshot again after provider IO. Discovery is
// additive, including on retries. Never resurrect a deliberately retired name.
func (d *Database) SaveBookCatalog(ctx context.Context, work string, revision int64, names []TitleInput, links []CatalogLink, cover *ArtworkInput, now time.Time) (CatalogChanges, error) {
	return d.SaveDiscovery(ctx, work, revision, names, links, cover, false, now)
}

// SaveDiscovery commits the successful fields together. A failed poster
// fetch is distinct from an explicit skip or a previous selection.
func (d *Database) SaveDiscovery(ctx context.Context, work string, revision int64, names []TitleInput, links []CatalogLink, cover *ArtworkInput, wantCover bool, now time.Time) (CatalogChanges, error) {
	return d.SaveDiscoveryJournaled(ctx, work, revision, names, links, cover, wantCover, now, nil)
}

func (d *Database) SaveDiscoveryJournaled(ctx context.Context, work string, revision int64, names []TitleInput, links []CatalogLink, cover *ArtworkInput, wantCover bool, now time.Time, journal *JournalInput) (CatalogChanges, error) {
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
	before, err := readCatalogState(ctx, tx, work, "", ChangeTitles)
	if err != nil {
		return result, err
	}
	var added []CatalogLink
	var coverID string
	stamp := instantUTC(now)
	for _, link := range links {
		if count+int(result.Links) >= MaxCatalogLinks {
			var exists bool
			if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM work_catalog_links WHERE work_id=? AND kind=? AND external_id=?)", work, link.Kind, link.ExternalID).Scan(&exists); err != nil {
				return CatalogChanges{}, err
			}
			if !exists {
				result.Partial = true
				break
			}
			continue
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
		if n > 0 {
			added = append(added, link)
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
			record, err := insertArtwork(ctx, tx, in, now, false)
			if err != nil {
				return CatalogChanges{}, err
			}
			coverID = record.ID
			result.Cover = true
		}
	}
	result.Partial = result.Partial || (wantCover && !result.Cover)
	if result.Titles+result.Links > 0 || result.Cover {
		if err = bumpWorkRevision(tx, ctx, work, revision, now); err != nil {
			return CatalogChanges{}, err
		}
		after, err := readCatalogState(ctx, tx, work, "", ChangeTitles)
		if err != nil {
			return CatalogChanges{}, err
		}
		seq, err := AppendChange(ctx, tx, now, Change{Operation: CatalogDiscovered, WorkID: work, BeforeRevision: &revision, AfterRevision: revision + 1, BeforeKnown: true, RecordID: coverID, AfterID: coverID, Partial: result.Partial})
		if err != nil {
			return CatalogChanges{}, err
		}
		if err = appendCatalogDetails(ctx, tx, seq, before, after); err != nil {
			return CatalogChanges{}, err
		}
		for _, l := range added {
			var saved int64
			if err = tx.QueryRowContext(ctx, `INSERT INTO discovery_links(seq,work_id,kind,external_id) VALUES(?,?,?,?) RETURNING seq`, seq, work, l.Kind, l.ExternalID).Scan(&saved); err != nil {
				return CatalogChanges{}, err
			}
		}
	}
	if err = artworkReceipt(ctx, tx, now, journal, struct {
		Status string `json:"status"`
		CatalogChanges
	}{"matched", result}); err != nil {
		return CatalogChanges{}, err
	}
	if err = tx.Commit(); err != nil {
		return CatalogChanges{}, err
	}
	return result, nil
}
