-- The bookmark set has its own revision, independent of reading progress.
CREATE TABLE reader_bookmarks (
 id TEXT PRIMARY KEY,
 edition_id TEXT NOT NULL REFERENCES editions(id),
 source_id TEXT NOT NULL,
 name TEXT NOT NULL CHECK(length(name) BETWEEN 1 AND 100),
 selection INTEGER NOT NULL CHECK(selection >= 0),
 content_revision TEXT NOT NULL,
 chapter_key TEXT NOT NULL,
 number INTEGER NOT NULL CHECK(number > 0),
 text_sha256 TEXT NOT NULL CHECK(length(text_sha256)=64),
 paragraph INTEGER NOT NULL CHECK(paragraph >= 0),
 offset INTEGER NOT NULL CHECK(offset >= 0),
 created_revision INTEGER NOT NULL CHECK(created_revision > 0),
 retired_revision INTEGER CHECK(retired_revision > created_revision),
 UNIQUE(edition_id,created_revision),
 UNIQUE(edition_id,retired_revision),
 FOREIGN KEY(source_id,chapter_key) REFERENCES chapter_keys(source_id,chapter_key),
 FOREIGN KEY(source_id,content_revision,number) REFERENCES content_chapters(source_id,revision_id,number)
) STRICT;
CREATE INDEX reader_bookmarks_active ON reader_bookmarks(edition_id,created_revision DESC) WHERE retired_revision IS NULL;
