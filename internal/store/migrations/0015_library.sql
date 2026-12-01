-- 0015: unified media library content inventory.
--
-- A content source binds one external publication identity (e.g. narou:n2166fe)
-- explicitly to one edition. Source revisions are immutable, content-addressed
-- snapshots; chapter bytes live in the library filesystem blob store and are
-- referenced by hash so unchanged chapters are never duplicated across
-- revisions. Translation versions are append-only and reference the exact
-- source revision they translate. Chapter bodies never enter SQLite.

CREATE TABLE content_sources (
  id               TEXT PRIMARY KEY,
  provider         TEXT NOT NULL,
  external_id      TEXT NOT NULL,
  edition_id       TEXT NOT NULL REFERENCES editions(id),
  language         TEXT NOT NULL,
  title            TEXT NOT NULL,
  current_revision TEXT,
  created_at       TEXT NOT NULL,
  updated_at       TEXT NOT NULL,
  UNIQUE (provider, external_id)
);

CREATE INDEX content_sources_edition_idx ON content_sources (edition_id);

CREATE TABLE content_revisions (
  source_id        TEXT NOT NULL REFERENCES content_sources(id),
  revision_id      TEXT NOT NULL,
  inventory_sha256 TEXT NOT NULL,
  chapter_count    INTEGER NOT NULL CHECK (chapter_count > 0),
  inventory_json   TEXT NOT NULL,
  provenance_json  TEXT NOT NULL,
  published_at     TEXT NOT NULL,
  PRIMARY KEY (source_id, revision_id)
);

CREATE TABLE content_chapters (
  source_id     TEXT NOT NULL,
  revision_id   TEXT NOT NULL,
  number        INTEGER NOT NULL CHECK (number > 0),
  filename      TEXT NOT NULL,
  source_sha256 TEXT NOT NULL,
  title         TEXT,
  PRIMARY KEY (source_id, revision_id, number),
  FOREIGN KEY (source_id, revision_id)
    REFERENCES content_revisions (source_id, revision_id)
);

-- Source revisions and their chapter rows are immutable: corrections are new
-- revisions, never in-place edits or deletions.
CREATE TRIGGER content_revisions_no_update BEFORE UPDATE ON content_revisions
BEGIN SELECT RAISE(ABORT, 'content revisions are immutable'); END;
CREATE TRIGGER content_revisions_no_delete BEFORE DELETE ON content_revisions
BEGIN SELECT RAISE(ABORT, 'content revisions are immutable'); END;
CREATE TRIGGER content_chapters_no_update BEFORE UPDATE ON content_chapters
BEGIN SELECT RAISE(ABORT, 'content chapters are immutable'); END;
CREATE TRIGGER content_chapters_no_delete BEFORE DELETE ON content_chapters
BEGIN SELECT RAISE(ABORT, 'content chapters are immutable'); END;

CREATE TABLE translation_versions (
  id                TEXT PRIMARY KEY,
  edition_id        TEXT NOT NULL REFERENCES editions(id),
  language          TEXT NOT NULL,
  source_id         TEXT NOT NULL REFERENCES content_sources(id),
  source_revision   TEXT NOT NULL,
  translator_run_id TEXT,
  status            TEXT NOT NULL CHECK (status IN ('draft', 'approved', 'published')),
  created_at        TEXT NOT NULL,
  updated_at        TEXT NOT NULL,
  finalized_at      TEXT,
  FOREIGN KEY (source_id, source_revision)
    REFERENCES content_revisions (source_id, revision_id)
);

CREATE INDEX translation_versions_edition_idx ON translation_versions (edition_id, language);

CREATE TABLE translation_chapters (
  version_id    TEXT NOT NULL REFERENCES translation_versions(id),
  number        INTEGER NOT NULL CHECK (number > 0),
  source_sha256 TEXT NOT NULL,
  blob_sha256   TEXT NOT NULL,
  status        TEXT NOT NULL CHECK (status IN ('draft', 'approved', 'stale')),
  updated_at    TEXT NOT NULL,
  PRIMARY KEY (version_id, number)
);
