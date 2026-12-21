-- 000003: pre-send budget reservations over the ONE broker budget
-- authority (no second ledger). A reservation holds cap room while a
-- provider attempt is in flight; settle converts it to spend, release
-- returns it. The budget row remains the single accounting source.
ALTER TABLE studio.broker_budgets
  ADD COLUMN IF NOT EXISTS reserved_minor BIGINT NOT NULL DEFAULT 0;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'broker_budgets_reserved_nonneg'
  ) THEN
    ALTER TABLE studio.broker_budgets
      ADD CONSTRAINT broker_budgets_reserved_nonneg CHECK (reserved_minor >= 0);
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS studio.broker_budget_reservations (
  tenant_id      TEXT NOT NULL,
  reservation_id TEXT NOT NULL,
  scope          TEXT NOT NULL,
  amount_minor   BIGINT NOT NULL CHECK (amount_minor >= 0),
  state          TEXT NOT NULL CHECK (state IN ('reserved', 'settled', 'released')),
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, reservation_id)
);

CREATE POLICY tenant_isolation ON studio.broker_budget_reservations
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.broker_budget_reservations ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.broker_budget_reservations FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.broker_budget_reservations TO studio_app;
