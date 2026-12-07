-- 000056: intent contract digest + submit idempotency (plan2 V2P1-02).
--
-- digest: lowercase hex sha256 over the envelope-frozen Intent
-- Contract (studio-plan/v1). NOT NULL DEFAULT '' so the ALTER
-- applies over any pre-contract rows; every V2P1+ write sets a
-- real digest (the submit path refuses to persist otherwise).
-- idempotency_key: caller UUID per submit; UNIQUE per tenant so
-- redelivered submits converge on the existing row instead of
-- duplicating the intent. NULL (unset) never conflicts.
ALTER TABLE studio.intents
  ADD COLUMN digest TEXT NOT NULL DEFAULT '',
  ADD COLUMN idempotency_key TEXT;
ALTER TABLE studio.intents
  ADD CONSTRAINT intents_idem_uniq UNIQUE (tenant_id, idempotency_key);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'studio' AND table_name = 'intents'
      AND column_name IN ('digest', 'idempotency_key')
    HAVING count(*) = 2
  ) THEN
    RAISE EXCEPTION 'postcondition failed: studio.intents missing digest/idempotency_key';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'intents_idem_uniq'
  ) THEN
    RAISE EXCEPTION 'postcondition failed: intents_idem_uniq missing';
  END IF;
END $$;
