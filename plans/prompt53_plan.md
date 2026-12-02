# Implementation Plan: MiniappSpec v4 Migration Planning (prompt53)

Target: [plans/prompt53.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt53.md)
(287 lines) + binding [plans/miniappspec_v4.md](/home/chaschel/Documents/go/miniapp-studio/plans/miniappspec_v4.md)
(479 lines, read in full). Nothing is implemented by this plan —
it plans the planning work, which itself stops before code.

## Goal

Execute prompt53 end to end: establish baseline, inventory the
real MiniappSpec implementation and every consumer, reconcile
authority boundaries (including the frozen-contract and roadmap
conflicts), design the v1/v3→v4 migration and minimal v4
implementation, and write the 13-section implementation plan —
then report and stop for approval.

## Success Criteria

- A consumer inventory with file-and-line evidence answers, per
  consumer, what it reads, why, whether that is user intent, who
  should own it after v4, and what happens to the consumer.
- An authority/ownership matrix places every removed
  responsibility with its actual owner; nothing is left
  "to be decided" except explicit owner decisions.
- Every frozen-contract and roadmap8 dependency on v1/v3
  execution/capability semantics is named with its impact;
  nothing frozen is silently broken or recreated elsewhere.
- The written implementation plan covers all 13 required
  sections, the full test strategy, rollback, and an
  acceptance gate — detailed enough that the next gate
  ("show exactly where old responsibilities go") is
  answerable from the plan alone.
- Git tree gains exactly one file during execution: the v4
  implementation plan under `plans/` per convention — on top
  of the four pre-existing untracked files
  (`plans/miniappspec_v4.md`, `plans/prompt53.md`,
  `plans/prompt53_plan.md` itself, `plans/prompt8_plan.md`
  which predates this work). Final state must show exactly
  those four plus the new v4 plan, and zero tracked
  modifications. No code, test, schema, or migration
  changes anywhere.

## Approach

### Key decisions

- D1. Unit structure mirrors prompt53's P0–P5 (traceability
  over novelty); test strategy (§8) is designed inside the
  plan-writing unit, not as a side quest.
- D2. Ownership before migration: no migration design until
  the inventory + authority matrix exist. The plan's core
  risk is recreating deleted complexity elsewhere, so the
  sequencing enforces the recommended next gate structurally.
- D3. v4 doc verified as binding: prompt53 §1's contract
  summary matches `miniappspec_v4.md` §2 verbatim in structure
  (`schemaVersion` = `miniappspec/v4`, `messages[]`, six
  message fields, flatness rules). Pre-flagged conflict:
  `spec/types.go` `ExecutionClass` A/B/C/D on `CapabilityOp`
  plus roadmap8's workflow classifications vs v4 §8, which
  explicitly excludes execution classes — resolved in U2,
  never assumed.
- D4. Generation source anchor (to verify, not assume):
  `studio.conversations` / `studio.messages` tables
  (`store/migrations/000011_*`) + `tools/conversation.go`
  are the authoritative-record starting point for v4
  generation design.
- D5. Evidence discipline: every inventory claim carries a
  file path + line or a named gap; prior docs (incl. v3's
  41 KB) are navigation, and the tree is the truth.
- D6. No-build rule (prompt53 §3, from the `studio` binary
  incident): planning needs no builds; if one becomes
  unavoidable it uses an explicit disposable `-o` path and
  is reported.
- D7. Baseline (verified this run): HEAD `8df9d32 prompt52`,
  tree clean except untracked `plans/prompt53.md` and
  `plans/miniappspec_v4.md`. This plan file becomes the
  third untracked file; nothing else may appear.

## Steps

### U0 — Baseline + governing reads (prompt53 P0)

- Record HEAD, branch, staged/unstaged/untracked state (see
  D7); re-verify immediately before any later write.
- Read in full: repo agent instructions + project memory,
  `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`,
  `plans/miniappspec_v4.md` (binding), `plans/miniappspec.md`
  + `miniappspec_v2.md` + `miniappspec_v3.md` (lineage),
  frozen R0/S1 (`r0/doc.go`, `r0/core.go`, `r0/policy.go`),
  roadmap8 (current roadmap) + `roadmap8_plan.md` class
  assignments, `contract.MiniappManifest`
  (`miniapp/contract/manifest.go`, external module).
- Confirm the v1/v3 document identities (which file is
  which version) before citing them anywhere.
- Validation: reading checklist ticked with line counts;
  baseline record matches a fresh `git status`.

### U1 — Inventory (prompt53 P1)

- Inspect every listed surface plus discovered ones:
  `spec/{types,validate,hash,path,primitives}.go` (+
  `display`, `inputs`, `jsonschema`, `read`, `required`),
  `render/`, `wizard/`, `genbuild/`, `geninput/`,
  `approve/`, `runner/`, `deploy/`, `contract.MiniappManifest`
  + tool manifests, `miniappspec.json` readers/writers
  (`artifact/contract.go`, `deploy/bundle.go`, `deploy/run.go`,
  `generate/generate.go`, …), generation/approval/bundling/
  testing/deployment/runtime entry points.
- Search indirect dependencies (field-name greps, not just
  `spec.MiniappSpec` references).
- Produce the five-question consumer inventory (§4.1 of the
  v4 plan): what read, why, intent-or-not, post-v4 owner,
  modify/redirect/simplify/remove.
- Validation: inventory completeness checklist (every listed
  path visited or recorded absent-with-cause); sample
  re-verification of 3+ entries by independent grep.

### U2 — Authority + frozen-contract impact (prompt53 P2)

- Build the ownership matrix from the prompt53 §5 table,
  grounded per row in U1 evidence; extend where the tree
  shows responsibilities the table omits.
