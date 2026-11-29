# Prompt43 execution plan — P1/P2 remediation

## Goal

Execute `plans/prompt43.md`: remediate the four P1 and eight P2
findings from `plans/prompt42_adv_review.md` at their root causes,
preserving the approved architecture, with reproducible proof per
finding and no live operations.

## Success Criteria

- Each P1/P2 has: independent reproduction, root cause, narrow fix
  at the owning boundary, permanent regression tests proving the
  invariant (original probes converted where practical).
- P1-4 ends in either a genuine out-of-band authorization or an
  explicit fail-closed block with live mutations disabled; never a
  same-PTY "fix".
- `docs/prompt42-remediation-evidence.md` covers every finding per
  prompt43 §8, with two independent final verdicts (integrity +
  live-readiness).
- Full gates green; legitimate workflows functional; zero live
  calls, commits, or pushes.

## Approach

Follow prompt43 §6 order; it is already dependency-sorted. Three
plan-level decisions beyond it:

- **D1 — Probe gap (material).** `/tmp/p42probe/` holds p1, p2,
  p3, p4, p6 plus a `studio-pty` binary — **p5 is missing**,
  though the review cites P4/P5 jointly for P2-1. Step 1
  inventories and runs all present probes read-only, then
  reconstructs p5's invariant (doctor-green vs behavior-divergent
  `_FILE` config) directly from the review text as a repo test.
  No remediation step may depend on the missing probe file.
- **D2 — P1-4 expected branch: fail-closed.** Research finds no
  trustworthy OOB human-auth mechanism in the repo or its
  documented host setup (only "manual-out-of-band" prose for
  provisioning/invitations). The plan still runs the genuine
  investigation (survey host capabilities precisely), but
  sequences P2-8 after P1-4 and defaults P2-8 to the
  must-refuse-live-provisioning outcome. If the investigation
  surfaces a real mechanism, it is adopted per prompt43
  requirements instead — the branch is evidence-driven, not
  pre-decided.
- **D3 — P1-3 fix shape.** `Supervisor.Start` refuses unset
  identity but provides an explicit `AllowSameUID` credential
  field: the correction is an explicitly configured,
  documented local-operator identity — not a bypass. Live
  OpenCode calls stay owner-gated; the integration test uses
  the production construction path against a controlled
  process/session double.

P3 findings stay residual per prompt43 §5; escalate only on the
three stated triggers, each escalation evidence-backed.

## Steps

1. **Baseline + reproduction.** `gofmt`, `go vet ./...`,
   `go build ./...`, in-scope suites green. Run p1/p2/p3/p4/p6
   read-only; record outputs. Reconstruct p5's invariant as a
   failing-then-passing repo test. No fixes yet.
2. **P1-1 display integrity.** Charset/control validation on
   all human-displayed spec strings + shared render sanitizer
   across review/wizard/ceremony/error paths; preserve
   legitimate Unicode. Adversarial input matrix (ESC/CSI/OSC,
   CR/LF, spoofed rows).
3. **P1-2 operation binding.** Verify against the requested
   operation (not the record's own); audit all broker ops for
   self-referential checks; cross-operation refusal tests both
   directions; valid flows still pass.
4. **P1-3 agent identity.** Trace construction → supervisor;
   configure explicit local-operator identity; verify model +
   credential reach the consumer via the config contract;
   production-path integration test with controlled boundary;
   correct S3/S4 evidence wording.
5. **P1-4 owner authorization.** Genuine OOB investigation;
   adopt-if-real else fail-closed (live mutations disabled,
   missing mechanism documented, prohibited ops listed,
   residual recorded). Drives P2-8's outcome.
6. **P2-1 unified config.** Route model resolution + doctor
   through `secrets.Load`; resolve the `_FILE`-for-children
   handoff (materialize narrowly or refuse explicitly);
   conflict/dotenv parity tests; doctor-behavior correspondence
   tests; db flows stay key-independent.
7. **P2-2 + P2-4 bounded reads.** One `MaxSpecBytes` + bounded
   streaming at every spec entry point (no metadata-only
   checks); transport-level output cap in the sprite adapter
   enforced during read, covering stdout/stderr, with typed
   errors. Oversize/concurrency/malicious-response tests.
8. **P2-3 run-release isolation.** App-id required + release
   ownership/tenant verification, owner/authorization checks,
   stopped-state enforcement (or explicit diagnostic-vs-deploy
   execution split), per-app sprite namespacing. Cross-app/
   tenant/stopped/unauthorized/unknown tests.
9. **P2-5 honest verdicts.** Distinguish tested/failed/
   incomplete/insufficient-evidence; corrupt reports surface
   distinctly (additive contract change, documented); card +
   status display honestly. Zero-expectation/partial/corrupt/
   missing/stale tests.
10. **P2-6 redaction reality.** Trace error paths to output
    boundaries; fix the `failApp` claim (wire or correct);
    scoped recognition tests for DSNs, `sk-proj-`, PEM,
    bearer formats without claiming universality; scan
    intent content pre-bundle; block agent-mediated echo.
11. **P2-7 stop/deploy sync.** Single lock scope (or
    re-verify-after-reread with a proven invariant) across
    consume + release-select + mutate; deterministic
    interleaving test proving a newer release cannot be
    stopped; no deadlocks (lock-ordering test).
12. **P2-8 smoke gate.** Same P1-4 boundary; terminal +
    explicit acknowledgment for live provisioning; keep
    secure reads, exact-name cleanup, failure reporting;
    never in automatic flows. If P1-4 unresolved: hard
    refuse with the reason stated.
13. **Evidence + verdicts.** Write the §8 evidence doc,
    update inaccurate runbooks/evidence, deliver the two
    independent final verdicts.

## Validation Plan

- Per finding: original probe fails pre-fix / passes post-fix
  (where safe), new permanent regression tests, negative +
  adversarial cases, legitimate-flow confirmation.
- Gates: `gofmt`, `go vet ./...`, `go build ./...`, affected
  suites, full non-destructive suite, CLI contract/golden
  tests, race tests for concurrency fixes, full six-probe set
  (five files + reconstructed p5 invariant).
- Boundaries: no DB destruction/migrations, no live Fly/
  Connector/model calls, no secret rotation, no commits.

## Risks / Open Questions

- P5 probe file absent (see D1) — reconstructed, not original.
- P1-4 likely ends fail-closed; live-validation readiness
  then cannot exceed CONDITIONAL GO until a real OOB channel
  exists — this is the prompt's own acceptance shape, not a
  plan deviation.
- None blocking: no clarifying questions; prompt43 fully
  specifies scope, order, and acceptance.
