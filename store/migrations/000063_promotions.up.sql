-- 000063: promotions ledger (W9/V2P3-03).
--
-- Records governed promotion runs (ADR-0012): the manifest,
-- its digest, lifecycle status, and the take-source
-- overwrite trail. The (tenant, idem_key) row is the resume
-- anchor: a re-run with the same key + digest converges
-- (never duplicates); a different digest under a live key
-- is a foreign-promotion conflict (refuse, never merge).
-- No production cutover reads this table implicitly: it is
-- evidence + resume state, not an authority flip.

CREATE TABLE studio.promotions (
  tenant_id       TEXT NOT NULL,
  idem_key        TEXT NOT NULL,
  manifest        JSONB NOT NULL,
  manifest_digest TEXT NOT NULL,
  status          TEXT NOT NULL DEFAULT 'in-progress'
    CHECK (status IN ('in-progress', 'done', 'failed')),
  overwritten     JSONB NOT NULL DEFAULT '[]'::jsonb,
  started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at     TIMESTAMPTZ,
  PRIMARY KEY (tenant_id, idem_key)
);
CREATE POLICY tenant_isolation ON studio.promotions
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.promotions ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.promotions FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.promotions TO studio_app;
