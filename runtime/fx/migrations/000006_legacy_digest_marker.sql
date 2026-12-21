-- R5-F02: the legacy exception is limited to rows that predate payload
-- binding. The explicit marker makes the exception auditable, and the CHECK
-- makes marker and digest mutually consistent, so no new unbound row is
-- possible.
--
-- Grandfathering: a historical row's original payload was never recorded, so
-- full payload-conflict protection CANNOT be claimed for those identities.
-- They remain readable; new attempts bind normally.
ALTER TABLE miniapp_effect_attempt_authz
  ADD COLUMN IF NOT EXISTS legacy BOOLEAN NOT NULL DEFAULT false;

UPDATE miniapp_effect_attempt_authz
   SET legacy = true
 WHERE request_digest = '' AND legacy = false;

ALTER TABLE miniapp_effect_attempt_authz
  DROP CONSTRAINT IF EXISTS request_digest_binding;

ALTER TABLE miniapp_effect_attempt_authz
  ADD CONSTRAINT request_digest_binding CHECK (
    (legacy AND request_digest = '')
    OR
    (NOT legacy AND request_digest <> '')
  );
