-- PH2-06 reference Class A approval record (userland pattern).
--
-- This is NOT a second approval engine: Execb Flow approvals remain the
-- authority for Class D. The table exists so a Class A Command can validate
-- and consume a durable approval inside its own transaction with the same
-- invariants (principal, subject, revision, digest, permission, one-time use).
-- A Miniapp may substitute its own table with equivalent invariants.
--
-- Rows are created by the Miniapp's approval process (a human/owner
-- decision), never by the model or an MCP tool.
CREATE TABLE IF NOT EXISTS miniapp_approval_records (
  tenant_id   TEXT NOT NULL,
  approval_id TEXT NOT NULL,
  principal   TEXT NOT NULL,
  subject_id  TEXT NOT NULL,
  revision    BIGINT NOT NULL,
  digest      TEXT NOT NULL,
  permission  TEXT NOT NULL,
  consumed_at TIMESTAMPTZ NULL,
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, approval_id)
);

ALTER TABLE miniapp_approval_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE miniapp_approval_records FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS approval_tenant ON miniapp_approval_records;
CREATE POLICY approval_tenant ON miniapp_approval_records
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
