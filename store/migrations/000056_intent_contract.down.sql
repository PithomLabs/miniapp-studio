-- 000056 down: drop intent contract columns (reverse order).
ALTER TABLE studio.intents DROP CONSTRAINT IF EXISTS intents_idem_uniq;
ALTER TABLE studio.intents DROP COLUMN IF EXISTS idempotency_key;
ALTER TABLE studio.intents DROP COLUMN IF EXISTS digest;
