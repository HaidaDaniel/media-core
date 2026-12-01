-- 0017: one translation version per explicit identity.
--
-- A repeated identical create (edition, language, source, bound revision and
-- translator run) is an idempotent no-op. The expression index makes the
-- natural identity unique even when translator_run_id is NULL, closing the
-- read-then-insert race between concurrent creators.

CREATE UNIQUE INDEX translation_versions_identity_idx
  ON translation_versions (
    edition_id,
    language,
    source_id,
    source_revision,
    COALESCE(translator_run_id, '')
  );
