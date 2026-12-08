-- 000057 down: drop plan submit columns and constraints.
DROP INDEX IF EXISTS studio.plans_one_active;
ALTER TABLE studio.plans DROP CONSTRAINT IF EXISTS plans_idem_uniq;
ALTER TABLE studio.plans DROP COLUMN IF EXISTS contract_rev;
ALTER TABLE studio.plans DROP COLUMN IF EXISTS idempotency_key;
