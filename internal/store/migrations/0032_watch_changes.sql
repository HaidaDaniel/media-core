-- Group a local command with its replies across connection and process
-- boundaries. An unacknowledged intent is not proof of remote success.
CREATE TABLE watch_changes (
 seq INTEGER PRIMARY KEY REFERENCES change_log(seq),
 source_id TEXT NOT NULL REFERENCES content_sources(id),
 intent_seq INTEGER REFERENCES watch_changes(seq) CHECK(intent_seq<seq),
 producer TEXT NOT NULL,
 watch_id TEXT,
 publication_id TEXT,
 remote_source_id TEXT,
 link_revision INTEGER NOT NULL CHECK(link_revision>=0),
 action TEXT NOT NULL CHECK(action IN ('confirm','pause','resume','interval','scan','disconnect','reconnect')),
 stage TEXT NOT NULL CHECK(stage IN ('pending','uncertain','confirmed','reconciled','rejected','unverified','local')),
 desired TEXT CHECK(desired IN ('active','paused','detached')),
 observed TEXT CHECK(observed IN ('unknown','active','paused','removed','unavailable')),
 interval_seconds INTEGER CHECK(interval_seconds>=60),
 scan_result TEXT CHECK(scan_result IN ('ok','baseline','unchanged','limited','failed','unknown')),
 CHECK((action='interval')=(interval_seconds IS NOT NULL)),
 CHECK(action='confirm' OR (watch_id IS NOT NULL AND publication_id IS NOT NULL AND remote_source_id IS NOT NULL)),
 CHECK(intent_seq IS NULL OR stage NOT IN ('pending','local'))
) STRICT, WITHOUT ROWID;
CREATE INDEX watch_changes_identity ON watch_changes(producer,watch_id,action,seq DESC);
CREATE INDEX watch_changes_source ON watch_changes(source_id,seq DESC);
CREATE UNIQUE INDEX watch_changes_answer ON watch_changes(intent_seq) WHERE stage IN ('confirmed','reconciled','rejected','unverified');
CREATE UNIQUE INDEX watch_changes_uncertain ON watch_changes(intent_seq) WHERE stage='uncertain';
CREATE TRIGGER watch_changes_validate BEFORE INSERT ON watch_changes
WHEN EXISTS(SELECT 1 FROM watch_changes WHERE seq=NEW.seq)
 OR EXISTS(SELECT 1 FROM watch_changes old WHERE old.intent_seq=NEW.intent_seq
 AND (old.stage='uncertain')=(NEW.stage='uncertain'))
 OR NOT EXISTS(SELECT 1 FROM change_log c JOIN content_sources s ON s.edition_id=c.edition_id
 WHERE c.seq=NEW.seq AND c.operation='watch_changed' AND s.id=NEW.source_id)
 OR (NEW.intent_seq IS NOT NULL AND NOT EXISTS(
 SELECT 1 FROM watch_changes i WHERE i.seq=NEW.intent_seq AND i.stage='pending'
 AND i.source_id=NEW.source_id AND i.action=NEW.action AND i.producer=NEW.producer
 AND (i.watch_id IS NULL OR i.watch_id=NEW.watch_id)
 AND (i.publication_id IS NULL OR i.publication_id=NEW.publication_id)
 AND (i.remote_source_id IS NULL OR i.remote_source_id=NEW.remote_source_id)
 AND i.interval_seconds IS NEW.interval_seconds))
BEGIN SELECT RAISE(ABORT,'invalid watch detail'); END;
CREATE TRIGGER watch_changes_update BEFORE UPDATE ON watch_changes
BEGIN SELECT RAISE(ABORT,'immutable watch change'); END;
CREATE TRIGGER watch_changes_delete BEFORE DELETE ON watch_changes
BEGIN SELECT RAISE(ABORT,'immutable watch change'); END;

-- A later opposite decision, new schedule, or detach supersedes the
-- corresponding earlier intent. History itself stays immutable.
CREATE VIEW unresolved_watch_changes AS
 SELECT i.*,EXISTS(SELECT 1 FROM watch_changes x WHERE x.intent_seq=i.seq AND x.stage='uncertain') AS lost
 FROM watch_changes i WHERE i.stage='pending'
 AND NOT EXISTS(SELECT 1 FROM watch_changes x WHERE x.intent_seq=i.seq AND x.stage IN ('confirmed','reconciled','rejected','unverified'))
 AND NOT EXISTS(SELECT 1 FROM watch_changes n WHERE n.source_id=i.source_id AND n.seq>i.seq AND n.intent_seq IS NULL
  AND (n.action IN ('disconnect','reconnect') OR n.action=i.action OR
       (n.action IN ('pause','resume') AND i.action IN ('pause','resume'))));
