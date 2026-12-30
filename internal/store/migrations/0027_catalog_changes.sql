-- Mutable flags need a historical value. Retained title rows carry their
-- text and provenance, so only changed IDs and states are needed here.
CREATE TABLE catalog_changes (
 seq INTEGER PRIMARY KEY REFERENCES change_log(seq),
 before_archived_at TEXT,
 after_archived_at TEXT,
 before_kind TEXT,
 after_kind TEXT,
 before_language TEXT,
 after_language TEXT,
 before_label TEXT,
 after_label TEXT
) STRICT;

CREATE TABLE catalog_title_changes (
 seq INTEGER NOT NULL REFERENCES catalog_changes(seq),
 target TEXT NOT NULL CHECK(target IN ('work','edition')),
 title_id TEXT NOT NULL,
 before_state TEXT NOT NULL CHECK(before_state IN ('absent','active','preferred')),
 after_state TEXT NOT NULL CHECK(after_state IN ('retired','active','preferred')),
 CHECK(before_state<>after_state),
 PRIMARY KEY(seq,target,title_id)
) STRICT, WITHOUT ROWID;

CREATE TRIGGER catalog_changes_update BEFORE UPDATE ON catalog_changes
BEGIN SELECT RAISE(ABORT,'immutable catalog history'); END;
CREATE TRIGGER catalog_changes_delete BEFORE DELETE ON catalog_changes
BEGIN SELECT RAISE(ABORT,'immutable catalog history'); END;
CREATE TRIGGER catalog_changes_replace BEFORE INSERT ON catalog_changes
WHEN EXISTS(SELECT 1 FROM catalog_changes WHERE seq=NEW.seq)
BEGIN SELECT RAISE(ABORT,'duplicate catalog history'); END;
CREATE TRIGGER catalog_titles_update BEFORE UPDATE ON catalog_title_changes
BEGIN SELECT RAISE(ABORT,'immutable title history'); END;
CREATE TRIGGER catalog_titles_delete BEFORE DELETE ON catalog_title_changes
BEGIN SELECT RAISE(ABORT,'immutable title history'); END;
CREATE TRIGGER catalog_titles_replace BEFORE INSERT ON catalog_title_changes
WHEN EXISTS(SELECT 1 FROM catalog_title_changes WHERE seq=NEW.seq AND target=NEW.target AND title_id=NEW.title_id)
BEGIN SELECT RAISE(ABORT,'duplicate title history'); END;
