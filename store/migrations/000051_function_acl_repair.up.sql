-- 000051: repair function ACLs that 000047/000050 left ineffective.
--
-- Root cause (see remediation plan §7): ACL statements on
-- studio_lookup-owned functions are permitted but ineffective when
-- executed by the migrating owner as a mere member (INHERIT FALSE).
-- 000027 proved this 2026-11-27 and set the invariant: function-ACL
-- statements execute ONLY as the function owner. 000047/000050
-- violated it (no SET ROLE), leaving PUBLIC EXECUTE on five
-- functions and dropping their direct grants — silently, with clean
-- migrations throughout. This file applies the missing state under
-- the correct role, with postconditions that fail loudly.
--
-- Also grants the table verbs 000050 omitted: the upsert function
-- body does INSERT...ON CONFLICT DO UPDATE and needs both.
-- Table ACLs stay with the migrator (table owner) OUTSIDE the
-- SET ROLE block (000031 pattern).

-- Migrator-owned object: direct grant, no role games.
GRANT INSERT, UPDATE ON studio.workload_bindings TO studio_lookup;

-- automations_freeze is owned by the migrating owner (000034 never
-- transferred it), so its REVOKE runs HERE, outside SET ROLE: the
-- k1-neon3 investigation proved a SET ROLE REVOKE on a foreign-owned
-- function is permitted-but-ineffective. Its sibling trigger below
-- WAS transferred (000031), hence the split. Triggers fire
-- regardless of EXECUTE grants and neither is directly callable;
-- revoking is least privilege, behavior-neutral.
REVOKE ALL ON FUNCTION studio.automations_freeze() FROM PUBLIC;
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.invitation_reactivation_revoke() FROM PUBLIC;
REVOKE ALL ON FUNCTION studio.slack_binding_for_actor(TEXT, TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION studio.workload_identity_lookup(TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ) FROM PUBLIC;
REVOKE ALL ON FUNCTION studio.workload_identity_revoke(TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION studio.slack_binding_for_actor(TEXT, TEXT) TO studio_app;
GRANT EXECUTE ON FUNCTION studio.workload_identity_lookup(TEXT) TO studio_app;
GRANT EXECUTE ON FUNCTION studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ) TO studio_app;
GRANT EXECUTE ON FUNCTION studio.workload_identity_revoke(TEXT) TO studio_app;
-- SET ROLE does not change session_user, so the dynamic grant below
-- still resolves the migrating owner, not studio_lookup (000031).
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ON FUNCTION studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN) TO %I', session_user);
END $$;
DO $$ DECLARE
  offenders TEXT;
  whoami TEXT;
BEGIN
  SELECT string_agg(p.proname || ' ' || COALESCE(p.proacl::text, '(defaults)'), '; ' ORDER BY p.proname),
         current_user || '/' || session_user
    INTO offenders, whoami
    FROM pg_proc p
   WHERE p.pronamespace = 'studio'::regnamespace
     AND has_function_privilege('public', p.oid, 'EXECUTE');
  IF offenders IS NOT NULL THEN
    RAISE EXCEPTION 'postcondition failed: PUBLIC EXECUTE remains as %: %', whoami, offenders;
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.slack_binding_for_actor(text,text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks slack_binding_for_actor EXECUTE';
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.workload_identity_lookup(text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks workload_identity_lookup EXECUTE';
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.workload_identity_issue(text,text,text,text,timestamptz)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks workload_identity_issue EXECUTE';
  END IF;
  IF NOT has_function_privilege('studio_app', 'studio.workload_identity_revoke(text)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lacks workload_identity_revoke EXECUTE';
  END IF;
  IF has_function_privilege('studio_app', 'studio.workload_binding_upsert(text,text,boolean)', 'EXECUTE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app holds workload_binding_upsert EXECUTE';
  END IF;
END $$;
RESET ROLE;
