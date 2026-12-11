-- G2-06 step 4 (forced RLS, t1 evidence): ENABLE+FORCE
-- row-level security with tenant_isolation on
-- evidence_records (tenant column). Append/Query run in
-- tenant-armed transactions; the tenant predicate in Query
-- is retained as defense-in-depth.
ALTER TABLE evidence_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE evidence_records FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON evidence_records;
CREATE POLICY tenant_isolation ON evidence_records
  USING (tenant = current_setting('app.tenant_id', true))
  WITH CHECK (tenant = current_setting('app.tenant_id', true));
