-- Unbound producer evidence belongs to the library before it has a work.
-- Bindings and imports have immutable row IDs, no entity revision.
ALTER TABLE change_log ALTER COLUMN work_id DROP NOT NULL;
ALTER TABLE change_log ALTER COLUMN after_revision DROP NOT NULL;

CREATE TRIGGER change_log_scope BEFORE INSERT ON change_log
WHEN (NEW.work_id IS NULL AND (NEW.operation<>'release_imported' OR NEW.edition_id IS NOT NULL))
 OR (NEW.after_revision IS NULL AND NEW.operation NOT IN ('release_imported','release_bound','release_rebound','release_revoked','relation_replaced','origin_replaced'))
BEGIN SELECT RAISE(ABORT,'incomplete change scope'); END;

CREATE TABLE link_changes (
 seq INTEGER PRIMARY KEY REFERENCES change_log(seq),
 other_work_id TEXT REFERENCES works(id),
 other_edition_id TEXT REFERENCES editions(id),
 before_state TEXT NOT NULL CHECK(before_state IN ('absent','active','proposed','confirmed')),
 after_state TEXT NOT NULL CHECK(after_state IN ('active','proposed','confirmed','revoked','retired','pending','bound')),
 reason TEXT NOT NULL CHECK(reason IN ('external_evidence','cross_entity','retained_history')),
 correction TEXT NOT NULL CHECK(correction IN ('none','revoke','rebind','retire','bind')),
 CHECK(other_edition_id IS NULL OR other_work_id IS NOT NULL)
) STRICT;
CREATE INDEX link_changes_work ON link_changes(other_work_id,seq DESC);
CREATE INDEX link_changes_edition ON link_changes(other_edition_id,seq DESC);
CREATE TRIGGER link_changes_validate BEFORE INSERT ON link_changes
WHEN EXISTS(SELECT 1 FROM link_changes WHERE seq=NEW.seq)
 OR (NEW.other_edition_id IS NOT NULL AND NOT EXISTS(
 SELECT 1 FROM editions WHERE id=NEW.other_edition_id AND work_id=NEW.other_work_id))
BEGIN SELECT RAISE(ABORT,'invalid link detail'); END;
CREATE TRIGGER link_changes_update BEFORE UPDATE ON link_changes
BEGIN SELECT RAISE(ABORT,'immutable link history'); END;
CREATE TRIGGER link_changes_delete BEFORE DELETE ON link_changes
BEGIN SELECT RAISE(ABORT,'immutable link history'); END;

-- Use EXISTS with this view for timeline filters. An edge can join two
-- editions of the same work, but that work should see one event.
CREATE VIEW change_targets AS
 SELECT seq,work_id,edition_id FROM change_log WHERE work_id IS NOT NULL
 UNION ALL
 SELECT seq,other_work_id,other_edition_id FROM link_changes WHERE other_work_id IS NOT NULL;
