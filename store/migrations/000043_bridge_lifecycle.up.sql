-- 000043: Bridge lifecycle (G12). One record per tenant/workspace/
-- connection boundary: the Bridge identity, its state, and the verified
-- connection allow-list (never allow-all).
CREATE TABLE studio.bridge_lifecycle (
  tenant_id  TEXT NOT NULL,
  workspace  TEXT NOT NULL,
  connection TEXT NOT NULL,
  bridge_id  TEXT NOT NULL,
  state      TEXT NOT NULL DEFAULT 'provisioning',
  allow_list JSONB NOT NULL DEFAULT '[]',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, workspace, connection),
  CONSTRAINT bridge_state CHECK (state IN ('provisioning', 'ready', 'suspended', 'retired'))
);
CREATE POLICY tenant_isolation ON studio.bridge_lifecycle
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.bridge_lifecycle ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.bridge_lifecycle FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.bridge_lifecycle TO studio_app;
