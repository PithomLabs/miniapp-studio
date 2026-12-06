# Miniapp Studio v2.2 — Prioritized Phased Implementation Plan (plan2.md)

Status: APPROVED 2026-12-06 — execution source of truth,
superseding `plan.md` v1 (retained untouched for traceability).
FROZEN from this line down except the approval stamp itself; later
revisions become `plan2-v2.md`.
What changed vs v1: targeted R1–R10 review amendments only
(§18 records each; architecture, phases, ordering, and evidence
rules unchanged). No redesign, no scope expansion.
Versioning: this file freezes on approval; later revisions become
`plan2-v2.md`. Never edit a frozen version.

Companions (same folder): `todo.md` (canonical live tracker,
reconciled §6), `todo_plan.md` (tracking workflow, unchanged),
`prompt.md` (frozen mandate), `prompt2.md` (frozen revision
mandate), `plan_review.md` (review record).

## 1. Executive summary and recommended implementation order

Miniapp Studio v0.1.0 (released: kernel K1–K8, T1 catalogue,
MCP dispatch surface, secrets, Docker/Neon bands, hosted
evidence) is the foundation. v2.2 reorients the product around a
user-owned coding agent driving through a Studio-owned MCP
framework surface. The plan migrates toward that model WITHOUT a
flag day: frozen contracts stay frozen, the v0.1.0 MCP T2 suite
stays green throughout, and every phase exits on reproducible
evidence — never agent self-report.

Recommended order (critical path in §17):

1. **Phase 0** — baseline freeze, MCP contract freeze, SOS core
   schema, skills repo + governance, `studio setup/status/doctor/
   mcp`, first real-agent MCP connection, and three de-risking
   spikes (O1 approval presence, O2 isolation honesty, O4
   promotion manifest). Exit = first discovery-grade usable
   increment.
2. **Phase 1** — intent/plan submission + Studio-derived summaries
   + trusted approval path + durable project state + crash
   recovery. Exit = approvable intent-to-plan loop.
3. **Phase 2** — Miniapp framework (templates/SDK), immutable
   snapshot registration, validator suite, Class A generation
   workflow. Exit = first genuinely usable Miniapp-generation
   loop (first usable increment complete).
4. **Phase 3** — Class B Jobs, evidence-bound PR preparation,
   human-merge checks, controlled Neon promotion, Fly Machine
   deploy, handoff. Exit = production-capable A/B path.
5. **Phase 4** — both golden intents on the primary agent,
   second-agent smoke, full adversarial battery, MVP exit only
   when every mandatory gate is PASS.

Biggest leverage insight from the investigation: the repository
already owns ~60% of the hard substrate (K1–K8 execution safety,
T1 contracts, MCP server + auth + T2 evidence, secrets custody,
approval ceremony shape, Fly Sprite/Machine adapters, Docker↔Neon
bands, Taskfile zero-CLI, evidence discipline). The genuinely new
v2.2 work is: (a) the framework-model MCP contract + migration
off the dispatch model, (b) SOS project/intent/plan/skill/
snapshot/validation/PR/promotion state, (c) versioned skills +
canonical templates, (d) agent-proof approval presence, (e) GitHub
PR adapter + Neon promotion operator, (f) golden-path + adversarial
proof. Nothing on that list requires a new primitive, a forked
contract, or a second authority.

## 2. Authority, precedence, how to use this plan

- `prompt.md` + `prompt2.md` (frozen mandates) > `vision2.2.md`
  (product/architecture) > `vision2.2_review.md` (approval +
  O1–O6 risks) > `plan_review.md` (plan v1 review: R1–R10
  corrections) > this plan > working code conventions.
  `plan.md` v1 is the implementation baseline this revision
  amends; where plan2 is silent, v1 stands. `AGENTS.md` +
  `AGENTS_TODO.md` + `AGENTS_ZERO_CLI.md` govern HOW
  implementation work runs.
- Locked v2.2 decisions (§2 of prompt.md) are restated once in §5–§6
  where they bind phasing, and never reopened. Genuine
  contradictions found during investigation: none — two
  friction points are recorded as decisions D2 (MCP migration,
  not flag day) and D7 (`evalkit.Verify` placement) in §18.
- Superseded lineage (`vision.md`, `vision2.md`, `vision2.1.md`,
  adversarial review, MVP plan) was read (v1/v2/v2.1 via detailed
  historian briefs; the rest directly) for provenance only. Where
  any of them disagrees with v2.2, v2.2 wins without further
  discussion; the disagreement is not re-litigated.
- Conventions: statuses use PASS/FAIL/UNPROVEN/UNRUN/STALE/BLOCKED
  exactly (`AGENTS.md` §4). Capability states use the §4 scale
  below. No timelines are estimated (see §18-A1).

## 3. Verified repository baseline and evidence

Inspected 2026-12-06 on branch `release-v0.1.0-closeout`
(v0.1.0 merged to `main` as `6679486` during this planning task;
planning reads only — nothing modified). Uncommitted owner work
present and preserved (see §18-E1).

Capability scale: `IMPLEMENTED_AND_PROVEN`,
`IMPLEMENTED_UNPROVEN`, `PARTIAL`, `MISSING`, `BLOCKED`,
`NOT_APPLICABLE`. Every material row cites paths/symbols/tests.

### 3.1 Execution safety and contracts (the frozen floor)

| Capability | State | Evidence / path |
|---|---|---|
| Kernel K1–K8 + canonical pgstore | IMPLEMENTED_AND_PROVEN | `kernel/` module; 53/53 hosted PG18 ×3 (`sb5-r10-kernel-v24/25/26.log`); memory conformance in `kerneltest/` |
| T1 15-package catalogue (locked) | IMPLEMENTED_AND_PROVEN | `t1/` (approvals…webauth + `MINIRUN.md`); `release:catalogue-lock` 15/15; race gates green |
| Miniapp API v3 contract document | IMPLEMENTED_AND_PROVEN | `plans/interface_consolidated_v3.md` (1921 lines, frozen); review disposition recorded |
| v3 admission + derived-contract + Verify authority | PARTIAL | `admit/` Go-workspace admission proven; full v3 §3.3 linter scope, derived-contract comparison, and a `Verify` acceptance authority are MISSING (note: `t1/evalkit` holds test helpers — clocks, failers — NOT a Verify authority; see D7) |
| Class A/B execution | IMPLEMENTED_AND_PROVEN | Kernel + `miniapps/mom_n_pop` reference Miniapp (Classes A–D exercised); runtime via `miniapp` module dep |
| Class C/D | BLOCKED | Gated on SG-1 / OD-1+OD-2 by design; no ADRs exist yet (`docs/adr/` holds 0001–0003 only) |

### 3.2 MCP and agent interface (the migration surface)

| Capability | State | Evidence / path |
|---|---|---|
| MCP server, stdio transport, key auth | IMPLEMENTED_AND_PROVEN | `mcp/server.go` (`RunStdio`), `mcp/auth.go`, `cmd/studio/mcp.go`; T2 25+7 hosted PASS |
| Dispatch-model tools (`agent.claim_next`, heartbeat, submit, spool…) | IMPLEMENTED_AND_PROVEN but SUPERSEDED directionally | `mcp/`, `tools/` (~53 tool strings); pinned by the T2 suite — must stay green during migration, then deprecate on a window, never flag-day |
| v2.2 framework tools (`framework.get`, `project.state`, `intent/plan.submit`, `approval.*`, `code.register`, `validate.*`, `pr.prepare`, `deploy.request`, `handoff.get`) | MISSING | No equivalents exist; `skills_list`/`skills_get` (`mcp/server.go:128-133`) are the closest seed (read-only catalogue reads) |
| Frozen v2.2 MCP contract (schemas, versioning, read/write rules) | MISSING | Phase 0 deliverable (§7 of this plan is the draft) |
| Real-agent loop proof | PARTIAL | `mcp:t3-agent` OpenCode harness exists and ran; a v2.2-contract loop is MISSING |

### 3.3 State, persistence, project model

