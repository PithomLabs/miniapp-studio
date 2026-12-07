**Status: NEXT-SPRINT IMPLEMENTATION PLAN — PROPOSAL AWAITING OWNER APPROVAL. NO IMPLEMENTATION AUTHORIZED.**

# Next-Sprint Implementation Plan — Miniapp Studio

Date: 2026-12-07. Baseline: `origin/vision-v2.2 @ 1239434` + verified
worktree state (held-out items marked HELD-OUT). Method: prompt79
Phases 0–5; every behavioral claim cites inspected code or a named
honest status (PASS/FAIL/UNPROVEN/UNRUN/STALE/BLOCKED).

## 1. Executive decision and sprint objective

**Decision:** the next sprint converges the tree, completes the
production-delivery path, and proves both golden intents through the
real Role 1 loop — adding almost no new architecture. The highest-
leverage fact of the baseline is that vision Phases 0–2 are
implemented-but-UNCOMMITTED (held-out worktree state with filed
evidence), while the attachments propose substantial new systems
(policy files, gateway, sidecars, Merkle, adapters). The sprint
therefore leads with convergence (W0), finishes the frozen Phase 3
delivery path, and takes only the attachment proposals that survive
adversarial review against repo truth (audit chaining, local
toolkit, Tier-2 credential honesty, sandbox completion, MCP
completion + deprecation marking).

**Sprint objective:** a clean tree in which one owner-operated local
Studio takes both golden intents (document summarizer, Slack
notifier) from intent to healthy Fly Machine deployment with full
evidence, proving authority-at-milestones, local iteration without
MCP chatter, and adversarial resistance of the new surface.

**What this sprint is NOT:** no Role 2a, no `studio_invoke_skill`,
no harness adapters, no policy-file authority, no credential
gateway/sidecar, no Merkle/signing service, no second engines or
ledgers, no MCP removals (fenced per ADR-0015; removal is post-MVP),
no frozen-contract changes, no dashboard, no remote MCP.

## 2. Source hierarchy and repository baseline

Authority order (prompt79 §1): (1) frozen mandate/vision —
`plans/vision/prompt.md`, `prompt2.md`, `vision2.2.md`,
`vision2.2_review.md`; (2) frozen plan — `plans/vision/plan2.md`
(APPROVED) + `roadmap-amendment-01.md` (APPROVED direction) +
`plans/vision/todo.md` (live tracker); (3) frozen contracts —
`plans/api/interface_consolidated_v3.md` (digest `4fbbd83b…ff8e`),
`kernel/` K1–K8, `t1/` catalogue, `docs/adr/0001–0021`,
`docs/mcp-framework-contract-v1.md` (FROZEN); (4) implementation +
tests as inspected 2026-12-07; (5) the five prompt79 attachments;
(6) this plan's recommendations. Conflicts resolve to the higher
source (§4 records each).

### Attachment path remap (verified against the live tree)

| Cited as | Resolves to | Status |
|---|---|---|
| `docs/vision2.2.md` | `plans/vision/vision2.2.md` | READ (1034 lines) |
| `docs/plan.md` v1 | `plans/vision/plan2.md` (APPROVED successor; v1 retained) | READ (1118 lines via v1 + R1–R10 diff) |
| `docs/todo.md` | `plans/vision/todo.md` | READ (579 lines) |
| `docs/architecture.md` (Doorman analysis) | `plans/prompt79/architecture.md` (the attachment itself) | READ (1293 lines) |
| `docs/interface_consolidated_v3.md` | `plans/api/interface_consolidated_v3.md` | READ (frozen, digest-verified) |
| `docs/DBOS.md`, `docs/adr/` | same paths | READ (DBOS skimmed; all 21 ADRs read) |
| `vision2.2 §N`, `plan.md v1`, `V2P*-**`, O1–O6 | `plans/vision/*` as above | VERIFIED (all resolve) |
| `upload/architecture.md` (z.md) | `plans/prompt79/architecture.md` | Same file (see §4-C15) |

### Baseline: committed vs held-out (the pivotal fact)

Committed (`origin/vision-v2.2 @ 1239434`): AP1 (runtime/, sdk/,
wireschema/, flowtranslate/, admit/ v3 surface, mom-n-pop +
golden-summarizer + host, templates/class-a,b, `studio contract|
flow`, policy audit entries + evidence gate, Taskfiles, CI
nested-db job, ADRs 0018–0021, `plans/api/`, ap1 evidence);
v0.1.0 base (kernel, t1, dispatch MCP, SOS migrations 000001–
000055, approve/ TTY ceremony, grants/broker/secrets/dbenv,
gateway OpenCode adapter, fly/ Sprite adapters); Phase-0
skeleton (MCP contract consts, 4 framework read tools,
Taskfile.vision.yml, O1/O2 spike evidence, thin setup/status/
doctor); skills seed (2 skills).

Held-out (implemented in worktree with filed p0/p1/p2 evidence,
NOT committed): MCP framework commands + 4 more reads
(`mcp/framework.go`, bindings, 6 test files); `server/` new
surface (validate/workspace/intent/plan/register/budget/approval/
ceremony + tests, needs MCP2 types); `approve/v2binding.go` +
`webauthn.go`; migrations 000056–000061; 12 catalog skills;
`envelope/`, `grants/envelope.go`; governance bundle (ADR-0017,
AGENTS.md/README/lifecycle lines); `plans/vision/*` prompts,
roadmap-amendment-01, p0/p1/p2 evidence. Consequence: the
sprint MUST converge held-out work before building on it (W0).
Nothing in §3–§5 below cites held-out code as committed
without saying so.

### Verification performed for this plan (read-only)

- `task mcp:test` → exit 0 (`ok mcp 2.974s`, worktree 2026-12-07).
- `task policy:check` → exit 0 (worktree 2026-12-07).
- `go build ./...` → exit 0, no output (worktree 2026-12-07).
- AP1 gates: PASS-as-of-commit `aa439e8` (full `-race` suite,
  sdk/offline, mom host, admit/server/deploy/cmd/policy,
  kernel/T1 hermetic, parity 15/15 — filed in
  `ap1-remediation-reassess.log`; NOT re-run for this plan).
- DB/live/Fly/Neon suites: UNRUN (need Docker PG / owner
  credentials; unblock = owner GO + bindings per V2P3-07 pattern).

## 3. Adversarial review of all five attachments

Method: every substantial proposal answered against (1) problem
reality, (2) existence in repo, (3) existing solver, (4) authority
duplication, (5) frozen conflicts, (6) complexity vs value,
(7) smaller alternative, (8) removal breakage. One verdict each:
KEEP / CONSOLIDATE / DEFER / REMOVE-DEPRECATE / REJECT. Repetition
across attachments counted as one claim, not corroboration.

### 3.1 deepseek.md (sprint-scope prompt)

- Role table + 9 characteristics/role → CONSOLIDATE into §6
  (roles exist in vision2.2 + roadmap-amendment-01; the
  characteristics are new documentation, not new code).
- B1 monolithic `policies/<project>.json` → REJECT as specified
  (§4-C11: duplicates grants, approve/, contract/envelope,
  budget, validator config; model allowlist has no authority
  behind it). Surviving question → W5 audit (default-reject).
- B2 five-layer pipeline + shared helper → CONSOLIDATE (plan2
  §7 already mandates ONE gate helper; extract shared code only
  on proven drift). Per-stage-transition receipts → REJECT
  (conflicts vision §11.2/§19 material-only audit — vision
  governs, §4-C3).
- B3 hash chain → KEEP minimal (columns + writer + verify +
  tests, W4); Merkle table/service → REJECT (no threat model
  needs it — single-writer Studio DB); `audit.verify` MCP tool
  → REJECT (no authority transition; verify via CLI/test
  helper; `audit_events` READ already contracted).
- B4 custody tracks → CONSOLIDATE (Track A exists in `fly/`;
  honest Tier-2 path KEEP as W7; generic Studio-minted derived
  credentials REJECT per §4-C9; sidecar DEFER).
- B5 degraded matrix → CONSOLIDATE (each row mapped to a real
  path in W7/W8 or marked N/A-with-reason in §5; hypothetical
  rows dropped).
- B6 sandbox + golden checkpoint + malicious-`go.mod` execution
  test → KEEP (W6).
- B7 classifier rule → N/A in tree (zero LLM calls in Studio
  decision paths — verified by grep over gateway/server/mcp/
  approve/ 2026-12-07); record the principle, no work.
- C1 10-tool replacement surface → REJECT as replacement
  (frozen 17-name contract governs); narrowing DIRECTION →
  CONSOLIDATE into deprecation marking (W14; removal post-MVP
  per D2/ADR-0015).
- C2 resources → DEFER (zero resources exist; tools serve reads
  today; revisit only on second-harness evidence).
