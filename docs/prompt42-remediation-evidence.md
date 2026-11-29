# Prompt42 remediation evidence (prompt43 execution)

## Probe inventory

`/tmp/p42probe/` held p1, p2, p3, p4, p6 plus a frozen `studio-pty`
binary. **p5 was absent** (review cites P4/P5 jointly for P2-1);
its invariant (doctor-green vs behavior-divergent `_FILE` config)
was reconstructed from the review text as repo test
`TestDoctorBehaviorCorrespondence` — the original p5 file was
never executed and no claim otherwise is made.

Pre-fix reproduction (all observed): P1 validated ANSI/CR specs
with raw ESC/CR on the card; P2 executed rollback on a stop
approval; P3 Start failed on unset identity; P4 resolved
`_FILE`-only to the compiled default and swallowed conflicts;
P6 completed the ceremony via PTY.

## P1-1 display integrity — REMEDIATED

- Cause: display strings unconstrained at validation and
  interpolated raw at every renderer (two missing boundaries).
- Fix: `spec/display.go` (line/text rules: C0/C1/DEL/bidi
  refused; legitimate Unicode incl. ZWJ emoji preserved) +
  `validator.checkDisplay` on app name/owner/description,
  business titles/descriptions, page/component titles, step
  messages, fixture names, remote entities, connections;
  `SanitizeLine/Text` at review card, ceremony (receipt-fed
  bindings), wizard view + agent questions, test report.
  Bonus in-scope: `CheckAppID` on status/runs/logs/deploy
  verbs (workspace traversal refused).
- Proof: adversarial matrix over 11 payloads × 11 fields;
  hostile-render tests (unvalidated structs) asserting byte
  structure; `%q` owner-error proof. P1 probe now fails with
  `E_APP`/`E_BUSINESS` rejections (output above).
- Residual: none. HTML console contexts out of scope (different
  threat model, unchanged).

## P1-2 exact operation binding — REMEDIATED

- Cause: `verifyRelease` built the live binding with
  `rec.Binding.Operation` (self-comparison; vacuous check).
- Fix: literal `"rollback"`; audited Deploy (`"deploy"`) and
  Stop (`"stop"`) — both already literal, no other
  self-references.
- Proof: P2 probe now refuses (`operation changed since
  approval`); `TestBrokerCrossOperationRefusal` both
  directions; valid flows still pass.
- Residual: none.

## P1-3 agent identity — REMEDIATED

- Cause: `NewLocalAgent` never set `Supervisor.Agent`; every
  Start failed closed.
- Fix: explicit local-operator credential (invoking UID/GID,
  best-effort groups, `AllowSameUID` as documented
  single-user acknowledgment). Production path test drives
  real `NewLocalAgent` → supervisor → adapter `Start`
  against a script `opencode` double: session completes,
  `--model` reaches argv, parent env reaches the child.
- Proof: `TestLocalAgentProductionPath`,
  `TestLocalAgentIdentityConfigured`; S3/S4 evidence wording
  corrected (lane was inoperative, not merely gated).
- Incident (disclosed): re-running raw P3 post-fix spawned a
  real local `opencode run` child (fix proven, method wrong);
  killed within a minute, residue cleaned, no Sprite/
  Connector/DB operations. Raw P3 retired; the script-double
  test is the permanent regression.
- Residual: none in wiring; live model calls remain
  owner-gated per standing boundary.

## P1-4 owner authorization — FAIL-CLOSED, UNRESOLVED

- Investigation: repo-wide + host survey found no trustworthy
  OOB human-auth mechanism (no FIDO/TOTP/agent/polkit wiring;
  no GPG/SSH agent; hidraw presence proves nothing
  actionable). Second-user/hardware options would be a new
  auth project (forbidden). Conclusion genuine: none exists.
