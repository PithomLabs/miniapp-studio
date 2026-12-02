-- Down-only for dev/run databases. The BYTEA→JSONB restore is
-- lossy by nature (normalization is one-way); reset run DBs instead
-- of down-migrating when exact bytes matter.
DROP POLICY IF EXISTS lookup_select ON studio.slack_actor_bindings;
ALTER TABLE studio.prompt_bundles ALTER COLUMN manifest TYPE JSONB
  USING convert_from(manifest, 'UTF8')::jsonb;
