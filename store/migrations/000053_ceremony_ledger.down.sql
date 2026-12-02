-- 000053 DOWN: remove the ceremony ledger. Drops the privileged
-- functions first, then the table. Never grants anything: rollback
-- removes capability, it must not widen access.
DROP FUNCTION IF EXISTS studio.ceremony_consume(TEXT, TEXT, TEXT);
DROP FUNCTION IF EXISTS studio.ceremony_register(TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT);
DROP TABLE IF EXISTS studio.grant_ceremonies;
