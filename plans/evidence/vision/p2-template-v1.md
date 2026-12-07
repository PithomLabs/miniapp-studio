# V2P2-06 Class A template + SDK + six skills (v1) — 2026-12-06

## Implementation

- `sdk/` NEW nested Go module
  (`github.com/PithomLabs/miniapp-studio/sdk`, stdlib-only):
  v3 §3 authoring surface — App/Spec/Contexts/Query/
  Command/Job/Batch/Flow/Unkeyed/WithSignals/Site/
  Effect/Load/Tx/Wait/Sleep/Start/Approval/CapabilityRef/
  Aggregate + sentinel errors. Real behavior: fail-fast
  registration validation mirroring §3.3 (no-permission,
  misplaced-Unkeyed, keyless, versionless-async,
  Class-A-Uses, duplicates all panic) + duplicate-op
  rejection. Execution verbs panic without the P3
  runtime (loud, never simulated).
- `templates/class-a/`: Query + Command skeleton with
  self-verifying declared contract (MATCH), replace-token
  go.mod + binding README.
- `Taskfile.sdk.yml` (`task sdk:test`) following the
  kernel nested-module precedent.
- admit/ extraction tightened to the real SDK import path
  (alias-aware; fixtures import the real path via
  in-fixture replaces); handoff boundary gains the
  justified sdk contract-package exemption + M13
  classification; generic-instantiation unwrapping.
- Six Phase 2 skills per vision2.2:784
  (miniapp.scaffold, miniapp.implement.query/command,
  miniapp.test.author/diagnose, miniapp.security.prepare)
  with domain boundary + authority split in each.
- Honest deviation (documented): Go cannot infer handler
  output types from func literals, so Query/Command/Flow
  require explicit [I, O] type args where the frozen
  examples omit them. Semantics fully preserved; shapes
  otherwise exact.

## Tests (all green)

- sdk: registration records, 9 fail-fast panics, 6
  execution-stub panics, template compiles (build+vet),
  stdlib-only import guard.
- admit full suite (fixtures migrated to real SDK path).
- mcp suite (14-skill catalog reads).
- Lint: 14/14 LINT OK with fingerprints.
- Transcript: plans/evidence/vision/p2-skills-v1.log.

## Governance position (honest)

- Agent-complete: SDK + template + skills authored,
  lint-green, fingerprinted.
- PR + human review = V2P2-08 (owner-deferred).
- Activation follows that review; no activation tooling
  invented ahead of governance. Overall item NOT fully
  complete per §2 rule 7.

## Verdict

V2P2-06 agent PASS; governance completion owner-pending.
