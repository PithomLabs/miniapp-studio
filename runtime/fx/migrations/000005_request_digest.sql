-- ADR-0023: payload identity guard.
--
-- An attempt authorization is bound to the canonical request digest of the
-- effect request it authorizes. Reusing one idempotency identity (tenant,
-- namespace, op_key) for a DIFFERENT request is denied inside the same
-- authorization transaction that already linearizes grants against
-- revocation.
--
-- Rows predating this column carry '' (legacy): they never conflict, so
-- existing journal/authz history stays readable.
--
-- This remains authorization EVIDENCE. It carries no lease, adopt, fence or
-- result; K6/journal still gate execution.
ALTER TABLE miniapp_effect_attempt_authz
  ADD COLUMN IF NOT EXISTS request_digest TEXT NOT NULL DEFAULT '';
