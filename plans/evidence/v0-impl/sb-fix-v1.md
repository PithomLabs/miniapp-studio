# SB1/SB2 root-cause remediation report — v1
date-utc: 2026-12-04
mandate: plans/prompt77/prompt5.md
review: plans/prompt77/adv_review_v0.1.0.md (BLOCKED: SB1 + SB2)

## Outcome: FIXED — LOCAL DOCKER GREEN

Both root causes fixed with RED→GREEN regression proof;
the complete Docker-first gate passes. Neon verification
is now permitted under the existing owner-terminal rules.
Release verdict stays BLOCKED until S5 transcripts land.

## 1. Initial state
- HEAD 9278e64, branch main, 161-entry dirty worktree,
  no stashes; all concurrent work preserved, nothing
  reset/cleaned/stashed/committed.
- Both defects confirmed present before any change
  (serve select-loop + `%q` line read at HEAD).
- No inherited DB/auth env vars; Docker 29.5.2 with
  postgres:16-alpine + postgres:18-alpine local.

## 2. SB1 root cause + River semantics
- `runServe` ran `a.runner.Start(ctx)` in a goroutine
  and treated its nil return as successful termination
  (main.go:190-209) → exit 0, dead port, "serving on"
  already printed. Same race masked bind failures.
- Pinned river v0.51.2 source (client.go:1118-1129):
  Start "runs in a background goroutine until stopped";
  nil = started. Stop graceful; StopAndCancel hard.
- Two further gaps mapped: HTTP never gracefully shut
  down (httpbound had Close only); "serving on" printed
  before bind success was known.

## 3. SB1 changes + regression evidence
- Sync Start (fail fast); nil never a lifetime signal.
- Bind via net.Listen BEFORE announcing; new httpbound
  Serve/ServeTLS run on the bound listener (TLS pair
  loads first); new httpbound Shutdown for graceful
  drain. Main select: srvErr (drain workers; only
  non-ErrServerClosed fails) vs ctx.Done (Shutdown +
  Stop, exit 0). Same-package T1 addition; catalogue
  unchanged (15/15 lock green).
- 7 serve tests through the genuine runServe path
  (real HTTP server, semantics-faithful runner,
  unauthenticated /login probe): RED 2 fail (early
  exit 0, occupied-port exit 0) → GREEN 7/7 -race.
  httpbound 8/8 -race. Evidence: sb-s1-v1.log.

## 4. SB2 root cause + correction
- `printf %q` emits shell escaping, not JSON: bare
  `{"ts":20261204T114531Z,...}`. Same path also
  hand-interpolated check records.
- Emission extracted to scripts/mompop/probe_emit.sh
  (byte-identical move, diff-proven), then corrected:
  US/RS-framed records, python3 json encoder
  (repo-approved pattern), re-parse validation, atomic
  publish, pass/fail DERIVED from executed records,
  schema unchanged. Live follow-up fixed: absolute
  $REPOROOT source (cd broke relative path) + emit
  failure fails the probe. Evidence: sb-s2-v1.log.

## 5. SB2 regression evidence
- 3 parser/schema tests vs the real lib path, Go
  encoding/json: RED 3/3 (bare-ts parse errors) →
  GREEN 5/5 (schema, adversarial matrix, partial-run
  truthfulness, no-manual-JSON static guard,
  absolute-source pin). Sample + live probe artifacts
  parse under independent python json.load.

## 6. Docker Postgres versions + target verification
- PG 16.16 (ports 5545/5546) + PG 18.7 (5547);
  fresh sb5_* databases; passwords in 0600 files,
  values never printed; targets verified from inside
  the test env via database/port/version metadata.
  Decision (both versions) from repo contracts —
  evidence: sb-s0-v1.log.

## 7. Test/gate commands + results
- estimator DB suites both versions: 66/66 PASS,
  0 skip, 0 fail each.
- kernel pgstore -race both versions: green, 0 skip.
- `task release:gates`: 12/12 PASS exit 0
  (gates-20261204T122120Z; an earlier run caught and
  fixed a gofmt import-order slip in the new test).
- catalogue lock 15/15; export standalone vet clean
  + 10/10 pkgs; Docker probe 13/13 exit 0.
- Evidence: sb-docker-v1.log (shared S3/S4 pack).

## 8. Export + independence results
- Fresh /tmp/mompop-export: offline build/vet/test
  green in-script + re-verified outside checkout.
- indep-probe-20261204T122329Z.json: 13/13 (serve
  TLS, login, 5 screens, UI + webhook creates, CLI
  legs) vs review baseline 4/9; parses, schema +
  derived counts verified. No sandbox failure
  misrepresented (all legs genuinely executed).

## 9. Skipped / blocked / incomplete
- T1 live legs (durable/river/approvals/evidence):
  SKIP honestly — testdb/dbenv refuses loopback by
  frozen Neon-first contract. Not a defect; covered
  by owner-side R3-NEON. Nothing else skipped.

## 10. Docker-first gate: PASS
- Every Docker-capable check green, zero unexplained
  skips. No Neon connection, DSN resolution, branch,
  SQL, or migration in S0–S4. Neon UNLOCKED for S5.

## 11. Neon status: NOT RUN (owner-side S5)
- Sequence reuses R3-NEON → R4-PROBE → R10-LIVE with
  the exact approved commands; transcripts to be
  pasted, agent files. No authorization claimed here.

## 12. Blockers + recommendation
- Blockers remaining: S5 owner transcripts only.
- Recommendation: proceed to S5; promote to GO only
  after R3-NEON/R4-PROBE/R10-LIVE transcripts verify.
  Residual note (out of scope, not fixed): umbrella
  fmt gate is non-recursive (missed a nested slip
  that mompop:test's own check caught).

## §noreg — previously verified work untouched
Session edits confined to: estimator main.go +
serve_liveness_test.go (new), t1/httpbound.{go,_test.go},
scripts/mompop/{probe_emit.sh new, indep-probe.sh},
scripts/mompop_emit_test.go (new), tracker + evidence.
Zero edits to kernel/, w1pilot/, B1/B2/M2/M3/M4/m1–m4
areas, K1–K8, D1, or the T1 catalogue (lock 15/15).
Affected gates re-run (umbrella 12/12); prior evidence
preserved, never rewritten.

## CORRECTION (independent review sb-adv-review-v1.md)
- §12 residual note VOID: umbrella fmt gate correctly
  FAILED on the T121935Z run (see transcript); the
  "non-recursive" claim was my truncated-tail misread.
- Review verdict: APPROVE — READY FOR S5 (independently
  reproduced: export+offline, probe 13/13, estimator
  PG16/PG18, kernel pgstore both, umbrella 12/12, honest
  T1-live skips, zero Neon, scope confined).
- Non-blocking observations accepted: (1) no
  main-visible River worker health signal; (2) test
  counts in evidence logs drift as the tree grows
  (counts are point-in-time per transcript).
