-- 000055: v2.2 SOS core tables (projects, intents, plans, skill_versions).
--
-- Phase 0 substrate for the agent-driven framework (plan2 V2P0-04,
-- ADR-0008). Follow-on tables (snapshots, validation_runs, prs,
-- promotions, handoffs, maintenance) arrive in later phases on this
-- same pattern. Conventions mirror 000052: TEXT ids, tenant scope +
-- forced RLS, CHECK-gated states, version column, app role without
-- DELETE (intent/plan history is never destroyed — supersede, never
-- mutate).
CREATE TABLE studio.projects (
  tenant_id  TEXT NOT NULL,
  id         TEXT NOT NULL,
  name       TEXT NOT NULL CHECK (name <> '' AND length(name) <= 128),
  workspace  TEXT NOT NULL DEFAULT '',
  profile    TEXT NOT NULL DEFAULT 'local',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  version    BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT projects_profile CHECK (profile IN ('local', 'production-connected', 'hosted-later')),
  CONSTRAINT projects_version CHECK (version >= 1)
);
CREATE POLICY tenant_isolation ON studio.projects
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.projects FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.projects TO studio_app;

CREATE TABLE studio.intents (
  tenant_id    TEXT NOT NULL,
  id           TEXT NOT NULL,
  project_id   TEXT NOT NULL,
  title        TEXT NOT NULL CHECK (title <> '' AND length(title) <= 200),
  narrative    TEXT NOT NULL DEFAULT '',
  business_ctx JSONB NOT NULL DEFAULT '{}'::jsonb,
  contract_rev TEXT NOT NULL DEFAULT 'studio-plan/v1',
  ir           JSONB NOT NULL DEFAULT '{}'::jsonb,
  state        TEXT NOT NULL DEFAULT 'submitted',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  version      BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, project_id) REFERENCES studio.projects (tenant_id, id) ON DELETE RESTRICT,
  CONSTRAINT intents_state CHECK (state IN ('submitted', 'approved', 'superseded')),
  CONSTRAINT intents_version CHECK (version >= 1)
);
CREATE INDEX intents_project_idx ON studio.intents (tenant_id, project_id, state);
CREATE POLICY tenant_isolation ON studio.intents
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.intents ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.intents FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.intents TO studio_app;

CREATE TABLE studio.plans (
  tenant_id    TEXT NOT NULL,
  id           TEXT NOT NULL,
  intent_id    TEXT NOT NULL,
  version      BIGINT NOT NULL DEFAULT 1,
  markdown     TEXT NOT NULL DEFAULT '',
  plan_digest  TEXT NOT NULL DEFAULT '',
  classes      TEXT[] NOT NULL DEFAULT '{}',
  capabilities TEXT[] NOT NULL DEFAULT '{}',
  budget_minor BIGINT,
  summary      TEXT NOT NULL DEFAULT '',
  state        TEXT NOT NULL DEFAULT 'draft',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, intent_id) REFERENCES studio.intents (tenant_id, id) ON DELETE RESTRICT,
  CONSTRAINT plans_state CHECK (state IN ('draft', 'proposed', 'approved', 'superseded')),
  CONSTRAINT plans_version CHECK (version >= 1),
  CONSTRAINT plans_classes CHECK (classes <@ ARRAY['A', 'B', 'C', 'D'])
);
CREATE INDEX plans_intent_idx ON studio.plans (tenant_id, intent_id, state);
CREATE POLICY tenant_isolation ON studio.plans
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.plans ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.plans FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.plans TO studio_app;

CREATE TABLE studio.skill_versions (
  tenant_id    TEXT NOT NULL,
  name         TEXT NOT NULL CHECK (name <> '' AND length(name) <= 128),
  version      TEXT NOT NULL CHECK (version <> '' AND length(version) <= 32),
  fingerprint  TEXT NOT NULL DEFAULT '',
  git_rev      TEXT NOT NULL DEFAULT '',
  summary      TEXT NOT NULL DEFAULT '',
  placement    TEXT NOT NULL DEFAULT 'repo',
  framework_min TEXT NOT NULL DEFAULT '',
  activated    BOOLEAN NOT NULL DEFAULT FALSE,
  metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, name, version)
);
CREATE INDEX skill_versions_active_idx ON studio.skill_versions (tenant_id, name) WHERE activated;
CREATE POLICY tenant_isolation ON studio.skill_versions
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.skill_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.skill_versions FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.skill_versions TO studio_app;

DO $$ BEGIN
  IF to_regclass('studio.projects') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.projects missing';
  END IF;
  IF to_regclass('studio.intents') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.intents missing';
  END IF;
  IF to_regclass('studio.plans') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.plans missing';
  END IF;
  IF to_regclass('studio.skill_versions') IS NULL THEN
    RAISE EXCEPTION 'postcondition failed: studio.skill_versions missing';
  END IF;
  IF (SELECT count(*) FROM pg_tables WHERE schemaname = 'studio' AND tablename IN ('projects', 'intents', 'plans', 'skill_versions') AND rowsecurity) <> 4 THEN
    RAISE EXCEPTION 'postcondition failed: RLS missing on some SOS core table';
  END IF;
  IF has_table_privilege('studio_app', 'studio.projects', 'DELETE')
     OR has_table_privilege('studio_app', 'studio.intents', 'DELETE')
     OR has_table_privilege('studio_app', 'studio.plans', 'DELETE')
     OR has_table_privilege('studio_app', 'studio.skill_versions', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app retains DELETE on SOS core';
  END IF;
END $$;