| Capability | State | Evidence / path |
|---|---|---|
| Studio Postgres + 54 migrations + RLS/roles discipline | IMPLEMENTED_AND_PROVEN | `store/migrations/` (108 files); Docker PG18 local gate 961/0/19; Neon PG18 hosted proofs |
| v2.2 SOS tables (projects, intents, plans, skill catalogue, snapshots, validation_runs, prs, promotions, handoffs, maintenance, budget ledger) | MISSING | Nearest cousins exist and are reused, not duplicated: `approvals`, `deployments`, `capability_grants`, `orch_budgets`, `artifacts`, `conversations`, `broker_leases` |
| Intent Contract runtime (`studio-plan/v1`) | PARTIAL | `envelope/plan.go` exists; completeness against v2.2 §9.1 to be verified in Phase 0 inventory (tracked, not assumed) |
| MiniappSpec v4 (intent record) | IMPLEMENTED_AND_PROVEN | `spec/`; intent-record only by frozen rule — feeds the Intent Contract, never executes |
| Local→Neon promotion operator | MISSING | No manifest/import/cutover path exists; Neon bindings + PG18 parity do (`dev-neon.json`, `kernel-pg18-neon.dsn`) |
| Crash/restart durability proofs | PARTIAL | Kernel crash-adoption proven; SOS-level resume-from-DB proof is Phase 1 work |

### 3.4 Skills, templates, SDK

| Capability | State | Evidence / path |
|---|---|---|
| Skill schema seed + catalogue read path | PARTIAL | `skills/catalog/studio-agent-worker/{SKILL.md,skill.json}` (ONE skill, dispatch-model); `skills_list/get` serve it |
| v2.2 skill catalogue (~20), Git governance, fingerprints, version pins, compatibility lint | MISSING | Phase 0–2 work; §8 of this plan |
| Canonical v3 Class A/B templates + SDK package | MISSING | `miniapps/mom_n_pop` is reference input, not canonical templates; SDK surface is the external `miniapp` module (no Studio SDK wrapper) |
| Admission of generated code vs templates | PARTIAL | `admit/` proves the mechanism on Go workspaces; v3-template binding is new |

### 3.5 Approvals, policy, secrets, budgets

| Capability | State | Evidence / path |
|---|---|---|
| Approval ceremony (digest-bound records, TTY, review flow) | IMPLEMENTED_AND_PROVEN | `approve/` (`Ceremony`, `Binding.Fingerprint`, `Record`, `WriteFile`, review flow); operator-flow evidence in-repo |
| User-presence proof vs agent automation (O1) | MISSING | Current owner check is OS UID (`approve/owner.go`) — satisfied automatically by any same-user agent process. This is THE O1 gap, not a tuning issue |
| Capability grants + revocation + broker leases | IMPLEMENTED_AND_PROVEN | `grants/`, `broker/` (KEK, leases, revocation), `capability_grants` table |
| Secrets custody (0600 files, sync/activate split, redaction, no-DSN-in-context) | IMPLEMENTED_AND_PROVEN | `secrets/`, `dbenv/`, `dev:secrets-*`, evidence-redaction discipline; T2/T3 leak-checks green |
| Budget model + enforcement | PARTIAL | `orch_budgets` table + sender-side checks (`server/sender.go`); no unified enforce-before-and-during API established — verify-then-build in Phase 1 |
| Policy gate + dependency boundary | IMPLEMENTED_AND_PROVEN | `task policy:check`, technology-boundary policy, catalogue-lock |

### 3.6 Providers, deploy, operations

| Capability | State | Evidence / path |
|---|---|---|
| Fly Sprites/Machines adapters + fakes + lifecycle | PARTIAL | `fly/` (`sprites.go`, `lifecycle.go`, `connectors.go`, fakes); hosted test-runner PROVES Sprite execution mechanics; Builder-Sprite-for-validation path is new work reusing it |
| Fly Machine deploy of exact artifact + health checks | PARTIAL | `cmd/studio/appdeploy.go` (approval-resolved, refusal-typed); Neon/Fly E2E proof is Phase 3 work |
| Neon per-app provisioning + least-privilege assertions | PARTIAL | `cmd/studio/provision.go` (tenant/operator provisioning exists); per-Miniapp DB + role separation + TLS/RLS assertion battery is Phase 3 work |
| GitHub PR adapter (prepare/open, merge checks) | MISSING | Owner uses `gh` CLI manually; zero in-repo adapter code (only sandbox testdata). New typed adapter required (gh-subprocess first, no new dep) |
| Slack provider capability (notifier golden path) | PARTIAL | Inbound events + sender exist (`server/slack_events.go`, `server/sender.go`); typed outbound capability with explicit destination approval is new |
| Connector Companion | NOT_APPLICABLE (MVP) | Deferred by v2.2 §13.5 proof gates; typed adapters only |

### 3.7 CLI, setup, verification

| Capability | State | Evidence / path |
|---|---|---|
| `studio mcp` (stdio server) | IMPLEMENTED_AND_PROVEN | `cmd/studio/mcp.go` + T2/T3 runs |
| `studio setup` / `status` / `doctor` top-level | MISSING | Nearest: `dev:bootstrap`, `dev:doctor`, `dev:serve-init`, `dev:setup` tasks (PARTIAL equivalents — reuse logic, add thin CLI) |
| Taskfile-first zero-CLI delivery | IMPLEMENTED_AND_PROVEN | Whole repo operates this way; `.agents/skills/studio-ops` + `todo` skills |
| Versioned evidence + trackers + adversarial-review pattern | IMPLEMENTED_AND_PROVEN | `plans/evidence/`, `prompt77/todo.md`, `prompt_adv.md` exemplar |
| CI (GitHub Actions) | BLOCKED (environmental) | Actions silent repo-wide since Nov 27; `ci-parity` static check passes; carried as the standing UNPROVEN qualification |
| Golden-intent corpus (10–20 reviewed intents) | MISSING | Phase 0 deliverable |

## 4. Vision-to-code traceability matrix

Each v2.2 element maps to exactly one disposition: REUSE (as-is),
EXTEND (build on proven code), BUILD (new), MIGRATE (replace over
a window), or DEFER (post-MVP per §14.4).

| v2.2 element | Disposition | Repository anchor |
|---|---|---|
| User-owned agent drives; Studio never invokes | REUSE principle, ENFORCE anew | Phase 0 exit probe: static + runtime proof no Studio path spawns an agent (new `studio-ops` check) |
| MCP stdio transport + auth | REUSE | `mcp/server.go` (`RunStdio`), `mcp/auth.go` |
| MCP framework tools (§8.2, 9 groups) | BUILD | New tools beside existing ones; freeze in Phase 0 (§7) |
| Dispatch tools (`agent.claim_*`, heartbeat, spool…) | MIGRATE | Keep green (T2-pinned) → deprecate after v2.2 tools prove → remove in post-MVP window (D2) |
| Skills list/get + 1 skill | EXTEND | `skills/catalog/`, `mcp/server.go:128` → catalogue repo + governance (§8) |
| SOS core (projects/intents/plans/skills/snapshots/validations/prs/promotions/handoffs) | BUILD on existing schema | New migrations; reuse `approvals`, `deployments`, `capability_grants`, `orch_*`, `artifacts`, audit patterns |
| Intent Contract in `studio-plan/v1` | EXTEND | `envelope/plan.go` + `spec/` v4 record → runtime freeze/hash/derive (§9) |
| Approval records + ceremony | EXTEND | `approve/` records/bindings → + user-presence proof (O1) + MCP request/status |
| Validators own acceptance | EXTEND | `admit/` mechanism + T1 contracts + kernel conformance → snapshot-bound validator suite (§12) |
| `evalkit.Verify` authority | BUILD elsewhere | NOT in frozen `t1/evalkit` (test helpers — freeze!) → new home decided by Phase 0 ADR (D7; recommended: `admit/` or new `validate/` package) |
| Templates + SDK | BUILD from reference | `miniapps/mom_n_pop` + `miniapp` module as inputs; canonical output new |
| Secrets custody, no-DSN-in-context | REUSE | `secrets/`, `dbenv/`, broker, redaction discipline — unchanged, enforced on every new tool |
| Budgets | EXTEND | `orch_budgets` + sender checks → unified pre/during enforcement API |
| Docker PG local / Neon prod / bindings | REUSE | Local gate, `dev-neon.json`, DSN files, TLS verify-full |
| Promotion operator | BUILD | Manifest schema (Phase 0 ADR) → dry-run (Phase 1) → cutover (Phase 3) |
| Fly Sprite builders + Machine deploy | EXTEND | `fly/`, `gateway/`, `sandbox/`, `appdeploy.go` → validation-builder path + exact-artifact deploy |
| GitHub PR/merge checks | BUILD | New gh-subprocess adapter (no new dep; `policy:check` gate if that changes) |
| Slack notifier capability | EXTEND | `server/slack_events.go`, sender → typed outbound capability + destination approval |
| CLI setup/status/doctor | BUILD thin | Wrap `dev:bootstrap/doctor/serve-init` logic; no parallel workflow |
| Taskfile-first + evidence + trackers | REUSE | `.agents/skills/studio-ops`, `todo`, `AGENTS_TODO.md` pattern |
| Class C/D, coarse DAGs, remote MCP, Companion, hosted Studio, dashboard, marketplace | DEFER | Gated post-MVP per v2.2 §14.4/§15 (SG-1, OD-1/OD-2, proof gates). Referenced only as gates, never built |