- C3 `studio setup` bundle → KEEP (W2; setup exists thin —
  extend, don't fork).
- C4 `validate-local` + parity test → KEEP (W3; missing today —
  verified zero matches in `cmd/studio/`).
- C5 skill-tool deprecation → CONSOLIDATE (mark deprecated,
  retain per D2 window + contract migration notes).
- C6 kill/resume proof → KEEP (W13; SOS resume exists per
  V2P1-05 — extend to full proof).
- C7 metric targets → CONSOLIDATE (measure baselines; targets
  are hypotheses per vision §18, never gates).

### 3.2 deepseek_discussion.md

- 5 folds → verdicts as §3.1 B1/B4/B3/B5/B6 (same claims).
- 5 proposed Phase-0 ADRs + V2P0-14..16/V2P2-10..12/V2P4-09 →
  REJECT as new ADRs/IDs (Phase 0 closed; V2P0-14 TAKEN by
  corpus review — ID collision, §4-C4). Surviving work →
  W2/W3/W13 with NSP-* IDs.
- Custody revision (V2P3-08..11, Track C, `credential_isolation`
  field) → CONSOLIDATE into W7 (NSP-* IDs; V2P3-07/08 taken).
- 3 proposal modes → external-native KEEP (is the model);
  external-adapted DEFER to V2P4-04/V2P5 (existing items);
  Embedded REJECT for sprint (frozen §14.4).
- ADR-PROPOSAL-CHANNEL / ADR-AGENT-LOOP-MODES → REJECT (pipeline
  already mandated plan2 §7; modes already decided §14.4/D1;
  no unsettled decision remains).
- Role1/2a/2b tables + Class×Role matrix → CONSOLIDATE (§6).
- ADR-MINIAPP-RUNTIME-MODES / ADR-FRAMEWORK-PORTABILITY →
  REJECT (covered by roadmap-amendment-01 + ADR-0017 + §6).
- Local-vs-authority split doctrine + 3 ADRs → doctrine KEEP;
  ADRs REJECT (restate frozen §2.2/§7.2 + contract; plan
  text suffices).
- MCP remainder doctrine + metrics table → KEEP (doctrine);
  metrics as hypotheses.

### 3.3 z.md (sprint-kickoff prompt)

- Factory 5-exposure model → CONSOLIDATE (§6–§7; "generators
  via skills" REJECT as new mechanism — templates + skills
  exist, no generator system).
- kernel-agent / kernel-core profiles + dependency rule →
  CONSOLIDATE (rule already encoded: runtime/ + sdk/ separate
  modules, sdk leaf-only; kernel-agent DEFER per §14.4).
- 5 Custodian invariants → KEEP as doctrine (already encoded;
  restated in §7).
- Doorman keep-list → per-item: prefix scoping KEEP (W6);
  policy-before-code KEEP (W6); context-minimal gate KEEP
  (exists in plan2 §7 mandate — verify-or-extract in W5);
  T0-gated policy routes CONSOLIDATE (fly/ has Authorizer
  gates — coverage verified in W6); probe transcripts KEEP
  as evidence standard.
- Doorman refuse-list → KEEP (already frozen: no classifier
  authority, no fail-open, no orchestrator).
- 8 MCP tools → REJECT as replacement (frozen contract
  governs). Per-tool: `studio_invoke_skill` REJECT (frozen
  §2.2/§7.2/§14.4 + ADR-0004/0015); `gate_request` REJECT
  (`approval_request` exists); `list_bindings` REJECT (no
  bindings authority; broker leases stay internal);
  `list_kernel_releases` REJECT (`framework_get` covers
  versions); `get_run_state`/`get_approvals` REJECT as new
  names (`project_state`/`approval_status` exist).
- Harness adapters ×3 → REJECT for sprint (vision §2.1
  anti-adapter rule + D1 contract-based compatibility).
- Schema deltas → `kernel_releases` table REJECT (no
  consumer; versions served from code/registry);
  `credential_bindings` table REJECT (duplicates broker
  leases + capability grants); deployments/approvals
  column additions DEFER to W7/W9 (specify minimal IF
  needed); audit hash-chain KEEP (W4).
- Manifest runtime clause → CONSOLIDATE (extend miniapp.json
  minimally in W7/W11 as needed).
- Credential tiers → Tier 1 DEFER; Tier 2 KEEP (W7);
  Tier 3 vacuous-true (record, no work).
- W1–W9 → superseded by this plan's work units (§9);
  metrics as hypotheses.
- Branch-and-implement instruction → REJECT for this
  execution (prompt79 §9 planning-only governs, §4-C6).

### 3.4 z_discussion.md

- Prefix-scoped `studio-v-*` + compiled per-run policy +
  digest-in-evidence → CONSOLIDATE into W6.
- Go egress list + ordering invariant + two-sprite dance →
  KEEP as W6 constraints.
- T0-gated policy routes, side-by-side adapters, two-plane
  receipts → verdicts as §3.3 (verify-or-keep, REJECT,
  CONSOLIDATE respectively).
- Two-incarnation model + shared DNA → CONSOLIDATE (§6).
- Skills-carry-framework + 8-tool surface → verdicts as
  §3.3 (direction KEEP, surface REJECT, chokepoint REJECT).

### 3.5 architecture.md (Doorman Q&A — third-party UNVERIFIED)

Transferable, verifiable patterns → KEEP as referenced
standards: connector custody model (exists in `fly/`);
DNS egress deny; golden checkpoints; name-prefix scoping;
empirical probe transcripts as evidence standard;
GOPROXY-via-proxy (never direct); checkpoint-kills-session
(two-sprite constraint); Jev-as-classifier inversion
(doctrine). REJECT or mark UNVERIFIED: Fly platform claims
beyond what repo probes prove; orchestrator loop;
probabilistic gates; fail-open degradation; Go-port plan
(repo is Go); voice-agent material (no Studio surface);
12-factor notes (informative only). No Doorman code is
imported anywhere — patterns only, each re-proven here.

## 4. Conflict register and contradiction resolutions

| ID | Conflict | Governing source | Resolution |
|---|---|---|---|
| C1 | Tech-boundary policy (PROPOSED: Neon-mandatory incl. dev) vs vision2.2 §12 Docker-local default | vision2.2 (approved canonical) | Docker-local stands; policy needs v2 or vision amendment (owner OD-3) |
| C2 | Attachment MCP inventories (10/8 tools, new names) vs frozen 17-name contract | `docs/mcp-framework-contract-v1.md` (FROZEN) | Contract governs; no removals in sprint (D2/ADR-0015); deprecation marking only |
| C3 | B2 per-stage receipts vs vision §11.2/§19 material-only audit | vision2.2 | Material-only stands; per-stage receipts REJECTED |
| C4 | Proposed V2P0-14..16/V2P2-10..12/V2P3-08..11 vs taken IDs (V2P0-14 corpus review, V2P3-07/08) | plan2.md stable IDs | plan2 IDs govern; new units get NSP-* IDs |
| C5 | deepseek deliverable path `docs/sprint-next-scope.md` vs prompt79 §7 path | prompt79 (explicit task instruction) | This document's path governs |
| C6 | z.md branch-and-implement vs prompt79 §9 planning-only | prompt79 §9 | Planning only this execution |
| C7 | AGENTS.md §3/§5 staleness (2 modules, missing suites) vs live tree | Live tree for facts; AGENTS.md for workflow | Noted; AGENTS.md refresh is a separate instructed task, not this sprint |
| C8 | roadmap8.3_status (Dec 3: M3 PARTIAL/M5 BLOCKED, nested kernel, 0-go mom_n_pop) vs current verified state | Current verified state | 8.3_status is STALE historical (do not edit); AP1 + Phase 0–2 evidence supersede it |
| C9 | "Studio mints derived credentials" vs provider reality + R-ACC3 (no prod role, least-privilege unproven) | Repo truth + R-ACC3 | REJECT generic minting; owner-provided creds via secrets workflow; per-provider derivation only with provider evidence |
| C10 | Role 2a / embedded loop proposals vs frozen §14.4 + ADR-0004 | Frozen vision + ADR | DEFER 2a (unanimous); embedded loop REJECTED for sprint |
| C11 | B1/F monolithic policy file vs existing authorities (grants, approve/, contract, envelope, budgets) | Existing authorities | REJECT monolith; W5 audits per item with default-reject |
| C12 | Proposed MCP resources vs frozen tools-only contract | Frozen contract | DEFER resources; revisit on second-harness evidence via ADR |
| C13 | Merkle/signing service vs single-writer Studio DB threat model | Threat model (no external anchor need shown) | REJECT; minimal hash chain only (W4) with honest guarantee statement |
| C14 | Numeric targets (Tier A=0, one gate, 6–9 calls) vs vision §18 baselines-first | vision §18 | Hypotheses: measure baselines, never gate |
| C15 | `upload/architecture.md` (z.md) vs on-disk name | Live tree | `plans/prompt79/architecture.md` (verified same content) |

### Contradictions A–L (verdicts; rationale in §3 + §5)

- **A. Roles:** Role 1 + Role 2b in scope; 2a deferred (§6). Goldens are 2b services (amendment + §14.2). Class×Role matrix documented, not built.
- **B. Doorman vs Custodian:** unify on propose→authority→execute→receipt; MVP is external-harness (Custodian side) per frozen §2.2; no embedded loop.
- **C. MCP vs harness guards:** MCP is the authority/context protocol (contract v1); hooks are optional depth; isolation is infrastructure (O2 matrix). Zero new harness integration this sprint — the contract IS the integration.
- **D. `studio_invoke_skill`:** REJECT general form (frozen §2.2/§7.2/§14.4, ADR-0004/0015). Deterministic builder execution stays in existing runner paths (sandbox/Sprite backends), never agent invocation.
- **E. Tool counts:** frozen 17 govern; attachments' 10/8 rejected as replacements. Sprint: implement 4 missing handlers, fix dup row, mark deprecations.
- **F. Declarative policy:** REJECT monolithic schema (§4-C11); W5 audits surviving needs with default-reject.
- **G. Pipeline:** conceptual model only; plan2 §7 gate helper stands; extract shared code solely on proven drift.
- **H. Audit:** tamper-evidence genuinely missing (verified zero chain/Merkle/signing in tree) → minimal hash-chain extension (W4), honest guarantee (detects post-hoc tampering short of superuser rewrite).
- **I. Custody:** Sprite connectors exist (`fly/`); Machines get honest Tier-2 (W7) with `exposure: process` recorded; gateway/sidecar DEFERRED; generic minting REJECTED.
- **J. Sandbox:** O2 matrix (local host unisolated) governs placement; W6 lands held-out validate surface + proves Sprite backend or docker-sufficiency; GOPROXY-via-proxy; execution-based malicious-`go.mod` test; two-sprite restore constraint; policy-survives-restore UNPROVEN until tested.
- **K. Local/authoritative split:** thin setup/doctor exist — extend (W2); `validate-local` missing → build advisory runner + parity test (W3); version manifest PARTIAL → complete in W2.
- **L. Degraded:** rows mapped to real paths in W7/W8 (§5 table); hypothetical rows dropped; policy-unreadable row N/A (no policy file) with note.

## 5. Current-state inventory (paths, symbols, consumers, tests)

Status scale: COMMITTED / HELD-OUT (worktree, uncommitted) /
MISSING / PARTIAL. Tests cited ran green as noted or are
filed AP1 evidence (PASS-as-of-commit).

**MCP surface** — contract consts 17 names COMMITTED
(`mcp/contract.go`); served: 24 tools (8 dispatch reads + 6
agent-worker + 4 owner + 2 legacy skills + 4 framework reads)
COMMITTED; framework commands + 4 reads + bindings HELD-OUT
(`mcp/framework.go` diff, 6 test files); 4 contract tools
UNREGISTERED (`pr_prepare`, `deploy_request`, `handoff_get`,
`audit_events`); duplicate `validate_run` row HELD-OUT (bug —
fix in W1); 0 resources; stdio served (`mcp/server.go:185`
`RunStdio` via `cmd/studio/mcp.go:119`); HTTP handler unwired
(`mcp/server.go:193`); key auth 3 classes (`mcp/auth.go`).
Tests: `task mcp:test` exit 0 worktree 2026-12-07; T2/T3 live
legs UNRUN (owner-terminal).

**CLI** — 16 top-level verbs COMMITTED (`cmd/studio/main.go`);
thin setup/status/doctor COMMITTED (`cmd/studio/vision.go`);
`studio mcp serve` COMMITTED; `contract check` + `flow check`
COMMITTED (AP1); `app` 15 verbs COMMITTED (legacy path);
`validate-local` MISSING (verified); `dev test-neon` usage
string stale (minor, HELD-OUT-adjacent — note for W14).

**Skills/templates** — catalog seed 2 skills COMMITTED;
12 v2.2 skills HELD-OUT (`skills/catalog/*/`, lint green per
p1/p2 evidence); templates/class-a,b COMMITTED (AP1);
meta-skill + lint COMMITTED (`skills-author`, `scripts/vision/
skill-lint.sh` base); `.agents/skills/{studio-ops,todo}`
COMMITTED.

**Policy/authz** — `policy/` static gates COMMITTED
(`task policy:check` exit 0); `approve/` TTY ceremony
COMMITTED; `approve/v2binding.go` + `webauthn.go` HELD-OUT
(O1 WebAuthn primary per ADR-0016; live gesture
owner-deferred); `grants/` + `broker/` (KEK, leases,
revocation) COMMITTED; no monolithic policy file (none
exists — B1 has no base).

**Audit/receipts** — K4 `kernel/audit` + K8 `kernel/receipts`
COMMITTED (append-only, no chain); `app.audit_events`
append-only via revoked UPDATE/DELETE (000054) COMMITTED;
`orch_journal` COMMITTED; control-plane `receipts/`
emitter COMMITTED; hash chain/Merkle/signing: NONE
(verified repo-wide zero hits). SOS writes to
`app.audit_events` (mechanism in HELD-OUT `server/*.go`).

**Secrets/DB env** — `secrets/` registry + `dbenv/` endpoint
policy + broker mint/revoke COMMITTED; V2P3-07 credential
grants OPEN (owner); no Miniapp deploy-time injection path
(V2P3-04/05 OPEN).

**Validation/admission** — `admit/` v3 rules + `Verify` +
derived-contract COMMITTED (AP1); `flowtranslate/`
COMMITTED; `server/validate*.go` HELD-OUT (docker backend
real per p2 evidence; Sprite backend stub); O2 matrix
COMMITTED (`p0-o2-matrix-v1.md`: local host unisolated);
`sandbox/` adapters COMMITTED (per plan §3.6; Docker
placement).

**Fly** — Sprite-only surface COMMITTED (`fly/`: manager,
connectors, network policy, checkpoints, lifecycle +
fakes + tests); NO Machines API; `gateway/` agent-process
gateway + OpenCode adapter COMMITTED (owner-operated,
fenced per ADR-0015).

**Kernel/T1/API** — K1–K8 + pgstore + minirun COMMITTED
(frozen, green); t1 15-package catalogue COMMITTED
(locked); API v3 contract COMMITTED (frozen, digest
verified); AP1 runtime (all classes A–D + OP + ACC)
COMMITTED + remediation-verified (`aa439e8`).

**Miniapps** — mom-n-pop (A/B slices) + golden-summarizer
COMMITTED (AP1); mom-n-pop host COMMITTED; Slack
notifier MISSING (sender exists `server/sender.go`;
typed outbound capability new per plan §3.6).

**SOS schema** — migrations 000001–000055 COMMITTED
(incl. 000055 SOS core); 000056–000061 HELD-OUT
(intent digest, plan submit, approvals+webauthn,
budget minor, snapshots, validation runs).

**CI/parity** — `ci-parity.sh` 15/15 COMMITTED (AP1
M-14); GitHub Actions silent repo-wide since Nov 27
(standing UNPROVEN per plan §3.7); nested-db job never
ran hosted (standing future).

## 6. Role separation and handoff boundary

- **Role 1 (Factory, in scope):** local-first Custodian-style
  authoring MCP server (`mcp/` + `server/` + SOS). Owns the
  development lifecycle; never owns the agent loop (frozen
  §2.2, ADR-0004, V2P0-12 probe GREEN per p0-noinvoke-v1.log).
- **Role 2b (service Miniapps, in scope):** deterministic Go
  services on Fly Machines via API v3 + K1–K8; portable core
  (runtime/ + sdk/ modules prove it — zero Fly imports in
  portable paths). Both goldens are 2b.
- **Role 2a (agent-in-Sprite, DEFERRED):** unanimous (vision
  §14.4, prompt §6, all attachments). No agent loop, harness,
  or Sprite-agent product this sprint. Only seam preserved:
  `fly/` Sprite/connector surface stays intact (untouched).
- **Class×Role:** orthogonal dimensions. Class A/B ~ Role 2b
  for goldens; Class C/D exist ONLY as the AP1 runtime +
  Mom-n-Pop proof (amendment north star), not as golden scope.
- **Handoff (binding):** Role 1 produces approved snapshot +
  validation evidence + merged SHA + deploy record + handoff
  packet (ADR-0011 chain); authority ends at deployment.
  Role 1 never monitors Miniapp business ops post-handoff
  (§9.3). Agent autonomy note: deterministic services may
  make bounded provider calls without becoming agent loops.

## 7. Target architecture (verified direction, not a rebuild)

Role 1 stays the MCP authority plane (contract v1, stdio, key
auth) + SOS + validators + fenced provider adapters. Local
toolkit (`studio setup` bundle: contracts, skills, templates,
validator distribution, version manifest; `studio doctor`;
advisory `validate-local`) serves iteration; authority stays
at milestones (intent→plan→approve→register→validate→PR→
deploy→handoff). Role 2b Miniapps build on committed API v3
runtime + templates. Invariants restated (all already
encoded): agent proposes/Studio disposes; authority from
trusted identity + stored grants; no credential values in
agent context; typed inputs + authoritative state; fail
closed; value-free durable evidence; existing authorities
only. No new primitives, engines, ledgers, or contracts.

## 8. Essential features and prioritized workstreams

- **WS-A Converge (first):** land held-out Phases 0–2 work.
- **WS-B Role 1 completion:** MCP handlers, local toolkit,
  audit chain, policy audit, sandbox completion.
- **WS-C Delivery path:** Machines adapter, Tier-2
  credentials, PR adapter, promotion, deploy, handoff
  (V2P3-02..06).
- **WS-D Proof:** goldens through the real loop, adversarial
  delta, metrics baselines, exit artifact (V2P4-01..07).
- **WS-E Hygiene:** deprecation marking, NF-04 tracker fixes,
  AGENTS.md refresh proposal (Marcus, not sprint scope).

## 9. Concrete work units (dependency order)

Exact 13-field schema per unit: (1) ID, (2) Title,
(3) Problem and evidence, (4) Current behavior,
(5) Required change, (6) Explicitly excluded work,
(7) Files/packages expected, (8) Dependencies,
(9) Acceptance criteria, (10) Regression and adversarial
tests, (11) Evidence deliverable, (12) Definition of
done, (13) Risks and fallback behavior.

**W0.**
1. ID: `W0` (tracker `NSP-00`).
2. Title: Converge held-out Phases 0–2 implementation.
3. Problem and evidence: V2P0-06..V2P2-07 code + evidence
   exist only in worktree (mcp/ commands, server/ surface,
   migrations 56–61, 12 skills, approve/ webauthn+v2binding,
   envelope/; §5). Building sprint work on untracked code
   risks silent divergence.
4. Current behavior: tree builds + mcp/policy green in
   worktree (Phase 3 gates); ~215 held-out entries;
   held-out code unreviewed for commit.
5. Required change: triage-per-file review (same bar as
   ap1-publication-audit-v1.log), fix the dup `validate_run`
   row + any review findings, commit in reviewable slices
   (mcp → migrations → server → skills → approve/envelope
   → docs), re-green affected gates per slice; record SHAs
   in todo.md.
6. Explicitly excluded work: server/ files needing MCP2
   types stay held-out ONLY if the MCP2 dependency is
   still unlanded — re-verify at execution; new features.
7. Files/packages expected: paths above + `plans/vision/
   todo.md` (SHA records).
8. Dependencies: owner GO to commit (E1-analogous
   disposition for agent-held work). Blocks everything.
9. Acceptance criteria: `git status` shows zero files for
   in-scope paths; affected gates green post-commit.
10. Regression and adversarial tests: existing suites
    re-green (mcp, server, admit, migration round-trip);
    compile-check each slice exposes no MCP2-type leakage;
    drift check worktree-vs-committed behavior identical.
11. Evidence deliverable: commit SHAs + per-slice gate logs.
12. Definition of done: tree converged; all later units
    build on committed code.
13. Risks and fallback behavior: review finds real defects
    → fix-forward inside W0 (bounded to held-out defects);
    unbounded findings → escalate with evidence, sprint
    gated (fallback: descoped W0 with explicit carry list,
    owner-approved).

**W1.**
1. ID: `W1` (tracker `NSP-01`).
2. Title: MCP completion (missing handlers).
3. Problem and evidence: 4/17 contract tools have consts
   but no handlers (`pr_prepare`, `deploy_request`,
   `handoff_get`, `audit_events` — verified unregistered
   in `Server()`).
4. Current behavior: 33 names served (24 committed);
   calls to the 4 missing names fail unregistered; 17-name
   const registry already pinned by conformance tests.
5. Required change: implement the 4 handlers (handoff/
   audit = read paths now; pr_prepare/deploy_request
   against W8/W10 operator interfaces), wire
   registration, extend conformance tests.
6. Explicitly excluded work: new tool names, resources,
   removals.
7. Files/packages expected: `mcp/framework.go`,
   `mcp/server.go`, `mcp/*_test.go`.
8. Dependencies: W0. Full green of `pr_prepare`/
   `deploy_request` additionally requires W8/W10
   (staged acceptance — see field 12).
9. Acceptance criteria: 17/17 registered; contract
   harness green; zero-write negatives for reads.
10. Regression and adversarial tests: per-tool
    round-trips; unauthenticated + tenant-mismatched
    calls refused; idempotency redelivery returns
    original; unknown-field rejection; read-path
    table-diff negatives.
11. Evidence deliverable: harness log + tool matrix delta.
12. Definition of done: frozen contract fully served;
    reads + registration green in W1; the two PROTECTED
    handlers reach full green with W8/W10 (recorded
    staged acceptance, never stub PASS).
13. Risks and fallback behavior: backing operator
    unbuilt when handler lands → handler returns typed
    `unproven` (never stub PASS); fallback is the staged
    acceptance above, tracked explicitly.

**W2.**
1. ID: `W2` (tracker `NSP-02`).
2. Title: Local toolkit distribution.
3. Problem and evidence: framework contracts/skills/
   templates/validators have no versioned local bundle;
   `studio setup` prints config only
   (`cmd/studio/vision.go:29`).
4. Current behavior: thin setup/status/doctor; skills
   in-repo; templates committed; contracts in `sdk/` +
   `plans/api/`; validators undistributed; no version
   manifest.
5. Required change: extend `setup` to install contracts
   (from `sdk/` + `plans/api/` pinned copies — read,
   never fork), skills (from `skills/catalog/`),
   templates, validator bundle + version manifest with
   digests; `doctor` verifies installation + server
   compatibility.
6. Explicitly excluded work: new skill content;
   validator reimplementation (reuse `admit/`).
7. Files/packages expected: `cmd/studio/vision.go`,
   `Taskfile.vision.yml`, manifest schema doc.
8. Dependencies: W0.
9. Acceptance criteria: fresh-machine setup installs a
   verifiable bundle; version mismatch detected (not
   enforced here — enforcement is W3/`code_register`).
10. Regression and adversarial tests: install/verify/
    tamper-detect fixtures (modified bytes fail manifest
    check); consent test (setup never overwrites agent
    config without consent).
11. Evidence deliverable: install transcripts + tamper logs.
12. Definition of done: harness iterates offline against
    a pinned, verifiable bundle.
13. Risks and fallback behavior: bundle drift vs server
    → version manifest + skew-refusal (W3) contain it;
    fallback: narrow bundle to skills+contracts first,
    validators second (recorded descope).

**W3.**
1. ID: `W3` (tracker `NSP-03`).
2. Title: Advisory `validate-local` + parity.
3. Problem and evidence: no local validation (verified
   zero matches in `cmd/studio/`); agent iterates blind
   or spams authoritative runs.
4. Current behavior: authoritative `validate.run` only
   (held-out, lands W0); `admit/` static subset
   committed and reusable.
5. Required change: `studio validate-local` running the
   `admit/` static subset locally (advisory only, never
   an audit artifact); parity test vs authoritative on
   identical snapshots (mismatch = tooling bug);
   version-skew refusal at `code_register` with typed
   error.
6. Explicitly excluded work: executing untrusted code
   locally (static subset only — O2 matrix forbids
   more); audit artifacts from local runs.
7. Files/packages expected: `cmd/studio/` (new),
   `admit/` (reuse), parity corpus fixtures.
8. Dependencies: W0, W2.
9. Acceptance criteria: parity green on fixture corpus
   incl. adversarial fixtures; advisory labeling
   unambiguous in output + docs; skew refusal typed.
10. Regression and adversarial tests: malformed source,
    path escape, oversized input fixtures; output must
    never contain verdict words usable as PASS
    ("advisory" prefix asserted); skew-refusal battery.
11. Evidence deliverable: parity log + refusal transcripts.
12. Definition of done: local runs match authoritative
    or fail loudly as tooling bugs; skew refused.
13. Risks and fallback behavior: `admit/` subset
    insufficient for parity → fallback: narrow local
    scope explicitly + document the gap (never weaken
    authoritative to match).

**W4.**
1. ID: `W4` (tracker `NSP-04`).
2. Title: Audit hash-chain extension.
3. Problem and evidence: tamper-evidence genuinely
   missing (verified zero chain/Merkle/signing hits
   repo-wide).
4. Current behavior: `app.audit_events` append-only via
   revoked UPDATE/DELETE (000054); digests as unchained
   cross-refs; `orch_journal` append-only.
5. Required change: add `prev_hash`/`this_hash` (sha256
   over prev + canonical payload) to `app.audit_events`
   + writer update + `VerifyRange` helper + tamper
   tests (update/delete/reorder/discontinuity);
   concurrent appends under existing txn discipline
   (prove, don't rebuild).
6. Explicitly excluded work: Merkle, signing service,
   new tables, new MCP tool (verify via CLI/test
   helper).
7. Files/packages expected: `store/migrations/000062_*`,
   audit writer, verify helper, tests.
8. Dependencies: W0.
9. Acceptance criteria: tamper fixtures detected;
   honest guarantee stated in code comment + plan
   (§14: detects post-hoc tampering short of
   superuser rewrite).
10. Regression and adversarial tests: tamper battery;
    concurrent-append race test; writer-failure modes
    (no partial chain); doc asserts the bound (honesty
    test: "impossible" language fails review).
11. Evidence deliverable: migration log + tamper battery.
12. Definition of done: chain + tests green; guarantee
    documented.
13. Risks and fallback behavior: concurrent-append
    serialization gaps found → fallback: serialize via
    advisory lock with proof test; never ship racy
    chain.

**W5.**
1. ID: `W5` (tracker `NSP-05`).
2. Title: Policy-surface audit (default-reject).
3. Problem and evidence: B1/F propose authority that
   largely exists (grants, approve/, contract,
   envelope, budgets per §5); un-audited overlap risks
   duplicate state.
4. Current behavior: authorities exist separately with
   no consolidated map; no single knob inventory.
5. Required change: audit each B1/F field against its
   existing authority; specify ONLY knobs with no home
   AND a proven consumer (expected: zero or near-zero;
   sandbox profile selection is the single candidate —
   specify minimally or reject with reason).
6. Explicitly excluded work: policy file, policy
   language, new authority, code unless a knob
   survives (then minimal + its own acceptance).
7. Files/packages expected: plan §13 section; code
   TBD by audit (expected none).
8. Dependencies: W0.
9. Acceptance criteria: every B1/F field has an
   exists-here/missing-with-reason verdict.
10. Regression and adversarial tests: adversarial
    re-review of the audit itself (challenge 3+
    "exists" verdicts with counterexample probes);
    gate-helper drift check across handlers (shared
    helper ONLY on proven drift).
11. Evidence deliverable: audit table in §13.
12. Definition of done: audit landed; zero new state
    unless justified with acceptance.
13. Risks and fallback behavior: audit finds a real
    gap needing state → fallback: minimal
    specification with full acceptance (no scope
    creep without owner note).

**W6.**
1. ID: `W6` (tracker `NSP-06`).
2. Title: Sandbox completion + isolation proof.
3. Problem and evidence: authoritative validation of
   untrusted code needs proven isolation; docker
   backend exists held-out, Sprite backend is a stub;
   O2 matrix forbids local trust.
4. Current behavior: `server/validate*.go` held-out
   (docker real per p2 evidence); O2 matrix committed;
   `fly/` Sprite surface committed.
5. Required change: land validate surface (in W0);
   implement Sprite backend OR prove docker-sandbox
   sufficiency per O2 matrix (decision with probe
   evidence, either outcome acceptable); per-run
   compiled egress profile (proxy/sumdb/golang storage
   + github + codeload) with digest-in-evidence;
   golden image with preinstalled toolchain; two-sprite
   restore discipline; execution-based malicious-
   `go.mod` test (credential/network probes, not
   pattern scan).
6. Explicitly excluded work: policy-survives-restore
   claims (test it; UNPROVEN until green);
   `GOPROXY=direct` (REJECTED).
7. Files/packages expected: `server/validate*.go`,
   `fly/` reuse, evidence logs.
8. Dependencies: W0.
9. Acceptance criteria: execution test green; placement
   rule documented; verdicts digest-bound.
10. Regression and adversarial tests: malicious-`go.mod`
    execution test (DNS failure to credential hosts +
    successful module fetch); egress-violation attempts
    blocked; checkpoint-restore kills session (never
    self-restore); policy-survives-restore dedicated
    test.
11. Evidence deliverable: placement verdict + execution
    transcripts + digests.
12. Definition of done: one proven placement; rule
    documented; W10 unblocked on O2.
13. Risks and fallback behavior: Sprite org/access
    unavailable → fallback: docker-sufficiency path
    with O2-gap probes; if neither proves → W10
    BLOCKED honestly (no deploy code without verdict).

**W7.**
1. ID: `W7` (tracker `NSP-07`).
2. Title: Tier-2 credential path (Machines).
3. Problem and evidence: no Miniapp deploy-time
   injection path; goldens need one; Machines have no
   connector equivalent (Fly primitive).
4. Current behavior: `secrets/` registry + broker +
   `dbenv/` committed (Studio-side); V2P3-07 grants
   open; no miniapp injection; approval_requests
   held-out.
5. Required change: app-per-Miniapp enforcement in
   deploy flow; owner-provided credentials via
   existing secrets workflow (V2P3-07 pattern);
   deploy-time resolution outside agent context (via
   W15 secrets API); the returned secrets version is
   bound into the Machine create (`min_secrets_version`,
   R2a) so the deploy provably sees the injected
   generation; `exposure: process` recorded on
   approval/deploy records; rotation = explicit
   re-inject + restart; refusal battery.
6. Explicitly excluded work: generic minting, gateway,
   sidecar, scanner-as-gate.
7. Files/packages expected: deploy operator
   (W10-adjacent), `secrets/` reuse, miniapp.json
   `credentials` clause (minimal extension).
8. Dependencies: W0, W5, W15.
9. Acceptance criteria: injection + refusal battery
   green; residual risk recorded; owner accepts
   Tier-2 (OD-2).
10. Regression and adversarial tests: unbound app
    refused; missing binding refused; incomplete
    injection refused (no partial env); cross-app
    read refused (two-app test); rotation revokes
    old; missing exposure record blocks deploy.
11. Evidence deliverable: injection + refusal logs +
    OD-2 record.
12. Definition of done: goldens can ship with honest
    Tier-2 custody.
13. Risks and fallback behavior: OD-2 declined →
    fallback: W7/W10/W12 BLOCKED; gateway/sidecar
    scoping becomes a new proposal (out of sprint).

**W8.**
1. ID: `W8` (tracker `V2P3-02`).
2. Title: PR adapter + merge checks.
3. Problem and evidence: no in-repo PR adapter (owner
   uses gh manually; verified zero adapter code).
4. Current behavior: manual gh; branch protection on
   (repo policy); validation evidence exists per
   snapshot.
5. Required change: gh-subprocess typed adapter per
   plan2 §13 (prepare branch from validated snapshot,
   open PR with bound evidence, head==validated SHA);
   merge checks (repo + actor/policy + exact SHA +
   current evidence + envelope digest).
6. Explicitly excluded work: merge execution
   (human-only, frozen); new dependencies (gh reuse
   or policy:check gate).
7. Files/packages expected: new PR adapter package +
   tests.
8. Dependencies: W0.
9. Acceptance criteria: adapter + refusal battery green.
10. Regression and adversarial tests: head≠validated
    refused; unmerged SHA refused; stale evidence
    refused; actor-policy violation refused; digest
    substitution refused.
11. Evidence deliverable: adapter log + refusal battery.
12. Definition of done: evidence-bound PRs with merge
    gates enforced.
13. Risks and fallback behavior: gh-subprocess proves
    flaky → fallback: pin gh version + retry-with-
    evidence; SDK only behind policy:check + owner
    note.

**W9.**
1. ID: `W9` (tracker `V2P3-03`).
2. Title: Promotion operator.
3. Problem and evidence: no promotion operator;
   manifest ADR-0012 committed; dry-run prototype
   held-out (V2P1-08 done per tracker).
4. Current behavior: local Docker authoritative;
   Neon bindings + parity exist; no manifest/import/
   cutover path.
5. Required change: per plan2 §11 + R3: manifest →
   idempotent import → verify → FULL rehearsal on
   disposable Neon FIRST → cutover freeze.
6. Explicitly excluded work: business-data migration
   (separate auth); cutover without rehearsal.
7. Files/packages expected: promotion operator +
   tests (isolated branch).
8. Dependencies: W0.
9. Acceptance criteria: rehearsal + interruption/
   recovery proofs green on isolated branch.
10. Regression and adversarial tests: interruption
    mid-import resumes converging (no dupes);
    checksum mismatch fails promotion (never partial);
    concurrent writer fenced; conflict rules per
    table exercised.
11. Evidence deliverable: rehearsal log + recovery
    transcripts.
12. Definition of done: idempotent operator with
    proven cutover freeze.
13. Risks and fallback behavior: rehearsal reveals
    Neon semantic gap → fallback: narrow scope +
    re-plan (never cut over unproven).

**W10.**
1. ID: `W10` (tracker `V2P3-05/06`; folds V2P3-04 —
   same deploy flow, record don't renumber).
2. Title: Deploy + handoff.
3. Problem and evidence: no production delivery path;
   per plan2 §13 the deploy operator, Neon
   provisioning assertions, and handoff packet are
   all missing.
4. Current behavior: `appdeploy.go` partial
   (approval-resolved, refusal-typed); `provision.go`
   partial (tenant/operator); handoff missing.
5. Required change: exact merged SHA; per-Miniapp
   Neon + roles/TLS/RLS assertions; IMMUTABLE
   SOURCE-TO-IMAGE CHAIN (build context = byte-exact
   `git archive` of the merged SHA in a controlled
   environment → push to `registry.fly.io/<app>` →
   record the immutable digest from push output
   (`repo@sha256:…`, never a mutable tag) → create
   the Machine with `config.image=<digest-URI>` +
   `min_secrets_version` from the W7 injection →
   read back `image_ref.digest` on the Machine and
   verify equality before health checks; if the API
   rejects digest-form `config.image` → typed
   failure, NO tag fallback — tags are mutable and
   falling back voids the chain, explicitly
   forbidden); Fly Machine provision via W15 +
   Tier-2 injection (W7) + health/smoke; PUBLIC
   NETWORKING (verify-or-provision via W15
   `EnsurePublicNetworking`: app has allocated IP
   else `POST ip_assignments` with recorded type +
   services entry (ports/handlers) in machine
   config + public health-URL GET resolves 2xx/
   smoke — Machines are not publicly reachable by
   default, so absent networking refuses with a
   typed reason, never silent private-only);
   rollback target; handoff packet.
6. Explicitly excluded work: Companion, hosted Studio.
7. Files/packages expected: deploy operator (incl.
   image build/push/digest-verify steps),
   provisioning assertions, handoff packet, tests.
8. Dependencies: W6 (O2 verdict), W7, W8, W9, W15.
9. Acceptance criteria: deploy-refusal battery + one
   real deploy green with recorded image digest
   verified on the Machine + publicly reachable
   health URL.
10. Regression and adversarial tests: bad approval /
    unmerged / stale / over-budget / unlisted-
    capability refusals; digest-mismatch refusal
    (Machine image ≠ recorded digest → halt, never
    adopt); tag-mutability test (deploy always by
    digest URI, tags never trusted); networking-
    absent path (provision-or-typed-refusal, never
    silent private-only); kill Studio mid-deploy →
    resume converges (via W15 reconcile, never
    duplicate Machines); rollback re-points + health
    green.
11. Evidence deliverable: deploy bundle (incl. image
    digest chain record) + refusal battery +
    rollback transcript.
12. Definition of done: production delivery path
    proven end-to-end with rollback.
13. Risks and fallback behavior: O2/custody gates
    unmet → fallback: BLOCKED honestly (no deploy
    code without verdicts). OPEN GATE (W6 follow-up):
    `GOPROXY=off` proves fetching is blocked, not a
    successful fetch through an approved proxy with
    credential-host access denied — W10 exit needs
    either that proxy-fetch proof or an explicitly
    offline dependency model with reproducibility
    evidence; until then the gate stays open and W10
    exit is blocked honestly.

**W11.**
1. ID: `W11` (tracker `V2P4-01`).
2. Title: Summarizer vertical slice.
3. Problem and evidence: golden exists as code (AP1
   golden-summarizer), never ran the Role 1 loop.
4. Current behavior: code committed + unit-green;
   no end-to-end Role 1 run exists.
5. Required change: intent→plan→approve→register→
   validate→PR→merge→deploy→handoff end-to-end via
   MCP + owner gates; evidence bundle; transition
   counts recorded.
6. Explicitly excluded work: new runtime features.
7. Files/packages expected: evidence bundle (+ loop
   glue fixes only, bounded).
8. Dependencies: W1–W10.
9. Acceptance criteria: healthy URL + bundle;
   transitions counted (baseline metric, not gate).
10. Regression and adversarial tests: forgery, digest
    substitution, validate→PR mutation, stale
    evidence, cross-tenant cases on this loop;
    kill/resume mid-flow.
11. Evidence deliverable: golden bundle + counts.
12. Definition of done: summarizer healthy via the
    real loop with full evidence.
13. Risks and fallback behavior: loop defect →
    fallback: fix-forward bounded to loop glue (no
    runtime redesign).

**W12.**
1. ID: `W12` (tracker `V2P4-02`).
2. Title: Notifier vertical slice.
3. Problem and evidence: no Slack notifier golden;
   sender exists (`server/sender.go`); typed outbound
   capability missing (plan §3.6).
4. Current behavior: inbound events + sender exist;
   no scoped destination-approved outbound path; no
   golden run.
5. Required change: same loop as W11 + typed Slack
   outbound capability (new, scoped +
   destination-approved) + retry/idempotency/audit
   proofs.
6. Explicitly excluded work: inbound Slack (exists);
   new provider families.
7. Files/packages expected: capability code + golden
   bundle.
8. Dependencies: W11 (shared scaffold proven first).
9. Acceptance criteria: healthy URL + bundle +
   capability proofs.
10. Regression and adversarial tests: undeclared
    destination refused; scope escalation refused;
    replay deduped; sender failure retried then
    audited.
11. Evidence deliverable: golden bundle + capability
    proofs.
12. Definition of done: notifier healthy via the real
    loop with full evidence.
13. Risks and fallback behavior: provider API gap →
    fallback: narrow capability with recorded
    limitation (owner note).

**W13.**
1. ID: `W13` (tracker `V2P4-03..07`).
2. Title: Proof battery + metrics + exit.
3. Problem and evidence: no sprint-level proof yet;
   AP1 battery covers runtime classes (reusable);
   Role 1 loop + goldens unproven adversarially.
4. Current behavior: AP1 A01–A17 committed; V2P1-09
   RT1–4 held-out; no kill/resume, smoke, tally, or
   exit artifact for this sprint.
5. Required change: kill/restart/resume proofs;
   Claude smoke on frozen contract (V2P4-04);
   adversarial delta (A01–A17, reusing AP1 battery
   where overlapping — no duplicate battery);
   zero-CLI tally; residual register; exit artifact
   (only on all-PASS).
6. Explicitly excluded work: new attack classes
   beyond plan2 §15 + Appendix II.
7. Files/packages expected: battery + transcripts +
   tally + register + exit artifact.
8. Dependencies: W11, W12.
9. Acceptance criteria: exit artifact with per-gate
   evidence; all mandatory gates PASS.
10. Regression and adversarial tests: the battery IS
    adversarial; plus smoke-drift rule (contract fix
    + both re-run, never host branches).
11. Evidence deliverable: exit artifact bundle.
12. Definition of done: sprint exits iff all green —
    no ceremony pass.
13. Risks and fallback behavior: any FAIL/UNPROVEN/
    UNRUN on a mandatory gate → fallback: BLOCKED
    exit; fix-forward or descope only with owner
    plan amendment (never silent).

**W14.**
1. ID: `W14` (tracker `NSP-14`).
2. Title: Deprecation marking (no removals).
3. Problem and evidence: superseded surfaces lack
   deprecation markers (dispatch tools, legacy
   `skills_list/get`); two stale strings found in
   inventory (`dev test-neon` usage, `app.go` header).
4. Current behavior: all surfaces live, unmarked;
   T2 green; no removal timeline documented.
5. Required change: mark dispatch tools + legacy
   `skills_list/get` deprecated in code comments +
   contract notes + deprecation timeline doc; fix
   the two stale strings.
6. Explicitly excluded work: ANY removal (post-MVP
   window per D2/ADR-0015, needs owner GO).
7. Files/packages expected: markers in `mcp/` +
   contract notes + timeline doc.
8. Dependencies: W0 (parallel-safe anytime after).
9. Acceptance criteria: markers + doc landed; T2
   still green.
10. Regression and adversarial tests: T2 re-green
    post-marking (regression); deprecation-doc
    completeness check (every dispatch tool +
    legacy skill named); dead-code proof for
    `runDevTestLegacy` (zero callers incl.
    reflection) else keep.
11. Evidence deliverable: markers diff + T2 log.
12. Definition of done: deprecation explicit,
    removals still gated post-MVP.
13. Risks and fallback behavior: marking breaks a
    consumer test → fallback: narrow markers to
    comments-only (no behavior change, ever).

**W15.**
1. ID: `W15` (tracker `NSP-15`).
2. Title: Fly Machines adapter (provision, deploy,
   secrets, health).
3. Problem and evidence: `fly/` is Sprite-only —
   verified zero Machine types (only prose matches);
   W7 needs secrets injection and W10 needs
   provision/deploy/health, and no API client exists.
   A create call that times out ambiguously (Machine
   possibly created, response lost) has no recovery
   path without list-by-identity reconciliation.
4. Current behavior: Machines touched only via owner
   manual ops / docs; `appdeploy.go` has approval-
   resolved refusal typing but no Machine calls;
   `FakeSpriteManager` pattern exists to mirror.
5. Required change: new `fly/machines/` package:
   `MachinesAPI` interface (CreateApp/DeleteApp —
   app-per-miniapp needs app creation, OD-5 needs an
   isolated throwaway; CreateMachine/Get/Delete/Wait,
   ListMachines-by-metadata, SecretsSet/SecretsList-
   names+digests, SecretsDelete, HealthCheck,
   EnsurePublicNetworking)
   + HTTP client (token from secrets workflow, never
   logged) + `FakeMachinesManager` mirroring the
   Sprite fake. PINNED FLY CONTRACT (verified against
   docs.fly.io machines/apps resources 2026-12-07;
   live-API divergence is a typed finding, never a
   silent substitution): CreateMachine →
   `POST /v1/apps/{app}/machines` with deterministic
   `name` = f(deploy-id) (operability/debug signal
   ONLY — the OpenAPI spec states names are NOT
   required unique, overriding the prose docs; R2a),
   `config.image`, and
   `config.metadata{deployment-id, merge-sha,
   image-digest}`; ListMachines →
   `GET .../machines?metadata.deployment-id=<id>`
   (exact server-side filter syntax); Get →
   `GET .../machines/{id}` (read-back carries
   `image_ref.digest` + name + metadata); Wait →
   `GET .../wait`; EnsurePublicNetworking →
   `POST .../ip_assignments{"type":…}` + services in
   machine config. Reconcile-or-create: create → on
   timeout/ambiguous error, ListMachines by
   deployment-id → exactly one match: ADOPT only if
   the intent triple (metadata deployment-id, name,
   `image_ref.digest`) matches exactly, else typed
   conflict — uniqueness comes from deployment-id,
   never from name (R2a); zero matches: exactly one
   retry, then typed failure; MORE THAN ONE match:
   typed conflict, fail closed (never auto-pick —
   metadata has no server-side uniqueness).
   Concurrent creators: Studio-side advisory
   serialization per deploy-id; a race that still
   duplicates surfaces as conflict, never silent
   merge. Secrets wire pins (OpenAPI-verified R2a):
   SecretsSet → `POST .../secrets/{name}`
   (`{"value"}`) or bulk `POST .../secrets`
   (`{"values"}`), returning `{version}`;
   SecretsList → `GET .../secrets` (names+digests;
   the client MUST NEVER send `show_secrets=true` —
   fenced in code + test); freshness binding: every
   create passes `min_secrets_version` from the set
   response so the Machine provably sees the
   injected generation. Idempotent lifecycle
   (deploy id per merge-SHA+env; states + rollback
   target); typed errors (denied / not-found /
   conflict / unproven); redaction tests (secret
   values never in errors/logs — including the
   set-response value echo). Integration
   boundary: W7 calls SecretsSet/SecretsList ONLY;
   W10 calls provision/deploy/health/networking ONLY
   — enforced by an import-graph fence test (V2P0-12
   pattern); nothing else imports the adapter.
   Authorization: owner credentials via existing
   secrets workflow; adapter never mints, scopes, or
   caches authority beyond the call.
6. Explicitly excluded work: Sprite changes; gateway
   changes; Companion; hosted Studio; multi-region /
   scaling policy (single-machine deploy only).
7. Files/packages expected: `fly/machines.go` +
   `_test.go` + fake; `secrets/` reuse (no changes
   expected).
8. Dependencies: W0. Blocks W7/W10.
9. Acceptance criteria: fake-driven battery green;
   redaction tests green; import-fence test green;
   ambiguous-create retry proven adopt-not-duplicate;
   live throwaway proof green (needs OD-5) or
   honestly UNRUN with W10 gated.
10. Regression and adversarial tests: lifecycle
    (create/wait/healthy/unhealthy/timeout/kill);
    idempotency (same deploy id → existing, never
    duplicate); AMBIGUOUS-CREATE test (fake drops
    the create response after server-side success;
    retry must List-adopt the existing Machine and
    MUST NOT create a second — assert single
    Machine + adopted identity); ListMachines filter
    correctness (assert the client emits exactly
    `?metadata.deployment-id=<id>`; deployment-id
    selector exact); ADOPT triple-verify (wrong
    name, wrong metadata, or wrong `image_ref.digest`
    on the found Machine → typed conflict, never
    adopt); MULTI-MATCH conflict (two Machines share
    the deployment-id → typed conflict, never
    auto-pick); auth failure typing (bad token →
    typed error, no retry storm); secrets-list
    names+digests-only assertion; networking
    ensure/idempotency (IP allocate recorded by
    type; services asserted in config);
    live create+destroy on throwaway app;
    show_secrets fence (list query never contains
    show_secrets — assert on the captured wire
    query); min_secrets_version passthrough (create
    body carries the injected generation).
11. Evidence deliverable: battery log + live
    transcript (or UNRUN record) + fence output.
12. Definition of done: adapter merged + green +
    consumed by W7/W10 with zero direct HTTP calls
    outside `fly/`.
13. Risks and fallback behavior: Fly API drift →
    fallback: pin API version + record; live proof
    blocked on access → fallback: fakes + recorded
    UNRUN, W10 exit blocked honestly; secrets-list
    returns values → fallback: refuse the list path,
    use names-from-SOS only (never log values);
    server-side metadata filtering differs from
    docs → fallback: client-side filter over full
    app list (bounded: one app holds few Machines).
    R2a: prose-docs vs OpenAPI divergence on name
    uniqueness → fallback: spec wins (recorded in
    §5); OD-5 re-verifies live.

## 10. Dependencies and execution order

W0 → {W1, W2, W4, W5, W6-start, W8, W9, W15} →
W3 (needs W2) → W7 (needs W5 + W15) → W10 (needs
W6/7/8/9/15) → W11 → W12 → W13. W14 anytime after
W0 (parallel-safe). Critical path: W0 → W15 → W7 →
W10 → W11 → W12 → W13 (delivery spine; W8/W9 join
at W10 in parallel with W6/W7); W6/W7 join at W10
(O2 + custody gates). W4/W5 are leaf-adjacent (no
dependents except W13's battery). No phase may
start W10+ without W6 verdict + W7 acceptance +
W15 green.

## 11. Codebase optimization register

| Component | Current role | Disposition | Replacement / migration | Risk if removed |
|---|---|---|---|---|
| Dispatch MCP tools (`agent.*`, spool) | v0.1.0 agent loop (T2-pinned) | DEFER removal (post-MVP window, ADR-0015); mark deprecated (W14) | Framework tools (already served beside) | Breaks T2 + OpenCode T3 harness |
| Legacy `skills_list/get` | Seed skill reads | DEFER removal; mark deprecated (W14) | Framework `skill_list/get` + local files (W2) | Breaks T2-era consumers |
| Static framework content over MCP | Served via tools today | CONSOLIDATE (W2 local bundle; tools retained, de-emphasized) | `studio setup` artifacts | None (additive) |
| Dup `validate_run` table row | Registration bug (held-out) | REMOVE (W0 review fix) | Single row | Double-register confusion |
| `dev test-neon` usage gap, `app.go` header | Stale strings | REMOVE staleness (W14) | Corrected strings | None |
| Unused `runDevTestLegacy` | Dead code (`cmd/studio/dev.go:843`) | REMOVE (W14, needs dead-code proof first) | None | Must prove zero callers incl. reflection |
| Per-stage audit receipts (proposed) | Not built | REJECT (C3) | Material-only audit (existing) | N/A (unbuilt) |
| Policy file/monolith (proposed) | Not built | REJECT; audit in W5 | Existing authorities | N/A (unbuilt) |
| `studio_invoke_skill` (proposed) | Not built | REJECT (§4-D) | Skills (agent-executed) + runner backends | N/A (unbuilt) |
| Harness adapters ×3 (proposed) | Not built | REJECT for sprint | MCP contract (D1) | N/A (unbuilt) |
| Merkle/signing/audit tool (proposed) | Not built | REJECT (§4-C13) | W4 minimal chain | N/A (unbuilt) |
| Gateway/sidecar/minting (proposed) | Not built | DEFER/REJECT per §3.1-B4 | Tier-2 path (W7) | N/A (unbuilt) |
| Resources (proposed) | Not built (zero exist) | DEFER (§4-C12) | Tool reads (existing) | N/A (unbuilt) |
| Embedded agent loop (proposed) | Not built | REJECT (§14.4/ADR-0004) | External harness (frozen) | N/A (unbuilt) |
| skills/catalog/README staleness | Says "will hold" (14 entries exist) | REMOVE staleness (W14) | Accurate README | None |
| templates/class-b binary | Build artifact in template dir | REMOVE from tree (W0 hygiene; add ignore rule) | Rebuildable via `go build` | None (regenerable) |
| mom-n-pop-host binary | Build artifact | REMOVE from tree (W0 hygiene; extend ignore) | Rebuildable | None (regenerable) |

## 12. MCP current-vs-target surface and migration

Current served (worktree): 33 names (8 dispatch reads + 6
agent-worker + 4 owner + 2 legacy skills + 13 framework:
8 reads + 5 commands). Committed subset: 24 (framework
commands + 4 reads held out). Target end-of-sprint: 37
served = current 33 + 4 missing handlers (W1), zero
removals, deprecation markers on dispatch + legacy skills
(W14), dup row fixed (W0). Contract consts already pin 17
framework names — no const changes. Migration: T2 stays
green throughout (D2); removal window is post-MVP with
owner GO (ADR-0015). Resources: none added (§4-C12).

## 13. Policy and authorization consolidation plan

No new policy authority. Consolidated model (all existing):
identity/scope from MCP principal (`mcp/auth.go`); project
binding + capability envelope from SOS grants
(`capability_grants`, `grants/`); approvals from `approve/`
+ `approval_requests`; budgets from `orch_budgets` (+ W10
unified API per V2P1-07 — verify landed in W0 review);
plan §7 gate helper as the single enforcement shape
(verify-or-extract shared code in W5 — shared helper ONLY
if drift is proven). W5 delivers the per-knob audit; any
surviving knob gets minimal specification + its own
acceptance. Degraded rows: approval-absent→deny (exists in
contract: `needs-approval`); validator-incomplete→INCOMPLETE
(R9, in held-out Verify — lands in W0); Neon-down→typed
halt (exists as connection error; W9 makes it typed);
state-conflict→`conflict` deny (exists in plan_submit —
verified: supersession rotation tested in plan_test.go);
toolkit-mismatch→refuse in validate-local (W3 as built —
a register-side refusal needs frozen-contract fields that
do not exist; contract minor explicitly deferred, needs
ADR + owner trigger); policy-unreadable N/A (no policy
file).

### W5 audit table (executed 2026-12-07, default-reject)

| Proposed knob (B1/F) | Verdict | Existing authority / evidence |
|---|---|---|
| Allowed MCP tools (per-project) | REJECT | Frozen 17-name contract IS the surface (`mcp/contract.go`); no per-project variance consumer exists |
| Permitted execution classes (policy) | REJECT | Classes ride each submission, validated vs contract (`SubmitPlan`, `admit.Verify`); no project-level policy needed |
| Capability envelope | EXISTS | `capability_grants` + `grants/` + broker; enforced at plan submit (`TenantCapabilityCovered`) |
| Approval requirements per type | EXISTS-AS-FLOW | Universal human ceremony for all completions (`server/ceremony.go`, localhost-only); no second approval type exists → no matrix (trigger if one appears) |
| Sandbox policy file | REJECT | Single sandbox; knobs are code constants + W6 evidence; per-project variance has no consumer |
| Model allowlist | REJECT | Zero model calls in Studio decision paths (verified by grep over gateway/server/mcp/approve/); an allowlist with no enforcement point is theater |
| Degraded-mode settings | REJECT as config | Degraded rows are code behavior + tests (B5 mapping above); configurable degradation = fail-open risk |
| Shared gate helper (B2) | NO EXTRACTION | Uniformity verified across all 17 framework handlers (class gate + strict decode + Validate + nil-check + principal attribution); dispatch generation differs by frozen design; trigger: behavioral divergence |
| B5 degraded rows | MAPPED | approval-absent→deny (contract + unbound-unproven, tested); validator-incomplete→INCOMPLETE (R9, tested); policy-unreadable N/A; Neon-down→W9 typed; state-conflict→deny (tested); toolkit-mismatch→validate-local refusal (W3) |

Surviving knobs requiring new state: ZERO.

### W5 RLS/bare-ID audit (executed 2026-12-07)

Finding: 9 server/ reads relied solely on RLS (bare-id
`EXISTS`/lookups, one unfiltered budget scan), correct only
under non-bypassing roles. Test pools run as superuser (RLS
bypassed), which produced a deterministic order-dependent
cross-tenant read in W1 (bisected + root-caused). Fix
applied (same authority, second layer — the codebase's own
dominant pattern, not duplicate authority): explicit
`tenant_id` predicates in `intent.go`, `register.go`,
`budget.go` (EXISTS + measured scan), `projectstate.go`
(5 queries), `audit.go`. `orch/freeze.go` excluded by
design (scope-keyed, not tenant-keyed). Regression:
`TestProjectStateCrossTenantExplicit` (same project id,
two tenants, owner pool) — proven 5/5 red pre-fix, green
post-fix; full server/mcp/store suites green. Prod posture
unchanged and safe (FORCE RLS + NOBYPASSRLS app role);
tests no longer depend on RLS to pass.

## 14. Sprite/Machine credential custody and threat model

- Sprites: connector gateway custody EXISTS (`fly/`:
  ConnectorManager/Client, AccessPolicy, prefix scoping;
  tests incl. lifecycle/parity). Validation + builder
  workloads use it (W6). Threat: connector policy
  misconfiguration → mitigated by default-deny + review
  + probe transcripts.
- Machines (Miniapps): honest Tier-2 (W7 over the W15
  adapter API — the adapter owns all Machine HTTP).
  Threat model:
  Miniapp process CAN read its env (Fly primitive);
  mitigations are blast-radius bounds only — app-per-
  Miniapp isolation (Fly primitive, enforced in W7),
  owner-provided credentials (no Studio minting), scope
  minimization, `exposure: process` recorded on every
  approval/deploy record, rotation via explicit re-
  inject, refusal battery. Residual risk accepted by
  owner (OD-2) or Tier-2 goldens do not ship.
- Studio-side: `secrets/` + broker + 0600 + redaction
  discipline unchanged (COMMITTED, green). O2 matrix
  forbids handing Studio credentials to agent-reachable
  contexts — enforced by construction + scan (W6/W10).
- Audit chain guarantee (honest): detects post-hoc row
  tampering/deletion/reorder by any writer constrained
  by app-role grants; does NOT stop a superuser rewrite
  (stated in code + evidence, never "impossible").

## 15. Validation sandbox and isolation proof plan

Placement rule (from O2 matrix): untrusted execution
NEVER in Studio trust zone or agent shell. W6 proves
one of: (a) Sprite backend (preferred if Fly org
access allows — needs owner OD-5), or (b) docker-
sandbox sufficiency with probe evidence that the O2
gaps (credential reachability, config writability)
are closed for the sandbox specifically. Either way:
per-run compiled egress profile (proxy/sumdb/golang
storage + github/codeload allowlisted; deny default;
`GOPROXY` pinned to proxy — direct REJECTED); golden
image with preinstalled toolchain (no bootstrap fetch
inside policy); two-sprite restore discipline
(checkpoint restore kills sessions — never self-
restore); digest-in-evidence (profile + snapshot +
validator versions); execution-based malicious-`go.mod`
test asserting DNS failure to credential hosts +
successful module fetch; policy-survives-restore stays
UNPROVEN until a dedicated test passes (no assertion
without it).

## 16. Crash-resume and local-validator parity tests

- Resume (W13/V2P4-03): kill -9 Studio mid-flow; fresh
  agent session resumes from `project_state` + repo
  only (no conversational memory); advance a full
  intent→deploy chain across the restart. Builds on
  V2P1-05 SOS resume (held-out, lands in W0).
- Parity (W3): identical snapshot corpus through
  `validate-local` (advisory) and authoritative
  `validate.run`; verdicts must match exactly;
  mismatch = tooling bug (FAIL), never agent fault.
- Version-skew refusal: mismatched toolkit submission
  refused at `code.register` with typed error (W3).

## 17. One end-to-end Role 2b golden vertical slice

Shared scaffold (committed): templates/class-a,b +
mom-n-pop patterns + AP1 runtime. Slice order: W11
summarizer through the REAL loop first (code exists;
proves the loop), then W12 notifier (+ Slack typed
capability). Both mandatory (frozen §14.3 — no
descope without owner plan amendment). Each slice:
intent→plan→approve→register→validate→PR→merge→
deploy→handoff with evidence bundle + transition
counts (baseline metrics, not gates). Amendment
corpus tests stay generic-intent coverage; Mom n Pop
A–D stays the north-star proof (already committed).

## 18. Frozen-contract compatibility audit

UNCHANGED by this plan: API v3 (doc + runtime),
K1–K8 (+ pgstore, minirun), t1 catalogue (15 pkgs),
`studio-plan/v1` envelope shape, MCP contract v1
names/kinds/error set, ADR-0001..0021 (none amended),
vision §2.2/§7.2/§14.4 (no invoke/dispatch/scheduler),
D2 fence (ADR-0015), R3 authority rule, R9 WARN/FAIL,
tech-boundary substrate (Go/Neon/River-minirun).
Touches frozen surfaces WITHOUT changing them: W1
(serves frozen names), W4 (extends audit table —
additive migration, allowed), W6 (uses frozen fly/
surface), W8–W10 (operate within frozen contracts).
Zero frozen edits proposed. Any implementation-time
discovery otherwise is a STOP + owner escalation
(plan2 E3), never a quiet edit.

## 19. Explicit out-of-scope register

Role 2a; Studio-owned/selected agent loop; dispatch/
scheduling/orchestration; harness adapters (all three);
Machine Credential Gateway; sidecar proxy; Merkle/
signing/external anchor; policy file/language; new
engines/ledgers/schedulers; dashboard/UI; remote MCP;
marketplace/teams; Companion; hosted Studio;
per-Miniapp MCP; Class C/D expansion beyond committed
AP1 runtime; coarse DAGs; new MCP tools; MCP resources;
second-harness full proof (smoke only, V2P4-04).
Return criterion (uniform): a concrete approved
requirement + threat model + owner GO naming the
gate it satisfies. Revisit list lives here, not in
code TODOs.

## 20. Owner decisions (default + consequence of deferral)

- **OD-1 Land held-out work (W0 prerequisite).**
  Default: GO slice-by-slice with review (recommended).
  If deferred: entire sprint BLOCKED (nothing builds
  on untracked code).
- **OD-2 Accept Tier-2 residual risk for goldens.**
  Default: accept with `exposure: process` recorded
  (recommended — matches Fly primitives). If declined:
  W7/W10/W12 BLOCKED until gateway/sidecar scope is
  approved (not in this sprint).
- **OD-3 Tech-boundary policy vs Docker-local (§4-C1).**
  Default: vision governs; policy stays PROPOSED
  (recommended — no sprint impact). If decided
  otherwise: vision amendment required first (out of
  sprint scope).
- **OD-4 Standing owner gates (unchanged):** V2P0-13,
  V2P1-10, V2P2-08, V2P3-07/08 (credentials + reviews),
  V2P4-08, O1 live gesture. Defaults per tracker; each
  gates its phase as already recorded.
- **OD-5 Fly org + Neon branch access for live proofs
  (W6/W9/W10/W13).** Default: grant scoped bindings
  (recommended). If declined: those proofs stay UNRUN;
  sprint cannot exit (exit requires them).
- **OD-6 Post-MVP removal window + contract major.**
  Default: defer decision (recommended — not needed
  until window opens). No sprint impact.

## 21. Risks, external dependencies, assumptions

- R-A Held-out review finds deep defects → W0 absorbs
  bounded fix-forward; unbounded findings escalate.
- R-B O1 live proof harder than spike suggests →
  Phase-1-style red-team re-run inside W13; goldens
  BLOCKED until green (no downgrade, R4-normative).
- R-C Sprite backend unavailable (org/access) →
  docker-sufficiency path with O2-matrix probes
  (either outcome acceptable, evidence decides).
- R-D Second-harness smoke exposes contract drift →
  shared-contract fix + both re-run (never host
  branches; V2P4-04 rule).
- R-E Fly/Neon API drift → adapter contract tests
  catch it (existing `fly/` tests + parity tasks).
- External: Fly org access, Neon branch provisioning,
  owner credential grants, owner merge/judgment
  actions, one real hosted Actions run (standing
  UNPROVEN — CI silent since Nov 27).
- Assumptions: owner remains single approver/merger;
  OpenCode primary + Claude smoke (D1, unchanged);
  no time estimates anywhere (A1).

## 22. Sprint exit criteria

Exit iff ALL hold with on-disk evidence: tree converged
(W0, zero held-out deltas for in-scope paths); 17/17
MCP tools served + T2 green; local toolkit installs +
parity green; audit chain + tamper tests green; sandbox
placement proven + malicious-`go.mod` execution test
green; Machines adapter battery green (+ live proof or
honest UNRUN blocking exit); Tier-2 injection + refusal
battery green (OD-2 recorded); PR/promotion/deploy/
handoff path green incl.
Neon rehearsal, digest-verified image chain, and publicly-
reachable health; BOTH goldens healthy via real loop with
bundles; kill/resume + Claude smoke green; adversarial
delta green (no new successful attacks); metrics
baselined (not gated); zero-CLI tally recorded;
residual register filed; zero open STRUCTURAL/MAJOR
review items. Any FAIL/UNPROVEN/UNRUN on a mandatory
gate blocks exit — no ceremony pass.

## 23. Tracker mapping

Existing IDs reused: V2P3-01B, V2P3-02..06, V2P4-01..08
(W8–W13 map onto them; W10 folds V2P3-04 into the
deploy flow — record, don't renumber). New units take
NSP-* IDs (V2P* stable per plan2; V2P3-07/08 taken):
NSP-00 convergence (W0), NSP-01 MCP completion (W1),
NSP-02 toolkit (W2), NSP-03 validate-local (W3),
NSP-04 audit chain (W4), NSP-05 policy audit (W5),
NSP-06 sandbox (W6), NSP-07 tier-2 credentials (W7),
NSP-14 deprecation marking (W14), NSP-15 Machines
adapter (W15). Mapping lives in
`plans/vision/todo.md` ONLY when execution starts
(owner GO) — this plan creates no tracker entries.

## 24. Final recommendation

The smallest coherent scope that delivers meaningful
user value: **converge the tree, finish the delivery
path, prove both goldens through the real loop —
adding only the audit chain, the local toolkit, the
Machines adapter, and honest Tier-2 credentials, and
removing nothing.**
Everything else the attachments propose is either
already built, correctly deferred, or rightly
rejected. The sprint succeeds when an owner-operated
local Studio takes two real Miniapps from intent to
healthy deployment with evidence a skeptic can
re-run — not when the architecture diagram gains
new boxes.

## Appendix S8. Self adversarial review (prompt §8, one pass)

Attempted disproofs: (1) every mandatory unit solves
a demonstrated problem — HOLDS (each W cites a
STATE gap: unregistered tools, missing local runner,
missing chain, missing injection path, open V2P3/4);
(2) every new abstraction necessary — HOLDS (no new
abstractions; W2 bundle + W4 columns + W7 clause are
minimal state); (3) no duplicated authority — HOLDS
(all rejections of duplicates recorded; W5 guards
residual risk); (4) local model weakens no gate —
HOLDS (advisory-only + parity + skew-refusal); (5) MCP
not misrepresented — HOLDS (protocol, not boundary;
O2 cited); (6) custody accurate — HOLDS (Tier-2
honest, gateway DEFERRED, minting REJECTED); (7)
validation unforgable — HOLDS (snapshot-bound
authoritative runs; parity mismatch = tooling bug);
(8) sandbox protects Studio credentials — HOLDS
CONDITIONAL on W6 proof (placement rule + execution
test are the mechanism; no pre-claim); (9) no
reopened contracts — HOLDS (§18 audit; zero edits);
(10) deferrals genuinely non-essential — HOLDS (each
has covering capability + return criterion); (11)
removals preserve consumers — HOLDS (zero removals
of live code; only staleness + regenerable binaries);
(12) testable slice, not skeleton — HOLDS (W11/W12
are full-loop goldens with health URLs).

Findings: zero STRUCTURAL/MAJOR. MINOR: (a) W5 could
return empty (acceptable — audit IS the deliverable);
(b) W6 has two acceptable outcomes (Sprite vs docker
sufficiency — decided by evidence at execution).
NON-BLOCKING: (c) roadmap8.3_status staleness could
confuse future agents — mitigated by §4-C8 record
(do not edit historical file); (d) AGENTS.md staleness
(§4-C7) — separate task. Plan inconsistencies fixed
in-document during drafting (sliced W10 scope, NSP-*
numbering, W0 MCP2 re-verification clause). No code
touched. Review complete — no further passes.

**R1 re-verification (owner BLOCKED response, bounded):**
(1) all 16 units re-checked against the exact 13-field
schema — each carries ID/Title/Problem/Current/Change/
Excluded/Files/Deps/Acceptance/Tests/Evidence/Done/
Risks, verified field-by-field; (2) new W15 re-checked
against disproofs 2/3/9/12 — necessary (no Machine API
exists; W7/W10 cannot be built without it), not a
duplicate authority (thin typed client + fakes, no
policy/scheduling/ledger), frozen-clean (additive
`fly/` code, no contract edits), slice stays testable
(fake-driven battery + optional live proof). No new
STRUCTURAL/MAJOR items. No broader re-review performed
per the bounded-revision instruction.

**R2 re-verification (owner BLOCKED response, bounded):**
W15 now specifies reconcile-or-create (ListMachines by
deployment-id metadata, adopt-not-duplicate) with an
ambiguous-create retry test, closing the crash-consistency
gap; W10 now specifies the immutable source→image→Machine
digest chain (build from merged SHA, push, record digest,
create by digest URI, verify on Machine) plus explicit
public-networking verify-or-provision. Re-checked against
disproofs 1/2/4/12: demonstrated gaps (no list path, no
image chain, private-by-default networking), no new
authorities (adapter + operator only), gates intact
(digest/networking refusals fail closed), slice stays
testable (fake-scripted ambiguity + live proof). One
edit-transaction typo caught and fixed in-document
before filing. No new STRUCTURAL/MAJOR items.

*End of next-sprint implementation plan — PROPOSAL
AWAITING OWNER APPROVAL. NO IMPLEMENTATION AUTHORIZED.*
