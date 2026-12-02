-- 000037: Transactional outbox (G1). Claimed exactly once via
-- FOR UPDATE SKIP LOCKED; claims expire for redispatch. Terminal rows
-- are purged only by the reaper (DELETE granted for that path).
CREATE TABLE studio.orch_outbox (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id   TEXT NOT NULL,
  dedup_key   TEXT NOT NULL,
  kind        TEXT NOT NULL,
  payload     JSONB NOT NULL DEFAULT '{}',
  state       TEXT NOT NULL DEFAULT 'queued',
  claimed_by  TEXT,
  claimed_at  TIMESTAMPTZ,
  attempts    INTEGER NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT orch_outbox_state CHECK (state IN ('queued', 'claimed', 'done', 'error')),
  UNIQUE (tenant_id, dedup_key)
);
CREATE INDEX orch_outbox_claim ON studio.orch_outbox (tenant_id, state, claimed_at)
  WHERE state IN ('queued', 'claimed');
CREATE POLICY tenant_isolation ON studio.orch_outbox
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_outbox FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE, DELETE ON studio.orch_outbox TO studio_app;