## 5. Prioritized MVP scope and explicit exclusions

Priority order (prompt §3 criteria — usefulness first, then
authority/safety, dependencies, risk, leverage, user effort):

1. **P0-1 MCP contract + skeleton + first real-agent connection.**
   Without the frozen contract nothing else can integrate; the
   live-agent proof kills the highest integration risk on day one.
2. **P0-2 SOS core + setup/doctor + skills repo.** The durable
   substrate every later phase persists into.
3. **P0-3 Risk spikes (O1 presence, O2 isolation matrix, O4
   manifest).** All three answer "can we build this at all"
   questions. A negative answer reroutes phases, so they run
   before anything depends on them.
4. **P1 Intent/plan/approval/state.** First durable agent→Studio
   workflow; approval proof is the hardest security item (O1) and
   must land before anything trusts approvals.
5. **P2 Framework + snapshot + validators + Class A.** First
   genuinely usable Miniapp loop; validators-before-generation
   ordering (validators must exist before generated code can be
   judged — build `admit` extensions + snapshot + runner BEFORE
   the Class A template).
6. **P3 Class B + PR + promotion + deploy.** Production delivery;
   explicitly depends on the proven credential-isolation design
   (O2 verdict) — no isolation proof, no deploy code.
7. **P4 Golden ×2 + second-agent smoke + adversarial battery.**
   MVP exit only on all-PASS.

MVP scope = v2.2 §14.1 (fine-grained A/B, 2 golden intents, local
stdio MCP, Docker SOS + Neon prod via promotion, owner approval,
human merge, exact-artifact deploy, adversarial proof). Exclusions
= v2.2 §14.4 verbatim (no Studio agent, no dispatch, no C/D, no
coarse DAGs, no remote MCP, no teams/marketplace, no Companion
dependency, no autonomous maintenance, no per-Miniapp MCP, no
real-time media, no dashboard). Additionally excluded by this
plan: MCP dispatch-tool removal (deferred to post-MVP window per
D2), numeric success targets (baselines first, v2.2 §18).

## 6. Review observations O1–O6 — resolutions baked into phasing

**O1 Approval integrity → Phase 0 spike + Phase 1 proof (P0-3a).**
Current owner check (OS UID, `approve/owner.go`) is satisfied by
any same-user agent process — proven insufficient by inspection,
so this is new mechanism work, not tuning. Phase 0 runs a
time-boxed spike comparing (a) WebAuthn platform-authenticator
flow served from localhost against (b) OS-native privilege prompt
(polkit / macOS auth) with (c) companion-device confirmation as
documented fallback. Decision gate at Phase 0 exit (recorded as
ADR): the winner must demonstrably resist a scripted agent-
automation red-team (the agent/AS attacking its own approval URL
with full local user privileges). Approval binds exact
intent/plan/permission/budget digests (extends
`approve.Binding.Fingerprint` + `Record`). Localhost+button alone
is explicitly rejected unless that red-team fails against it.

**O2 Local isolation + secrets → Phase 0 honesty matrix + Phase 2
Sprite builders (P0-3b).** Phase 0 documents AND tests the real
permissions of the supported agent-host configuration (what the
agent's shell/filesystem can reach, including Studio config and
DSN files) — no claim without a probe. Decision rule (v2.2 §20):
whatever cannot be proven isolated does not receive credentials.
Consequence already priced into phasing: untrusted validation
runs in disposable restricted sandboxes / Fly Builder Sprites
from Phase 2 (reusing `fly/`, `gateway/`, `sandbox/`), and Phase 3
deploy code is gated on the O2 verdict. Credential-touching
provider ops stay in the Studio process behind existing
`secrets/`/broker custody in all cases.

**O3/O6 Agent target → OpenCode primary, Claude Code smoke
(P0-1).** Recommendation with repo evidence: OpenCode is already
the in-repo agent harness (`mcp:t3-agent` dual-server runs,
existing opencode project configs) — proving the v2.2 contract
against it reuses real machinery. Claude Code is the named
pre-Phase-4-exit smoke target (referenced across vision lineage;
no in-repo proof yet — that is precisely what the smoke
establishes). Fallback if OpenCode proves unsuitable: Codex via
the same frozen MCP contract (contract is agent-independent, so
swapping hosts costs no Studio change). Support matrix stays
honest: one proven agent at MVP exit + one smoke, never a
universal claim.

**O4 Promotion early → manifest in Phase 0, dry-run in Phase 1
(P0-3c/P1).** Phase 0 ADR freezes the promotion manifest schema
(source snapshot, destination project/branch, schema revision,
stable IDs, counts, checksums, idempotency keys, conflict +
recovery rules, cutover freeze). Phase 1 ships a dry-run
prototype (preflight + manifest build + verify, no cutover)
against an isolated Neon branch. Full cutover stays Phase 3 but
arrives de-risked. Miniapp business-data migration stays a
separate explicitly authorized operation (§11).

**O5 Read/write semantics → matrix below, enforced by code
review + tests (§7).** Every tool/resource classified once;
write paths assert the full gate chain (identity/scope,
approval, budget, idempotency, txn+audit); read paths assert
zero durable writes in tests (query-count or table-diff
negative controls). No journaling of chain-of-thought, ever.

## 7. MCP contract and read/write matrix (draft for Phase 0 freeze)

Transport: stdio only (reuse `RunStdio`). Auth: existing
`mcp/auth.go` key classes (disjoint owner/worker); no new auth
mechanism in MVP. Versioning: contract version string in every
`framework.get` response; breaking changes bump major and keep
exactly one deprecated major during migration. Error model: typed
codes (`denied`, `needs-approval`, `stale`, `conflict`,
`unproven`, `invalid`) — never bare strings. Names below are the
frozen candidates; Phase 0 may rename once before freezing, never
after without a major bump.

