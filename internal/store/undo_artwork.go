package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type UndoArtwork interface {
	LockSelections() (func(), error)
	VerifySelection(ArtworkRecord) bool
}

type artworkUndoKey struct{}

// Only server-side cache handles can validate an earlier image. A URL,
// preview token or caller-supplied image is never accepted as evidence.
func WithUndoArtwork(ctx context.Context, cache UndoArtwork) context.Context {
	return context.WithValue(ctx, artworkUndoKey{}, cache)
}

type PriorImageUnavailable struct{ PickerPath string }

func (e PriorImageUnavailable) Error() string { return "prior_image_unavailable" }
func (e PriorImageUnavailable) Unwrap() error { return UndoUnavailable("prior_image_unavailable") }

func unavailableCover(t UndoTarget) error {
	if t.EditionID != "" {
		return PriorImageUnavailable{"/editions/" + t.EditionID}
	}
	return PriorImageUnavailable{"/works/" + t.WorkID}
}

func targetArtwork(ctx context.Context, tx *sql.Tx, t UndoTarget) (string, error) {
	var count int
	var id string
	err := tx.QueryRowContext(ctx, `SELECT count(*),coalesce(max(id),'') FROM work_artwork
 WHERE work_id=? AND coalesce(edition_id,'')=? AND retired_at IS NULL`, t.WorkID, t.EditionID).Scan(&count, &id)
	if err != nil {
		return "", err
	}
	if count > 1 {
		return "", ErrUndoStale
	}
	return id, nil
}

func (d *Database) planCoverUndo(ctx context.Context, tx *sql.Tx, p *undoPlan) error {
	cache, ok := ctx.Value(artworkUndoKey{}).(UndoArtwork)
	if !ok {
		return UndoUnavailable("artwork_disabled")
	}
	t := p.Target
	if !changeUUID.MatchString(t.WorkID) || t.EditionID != "" && !changeUUID.MatchString(t.EditionID) {
		return ErrUndoUnsupported
	}
	if err := d.guardUndoTarget(ctx, tx, t); err != nil {
		return err
	}
	if t.EditionID != "" {
		if err := tx.QueryRowContext(ctx, "SELECT revision FROM works WHERE id=?", t.WorkID).Scan(&p.Target.ParentRevision); err != nil {
			return err
		}
	}
	// Never wait for the filesystem lock while holding the SQLite write
	// transaction. A selector may already hold it while awaiting SQLite.
	release, err := cache.LockSelections()
	if err != nil {
		return err
	}
	p.release = release
	id, err := targetArtwork(ctx, tx, t)
	if err != nil {
		return err
	}
	if id != p.Current.ID {
		return ErrUndoStale
	}
	// A later select then retire would otherwise look like the same absence.
	var changed bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM change_log WHERE work_id=? AND coalesce(edition_id,'')=?
 AND seq>? AND (operation IN ('cover_selected','cover_retired') OR operation='catalog_discovered' AND after_id IS NOT NULL))`, t.WorkID, t.EditionID, t.Seq).Scan(&changed)
	if err != nil {
		return err
	}
	if changed {
		return ErrUndoStale
	}
	if p.Operation == CoverSelected {
		if id == "" || p.record != id {
			return ErrUndoUnsupported
		}
	} else if p.record == "" || p.Restore.ID != p.record || id != "" {
		return ErrUndoUnsupported
	}
	var prior ArtworkRecord
	p.Correction = CoverRetired
	if p.Restore.ID != "" {
		prior, err = scanArtwork(tx.QueryRowContext(ctx, "SELECT "+artworkColumns+` FROM work_artwork
 WHERE id=? AND work_id=? AND coalesce(edition_id,'')=? AND retired_at IS NOT NULL`, p.Restore.ID, t.WorkID, t.EditionID).Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return unavailableCover(t)
		}
		if err != nil {
			return err
		}
		if !cache.VerifySelection(prior) {
			return unavailableCover(t)
		}
		p.Correction = CoverSelected
	}
	p.write = func(now time.Time, _ JournalInput) (Change, error) {
		if id != "" {
			stamp := instantUTC(now)
			var retired string
			if err := tx.QueryRowContext(ctx, `UPDATE work_artwork SET retired_at=?,updated_at=? WHERE id=? AND retired_at IS NULL RETURNING id`, stamp, stamp, id).Scan(&retired); err != nil {
				return Change{}, err
			}
		}
		change := Change{Operation: p.Correction, RecordID: id, BeforeID: id, BeforeRevision: &t.Revision, AfterRevision: t.Revision, BeforeKnown: true}
		if prior.ID != "" {
			input := ArtworkInput{WorkID: prior.WorkID, EditionID: prior.EditionID, Provider: prior.Provider, ExternalID: prior.ExternalID, Title: prior.Title, SourceURL: prior.SourceURL, AttributionURL: prior.AttributionURL, Kind: prior.Kind, LocalRef: prior.LocalRef, MIMEType: prior.MIMEType, ByteSize: prior.ByteSize, Provenance: prior.Provenance}
			if err := validateArtworkInput(input); err != nil {
				return Change{}, unavailableCover(t)
			}
			row, err := insertArtwork(ctx, tx, input, now, prior.SelectedByUser)
			if err != nil {
				return Change{}, err
			}
			change.AfterID, change.RecordID = row.ID, row.ID
		}
		active, err := targetArtwork(ctx, tx, t)
		if err != nil {
			return Change{}, err
		}
		if active != change.AfterID {
			return Change{}, ErrUndoStale
		}
		return change, nil
	}
	return nil
}
