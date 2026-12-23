DROP INDEX IF EXISTS studio.broker_budget_reservations_one_settlement;
ALTER TABLE studio.broker_budget_reservations DROP COLUMN IF EXISTS effect_key;