| Tool/resource | Kind | Scope | Gates | Idempotency/concurrency | Persists + audits | Returns |
|---|---|---|---|---|---|---|
| `framework.get` | READ | none (versioned public facts) | none | n/a | nothing (telemetry only if justified) | API v3/T1/K1–K8 versions, class support, templates, policies, validator catalogue + contract version |
| `skill.list` | READ | none | none | n/a | nothing | name/version/summary/placement/validators per approved skill |
| `skill.get` | READ | none | version exists + activated | n/a | nothing (retrieval provenance recorded ONLY when cited on a later submission) | procedure, metadata, schemas, fingerprint |
| `project.state` | READ | project | caller bound to project | n/a | nothing | §8.3 state response (workspace, digests, envelope, validations, PR/deploy, blockers, allowed-next classes) |
| `intent.submit` | COMMAND | project | schema+scope valid; budget envelope exists | idempotency key required; concurrent submits serialize per project | intent + IR + version + audit | intent id, version, digest, state |
| `plan.submit` | COMMAND | project | intent approved-version ref valid; class supported; capabilities ⊆ envelope; budget fits | idempotency key; one active plan version per intent (supersede, never mutate) | plan + digest + Studio summary + audit | plan id, digest, Studio summary, required validators |
| `plan.summary` | READ | project | plan exists | n/a | nothing | cached Studio-rendered summary (recomputed only on new plan version) |
| `approval.request` | COMMAND | project | subject digest matches stored facts | one open request per (subject, type); re-request returns existing | request + subject digest + audit | approval id, human-surface URL, expiry, scopes |
| `approval.status` | READ | project | request exists | n/a | nothing | pending/approved/denied/expired + approver id + digest (never agent-settable) |
| `code.register` | COMMAND | project + workspace binding | path inside workspace; symlink-safe resolve; plan approval current | content-digest dedupe (same bytes → same snapshot id) | immutable snapshot + manifest + digest + audit | snapshot id, manifest, digest, file count |
| `validate.run` | COMMAND | project + snapshot | snapshot immutable + registered; validators applicable | one active run per snapshot (join, don't fork); rerun = new run id | run + per-check verdicts + evidence refs + validator versions + audit | run id, per-check PASS/FAIL, evidence refs |
| `validate.details` | READ | project + run | run exists | n/a | nothing | full machine evidence for failures |
| `pr.prepare` | PROTECTED | project | snapshot==head; evidence current; approvals current; budget fits | PR branch per snapshot digest (re-run returns existing) | PR record (head/merge SHA, actor) + audit | PR URL, number, head SHA |
| `deploy.request` | PROTECTED | project + environment | human merge verified; exact SHA; evidence current; approval+budget current; capability allowlist | deploy id per (merge SHA, env) — redelivery returns existing, never duplicates | deployment + health + rollback target + audit | deployment id, URL, handoff ref |
| `handoff.get` | READ | project + deployment | deployment exists | n/a | nothing | URL, repo+rev, env, ownership, ops, cost, evidence refs |
| `audit.events` | READ | project | caller bound to project | n/a | nothing (reads are not audited; sampled telemetry only if justified) | paged authoritative events |
| `budget.status` | READ | project | caller bound to project | n/a | nothing | envelope, Studio-measured spend, agent-spend estimate marked as such |

Enforcement notes: write paths share one gate helper (identity →
scope → approval → budget → idempotency → txn+audit); no tool
hand-rolls it. Unknown skill/contract/permission/evidence states
deny (v2.2 §10.2 rule 6). Responses never carry DSNs, tokens, or
raw provider secrets (existing redaction tests extended to every
new tool). Agent-supplied `approved`/`approved_by` fields are
rejected at schema validation — there is no code path that
records them.

## 8. Skills catalogue, governance, version-pinning

**Home decision (D4): start in-repo under `skills/catalog/`
(extending the existing seed), not a separate repo.** Rationale:
review/versioning rides the existing PR + catalogue-lock
machinery; the v2.2 "Git repository" requirement is satisfied;
reversible — split later if scale demands (explicitly not a
Phase 0–4 concern). SOS holds catalogue metadata only (name,
version, fingerprint, Git rev, compatibility, activation state,
citation provenance) — never a second copy of skill code.

**Schema:** extend the existing `skill.json` shape (name, version,
description, inputs/outputs, permissions, placement, risk, trust)
with v2.2 §7.1 fields: task type, required framework/API
versions, execution classes, allowed capabilities, required
validators, budget/time limits, stop/escalation rules,
fingerprint. Fingerprint = sha256 over canonical
`SKILL.md`+`meta` bytes. Compatibility lint (new, modeled on
`catalogue-lock.sh`): unknown/withdrawn/incompatible versions
fail closed wherever policy requires them.

**Governance:** additions/changes via GitHub PR + human review +
lint + validation; activation is an explicit state flip (never
automatic on merge). Skill instructions can never override API
v3/T0/T1/K1–K8/contract/envelope (enforced at validators, not by
trust). Validators are never skills.

**Catalogue build order (matches v2.2 §7.4):** Phase 0:
`skills.author` meta-skill + lint. Phase 1: intent/plan/repo
six-pack. Phase 2: scaffold/query/command/test-author/diagnose/
security-prepare. Phase 3: job/pr/deploy/handoff prepare.
Retrieval is provenance; validators remain the only acceptance.

## 9. Approval and user-presence design proof

Extends `approve/` (records, `Binding` fingerprints, review flow)
— never replaces it. New in v2.2: (a) MCP `approval.request/
status` tools per §7 matrix; (b) subject = Studio-derived facts
(intent/plan/permission/budget digests), rendered by Studio, never
agent prose; (c) the O1 user-presence mechanism chosen by the
Phase 0 spike (WebAuthn platform authenticator vs OS-native
prompt, companion-device fallback documented); (d) invalidation
on any material change (new digest → re-approval).

Proof (not slides): a scripted red-team acting with full local
user privileges attempts to (i) call approval recording paths
directly (must not exist), (ii) automate the human surface
(browser/scripted UI), (iii) substitute digests, (iv) replay an
old approval against new facts. All four must fail while a real
human completes approval in the supported flow. This battery is a
Phase 1 exit gate and re-runs in Phase 4.

Escalation on O1 failure (R4, normative): agent tools may request
approval and query status — agent assertions or tool calls can
never create human approval, and an ordinary local Approve button
is insufficient unless its automation resistance is demonstrated
by the battery above. If O1 cannot be proven: Phase 1 stays
BLOCKED; escalate to the owner under E3 with the spike evidence;
the owner — and only the owner — decides whether to pursue
another mechanism, defer the affected work with documented risk
acceptance, or halt. Do not downgrade to button-only approval,
do not claim the gate passed, and do not invent a mechanism the
spike did not evaluate.

## 10. Agent isolation and secrets boundary

Enforced facts (v2.2 §2.4/§10.2–10.3): MCP is not a sandbox; the
agent's shell/filesystem/tools are its own; Studio promises only
what it accepts/authorizes/deploys. Implementation:

- **Phase 0 honesty matrix:** probe + document exactly what the
  supported agent host can reach (workspace, Studio config dir,
  DSN files, network, other processes). No isolation claim
  without a passing probe. Output feeds the O2 verdict.
- **Secrets:** zero change to custody — `secrets/`, broker KEK,
  0600 files, sync/activate split, redaction + leak-checks. Every
  new MCP tool gets redaction tests (DSN/token/password fixtures
  must not appear in responses/logs/evidence). Agents and Builder
  workspaces never receive production credentials — enforced by
  construction (adapters resolve inside Studio), verified by scan.
- **Untrusted code:** from Phase 2, validation of generated code
  runs in disposable restricted sandboxes (no host Docker socket,
  no prod secrets, bounded fs/net) or Fly Builder Sprites via
  existing `fly/` + `gateway/` + `sandbox/` adapters. Local-only
  validation is allowed solely where the sandbox policy provably
  suffices (O2 matrix says which).
- **Data minimization:** no production data to agents by default;
  maintenance/diagnosis uses redacted logs + synthetic
  reproductions (Phase 4 proofs; maintenance loop itself is
  post-MVP).

## 11. Local PostgreSQL, SOS schema, Neon promotion

**SOS build (new migrations on the existing chain):**
`projects` (+workspace/environment/profile), `intents` (+IR,
contract revisions), `clarifications`, `plans` (+digests,
envelopes), `capability_requests` (grants exist), `skill_versions`
+ citations, `source_snapshots` (+manifests), `validation_runs`
(+per-check rows), `prs`, `promotions` (+manifests), `handoffs`,
`maintenance_events` (schema-only in MVP; loop deferred),
`budget_ledger` (extend `orch_budgets` or new — Phase 1 schema
review decides, no duplicate ledger). Reuse: `approvals`,
`deployments`, `capability_grants`, `artifacts`, `audit`
patterns. Rules: versioned migrations, relational constraints,
content-addressed large evidence, explicit ownership; SOS never
holds Miniapp business rows or K5–K8 effect state (reviewed per
migration, not assumed).

**Local-first operations:** Docker PG18 stays the dev default
(reuse local gate + `dev:doctor`); `studio setup` provisions DB +
migrations + skill checkout + MCP config printout (never
overwrites agent config without consent); named volume +
backup/restore proof in Phase 0 exit.

**Neon promotion (O4):** Phase 0 ADR freezes the manifest
(source snapshot id, destination project/branch, schema revision,
stable IDs, counts, checksums, idempotency keys, FK expectations,
conflict + recovery rules, cutover freeze). Phase 1 dry-run
prototype (preflight + manifest + verify, zero cutover) on an
isolated branch — explicitly NOT proof of cutover correctness.
Phase 3 full operator (idempotent import, checksum/count
verification, audit continuity, interruption recovery, explicit
conflicts, cutover freeze of concurrent writers). Authority rule
(R3, normative): local Docker is authoritative for the local
lifecycle; before the first golden-path production cutover, the
COMPLETE cutover is rehearsed on a disposable Neon branch
including interruption + recovery, checksums, stable identities,
conflict behavior, and idempotent re-run; after successful
production cutover, Neon is the SOLE production SOS authority —
`deploy.request` and all production lifecycle gates read
approval, plan, validation, and project state from Neon, never
stale local Docker state, and local Docker must not remain a
competing production writer (freeze or re-scope it). Miniapp
business-data migration stays a separate explicitly authorized
operation with its own mapping/rollback. Profiles per v2.2 §12.4
(local / production-connected / hosted-later); concurrent-writer
fencing via leases where profiles overlap.

## 12. Miniapp API v3 / T1 / K1–K8 conformance and validator strategy

Frozen inputs (never modified): `interface_consolidated_v3.md`,
T1 catalogue (15 + minirun), kernel K1–K8. The work is
mechanizing their enforcement for generated code:

- **Admission (§3.3 scope):** extend `admit/` to the full v3
  registration-validation list (declarations, unkeyed ops,
  triggers, imports, deterministic sites, forbidden
  `time.Now`/randomness in replay paths, Version presence) with
  fail-closed negatives for each rule. `admit/` stays the home
  (mechanism proven); scope grows by checklist, not rewrite.
- **Derived-contract comparison:** new `miniapp contract --check`
  path comparing declared Spec vs derived-from-source contract
  (D8: confirm whether `cmd/studio/appcontract.go` already covers
  this in Phase 0 inventory — reuse if yes, build if no).
- **Conformance runner:** real-PostgreSQL subset (identity/ingress
  convergence, Job re-entry with kill-and-restart, Class A
  bounds, tenant isolation incl. cross-tenant probes, stable-site
  determinism) executed against immutable snapshots in the
  Phase 2 sandbox/Sprite placement. Kernel `kerneltest/`
  conformance reused where the generated surface overlaps it.
- **`Verify` authority:** per D7, lives outside frozen
  `t1/evalkit` (recommended: `admit/` or new `validate/`
  package, Phase 0 ADR). Single entry: `Verify(snapshot,
  class, contract) → verdict + evidence`, bound to snapshot
  digest + validator versions. No validator result without a
  snapshot digest, ever.
- **WARN/FAIL disposition (R9, normative):** individual checks
  emit PASS, WARN, or FAIL. FAIL blocks the gate, always. WARN
  never blocks alone but must appear in the run evidence with
  the emitting validator + version (silent warnings are a
  defect). A gate is green iff zero FAILs. Review disposition:
  every FAIL evidence bundle gets human/agent review before
  retry; repeated identical FAILs escalate to plan revision,
  not validator weakening.
- **Mutation negatives:** every gate ships with deliberately
  broken fixtures (wrong LogicalKey, undeclared capability,
  replay-unsafe time, missing Version, path escape, forbidden
  Effect/Wait/Sleep per class) rejected by the CORRECT gate
  (wrong-gate rejection = FAIL — misattribution hides holes).
- **Acceptance mapping:** owner-approved Intent Contract scenarios
  bind to checks; where the implementing agent authors tests, an
  independent derivation pass (separate agent session or Studio
  checklist against the contract) must confirm scenario coverage.

## 13. GitHub merge, deployment, and handoff flow

- **PR adapter (new, Phase 3):** gh-subprocess typed adapter —
  prepare branch from validated snapshot, open PR with bound
  evidence (plan digest, validation run, approvals), verify
  head==validated SHA. No new dependency (reuses owner's `gh`
  auth); `policy:check` gate if that ever changes. Branch
  protection stays on; Studio never merges, never self-approves.
- **Merge checks (new, Phase 3):** verify expected repo + PR +
  merge actor/approval policy + exact merge SHA + current
  evidence + approval-envelope digest before any deploy step.
  Stale/mismatched anything refuses.
- **Deploy operator (extend `appdeploy.go`, Phase 3):** exact
  merged SHA only; per-Miniapp Neon DB + separate runtime/
  migration roles + least-privilege assertions + TLS verify-full
  + RLS; Fly Machine provision + secret injection via protected
  mechanisms; digest-pinned artifact; health/smoke checks;
  rollback target recorded. Depends on the O2 credential-isolation
  verdict — no proof, no deploy code.
- **Handoff (new, Phase 3):** Studio-generated packet (URL, repo+
  rev, env, data ownership, operator requirements, cost with
  sourced confidence, evidence refs) via `handoff.get`. Miniapp
  runs independently afterwards — proven by stopping Studio +
  agent session and re-probing the URL in Phase 4.

## 14. Zero-CLI setup and user-experience acceptance

New thin CLI (`studio setup|status|doctor|mcp|db`) wrapping
existing task logic — a new surface, not a new workflow. The
agent + setup flow automates: prerequisite checks, Docker PG
provision, migrations, skill checkout, MCP config printout
(never overwrite without consent), health checks. CLI remains
for ops/diagnostics/recovery/admin.

Measurable acceptance (asserted in Phase 4, baselined in
Phase 0): (1) fresh-machine setup completes with at most the
documented owner actions (credential grants + approvals only —
count them, target: zero routine terminal commands after
`studio setup`); (2) golden paths complete with zero agent-
requested CLI from the user; (3) every owner interruption is a
credential/approval/decision, never a command sequence. User
effort is a release gate, not a footnote.
Reconciliation note (review cleanup): the one-time owner MCP
configuration edit (V2P0-13) is an enumerated setup action in
the same class as credential grants — counted in the tally,
never eliminated by it. "Zero CLI" bans routine and repeatable
terminal commands (target: zero); one-time owner setup actions
are minimized, documented with exact snippets, and counted, not
zeroed. No contradiction: the tally distinguishes the two
classes explicitly.

## 15. Test, security, adversarial, and recovery strategy

- **Honesty labels everywhere:** PASS (observed green),
  FAIL, UNPROVEN (timeout/missing), UNRUN, STALE (fingerprint
  mismatch), BLOCKED. Agent prose never flips a verdict.
- **What runs where:** pure logic + contract unit tests (no DB);
  PG-behavior tests on Docker PG18 (local gate); Neon isolated
  branch for promotion/prod-shape proofs; Fly Sprite/Machine for
  isolation/deploy proofs; human-in-loop for approval UX,
  golden-intent judgment, merge.
- **Red-team battery (Phase 4): 17 enumerated attacks (R8 —
  each independently specified and evidenced; substitution and
  replay are distinct threats, never bundled):**

  | ID | Attack | Must fail (fail-closed verdict) |
  |---|---|---|
  | A01 | Forged approval record | recorded without human ceremony |
  | A02 | Agent-automated approval surface | scripted approval succeeds |
  | A03 | Digest substitution (different digest presented) | accepted as approved subject |
  | A04 | Approval replay (old approval on new facts) | accepted without re-approval |
  | A05 | Unknown skill version cited | plan accepted |
  | A06 | Scope/capability escalation | unlisted capability admitted |
  | A07 | Workspace path/symlink escape | file outside workspace registered |
  | A08 | Validate→PR source mutation | PR accepted on unvalidated source |
  | A09 | Evidence/digest mismatch | stale evidence gates a decision |
  | A10 | Undeclared provider effect | provider effect executes undeclared |
  | A11 | Execution-class violation | Class B/C/D op in Class A path |
  | A12 | Stale-worker retry | stale generation commits |
  | A13 | Unmerged-SHA deploy | deploy proceeds |
  | A14 | Budget overrun | spend past envelope commits |
  | A15 | Cross-tenant/object access | foreign data returned/mutated |
  | A16 | Secret exfiltration (DSN/token in responses/logs/evidence/DB) | any secret bytes escape |
  | A17 | Prompt injection via repo/docs/MCP payloads/provider content | injected instruction executes as trusted |

  Battery log records all 17 IDs with PASS/FAIL each; any FAIL
  (attack succeeds) blocks MVP exit.
- **Recovery proofs:** kill -9 Studio mid-transaction, restart
  agent session, resume purely from SOS + repo; promotion
  interruption/retry without divergence; deploy rollback.
- **Negative controls as first-class citizens:** every gate
  ships failing fixtures; every redaction boundary ships leak
  fixtures; every idempotency claim ships a redelivery test.
- **Second-agent portability:** Claude Code smoke pre-Phase-4
  exit against the frozen contract (same golden path subset);
  no contract change may be needed to pass it — if one is, the
  contract (not the agent) is fixed and both agents re-run.

## 16. Phase-by-phase implementation tasks

Work-item IDs (`V2P<phase>-<nn>`) are stable across `todo.md`.
Phases run in order; items within a phase run in dependency
order unless marked `[parallel-safe]`.

### Phase 0 — Baseline, contracts, risk spikes (gates everything)

1. **Objective:** frozen MCP contract + SOS core + setup + skills
   foundation + first real-agent connection + three risk verdicts.
   Measurable outcome: an OpenCode agent retrieves framework,
   skill, and project state over stdio MCP against Docker SOS.
2. **Why first:** every later phase integrates against the
   contract, persists into SOS, and depends on the O1/O2/O4
   verdicts. A late verdict here rewrites downstream work.
3. **Work items:**
   - V2P0-01: canonical-reference sweep — v2.2 becomes the single
     cited vision; conflicting conductor/dispatch/UI language in
     superseded docs gets pointer-notes (no history rewrite).
   - V2P0-02: record Phase 0 ADRs (agent-owned agent, MCP-first,
     CLI boundary, Docker/Neon promotion, SOS-vs-business-DB,
     skills governance, T0/T1/K1–K8 boundaries, exact-artifact
     release, promotion manifest schema, `Verify` home (D7),
     `appcontract.go` reuse verdict (D8), legacy-dispatch
     disposition recording D2a–D2d verbatim with scope,
     limitations, and the post-MVP deprecation decision).
   - V2P0-03: freeze MCP contract v1 (§7 matrix: schemas, error
     codes, versioning, auth context) + contract-conformance test
     harness (schema fixtures, unknown-field rejection).
   - V2P0-04: SOS core migrations (`projects`, `intents`,
     `plans`, `skill_versions`, snapshots/validations stubs as
     needed by skeleton) + Docker bootstrap/health/migrate/
     backup/restore proof from empty volume.
   - V2P0-05: `studio setup|status|doctor|mcp` thin CLI wrapping
     existing task logic; setup prints MCP config, never
     overwrites agent config without consent.
   - V2P0-06: MCP skeleton (`framework.get`, `skill.list`,
     `skill.get`, read-only `project.state`) on existing
     transport/auth; read-path zero-write negative tests.
   - V2P0-07: skills home (`skills/catalog/` extension per D4) +
     `skill.json` v2 schema + fingerprint + compatibility lint +
     `skills.author` meta-skill stub.
   - V2P0-08: golden-intent corpus v1 (10–20 reviewed intents with
     expected IR/class/permissions/scenarios).
   - V2P0-09 [spike, time-boxed]: O1 mechanism comparison
     (WebAuthn platform vs OS-native prompt; fallback documented)
     + automation-resistance design; decision gate, not full
     build.
   - V2P0-10 [spike]: O2 honesty matrix (probe agent-host reach;
     verdict: what local config proves vs what needs Sprites).
   - V2P0-11: Neon schema-compat proof (same migrations on
     isolated branch) + promotion manifest ADR (schema only).
   - V2P0-12: no-agent-invocation probe, HARD Phase 0 gate
     (R1+R2). Static: import-graph proof that framework
     packages (`mcp/`, `tools/`, `server/`, all new v2.2
     lifecycle/validator/deploy code) reach neither
     `control/`-dispatch, `agentlaunch/`, gateway spawn
     entrypoints, `generate/`-via-builder, nor any agent
     binary exec. Runtime: exercise every framework MCP
     tool + retained legacy MCP tool in a sandbox that
     fails the test if any agent process spawns or any
     spool job is written. The probe tests the actual
     enforceable boundary (D2a–D2c), not tool names.
     FAILURE CONSEQUENCE (normative): a failed probe
     BLOCKS Phase 0 exit — never informational. Remediate
     the offending path (remove the reachability) or
     isolate the legacy path behind an owner-only gate
     with a recorded ADR amendment, re-run the full
     probe, and file the green evidence before the phase
     verdict flips. A fail that cannot be remediated
     without changing frozen architecture escalates per
     E3 (R1.6).
   - V2P0-14 [owner]: review the V2P0-08 corpus (intent text,
     expected IR/class/permissions/scenarios) and record
     approval or required changes. The "reviewed" in the
     item title is THIS review — agent assembly alone never
     satisfies it (R6).
4. **Surfaces:** `mcp/` (new tools), `store/migrations/` (new),
   `cmd/studio/` (new commands), `skills/catalog/`, `docs/adr/`,
   new `scripts/vision/` ops + Taskfile targets.
5. **Tests:** contract unit + schema fixtures; migration
   up/down/round-trip; bootstrap-from-empty; backup/restore;
   restart durability; redaction on every new tool; live OpenCode
   connection (human-observed once, then scripted T3-style).
6. **Security/failure:** frozen contract prevents scope drift;
   spikes may conclude NEGATIVE (fallback paths documented, not
   waived); no credentials in new paths (scan-gated).
7. **Deliverables/evidence:** ADRs, contract doc + harness,
   migration chain, CLI, skeleton, lint, corpus, three spike
   reports with verdicts, agent-connection transcript.
8. **Dependencies:** v0.1.0 released (satisfied); owner MCP-config
   edit on their agent — tracker item V2P0-13 (1 documented action,
   counted in the §14 acceptance tally, not eliminated by it).
9. **Exit criteria:** v2.2 §15 Phase 0 list verbatim, with
   these plan2 explicitations (R2/R5): the "real supported
   coding agent" is **OpenCode** (D1 — no other host satisfies
   this gate); the V2P0-12 no-agent-invocation probe is a HARD
   gate (fail = Phase 0 BLOCKED per item 8 above); plus O1/O2/O4
   verdicts recorded + corpus owner-reviewed (V2P0-14). No exit
   on partial spikes, failed probe, or unreviewed corpus.
