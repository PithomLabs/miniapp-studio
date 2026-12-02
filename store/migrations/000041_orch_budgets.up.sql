-- 000041: Budget records (G7). Units are the I-S6 canonical set.
-- consumed never exceeds ceiling through the API (enforced in Go with
-- a guarded UPDATE ... WHERE consumed + delta <= ceiling).
CREATE TABLE studio.orch_budgets (
  tenant_id TEXT NOT NULL,
  scope     TEXT NOT NULL,
  unit      TEXT NOT NULL,
  ceiling   BIGINT NOT NULL,
  consumed  BIGINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, scope, unit),
  CONSTRAINT orch_budgets_unit CHECK (unit IN ('bytes', 'tokens', 'milliseconds', 'counts')),
  CONSTRAINT orch_budgets_nonneg CHECK (ceiling >= 0 AND consumed >= 0)
);
CREATE POLICY tenant_isolation ON studio.orch_budgets
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_budgets ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_budgets FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.orch_budgets TO studio_app;
