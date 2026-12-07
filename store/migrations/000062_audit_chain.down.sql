-- 000062 down: drop the audit chain (trigger + functions +
-- columns). Existing rows keep their values until the columns
-- drop; nothing else references them. pgcrypto stays (shared).

DROP TRIGGER IF EXISTS audit_chain_bi ON app.audit_events;
DROP FUNCTION IF EXISTS app.verify_audit_chain(TEXT);
DROP FUNCTION IF EXISTS app.audit_chain_trigger();
ALTER TABLE app.audit_events DROP COLUMN IF EXISTS prev_hash;
ALTER TABLE app.audit_events DROP COLUMN IF EXISTS this_hash;
