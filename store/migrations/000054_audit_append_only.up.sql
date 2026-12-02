-- 000054: K2-M3 audit ledger append-only for the application role.
--
-- Impact analysis (recorded in plans/k2-remediation-report.md §B-M3):
-- every application-role writer uses the framework audit service,
-- which performs INSERT and SELECT only (Record/InsertTx/Query; no
-- Update/Delete methods exist). Test seeds and TRUNCATEs run on the
-- owner pool. The W1 reaper purges orch_outbox/orch_dedup only. No
-- UPDATE or DELETE of app.audit_events exists in Go, SQL, or the
-- framework — so revoking those verbs breaks nothing and closes the
-- tamper gap: a buggy future caller can no longer rewrite history.
REVOKE UPDATE, DELETE ON app.audit_events FROM studio_app;

DO $$ BEGIN
  IF NOT has_table_privilege('studio_app', 'app.audit_events', 'SELECT') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lost audit_events SELECT';
  END IF;
  IF NOT has_table_privilege('studio_app', 'app.audit_events', 'INSERT') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app lost audit_events INSERT';
  END IF;
  IF has_table_privilege('studio_app', 'app.audit_events', 'UPDATE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app retains audit_events UPDATE';
  END IF;
  IF has_table_privilege('studio_app', 'app.audit_events', 'DELETE') THEN
    RAISE EXCEPTION 'postcondition failed: studio_app retains audit_events DELETE';
  END IF;
END $$;
