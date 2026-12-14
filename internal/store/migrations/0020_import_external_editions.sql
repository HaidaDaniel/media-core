-- 0020: translation-version origin and imported external translations.
--
-- An external translation imported through the manual inbox is an operator
-- artifact bound to a confirmed existing source revision, distinct from a
-- machine-generated translation run. The origin column makes that
-- distinction queryable and exportable. Including origin in the identity
-- index lets one source revision carry both a machine draft and an
-- imported external translation without either masking the other.

ALTER TABLE translation_versions ADD COLUMN origin TEXT NOT NULL DEFAULT 'machine'
  CHECK (origin IN ('machine', 'imported'));

DROP INDEX translation_versions_identity_idx;

CREATE UNIQUE INDEX translation_versions_identity_idx
  ON translation_versions (
    edition_id,
    language,
    source_id,
    source_revision,
    COALESCE(translator_run_id, ''),
    origin
  );
