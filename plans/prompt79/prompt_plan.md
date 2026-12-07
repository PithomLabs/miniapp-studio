# Prompt79 Execution Plan (prompt_plan v1, revised) — PLANNING ONLY

Task: execute `plans/prompt79/prompt.md` — produce the adversarially
reviewed next-sprint implementation plan at
`plans/vision/next-sprint-implementation-plan.md`.
This file plans HOW to do that work. No implementation authorized
by this plan; the prompt itself also forbids implementation.

Revision note: this v1 draft is unapproved and unexecuted, so it is
revised in place. Once approved or executed, any further change
becomes `prompt_plan-v2.md` per AGENTS_TODO.md §2 (frozen versions
are never edited). User-named base `prompt_plan.md` takes precedence
over the `-vN` convention for the initial file (explicit instruction
wins per AGENTS.md).

## 0. Tracking setup (do first at execution start)

Per AGENTS.md + todo skill + AGENTS_TODO.md, the prompt79 execution
is multi-phase tracked work. Before Phase 1:

1. Write `plans/prompt79/todo_plan.md`: this workflow instantiated
   for the track (this section's content, stabilized).
2. Write `plans/prompt79/todo.md`: THE live checklist — one section
   per phase below plus Closeout, each with a `Verdict:` line edited
   only on flips; `- [ ]`/`- [x]` items only (no in-progress state);
   each item carries verb + object + owner tag + done criterion.
   Bottom: append-only dated one-line activity log. No tables/chat/
   recaps in `todo.md`.
3. Maintenance: update `todo.md` in the same turn as every phase
   boundary, gate flip, or blocker change. A `[ ]`→`[x]` flip
   requires cited evidence on disk (tri-state: PASS observed /
   BLOCKED + runbook / NOT RUN, never PASS).
4. No `prompt_adv.md` unless the owner asks: the deliverable goes
   to owner review per the prompt; the skill's review prompt applies
   "after a major delivery (or when asked)" — not requested here.

Conflict resolved (recorded, not silent): prompt §9 says "write only
the implementation plan document," while the todo workflow wants
tracker + evidence files. Governing split: the USER explicitly
ordered the prompt79 tracker (explicit instruction wins), so
`todo_plan.md` + `todo.md` are authorized working files; the
DELIVERABLE remains the single plan document. No separate `*-vN.log`
evidence files (prompt §9 governs deliverables); `todo.md` evidence
pointers resolve to (a) plan-document sections and (b) inspected
repo paths with `file:line` citations, plus exact commands + results
for the bounded verification pass (Phase 4), quoted inline in the
plan. This satisfies "evidence pointers must resolve" without
creating a report collection the prompt forbids.

## 1. Input inventory (verified present)

Source documents (on-disk names drop the `(N)` suffixes — content
identity verified against the prompt's descriptions; all five read
completely before this revision):

| # | Prompt name | On-disk file | Content |
|---|---|---|---|
| 1 | `architecture(4).md` | `plans/prompt79/architecture.md` | 1293 lines: Doorman Q&A Q1–Q12 (security, Go retrofit, Sprites access, egress, 12-factor, Go port, agent loop, connectors, agent structuring, Custodian pattern, unification) |
| 2 | `deepseek(3).md` | `plans/prompt79/deepseek.md` | 216 lines: sprint-scope summary prompt — workstreams A (roles), B1–B7 (policy/pipeline/audit/custody/degraded/sandbox/classifier), C1–C7 (MCP narrowing) |
| 3 | `deepseek_discussion.md` | `plans/prompt79/deepseek_discussion.md` | 1205 lines: 5 folds, custody-track revision, Doorman/Custodian unification, role separation, local-vs-authority split, MCP remainder |
| 4 | `z(1).md` | `plans/prompt79/z.md` | 312 lines: sprint-kickoff prompt — two roles, 5 Custodian invariants, 8 MCP tools, harness-adapter contract, schema deltas, W1–W9 |
| 5 | `z_discussion.md` | `plans/prompt79/z_discussion.md` | 382 lines: Doorman→Studio folds, Machines credential revision + tiers, harness unification, two incarnations, skills-carry-framework, 8-tool surface |

Target path `plans/vision/next-sprint-implementation-plan.md` is
currently free (verified — re-check immediately before writing; use
the repo versioning convention if it appears).

The prompt has two halves ("same prompt in principle"): the first
(§1–§7, contradictions A–J, 20-section plan) and the restated second
(§1–§9, contradictions A–L, 24-section plan + work-unit format + §8
self-review). Execute the UNION: the second half's 24-section
structure governs the deliverable (superset), plus first-half-only
items (tracker mapping appears in both; keep both wordings' distinct
checks, e.g. first-half §D compatibility obligations + second-half
§E deprecation policy).

## 2. Authority baseline (Phase 1)

Locate and read fully from the live repo (never from attachment
paths). Mandatory path-remapping step first: the attachments cite
`docs/vision2.2.md`, `docs/plan.md`, `docs/todo.md`,
`docs/architecture.md`, `docs/interface_consolidated_v3.md`,
`vision2.2 §N`, `plan.md v1`, `V2P*-**` items, O1/O2 spikes, D2
discipline — resolve EVERY citation against the live tree
(`plans/vision/`, `plans/api/`, `plans/roadmap*`, `plans/prompt74/`,
`docs/adr/`, vision2.2/vision2.1 under `plans/`). If a cited file
or section does not exist, record it explicitly (prompt §1
requirement) — never silently substitute.

Baseline inventory (minimum):
1. Frozen mandate/vision + canonical architecture/roadmap + live
   tracker (`plans/vision/todo.md` — read only).
2. API v3 contract (`plans/api/interface_consolidated_v3.md`, digest
   `4fbbd83b…ff8e`) + committed AP1 implementation + acceptance
   evidence (`aa439e8`/`1239434`).
3. Kernel K1–K8 (`kernel/`), T1 catalogue (`t1/`), ADRs (`docs/adr/`,
   incl. 0018–0021), amendments.
4. MCP surface as built: `mcp/` tools/resources/transports/auth;
   `cmd/studio/` CLI; `Taskfile*.yml`.
5. Grants/approvals/policy/budgets/receipts/audit/credentials:
   `approve/`, `grants/`, `admit/`, `policy/`, `dbenv/`, `secrets/`,
   `broker/`, `store/` — distinguishing COMMITTED vs WORKTREE-HELD
   state explicitly (server/SOS surfaces are held out pending MCP2;
   never cite held-out code as the committed baseline without saying so).
6. Skills/templates/validators: `skills/`, `templates/`,
   `flowtranslate/`, `server/validate*` (held-out — see above),
   `scripts/`, Fly Sprite/Machine adapters, O2 evidence.
7. CI/parity: `.github/workflows/`, `ci-parity.sh`, security probes,
   evidence logs.

Known conflict (recorded): AGENTS.md §3 claims two Go modules
(root + kernel) and §5 omits sdk:/runtime:/mompop suites — STALE
(the tree now has runtime/, sdk/, t1/, miniapps/ modules). Live
tree + Taskfiles govern for FACTS; AGENTS.md governs for WORKFLOW.
Flag any further AGENTS.md drift found during inventory; do not
"fix" AGENTS.md (out of scope, needs its own instruction).

Phase 1 exit: source-hierarchy map (prompt authority order 1–6) +
conflict list (attachment-vs-frozen), each naming the governing
source. Standing resolutions: deliverable path + single-file rule
(prompt §7/§9 govern over deepseek.md's `docs/sprint-next-scope.md`
and z.md's `sprint-summary.md` + branch/implement steps); no
branches/commits (prompt §9 governs over z.md §0).

## 3. Adversarial source review (Phase 2)

For every substantial proposal across all five documents, answer
the prompt's 8 questions with repo evidence (paths, symbols,
callers, tests, tracker IDs). Classify each exactly one of
KEEP / CONSOLIDATE / DEFER / REMOVE-DEPRECATE / REJECT, in the
register format (Component/Behavior/Consumers/Evidence/
Classification/Replacement/Migration/Risk/Acceptance).

Proposal inventories to work through (checklist, not pre-judgment):

- deepseek.md: role table + 9 characteristics/role; B1 policy-file
  schema; B2 5-layer pipeline + shared helper + tool refactor list;
  B3 hash-chain + Merkle + `audit.verify` tool; B4 Track A/B/C
  custody (+ Studio-mints-derived-credentials claim — verify
  against R-ACC3/OQ-3: NO prod role exists; least-privilege
  unproven); B5 degraded matrix rows; B6 sandbox + golden
  checkpoint + malicious-go.mod test; B7 classifier rule;
  C1 ~10 tools; C2 5 resources; C3 `studio setup` bundle;
  C4 `validate-local` + parity test; C5 skill-tool deprecation;
  C6 kill/resume proof; C7 metric targets (hypotheses, not gates).
- deepseek_discussion: 5 folds + 5 Phase-0 ADRs + Phase 1/2/4
  additions; custody revision (V2P3-08..11, Track C deferral,
  `credential_isolation` field); 3 proposal modes (Embedded =
  post-MVP per §14.4 — test against prompt §6 deferral);
  ADR-PROPOSAL-CHANNEL + ADR-AGENT-LOOP-MODES (new ADRs need
  genuine unsettled decisions per §9 — challenge each);
  Role1/2a/2b tables + Class×Role matrix + golden-intent
  classification; ADR-MINIAPP-RUNTIME-MODES +
  ADR-FRAMEWORK-PORTABILITY + V2P2-09/V2P0-14..16/V2P2-10..12/
  V2P4-09 (verify each ID against the live tracker/roadmap —
  do not invent IDs that collide).
- z.md: Factory 5-exposure model; kernel-agent vs kernel-core
  profiles + dependency rule; 5 Custodian invariants verbatim;
  Doorman keep/refuse lists; 8 MCP tools (esp.
  `studio_invoke_skill` — prompt §C leans REJECT-general-form);
  harness_adapter_v1 + 3 adapter packages (prompt: max one seam
  without justification); schema deltas (kernel_releases,
  credential_bindings, deployments/approvals/audit_log amendments
  — verify against live `store/migrations/` + R-ACC3 reality);
  Tier 1/2/3 credentials; W1–W9 (reorder by REAL dependencies);
  metrics (Tier A = 0, one batched gate — hypotheses).
- z_discussion: prefix-scoped `studio-v-*` sprites; compiled
  per-run policy + digest-in-evidence; Go egress list + ordering
  invariant; T0-gated policy routes; two-sprite restore dance;
  gateway/connector/path-policy model; Paladin-shape refs;
  `harness_adapter_v1` + side-by-side rule; two-plane receipts
  (local-first + Neon system of record — verify against actual
  audit/receipt code, R25 fail-closed receipts).
- architecture.md (Doorman Q&A, third-party UNVERIFIED): extract
  only transferable, verifiable patterns — connector custody,
  DNS egress deny, golden checkpoints, name-prefix scoping,
  empirical probe transcripts, Jev-as-classifier inversion,
  GOPROXY-via-proxy (never direct), checkpoint-kills-session,
  12-factor notes. REJECT or flag as unverified: Fly platform
  claims, orchestrator loop, probabilistic gates, fail-open
  degradation, any "import Doorman code" reading.

Mandatory: resolve contradictions A–L in writing (both halves'
lists unioned; second-half F/G/H add the policy-schema audit,
pipeline-as-model-only, and hash-chain-extension rules). No silent
resolutions. Grounding rule: "exists" claims need path + symbol +
passing-test reference; "solved" claims need the caller chain.
Statuses: PASS / FAIL / UNPROVEN / UNRUN / STALE / BLOCKED only.

## 4. Bounded verification pass (Phase 3)

Read-only execution to ground current-state claims (no code changes):

- Cheap hermetic gates proving inventory facts: MCP tool inventory
  (code + tests), `admit`/`flowtranslate` suites, `task
  policy:check`, `ci-parity.sh`, validator/skill catalogue
  presence, Fly adapter surface listing.
- Do NOT run expensive DB/live suites for ceremony; cite filed
  AP1 evidence (verified at commit time) instead, marking anything
  not re-executed as STALE-by-date, never re-verified.
- Docker/Neon/Fly-credential needs: UNRUN with the exact owner
  action that would unblock (zero-CLI rule; owner items only if
  the prompt's contradictions cannot be resolved without them —
  prefer UNRUN + consequence statement).

## 5. Drafting the deliverable (Phase 4)

Write `plans/vision/next-sprint-implementation-plan.md` in one
pass (re-check path is still free first), beginning with the exact
required banner:

**Status: NEXT-SPRINT IMPLEMENTATION PLAN — PROPOSAL AWAITING OWNER APPROVAL. NO IMPLEMENTATION AUTHORIZED.**

All 24 second-half §7 sections (superset; fold in first-half-only
checks), workstreams A–E, work units in the mandated 13-field
format ordered by REAL dependency (mandatory vs optional vs future
separated), MCP before/after matrix + deprecation plan, policy/
custody decisions, sandbox/threat-model plan, parity/crash-resume
tests, Role 2b golden slice (shared scaffold; verify golden-intent
canonicity before selecting), frozen-contract audit, out-of-scope
register with return criteria, owner decisions (recommended default
+ consequence of deferral each), risks/assumptions, exit criteria,
tracker mapping to EXISTING IDs (propose new IDs only with
justification; never write the tracker), smallest-coherent-scope
recommendation.

Hard rules while drafting: no new authorities/primitives; no
frozen-contract reopening; no Doorman-claim adoption without
verification; no MCP-as-sandbox claims; no Machine/Sprite custody
equivalence; no time estimates; no second engines/ledgers; no new
ADRs except genuinely unsettled decisions (recommend, don't write).

## 6. Self adversarial review (Phase 5)

One scoped pass attempting to disprove the 12 prompt §8 claims.
Classify findings STRUCTURAL BLOCKER / MAJOR / MINOR /
NON-BLOCKING; fix inconsistencies IN THE PLAN DOCUMENT ONLY. Stop
after one pass unless a structural blocker forces rework (then one
bounded correction + re-check of affected sections only).

## 7. Discipline and non-goals

- Planning only: no source/test/migration/CI/Taskfile/ADR/tracker/
  contract modifications (tracker exception: `todo.md` maintenance
  per §0, explicitly ordered by the user); no branches, staging,
  commits, pushes, tags, deploys, migrations.
- Preserve all dirty/untracked work; never `git stash/reset/clean`
  or destructive checkout; never overwrite existing files.
- Single deliverable file (+ §0 tracking files). No fabricated
  results; every behavioral claim cites inspected code or a named
  honest status.

## 8. Completion criterion

Done when the deliverable exists with all 24 sections, the §8
self-review is recorded in-document with zero open STRUCTURAL/
MAJOR items, every claim is evidence-backed or honestly statused,
`todo.md` shows all boxes flipped with pointers, and a concise
handoff report names the file + key decisions + owner decision
list. Then STOP and await owner approval — no sprint start.
