-- 000035: W1 DBOS pilot waits (bounded pilot scope). Wait
-- registrations resolve tenant-scoped run IDs for signaling;
-- markers record decided outcomes exactly once. No business
-- tables are touched; no DELETE grant.
CREATE TABLE studio.pilot_waits (
  tenant_id  TEXT NOT NULL,
  entity     TEXT NOT NULL,
  wait_kind  TEXT NOT NULL,
  run_id     TEXT NOT NULL,
  state      TEXT NOT NULL DEFAULT 'registered',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  decided_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id, entity, wait_kind),
  UNIQUE (run_id),
  CONSTRAINT pilot_waits_state CHECK (state IN ('registered', 'decided', 'timeout', 'cancelled', 'error'))
);
CREATE TABLE studio.pilot_markers (
  run_id      TEXT NOT NULL PRIMARY KEY,
  tenant_id   TEXT NOT NULL,
  wait_kind   TEXT NOT NULL,
  outcome     TEXT NOT NULL,
  payload     TEXT NOT NULL DEFAULT '',
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT pilot_markers_outcome CHECK (outcome IN ('decided', 'timeout', 'error'))
);
CREATE POLICY tenant_isolation ON studio.pilot_waits
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.pilot_waits ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.pilot_waits FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON studio.pilot_markers
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.pilot_markers ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.pilot_markers FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.pilot_waits TO studio_app;
GRANT SELECT, INSERT, UPDATE ON studio.pilot_markers TO studio_app;
