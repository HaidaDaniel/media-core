-- 0018: M3 acquisition engine.
--
-- Download jobs are extended with retry, lease and publication metadata.
-- Acquisition policies decide whether a reconciled source updates
-- automatically or waits for an explicit request. Acquisition runs are the
-- single active execution per source, with a lease so a crashed process can
-- be recovered without a second overlapping publication. Remote inventory
-- records the producer-observed chapter set; it never stores chapter bytes.

ALTER TABLE content_sources ADD COLUMN source_url TEXT;

ALTER TABLE download_jobs ADD COLUMN attempts INTEGER NOT NULL DEFAULT 0;
ALTER TABLE download_jobs ADD COLUMN max_attempts INTEGER NOT NULL DEFAULT 3;
ALTER TABLE download_jobs ADD COLUMN lease_until TEXT;
ALTER TABLE download_jobs ADD COLUMN last_error TEXT;
ALTER TABLE download_jobs ADD COLUMN trigger TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE download_jobs ADD COLUMN published_revision TEXT;
ALTER TABLE download_jobs ADD COLUMN remove_chapters_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE download_jobs ADD COLUMN refresh_chapters_json TEXT NOT NULL DEFAULT '[]';

CREATE TABLE acquisition_policies (
  provider   TEXT NOT NULL,
  source_id  TEXT NOT NULL,
  mode       TEXT NOT NULL CHECK (mode IN ('manual', 'automatic')),
  enabled    INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (provider, source_id)
);

CREATE TABLE acquisition_runs (
  id                 TEXT PRIMARY KEY,
  job_id             TEXT NOT NULL REFERENCES download_jobs(id),
  provider           TEXT NOT NULL,
  source_id          TEXT NOT NULL,
  status             TEXT NOT NULL CHECK (status IN ('running', 'completed', 'failed', 'interrupted')),
  attempt            INTEGER NOT NULL CHECK (attempt > 0),
  lease_until        TEXT NOT NULL,
  started_at         TEXT NOT NULL,
  finished_at        TEXT,
  error              TEXT,
  manifest_json      TEXT,
  diagnostics_json   TEXT,
  published_revision TEXT
);

CREATE UNIQUE INDEX acquisition_runs_active_source_idx
  ON acquisition_runs (provider, source_id) WHERE status = 'running';

CREATE INDEX acquisition_runs_job_idx ON acquisition_runs (job_id, started_at);

CREATE TABLE acquisition_remote_chapters (
  provider   TEXT NOT NULL,
  source_id  TEXT NOT NULL,
  number     INTEGER NOT NULL CHECK (number > 0),
  release_id TEXT,
  title      TEXT,
  url        TEXT,
  dirty      INTEGER NOT NULL DEFAULT 0 CHECK (dirty IN (0, 1)),
  removed_at TEXT,
  observed_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (provider, source_id, number)
);

CREATE INDEX acquisition_remote_source_idx
  ON acquisition_remote_chapters (provider, source_id, removed_at);

CREATE TABLE acquisition_event_state (
  event_id    TEXT PRIMARY KEY,
  status      TEXT NOT NULL,
  job_id      TEXT,
  detail      TEXT,
  processed_at TEXT NOT NULL
);
