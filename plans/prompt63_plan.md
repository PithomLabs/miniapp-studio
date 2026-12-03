# Prompt63 Execution Plan v1 (autonomous Miniapp delivery)

Plan-only deliverable. No implementation, Neon, credential, commit,
or push authorization is granted by this file.

Target brief: `plans/prompt63.md` (autonomous execution mandate).
Authoritative architecture: `plans/roadmap8.3.md` (frozen).
Status baseline: `plans/roadmap8.3_status.md` (K2 awaiting re-review;
W2 Box live blocked; first-party UI excluded).

Note on shape: prompt63 §§8–9 forbid producing another large plan
instead of software. This plan is intentionally thin: work units,
gates, and boundaries only — just enough to authorize GO. Detail
lives in the per-Miniapp implementation notes the mandate itself
requires (Step B), not here.

## 0. Grounding (established in planning)

- Generator surface exists: `generate/`, `genbuild/`, `geninput/`,
  plus `apps/`, `studio/`, `spec/`, `models/`. No `miniapps/`
  output dir yet — first generation creates the convention.
- Taskfile organization exists (`Taskfile.yml` + domain files);
  new Miniapp targets extend it (new file or appended targets —
  implementer's call, existing naming wins).
- prompt62 (UI retirement → headless/API-first) is the authorized
  churn currently gutting `server/` + `e2e/`. This mandate MUST NOT
  touch those paths or depend on first-party UI behavior; expect
  tree flux and re-verify build before every gate.
- K2 re-review (`plans/prompt_k2_rereview.md`) runs in parallel and
  is NOT a prerequisite: K3 admission is unauthorized, so any
  generated Miniapp needing grant admission stays draft/read-only
  per prompt63 §5 until K3 exists. No K3 scaffolding to unblock a
  Miniapp.
- Neon remains Studio control-plane authority; Miniapp business
  state lives in the Miniapp's own approved persistence boundary,
  never Studio Neon, never SQLite-by-convenience.

## 1. Work units (prompt63 Steps A–F, gated)

### P63-A — Inspect (read-only)

Survey: frozen contracts (roadmap8.3 + Kernel v0), requirement
sources (CRM/VA, HR/WFM/payroll threads in plans/ + specs),
generator path (`generate/` + local OpenCode harness wiring),
Kernel adapters/conformance tests, Taskfile conventions, git state.
Record: what exists, what is stubbed, what is missing — with file
evidence. No edits except the Step B note below.

Gate: implementation note exists naming 1–3 candidate Miniapps with
purpose/users/inputs/outputs/deps/authority/failure-modes/state for
each. No multi-day comparison spike.

### P63-B — Select (one decision, recorded)

Pick the highest-value candidate implementable with available
evidence. Write the concise implementation note per prompt63 Step B:
purpose, acceptance criteria, assumptions (marked as such),
exclusions, and the Kernel-primitive subset (K1–K8) it uses.
Anything legally/financially consequential without a verified source
stays configurable, assumed-explicit, or out of scope.

Gate: note reviewed by the implementer against §2 boundaries; selection
is final unless a foundational blocker (prompt63 §7 list only) kills it.

### P63-C — Implement (the bulk)

Build the local-first generation path (use/improve the existing
generator + local OpenCode harness; no parallel mechanism), generate
the Miniapp, and complete the §6 vertical slice: validated input →
explicit rules → real result → persisted state → idempotent
re-execution → integration boundaries (real docs/SDKs; credentials
absent ⇒ contract + contract tests, live = NOT RUN) → CLI/API
interface → observable results/errors → fixtures + tests.
Taskfile targets for env-check/dev/build/fast-test/db-test/run/seed.
Root-cause fixes only; no weakened invariants; no new Kernel
primitives; provider logic in Miniapp userland.

Gate: Miniapp executes locally end-to-end via Taskfile targets.

### P63-D — Verify (T1→T2→T3, continuous)

T1 after relevant edits (unit + static); T2 for affected persistence/
integration (disposable DBs, owner-terminal per standing policy);
T3 at the milestone (regression, recovery incl. kill/restart +
duplicate delivery, security boundaries). PASS/FAIL/SKIP/NOT RUN
distinguished; no suite deletions/weakenings; no fake live evidence.

Gate: T1+T2 green on the slice; T3 green at milestone; results recorded.

### P63-E — Fix and finish (bounded)

Root-cause remediation with re-runs; one bounded self-review
(correctness, durability, security, errors, usability,
maintainability). No review-prompt chains; independent review only
if existing policy or a high-risk security change demands it.

Gate: self-review recorded; DoD checklist (§3) all checked or
explicitly bounded with impact.

### P63-F — Continue or report

Either start the next documented requirement on the same foundations
(without harming the first), or deliver the prompt63 §11 final
report (delivered/generation/run/verification/durability/files/
blockers/next-action). No report-only finish while implementable
requirements remain — but no invented requirements either.

## 2. Boundaries (binding)

- Frozen: roadmap8.3 three-plane/two-loop shape, release authority,
  no first-party UI, no GitHub/deploy authority in Miniapps, Kernel
  v0 contracts, no new platform abstractions for one Miniapp.
- Forbidden: destructive Git ops; discarding anyone's uncommitted
  work (incl. prompt62's); commits/pushes; deploys; production
  migrations; real customer data; invented results; weakened
  security/idempotency/recovery; UI/scaffold-only "delivery".
- Standing session principles apply: Taskfile-first + versioned
  `tee` logs, affected-tests-only scoping, owner-terminal for
  Neon/credentials/live, SKIP≠PASS, stop-and-report on unexpected
  deltas or the prompt63 §7 six-item escalation list ONLY (missing
  creds/sandboxes/docs are bounded limitations, not blockers).
- Coordination: prompt62 owns `server/` + `e2e/` — read-only for
  this mandate. K2 re-review owns the grants verdict — no dependency.

## 3. Definition of done (prompt63 §10, condensed)

Generation path usable locally; actual generator produced the
Miniapp under Go/Kernel conventions. ≥1 real automation Miniapp,
independently executable, documented inputs/rules/outputs/limits,
beyond toy CRUD. State persisted per §5's five categories; duplicates
and recovery addressed; no false effect success; boundaries intact.
Taskfile covers dev/build/test/run; reproducible from README.
Recorded results with honest NOT RUNs; nothing incomplete called
production-ready. Compile-only is not done.
