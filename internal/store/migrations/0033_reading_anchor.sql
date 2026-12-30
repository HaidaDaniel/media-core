-- Keep the latest location for each original and each pinned publication.
-- The largest position revision is the edition's cross-device resume point.
CREATE TABLE reading_anchors (
 edition_id TEXT NOT NULL REFERENCES editions(id),
 source_id TEXT NOT NULL,
 selection INTEGER NOT NULL CHECK(selection>=0),
 revision INTEGER NOT NULL CHECK(revision>0),
 content_revision TEXT NOT NULL,
 chapter_key TEXT NOT NULL,
 number INTEGER NOT NULL,
 text_sha256 TEXT NOT NULL CHECK(length(text_sha256)=64),
 paragraph INTEGER NOT NULL CHECK(paragraph>=0),
 offset INTEGER NOT NULL CHECK(offset>=0),
 PRIMARY KEY(edition_id,source_id,selection),
 UNIQUE(edition_id,revision),
 FOREIGN KEY(source_id,chapter_key) REFERENCES chapter_keys(source_id,chapter_key),
 FOREIGN KEY(source_id,content_revision,number) REFERENCES content_chapters(source_id,revision_id,number)
) STRICT;
CREATE TABLE completed_chapters (
 edition_id TEXT NOT NULL REFERENCES editions(id),
 source_id TEXT NOT NULL,
 chapter_key TEXT NOT NULL,
 completed_at TEXT NOT NULL,
 PRIMARY KEY(edition_id,source_id,chapter_key),
 FOREIGN KEY(source_id,chapter_key) REFERENCES chapter_keys(source_id,chapter_key)
) STRICT;
