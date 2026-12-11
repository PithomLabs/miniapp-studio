-- Revert G2-06 approvals RLS (step 4).
DROP POLICY IF EXISTS tenant_isolation ON approvals_requests;
ALTER TABLE approvals_requests NO FORCE ROW LEVEL SECURITY;
ALTER TABLE approvals_requests DISABLE ROW LEVEL SECURITY;
