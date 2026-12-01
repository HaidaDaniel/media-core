-- 0016: authenticated Library API state.
--
-- API keys are machine credentials scoped to the Library API. Only the
-- lowercase hex SHA-256 of the full key is stored; the raw key is shown once
-- at creation and never persisted. Revocation is an explicit instant, never
-- a delete, so the audit trail and the revoked credential stay identifiable.
--
-- Every Library API request appends one audit row with the authenticated key
-- (when any), the required scope, the request line, the response status and
-- the stable outcome. Chapter bodies never enter an audit row.
--
-- Download jobs are typed acquisition requests: provider, canonical source
-- identity and the positive chapter numbers the downloader must fetch. A job
-- carries no command, argv, executable path or filesystem path. Results are
-- validated manifests (numbers, filenames and content hashes) only; chapter
-- bytes are never stored in SQLite.

CREATE TABLE api_keys (
  id          TEXT PRIMARY KEY,
  name        TEXT NOT NULL,
  key_sha256  TEXT NOT NULL UNIQUE,
  scopes      TEXT NOT NULL,
  created_at  TEXT NOT NULL,
  revoked_at  TEXT
);

CREATE INDEX api_keys_revoked_idx ON api_keys (revoked_at);

CREATE TABLE api_audit (
  id          TEXT PRIMARY KEY,
  api_key_id  TEXT,
  key_name    TEXT,
  scope       TEXT NOT NULL,
  method      TEXT NOT NULL,
  path        TEXT NOT NULL,
  status      INTEGER NOT NULL,
  outcome     TEXT NOT NULL,
  request_id  TEXT,
  recorded_at TEXT NOT NULL
);

CREATE INDEX api_audit_recorded_idx ON api_audit (recorded_at, id);

CREATE TABLE download_jobs (
  id                    TEXT PRIMARY KEY,
  provider              TEXT NOT NULL,
  source_id             TEXT NOT NULL,
  missing_chapters_json TEXT NOT NULL,
  status                TEXT NOT NULL CHECK (status IN ('queued', 'completed', 'failed')),
  request_sha256        TEXT NOT NULL UNIQUE,
  result_sha256         TEXT,
  result_json           TEXT,
  error                 TEXT,
  requested_by          TEXT NOT NULL,
  created_at            TEXT NOT NULL,
  updated_at            TEXT NOT NULL,
  completed_at          TEXT
);
