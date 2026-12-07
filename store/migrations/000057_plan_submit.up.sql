-- 000057: plan submit idempotency + one-active-version (plan2 V2P1-03).
--
-- idempotency_key: caller UUID per submit; UNIQUE per tenant so
-- redelivery converges. contract_rev: frozen contract version
-- carried on the row (mirrors intents). plans_one_active: at
-- most one non-superseded plan version per (tenant, intent) —
-- new versions supersede, never mutate or duplicate.
ALTER TABLE studio.plans
  ADD COLUMN idempotency_key TEXT,
  ADD COLUMN contract_rev TEXT NOT NULL DEFAULT 'studio-plan/v1';
ALTER TABLE studio.plans
  ADD CONSTRAINT plans_idem_uniq UNIQUE (tenant_id, idempotency_key);
CREATE UNIQUE INDEX plans_one_active
  ON studio.plans (tenant_id, intent_id)
  WHERE state <> 'superseded';

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'plans_idem_uniq'
  ) THEN
    RAISE EXCEPTION 'postcondition failed: plans_idem_uniq missing';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_class WHERE relname = 'plans_one_active'
  ) THEN
    RAISE EXCEPTION 'postcondition failed: plans_one_active missing';
  END IF;
END $$;
