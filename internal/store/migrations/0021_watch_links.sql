-- The local edition and external watch remain paired after a disconnect.
-- This makes an old confirmation safe to replay without a new grant.
CREATE UNIQUE INDEX content_source_edition_key ON content_sources(id, edition_id);

CREATE TABLE watch_links (
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    publication_id TEXT NOT NULL,
    remote_source_id TEXT NOT NULL,
    content_source_id TEXT NOT NULL UNIQUE,
    edition_id TEXT NOT NULL,
    owned INTEGER NOT NULL CHECK(owned IN (0,1)),
    desired TEXT NOT NULL CHECK(desired IN ('active','paused','detached')),
    observed TEXT NOT NULL CHECK(observed IN ('unknown','active','paused','removed','unavailable')),
    generation TEXT NOT NULL DEFAULT '',
    event_cursor TEXT NOT NULL DEFAULT '',
    revision INTEGER NOT NULL DEFAULT 1 CHECK(revision > 0),
    updated_at TEXT NOT NULL,
    PRIMARY KEY(producer, watch_id),
    UNIQUE(producer, publication_id),
    UNIQUE(producer, remote_source_id),
    FOREIGN KEY(content_source_id, edition_id) REFERENCES content_sources(id, edition_id)
);

-- Sequence preserves page order including ties in the producer timestamp.
CREATE TABLE watch_inbox (
    seq INTEGER PRIMARY KEY,
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    event_id TEXT NOT NULL,
    payload TEXT NOT NULL CHECK(length(CAST(payload AS BLOB)) BETWEEN 1 AND 262144),
    metadata_done INTEGER NOT NULL DEFAULT 0 CHECK(metadata_done IN (0,1)),
    acquisition_done INTEGER NOT NULL DEFAULT 0 CHECK(acquisition_done IN (0,1)),
    UNIQUE(producer, event_id),
    FOREIGN KEY(producer, watch_id) REFERENCES watch_links(producer, watch_id)
);
CREATE INDEX watch_pending_order ON watch_inbox(producer, watch_id, seq);
