-- 000039: Orchestrator dedup keys (G2). First-write-wins: the unique
-- key records the single decided result. Stale keys are purged only by
-- the reaper (DELETE granted for that path).
CREATE TABLE studio.orch_dedup (
  tenant_id  TEXT NOT NULL,
  dedup_key  TEXT NOT NULL,
  result     JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, dedup_key)
);
CREATE POLICY tenant_isolation ON studio.orch_dedup
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_dedup ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_dedup FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, DELETE ON studio.orch_dedup TO studio_app;
