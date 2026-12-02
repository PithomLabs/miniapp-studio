-- 000049: W2 manifest bytes + lookup policy (w2-neon2 remediation).
--
-- (a) prompt_bundles.manifest JSONB → BYTEA. JSONB normalizes stored
-- bytes (whitespace, key order), which BREAKS digest-over-bytes:
-- the frozen bytes no longer verify. Digests demand byte-exact
-- storage. Safe: W2 migrations are unapplied on the persistent
-- branch, so no production rows exist to convert. Nothing queries
-- inside the manifest (ServeFetch reads it whole), so no JSONB
-- operator is lost.
-- (b) RLS policy letting studio_lookup SELECT bindings. The definer
-- function owner is NOBYPASSRLS and the table is FORCE RLS, so the
-- 000048 GRANT alone still resolves zero rows — the sessions
-- precedent (000002) pairs its grant with a USING (true) policy.
ALTER TABLE studio.prompt_bundles ALTER COLUMN manifest TYPE BYTEA
  USING convert_to(manifest::text, 'UTF8');
CREATE POLICY lookup_select ON studio.slack_actor_bindings
  FOR SELECT TO studio_lookup USING (true);
