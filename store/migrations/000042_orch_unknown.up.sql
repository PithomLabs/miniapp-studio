-- 000042: UNKNOWN quarantine (G10). Ambiguous provider outcomes land here
-- instead of being retried blindly; reconciliation resolves them on evidence.
CREATE TABLE studio.orch_unknown (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id   TEXT NOT NULL,
  entity_kind TEXT NOT NULL,
  entity_id   TEXT NOT NULL,
  dedup_key   TEXT NOT NULL,
  detail      JSONB NOT NULL DEFAULT '{}',
  state       TEXT NOT NULL DEFAULT 'open',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at TIMESTAMPTZ,
  CONSTRAINT orch_unknown_state CHECK (state IN ('open', 'reconciled', 'expired')),
  UNIQUE (tenant_id, dedup_key)
);
CREATE INDEX orch_unknown_open ON studio.orch_unknown (tenant_id, state, created_at)
  WHERE state = 'open';
CREATE POLICY tenant_isolation ON studio.orch_unknown
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_unknown ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_unknown FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.orch_unknown TO studio_app;
