-- A job has several immutable observations. Only a revision pointer or a
-- chapter selection attests to local publication. No paths or diagnostics.
CREATE TABLE content_changes (
 seq INTEGER PRIMARY KEY REFERENCES change_log(seq),
 source_id TEXT NOT NULL REFERENCES content_sources(id),
 stage TEXT NOT NULL CHECK(stage IN (
 'bound','metadata','url','policy','revision','import','rollback',
 'queued','promoted','reset','started','failed','completed','interrupted',
 'superseded','reconciled','reported','staging_failed',
 'draft','imported_draft','chapter','approved','selected')),
 reason TEXT NOT NULL CHECK(reason IN ('storage','external','retained_history')),
 language TEXT CHECK(length(language) BETWEEN 2 AND 35),
 previous_revision TEXT CHECK(length(previous_revision)=64),
 revision TEXT CHECK(length(revision)=64),
 item_count INTEGER NOT NULL CHECK(item_count BETWEEN 0 AND 2147483647),
 number INTEGER CHECK(number>0),
 version_id TEXT REFERENCES translation_versions(id),
 selection_seq INTEGER REFERENCES chapter_publications(seq),
 job_id TEXT REFERENCES download_jobs(id),
 job_status TEXT CHECK(job_status IN ('queued','completed','failed')),
 run_id TEXT REFERENCES acquisition_runs(id),
 attempt INTEGER CHECK(attempt>0),
 mode TEXT CHECK(mode IN ('manual','automatic')),
 enabled INTEGER CHECK(enabled IN (0,1)),
 CHECK((job_id IS NULL)=(job_status IS NULL)),
 CHECK((run_id IS NULL)=(attempt IS NULL)),
 CHECK((stage='policy')=(mode IS NOT NULL) AND (mode IS NULL)=(enabled IS NULL)),
 CHECK((stage='selected')=(selection_seq IS NOT NULL))
) STRICT, WITHOUT ROWID;
CREATE INDEX content_changes_job ON content_changes(job_id,seq) WHERE job_id IS NOT NULL;
CREATE INDEX content_changes_source ON content_changes(source_id,seq);
CREATE TRIGGER content_changes_validate BEFORE INSERT ON content_changes
WHEN EXISTS(SELECT 1 FROM content_changes WHERE seq=NEW.seq)
 OR NOT EXISTS(SELECT 1 FROM content_sources s JOIN change_log l ON s.edition_id=l.edition_id
   WHERE s.id=NEW.source_id AND l.seq=NEW.seq)
BEGIN SELECT RAISE(ABORT,'invalid content change'); END;
CREATE TRIGGER content_changes_no_update BEFORE UPDATE ON content_changes
BEGIN SELECT RAISE(ABORT,'immutable content history'); END;
CREATE TRIGGER content_changes_no_delete BEFORE DELETE ON content_changes
BEGIN SELECT RAISE(ABORT,'immutable content history'); END;
