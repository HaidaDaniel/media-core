-- 0019: distinguish repeated producer updates of the same chapter.
--
-- An identical missing/refresh/remove set must not collapse two different
-- update observations into one completed job. The refresh token is part of
-- the job's canonical request hash, so a later release.updated event creates
-- a new download attempt while a replay of the same event stays idempotent.

ALTER TABLE download_jobs ADD COLUMN refresh_token TEXT;