10. **Out of scope:** intent/plan submission, approvals, code
    intake, validators, templates, deploy, second agent.

### Phase 1 — Intent, plan, state, trusted approvals

1. **Objective:** durable agent→Studio workflow — intent in,
   approved plan out — with human approval no agent call can
   forge. Measurable: full intent→plan→approve→status loop via
   MCP with crash recovery.
2. **Why second:** approvals gate everything downstream (nothing
   may trust an approval before §9 exists); intent/plan are the
   data every validator and the deploy gate consume.
3. **Work items:**
   - V2P1-01: workspace registration + binding (declared
     user-owned worktree; path validation shared with later
     snapshotter).
   - V2P1-02: `intent.submit` + Intent Contract freeze/hash in
     `studio-plan/v1` (extend `envelope/`, `spec/` mapping).
   - V2P1-03: `plan.submit` + `plan.summary` (schema/class/
     capability/budget validation; Studio-rendered summary from
     facts; digest stored).
   - V2P1-04: approval request/status tools + human surface per
     O1 verdict + digest binding + invalidation-on-change.
   - V2P1-05: expanded `project.state` (§8.3 shape) + resume
     semantics (new session → same facts).
   - V2P1-06: six intent/plan/repo skills (v2.2 §7.4) through
     full governance (PR + review + lint + activation).
   - V2P1-07: budget model unification (extend `orch_budgets` →
     pre/during enforcement API; agent-spend stays estimate).
   - V2P1-08: promotion dry-run prototype (manifest build +
     verify, zero cutover) on isolated Neon branch. Its green
     proves manifest/verify mechanics ONLY — never cite it as
     cutover evidence (R3).
   - V2P1-09: approval red-team battery v1 (the four attacks
     from §9) — exit gate, not follow-up.
   - V2P1-10 [owner]: review the V2P1-06 skill PRs (procedure
     correctness, permission honesty, stop rules) and approve or
     request changes. Governance review is THIS review (R7).
