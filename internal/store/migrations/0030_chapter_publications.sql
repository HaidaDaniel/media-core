-- NULL identity preserves a pre-0030 import without claiming to know its
-- original input. New imports carry a digest of the numbered output hashes.
ALTER TABLE translation_versions ADD COLUMN import_identity TEXT
 CHECK(import_identity IS NULL OR (origin='imported' AND length(import_identity)=64));
ALTER TABLE translation_versions ADD COLUMN parent_version_id TEXT REFERENCES translation_versions(id);

DROP INDEX translation_versions_identity_idx;
CREATE UNIQUE INDEX translation_versions_identity_idx ON translation_versions
 (edition_id,language,source_id,source_revision,COALESCE(translator_run_id,''),origin,COALESCE(import_identity,''),COALESCE(parent_version_id,''));
CREATE TRIGGER translation_identity_guard BEFORE INSERT ON translation_versions
WHEN (NEW.origin='imported' AND (NEW.translator_run_id IS NOT NULL OR NEW.import_identity IS NULL))
 OR (NEW.parent_version_id IS NOT NULL AND (NEW.origin<>'imported' OR NOT EXISTS (
  SELECT 1 FROM translation_versions p WHERE p.id=NEW.parent_version_id AND p.edition_id=NEW.edition_id
  AND p.language=NEW.language AND p.source_id=NEW.source_id AND p.source_revision=NEW.source_revision)))
 OR EXISTS (SELECT 1 FROM translation_versions WHERE id=NEW.id)
BEGIN SELECT RAISE(ABORT,'invalid translation identity'); END;
CREATE TRIGGER translation_identity_immutable BEFORE UPDATE OF
 id,edition_id,language,source_id,source_revision,origin,translator_run_id,import_identity,parent_version_id ON translation_versions
BEGIN SELECT RAISE(ABORT,'immutable version identity'); END;

-- The head for one (source,key,language) is its highest sequence. Selecting
-- an earlier version again is a new immutable choice with a new predecessor.
CREATE TABLE chapter_publications (
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 previous_seq INTEGER REFERENCES chapter_publications(seq),
 edition_id TEXT NOT NULL REFERENCES editions(id),
 source_id TEXT NOT NULL,
 revision_id TEXT NOT NULL,
 chapter_key TEXT NOT NULL,
 number INTEGER NOT NULL CHECK(number>0),
 language TEXT NOT NULL,
 version_id TEXT NOT NULL,
 source_sha256 TEXT NOT NULL CHECK(length(source_sha256)=64),
 blob_sha256 TEXT NOT NULL CHECK(length(blob_sha256)=64),
 layer TEXT NOT NULL CHECK(layer IN ('machine','imported')),
 actor TEXT NOT NULL CHECK(length(actor) BETWEEN 1 AND 48),
 selected_at TEXT NOT NULL,
 CHECK(previous_seq IS NULL OR previous_seq<seq),
 FOREIGN KEY(source_id,chapter_key) REFERENCES chapter_keys(source_id,chapter_key),
 FOREIGN KEY(source_id,revision_id,number) REFERENCES content_chapters(source_id,revision_id,number),
 FOREIGN KEY(version_id,number) REFERENCES translation_chapters(version_id,number)
) STRICT;
CREATE INDEX chapter_publication_head ON chapter_publications(source_id,chapter_key,language,seq DESC);
CREATE INDEX chapter_publication_version ON chapter_publications(version_id,number);
CREATE TRIGGER chapter_publication_guard BEFORE INSERT ON chapter_publications
WHEN EXISTS(SELECT 1 FROM chapter_publications WHERE seq=NEW.seq)
 OR NEW.previous_seq IS NOT (SELECT MAX(seq) FROM chapter_publications
 WHERE source_id=NEW.source_id AND chapter_key=NEW.chapter_key AND language=NEW.language)
 OR NOT EXISTS (
 SELECT 1 FROM translation_versions v JOIN translation_chapters t ON t.version_id=v.id
 JOIN content_sources s ON s.id=v.source_id AND s.edition_id=v.edition_id
 JOIN content_chapters c ON c.source_id=v.source_id AND c.revision_id=v.source_revision AND c.number=t.number
 JOIN chapter_keys k ON k.source_id=c.source_id AND k.number=c.number
 WHERE v.id=NEW.version_id AND v.edition_id=NEW.edition_id AND v.source_id=NEW.source_id AND v.language=NEW.language
 AND v.origin=NEW.layer AND v.source_revision=NEW.revision_id AND s.current_revision=NEW.revision_id
 AND t.number=NEW.number AND k.chapter_key=NEW.chapter_key AND t.status IN ('draft','approved')
 AND t.source_sha256=c.source_sha256 AND t.source_sha256=NEW.source_sha256 AND t.blob_sha256=NEW.blob_sha256)
BEGIN SELECT RAISE(ABORT,'invalid publication'); END;
CREATE TRIGGER chapter_publication_update BEFORE UPDATE ON chapter_publications
BEGIN SELECT RAISE(ABORT,'immutable publication'); END;
CREATE TRIGGER chapter_publication_delete BEFORE DELETE ON chapter_publications
BEGIN SELECT RAISE(ABORT,'immutable publication'); END;

-- Whole-version approval can still change status and timestamps.
CREATE TRIGGER published_chapter_update BEFORE UPDATE OF version_id,number,source_sha256,blob_sha256 ON translation_chapters
WHEN EXISTS(SELECT 1 FROM chapter_publications
 WHERE (version_id=OLD.version_id AND number=OLD.number) OR (version_id=NEW.version_id AND number=NEW.number))
BEGIN SELECT RAISE(ABORT,'published chapter'); END;
CREATE TRIGGER published_chapter_replace BEFORE INSERT ON translation_chapters
WHEN EXISTS(SELECT 1 FROM chapter_publications WHERE version_id=NEW.version_id AND number=NEW.number)
BEGIN SELECT RAISE(ABORT,'published chapter'); END;
CREATE TRIGGER published_chapter_delete BEFORE DELETE ON translation_chapters
WHEN EXISTS(SELECT 1 FROM chapter_publications WHERE version_id=OLD.version_id AND number=OLD.number)
BEGIN SELECT RAISE(ABORT,'published chapter'); END;
