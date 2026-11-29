# Prompt41 implementation plan — Studio as CLI-native agent factory

## Goal

Implement `plans/prompt41.md`: Miniapp Studio as a local-first,
CLI-native control plane and agent-generation wizard that coding
agents must use from intent to deployment — OPS conversational
mode for non-technical owners, DEV machine mode with versioned
JSON contracts for agents — with Hearth's deployment strengths
adopted and its weaknesses fenced out, demonstrated by one
golden-path miniapp to verified execution plus a working kill
switch — enforcing a strict business-capability vs.
platform-primitive separation throughout
(`plans/prompt41_addendum.md`): users see outcome-oriented
capabilities only; primitives stay internal.

## Success Criteria

- `studio app` runs the full lifecycle (new → generate →
  validate → test → review → approve → deploy → status/stop)
  for the golden path, with a stable machine contract (JSON
  envelope, exit codes, `next_action`) at every boundary.
- Each §7 newbie pain point maps to a built behavior (coverage
  matrix in evidence, no orphan rows).
- Hearth §6 adopted (release identity, atomic switch, health-
  verified version, serialized deploys) and not inherited (app-
  level auth enforced, Neon authoritative, no credentials to
  the agent, pinned tooling, sanitized rendering, no shell
  interpolation, allowlisted paths, private internals, split
  code/data rollback).
- Class A–D keep execution semantics; effect-risk, trust-mode,
  placement are independent enforced axes (the Gemini/Z risk-
  collapse is rejected in code, not just in docs).
- Owner approval is a genuine interactive checkpoint, digest-
  bound; material change invalidates. No `--yes` bypass exists.
- Zero live-credential exposure; all existing authorization
  boundaries preserved (live ops owner-gated, G-01/F1/F35-08
  untouched, frozen docs untouched, no commits without ask).
- Capability/primitive separation holds end to end: OPS output
  never names a primitive; every capability resolves to
  registered, validated primitives; tests prove it across
  intent, generation, validation, review, and execution.

## Approach

Reconciliation-first: prompt41's P0 table mapped against the
actual tree before any new code.

| Prompt41 P0 | Current state | Delta |
|---|---|---|
| Interactive wizard | NOT BUILT (console UI exists, no CLI wizard) | BUILD |
| Canonical MiniappSpec | EXISTS (`spec/`: types, validate, hash) | EXTEND (new axes) |
| Intent-to-spec generation | NOT BUILT | BUILD on gateway builder lane |
| Deterministic admission | EXISTS (`runner/admission.go`) | EXTEND (4 axes) |
| Human-readable review card | PARTIAL (console artifact review; no CLI card) | BUILD CLI card on same data |
| Dry-run + test evidence | EXISTS (`runner/dryrun.go`, D5 verification) | WIRE into lifecycle |
| Real Sprite deployment | LOCAL PREREQS ONLY (B2-01A/B; Part 2 gated) | Broker + Hearth layout; live owner-gated |
| Real Connector call | FAKES ONLY (P3) | Live call owner-gated; Box check → GitHub fallback |
| Owner approval gate | F1 OPEN (decision doc only); `artifact.decide` human-only exists | BUILD digest-bound checkpoint |
| Activity/evidence + kill switch | PARTIAL (console views; framework `kill_switches` table, no Studio control) | BUILD surfacing |

Key decisions:

- **D1 — CLI shape.** One new group, `studio app`, with lifecycle
  subverbs — not 13 new top-level verbs (matches the `dev` group
  precedent; keeps `main.go` dispatch tidy). Machine envelope:
  `{state, miniapp, spec_version, spec_digest, validation, test,
  deployment, requires_human, next_action}`; stable exit codes;
  typed errors. Assumption, reversible.
- **D2 — Generator reuses the builder lane.** Intent-to-spec runs
  through the existing gateway/OpenCode builder path (D2
  OpenRouter), constrained to emit MiniappSpec declarations
  only. Custom Go (if any) flows through the Phase-D isolated
  artifact pipeline. No second LLM path is built.
- **D3 — Approval is a typed-confirmation checkpoint** bound to
  (spec digest, target, permissions, operation); any material
  change invalidates. No `--yes` flag exists anywhere near it.
  Reference: Tracker's `ownerauth` ceremony pattern,
  reimplemented in-studio (no cross-repo dependency). Separable
  from F1: approval binds to the ceremony, not to sessions —
  recorded as a stated limitation until F1 lands.
- **D4 — Deployment broker holds the token.** Agent-facing
  `deploy` creates a request only; the trusted local broker
  performs Sprite mutations after owner authorization. Release
  layout mirrors Hearth adapted to Go:
  `~/studio/releases/<commit>-<sha>/`, atomic `current`
  switch, serialized per target, commit-verified health gate
  (`plans/hearth.md:48-72,110-117`). Live ops stay owner-gated.
