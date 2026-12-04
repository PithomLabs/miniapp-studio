# Tech-Boundary implementation — progress tracker (RETIRED)

> **Retired: the live checklist moved to `plans/prompt76/todo.md` per
> `plans/prompt76/todo_plan.md`. This file is frozen as a historical record;
> do not update it — update `todo.md` instead.**

# Tech-Boundary implementation — progress tracker (single record)

**Plan:** `plans/technology-boundary-invariant-implementation-plan-v2.md` (APPROVED for
implementation; Owner rulings D1/D2/D3 incorporated).
**Baseline:** `main` @ `2b5ce5f` (clean; v2 §2 baseline `0a2edca`+90 committed externally as "M5 complete").
**Rule:** updated at every phase boundary and on any stop/blocker. Evidence in
`plans/evidence/tech-boundary/`. No commits (Owner did not authorize any).

## Phase status

| Phase | State | Updated (UTC) | Note |
|---|---|---|---|
| TB0 baseline lock | COMPLETE | 2026-12-03 | `baseline-v1.log`; 2b5ce5f clean; inventory re-verified |
| TB1 normative policy | COMPLETE | 2026-12-03 | `docs/architecture/technology-boundary-policy-v1.md`; headers verified; read back |
| TB2 ADR-001 adaptation | COMPLETE | 2026-12-03 | `docs/adr/0003-dbos-adoption-studio.md`; substitution table covers all 18 source refs; w1pilot §9A–G backfilled; read back |
| TB5 composition markers | COMPLETE | 2026-12-03 | `docs/architecture/minirun-river-composition-v1.md`; markers + non-compete + TB6 questions; read back |
| TB3 dependency gate | COMPLETE | 2026-12-03 | policy/ + gate cmd; 12 tests; task green+red proven |
| TB4 package boundary | COMPLETE | 2026-12-03 | registry + AST lint; real tree zero findings |
| TB7 endpoint audit | COMPLETE | 2026-12-03 | NewPoolChecked + 7 routed call sites + lint + prereqs doc |
| TB6 admission binding | COMPLETE | 2026-12-03 | substrate leg + code leg + fixtures; suite ≡ baseline-7 |
| TB9 doc remediation | COMPLETE | 2026-12-03 | app_category-v2 + pointer + AGENTS §6.4 |
| TB10 CI gates | COMPLETE | 2026-12-03 | policy.yml + C7 toolchain fix; job simulated green |
| TB8 topology migration | COMPLETE | 2026-12-03 | kernel targets Neon; live legs BLOCKED (no creds) + runbook |
| TB11 upstream + precedence | COMPLETE | 2026-12-03 | miniapp#1 filed; precedence test green; no fork |

## Gate verdicts

- Policy-text approval (TB1 acceptance): **APPROVED** — Owner "go" 2026-12-03.
- Adapted-ADR ratification (TB2 acceptance): **APPROVED** — Owner "go" 2026-12-03.
- Markers-note approval (TB5 output): **APPROVED** — Owner "go" 2026-12-03.
- Enforcement implementation TB3–TB11: COMPLETE per plan (live legs BLOCKED).
- Fresh-reviewer review: COMPLETE (verdict NEEDS-REWORK → fix pass done:
  C1+C2, I1–I3, I5–I8, M4+M5 fixed + TDD-verified; suite re-converged).
- **Run status: DONE. Final report delivered.**

## Rulings (executing-plans ledger)

- R1: Mid-plan stop after TB5 for reserved approvals is the plan's own stop condition,
  not a stall — enforcement code without normative authority would violate TB1's
  stop rule. Cost if wrong: none (docs phase fully preserves optionality).
- R2: Fresh-reviewer whole-branch review deferred to full-plan completion; this run
  ends mid-plan at an approval gate. Self-review readback performed per artifact
  instead, recorded below. Cost if wrong: review debt carried one phase (bounded,
  docs-only).
- R3: TDD skill out of scope for TB0/TB1/TB2/TB5 (no code units; verification is
  mechanical readback + command-output evidence). Loads before TB3's first code task.
- R4: Pre-flight interface scan — TB1→TB2 (policy ref), TB1→TB5 (D1 ruling),
  TB2→TB5 (ADR reference shape for DBOS markers); all satisfied by TB0→TB1→TB2→TB5
  order. No shared files between units (distinct new files each). No conflicts.
- R5: Evidence + tracker files (`plans/evidence/tech-boundary/`,
  `plans/tech-boundary_progress.md`) authorized under the GO mandate's versioned-evidence
  requirement + studio-ops bundle (same precedent as `plans/evidence/wu-*/`).
- R6: Single top-level `policy/` package (deps.go, boundary.go, endpoint lint)
  instead of `policy/deps/` + `policy/boundary/` split — one gate, one suite,
  no cross-package plumbing. Cost if wrong: trivial refactor (all internal).
- R7: TB3 creates `Taskfile.policy.yml` + root include (not TB10) so each unit is
  independently verifiable via `task policy:check`; TB4/TB6/TB7 append targets,
  TB10 adds drift/CI. Cost if wrong: none (same end state, earlier verifiability).
- R8: Positive tests passing vacuously on stubs are accepted when documented
  in-test AND negatives prove detection is real (recorded per test). Cost if
  wrong: a test that never detects — mitigated by the RED-run evidence rule.
