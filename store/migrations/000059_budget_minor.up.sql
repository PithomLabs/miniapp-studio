-- 000059: money unit for budgets (plan2 V2P1-07).
--
-- Phase 1 schema review decision (plan2 §11): EXTEND
-- orch_budgets, no duplicate ledger. The I-S6 canonical set
-- gains 'minor' (integer USD cents, fixed-point by
-- construction) because plan budget asks are denominated in
-- money and no existing unit represents it. Down restores
-- the four-unit check; it fails loudly if 'minor' rows
-- exist (their spend history must not silently vanish).
ALTER TABLE studio.orch_budgets
  DROP CONSTRAINT orch_budgets_unit;
ALTER TABLE studio.orch_budgets
  ADD CONSTRAINT orch_budgets_unit CHECK (unit IN ('bytes', 'tokens', 'milliseconds', 'counts', 'minor'));

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'orch_budgets_unit'
      AND pg_get_constraintdef(oid) LIKE '%minor%'
  ) THEN
    RAISE EXCEPTION 'postcondition failed: minor unit missing';
  END IF;
END $$;