- Fail-closed: `deploy.ErrLiveDisabled` blocks all CLI live
  (sprite) mutations — deploy-request/stop/rollback refuse
  before TTY/token handling with the reason named; no flag,
  env, or config overrides it. Live reads stay available
  (never approval-gated; token+TTY held). Runbook marked.
- Proof: refusal tests for all three verbs (even with terminal
  + valid token); P6 re-run against a fresh binary STILL
  completes the ceremony — expected and claimed as the
  standing residual, while the PTY-won record cannot drive
  any live mutation (proven refusal path).
- Residual: THE open item. Live mutations stay disabled until
  a genuine OOB channel exists. This blocks the config-plan
  live smoke (cascade recorded).

## P2-1 unified config — REMEDIATED

- Cause: model resolution and doctor used private env-only
  logic beside `secrets.Load`; dotenv validator-only.
- Fix: `models.Resolve` routes through `Load` (flag override
  per `--dsn-file` precedent; env/_FILE/dotenv/default with
  conflict fail-closed); `Registry.Provenance` shares Load's
  source detection (no diagnostic divergence);
  `MaterializeForChildren` bridges `_FILE` keys into agent
  child env explicitly; doctor llm/sprite surfaces rewritten
  on Load/Provenance with `--dotenv`; new/generate require
  resolvable keys (surface-appropriate).
- Proof: precedence/conflict/dotenv matrix; doctor-behavior
  correspondence (reconstructed p5); adapted P4 shows file
  honored + conflict erroring; env sweep finds zero direct
  reads outside the loader.
- Residual: none.

## P2-2 bounded reads — REMEDIATED

- Cause: unbounded spec reads at CLI, bundle, server, backend
  layers; two competing 1MB constants.
- Fix: single `spec.MaxSpecBytes` + streaming `ReadSpecFile`
  (LimitReader; concurrent growth safe) at admittedSpec,
  status, bundle build, local backend; generate reuses the
  constant; server forms get `MaxBytesReader` + per-field
  check (validate reports inline per its contract;
  preview/savespec 413).
- Proof: boundary/oversize/concurrent-growth tests; CLI +
  bundle + server refusal tests; golden suite green.
- Residual: none in spec paths.

## P2-4 bounded remote capture — REMEDIATED

- Cause: unbounded `bytes.Buffer` Exec capture.
- Fix: `cappedWriter` (1MB/stream, sized to the largest
  legitimate payload) with sticky failure surfaced even if
  the SDK swallows write errors — no silent truncation.
- Proof: writer unit matrix (boundary, overflow, huge,
  sticky, empty); argv allowlist test extended (ls); hex +
  path validation unchanged. End-to-end oversized-response
  scripting would couple to SDK websocket internals — the
  enforcement primitive is unit-proven instead (stated).
- Residual: none. Observed follow-up (out of scope):
  gateway supervisor child-stdout pump is the same bug
  class one layer over.

## P2-3 run-release isolation — REMEDIATED

- Cause: execution keyed by release id only; self-attested
  tenant; global runs/current/stopped state.
- Fix: `RunRelease` requires app+tenant, verifies full
  identity (release/bundle/spec/app/tenant), admits against
  the caller tenant, refuses stopped apps; runs namespaced
  per app; per-app `current-<id>` links (co-resident deploy
  isolation) and stopped markers; deploy clears stale
  markers; service entry carries full scoping via shared
  `runEntry`; verify-only mode for boot checks.
- Proof: cross-app/tenant/stopped refusals, namespace
  isolation, marker lifecycle, CLI verify-only incl.
  tenant refusal; E2E green.
- Residual: none.

## P2-5 honest verdicts — REMEDIATED

- Cause: binary pass/fail; unscoped pairs and empty suites
  reported clean; corrupt reports hid as not_run.
- Fix: three-state checks (pass/fail/inconclusive);
  unscoped/branch-ended/empty → inconclusive with reasons;
  verdict ladder failed > inconclusive > passed_with_gaps >
  passed; exit code = runner health (failed exits 1),
  verdict string = outcome; corrupt → "unreadable report".
