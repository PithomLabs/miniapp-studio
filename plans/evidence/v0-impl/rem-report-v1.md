# Prompt3 remediation — consolidated §16 report v1
date-utc: 2026-12-04

## Verdict: CONDITIONAL GO

All 10 adversarial findings closed agent-side with
root-cause fixes and red-then-green tests; the hermetic
battery is 12/12 green on the remediated tree. The
condition is unchanged in kind from v0.1.0: owner-terminal
live transcripts (Neon PG proofs, loopback probe, CI
dry-run, release migrations) must land before release.

## Findings → disposition

| ID | Severity | Disposition | Evidence |
|----|----------|-------------|----------|
| B1 | BLOCKER | CLOSED: shared-tx Decide+Signal, durable signals, idempotent reconcile resend | rem-b1-v1.log |
| B2 | BLOCKER | CLOSED: ambiguity classification + unified Sender, reconcile both paths | rem-b2-v1.log |
| M1 | MAJOR | CLOSED: vendored export + offline proof (loopback leg owner-side) | rem-m1-v1.log |
| M2 | MAJOR | CLOSED: umbrella exit accumulation + harness regression | rem-m2-v1.log |
| M3 | MAJOR | CLOSED: guard exclusions + symbol tests; spec Deferred entries | rem-m3-v1.log |
| M4 | MAJOR | CLOSED: PG evidence/approvals/durable in prod; vacuous test deleted | rem-m4-v1.log |
| m1 | MINOR | CLOSED: SoD approval policy + enforcement | rem-minors-v1.log |
| m2 | MINOR | CLOSED: doc corrections | rem-minors-v1.log |
| m3 | MINOR | CLOSED: PTY race root cause (echo-off-before-prompt) | rem-minors-v1.log |
| m4 | MINOR | CLOSED: durable TTL | rem-minors-v1.log |

Plus R0 T1 audit (F-T1-1..F-T1-8, all closed;
rem-t1audit-v1.log, rem-t1fix-v1.log) and R9 residual
reconciliation (rem-resid-v1.log): zero unresolved
agent-side residuals.

## Frozen authorities: intact

T0 K1–K8, D1, Neon-only/verify-full infrastructure,
`w1pilot/`, 15-package T1 catalogue (lock green),
plan v2 immutability (M3 Deferred supplement only).

## Owner legs (one set; run in order, paste transcripts)

1. R3-NEON (consolidated PG proof for R1/R2/R3):
   `ESTIMATOR_TEST_DATABASE_URL=<neon-dsn> task mompop:test`
   plus T1/approvals, durable, evidence live legs per
   rem-b1-v1.log §live.
2. R4-PROBE (loopback independence):
   `task mompop:export` then
   `ESTIMATOR_DATABASE_URL=<neon-dsn>
   ESTIMATOR_DIR=/tmp/mompop-export task mompop:indep:probe`
3. R10-LIVE: kernel Neon suites, MCP T2, CI dry-run
   (scratch branch), release migrations on the release
   branch.

No commit, tag, push, or deploy is authorized by this
report; those need separate authorization after the
transcripts land and the verdict promotes to GO.
