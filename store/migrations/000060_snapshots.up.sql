-- 000060: immutable source snapshots (plan2 V2P2-04).
--
-- source_snapshots: one row per content-addressed source tree
-- (PK (tenant, digest)). plan linkage pins which approved
-- plan version the tree was registered against;
-- derived_fingerprint carries the admit-derived v3 contract
-- digest for the cross-version check (V2P2-05+).
-- snapshot_files: content bytes per (snapshot, path).
-- IMMUTABLE BY GRANT: studio_app holds SELECT + INSERT only
-- (no UPDATE, no DELETE). New bytes = new digest = new rows;
-- history is never rewritten.
CREATE TABLE studio.source_snapshots (
  tenant_id          TEXT NOT NULL,
  digest             TEXT NOT NULL,
  project_id         TEXT NOT NULL,
  plan_id            TEXT NOT NULL,
  plan_version       BIGINT NOT NULL,
  manifest           JSONB NOT NULL,
  derived_fingerprint TEXT NOT NULL DEFAULT '',
  derived_contract   JSONB NOT NULL DEFAULT '{}'::jsonb,
  file_count         INTEGER NOT NULL,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, digest),
  CONSTRAINT snapshots_digest CHECK (digest LIKE 'sha256:%' AND length(digest) = 71),
  CONSTRAINT snapshots_version CHECK (plan_version >= 1),
  CONSTRAINT snapshots_files CHECK (file_count >= 0)
);
CREATE POLICY tenant_isolation ON studio.source_snapshots
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.source_snapshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.source_snapshots FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT ON studio.source_snapshots TO studio_app;

CREATE TABLE studio.snapshot_files (
  tenant_id       TEXT NOT NULL,
  snapshot_digest TEXT NOT NULL,
  path            TEXT NOT NULL CHECK (path <> ''),
  blob_digest     TEXT NOT NULL,
  bytes           BYTEA NOT NULL,
  PRIMARY KEY (tenant_id, snapshot_digest, path),
  FOREIGN KEY (tenant_id, snapshot_digest)
    REFERENCES studio.source_snapshots (tenant_id, digest) ON DELETE RESTRICT
);
CREATE POLICY tenant_isolation ON studio.snapshot_files
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.snapshot_files ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.snapshot_files FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT ON studio.snapshot_files TO studio_app;

-- Idempotency keys for code.register redelivery convergence.
ALTER TABLE studio.source_snapshots ADD COLUMN idempotency_key TEXT;
ALTER TABLE studio.source_snapshots
  ADD CONSTRAINT snapshots_idem_uniq UNIQUE (tenant_id, idempotency_key);

DO $$
BEGIN
  IF to_regclass('studio.source_snapshots') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.source_snapshots missing';
  END IF;
  IF to_regclass('studio.snapshot_files') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.snapshot_files missing';
  END IF;
  IF has_table_privilege('studio_app', 'studio.source_snapshots', 'UPDATE')
     OR has_table_privilege('studio_app', 'studio.source_snapshots', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: snapshots mutable by studio_app';
  END IF;
  IF has_table_privilege('studio_app', 'studio.snapshot_files', 'UPDATE')
     OR has_table_privilege('studio_app', 'studio.snapshot_files', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: snapshot_files mutable by studio_app';
  END IF;
END $$;
