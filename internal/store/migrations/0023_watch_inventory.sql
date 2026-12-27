-- A release count or event prefix is not a complete observation. Leave
-- pre-upgrade sources unqualified until the first confirmed snapshot.
CREATE TABLE watch_inventory_heads (
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    generation TEXT NOT NULL,
    observed_at TEXT NOT NULL,
    item_count INTEGER NOT NULL CHECK(item_count >= 0),
    digest TEXT NOT NULL CHECK(length(digest) = 64),
    PRIMARY KEY(producer, watch_id),
    FOREIGN KEY(producer, watch_id) REFERENCES watch_links(producer, watch_id)
);

-- Record one row per change, not another copy of the book on each poll.
-- The source update time is distinct from the observation time and the
-- local dirty marker used to fence publication of a download.
CREATE TABLE watch_inventory_changes (
    seq INTEGER PRIMARY KEY,
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    generation TEXT, -- NULL distinguishes event transitions from a complete inventory
    observed_at TEXT NOT NULL,
    source_id TEXT NOT NULL,
    number INTEGER NOT NULL,
    external_id TEXT NOT NULL,
    position INTEGER CHECK(position > 0),
    title TEXT NOT NULL,
    source_updated_at TEXT NOT NULL,
    change TEXT NOT NULL CHECK(change IN ('discovered','changed','moved','removed','restored')),
    FOREIGN KEY(producer, watch_id) REFERENCES watch_links(producer, watch_id),
    -- Events can precede the first confirmed external key.
    FOREIGN KEY(source_id) REFERENCES content_sources(id),
    CHECK(generation IS NOT NULL OR change IN ('removed','restored'))
);
CREATE INDEX watch_inventory_last ON watch_inventory_changes(producer, watch_id, number, seq DESC);

-- Keep the 0022 placement rules for future revisions. Also carry a
-- confirmed Narou identity when discovery precedes the first publication.
-- Replacement is transactional and never edits a historical order.
DROP TRIGGER content_chapter_identity;
CREATE TRIGGER content_chapter_identity AFTER INSERT ON content_chapters
BEGIN
    INSERT INTO chapter_keys(source_id,number)
    SELECT NEW.source_id,NEW.number WHERE NOT EXISTS
        (SELECT 1 FROM chapter_keys WHERE source_id=NEW.source_id AND number=NEW.number);

    INSERT INTO chapter_order(source_id,revision_id,generation,position,number,kind,label,external_id)
    SELECT NEW.source_id, NEW.revision_id, 1, NEW.number, NEW.number,
           COALESCE(o.kind,'chapter'), COALESCE(o.label,CAST(NEW.number AS TEXT)),
           COALESCE(o.external_id, CASE WHEN COALESCE(o.kind,'chapter')='chapter' AND s.provider='narou'
             AND EXISTS (SELECT 1 FROM watch_links w JOIN watch_inventory_changes h
               ON h.producer=w.producer AND h.watch_id=w.watch_id AND h.number=k.number
               WHERE w.content_source_id=k.source_id AND h.external_id=k.external_id AND h.generation IS NOT NULL)
             THEN k.external_id END)
    FROM chapter_keys k JOIN content_sources s ON s.id=k.source_id
    LEFT JOIN chapter_order o ON o.rowid=(
        SELECT prev.rowid FROM chapter_order prev
        JOIN content_revisions r USING(source_id,revision_id)
        WHERE prev.source_id=k.source_id AND prev.number=k.number
        ORDER BY (prev.revision_id=s.current_revision) DESC, r.published_at DESC,
                 r.revision_id DESC, prev.generation DESC LIMIT 1)
    WHERE k.source_id=NEW.source_id AND k.number=NEW.number;
END;
