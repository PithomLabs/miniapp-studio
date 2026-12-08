-- 000058: v2.2 approval requests + WebAuthn credentials (plan2 V2P1-04).
--
-- approval_requests: one row per human approval ceremony.
-- subject_digest pins the Studio-derived facts the owner
-- sees; any material change invalidates (lazy: every status
-- read and every completion re-validates currency).
-- One open (pending) request per (subject, type); redelivery
-- converges via the per-tenant idempotency key.
-- webauthn_credentials: enrolled platform-authenticator
-- credentials (ES256: x/y affine coordinates + clone-
-- detection sign count). Enrollment is owner-only.
CREATE TABLE studio.approval_requests (
  tenant_id      TEXT NOT NULL,
  id             TEXT NOT NULL,
  project_id     TEXT NOT NULL,
  subject_type   TEXT NOT NULL,
  subject_id     TEXT NOT NULL,
  subject_digest TEXT NOT NULL CHECK (subject_digest <> ''),
  scopes         TEXT[] NOT NULL DEFAULT '{}',
  state          TEXT NOT NULL DEFAULT 'pending',
  approver       TEXT NOT NULL DEFAULT '',
  decided_at     TIMESTAMPTZ,
  expires_at     TIMESTAMPTZ NOT NULL,
  idempotency_key TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT approval_requests_subject CHECK (subject_type IN ('intent', 'plan', 'capability', 'deploy')),
  CONSTRAINT approval_requests_state CHECK (state IN ('pending', 'approved', 'denied', 'expired'))
);
CREATE UNIQUE INDEX approval_requests_one_open
  ON studio.approval_requests (tenant_id, subject_type, subject_id)
  WHERE state = 'pending';
ALTER TABLE studio.approval_requests
  ADD CONSTRAINT approval_requests_idem_uniq UNIQUE (tenant_id, idempotency_key);
CREATE POLICY tenant_isolation ON studio.approval_requests
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.approval_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.approval_requests FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.approval_requests TO studio_app;

CREATE TABLE studio.webauthn_credentials (
  tenant_id     TEXT NOT NULL,
  credential_id TEXT NOT NULL,
  owner_binding TEXT NOT NULL CHECK (owner_binding <> ''),
  public_x      TEXT NOT NULL CHECK (public_x <> ''),
  public_y      TEXT NOT NULL CHECK (public_y <> ''),
  sign_count    BIGINT NOT NULL DEFAULT 0,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, credential_id)
);
CREATE POLICY tenant_isolation ON studio.webauthn_credentials
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.webauthn_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.webauthn_credentials FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.webauthn_credentials TO studio_app;

DO $$
BEGIN
  IF to_regclass('studio.approval_requests') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.approval_requests missing';
  END IF;
  IF to_regclass('studio.webauthn_credentials') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.webauthn_credentials missing';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_class WHERE relname = 'approval_requests_one_open') THEN
    RAISE EXCEPTION 'postcondition failed: approval_requests_one_open missing';
  END IF;
END $$;
