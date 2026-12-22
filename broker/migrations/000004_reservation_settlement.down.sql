ALTER TABLE studio.broker_budget_reservations
  DROP CONSTRAINT IF EXISTS broker_budget_reservations_settled_bound;
ALTER TABLE studio.broker_budget_reservations
  DROP COLUMN IF EXISTS settled_minor;
