-- 000059 down: restore the four-unit check. Fails if
-- 'minor' rows exist (loud, by design).
ALTER TABLE studio.orch_budgets
  DROP CONSTRAINT orch_budgets_unit;
ALTER TABLE studio.orch_budgets
  ADD CONSTRAINT orch_budgets_unit CHECK (unit IN ('bytes', 'tokens', 'milliseconds', 'counts'));
