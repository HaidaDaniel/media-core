-- Identify only links actually inserted by this lookup. Keep the source
-- URL and title on the catalog record, never in change summaries.
CREATE TABLE discovery_links (
 seq INTEGER NOT NULL REFERENCES catalog_changes(seq),
 work_id TEXT NOT NULL,
 kind TEXT NOT NULL,
 external_id TEXT NOT NULL CHECK(length(external_id) BETWEEN 1 AND 12),
 FOREIGN KEY(work_id,kind,external_id) REFERENCES work_catalog_links(work_id,kind,external_id),
 PRIMARY KEY(seq,kind,external_id)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER discovery_links_validate BEFORE INSERT ON discovery_links
WHEN NOT EXISTS(SELECT 1 FROM change_log WHERE seq=NEW.seq AND work_id=NEW.work_id AND operation='catalog_discovered')
 OR EXISTS(SELECT 1 FROM discovery_links WHERE seq=NEW.seq AND kind=NEW.kind AND external_id=NEW.external_id)
BEGIN SELECT RAISE(ABORT,'invalid discovery detail'); END;
CREATE TRIGGER discovery_links_update BEFORE UPDATE ON discovery_links
BEGIN SELECT RAISE(ABORT,'immutable discovery history'); END;
CREATE TRIGGER discovery_links_delete BEFORE DELETE ON discovery_links
BEGIN SELECT RAISE(ABORT,'immutable discovery history'); END;
