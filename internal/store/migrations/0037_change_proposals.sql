CREATE TABLE change_proposals (
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 proposer TEXT NOT NULL,
 profile TEXT NOT NULL,
 grant_revision INTEGER NOT NULL,
 request_hash TEXT NOT NULL CHECK(length(request_hash)=64),
 created_at INTEGER NOT NULL,
 expires_at INTEGER NOT NULL CHECK(expires_at>created_at),
 edits TEXT NOT NULL CHECK(length(CAST(edits AS BLOB))<=8192 AND json_valid(edits)),
 plan TEXT NOT NULL CHECK(length(CAST(plan AS BLOB))<=65536 AND json_valid(plan)),
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','applied','rejected','stale','expired')),
 reviewer TEXT NOT NULL DEFAULT '',
 decided_at INTEGER NOT NULL DEFAULT 0,
 reason TEXT NOT NULL DEFAULT '',
 receipt TEXT NOT NULL DEFAULT 'null' CHECK(json_valid(receipt)),
 CHECK((status='applied')=(receipt<>'null')),
 UNIQUE(proposer,request_hash)
) STRICT;
CREATE INDEX change_proposals_recent ON change_proposals(status,seq DESC);
