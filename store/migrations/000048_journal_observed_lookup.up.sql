-- 000048: W2 journal kind + bindings lookup grant.
--
-- (a) orch_journal_kind admits 'observed' (W2-F2 intake events). The
-- Go allowlist changed in the same slice; the DB CHECK is the second
-- half and was missed until the Neon proof caught it.
-- (b) studio_lookup (owner of slack_binding_for_actor) can SELECT
-- the bindings table — the session_lookup precedent (000002) does
-- the same for sessions; without it every resolution fails 42501.
ALTER TABLE studio.orch_journal DROP CONSTRAINT orch_journal_kind;
ALTER TABLE studio.orch_journal ADD CONSTRAINT orch_journal_kind
  CHECK (kind IN ('effect', 'refusal', 'void', 'cancel', 'observed'));
GRANT SELECT ON studio.slack_actor_bindings TO studio_lookup;
