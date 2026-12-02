-- 000046: W2 prompt bundles + blob retention pins (R5/R13).
--
-- Bundles are pre-build intake artifacts: manifest JSONB carries the
-- full §5 schema, digest is SHA-256 over the canonical manifest.
-- A JSONB manifest cannot FK its blob list, so retention is pinned
-- relationally: prompt_bundle_blobs references BOTH the bundle and
-- artifact_blobs. GC rule (enforced by the pin-aware reaper
-- predicate, tested): a blob is collectible only when NO junction
-- row references it. Bundles are never deleted (invalidation is a
-- status change); junction DELETE is withheld from studio_app, so
-- pin release needs a future retention slice — recorded as a W6
-- follow-up, not silent growth.
CREATE TABLE studio.prompt_bundles (
  tenant_id   TEXT NOT NULL,
  manifest_id TEXT NOT NULL,
  manifest    JSONB NOT NULL,
  digest      TEXT NOT NULL,
  status      TEXT NOT NULL DEFAULT 'candidate',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, manifest_id),
  CONSTRAINT prompt_bundles_status
    CHECK (status IN ('candidate', 'frozen', 'clarify', 'superseded'))
);
CREATE TABLE studio.prompt_bundle_blobs (
  tenant_id   TEXT NOT NULL,
  manifest_id TEXT NOT NULL,
  digest      TEXT NOT NULL,
  PRIMARY KEY (tenant_id, manifest_id, digest),
  FOREIGN KEY (tenant_id, manifest_id)
    REFERENCES studio.prompt_bundles (tenant_id, manifest_id)
    ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, digest)
    REFERENCES studio.artifact_blobs (tenant_id, digest)
    ON DELETE RESTRICT
);
CREATE POLICY tenant_isolation ON studio.prompt_bundles
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.prompt_bundles ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.prompt_bundles FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON studio.prompt_bundle_blobs
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.prompt_bundle_blobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.prompt_bundle_blobs FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.prompt_bundles TO studio_app;
GRANT SELECT, INSERT ON studio.prompt_bundle_blobs TO studio_app;
