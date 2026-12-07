-- 000061: validation runs + per-check rows (plan2 V2P2-05).
--
-- validation_runs: one row per validate.run. Snapshot FK
-- enforces registered-only runs at the database (defense in
-- depth behind the service lookup). Partial unique: one
-- ACTIVE (queued/running) run per snapshot — concurrent
-- requests join, never fork; reruns mint new ids.
-- validation_checks: one row per (run, check) with verdict
-- + evidence. Runs/checks are append-only (no UPDATE/DELETE
-- for studio_app — reruns are new rows, never edits).
CREATE TABLE studio.validation_runs (
  tenant_id      TEXT NOT NULL,
  id             TEXT NOT NULL,
  project_id     TEXT NOT NULL,
  snapshot_digest TEXT NOT NULL,
  validator_set  TEXT NOT NULL DEFAULT 'default',
  state          TEXT NOT NULL DEFAULT 'queued',
  validators     JSONB NOT NULL DEFAULT '[]'::jsonb,
  started_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at    TIMESTAMPTZ,
  idempotency_key TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, snapshot_digest)
    REFERENCES studio.source_snapshots (tenant_id, digest) ON DELETE RESTRICT,
  CONSTRAINT validation_runs_state CHECK (state IN ('queued', 'running', 'passed', 'failed'))
);
CREATE UNIQUE INDEX validation_runs_one_active
  ON studio.validation_runs (tenant_id, snapshot_digest)
  WHERE state IN ('queued', 'running');
ALTER TABLE studio.validation_runs
  ADD CONSTRAINT validation_runs_idem_uniq UNIQUE (tenant_id, idempotency_key);
CREATE POLICY tenant_isolation ON studio.validation_runs
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.validation_runs ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.validation_runs FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.validation_runs TO studio_app;

CREATE TABLE studio.validation_checks (
  tenant_id TEXT NOT NULL,
  run_id    TEXT NOT NULL,
  name      TEXT NOT NULL CHECK (name <> ''),
  version   TEXT NOT NULL DEFAULT '',
  verdict   TEXT NOT NULL CHECK (verdict IN ('pass', 'fail')),
  evidence  JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, run_id, name),
  FOREIGN KEY (tenant_id, run_id)
    REFERENCES studio.validation_runs (tenant_id, id) ON DELETE RESTRICT
);
CREATE POLICY tenant_isolation ON studio.validation_checks
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.validation_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.validation_checks FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT ON studio.validation_checks TO studio_app;

DO $$
BEGIN
  IF to_regclass('studio.validation_runs') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.validation_runs missing';
  END IF;
  IF to_regclass('studio.validation_checks') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.validation_checks missing';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_class WHERE relname = 'validation_runs_one_active') THEN
    RAISE EXCEPTION 'postcondition failed: validation_runs_one_active missing';
  END IF;
  IF has_table_privilege('studio_app', 'studio.validation_runs', 'DELETE')
     OR has_table_privilege('studio_app', 'studio.validation_checks', 'UPDATE')
     OR has_table_privilege('studio_app', 'studio.validation_checks', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: runs/checks not append-only';
  END IF;
END $$;
