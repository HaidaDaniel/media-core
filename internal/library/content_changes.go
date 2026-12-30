package library

import (
	"context"
	"database/sql"
	"regexp"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// Only internal identifiers and controlled values enter the history.
// Neither a filename nor a caller's provenance is evidence of an import.
type contentChange struct {
	operation                                                    store.ChangeOperation
	source, stage, reason, language, previous, revision, version string
	count, number                                                int
	selection                                                    int64
	job, status, run                                             string
	attempt                                                      int
	mode                                                         string
	enabled                                                      *bool
	partial                                                      bool
}

var historyLanguage = regexp.MustCompile("^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}$")

func logContent(ctx context.Context, tx *sql.Tx, c contentChange) error {
	var work, edition, lang string
	var rev int64
	if err := tx.QueryRowContext(ctx, `SELECT e.work_id,e.id,e.revision,s.language
 FROM content_sources s JOIN editions e ON s.edition_id=e.id WHERE s.id=?`, c.source).Scan(&work, &edition, &rev, &lang); err != nil {
		return err
	}
	if c.language == "" {
		c.language = lang
	}
	if !historyLanguage.MatchString(c.language) {
		c.language = ""
	}
	if !validSHA(c.previous) {
		c.previous = ""
	}
	if !validSHA(c.revision) {
		c.revision = ""
	}
	seq, err := store.AppendChange(ctx, tx, time.Now(), store.Change{Operation: c.operation, WorkID: work, EditionID: edition, BeforeRevision: &rev, AfterRevision: rev, Partial: c.partial})
	if err != nil {
		return err
	}
	return tx.QueryRowContext(ctx, `INSERT INTO content_changes(seq,source_id,stage,reason,language,previous_revision,revision,item_count,number,version_id,selection_seq,job_id,job_status,run_id,attempt,mode,enabled)
 VALUES(?,?,?,?,NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),?,NULLIF(?,0),NULLIF(?,''),NULLIF(?,0),NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),NULLIF(?,0),NULLIF(?,''),?) RETURNING seq`,
		seq, c.source, c.stage, c.reason, c.language, c.previous, c.revision, min(c.count, 2147483647), c.number, c.version, c.selection, c.job, c.status, c.run, c.attempt, c.mode, c.enabled).Scan(&seq)
}

func logSource(ctx context.Context, tx *sql.Tx, source, stage string) error {
	return logContent(ctx, tx, contentChange{operation: store.SourceChanged, source: source, stage: stage, reason: "retained_history"})
}

// The CLI also uses import origin for acquisitions. Only the named
// inbox entry points can identify an inbox publication.
type inboxChangeKey struct{}

func inboxContext(ctx context.Context) context.Context {
	return context.WithValue(domain.AsImport(ctx), inboxChangeKey{}, true)
}

func logRevision(ctx context.Context, tx *sql.Tx, source, previous, revision, stage string) error {
	if previous == revision {
		return nil
	}
	if stage == "revision" && ctx.Value(inboxChangeKey{}) == true {
		stage = "import"
	}
	var count int
	var language string
	if err := tx.QueryRowContext(ctx, "SELECT chapter_count,coalesce(json_extract(inventory_json,'$.language'),'') FROM content_revisions WHERE source_id=? AND revision_id=?", source, revision).Scan(&count, &language); err != nil {
		return err
	}
	return logContent(ctx, tx, contentChange{operation: store.RevisionChanged, language: language, source: source, stage: stage, previous: previous, revision: revision, count: count, reason: "storage"})
}

func logTranslation(ctx context.Context, tx *sql.Tx, version, stage string, number int, selection int64) error {
	c := contentChange{operation: store.TranslationChanged, version: version, stage: stage, number: number, selection: selection, reason: "storage", count: 1}
	if err := tx.QueryRowContext(ctx, `SELECT source_id,language,source_revision FROM translation_versions WHERE id=?`, version).Scan(&c.source, &c.language, &c.revision); err != nil {
		return err
	}
	if number == 0 {
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM translation_chapters WHERE version_id=?", version).Scan(&c.count); err != nil {
			return err
		}
	}
	return logContent(ctx, tx, c)
}

func logPolicy(ctx context.Context, tx *sql.Tx, res sql.Result, provider, external string) error {
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	var enabled bool
	c := contentChange{operation: store.AcquisitionPolicyChanged, stage: "policy", reason: "external", enabled: &enabled}
	if err := tx.QueryRowContext(ctx, `SELECT s.id,p.mode,p.enabled FROM acquisition_policies p
 JOIN content_sources s ON s.provider=p.provider AND s.external_id=p.source_id
 WHERE p.provider=? AND p.source_id=?`, provider, external).Scan(&c.source, &c.mode, &enabled); err != nil {
		return err
	}
	return logContent(ctx, tx, c)
}

// Resolve both statuses under the write lock. A failed attempt can leave
// the job queued. A reported result need not correspond to local content.
func logJob(ctx context.Context, tx *sql.Tx, job, run, stage string) error {
	c := contentChange{operation: store.DownloadChanged, job: job, run: run, reason: "external", stage: stage}
	var runStatus string
	if err := tx.QueryRowContext(ctx, `SELECT s.id,j.status,COALESCE(r.status,''),COALESCE(r.attempt,0),
 coalesce(json_array_length(j.missing_chapters_json),0)+coalesce(json_array_length(j.refresh_chapters_json),0)+coalesce(json_array_length(j.remove_chapters_json),0),
 COALESCE(cr.revision_id,'')
 FROM download_jobs j JOIN content_sources s ON s.provider=j.provider AND s.external_id=j.source_id
 LEFT JOIN acquisition_runs r ON r.job_id=j.id AND r.id=?
 LEFT JOIN content_revisions cr ON cr.source_id=s.id AND cr.revision_id=j.published_revision
 WHERE j.id=? AND (?='' OR r.id IS NOT NULL)`, run, job, run).Scan(&c.source, &c.status, &runStatus, &c.attempt, &c.count, &c.revision); err != nil {
		return err
	}
	if stage == "finished" {
		c.stage = runStatus
	}
	c.partial = c.status == "failed" || runStatus == "interrupted" || runStatus == "failed"
	return logContent(ctx, tx, c)
}