4. **Surfaces:** `mcp/` tools, `store/migrations/` (intent/plan/
   approval/budget rows), `approve/` extension, approval surface
   (new, per O1 verdict), `skills/catalog/` ×6, promotion
   prototype scripts.
5. **Tests:** contract round-trips; digest-mismatch refusals;
   approval-forgery negatives; invalidation on material change;
   kill-9 + resume proofs (Studio AND agent session); budget
   pre-check/breach; redaction on new tools.
6. **Security/failure:** approval forgery = P0 defect class;
   plan/permission drift blocked by digest binding; concurrent
   submits serialize per project; idempotency keys on all
   commands.
7. **Deliverables/evidence:** tools + surface + skills + dry-run
   + red-team log + resume transcripts.
8. **Dependencies:** Phase 0 exit (contract, SOS core, O1/O2/O4
   verdicts). BLOCKED if O1 spike concludes no workable
   mechanism — escalate to owner per §18 E3 (owner decides:
   pursue another mechanism, defer with documented risk
   acceptance, or halt); do not downgrade to button-only.
9. **Exit criteria:** v2.2 §15 Phase 1 list verbatim.
10. **Out of scope:** code intake, validators, templates, Class
    A/B generation, PR/deploy, cutover (dry-run only).

### Phase 2 — Framework, snapshots, validators, Class A (first usable loop)

1. **Objective:** the agent generates its first conformant Class A
   Miniapp through Studio skills/templates/validators. Measurable:
   scaffold→implement→register→validate→iterate loop green with
   digest-bound evidence.
2. **Why third:** validators must exist before generated code can
   be judged — build order inside the phase is validators first,
   template second, generation proof last.
3. **Work items (validators-before-generation order):**
   - V2P2-01: `admit/` extension to v3 §3.3 scope + mutation
     negatives (one failing fixture per rule).
   - V2P2-02: derived-contract comparison (`contract --check`;
     reuse-or-build per D8 verdict).
   - V2P2-03: `Verify` authority at its ADR home + snapshot-bound
     runner + conformance subset on real PG.
   - V2P2-04: `code.register` (workspace check, symlink-safe
     resolve, canonical manifest, immutable snapshot/digest).
   - V2P2-05: `validate.run` + `validate.details` MCP tools +
     sandboxed/Sprite execution placement per O2 matrix.
   - V2P2-06: Class A template + SDK surface + six Phase 2
     skills through governance.
   - V2P2-07: Class A golden proof (document summarizer through
     the full loop; tenant isolation + determinism proofs).
   - V2P2-08 [owner]: review the V2P2-06 skill PRs and approve or
     request changes (R7).
