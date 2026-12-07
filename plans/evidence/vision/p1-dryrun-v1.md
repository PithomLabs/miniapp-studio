# V2P1-08 promotion dry-run prototype (v1) — 2026-12-06

Prototype (proof-test shaped; V2P3-03 promotes it to the
governed operator): `store/promotion_dryrun_test.go`,
declared-hosted (T2:), in the narrow Neon suite.

Mechanics proven on two disposable Neon run DBs (dev
branch, production refused by testdb guards):

- BUILD: ADR-0012 manifest from source — schema revision
  match-or-refuse, per-table stable IDs + counts + sha256
  over canonical row bytes (7 SOS tables), idempotency
  keys, abort-on-conflict policy, empty cutover freeze.
  webauthn_credentials deliberately excluded (auth
  material never travels). Checksums rebuild-stable.
- VERIFY (reads only): destination holds zero tenant rows
  (conflict→abort), FK expectations resolved from the
  manifest's own id sets (plan→intent→project, approval
  subject digest live-match).
- ZERO CUTOVER: destination holds zero SOS rows after
  verify (asserted per table).

Execution notes: first attempt timed out at 10m (two
sequential hosted chains); fixed by parallel provisioning
of the independent DBs (226s, no timeout change). Exact-
source Docker proof re-taken after the fix (1012/0).

Transcripts: plans/evidence/vision/p1-dryrun-v1.log
(run PASS 226.63s), localgate-20261206T074308Z-p2909720
(Docker proof 1012/0).

R3 BOUNDARY: this green proves manifest/verify mechanics
ONLY. Never cited as cutover evidence.

## Verdict

V2P1-08 PASS (agent-owned; prototype, not the operator).
