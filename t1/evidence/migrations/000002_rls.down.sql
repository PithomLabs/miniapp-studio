-- Revert G2-06 evidence RLS (step 4).
DROP POLICY IF EXISTS tenant_isolation ON evidence_records;
ALTER TABLE evidence_records NO FORCE ROW LEVEL SECURITY;
ALTER TABLE evidence_records DISABLE ROW LEVEL SECURITY;