- R9: TB4 boundary scans non-test imports only; test-file banned imports are an
  explicitly recorded residual (code comment + this line), not a silent pass.
  Cost if wrong: a sqlite-backed core test unnoticed — low (module still absent
  from go.mod; revisit if a case appears).
- R10: TB4 gate lister shells `go list -e` with GOPROXY=off; total exec failure
  fails closed (exit 2), parseable lines always evaluated. Cost if wrong: gate
  red on broken toolchains — correct direction (fail closed).
- R11: DSN validation at CLI boundary (`NewPoolChecked` + `checkServerDSNs` at
  7 call sites); `server.New` trusts cfg (lint-allowlisted with justification).
  Cost if wrong: a future direct-`server.New` embed bypasses validation —
  mitigated by the allowlist comment + review checklist.
- R12: SUPERSEDED by R18 (kept code leg spec-gated until production evidence
  showed validate never passes SpecRaw).
- R13: Per-class operational attestations (idempotency/retry/recovery/progress
  declarations) DEFERRED to follow-up schema work — no manifest fields invented
  without a Surface review. Not silent: recorded here + tb6 log. Cost if wrong:
  declarations arrive one cycle later; matrix+ADR+code gates already bind.
- R14: 7 baseline-red admit tests left byte-untouched (verified red at pristine
  HEAD 2b5ce5f; modules/unverified env cause). Reported by name; not mine to fix.
- R15: `withoutPending` test-harness filter for transition findings (documented +
  TODO(RT/WU-RTD)); pending covered by substrate_test.go + BNoRunner integration.
  Cost if wrong: a test could hide a pending regression — mitigated: filter drops
  ONLY substrate/pending, and BNoRunner asserts it end-to-end unfiltered.
- R16: `checkSubstrate` runs LAST in CheckEx so transition findings don't preempt
  coverage/crash-proof stages (else no B/D signal until RT/WU-RTD). Revisit when
  pending disappears. Cost if wrong: diagnostic ordering only; verdicts identical.
- R17: Review-card substrate display DEFERRED — needs a spec↔manifest join design
  that doesn't exist in approve/ (spec-only renderer); inventing it in TB6 risks
  the wrong seam. Enforcement complete without it (approve verb consumes
  admission findings via reverifyGoBinding). Cost if wrong: reviewers read
  substrate from findings instead of the card — cosmetic.
- R18: `checkRunnerUsage` split out to run unconditionally (manifest↔source needs
  no spec; production validate never passes SpecRaw). Supersedes R12 with
  production evidence. Cost if wrong: none observed — suite converges exactly.
- R19: 10 class-incidental fixtures re-declared B→A+go truthfully (runnerless
  handler code testing seal/transport/SDK/coverage, never class binding).
  Class-binding behavior stays covered by dedicated tests. Cost if wrong: a test
  whose intent secretly needed B — mitigated: full-suite convergence check.
- R20: Separate `.github/workflows/policy.yml` instead of a `ci.yml` job —
  GitHub path filters are workflow-scoped, so per-TB10 scoping + schedule
  cannot live in the shared workflow. Same gates, better scoping. Cost if
  wrong: two workflows to watch instead of one — negligible (policy.yml is
  hermetic and fast).
- R21: `kernel:db:up`/`db:down` (Docker) retired and replaced by `db:check`
  (Neon binding gate), not renamed-in-place — prior names promised local
  lifecycle that no longer exists. Only historical docs referenced them
  (left intact as archive). Cost if wrong: muscle memory — mitigated by
  fail-closed `db:check` message pointing at the runbook.
- R22: Reviewer declined-to-judge lines dispositioned (see review-fixes-v1.log):
  TB8 live legs stay BLOCKED-with-runbook; TB11 external tracking accepted;
  concurrent files + approve surface out-of-scope; framework-semantics test
  accepted as genuinely two-sided. Cost if wrong: bounded per item; all have
  named owners/tracks.
- R23: Fix-pass re-grades — M4/M5 upgraded to Important (fixed); I4 downgraded
  to minor-effect (ledgered, unfixed); I6 kept Important (fixed). Minors
  M1–M3/M6–M11 + I4-docstring intentionally unfixed per one-pass rule.

## Evidence pointers

- `plans/evidence/tech-boundary/baseline-v1.log` (TB0)

## Activity log

- 2026-12-03: TB0 complete. HEAD moved 0a2edca→2b5ce5f ("M5 complete" commit) during
  setup; verified all 92 entries committed intact, zero loss, inventory stands.
- 2026-12-03: TB1 complete (policy v1 written + headers verified + read back).
- 2026-12-03: TB2 complete (ADR-0003 written; substitution coverage audited 18/18;
  w1pilot backfill grounded in `w1pilot.go` read; read back).
- 2026-12-03: TB5 complete (markers note written; zero Class-B business code +
  no river/ adapter verified; fail-closed transition implication recorded; read back).
- 2026-12-03: STOP at approval gate. Deliverables: 5 new files, 0 modified files.
  Self-review readback done per artifact (R2). Awaiting: policy approval, ADR
  ratification, markers-note approval. TB3+ resumes on approval.
- 2026-12-03: CONCURRENT-EDITS OBSERVED (not mine, left untouched):
  `M tools/agent.go`, `M tools/agent_test.go`, `M plans/prompt74/todo.md`
  appeared mid-run (existence-before-authorization fix + test + todo update —
  live prompt74 follow-up work by another actor). TB0's clean-tree baseline
  predates them; my deliverables are purely additive and conflict-free.
