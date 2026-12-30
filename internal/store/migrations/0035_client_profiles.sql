CREATE TABLE mcp_clients(
 id TEXT PRIMARY KEY NOT NULL CHECK(length(id)=36),
 name TEXT NOT NULL CHECK(length(name) BETWEEN 1 AND 96),
 profile TEXT NOT NULL CHECK(profile IN ('full','admin','reader','editor','assistant')),
 revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>=1),
 created_at INTEGER NOT NULL,
 expires_at INTEGER CHECK(expires_at>created_at),
 revoked_at INTEGER,
 verifier BLOB,
 CHECK((revoked_at IS NULL AND verifier IS NOT NULL AND length(verifier)=32) OR
       (revoked_at IS NOT NULL AND verifier IS NULL))
);
CREATE UNIQUE INDEX mcp_clients_verifier ON mcp_clients(verifier);
