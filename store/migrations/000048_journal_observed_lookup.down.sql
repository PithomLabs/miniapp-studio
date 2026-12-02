-- Down-only for dev/run databases: restoring the 4-kind CHECK
-- fails if 'observed' rows exist (delete them first, or reset).
REVOKE SELECT ON studio.slack_actor_bindings FROM studio_lookup;
ALTER TABLE studio.orch_journal DROP CONSTRAINT orch_journal_kind;
ALTER TABLE studio.orch_journal ADD CONSTRAINT orch_journal_kind
  CHECK (kind IN ('effect', 'refusal', 'void', 'cancel'));
