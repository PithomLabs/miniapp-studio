-- 000040: Freeze switches (G6). Absence of a row means not frozen.
-- Reads are world-visible by design (every tenant must observe a global
-- freeze). Tenant-scope rows are API-managed; global-scope rows are
-- operator-managed via owner-terminal SQL until the operator-role design
-- lands (W2+), so modification policies admit only own-tenant rows.
CREATE TABLE studio.orch_freeze (
  scope_kind TEXT NOT NULL,
  scope_id   TEXT NOT NULL,
  tenant_id  TEXT NOT NULL DEFAULT '',
  reason     TEXT NOT NULL,
  set_by     TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (scope_kind, scope_id),
  CONSTRAINT orch_freeze_scope CHECK (scope_kind IN ('global', 'tenant')),
  CONSTRAINT orch_freeze_tenant CHECK (
    (scope_kind = 'global' AND tenant_id = '') OR
    (scope_kind = 'tenant' AND tenant_id = scope_id AND tenant_id <> '')
  )
);
CREATE POLICY freeze_read ON studio.orch_freeze FOR SELECT USING (true);
CREATE POLICY freeze_write ON studio.orch_freeze FOR ALL
  USING (scope_kind = 'tenant' AND tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (scope_kind = 'tenant' AND tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.orch_freeze ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.orch_freeze FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE, DELETE ON studio.orch_freeze TO studio_app;
