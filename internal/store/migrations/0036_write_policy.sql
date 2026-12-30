CREATE TABLE mcp_policy(
 id INTEGER PRIMARY KEY CHECK(id=1),
 revision INTEGER NOT NULL CHECK(revision>=0),
 paused INTEGER NOT NULL CHECK(paused IN (0,1))
) STRICT;
INSERT INTO mcp_policy VALUES(1,0,0);
CREATE TABLE mcp_work_locks(
 work_id TEXT PRIMARY KEY REFERENCES works(id)
) STRICT;
CREATE TABLE mcp_policy_events(
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 recorded_at INTEGER NOT NULL,
 actor TEXT NOT NULL,
 channel TEXT NOT NULL,
 action TEXT NOT NULL,
 work_id TEXT NOT NULL DEFAULT '',
 client_id TEXT NOT NULL DEFAULT '',
 profile TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE TABLE mcp_denials(
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 recorded_at INTEGER NOT NULL,
 actor TEXT NOT NULL,
 channel TEXT NOT NULL,
 tool TEXT NOT NULL,
 reason TEXT NOT NULL
) STRICT;
CREATE INDEX mcp_audit_recent ON mcp_policy_events(work_id,seq DESC);
CREATE TRIGGER mcp_client_issued AFTER INSERT ON mcp_clients BEGIN
 UPDATE mcp_policy SET revision=revision+1;
 INSERT INTO mcp_policy_events(recorded_at,actor,channel,action,client_id,profile)
 VALUES(unixepoch(),'local_process','cli','issue',NEW.id,NEW.profile);
END;
CREATE TRIGGER mcp_client_key_changed AFTER UPDATE OF verifier ON mcp_clients BEGIN
 UPDATE mcp_policy SET revision=revision+1;
 INSERT INTO mcp_policy_events(recorded_at,actor,channel,action,client_id,profile)
 VALUES(unixepoch(),'local_process','cli',CASE WHEN NEW.revoked_at IS NULL THEN 'rotate' ELSE 'revoke' END,NEW.id,NEW.profile);
END;
