# Prompt49 plan: decouple execution, generation, governance (+ verdict on MiniappSpec)

## 0. What is already established (do not redo)

- §5 root cause for `job-f09ce3a251846694` is CLOSED: systemd
  started the instance fine; opencode exited 0 after two proxy
  `allow:200` turns without writing `miniappspec.json`; collection
  failed. Evidence: instance journal + proxy audit lines. The
  systemd layer was exonerated, not implicated.
- Observability for the next such failure has since landed:
  `agent-launch` persists a scrubbed `agent.log` transcript and
  collect errors carry its tail; the prompt now instructs
  file-writing explicitly.
- Preliminary coupling map (from repo recon — verify, don't assume):
  the execution path (`control/`, `agentlaunch/`) touches `spec`
  ONLY for `MaxSpecBytes`, the artifact filename, and digest
  shape — never `spec.Validate`. Validation runs CLI-side
  post-dispatch (`cmd/studio/delegate.go`) and in governance
  (`runner/admission.go`, `server/artifact_decide.go`,
  `tools/artifact_verify.go`). The architecture may already BE
  decoupled; the coupling may live in ERROR REPORTING (every
  dispatch failure surfaces as `code: internal` +
  `next_action: inspect_status`) and TEST COVERAGE. The plan
  verifies this before changing anything.

## 1. Phase 0 — inventory and confirmation (repo-only, read-only first)

1. Complete the §3 dependency answers with file:line evidence:
   which components need MiniappSpec pre-execution (suspect:
   none — execution needs only AppID/intent/owner/model) vs
   post-generation (validate/admit/decide/verify).
2. Enumerate every dispatch-failure string from control error
   to CLI envelope; confirm the collapse to `internal`.
3. Inventory existing A/B/C coverage: execution fakes
   (`control` launcher harness, spool tests, PTY bootstrap),
   generation fixtures, governance suites (`spec`,
   `runner/admission`, `server/artifact_decide` — 20 tests).
4. Output: current-architecture map + gap list. STOP if the
   evidence contradicts the §0 preliminary map (re-plan rather
   than force-fit).

## 2. Phase 1 — error classification (repo-only implementation)

Introduce subsystem-attributed dispatch errors WITHOUT breaking
the existing envelope:

1. New `AppErr*` codes (additive only): `agent_launch`,
   `agent_runtime`, `agent_execution`, `artifact_collect`,
   (reuse `validation` for artifact validation),
   `governance_admission`, plus keep `internal` as the
   fallback. Map each to a precise `next_action`.
2. Thread classification from origin: launcher failures →
   launch/runtime; nonzero agent exit → execution (+ transcript
   tail already present); missing/oversize artifact → collect;
   `spec.Validate` errs → validation; admission/decide →
   governance. Control `Response` carries a machine-readable
   sub-code; the CLI maps it to the envelope.
3. Regression tests per class: each failure fixture must yield
   its own code AND must not mark the other subsystems failed
   (e.g. invalid artifact ⇒ execution recorded success +
   validation failed; systemd start failure ⇒ launch failed,
   generation/governance never invoked).
4. Full gates. No live calls.

## 3. Phase 2 — three independent verification paths

- Test A (execution without MiniappSpec): repo-side, extend the
  fake-systemctl harness with a no-op job shape (no spec
  involved, exit-code + stdout/stderr + metadata asserted);
  LIVE counterpart (owner-terminal, separately authorized):
  one no-op dispatch through the real template unit proving
  launch→run→collect-metadata with no artifact required. The
  live test needs a no-op job kind — design it so it cannot be
  mistaken for generation (distinct op or explicit flag, never
  the default path).
- Test B (generation without governance): repo-side, opencode
  doubles producing (i) a minimal valid spec → validate +
  digest + provenance recorded, (ii) an invalid artifact →
  execution success + validation failure, distinctly reported.
  Fixtures deterministic; no live model needed.
- Test C (governance without execution): mostly EXISTS — audit
  the 20 governance tests against the §6 checklist (admit,
  policy, review/approval transitions, release eligibility,
  invalid + policy-rejected fixtures); add only the gaps.
- Operational instructions: exact commands per path (repo
  commands + owner-terminal live command for A-live).

## 4. Phase 3 — maps, MiniappSpec verdict, report

1. Current + proposed architecture maps (dependency diagrams
   as text/ASCII in the report doc).
2. §11 decisive answer with demonstrated-responsibility
   evidence: what MiniappSpec owns (artifact contract:
   schema, validation, hashing, admission input) and must
   never own (execution requests, runtime config, process
   status). No removal unless the evidence demands it (none
   seen in recon).
3. Failure-semantics table (subsystem × code × next action).
4. Single report doc under `plans/` + this plan's acceptance
   table checked against evidence.

## 5. Boundaries (preserved throughout)

- No MiniappSpec deletion, no competing schemas, no new
  public types to rename existing concepts.
- Envelope stays backward compatible (additive codes only).
- No mocks substituted for the live Test A counterpart; no
  live work without per-step owner authorization.
- Tenant isolation, secret boundaries, P1-4, no-commit rule
  unchanged. No DB migrations, no new dependencies (stdlib
  only), no Fly/Connector/model calls except the one
  authorized live no-op dispatch.
- If any phase's evidence contradicts its premise, stop and
  re-plan that phase; do not bulldoze toward green.
