-- A legacy number is a permanent alias within a source. External identities
-- require an explicit confirmation, never an inference from a title.
CREATE TABLE chapter_keys (
    source_id TEXT NOT NULL REFERENCES content_sources(id),
    number INTEGER NOT NULL CHECK(number > 0),
    chapter_key TEXT NOT NULL DEFAULT (lower(hex(randomblob(16)))),
    external_id TEXT CHECK(length(external_id) BETWEEN 1 AND 256),
    PRIMARY KEY(source_id, number),
    UNIQUE(source_id, chapter_key),
    UNIQUE(source_id, external_id)
);

INSERT INTO chapter_keys(source_id, number)
SELECT DISTINCT source_id, number FROM content_chapters;

-- Generation one projects v1 order. A re-sort appends a complete generation
-- even when the inventory digest has not changed.
CREATE TABLE chapter_order (
    source_id TEXT NOT NULL,
    revision_id TEXT NOT NULL,
    generation INTEGER NOT NULL CHECK(generation > 0),
    position INTEGER NOT NULL CHECK(position > 0),
    number INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK(kind IN ('chapter','fractional','volume','prologue','epilogue','extra')),
    label TEXT NOT NULL CHECK(length(label) BETWEEN 1 AND 128),
    external_id TEXT,
    PRIMARY KEY(source_id, revision_id, generation, position),
    UNIQUE(source_id, revision_id, generation, number),
    FOREIGN KEY(source_id,number) REFERENCES chapter_keys(source_id,number),
    FOREIGN KEY(source_id,revision_id,number) REFERENCES content_chapters(source_id,revision_id,number)
);

INSERT INTO chapter_order(source_id,revision_id,generation,position,number,kind,label)
SELECT source_id,revision_id,1,number,number,'chapter',CAST(number AS TEXT) FROM content_chapters;

CREATE INDEX chapter_order_by_alias ON chapter_order(source_id,number,revision_id,generation);

-- Runs inside recordRevision including rollback of an unsuccessful CAS.
CREATE TRIGGER content_chapter_identity AFTER INSERT ON content_chapters
BEGIN
    INSERT INTO chapter_keys(source_id,number)
    SELECT NEW.source_id,NEW.number WHERE NOT EXISTS
        (SELECT 1 FROM chapter_keys WHERE source_id=NEW.source_id AND number=NEW.number);

    INSERT INTO chapter_order(source_id,revision_id,generation,position,number,kind,label,external_id)
    SELECT NEW.source_id, NEW.revision_id, 1, NEW.number, NEW.number,
           COALESCE(o.kind,'chapter'), COALESCE(o.label,CAST(NEW.number AS TEXT)), o.external_id
    FROM chapter_keys k JOIN content_sources s ON s.id=k.source_id
    LEFT JOIN chapter_order o ON o.rowid=(
        SELECT prev.rowid FROM chapter_order prev
        JOIN content_revisions r USING(source_id,revision_id)
        WHERE prev.source_id=k.source_id AND prev.number=k.number
        ORDER BY (prev.revision_id=s.current_revision) DESC, r.published_at DESC,
                 r.revision_id DESC, prev.generation DESC LIMIT 1)
    WHERE k.source_id=NEW.source_id AND k.number=NEW.number;
END;

CREATE TRIGGER chapter_keys_locked BEFORE UPDATE ON chapter_keys
WHEN NEW.source_id<>OLD.source_id OR NEW.number<>OLD.number OR NEW.chapter_key<>OLD.chapter_key
  OR (OLD.external_id IS NOT NULL AND OLD.external_id IS NOT NEW.external_id)
BEGIN SELECT RAISE(ABORT,'chapter identity conflict'); END;
CREATE TRIGGER chapter_keys_no_delete BEFORE DELETE ON chapter_keys
BEGIN SELECT RAISE(ABORT,'chapter identities are permanent'); END;
CREATE TRIGGER chapter_order_no_update BEFORE UPDATE ON chapter_order
BEGIN SELECT RAISE(ABORT,'chapter order is append-only'); END;
CREATE TRIGGER chapter_order_no_delete BEFORE DELETE ON chapter_order
BEGIN SELECT RAISE(ABORT,'chapter order is append-only'); END;
