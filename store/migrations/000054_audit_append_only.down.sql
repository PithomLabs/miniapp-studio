-- Down of 000054 is intentionally non-operative.
--
-- Rationale (000051 guardrail): reversing this migration would
-- restore application-role UPDATE/DELETE on the audit ledger — i.e.
-- it would recreate the exact tamper gap 000054 closes.
-- There is no safe down transition, so there is none: the file
-- exists only to keep the migration pair well-formed for tooling
-- that enumerates down files. Do NOT "complete" it.
SELECT 1;
