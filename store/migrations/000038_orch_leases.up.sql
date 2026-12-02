-- 000038: Orchestrator leases (G3). One row per leased entity.
-- Epochs increase monotonically on every ownership transfer; expiry
-- uses Postgres now(), never instance wall clocks.
CREATE TABLE studio.orch_leases (
  entity_kind TEXT NOT NULL,
  entity_id   TEXT NOT NULL,
  tenant_id   TEXT NOT NULL,
  owner       TEXT NOT NULL,
  epoch       BIGINT NOT NULL DEFAULT 1,
  expires_at  TIMESTAMPTZ NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, entity_kind, entity_id),
  CONSTRAINT orch_leases_epoch CHECK (epoch >= 1)
);
CREATE POLICY tenant_isolation ON studio.orch_leases
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_leases ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_leases FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.orch_leases TO studio_app;
