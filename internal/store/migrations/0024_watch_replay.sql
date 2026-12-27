-- The live checkpoint stays in watch_links. Rotate a second, independent
-- pass from the beginning to catch events inserted behind a valid cursor.
CREATE TABLE watch_replay (
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    turn INTEGER NOT NULL CHECK(turn > 0),
    audit_cursor TEXT NOT NULL DEFAULT '',
    audit_repair INTEGER NOT NULL DEFAULT 0 CHECK(audit_repair IN (0,1)),
    ready INTEGER NOT NULL DEFAULT 0 CHECK(ready IN (0,1)),
    grant_id TEXT REFERENCES import_bindings(id),
    last_seq INTEGER CHECK(last_seq >= 0),
    PRIMARY KEY(producer, watch_id),
    FOREIGN KEY(producer, watch_id) REFERENCES watch_links(producer, watch_id)
);
CREATE UNIQUE INDEX watch_replay_turn ON watch_replay(turn);

-- A silent first snapshot is not consent to acquire the entire book.
-- Capture its exact boundary even across a crash before projection.
CREATE TRIGGER watch_replay_baseline AFTER INSERT ON watch_inventory_heads
BEGIN
    UPDATE watch_replay SET last_seq=(
        SELECT COALESCE(MAX(seq),0) FROM watch_inventory_changes
        WHERE producer=NEW.producer AND watch_id=NEW.watch_id)
    WHERE producer=NEW.producer AND watch_id=NEW.watch_id AND last_seq IS NULL;
END;

-- Stop this stream at the first divergence. Keep the original payload
-- immutable and retain only safe identifiers and fingerprints here.
CREATE TABLE watch_event_conflicts (
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    event_id TEXT NOT NULL,
    original_sha256 TEXT NOT NULL CHECK(length(original_sha256)=64),
    received_sha256 TEXT NOT NULL CHECK(length(received_sha256)=64),
    observed_at TEXT NOT NULL,
    PRIMARY KEY(producer, watch_id),
    FOREIGN KEY(producer, watch_id) REFERENCES watch_replay(producer, watch_id)
);

-- Keep the bounded outstanding set independently of the change cursor.
-- A superseded batch can have individual chapters still needed.
CREATE TABLE watch_download_targets (
    producer TEXT NOT NULL,
    watch_id TEXT NOT NULL,
    number INTEGER NOT NULL CHECK(number > 0),
    first_seq INTEGER NOT NULL REFERENCES watch_inventory_changes(seq),
    refresh INTEGER NOT NULL CHECK(refresh IN (0,1)),
    job_id TEXT REFERENCES download_jobs(id),
    PRIMARY KEY(producer,watch_id,number),
    FOREIGN KEY(producer,watch_id) REFERENCES watch_replay(producer,watch_id)
);
