-- 000005 (R25-01): per-effect settlement identity.
--
-- A provider send is one effect, but a crash/retry can leave several durable
-- holds for it (attempt-1, attempt-2, ...). Converting two of them to spend
-- double-charges the budget. The operator's check-then-act cannot enforce
-- this under concurrency; the database can: at most ONE settled reservation
-- per (tenant, effect_key).
--
-- Deployment note: the non-concurrent index build takes a SHARE lock on the
-- reservation table for its duration; apply before deploying the binary.
--
-- effect_key is supplied by the settlement caller (the operator derives it
-- from the reservation identity). Rows settled before this migration have a
-- NULL key and are grandfathered (excluded by the partial index).
ALTER TABLE studio.broker_budget_reservations
  ADD COLUMN IF NOT EXISTS effect_key TEXT;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_indexes
    WHERE schemaname = 'studio' AND indexname = 'broker_budget_reservations_one_settlement') THEN
    CREATE UNIQUE INDEX broker_budget_reservations_one_settlement
      ON studio.broker_budget_reservations (tenant_id, effect_key)
      WHERE state = 'settled' AND effect_key IS NOT NULL;
  END IF;
END $$;

-- Postcondition: the invariant exists with the exact predicate (a same-named
-- index with a wrong definition must not satisfy this).
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_indexes
    WHERE schemaname = 'studio' AND indexname = 'broker_budget_reservations_one_settlement'
      AND indexdef LIKE '%(tenant_id, effect_key)%'
      AND indexdef LIKE '%state = ''settled''%'
      AND indexdef LIKE '%effect_key IS NOT NULL%') THEN
    RAISE EXCEPTION 'postcondition failed: per-effect settlement index missing or malformed';
  END IF;
END $$;
