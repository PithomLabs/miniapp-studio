-- Revert G2-06 kernel RLS (step 1): drop policies, unforce, disable.
DROP POLICY IF EXISTS tenant_isolation ON kernel_audit_events;
DROP POLICY IF EXISTS tenant_isolation ON kernel_idempotency;
DROP POLICY IF EXISTS tenant_isolation ON kernel_effects;
DROP POLICY IF EXISTS tenant_isolation ON kernel_attempts;
DROP POLICY IF EXISTS tenant_isolation ON kernel_receipts;
DROP POLICY IF EXISTS tenant_isolation ON kernel_cursors;
DROP POLICY IF EXISTS tenant_isolation ON kernel_tick_controls;
ALTER TABLE kernel_audit_events NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_audit_events DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_idempotency NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_idempotency DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_effects NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_effects DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_attempts NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_attempts DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_receipts NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_receipts DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_cursors NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_cursors DISABLE ROW LEVEL SECURITY;
ALTER TABLE kernel_tick_controls NO FORCE ROW LEVEL SECURITY;
ALTER TABLE kernel_tick_controls DISABLE ROW LEVEL SECURITY;

DELETE FROM kernel_schema_migrations WHERE version = '000008_rls.up.sql';
