-- 000004: settlement result recording (AR-01). A reservation's settled
-- amount is kept so a repeated settlement with a DIFFERENT amount is a
-- conflict instead of a silent no-op, and callers can audit an
-- already-settled no-op distinctly from a real settlement.
ALTER TABLE studio.broker_budget_reservations
  ADD COLUMN IF NOT EXISTS settled_minor BIGINT;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'broker_budget_reservations_settled_bound'
  ) THEN
    ALTER TABLE studio.broker_budget_reservations
      ADD CONSTRAINT broker_budget_reservations_settled_bound
      CHECK (settled_minor IS NULL OR (settled_minor >= 0 AND settled_minor <= amount_minor));
  END IF;
END $$;
