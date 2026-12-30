-- Keep the user's observation timeline and request journal independent.
-- A missing sequence before upgrade does not imply that no work took place.
CREATE TABLE change_log (
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 format INTEGER NOT NULL CHECK(format=1),
 recorded_at TEXT NOT NULL CHECK(length(recorded_at)=24 AND recorded_at GLOB '*Z'),
 channel TEXT NOT NULL CHECK(channel IN ('web','mcp_http','mcp_stdio','machine_api','cli','runtime','unknown')),
 actor TEXT NOT NULL CHECK(length(actor) BETWEEN 1 AND 48),
 origin TEXT NOT NULL CHECK(origin IN ('command','automation','import','unknown')),
 request_id TEXT NOT NULL CHECK(length(request_id)=26),
 group_id TEXT NOT NULL CHECK(length(group_id)=26),
 part INTEGER NOT NULL CHECK(part > 0),
 operation TEXT NOT NULL CHECK(length(operation) BETWEEN 1 AND 48),
 work_id TEXT NOT NULL REFERENCES works(id),
 edition_id TEXT REFERENCES editions(id),
 before_revision INTEGER CHECK(before_revision >= 0),
 after_revision INTEGER NOT NULL CHECK(after_revision >= 0),
 record_id TEXT CHECK(length(record_id)=36),
 before_known INTEGER NOT NULL CHECK(before_known IN (0,1)),
 before_id TEXT CHECK(before_known=1 AND length(before_id)=36 OR before_id IS NULL),
 after_id TEXT CHECK(length(after_id)=36),
 outcome TEXT NOT NULL CHECK(outcome IN ('applied','partial','uncertain')),
 undo TEXT NOT NULL CHECK(undo IN ('unavailable','candidate','external','reversal')),
 reverses_seq INTEGER UNIQUE REFERENCES change_log(seq),
 UNIQUE(request_id,part),
 CHECK(reverses_seq IS NULL OR reverses_seq < seq),
 CHECK((undo='reversal')=(reverses_seq IS NOT NULL))
) STRICT;

-- seq is the rowid, so an unfiltered descending scan uses the primary key.
CREATE INDEX change_log_work ON change_log(work_id,seq DESC);
CREATE INDEX change_log_edition ON change_log(edition_id,seq DESC);
CREATE INDEX change_log_group ON change_log(group_id,seq DESC);

CREATE TRIGGER change_log_no_update BEFORE UPDATE ON change_log
BEGIN SELECT RAISE(ABORT,'immutable change'); END;
CREATE TRIGGER change_log_no_delete BEFORE DELETE ON change_log
BEGIN SELECT RAISE(ABORT,'immutable change'); END;

-- REPLACE can otherwise bypass delete triggers with recursive triggers off.
CREATE TRIGGER change_log_validate BEFORE INSERT ON change_log
WHEN (NEW.edition_id IS NOT NULL AND NOT EXISTS(
  SELECT 1 FROM editions WHERE id=NEW.edition_id AND work_id=NEW.work_id))
 OR EXISTS(SELECT 1 FROM change_log WHERE seq=NEW.seq
           OR (request_id=NEW.request_id AND part=NEW.part)
           OR reverses_seq=NEW.reverses_seq)
 OR (NEW.reverses_seq IS NOT NULL AND NOT EXISTS(
  SELECT 1 FROM change_log WHERE seq=NEW.reverses_seq
    AND work_id=NEW.work_id AND edition_id IS NEW.edition_id))
BEGIN SELECT RAISE(ABORT,'invalid change target or duplicate part'); END;
