# Adversarial Review — v0.1.0 E4–E6 + Prompt3 Remediation

Authority: `plans/prompt77/prompt.md` (mandate), `prompt2.md` (program
report + review brief). Baseline: HEAD `9278e64`, branch `main`,
~151-entry dirty worktree. A concurrent remediation landed during
this review; every finding below was re-verified against current
content (re-reads + re-runs noted). Read-only; this file is the
sole artifact. No live Neon/Fly executed.

## Verdict: CONDITIONAL GO does NOT hold — BLOCKED (1 new BLOCKER)

The Prompt3 remediation genuinely closed B1/B2/M2/M3/M4 and m1–m4
(verified below). But live verification exposed a release-blocking
defect the remediation missed: `estimator-pro serve` exits 0
immediately without serving (SB1), invalidating every serve-
dependent claim (UI live, loopback probe, independence runtime
legs). Plus one MAJOR (probe evidence JSON malformed).

## A. Golden Path D slice — FAIL (remediation verified; 1 new BLOCKER)

- B1 split-brain: REMEDIATED ✓. Shared-tx `pgCommitter`
  (decision+signal atomic), idempotent resend (same verdict →
  `EnsureSignal`; conflict refused naming committed state),
  9 B1 tests green, prod wiring uses pgCommitter (sole caller).
- B2 ambiguity: REMEDIATED ✓. `providerkit.Ambiguous` fail-safe
  classification; UNKNOWN journaling on both issuance and
  followup; dual reconcile twins (Query by stable key; confirmed/
  failed resolve with evidence; unknown held; in-progress left
  alone; no resend path). Tests green.
- m1 SoD: REMEDIATED ✓ (tenant-match, known-decider,
  separation-of-duties deny self-approval; enforced pre-mutation;
  eligible-allow default documented as overridable).
- **SB1 [BLOCKER] — `serve` exits 0 without serving**
  (`estimator/main.go:190-209`): `go func() { runErr <-
  a.runner.Start(ctx) }()` treats River `Start` as blocking,
  but `Client.Start` runs "in a background goroutine" and
  returns nil immediately (`river@v0.51.2/client.go`) → select
  takes `runErr(nil)` → `return exitOK`. Proven: `timeout 10
  serve` → EXIT=0 alone; process DEAD + port unbound though
  "serving on" printed. Impact: shipped binary cannot serve;
  all serve-dependent evidence (UI live, loopback, indep
  serve legs, "detached reruns clean" = exit-0 misread)
  invalid. Fix: call `Start` synchronously (fail fast), block
  on `srvErr` + `ctx.Done()` with graceful shutdown; add a
  serve-liveness regression test (bind check, not exit code).

## B. Convergence, UI, independence — FAIL (1 MAJOR, 1 open)

- Convergence legs genuinely behavioral (CLI→UI→durable with
  double-decide refusal, exactly-1 send, receipt assertions;
  executed green). UI screens exist with green tests. PASS.
- Export mechanism VERIFIED: `task mompop:export` ran green;
  vendor tree has zero `miniapp-studio` refs; PROVENANCE +
  LICENSE ship; checkout `vendor/` cleaned by trap; offline
  build/vet/test green. Handoff answers the replace concern
  via vendoring (accepted mechanism).
- **SB2 [MAJOR] — indep-probe evidence JSON malformed.**
  `printf '"ts":%q,...'` emits BARE alphanumerics (bash `%q`
  quotes only special chars) → `{"ts":20261204T114531Z,...}`
  unparseable by any JSON parser (proven by parse failure).
  Machine-readable proof is broken. Fix: explicit quotes or jq.
- M1 runtime legs: NOT RUN anywhere (serve BLOCKER would fail
  them regardless). Docker run executed by this review:
  pass=4 (deps/build/CLI), fail=9 (all serve-dependent) —
  failure root-caused to SB1 (product), NOT sandbox (loopback
  proven working: background HTTP 200; PG reachable).

## C. E5 hardening — PASS (verified sample)

- H1 removals all dead/absent (`mustJSON`, `checkExFixture`,
  uncalled `classAllows` at HEAD via `git grep`, deleted
  `deliver_client.go`) + green builds. The removed authz-shaped
  function was uncalled; live authz flows via `scopeAgentRead`.
- H3 ctx threading verified (`r.Context()` at dispatch;
  Background only on cleanup) + both regression tests genuine
  (ctx-probe adapter flips behavior).
- dbenv/store-guard half fully pre-existing (4/4 offenders +
  unchanged test at HEAD).

## D. Release gates, store guards, docs — PASS (remediation verified)

- M2 umbrella: accumulation + `gates_exit` + 125-skip contract
  verified in code; harness regression tests green (5/5);
  CI `release` job runs bare `task release:gates` (observes
  exit, no continue-on-error). PASS.
- M3 specbuild: allowlisted with per-file disposition
  supplement (`rem-m3-v1.log` §2-table; plan-v2 immutability
  honestly noted); guard tests green (3/3). The process
  deviation (supplement outside §2) is documented and
  reasoned. PASS.
- M4: PG approvals/evidence/durable wired in prod (`wire.go`:
  MigrateUp + NewPGStore × 3); vacuous recovery test deleted,
  replaced by rebuild-shape + live restart tests. PASS.
- m2 docs: gates.md unchecked + scoped; release-notes memory
  scope now accurate (webauth-only). m3 PTY echo-off before
  prompt + ordering test. m4 TTL window + expire path + 3
  tests. PASS (spot-verified).

## E. T1 catalogue, frozen boundaries — PASS (bounded)

- 15/15 lock script strict both directions; executed green.
- T1 packages real implementations (spot-checked config,
  lifecycle, observe, river/durable relocations build).
- Kernel: single-file dead-code removal, zero refs, suites
  green. sslmode freeze holds (verify-full enforced; disable
  only tests/localhost). R0 T1-audit + R9 residuals: NOT
  independently re-verified here (remediation evidence only).

## Gates executed

Root build ✓; estimator `go test ./... -race` (10 pkgs) ✓;
kernel minirun + tick/batch ✓; `catalogue-lock.sh` 15/15 ✓;
`task policy:check` ✓; store guards 3/3 ✓; scripts gates 5/5 ✓;
export + offline proof ✓; indep-probe vs Docker PG16 (4/9,
serve-root-caused) ✓; kernel PG16+PG18 suites (prior phase,
green). NOT RUN: Neon legs, CI dry-run, full unit-root rerun.

## Blocking list

1. SB1: fix serve select loop + serve-liveness regression test;
   re-run indep-probe to green (Docker first, then owner Neon).
2. SB2: fix probe JSON emission; re-emit.
Then: owner-terminal legs (Neon PG proofs, loopback via fixed
probe, CI dry-run, release migrations) before any GO.
