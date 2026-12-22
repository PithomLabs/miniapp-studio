-- 000002_receipts_chain: tamper-evident receipts hash chain + per-tenant
-- head (owner decision OD-24-02).
--
-- Scope: the receipts layer ONLY. The frozen kernel K4 audit ledger
-- (app.audit_events) is not touched; it stays append-only but unchained.
-- Each receipt written through receipts.Emitter writes one link here in
-- the SAME tenant transaction as its audit row, so a receipt and its chain
-- link commit or roll back together. An external ed25519-signed checkpoint
-- (receipts/checkpoint.go) anchors the tip out of band.
--
-- Objects (studio schema, the Studio-owned schema; this chain owns them):
--   studio.receipts_chain        append-only links, PK (tenant_id, seq)
--   studio.receipts_chain_heads  one row per tenant: last seq + hash
--
-- Serialization: appends take SELECT ... FOR UPDATE on the tenant's head
-- row, so concurrent appends for one tenant serialize (no duplicate seq,
-- no fork). The head row is inserted at seq 0 / 64-hex-zero genesis on
-- first append.
--
-- Privileges: the application role may only append. UPDATE/DELETE on the
-- chain are never granted, and RLS is ENABLED + FORCED so even a table
-- owner is subject to tenant isolation (no owner bypass for the app role).
-- The head table needs UPDATE (advance the tip) but never DELETE.
--
-- Prerequisites (fail loudly): studio_app exists and app.audit_events
-- exists (000001 already enforces both; repeated here because this
-- migration is meaningless without the receipt path it chains).

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'studio_app') THEN
    RAISE EXCEPTION 'precondition failed: studio_app missing (provision the application role before this chain runs)';
  END IF;
  IF to_regclass('app.audit_events') IS NULL THEN
    RAISE EXCEPTION 'precondition failed: app.audit_events missing (apply the framework baseline before this chain runs)';
  END IF;
END $$;

-- Append-only chain. Every hashed field is NOT NULL: a NULL would make the
-- canonical encoding ambiguous. Hashes are lowercase 64-hex (the Go encoder
-- emits hex.EncodeToString of a SHA-256); the CHECK keeps hand-written rows
-- honest.
-- The studio schema is Studio-owned: create it when this chain runs first
-- (the grants and broker chains do the same; IF NOT EXISTS is a no-op
-- otherwise).
CREATE SCHEMA IF NOT EXISTS studio;
CREATE TABLE IF NOT EXISTS studio.receipts_chain (
  tenant_id      TEXT NOT NULL,
  seq            BIGINT NOT NULL CHECK (seq >= 1),
  prev_hash      TEXT NOT NULL CHECK (prev_hash ~ '^[0-9a-f]{64}$'),
  hash           TEXT NOT NULL CHECK (hash ~ '^[0-9a-f]{64}$'),
  action         TEXT NOT NULL,
  outcome        TEXT NOT NULL,
  object         TEXT NOT NULL,
  details_digest TEXT NOT NULL CHECK (details_digest ~ '^[0-9a-f]{64}$'),
  authority_kind TEXT NOT NULL,
  authority_id   TEXT NOT NULL,
  recorded_at    TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, seq)
);

-- One head per tenant. seq 0 / genesis hash exists before the first link.
CREATE TABLE IF NOT EXISTS studio.receipts_chain_heads (
  tenant_id TEXT PRIMARY KEY,
  seq       BIGINT NOT NULL CHECK (seq >= 0),
  hash      TEXT NOT NULL CHECK (hash ~ '^[0-9a-f]{64}$')
);

DROP POLICY IF EXISTS tenant_isolation ON studio.receipts_chain;
CREATE POLICY tenant_isolation ON studio.receipts_chain
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.receipts_chain ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.receipts_chain FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON studio.receipts_chain_heads;
CREATE POLICY tenant_isolation ON studio.receipts_chain_heads
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.receipts_chain_heads ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.receipts_chain_heads FORCE ROW LEVEL SECURITY;

-- Append-only: SELECT for verification, INSERT for appends. No UPDATE, no
-- DELETE (history is retained evidence).
GRANT SELECT, INSERT ON studio.receipts_chain TO studio_app;
-- The head is advanced in the append transaction; still no DELETE.
GRANT SELECT, INSERT, UPDATE ON studio.receipts_chain_heads TO studio_app;

-- Test-role mirror, disposable run databases ONLY. The receipts chain is a
-- migration prerequisite of the grants and broker chains, and their DB
-- suites emit real receipts through studio_app_test; that role's privilege
-- mirror (dbenv.GrantTestPrivileges) is a fixed list owned elsewhere and
-- cannot learn about these two tables from this card. The grant is confined
-- to the run-database name pattern exactly like GrantTestPrivileges, so no
-- production database (which never matches) is ever affected. The test role
-- never exists on production branches.
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'studio_app_test')
     AND current_database() ~ '^studio_test_run_' THEN
    GRANT SELECT, INSERT ON studio.receipts_chain TO studio_app_test;
    GRANT SELECT, INSERT, UPDATE ON studio.receipts_chain_heads TO studio_app_test;
  END IF;
END $$;

-- Postconditions: isolation and append-only shape must hold exactly.
DO $$ BEGIN
  IF NOT (SELECT relrowsecurity FROM pg_class WHERE oid = 'studio.receipts_chain'::regclass) THEN
    RAISE EXCEPTION 'postcondition failed: receipts_chain RLS not enabled';
  END IF;
  IF NOT (SELECT relforcerowsecurity FROM pg_class WHERE oid = 'studio.receipts_chain'::regclass) THEN
    RAISE EXCEPTION 'postcondition failed: receipts_chain RLS not forced';
  END IF;
  IF NOT (SELECT relrowsecurity FROM pg_class WHERE oid = 'studio.receipts_chain_heads'::regclass) THEN
    RAISE EXCEPTION 'postcondition failed: receipts_chain_heads RLS not enabled';
  END IF;
  IF NOT (SELECT relforcerowsecurity FROM pg_class WHERE oid = 'studio.receipts_chain_heads'::regclass) THEN
    RAISE EXCEPTION 'postcondition failed: receipts_chain_heads RLS not forced';
  END IF;
  IF has_table_privilege('studio_app', 'studio.receipts_chain', 'UPDATE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app holds receipts_chain UPDATE';
  END IF;
  IF has_table_privilege('studio_app', 'studio.receipts_chain', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app holds receipts_chain DELETE';
  END IF;
  IF has_table_privilege('studio_app', 'studio.receipts_chain_heads', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app holds receipts_chain_heads DELETE';
  END IF;
END $$;
