-- 000050: K1 workload identity (platform principals for Minis).
--
-- Mirrors the operator sessions precedent (000002), never overloads
-- it: owner-provisioned workload bindings + token identities, with
-- application access exclusively through studio_lookup-owned
-- SECURITY DEFINER functions. The workload identity is the platform
-- principal; its token is merely the bearer credential. Service
-- credentials are untouched (separate mechanism, stays separate).
--
-- Threat model (same as sessions): the application role has zero
-- privileges on these tables. FORCE ROW LEVEL SECURITY keeps even
-- table owners inside the policy boundary; studio_lookup gets only
-- the narrow policies its functions need.
CREATE TABLE IF NOT EXISTS studio.workload_bindings (
  tenant_id  TEXT NOT NULL,
  binding_id TEXT NOT NULL,
  active     BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, binding_id)
);

CREATE TABLE IF NOT EXISTS studio.workload_identities (
  id          TEXT NOT NULL PRIMARY KEY,
  tenant_id   TEXT NOT NULL,
  binding_id  TEXT NOT NULL,
  token_hash  TEXT NOT NULL UNIQUE,
  expires_at  TIMESTAMPTZ NOT NULL,
  revoked_at  TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS workload_identities_token_hash ON studio.workload_identities (token_hash);
CREATE INDEX IF NOT EXISTS workload_identities_tenant ON studio.workload_identities (tenant_id);

-- Narrow lookup-role policies: exactly the rows its functions touch.
-- No policy grants the application role any workload-table access.
CREATE POLICY workload_lookup_only ON studio.workload_identities
  FOR SELECT TO studio_lookup USING (true);
CREATE POLICY workload_insert_only ON studio.workload_identities
  FOR INSERT TO studio_lookup WITH CHECK (true);
CREATE POLICY workload_revoke_only ON studio.workload_identities
  FOR UPDATE TO studio_lookup USING (true) WITH CHECK (true);
CREATE POLICY workload_binding_lookup_only ON studio.workload_bindings
  FOR SELECT TO studio_lookup USING (true);
CREATE POLICY workload_binding_manage ON studio.workload_bindings
  FOR ALL TO studio_lookup USING (true) WITH CHECK (true);

ALTER TABLE studio.workload_bindings FORCE ROW LEVEL SECURITY;
ALTER TABLE studio.workload_identities FORCE ROW LEVEL SECURITY;

GRANT SELECT, INSERT ON studio.workload_identities TO studio_lookup;
GRANT UPDATE (revoked_at) ON studio.workload_identities TO studio_lookup;
GRANT SELECT ON studio.workload_bindings TO studio_lookup;

-- Workload identity functions. Fixed SQL, fully qualified names,
-- hardened search_path. Owned by the lookup role; PUBLIC execution
-- revoked; lookup/issue/revoke executable by the application role;
-- binding upsert executable by the migration (owner) user only.
CREATE OR REPLACE FUNCTION studio.workload_identity_lookup(p_token_hash TEXT)
RETURNS TABLE (id TEXT, tenant_id TEXT, binding_id TEXT, expires_at TIMESTAMPTZ)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = studio
AS $$
  SELECT w.id, w.tenant_id, w.binding_id, w.expires_at
  FROM studio.workload_identities AS w
  WHERE w.token_hash = p_token_hash
    AND w.revoked_at IS NULL
    AND w.expires_at > now()
$$;
ALTER FUNCTION studio.workload_identity_lookup(TEXT) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.workload_identity_lookup(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.workload_identity_lookup(TEXT) TO studio_app;

CREATE OR REPLACE FUNCTION studio.workload_identity_issue(
  p_id TEXT, p_token_hash TEXT, p_tenant_id TEXT, p_binding_id TEXT, p_expires_at TIMESTAMPTZ)
RETURNS TEXT
LANGUAGE sql VOLATILE SECURITY DEFINER
SET search_path = studio
AS $$
  INSERT INTO studio.workload_identities AS w (id, tenant_id, binding_id, token_hash, expires_at)
  SELECT p_id, p_tenant_id, p_binding_id, p_token_hash, p_expires_at
  WHERE EXISTS (
    SELECT 1 FROM studio.workload_bindings AS b
    WHERE b.tenant_id = p_tenant_id AND b.binding_id = p_binding_id AND b.active
  )
  AND p_expires_at > now()
  AND p_expires_at <= now() + INTERVAL '30 days'
  RETURNING w.id
$$;
ALTER FUNCTION studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ) TO studio_app;

CREATE OR REPLACE FUNCTION studio.workload_identity_revoke(p_token_hash TEXT)
RETURNS BOOLEAN
LANGUAGE sql VOLATILE SECURITY DEFINER
SET search_path = studio
AS $$
  UPDATE studio.workload_identities AS w SET revoked_at = now()
  WHERE w.token_hash = p_token_hash AND w.revoked_at IS NULL
  RETURNING true
$$;
ALTER FUNCTION studio.workload_identity_revoke(TEXT) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.workload_identity_revoke(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.workload_identity_revoke(TEXT) TO studio_app;

CREATE OR REPLACE FUNCTION studio.workload_binding_upsert(p_tenant_id TEXT, p_binding_id TEXT, p_active BOOLEAN)
RETURNS VOID
LANGUAGE sql VOLATILE SECURITY DEFINER
SET search_path = studio
AS $$
  INSERT INTO studio.workload_bindings AS b (tenant_id, binding_id, active)
  VALUES (p_tenant_id, p_binding_id, p_active)
  ON CONFLICT (tenant_id, binding_id) DO UPDATE SET active = p_active
$$;
ALTER FUNCTION studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN) FROM PUBLIC;
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ON FUNCTION studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN) TO %I', session_user);
END $$;
