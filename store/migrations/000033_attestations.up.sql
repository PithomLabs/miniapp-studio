-- 000033: durable attestations ledger (Increment 4). Connector
-- attestations were verified live but never stored: the claim
-- evaporated with the process. Each row records one attestation of
-- a subject (today: provider connections) by an attester, with
-- bounded validity and optional revocation. Rows are never updated
-- except for revocation; superseding means revoke + record anew.
-- Capability refresh consumes live rows as its second authoritative
-- source; refresh output still grants nothing.
CREATE TABLE studio.attestations (
  tenant_id   TEXT NOT NULL,
  id          TEXT NOT NULL,
  subject_kind TEXT NOT NULL CHECK (subject_kind IN ('connection')),
  provider    TEXT NOT NULL CHECK (provider <> ''),
  subject_ref TEXT NOT NULL CHECK (subject_ref <> ''),
  attested_by TEXT NOT NULL CHECK (attested_by <> ''),
  evidence    TEXT NOT NULL DEFAULT '',
  attested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at  TIMESTAMPTZ NOT NULL,
  revoked_at  TIMESTAMPTZ,
  CHECK (expires_at > attested_at),
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX attestations_subject ON studio.attestations (tenant_id, provider, subject_ref);
CREATE POLICY tenant_isolation ON studio.attestations
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.attestations ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.attestations FORCE ROW LEVEL SECURITY;
-- No DELETE grant (F35-14 posture for new F0 tables): revocation
-- is a flag update, and no code path deletes attestation rows.
GRANT SELECT, INSERT, UPDATE ON studio.attestations TO studio_app;
