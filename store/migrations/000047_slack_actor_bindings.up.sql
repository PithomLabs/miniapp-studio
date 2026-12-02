-- 000047: W2 Slack actor bindings (R8, gate-3 settlement).
--
-- The single authoritative Slack-user → tenant/task map. Keyed by
-- (tenant, team, user, scope): workspace/team identity is part of
-- authorization — the same user ID from another team matches
-- nothing. task_scope '*' means tenant-wide; any other value names
-- one task. `credential` names the broker-held outbound token bound
-- to this tenant+team installation (no token bytes here, ever).
-- Rows are owner-seeded; an empty table refuses every actor
-- (fail-closed start). Runtime role reads only.
CREATE TABLE studio.slack_actor_bindings (
  tenant_id     TEXT NOT NULL,
  slack_team_id TEXT NOT NULL,
  slack_user_id TEXT NOT NULL,
  task_scope    TEXT NOT NULL DEFAULT '*',
  credential    TEXT NOT NULL DEFAULT '',
  created_by    TEXT NOT NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, slack_team_id, slack_user_id, task_scope),
  CONSTRAINT slack_actor_bindings_scope CHECK (task_scope <> '')
);
CREATE POLICY tenant_isolation ON studio.slack_actor_bindings
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.slack_actor_bindings ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.slack_actor_bindings FORCE ROW LEVEL SECURITY;
GRANT SELECT ON studio.slack_actor_bindings TO studio_app;

-- Actor resolution for the Events receiver: the receiver knows the
-- Slack (team, user) but not the Studio tenant, so RLS-scoped reads
-- cannot find the binding. This definer function (session_lookup
-- precedent) resolves exactly one binding for exact args — no
-- enumeration, no tenant wildcard. Callers deny on zero rows.
CREATE FUNCTION studio.slack_binding_for_actor(p_team TEXT, p_user TEXT)
RETURNS TABLE (tenant_id TEXT, task_scope TEXT, credential TEXT)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = studio
AS $$
  SELECT b.tenant_id, b.task_scope, b.credential
  FROM studio.slack_actor_bindings AS b
  WHERE b.slack_team_id = p_team AND b.slack_user_id = p_user
  ORDER BY b.task_scope
$$;
ALTER FUNCTION studio.slack_binding_for_actor(TEXT, TEXT) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.slack_binding_for_actor(TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.slack_binding_for_actor(TEXT, TEXT) TO studio_app;
