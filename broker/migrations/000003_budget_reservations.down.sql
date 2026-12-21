DROP TABLE IF EXISTS studio.broker_budget_reservations;
ALTER TABLE studio.broker_budgets
  DROP CONSTRAINT IF EXISTS broker_budgets_reserved_nonneg;
ALTER TABLE studio.broker_budgets
  DROP COLUMN IF EXISTS reserved_minor;
