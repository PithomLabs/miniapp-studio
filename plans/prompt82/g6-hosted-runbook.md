# G6 hosted acceptance runbook — OWNER TERMINAL ONLY

Owner executes every command below in their own terminal.
The agent never sees credential values. Preflight checks print
variable NAMES / present-missing status only. Transcripts
(redact nothing needed — tasks print verdicts only by design)
go to `plans/evidence/v0-2-0-impl/hosted/` for agent
verification against the frozen RC identity
(`g6-rc-identity-v1.log`: source 534732a, manifest digest
sha256:74bbade6...). Any source/manifest change before or
during hosted legs voids this identity — re-freeze first.

## Neon G6-02 (in order)

Preflight (presence only, prints names/status, never values):
  test -n "$KERNEL_PG18_TEST_URL" && echo KERNEL_PG18_TEST_URL=present || echo KERNEL_PG18_TEST_URL=MISSING
  test -f <dev-bind metadata file> && test -f <dev-bind DSN file> (paths per docs/dev-contract.md / task dev:bind outputs)
  test -n "$TEST_DATABASE_URL" && echo TEST_DATABASE_URL=present || echo TEST_DATABASE_URL=MISSING
  test -n "$NEON_PROJECT_ID" && echo NEON_PROJECT_ID=present || true  (exact NEON_* set per live:decision1 suites' env handling in t1 live tests)
If a required variable/file is MISSING: stop that leg, report
the missing NAMES to the agent. Do not paste values anywhere.

0. (One-time prerequisite) If `kernel:test:db` refuses with
   "lacks the k18 scratch marker", the bound branch was never
   stamped: run `task kernel:neon:stamp` ONCE in your terminal
   with KERNEL_PG18_TEST_URL exported from the k18 bind file
   and KERNEL_SCRATCH_STAMP set to that branch's host (both
   from your bind file; proves you inspected the target).
   Stamp is owner-terminal-only by design; do not stamp any
   shared/production database.
1. task kernel:db:check
   Expects: exit 0 (binding verified PG18). Env: KERNEL_PG18_TEST_URL preset in your secure environment.
2. task dev:test:neon
   Expects: green hosted proof (preflight + Docker-proof gate
   + T2 suite). Consumes bind files; NOTE: it does not export
   credentials for later tasks — steps 3-4 need your preset env.
3. task kernel:test:db
   Expects: T2 pgstore conformance PASS under -race on Neon
   PG18. Env: KERNEL_PG18_TEST_URL preset (step 1 check).
4. task live:decision1
   Expects: RT5 river-live + RTD5 durable-live PASS.
   Env: TEST_DATABASE_URL + NEON_* preset. 8m budgets/suite.

Evidence per leg: exit codes + full stdout/stderr transcripts
into hosted/ with leg names (neon-01-dbcheck.log etc.).

## Fly G6-03 (in order; existing tooling only)

Preflight (presence only):
  test -n "$FLY_API_TOKEN" && echo FLY_API_TOKEN=present || echo FLY_API_TOKEN=MISSING
  test -n "$FLY_ORG" && echo FLY_ORG=present || echo FLY_ORG=MISSING
Missing either: stop Fly legs, report names only.

1. task live:od5:prove
   Isolated self-cleaning throwaway app: machine create/
   adopt/retry semantics, secrets set/list fence, IP alloc,
   cleanup deletes. Expected: exit 0 + live-proof.json written
   ONLY on total success (never prints token/values).
   Destructive: creates+deletes its own throwaway resources.
2. task dev:sprite-smoke
   Provisions + destroys one uniquely-named Sprite.
   Expected: smoke PASS, sprite destroyed (re-list evidence
   in output). Destructive: that one sprite only.

Lifecycle depths beyond these harnesses are NOT RUN unless
the harness outputs themselves establish them (receipts/
proof files): machine start/stop/restart, sprite turn
lifecycle, deploy first-boot on real backend, teardown
re-list — record per-depth PASS only with a hosted receipt;
otherwise NOT RUN/residual in the verification record.
Sprite NetworkPolicy: assessed only if a hosted operation
in the above actually sets/gets a policy — report separately;
NEVER generalized to Machines. Machine egress-restricted
workloads remain admission-rejected (EX-05 bounded-gap).
One-shot remains excluded (G4-03 DEFER).

## After your runs

Agent verifies transcripts against the frozen RC identity,
records PASS/FAIL/NOT RUN per leg in evidence, and assembles
the G6-04 freeze-verification record for your approval.
No hosted claim is made from local/fake evidence.
