-- 000053: K2-H2 ceremony ledger (grant-bound single-use activation evidence).
--
-- Activation ceremonies are registered through a privileged path and
-- consumed atomically inside Activate's transaction. The application
-- role has ZERO table privileges here (K1 workload precedent): it
-- may only EXECUTE ceremony_consume, which verifies tenant, grant
-- binding, purpose, and single-use state and consumes in one locked
-- step. Registration is owner-only (session_user grant, mirroring
-- workload_binding_upsert).
--
-- Threat model: a forged or substituted ceremony_ref must fail by
-- privilege or by verification, never by convention. Fingerprint
-- binds (purpose, tenant, grant); Activate recomputes and compares
-- it (constant-time in Go) after consume; any mismatch rolls the
-- whole activation back, leaving the ceremony unconsumed.
CREATE TABLE studio.grant_ceremonies (
  id           TEXT NOT NULL PRIMARY KEY,
  tenant_id    TEXT NOT NULL,
  grant_id     TEXT NOT NULL,
  actor        TEXT NOT NULL,
  purpose      TEXT NOT NULL,
  fingerprint  TEXT NOT NULL,
  approval_ref TEXT NOT NULL DEFAULT '',
  consumed_at  TIMESTAMPTZ,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT grant_ceremonies_id CHECK (id <> '' AND length(id) <= 256),
  CONSTRAINT grant_ceremonies_tenant CHECK (tenant_id <> '' AND length(tenant_id) <= 256),
  CONSTRAINT grant_ceremonies_grant CHECK (grant_id <> '' AND length(grant_id) <= 256),
  CONSTRAINT grant_ceremonies_actor CHECK (actor <> '' AND length(actor) <= 256),
  CONSTRAINT grant_ceremonies_purpose CHECK (purpose <> '' AND length(purpose) <= 64),
  CONSTRAINT grant_ceremonies_fingerprint CHECK (fingerprint <> '' AND length(fingerprint) <= 256)
);
CREATE INDEX grant_ceremonies_grant_idx ON studio.grant_ceremonies (tenant_id, grant_id);

-- Narrow lookup-role policies: registration (INSERT), verification
-- reads (SELECT), single-use marking (consumed_at only). No policy
-- grants the application role any ledger access.
CREATE POLICY ceremony_lookup_only ON studio.grant_ceremonies
  FOR SELECT TO studio_lookup USING (true);
CREATE POLICY ceremony_register_only ON studio.grant_ceremonies
  FOR INSERT TO studio_lookup WITH CHECK (true);
CREATE POLICY ceremony_consume_only ON studio.grant_ceremonies
  FOR UPDATE TO studio_lookup USING (true) WITH CHECK (true);
ALTER TABLE studio.grant_ceremonies FORCE ROW LEVEL SECURITY;

GRANT SELECT, INSERT ON studio.grant_ceremonies TO studio_lookup;
GRANT UPDATE (consumed_at) ON studio.grant_ceremonies TO studio_lookup;

-- Privileged registration (owner-only): validates shape, pins the
-- binding, records provenance. Purpose is caller-chosen so future
-- ceremony kinds can share the ledger; ceremony_consume enforces
-- the grant-activation purpose.
CREATE OR REPLACE FUNCTION studio.ceremony_register(
  p_id TEXT, p_tenant_id TEXT, p_grant_id TEXT, p_actor TEXT,
  p_purpose TEXT, p_fingerprint TEXT, p_approval_ref TEXT)
RETURNS TEXT
LANGUAGE sql VOLATILE SECURITY DEFINER
SET search_path = studio
AS $$
  INSERT INTO studio.grant_ceremonies AS c
    (id, tenant_id, grant_id, actor, purpose, fingerprint, approval_ref)
  SELECT p_id, p_tenant_id, p_grant_id, p_actor, p_purpose, p_fingerprint, p_approval_ref
  WHERE p_id <> '' AND length(p_id) <= 256
    AND p_tenant_id <> '' AND length(p_tenant_id) <= 256
    AND p_grant_id <> '' AND length(p_grant_id) <= 256
    AND p_actor <> '' AND length(p_actor) <= 256
    AND p_purpose <> '' AND length(p_purpose) <= 64
    AND p_fingerprint <> '' AND length(p_fingerprint) <= 256
    AND length(p_approval_ref) <= 256
  RETURNING c.id
