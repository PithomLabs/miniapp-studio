-- 000036: Orchestrator journal (G1/G9). Append-only transition log.
-- Orchestrator rows carry the lease owner+epoch the transition verified
-- under (required by orch.Append). lease_owner/epoch stay nullable for
-- unleashed system records (lifecycle receipts via JournalRecorder).
-- Kinds: effect (executed-only, post-effect), refusal, void, cancel.
-- No UPDATE/DELETE grants: append-only enforced at privilege level.
CREATE TABLE studio.orch_journal (
  seq         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id   TEXT NOT NULL,
  entity_kind TEXT NOT NULL,
  entity_id   TEXT NOT NULL,
  kind        TEXT NOT NULL,
  lease_owner TEXT,
  lease_epoch BIGINT,
  payload     JSONB NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT orch_journal_kind CHECK (kind IN ('effect', 'refusal', 'void', 'cancel'))
);
CREATE INDEX orch_journal_entity ON studio.orch_journal (tenant_id, entity_kind, entity_id, seq);
CREATE POLICY tenant_isolation ON studio.orch_journal
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_journal ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_journal FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT ON studio.orch_journal TO studio_app;
