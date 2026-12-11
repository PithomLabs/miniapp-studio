-- G2-06 step 4 (forced RLS, t1 approvals): ENABLE+FORCE
-- row-level security with tenant_isolation on
-- approvals_requests. The store arms app.tenant_id per
-- operation (tenant threaded through the Store interface);
-- the tenant predicate in every statement is retained as
-- defense-in-depth.
ALTER TABLE approvals_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE approvals_requests FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON approvals_requests;
CREATE POLICY tenant_isolation ON approvals_requests
  USING (tenant = current_setting('app.tenant_id', true))
  WITH CHECK (tenant = current_setting('app.tenant_id', true));
