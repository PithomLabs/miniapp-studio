# Scoped Adversarial Review — Prompt3 SB1/SB2 Remediation (v0.1.0)

Brief: `plans/prompt77/prompt6.md`. Read-only; this file + cited
transcripts are the sole artifacts. No Neon touched (proof §8).

## Verdict: APPROVE — READY FOR S5

SB1 and SB2 are genuinely fixed at root cause with honest
regression proof; Docker-first evidence is credible and
independently reproduced (stronger than reported: full umbrella
12/12 exit 0 re-executed, indep-probe 13/13 exit 0 re-executed
on Docker PG16, kernel pgstore green on PG16.16 + PG18.7).
No structural blockers. Owner-terminal S5 may proceed. This is
not a release GO.

## 1. Scope and sources inspected

Remediation: `estimator/main.go` serve path, `t1/httpbound`
Serve/ServeTLS/Shutdown, `serve_liveness_test.go` (6),
`scripts/mompop/probe_emit.sh` + indep-probe emission,
`mompop_emit_test.go`, live + hermetic suites, `sb-fix-v1.md`,
`s0/s1/s2/docker` logs. Prior findings (`adv_review_v0.1.0.md`)
used as attack checklist; Prompt3 evidence spot-checked, never
trusted.

## 2. Baseline

HEAD `9278e64` (`main`), ~165-entry dirty worktree (remediation
uncommitted, as expected). SB paths (`estimator/`, `t1/httpbound`,
`scripts/mompop/`) untracked-new; no concurrent edits observed
during review (key-file mtimes predate session; re-reads stable).

## 3. SB1 — FIXED, verified

Root cause correctly identified (non-blocking River `Start`
treated as lifetime signal) and fixed at the root: synchronous
`Start` (fail fast), `net.Listen` bind before any readiness
claim, `Serve`/`ServeTLS` on the bound listener (TLS pair
loads first), `Shutdown` drain, select over `srvErr` +
`ctx.Done` with worker drain on both exits, `ErrServerClosed`
tolerated. Attack matrix: early-exit (test-proven), occupied
port (deterministic failure + worker stop), TLS failure (fail
fast pre-serve), cancel before/after ready (bounded exit),
internal stop (drains, exit 0), repeated start/stop, cleanup
errors (bounded ctx, no hangs). No race/deadlock/leak/false-exit
found; `-race` green. httpbound methods are thin wrappers over
one `http.Server` (no second authority, no catalogue change).
Liveness independently reproduced: real listener + real HTTP
200 in tests; Docker indep-probe serve legs 6/6 green.
OBSERVATION (non-blocking): main never observes mid-serve
River worker death (no health channel; River logs only);
serve continues degraded. Same as pre-remediation design;
no regression.

## 4. SB2 — FIXED, verified

`%q` fully excised from the emission path (grep-clean);
US/RS-framed records → python3 `json` encoder → re-parse
validation → atomic `os.replace`; counts derived from executed
records; python3 a checked prerequisite; emit failure fails the
probe. Adversarial matrix (spaces/quotes/backslash/unicode/
empty/missing) round-trips exactly; partial runs stay truthful;
no-manual-JSON static guard prevents regression. Independently
parsed this review's own Docker artifact: valid JSON, schema
correct, counts derived (13/13), exit 0. No other JSON
construction site remains in the probe.

## 5. Docker-first gate — PASS (independently reproduced)

| Check | Result |
|---|---|
| Estimator full suite, Docker PG16.16 | all pkgs ok, 0 fail/skip |
| Estimator approval+persist, Docker PG18.7 | 46 PASS, 0 fail/skip |
| Kernel pgstore PG16.16 + PG18.7 | ok both |
| Export (fresh /tmp) + offline build/vet/test | exit 0; vendor clean of Studio refs; trap verified (no checkout litter) |
| indep-probe vs Docker PG16 + export | 13/13, exit 0, JSON independently parsed |
| Release umbrella (full rerun) | 12/12 PASS, exit 0 |
| T1-live legs | SKIP honestly (Neon-policy gate, no DSN/NEON_* in env) |

Disposable DBs confirmed (`sb5_*` + estimator scratch; versions
queried in-container). Zero Neon access: clean env, all-localhost
DSNs, no Neon commands executed. T1-live skips correctly
classified (frozen Neon-only contract; nothing Docker-feasible
hidden — estimator/kernel PG legs, which CAN run local, all ran).

## 6. Scope, non-regression, formatting residual

Changed paths match the 7 claimed (serve, httpbound, probe emit,
probe, emit tests, liveness tests, evidence); kernel diff is the
pre-existing H1 dead removal; `w1pilot/` untouched; catalogue
15/15 (lock green); no B1/B2/M2/M3/M4/m1–m4 regression (spot
suites green). Formatting "residual": VOID — `gofmt -l` proven
recursive by direct experiment (nested violation detected);
the umbrella fmt gate already covers the tree. No action needed.

## 7. Findings

None blocking. Observations: (1) no main-visible River worker
health signal (pre-existing design); (2) evidence-log test
counts drifted upward vs report (111 vs 66 — tree growth;
zero-fail/skip is what matters).

## 8. Neon confirmation

No Neon DSN resolved, no branch/SQL/migration, no R3/R4/R10
execution. All database targets were localhost Docker
containers verified by in-container `version()`.

## 9. Owner-terminal next action (S5, in order)

1. R3-NEON: estimator PG suite + T1 approvals/durable/evidence
   live legs per `rem-b1-v1.log` §live (paste transcripts).
2. R4-PROBE: `task mompop:export` then `ESTIMATOR_DATABASE_URL=
   <neon-dsn> ESTIMATOR_DIR=/tmp/mompop-export
   task mompop:indep:probe` (expect 13/13 + valid JSON).
3. R10-LIVE: kernel Neon suites, MCP T2, CI dry-run, release
   migrations per existing procedures.
Promote to GO only after all three verify. No commit/tag/push/
deploy authorized by this review.