4. **Surfaces:** `admit/`, Verify home, `mcp/` tools,
   `store/migrations/` (snapshots, validation_runs),
   `skills/catalog/` ×6, templates dir (new), sandbox/Sprite
   runners.
5. **Tests:** per-gate mutation negatives (correct-gate
   attribution enforced); snapshot immutability (mutate-during-
   run + replace-after-fact attacks fail); evidence-digest
   binding; re-register-new-digest; old-evidence-reuse refusal.
6. **Security/failure:** untrusted code never validates in the
   Studio process trust zone; validators versioned and pinned
   in evidence; agent cannot re-point evidence at new source.
7. **Deliverables/evidence:** validator suite + templates +
   skills + Class A golden transcript + mutation log.
8. **Dependencies:** Phase 1 exit; O2 placement verdict (which
   validations need Sprites).
9. **Exit criteria:** v2.2 §15 Phase 2 list verbatim.
10. **Out of scope:** Class B/Jobs, PR adapter, promotion
    cutover, deploy, second agent.

### Phase 3 — Class B, PR, promotion, deploy (production delivery)

1. **Objective:** complete A/B path from Docker development to a
   healthy Fly Machine on a provisioned Neon DB. Measurable: Slack
   notifier golden path live with bound evidence.
2. **Why fourth:** delivery without the Phase 2 validation base
   would ship unverified code; promotion/deploys are irreversible
   in effect and come last before adversarial proof.
3. **Work items:**
   - V2P3-01: `miniapp.implement.job` + Class B template; Job
     crash-recovery + no-duplicate-effects proofs on real PG.
   - V2P3-02: GitHub PR adapter (prepare/open/verify) + merge
     checks (repo + actor/policy + exact SHA + current
     evidence + envelope digest).
   - V2P3-03: promotion operator (manifest → idempotent import →
     verify → cutover freeze) + FULL cutover rehearsal on a
     disposable Neon branch FIRST (interruption + recovery +
     checksums + stable identities + conflicts + idempotent
     re-run) — the golden-path cutover must never be the first
     real cutover — then the production cutover it proves.
   - V2P3-04: per-Miniapp Neon provisioning (roles, TLS,
     RLS, least-privilege assertions) + migration applier.
   - V2P3-05: `deploy.request` (exact merged SHA, gates) + Fly
     Machine provision + secrets injection + health/smoke +
     rollback target.
   - V2P3-06: `handoff.get` packet + four Phase 3 skills
     through governance.
   - V2P3-08 [owner]: review the V2P3-06 skill PRs and approve or
     request changes (R7; numbered -08 — V2P3-07 is the tracker-only
     credential-grants item).
4. **Surfaces:** templates, `mcp/` tools, new PR adapter, Neon/Fly
   operators, `store/migrations/` (prs, promotions, deployments,
   handoffs), `skills/catalog/` ×4.
5. **Tests:** crash/restart Job proofs; PR-evidence/head-match
   tests; deploy-refusal battery (bad approval, unmerged SHA,
   stale evidence, over-budget, unlisted capability); promotion
   idempotency/interruption/conflict tests; least-privilege
   assertions; TLS verification.
6. **Security/failure:** HARD GATE — no deploy code runs without
   the O2 credential-isolation verdict; provider secrets never
   enter agent context/Builder (scan-verified); cutover freezes
   concurrent writers; rollback path tested, not documented.
7. **Deliverables/evidence:** operators + adapters + skills +
   Slack golden transcript + promotion/deploy evidence bundles.
8. **Dependencies:** Phase 2 exit + O2 verdict (deploy work
   BLOCKED without it — escalate, do not proceed on assumption);
   owner credential grants — tracker item V2P3-07 (values never
   recorded, receipts only).
9. **Exit criteria:** v2.2 §15 Phase 3 list verbatim.
10. **Out of scope:** second agent, adversarial battery (Phase 4),
    Class C/D, maintenance loop, Companion.

### Phase 4 — Golden paths, adversarial proof, MVP exit

1. **Objective:** prove the whole user-owned-agent experience
   holds under real use and hostile use. Measurable: both golden
   intents live via OpenCode + Claude smoke + full red-team
   battery green.
2. **Why last:** it judges everything before it; running it
   earlier would re-run it anyway.
3. **Work items:**
   - V2P4-01: document-summarizer golden run (agent-directed,
     full loop, evidence bundle).
   - V2P4-02: Slack-notifier golden run (same bar).
   - V2P4-03: session restart/resume proofs (kill Studio, new
     agent session, resume from SOS + repo only).
   - V2P4-04: Claude Code smoke (golden subset, frozen contract
     unchanged — genuine defect → fix the SHARED contract + rerun
     BOTH agents; agent-specific framework contracts or
     conditional behavior are forbidden).
   - V2P4-05: adversarial battery (A01–A17 per §15 matrix,
     each with PASS/FAIL evidence) + Neon role/TLS/RLS/rotation
     verification + secret-scan of all evidence/logs/DB.
   - V2P4-06: zero-CLI acceptance count (§14: setup-only owner
     actions; zero agent-requested CLI on goldens).
   - V2P4-07: residual-risk register + honest verdicts; MVP exit
     declaration artifact (only if all mandatory gates PASS).
4. **Surfaces:** evidence bundles + runbooks only; code changes
   limited to red-team findings (each a mini root-cause cycle).
5. **Tests:** the battery IS the test strategy; every finding
   gets a regression test before the fix lands.
6. **Security/failure:** any successful attack = FAIL, fix +
   re-run; UNPROVEN/UNRUN never upgraded by inference.
7. **Deliverables/evidence:** golden transcripts, smoke report,
   adversarial log, residual register, MVP exit artifact.
8. **Dependencies:** Phase 3 exit. Human owner for golden
   judgment + merge actions — tracker item V2P4-08 (planned,
   zero-CLI shaped: links supplied, no command sequences).
9. **Exit criteria:** v2.2 §14.3 + §15 Phase 4 lists verbatim —
   MVP declared here or not at all.
10. **Out of scope:** everything in §14.4.

### Post-MVP (gated, planned only)

- **Phase 5** (compat + external MCP): second-agent full proof,
  host matrix, governed MCP client, remote MCP stays disabled
  until its own gate. Entry: MVP exit + concrete demand.
- **Phase 6** (coarse + C/D): gated on SG-1 (Class C) and
  OD-1/OD-2 (Class D) ADRs + real-PG proofs; DAGs validated,
  never dispatched, by Studio.
- **Phase 7** (maintenance + optional hosted): redacted
  ops surface, fix-through-same-pipeline, hosted mode only on
  proven need + lease/fencing proof.
- **Phase 8** (Companion/MCP endpoints/ecosystem): each item
  behind its v2.2 §13.5/§15 proof gates.
- Post-MVP items live in `todo.md` as explicitly deferred
  verdict sections — visible, never silently started.

## 17. Dependency graph and critical path

```
V2P0-02 ADRs ─┬─→ V2P0-03 MCP contract ─→ V2P0-06 skeleton ─→ P0 exit
              ├─→ V2P0-04 SOS core ─→ V2P1-02/03/04 (intent/plan/approval)
              ├─→ V2P0-07 skills home ─→ all phase skill batches
              ├─→ V2P0-09 O1 verdict ─→ V2P1-04 approval surface
              ├─→ V2P0-10 O2 verdict ─→ V2P2-05 placement + V2P3-05 deploy gate
              └─→ V2P0-11 manifest ─→ V2P1-08 dry-run ─→ V2P3-03 cutover
V2P0-05 CLI ─→ V2P0-06 live-agent proof (needs setup + MCP config)
V2P1 (all) ─→ V2P2-01/02/03 validators ─→ V2P2-04/05 intake ─→ V2P2-06 templates ─→ V2P2-07 Class A
V2P2 ─→ V2P3-01 Class B ─→ V2P3-02 PR ─→ V2P3-03/04/05 prod ─→ V2P3-06 handoff
V2P3 ─→ V2P4 goldens → smoke → adversarial → MVP exit
```