- **D5 — Taxonomy.** Keep A–D execution semantics per
  `plans/app_category_guidelines.md`; add effect-risk /
  trust-mode / placement as independent spec axes enforced by
  admission, with negative tests proving a Class-A write still
  needs authorization and a Class-D read-only flow does not
  need effect approval.
- **D6 — Scope cut.** POC = one golden path only: invoice
  review if Box is available, else the GitHub CI incident
  fallback (prompt41's own rule; Box availability is an S0
  verification task, not an open question). Composition (P1),
  full A–D routes (P1), web additions (P2) deferred. DBOS
  note: the W1 pilot ADOPTED the substrate; the POC need not
  demo multi-day waits — no conflict.
- **D7 — G-01 constraint (binding).** External writes stay
  disabled. Golden-path publish steps therefore run as
  approval-gated dry-run + labeled evidence ("would publish",
  never "published") until G-01 is fixed. The review card
  must label evidence levels honestly (fixture / read-only /
  dry-run / live-effect), never conflating them.
- **D8 — Execution tracked in Tracker.** One session per phase
  under `miniapp-studio`, context-pinned reports, `assess` +
  `queue` at phase boundaries (user-directed).
- **D9 — Capabilities vs primitives (addendum).** MiniappSpec
  carries both a business `capabilities` section (user-visible:
  review invoices, qualify leads, …) and an internal
  `primitives` mapping (triggers, connector ops, data access,
  transforms, conditions, approvals, scheduling, retries,
  effects). A primitive registry (registered + validated;
  unregistered use rejected at admission) is the single
  mapping authority. OPS rendering is capability-only by
  construction (the renderer has no access to primitive
  identifiers); DEV/agent mode exposes the full mapping.
  Rejected alternative: one flat spec with naming
  conventions — unenforceable, leaks under growth.

## Steps

- **S0 — Reconciliation + availability.** Verify the §6 Hearth
  claims against `plans/hearth.md` (done in planning; recheck
  at build time), confirm Box vs GitHub connector availability
  from official sources, record pins, enumerate owner-gated
  live checks. Doc-only; no code.
- **S1 — Machine contract.** `studio app` group skeleton,
  JSON envelope, exit codes, error taxonomy, `next_action`
  semantics. Golden contract tests (byte-stable JSON).
- **S2 — Spec + admission axes.** Extend `spec/` types,
  validation, hash policy with risk/trust/placement;
  enforce in `runner/admission.go`; fixtures + deliberate-
  rejection tests (incl. the D5 negative pair). Add the
  `capabilities` / `primitives` spec split + primitive
  registry; admission rejects unregistered primitives and
  capabilities with no mapping.
- **S3 — Generator.** Intent→spec via the builder lane;
  declaration-only output with provenance section;
  generator-version pinning. Generator emits capabilities
  + internal primitive mapping; mapping completeness is
  validated, never assumed.
- **S4 — OPS wizard.** Conversational flow, one question at
  a time, capability discovery, sensible defaults, plain-
  English permission statements. Capability-only by
  construction; primitives unnameable in OPS output.
  Pain-point coverage matrix.
- **S5 — Review + approval.** CLI review card (can/can-read/
  can-create/cannot-touch/reapproval-trigger), capability
  language only; D3 checkpoint; invalidation tests;
  bypass-attempt negatives.
- **S6 — Test/dry-run wiring.** Lifecycle-integrated dry-run
  with labeled evidence levels; fixture output never
  presented as live evidence (negative test).
- **S7 — Broker + deploy + kill switch.** Trusted broker,
  Hearth layout, atomic switch, health gate, serialization;
  local rehearsal green; live Sprite owner-gated. Kill
  switch surfacing over framework `kill_switches` +
  activity feed.
- **S8 — Golden-path E2E + evidence.** Full rehearsal,
  evidence report, Tracker assessment loop, residual
  register.

## Validation Plan

- Per phase: `go build ./...`, `go vet ./...`,
  `gofmt -l`, focused `go test -run <Phase> -count=1`,
  then the serial DB gate where touched
  (`task dev:test -- -- -run <pkgs> -timeout 30m -count=1`,
  owner terminal for live parts).
- Contract goldens (S1), deliberate-rejection fixtures
  (S2), bypass negatives (S5: scripted stdin, replayed
  approval after spec mutation, `--yes` absence),
  evidence-label negatives (S6: fixture output rejected
  as live proof), secret-hygiene tests (S3/S7: no
  credentials in argv, logs, transcripts, artifacts),
  separation tests (S2–S6: OPS transcripts contain zero
  primitive identifiers; every capability resolves;
  unregistered primitives rejected at admission).
- S7 local rehearsal: full deploy cycle against a local
  Sprite double; live Sprite + live Connector only under
  explicit owner GO each.
- S8: golden-path E2E with the review card, approval
  ceremony, deployment identity check
...[truncated 911 chars]