- Apply the seven hard rules (no authority from MiniappSpec,
  no "approved"-text bypass, no silent agent-to-intent
  promotion, tenant from auth context, digests in Studio
  records, no invented IDs/history, unavailable reported
  honestly) as audit checks over the matrix.
- Assess frozen R0/S1 + roadmap8 + manifest impact item by
  item, naming the exact contract text/field in conflict
  (starting with the D3 execution-class conflict); anything
  needing owner approval goes to the unresolved-decisions
  list with options, never a silent choice.
- Validation: every U1 consumer row has an owner cell; every
  frozen-contract touch has an impact note or an explicit
  no-impact statement with reasoning.

### U3 — Migration + implementation design (prompt53 P3+P4)

- Migration design covering all twelve prompt53 topics:
  v4 read/validate, generation from `studio.messages` et al
  (D4), chronological order, verbatim human content,
  authorship distinction, multi-conversation packaging,
  redaction (platform secret detection, `[REDACTED]` marker,
  review flagging), missing history (honest unavailable),
  legacy preservation (old files recoverable, non-empty v1/v3
  sections accounted for, never silently dropped),
  rollout compatibility, digest continuity (digests live in
  Studio records, never in v4), rollback.
- Minimal implementation design: flat v4 types, strict decode
  (unknown fields/versions/duplicates/empty/oversize refuse),
  bounded secure I/O reusing platform primitives, round-trip
  serialization, conversation-to-v4 generator shape, consumer
  migration order, version/unknown-field rejection, and
  boundary regression tests proving v4 cannot authorize or
  execute. Enforce the eight prohibitions (no DSLs, registries,
  extension maps, derived sections, auth mechanisms, second
  conversation DB, duplicate manifests).
- Validation: each of the 12 migration topics + 8
  implementation areas maps to a design paragraph or an
  explicit owner question; prohibition checklist ticked.

### U4 — Write the v4 implementation plan (prompt53 §8+§9)

- Write under `plans/` per convention (next unused
  `promptN_plan.md`-style name verified unused immediately
  before writing) with all 13 required sections: verdict,
  baseline, inventory, authority matrix, frozen-contract
  impact, migration design, ordered units, exact files,
  test strategy + acceptance (§8's five categories
  instantiated: intent fidelity, provenance, security,
  consumer boundaries, migration), security/tenant
  requirements, rollback/compat, risks/owner decisions,
  final gate.
- Units are independently reviewable with dependencies and
  exit criteria; no unit starts with "figure out" scope.
- Validation: 13-section checklist; every factual claim
  traces to a U1/U2 evidence entry; full readback audit.

### U5 — Verify + completion report + stop

- Re-verify: read the saved plan back completely; confirm
  path + line count; git status proves only the new plan
  file appeared; confirm zero code/test/schema/migration
  changes; confirm no builds ran (or list each with its
  disposable output path).
- Report: path + line count, main architecture decisions,
  consumer migration findings, frozen-contract conflicts,
  proposed units, unresolved owner decisions, Git status,
  no-implementation confirmation. Then stop for approval.

## Validation Plan

- U0: reading checklist complete (agent docs, memory, v4 doc,
  lineage docs, r0/*, roadmap8 + class assignments, external
  manifest); baseline record (HEAD `8df9d32`, clean tree +
  two prompt files) re-verified at write time.
- U1: package checklist (all prompt53 §4 paths visited or
  recorded absent-with-cause); five-question inventory rows
  complete with file:line evidence; 3+ entries independently
  re-verified by second-pass grep.
- U2: matrix covers every U1 consumer + the 11 prompt53
  responsibility rows; seven hard rules applied as checks;
  frozen-contract + roadmap8 + manifest impacts itemized
  with exact references.
- U3: 12 migration topics + 8 implementation areas + 8
  prohibitions each dispositioned (designed or explicit
  owner question); no invented IDs/history/requirements.
- U4: 13-section checklist ticked; test strategy covers
  §8's five categories with concrete cases; full readback
  audit stable before delivery.
- U5: `git status` shows exactly four untracked files (the
  three baseline files above plus the new v4 plan) and zero
  tracked modifications; report contains all seven
  prompt53 §11 items.
- Highest-risk validation: **U1 inventory completeness** —
  a missed consumer invalidates the ownership map; mitigated
  by the dual sweep (listed paths + field-name/indirect
  greps) and the second-pass sample re-verification.

## Risks / Open Questions

- RISK: v1/v3 document identity ambiguous (which file is
  "v1"?). Mitigation: U0 confirms from content + history
  before citing versions anywhere.
- RISK: Conversation records lack needed fields (IDs,
  authorship, timestamps). Mitigation: U1 inspects the
  `studio.messages` schema + accessors early; gaps become
  explicit owner decisions, not assumed-away.
- RISK: roadmap8 class-conflict resolution needs owner
  input mid-stream. Mitigation: framed as options with a
  recommendation in U2; work continues on independent
  tracks while it pends.
- RISK: Scope creep into designing replacement manifests.
  Mitigation: D2 + the D4 anchor ("what exists first");
  any new-manifest proposal requires its own approval gate.
- OPEN: None before execution — but U2 is explicitly
  expected to surface decisions requiring owner approval
  (frozen-contract conflicts, roadmap8 class ownership).
  The agent recommends options and records them as
  unresolved owner decisions; it never settles them
  silently.
- Non-goals: any implementation (code/tests/schemas);
  running builds (or disposable-`-o` only with reporting);
  credentials, remote mutations, Neon/Fly/GitHub actions,
  commits, pushes; Tracker work; F-08–F-16 follow-ups.

If publish is later requested, units U0–U5 are separate
publication units in order; only U4 produces a file.