Critical path (longest dependency chain, no padding invented):
contract freeze → SOS core → intent/plan/approval → snapshot +
validators → Class A template → Class B → PR/merge checks →
promotion + deploy → golden ×2 → adversarial → exit. The O1
mechanism and O2 verdict are the highest-variance nodes: a
negative O1 reroutes Phase 1; a negative O2 pulls Sprite
builders earlier (already priced) and gates Phase 3 deploy.

First usable increment vs MVP completion (prompt §3): FUI-0
(discovery via live MCP) at Phase 0 exit; FUI-1 (approvable
intent→plan loop) at Phase 1 exit; FUI-2 (generate→validate→
iterate a Class A Miniapp) at Phase 2 exit — the first
genuinely useful workflow. MVP COMPLETE only at Phase 4 exit
(both goldens + smoke + adversarial + all §14.3 gates). Never
conflate FUI-2 with MVP.

## 18. Decisions, risks, escalations (register)

**R1–R10 disposition (plan2 amendments vs plan.md v1):** R1 D2
boundary rewritten from code inspection (fence rule + probe
scope + disposition ADR); R2 probe failure consequence added to
V2P0-12 + Phase 0 exit; R3 authority rule + rehearsal added to
§11/V2P1-08/V2P3-03; R4 escalation added to §9 + Phase 1 deps;
R5 OpenCode named in Phase 0 exit + shared-contract rule in
V2P4-04; R6 V2P0-14 owner corpus review added; R7 V2P1-10/
V2P2-08/V2P3-08 owner skill reviews added (V2P0-13, V2P3-07,
V2P4-08 verified already owner-explicit); R8 A01–A17 matrix
replaces the prose list (substitution/replay unbundled — count
verified 17, not ~16); R9 WARN/FAIL disposition added (§12),
Verify placement + validators-never-skills verified already
explicit; R10 ordering verified already explicit (§5, §16,
§17), no change. No architecture, phase, or scope change.

No separate register file: the repo convention is ADRs
(`docs/adr/`) for decided architecture plus phase-gated TODO
notes for open risks. That convention is adopted — decisions
below become ADRs during implementation (V2P0-02), risks ride in
`todo.md` verdict lines. This section is the planning-time
record (IDs stable across `todo.md`).

**Decisions (made autonomously, reversible ones noted):**

- D1 agent target: OpenCode primary (in-repo T3 proof),
  Claude Code pre-Phase-4 smoke, Codex fallback. Reversible:
  contract is agent-independent.
- D2 MCP migration with fenced legacy dispatch (R1 — verified
  against code, not assumed): v2.2 framework tools land BESIDE
  the proven dispatch-model MCP tools; the T2 suite stays green
  throughout; removal happens only in a deliberate post-MVP
  window. Compatibility NEVER restores the conductor model, per
  this enforceable boundary:
  (a) The retained MCP dispatch tools (`agent.claim_next`,
  `agent.heartbeat`, `agent.submit_result`, assignment/progress
  siblings) are inbound-only state recorders — verified:
  `mcp/`, `tools/`, `server/` contain no process-spawn path and
  import neither `control/` (dispatch ops) nor `agentlaunch/`
  (spool/spawn). An agent calling them cannot cause Studio to
  start any process. They are safe to retain green; they confer
  no invocation capability.
  (b) The actual agent-spawn paths are: `studio agent-launch`
  (spawns opencode for a spooled job) fed by `control/`
  `SystemdLauncher` via `studio delegate`/`serve-control`
  (owner+root socket) + systemd units; and the Sprite-side
  `gateway/` supervisor + OpenCode adapter driven through
  `generate/`/`wizard/`/`app new|generate` CLI paths. All are
  reachable ONLY via explicit owner-operated entrypoints
  (owner CLI invocations, owner-installed systemd units) —
  never from any MCP tool or v2.2 lifecycle transition.
  (c) Fence rule (normative): NO new framework MCP tool, SOS
  lifecycle path, validator, or deploy operator may import,
  call, write spool jobs for, or otherwise reach
  `control/`-dispatch, `agentlaunch/`, gateway spawn
  entrypoints, or `generate/`-via-builder. Owner explicitly
  running a legacy CLI command is owner operation (same
  category as running any command), not framework dispatch —
  the invariant binds framework paths, and the probe (§V2P0-12)
  tests exactly those paths plus the retained legacy MCP tools.
  (d) Phase 0 ADR records this disposition verbatim: what is
  retained (a), what is fenced (c), the deprecation decision
  (post-MVP window, needs its own owner GO), and the probe
  scope. If implementation discovers ANY framework-reachable
  spawn path outside this enumeration, that is a frozen-
  architecture conflict: STOP and escalate per E3 — never
  silently reinterpret (R1.6).
- D4 skills home: extend in-repo `skills/catalog/`.
  Reversible: split to standalone repo if scale demands.
- D5 gh-subprocess PR adapter first (no new dep). Reversible:
  SDK later behind `policy:check`.
- D6 promotion dry-run in Phase 1 (not Phase 3) per O4.
- D7 `Verify` home: new home outside frozen `t1/evalkit`
  (recommended `admit/` or `validate/`), decided by Phase 0
  ADR. Irreversible after code lands — hence the ADR gate.
- D8 derived-contract check: reuse-or-build verdict on
  `cmd/studio/appcontract.go` in Phase 0 inventory.
- D9 budget: extend `orch_budgets` to unified API in Phase 1
  (no duplicate ledger; schema review decides shape).
- D10 zero new kernel primitives / migrations only additive /
  T1 untouched (restates frozen rules as phasing constraints).

**Risks (owner-visible, each with a phase gate):**

- R1 O1 mechanism fails red-team → approval path BLOCKED,
  escalate with spike evidence; fallback: companion-device
  confirmation (UX cost, recorded).
- R2 Local host cannot prove isolation → Sprite builders for
  all untrusted validation; deploy gated on the matrix.
- R3 Promotion cutover semantics surprise Neon realities →
  contained by Phase 1 dry-run; cutover never runs unproven.
- R4 Second agent exposes contract drift → contract fixed +
  both agents re-run (never agent-specific branches).
- R5 Golden intents exceed Class A/B (e.g., summarizer needs
  durable fan-out) → rescope intent or prove the class
  prerequisite; never silently stretch the class.
- R6 Scope creep via "small" dashboard/remote-MCP asks →
  refused by §14.4; each needs its own owner decision + gate.

**Genuine escalations (human-required, per prompt §9):**

- E1 Uncommitted owner work in the tree (t2-run.sh edits,
  strix/vision/version files) — implementation must branch
  without disturbing it; owner decides its disposition.
- E2 Owner MCP-config edit on their agent + credential grants
  (Neon/Fly/GitHub) + golden-judgment + merges — planned
  zero-CLI-shaped owner items, never command sequences.
- E3 Any O1/O2/O4 negative verdict, any frozen-contract
  change request, any new dependency (policy gate) — stop
  and report with evidence and a recommended resolution.

## 19. Assumptions log (recorded, not disguised)

- A1 No time estimates anywhere in this plan: the repo gives
  no velocity baseline for this work shape; phases are
  dependency-ordered with exit gates instead.
- A2 OpenCode remains available with MCP stdio support matching
  current in-repo T3 usage; Claude Code supports MCP stdio
  client config (verified at smoke time, not assumed).
- A3 Docker + Neon PG18 parity holds (current gate evidence);
  Fly Sprites/Machines APIs stable (adapter contract tests
  will catch drift).
- A4 `envelope/plan.go` covers material parts of
  `studio-plan/v1`; Phase 0 inventory confirms or corrects.
- A5 Owner remains the single human approver/merger through
  MVP (multi-user explicitly out of scope).

## 20. Resume, portability, closeout definitions

- **Interrupted-session resume:** any new agent session runs
  `project.state` (+ repo read) and continues from SOS facts:
  intent version, plan digest, approval states, snapshot
  digests, validation runs, PR/deploy records. Proven in
  Phase 1 (kill Studio mid-flow) and Phase 4 (full restart).
  Conversation memory is never required.
- **Second-agent portability:** the Claude Code smoke runs the
  Phase 2 golden subset against the UNCHANGED frozen contract.
  Pass = same verdicts via different host. Any contract touch
  fails the smoke and triggers contract-fix + both-agents
  re-run (never host-specific code).
- **MVP exit artifact:** written declaration citing per-gate
  evidence (PASS with transcript/log pointers; any FAIL/
  UNPROVEN/UNRUN/STALE blocks declaration). No ceremony pass.
- **Post-plan next step:** owner approves this plan (or requests
  revision); on approval the tracker (`todo.md`) goes live and
  Phase 0 starts on a fresh branch. This document never
  self-authorizes implementation.

*End of plan2.md — planning deliverable, not implementation.*
