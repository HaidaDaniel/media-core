-- Evidence from the external catalog, independent of personal editions,
-- identity reservations, monitoring and confirmed local relationships.
CREATE TABLE work_catalog_links (
 work_id TEXT NOT NULL REFERENCES works(id),
 kind TEXT NOT NULL CHECK(kind IN ('light_novel','novel','manga','anime')),
 external_id TEXT NOT NULL,
 title TEXT NOT NULL,
 source_url TEXT NOT NULL,
 is_anchor INTEGER NOT NULL CHECK(is_anchor IN (0,1)),
 created_at TEXT NOT NULL,
 PRIMARY KEY(work_id, kind, external_id)
);
CREATE UNIQUE INDEX work_catalog_anchor ON work_catalog_links(work_id) WHERE is_anchor=1;