$$;
ALTER FUNCTION studio.ceremony_register(TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT) OWNER TO studio_lookup;
-- k2-neon/k2-neon2 fix: EVERY function-ACL statement on a transferred
-- function must execute AS the function owner (000027 Card 001
-- mechanism). A bare-migrator REVOKE is silently ineffective; a bare
-- GRANT fails loudly with 42501 once PUBLIC is gone. Both statements
-- below run inside SET ROLE studio_lookup — the exact 000051 shape.
-- SET ROLE does not change session_user, so the dynamic grant still
-- targets the migrating owner, not studio_lookup (000051).
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_register(TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT) FROM PUBLIC;
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ON FUNCTION studio.ceremony_register(TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT) TO %I', session_user);
END $$;
RESET ROLE;

-- Atomic verify-and-consume (application-executable): locks the
-- ceremony row, checks tenant/grant/purpose/single-use, marks
-- consumed. Returns 'ok:<fingerprint>' or a machine reason:
-- unknown | consumed | tenant | grant | purpose. The FOR UPDATE lock
-- makes concurrent consumption serialize: the loser re-reads the
-- winner's consumed_at and reports 'consumed', never double-spend.
CREATE OR REPLACE FUNCTION studio.ceremony_consume(
  p_tenant_id TEXT, p_grant_id TEXT, p_ceremony_id TEXT)
RETURNS TEXT
LANGUAGE sql VOLATILE SECURITY DEFINER
SET search_path = studio
AS $$
  WITH target AS (
    SELECT c.tenant_id, c.grant_id, c.purpose, c.fingerprint, c.consumed_at
    FROM studio.grant_ceremonies AS c
    WHERE c.id = p_ceremony_id
    FOR UPDATE
  ),
  upd AS (
    UPDATE studio.grant_ceremonies AS c SET consumed_at = now()
    FROM target AS t
    WHERE c.id = p_ceremony_id
      AND t.tenant_id = p_tenant_id
      AND t.grant_id = p_grant_id
      AND t.purpose = 'grant-activate'
      AND t.consumed_at IS NULL
    RETURNING c.fingerprint
  )
  SELECT CASE
    WHEN (SELECT count(*) FROM upd) = 1 THEN 'ok:' || (SELECT fingerprint FROM upd)
    WHEN NOT EXISTS (SELECT 1 FROM target) THEN 'unknown'
    WHEN (SELECT consumed_at FROM target) IS NOT NULL THEN 'consumed'
    WHEN (SELECT tenant_id FROM target) <> p_tenant_id THEN 'tenant'
    WHEN (SELECT grant_id FROM target) <> p_grant_id THEN 'grant'
    ELSE 'purpose'
  END
$$;
ALTER FUNCTION studio.ceremony_consume(TEXT, TEXT, TEXT) OWNER TO studio_lookup;
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_consume(TEXT, TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.ceremony_consume(TEXT, TEXT, TEXT) TO studio_app;
RESET ROLE;

DO $$ BEGIN
  IF has_function_privilege('public', 'studio.ceremony_register(text,text,text,text,text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: PUBLIC EXECUTE on ceremony_register';
  END IF;
  IF has_function_privilege('public', 'studio.ceremony_consume(text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: PUBLIC EXECUTE on ceremony_consume';
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.ceremony_consume(text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks ceremony_consume EXECUTE';
  END IF;
  IF has_function_privilege('studio_app', 'studio.ceremony_register(text,text,text,text,text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app holds ceremony_register EXECUTE';
  END IF;
  -- k2-neon2: the dynamic owner grant above must have taken effect
  -- (this DO block runs as the migrator post-RESET, so session_user
  -- is the migrating owner — the RegisterCeremony caller).
  IF NOT has_function_privilege(session_user, 'studio.ceremony_register(text,text,text,text,text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: migrating owner lacks ceremony_register EXECUTE';
  END IF;
END $$;