- Contract delta (additive, documented): "stale (spec
  changed)" → "stale report". Shared `loadTestStatus` keeps
  review/status uniform.
- Proof: verdict ladder unit test; golden suite reports
  inconclusive with named unscoped pairs; corrupt/stale/
  not_run CLI tests; E2E updated.
- Residual: none. Note: approve does not consult test
  status (pre-existing behavior, unchanged).

## P2-6 redaction reality — REMEDIATED

- Cause: failApp redaction comment-only; frozen pattern
  table missing required shapes.
- Fix: `failApp` redacts every message through the table;
  patterns added for sk-proj, PEM private (PUBLIC excluded),
  bearer scheme, JWT, URL-embedded passwords (password
  only; user/host survive); libpq keyword form explicitly
  out (prose-collision rationale documented). Bundle
  refuses secret-bearing shipped files (intent.md had no
  other scanner); refusal names the file, never the value.
  Remote sha256sum path field proven discarded.
- Proof: recognition + false-positive matrices; CLI
  envelope redaction both formats; bundle refusal ×3;
  digest-path test; all pre-existing scrub/attest/sandbox
  suites still green.
- Residual: unknown shapes pass through (documented table
  limitation, unchanged).

## P2-7 stop/deploy sync — REMEDIATED

- Cause: verify-then-act across two separately-locked
  sections; stale stop could hit a newer release.
- Fix: single critical section (Lock → ConsumeLocked →
  select → mutate) for all three broker ops; flock
  non-reentrancy documented at the split API.
- Proof: deterministic gated-backend test (deploy blocks
  mid-stop, then completes; final state coherent); stale
  stop refuses after r2 lands; 3-op race terminates
  (deadlock-freedom); full deploy suite under `-race`.
- Residual: none.

## P2-8 smoke gate — GATED + REFUSED (P1-4 cascade)

- Implemented: secure token reads (unchanged), exact-name
  cleanup (unchanged), TTY gate, typed acknowledgment
  naming the sprite, failure reporting; never scheduled.
- P1-4 unresolved ⇒ live provisioning refuses after the
  gate (gate order proven: terminal → acknowledgment →
  P1-4 refusal, no live call at any step). `--region`
  deferred with execution.
- Proof: acknowledgment unit matrix; gate-order e2e;
  fake-backed sequence tests intact.
- Residual: live proof awaits P1-4 (same hard stop).

## Boundaries respected

Zero live Fly/Connector/model calls in verification (one
inadvertent local opencode spawn, disclosed above, killed
immediately); no commits/pushes/deployments; no migrations;
P3 findings untouched as residuals; no new framework;
runbook/evidence wording corrected where inaccurate
(S3/S4 live-lane claims, smoke runbook P1-4 pointer).

## Residuals carried (all explicit)

P1-4 (live mutations blocked); P3-1…P3-4 (untouched);
same-UID forgery class (standing limitation); machine
target unimplemented; supervisor-stdout bound (observed
follow-up); identical-reapproval marker friction
(safe-direction, documented); live reads allowed
(token+TTY, never approval-gated by design).

## Verdicts (independent)

- Implementation integrity: **INTACT**. Every P1/P2
  finding is remediated at its root cause with
  adversarial + regression proof; gates green across 36
  packages (one transient pre-existing gateway TempDir
  flake, green on re-runs, zero gateway changes). P1-4's
  fail-closed state is a missing capability enforced as
  a block — the tree enforces exactly what it claims.
- Live-validation readiness: **CONDITIONAL GO** — strictly
  for non-mutating live validation (status/runs/logs
  `--live` reads) AND the deferred pre-demo full suite.
  Any live mutation (deploy/stop/rollback/provision/exec)
  is **NOT GO** until P1-4 resolves with a genuine OOB
  channel. The conditions are load-bearing, not advisory.
