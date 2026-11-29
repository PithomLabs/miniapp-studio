-- 000034: automation definitions (WP-R1). Versions are immutable:
-- definition, pins, and hashes can never change after insert; only
-- the lifecycle state advances. The freeze trigger enforces this at
-- the layer that matters; the Go service exposes no update path.
CREATE TABLE studio.automations (
  tenant_id       TEXT NOT NULL,
  name            TEXT NOT NULL,
  version         TEXT NOT NULL,
  definition      JSONB NOT NULL,
  definition_hash TEXT NOT NULL,
  pins            JSONB NOT NULL DEFAULT '[]',
  state           TEXT NOT NULL DEFAULT 'draft',
  created_by      TEXT NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, name, version),
  CONSTRAINT automations_nonempty CHECK (name <> '' AND version <> '' AND definition_hash <> '' AND created_by <> ''),
  CONSTRAINT automations_state CHECK (state IN ('draft', 'validated', 'active', 'suspended', 'deprecated', 'retired'))
);
CREATE OR REPLACE FUNCTION studio.automations_freeze() RETURNS trigger
  LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.definition IS DISTINCT FROM NEW.definition
     OR OLD.pins IS DISTINCT FROM NEW.pins
     OR OLD.definition_hash IS DISTINCT FROM NEW.definition_hash
     OR OLD.version IS DISTINCT FROM NEW.version
     OR OLD.created_by IS DISTINCT FROM NEW.created_by
     OR OLD.created_at IS DISTINCT FROM NEW.created_at THEN
    RAISE EXCEPTION 'automations: immutable version columns cannot change';
  END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER automations_freeze BEFORE UPDATE ON studio.automations
  FOR EACH ROW EXECUTE FUNCTION studio.automations_freeze();
CREATE POLICY tenant_isolation ON studio.automations
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.automations ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.automations FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.automations TO studio_app;
