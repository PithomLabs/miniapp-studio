-- 000052: K2 capability grants (provider-agnostic authorization records).
--
-- The grant is the kernel's authorization atom: subject (platform
-- identity) × object (opaque capability reference) × operations
-- (opaque names) × lifecycle state × expiry. The kernel attaches NO
-- provider semantics to object/operations (validated for shape only:
-- non-empty, bounded, no NUL); meaning lives in userland.
--
-- Lifecycle: pending → active → revoking → revoked, plus
-- pending → revoked (deny path). Only active authorizes. Expiry is
-- evaluated against database time (now()), never caller clocks.
-- Transitions are optimistic (version-guarded); concurrent
-- double-transitions fail closed.
--
-- No NUL-byte CHECK clauses: chr(0) cannot even be evaluated by
-- PostgreSQL (it raises "null character not permitted" itself), so
-- such a clause breaks every INSERT. NUL defense is Go-side
-- fail-fast (grants.checkRef) plus the text type's native input
-- rejection (fail closed) — no constraint needed.
CREATE TABLE studio.capability_grants (
  tenant_id    TEXT NOT NULL,
  id           TEXT NOT NULL,
  subject_type TEXT NOT NULL,
  subject_id   TEXT NOT NULL,
  object       TEXT NOT NULL CHECK (object <> '' AND length(object) <= 256),
  operations   TEXT[] NOT NULL,
  state        TEXT NOT NULL DEFAULT 'pending',
  expires_at   TIMESTAMPTZ,
  ceremony_ref TEXT NOT NULL DEFAULT '',
  created_by   TEXT NOT NULL DEFAULT '',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at   TIMESTAMPTZ,
  version      BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT capability_grants_subject CHECK (subject_type IN ('operator', 'service', 'workload')),
  CONSTRAINT capability_grants_subject_id CHECK (subject_id <> '' AND length(subject_id) <= 256),
  CONSTRAINT capability_grants_ops CHECK (array_length(operations, 1) >= 1),
  CONSTRAINT capability_grants_state CHECK (state IN ('pending', 'active', 'revoking', 'revoked')),
  CONSTRAINT capability_grants_version CHECK (version >= 1)
);
CREATE INDEX capability_grants_subject_idx ON studio.capability_grants (tenant_id, subject_type, subject_id, state);
CREATE POLICY tenant_isolation ON studio.capability_grants
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.capability_grants ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.capability_grants FORCE ROW LEVEL SECURITY;
-- App role: full lifecycle minus DELETE (terminal rows are retained
-- audit history; nothing ever deletes a grant).
GRANT SELECT, INSERT, UPDATE ON studio.capability_grants TO studio_app;

-- Subject existence oracle (SECURITY DEFINER): grants may only name
-- subjects that exist, are active, and belong to the same tenant.
-- Operators and workloads resolve against their binding tables;
-- service identities have no queryable registry yet, so the oracle
-- answers FALSE for services and issuance refuses them loudly
-- (fail-closed; a service registry is future work, not silent trust).
CREATE OR REPLACE FUNCTION studio.grant_subject_check(p_subject_type TEXT, p_tenant_id TEXT, p_subject_id TEXT)
RETURNS BOOLEAN
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = studio
AS $$
  SELECT CASE p_subject_type
    WHEN 'operator' THEN EXISTS (
      SELECT 1 FROM studio.operators AS o
      WHERE o.tenant_id = p_tenant_id AND o.binding_id = p_subject_id AND o.active
    )
    WHEN 'workload' THEN EXISTS (
      SELECT 1 FROM studio.workload_bindings AS b
      WHERE b.tenant_id = p_tenant_id AND b.binding_id = p_subject_id AND b.active
    )
    ELSE false
  END
$$;
ALTER FUNCTION studio.grant_subject_check(TEXT, TEXT, TEXT) OWNER TO studio_lookup;
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.grant_subject_check(TEXT, TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.grant_subject_check(TEXT, TEXT, TEXT) TO studio_app;
RESET ROLE;
DO $$ BEGIN
  IF has_function_privilege('public', 'studio.grant_subject_check(text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: PUBLIC EXECUTE on grant_subject_check';
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.grant_subject_check(text,text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks grant_subject_check EXECUTE';
  END IF;
END $$;
