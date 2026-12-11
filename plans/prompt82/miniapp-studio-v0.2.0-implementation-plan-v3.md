# Miniapp Studio v0.2.0 — Implementation Plan v3

**Status:** Proposed for owner review; this document is a planning artifact, not release approval.
**Date:** 2026-12-11. **Supersedes:** v2 as the current implementation-plan baseline. v1 and v2 remain immutable historical records. V2's owner-approved PG18-only decision is retained. V3 integrates the Framework Capability System, API v3 coding-agent enforcement, the v0.2.0 framework freeze, and the permanent Framework Growth Gate.
**Baseline snapshot inherited from v2:** `87aa301` (`distance/a29-miniapps-pin`, dirty — see `plans/evidence/v0-2-0-plan/phase0-baseline-v1.log`). This is a historical planning snapshot, not an assertion about the current worktree; G0 must re-verify the actual branch, HEAD, main ancestry, dirty paths, tags, modules, and linked downstream pins before implementation.
**Governing inputs:** `miniapp-studio-framework-charter-v0.2.0.md`; the locked owner decisions recorded in the current project discussion; `capability.md` as the supporting Capability System design specification; `docs/adr/0017-domain-agnostic-studio.md`; Kernel K1–K8 contract and Kernel growth discipline; the relevant existing ADRs and evidence logs. The charter currently contains PG19 requirements that conflict with the later owner decision to defer PG19; G0/G5 must prepare and obtain the required versioned charter amendment before G6 can release. This plan does not silently override the charter.
**Track:** `plans/miniapp-studio-v0.2.0/`. **Evidence:** `plans/evidence/v0-2-0-plan/` plus the new V3 evidence records described below.
This plan resolves architecture, capability boundaries, sequencing, freeze rules, and acceptance. Implementation cards (§19) implement these decisions and must not re-decide architecture. V2 and its evidence remain unchanged; changes to ratified plans, ADRs, or evidence require versioned amendments or forward-pointers, never silent edits.

## 1. Executive objective, scope, non-goals, release boundary

**Objective:** ship Miniapp Studio v0.2.0 as a Go framework (not a hosted
control plane) with exactly two numbered Miniapp application roles
(Role 2a on dedicated Fly Sprite, Role 2b on Fly Machine + Neon),
Docker PG18 local lane (PG19 deferred per owner decision), Dapr-inspired
primitives, Twelve-Factor
contracts, Fly Connectors where verified, and honest
typed/detected/bounded enforcement (EX-01..EX-13, LC-1..LC-10).

**In scope (MUST):** G0 legacy removal, source-of-truth cleanup, and base freeze; G1 public contracts, package/export boundaries, Capability contract, durability authority, and supervision; G2 config/credential/Neon closure and Capability runtime authorization; G3 policy registry, API v3 authoring/admission/derived-contract verification, Capability catalog/conformance, immutable framework contract manifest, public-surface/drift checks, and Growth Gate; G4 Fly adapters and full lifecycle (one-shot gated by proof); G5 PG18-only lane hardening, charter and documentation alignment, and freeze preparation; G6 release-candidate proof, owner-terminal hosted acceptance, freeze verification, and owner go/no-go.

**Non-goals:** hosted Builder/Agent Gateway/control plane (REMOVED);
third/framework role; Fly Managed Postgres; non-Fly PaaS/DBaaS; Dapr
runtime; new queue/workflow/scheduler/policy engine; arbitrary plugins;
business-domain logic in framework; DBOS runtime (DEFERRED, gates stay);
PG19 compatibility (DEFERRED per owner decision — no v0.2.0 lane, digest,
CI job, test-matrix row, or hosted work; deferred, not incompatible);
crypto/actor blocks (DEFERRED); downstream implementation or P4 GO.

**Boundary:** v0.2.0 = framework + toolchain + conformance + docs. Downstream Miniapps consume versioned public APIs only. The Framework Capability System is a first-class deliverable: Layer 1 framework-managed lifecycle, Layer 2 typed Capabilities, and Layer 3 the existing durable Effect authority. Unsafe optional features are disabled/deferred, never shipped unproven (one-shot kill-switch, §10). The v0.2.0 release freezes the supported observable framework contract; it does not freeze internal implementation or prohibit compatible fixes/refactors.

## 2. Baseline and evidence labels

- Repo: `/home/chaschel/Documents/go/miniapp-studio`, origin
  `github.com/PithomLabs/miniapps`→miniapp-studio, branch
  `distance/a29-miniapps-pin`, HEAD `87aa301`, main `9278e64`
  (HEAD strictly ahead), 25 dirty entries (preserved), no stash.
- Tags: root ≤v0.1.3; nested kernel/t1/runtime v0.1.4, sdk v0.1.3; no v0.2.0.
- G7 rename (2b1b3c7) in NEITHER HEAD nor main → OD-G0-4 (owner merges
  first; G0 verifies identities) or plan carries rename as premise.
- Modules: root + kernel + t1 + runtime + sdk + 5 miniapps + 2 templates
  (+ ~100 fixtures). sdk on go 1.24 vs 1.27.3 elsewhere (G0 fix).
- Downstream: checkout @41329db (P1-era, no distance/); distance/ verified
  @3368d40 (placement + stdlib-only v1 + clean cross-role imports);
  downstream PG18-only CONFIRMED — ALIGNED with v0.2.0 PG18-only scope
  (v1's framework-PG19 discrepancy retired by this amendment).
- Labels (§5.3): code-verified / unit-tested / integration-tested /
  provider-doc-verified (2026-12-10 lookups) / reference-provided /
  inferred / not-verified. `live-tested` never claimed by this plan.
- Provider gaps: GAP-1 Connector Machine support (assume negative),
  GAP-2/3 revocation/expiry/audit/in-flight (broker owns), GAP-4 Machine
  egress (verify or fail closed). PG19 GA 2026-11-19 CONFIRMED as provider
  fact (A5; postgres:19-alpine active) — v0.2.0 makes NO PG19 compatibility
  commitment (deferred, not incompatible).
- V3 planning provenance: plan V2 and `capability.md` were read as source artifacts. Historical status labels and code/evidence claims must be revalidated against the actual implementation branch before being promoted to PASS. V3 does not assert that the new API v3, Capability, manifest, or growth gates are already implemented.

## 3. Inventory and legacy disposition

Full table: `b1-disposition-v1.log`. Summary: RETAIN 21 items (kernel,
t1, sdk, runtime, admit, agentenv, grants/broker/secrets/connector,
dbenv, fly/, policy/, t1/config, deploy/bundle, testlifecycle/testdb,
spec, capability/flowtranslate/wireschema, templates, skills/catalog,
miniapps/, migratedb-leaning, od5prove, dryrun); REMOVE 40+ pkgs + 3
binaries + 5 Taskfiles (server, store+130 migrations, gateway agent
paths, mcp/tools, gen*, intake, wizard, orch, control, approve, ...);
REPLACE 6 (supervisor, outbox-family decision, receipts/attest schema,
6 doc rewrites); OWNER-DECISION 5 (OD-G0-1..5). Prove-use-first honored:
supervisor + credential/Effect/observation primitives retained on
demonstrated 2a/2b/tooling need, never on origin.

**Capability preservation is responsibility-based, not directory-based.** `capability/` is explicitly retained for audit until its contracts, importers, callers, tests, dependencies, and canonical survivors are inventoried. Preserve or relocate reusable Layer 2 contracts before any deletion. A package removal is not accepted unless each retained responsibility maps to a canonical public API/implementation, card, policy binding, and tests. The supporting `capability.md` design specification is carried forward into §25; its old statement that V2 is the governing plan must be amended to point to V3.

## 4. Repository boundary and alignment

- Studio owns framework + public contracts; miniapps owns deployable apps
  + business logic. Neither imports the other's private packages
  (admit rule both directions; downstream rule pre-exists).
- `.miniapps-pin` (69ea3160) + resolve.sh (never networks, honest skip) +
  dev:miniapps:sync (only network step) are conformance-fixture-shaped:
  RETAIN as fixtures. G0 verifies docs/miniapps-pin.md procedure. No PG19
  fixture work in v0.2.0 (deferred with the lane; separate future decision).
- Studio must not pull business logic in (ADR-0017 A–E filter on every new abstraction). The Framework Growth Gate in §26 extends—not replaces—ADR-0017 and the existing Kernel growth discipline. Every proposed public framework expansion must satisfy the eight growth criteria in §26; a single-Miniapp business requirement stays app-local.
- Missing Capability → the coding agent records a missing-framework-facility finding and proposes the smallest public Capability/contract through the Growth Gate. It must not invent a private fork, undeclared provider call, raw HTTP/SQL escape hatch, or validator bypass.
- Alignment tasks (G5, separate downstream change): Role-1 migration
  proposal (§21), v0.2.0 consumption guide (incl. PG19-deferred notice:
  consumers decide independently; no Studio compatibility commitment).

## 5. Two-role architecture

- Role 2a: bounded conversational runtime (charter §3.1 turn loop +
  MUST-NOT list). Per-turn stateless re business truth. Model ONLY via
  narrow Connector; declared tools; scoped run budgets; proposals, never
  permissions. Deployed: dedicated persistent Sprite (§10).
- Role 2b: deterministic authority + durable Core (charter §3.2 records
  + execution-time validation list). Correct when 2a is wrong/dup/delayed/
  restarted/compromised/unavailable. Takeover/hand-back = generation-
  fenced state transitions. Hard budgets pause (never notify-later).
  Untrusted content changes nothing structural. Deployed: Machine (§10).
- UI/Edge: presentation/ingress only; Core APIs; no direct DB, no effect
  auth, no business credentials. Demo co-location = explicit concession.
- Shared contracts: versioned, authority-free (v1 purity pattern:
  stdlib-only, execution-free — framework contracts follow it).
- Framework is NOT a role: contracts + typed APIs + static/admission + conformance + runtime libraries (B3 mapping: 9 concerns → mechanisms).
- Framework Capability System has exactly three cooperating layers (see §25): **Layer 1** framework-managed lifecycle composition; **Layer 2** explicitly invoked typed Capabilities; **Layer 3** the existing durable Effect protocol for consequential/async/uncertain operations. These are conceptual layers, not numbered application roles or separate execution authorities.
- A Capability declaration is discoverability/intent, not authorization. Grants and authenticated identity authorize; Role 2b enforces consequential use. A Capability is not a raw provider client, permission string, package import, or Effect. A durable Capability uses the existing Effect authority, not a new dispatch system.
- Coding agents ≠ Role 2a (explicit; EX-13 + admission rule naming). External coding agents author code in their own environments; they are not deployed Miniapp application roles.

## 6. Package/dependency map and forbidden imports

Full map: `b2-packagemap-v1.log` (11 slots → actual paths). Direction:
sdk→{kernel-public} only; kernel→{stdlib,pgx} only (kernel:check); runtime
→{kernel,t1}; t1 cross-imports = G1 allowlist (default forbid); fly/→{refs,
connector} (never values); deploy/←{cmd/studio,op-tooling} only; test-only
trees (testdb, testlifecycle, kerneltest) ←{*_test.go, approved dev tools}.
Forbidden (admit-enforced): app→internal/*; 2a→{pgstore,dbenv,broker-values,
secret values}; app/runtime→{deploy/,broker/exchange}; anything→removed
pkgs; non-stdlib→sdk (sdk:offline kept). G1 freezes export lists + G0
enumerates every internal/ tree (root + nested modules).

API v3 is the universal Miniapp authoring boundary for business operations. Coding agents must use the typed `sdk` authoring surface and declared `Spec`/operation forms; direct infrastructure plumbing is not a substitute for Query, Command, Job, Batch, or Flow. Preserve the distinct meanings of (a) `sdk.CapabilityRef`/API v3 declared uses, (b) the `spec/primitives.go` primitive-kind registry, and (c) the Framework Capability System catalog. Do not merge them into one ambiguous registry or duplicate source of truth. Static analysis, source-derived contract comparison, immutable-snapshot verification, runtime authorization, and conformance jointly enforce adherence (§27).

## 7. Dapr applicability matrix

Full matrix: `b4-dapr-v1.log`. ADOPT: configuration (t1/config),
health/readiness (t1/lifecycle + first-boot verify). ADAPT: service
invocation (typed Capability over httpbound+identity), pub/sub (River),
workflow (Effect/DBOS-per-class), state (typed pgx, 2b-only), bindings
(connector+fly+providerkit), secrets (refs+broker), resiliency
(t1/resilience + kernel/retry), observability (observe+evidence, never
a ledger), identity (K1–K3 + t1/identity + webauth), jobs (River-native
only), locks (K5–K8 claims/fencing). Typed service invocation and provider bindings are Layer 2 Capabilities; common bootstrap/health/config/worker lifecycle are Layer 1; durable asynchronous/consequential invocation remains Layer 3 Effect. REJECT: actors, sidecar/mesh, framework conversation API (2a owns model invocation), remote config store. DEFER: crypto block. Component contract per adopted row in G1; no plugin loading/marketplace/untrusted executables. The eight-area Capability catalog in §25 is the primary inventory; this Dapr matrix remains a secondary cross-reference.

## 8. Twelve-factor matrix

Full matrix: `c1-twelvefactor-v1.log`. Every factor maps to API/guidance/
scaffold/static/admission/runtime/tests with typed/detected/bounded
classes. No non-applicability claimed. Strongest bases: II (pins+policy:
check+admit+offline proof), VIII (K5–K8+resilience+race), XI (OTel
present in t1/observe — scope pinned in G1). Largest builds: VI restart
conformance (G4/G5), VII bind/readiness per target (G4), X parity
mechanics (G5/G6), V provenance record (G3).

## 9. Factor III contract

Full closure: `c1-twelvefactor-v1.log` items 1–14. Owner: t1/config.
Shape: `PREFIX_NAME` UPPER_SNAKE (+ `__` nesting); process-env ONLY
(LoadEnv; launcher projects tooling-read .env; app merges nothing);
Secret fields never default; .env-in-app = admit failure (current
sdk/runtime/t1/kernel verified clean); typed validation (string/int/
bool/duration/url/port/enum + bounds + unknown-key rejection +
cross-field hooks); joined fail-fast errors gate readiness; Snapshot
holds values + OPAQUE REFS (resolution only at use boundary);
provenance record {schema version, env/profile, source, non-secret
digest}; reload default NONE (explicit allowlist only); rotation via
broker + dbenv re-resolve (pools drain+refresh; fencing keys unrotated);
one Spec all envs (2a Specs must not declare DB/authority — admit rule);
semver compat + paired rollback; 8-case negative family + rotation race.

## 10. Fly contracts

Full: `c2-targets-v1.log`. Manifest extension (strict): application role{2a,2b,ui-edge} × workload × target{sprite-persistent,machine}; one-shot task, if admitted, is a bounded execution mode/target profile and NOT a third/fourth numbered application role. No Sprite ephemeral/one-shot mode is enabled without the security proof below. demo-colocate = explicit non-prod concession.
EX-08 static matrix + deploy exact-API binding + first-boot self-verify
(digest+target+app+role+version+grants vs actual; per-component refuse
semantics). 2b Machine: [processes] web+worker, SIGINT+sized kill_timeout
(A5), stop-claim→drain→pool-close, autostop discipline. 2a Sprite:
one-per-app/trust-boundary default; per-turn stateless; cache rules;
tenant isolation model + adversarial tests (share ONLY with proof);
warm/cold per A5; controlled replacement. One-shot: fresh-per-task,
Effect-routed, taint-on-unknown-cleanup, cross-tenant reuse prohibited —
KILL-SWITCH: ship in v0.2.0 ONLY if Fly proves least-privilege mgmt +
real egress + verified cleanup + reliable identity without broad org
tokens in app code; else DEFER/DISABLE (decision forced in G4).

## 11. Neon contract and Managed exclusion

Full: `c3-neon-v1.log`. Neon = ONLY deployed PG. Fly Managed Postgres:
prohibited by name (admit rule + docs + no adapter/branch/fallback;
re-evaluation needs versioned policy amendment + owner approval).
Identity/provenance via NEON_* metadata (shape retained); per-app
least-privilege 2b roles + forced RLS (TB8 no-superuser rule kept as
CI); verify-full ONLY (const + DSN normalization + pinned TLSConfigFor);
pools ONLY via dbenv.Pool with per-env limits; R-TB7-1 carried (boot
MUST CheckEndpoint before Store open — upgraded to enforced in G2/G3);
expand/contract migrations; branch≠promotion; Neon creds = category 2
(2b only); mgmt keys never in interface paths; G6 backup/recovery/
decommission runbook. Doc rewrites (G0): TB-policy v2, prereq v3,
dev-contract, README.

## 12. Connectors, Connections, grants/broker/secrets

Full: `c4-credentials-v1.log`. 7-row principal×credential×target matrix
(1 local test roles; 2 Neon 2b role; 3 2a model Connector; 4 2b business
Connections; 5 Connector mgmt creds — trusted deployer ONLY; 6 Fly infra
creds — deployer-only; 7 2a callback capabilities). Connectors = preferred
Fly-native mediation WHERE verified (Sprite: verified A5; Machine: GAP-1
assume-negative → 2b path = grants/broker/secrets). GAP-2/3 (revocation/
expiry/audit/in-flight undocumented) → broker-owned guarantees + honest
residual + negative tests. Forced G2 gaps: G2-1 Mint caller (current
callers REMOVED — design the 2b effect-boundary mint); G2-2 runtime
grant→Connector check; G2-3 ConnectorClient custody + token minimization;
G2-4 residuals; G2-5 SpriteGrant/MachineGrant type split.
Deployment-executor answer: deploy/bundle + cmd/studio ops verbs run in
OPERATOR env under operator-held tokens (G4 pins per-operation principal).
Hosting rule (no Studio database in v0.2.0): broker/grants/lease tables live
in the MINIAPP's own database (app-owned Neon, Role 2b-operated); the
framework provides table shapes + store logic over an injected pool,
never a hosted credential service. (Fix from E3 adversarial review.)

Capability declaration and grant are separate objects. Admission checks the declaration, supported version, role/target, and required policy bindings; it does not mint permission. At invocation, the trusted authority resolves principal and app/tenant scope, then checks the actual grant, resource scope, expiry/revocation, budget, and business authorization. A capability without a current valid grant is denied. Do not add a parallel grant registry or authorization engine.

## 13. Effects, River/DBOS, identity, dispatch, reconciliation, fencing

Full: `d1-durability-v1.log`. Proven: v3 classes (A=execa engine tx;
B=execb+fx+River; C/D=PG-native), LogicalKey-required, Outcome
{Unspecified,Applied,NotApplied,Unknown} (handlers never see Unknown),
fx reconcile-or-hold, TB-D1 composition in code, minirun/K5–K8 core.
Forced G1: G1-1 dispatch-certainty machine MISSING — design
NotDispatched/Dispatched/Unknown + owners + evidence + next actions
(no blind redispatch); G1-2 two River seams (t1/river vs execa/execb
direct imports) — rule one seam or document split; G1-3 DBOS DEFER
(zero runtime imports today; gates stay); G1-4 call-site identity rules
+ enforcement; G1-5 fencing primitives vs downstream generation logic
split + conformance. Non-negotiables: at-most-one authoritative effect;
stable identity = business key + stable call-site; 2b decides callbacks;
hard budgets pause (broker + effect-time check wired in G1/G2).

Layer 2 Capabilities with durable, external, asynchronous, or uncertain consequences must invoke Layer 3 through the existing Effect protocol. Pure calculations and safe synchronous operations must not be forced through Effect without a durability need. Capability descriptors state effect classification and outcome semantics; Effect remains the sole durable dispatch/reconciliation/fencing authority.

## 14. LC-1..LC-10 lifecycle coverage

Full: `d2-lifecycle-v1.log`. Every stage → enforcement point(s) + executable negative test(s): LC-1 external coding-agent authoring, versioned Skills/templates/scaffolds, API v3 SDK and local checks; LC-2 pins/policy:check/secret-scan/provenance; LC-3 API v3 static/derived/immutable-snapshot admission + EX/Capability bindings; LC-4 deploy/bundle + exact-API + first-boot verify; LC-5 authz/fencing/grants/egress/budgets/health and Capability execution; LC-6 sequencing + compat matrix + rollback; LC-7 replicas/autostop/warm-cold/one-shot; LC-8 SIGTERM→drain→pool→reap; LC-9 revoke→dispose→destroy→retire→sweep→retain-audit; LC-10 schema-side receipts + records and Capability audit outcomes. Rolling updates: readiness-before-traffic,
stop-intake, bounded in-flight completion-or-fence, compat window,
Sprite replacement + old-callback fencing, mid-flight grant rotation,
paired rollback (no auto-compensation of business effects).

## 15. EX-01..EX-13 enforcement matrix

Full: `d3-policy-v1.log` (DEFINE, with provenance: EX-01..07 roadmap3
§5; EX-08..12 prompt_v2; EX-13 prompt4). Registry = one versioned
machine-readable source sited in G3 (policy/ or admit/ by convention),
consumed by admit + Skill generation + docs; no engine/service. Each
entry: ID/version, invariant, LC stages, roles/targets, severity,
guarantee class, enforcement binding, negative test, Skill/docs ref,
remediation, exception owner, rollout metadata. CI meta-tests: no
binding/proof/drift/divergence survives. LC×EX + factor×EX matrices
are G3 deliverables. Capability catalog entries map to EX policies and LC stages; catalog metadata must reference the same canonical rule IDs/digests rather than copy policy semantics into a competing registry. A Capability with no real policy enforcement binding or executable negative proof cannot be marked supported.

## 16. Rollouts, scale, drain, rollback, teardown, decommission

Design in G4/G6 (points in §14; procedures here): rollout = readiness
gate + stop-intake + compat window + traffic shift + old drain + verify
+ (rollback armed throughout). Scale = replica/autostop rules per
process group + worker claim-balance (no Thundering—bounded concurrency
+ lease fencing). Suspend/resume = autostop + warm/cold fence discipline
(§10). Drain/shutdown = LC-8 order with per-component maxima + orphan
sweep + evidence. Rollback = prior compatible {artifact, config, policy,
migration-state} + in-flight fence + operator runbook (business effects
stand; forward recovery only). Teardown = LC-9 runbook with destruction
PROOF (re-list absent) + zombie sweep + partial-failure reconcile +
audit retention (records, never secrets/customer data).

## 17. PG18 compatibility and container lifecycle

Full: `e1-pglanes-v1.log` (v1 design record; PG19 portions AMENDED OUT by
prompt5 §2 — see amendment log, not a rewrite of history). PG18 lane
working (digest-pinned, 5-label contract, P7 gate, pins) and REQUIRED:
every applicable DB suite green on PG18. PG19: DEFERRED — no v0.2.0
lane, digest, `-pg19` identity, CI job, or matrix row; no second major
anywhere in gates or acceptance. Kernel T2 stays Neon-PG18 (TB8; no
Neon-PG19 leg in v0.2.0). Hermetic discipline unchanged (bare go test
proves no DB green). Downstream: aligned PG18-only (no discrepancy left
to manage in v0.2.0). B1 lane fallout: sandbox/hostexec lanes die with
packages; migratedb lane follows G0 dedup; miniapp1 blind pre-remove
fixed by removal/rewrite. Consumers may validate PG19 independently;
Studio v0.2.0 commits to nothing there.

## 18. CI/static/admission/conformance/provenance strategy

- Static (LC-1/3, always in CI): gofmt/vet/build (`dev:check`), admit/ (all rules incl. EX/role/target/.env/Managed-Postgres and API v3 rules), `policy:check`, `kernel:check`, `sdk:offline`, catalogue-lock, capability descriptor/catalog checks, public API/export-surface snapshots, framework manifest integrity, generated-doc/Skill drift, CI parity, countcheck pins, skip-allowlist both directions, and secret scan.
- API v3 authoring/admission: verify the exact SDK import identity; parse registrations; reject malformed/unparseable registrations; enforce the v3 static rules; derive the app contract from source; compare it to `miniapp.json`; verify against the immutable source snapshot and policy/capability digests; and run runtime checks for policy binding, grants, dynamic refs, transaction profile, target, and effect semantics. Static and runtime responsibilities must be separately documented; no static check may be described as proving arbitrary Go safe.
- Kernel closure: test the K1–K8 inventory and the existing Kernel public-surface fixture, plus add a complete primitive/export inventory check. `kernel:check` alone is not the framework freeze gate; it currently addresses a narrower dependency boundary. No K9, second persistence adapter, provider-specific Kernel behavior, or Kernel API expansion by implication.
- Conformance (LC-3/5): kerneltest, independence battery, v3 contract tests, Capability positive/negative tests, restart drills (VI), fencing/lease batteries, residue tests, egress tests per target, rotation-race, upgrade-compat matrix, and app fixtures that exercise each supported Capability class.
- Framework freeze: `task framework:check` is the composed CI/release command. It runs the above repo-owned gates, manifest consistency, module/export snapshots, role/package/dependency checks, Kernel closure, API v3 admission/derived-contract tests, Capability conformance, policy/Skill/template drift, PG18 lane checks where locally applicable, and evidence/provenance verification. It must fail closed on missing bindings, missing tests, stale digests, unknown capabilities, unparseable registrations, or an omitted required task. It is a composition of existing checks—not a new policy engine.
- Canonical contract manifest: produce one versioned `framework-contract/v0.2.0.json` release manifest, containing release source commit, module/API versions, Kernel K1–K8 contract identity, API v3 identity, T1 catalogue identity, classes, roles/targets, capability catalog references/digests, EX policy registry identity, Skills/templates digests, validators, config schema identity, PG18-only local DB commitment, Neon/Fly target assumptions, compatibility constraints, and deferred items. The manifest is immutable for the release. Generate discovery responses and docs from this source where a retained interface needs them; do not create a second manually maintained registry. G0 must determine whether the existing `FrameworkGetResponse` shape survives agent-product/MCP removal; preserve/reuse it only if it is part of the retained public framework contract, otherwise derive the same information from retained canonical sources.
- Provenance (LC-2/4/10): build record {source, toolchain, deps} + artifact digest + admission record {framework contract, policy-registry version+digest, capability catalog identity, findings} + deploy record {artifact, config version+digest, target, grants} + audit records. Tightening semantics: warn / block-new / rebuild-required / bounded-grandfather(with expiry) / revoke-stop (critical) — no silent grandfathering.
- G3 wires canonical registry/catalog references → admission → Skills/docs and conformance with drift CI; G6 runs `task framework:check`, full local PG18 lane, and owner-terminal hosted legs.

## 19. Gates, work-unit cards, dependency graph

Gates are sequential (prompt4 §15.1); within a gate, parallelize only
independent contracts. Card fields: ID / outcome / scope+packages /
deps / decisions closed / acceptance / tests / evidence / rollback /
live-creds? MUST/SHOULD/DEFERRED per card.

**G0 — baseline, scope, legacy disposition (MUST).** Exit: tree frozen,
all REMOVE/REPLACE executed + import-clean, audits closed, doc drafts
ready, no live-resource touch.
- V0-G0-01 base freeze: resolve OD-G0-4 (G7 merge+verify) + sdk go-1.24
  skew + version-const audit. Evidence: base record + green static gates.
- V0-G0-02 leaf removals: hostexec, sandbox, spike, r0, api-docs archive.
  Tests: full build + import scan clean. Rollback: revert.
- V0-G0-03 agent-product removal: gateway agent paths, mcp, tools,
  generate/*, intake, wizard, w1pilot, agentlaunch, control, orch,
  models, invite, automation, Taskfile.mcp/w0/w1/w2/vision-spikes.
  Deps: G0-02. Tests: build + admit corpus + task --list audit.
- V0-G0-04 control-plane removal: server/, store/+130 migrations,
  approve/, attest-op side, cmd/studio verb cut (enumerated), Taskfile
  verb cuts (cred/ops/op/live/dev audit). Deps: G0-03. Tests: build +
  zero-reference grep + migration-count audit. No DB drops.
- V0-G0-05 coupling audits: grants/orch, webauth/server, t1/approvals,
  tools/connectors.go, deploy/{broker,consume,double}, migratedb-vs-
  runtime/migrate, testrunner, internal/ enumeration. Closes OD-G0-1/2/3.
- V0-G0-06 doc drafts: TB-policy v2, prereq v3, dev-contract rewrite,
  README posture, OD-G0-5 citation hygiene. Owner approves v2 in G5/G6.
- V0-G0-07 pin procedure verify (docs/miniapps-pin.md) + G7-identity proof. Pins stay deliberate + verified.
- V0-G0-08 instruction and authority reconciliation: make root `AGENTS.md` the canonical agent entrypoint; reconcile `AGENTS_GUIDELINES.md`, protocol, role-boundary docs, Skill catalog, Taskfiles, and README so no legacy hosted control-plane/Builder/Sprite-workspace, role, PG19, or API-version contradiction remains. Add a CI/doc-drift check for the canonical instruction sources.
- V0-G0-09 charter/policy alignment: preserve v1/v2 charter history, prepare a versioned amendment aligning PG18-only/PG19-deferred scope and the v0.2.0 Capability/freeze references, and obtain required owner approval before G6. Do not edit the charter silently.
- V0-G0-10 Capability preservation audit: inventory `capability/`, its transitive dependencies, public contracts, `sdk.CapabilityRef` consumers, `spec/primitives.go` registry users, callers, tests, Skills, manifest/spec fields, and policy bindings. Record responsibility-level RETAIN/REPLACE/EXTRACT/REMOVE/DEFER dispositions; no destructive removal before canonical survivor and tests are proven.

**G1 — core public contracts (MUST).** Exit: contracts frozen, seams
ruled, supervision replaced, no overlap.
- V0-G1-01 dispatch-certainty machine (G1-1): states/owners/evidence/
  actions + reconcile paths + tests. Live-creds: no.
- V0-G1-02 River seam ruling + implementation (G1-2). Evidence: single-
  seam proof (import graph) or documented split + tests.
- V0-G1-03 call-site identity rules + enforcement (G1-4).
- V0-G1-04 fencing primitives + hard-budget wiring (G1-5).
- V0-G1-05 package freeze: export lists, internal/ map, admit rules live,
  double-import scan green (B2 map as spec).
- V0-G1-06 supervisor REPLACE + EX-04 battery.
- V0-G1-07 outbox-family forced decision (extract primitive or REMOVE).
- V0-G1-08 DBOS DEFER ratification + gate-retention proof (G1-3).
- V0-G1-09 Dapr component contracts per ADAPT row.
- V0-G1-10 API versioning scheme (sdk/runtime/t1 consts + compat tests).
- V0-G1-11 Capability layering and public contract: ratify the Layer 1/2/3 distinction, public API ownership, descriptor fields, and role/target/effect classifications; freeze the package/export surface and capability contract version. Do not add a parallel registry or conflate Capability, grant, Effect, provider adapter, or primitive kind.

**G2 — config, factors, credentials, Neon (MUST).** Exit: Factor III
closed, Mint path designed, Neon enforced, Managed excluded.
- V0-G2-01 Factor III implementation (14 items, §9).
- V0-G2-02 Mint-caller design + 2b-boundary wiring (G2-1).
- V0-G2-03 grant→Connector runtime checks + Grant type split (G2-2/5).
- V0-G2-04 ConnectorClient custody + token minimization (G2-3).
- V0-G2-05 GAP-2/3 residuals + broker guarantees + tests (G2-4).
- V0-G2-06 Neon enforcement (R-TB7-1 upgrade, roles/RLS, pools) +
  Managed exclusion (admit + docs).
- V0-G2-07 factor-gap closure (I–XII per §8).
- V0-G2-08 Capability authorization boundary: make declaration distinct from grant; bind trusted workload identity, app/tenant scope, resource scope, expiry/revocation, budgets, and business authorization at invocation; add wrong-role, wrong-target, missing/expired/revoked-grant, cross-tenant, and forged-identity denials.
- V0-G2-09 Capability execution adapters and lifecycle composition: implement only the concrete v0.2.0 typed operations supported by evidence; connect consequential operations to the existing Effect protocol; prove deadlines, cancellation, output validation, observability, cleanup and restart behavior. Pure/safe operations remain synchronous where justified; no arbitrary plugin loading or raw provider clients in SDK.

**G3 — enforcement + conformance (MUST).** Exit: registry live, all EX
bound + tested, Skills generated, provenance shaped.
- V0-G3-01 registry site+schema + EX-01..EX-13 records + admit consumption.
- V0-G3-02 Skill generation + drift CI.
- V0-G3-03 manifest role/target extension + EX-08 matrix.
- V0-G3-04 CI meta-tests + divergence fixture.
- V0-G3-05 provenance + tightening semantics.
- V0-G3-06 conformance suites (restart/fencing/residue/egress/rotation/upgrade batteries).
- V0-G3-07 API v3 agent-authoring enforcement: SDK discovery/scaffold contract, import-aware registration extraction, static rule coverage, derived contract vs `miniapp.json`, immutable-snapshot verification, runtime-policy split, clear diagnostics, and fail-closed malformed/dynamic-reference behavior.
- V0-G3-08 Capability catalog/conformance: create the eight-area inventory and Layer 1/2/3 capability descriptors from canonical surviving contracts; validate supported IDs/versions, role/target, required EX bindings, effects, lifecycle, owner and tests; ensure unknown/unsupported IDs fail closed. Do not duplicate policy semantics or add runtime plugin discovery.
- V0-G3-09 Framework contract manifest and public-surface freeze: generate `framework-contract/v0.2.0.json`; add module/export/API snapshots; add `task framework:check`; prove drift and missing-check failures.
- V0-G3-10 Growth Gate and drift meta-tests: add the eight-criterion proposal template/checklist, required ADR/plan/owner-approval path, package/capability evidence references, and negative tests for policy/Skill/template/catalog divergence. This is governance plus deterministic checks, not a new policy service or an automated semantic approval engine.

**G4 — Fly runtime + lifecycle (MUST except one-shot kill-switch).**
Exit: 2b + 2a contracts proven; deploy bound; lifecycle tested.
- V0-G4-01 2b Machine contract. V0-G4-02 2a Sprite contract.
- V0-G4-03 one-shot contract OR documented DEFER (kill-switch).
- V0-G4-04 deploy binding audit + first-boot verify.
- V0-G4-05 rolling update + rollback + tests.
- V0-G4-06 drain/shutdown + teardown/decommission + tests.
- V0-G4-07 GAP-4 Machine egress resolution.
- Owner-terminal Fly proofs are G6, not G4 (G4 = code + fake-provider
  + local proofs only).

**G5 — local DB/test/CI + docs (MUST except V0-G5-04 SHOULD).**
- V0-G5-01 REMOVED FROM SCOPE (was: PG19 lane) — deferred post-v0.2.0,
  outside this track; ID retained for traceability, no work.
- V0-G5-02 PG18 lane hardening + pins (was: dual-lane aggregation).
- V0-G5-03 doc REPLACE batch (README, SKILLS, GUIDELINES §2, PROTOCOL,
  dev-contract, TB-v2 approval track).
- V0-G5-04 downstream alignment proposal SHOULD (Role-1 migration §21;
  separate downstream change, owner-authorized).
- V0-G5-05 release docs (v0.2.0 notes/ops/gates/migration guide).
- V0-G5-06 freeze and agent guidance: align `capability.md` to this V3 plan; publish the v0.2.0 freeze/growth policy, API v3 coding-agent workflow, missing-Capability escalation path, compatibility/deprecation rules, and `framework:check` usage. Reconcile all agent-facing docs and examples with the actual retained public API.
- V0-G5-07 framework manifest and charter cut: finalize manifest content/digests from the G5 source tree; obtain approved PG18-only charter amendment and verify all release-facing docs agree. No release can proceed on unresolved governing-document contradiction.

**G6 — release acceptance (MUST; hosted legs are OWNER ACTION).**
- V0-G6-01 RC cut + full local matrix + evidence pack.
- V0-G6-02 Neon hosted acceptance (owner terminal; PG18).
- V0-G6-03 Fly hosted acceptance (2a/2b/one-shot per inclusion).
- V0-G6-04 framework freeze verification: run `task framework:check` on the exact RC commit; verify manifest/source/artifact identity, module/API/export snapshots, Kernel K1–K8 inventory, policy/Capability/Skill/template digests, API v3 agent-adherence battery, PG18-only claims, and full documentation consistency. Produce a digest-bound immutable evidence record and exact post-release change policy. Owner explicitly approves the freeze; agent prepares evidence only.
- V0-G6-05 owner go/no-go + release + tag (depends on V0-G6-01..04). Any MUST red or unresolved charter/document contradiction = NO-GO. Owner is the release authority; agent prepares the evidence pack and does not self-release.

Dependency graph: G0 → G1 → {G2, G3} (G3 needs G1 export freeze + G2
credential rules for EX-09; run G2 then G3) → G4 (needs G2+G3) → G5
(lane work parallel-safe after G0; docs after G1–G4) → G6. No gate starts
on an unfrozen contract it depends on. No card redesigns architecture
(escalate to plan amendment + owner).

DEFERRED (post-v0.2.0 with rationale): DBOS runtime (no class needs it;
gates stay); crypto block (no cross-app need); actors (covered by flows);
Machines-Connector (unproven; re-evaluate on provider change);
PG19 framework compatibility (owner-deferred: no v0.2.0 lane, digest,
CI, matrix, or hosted work; consumers decide independently; deferred,
not incompatible); one-shot IF kill-switch trips (documented disable).
Never defer a hard invariant for shipped functionality.

## 20. Test and evidence matrix

Families (each: layer, task/fixture, expected result, evidence path,
what it cannot prove — full per-test rows in G3/G6 cards):

- Target binding (§16 family): wrong mapping ×9, post-admission mutation,
  unknown target, forged identity, boot mismatch. Layers: static/admit +
  fake-provider integration. Cannot prove live provider behavior.
- External-agent ≠ 2a + no hosted agent route: admit (no agent-workload
  enum, no Builder/Sprite-workspace code paths) + zero-reference grep.
  Cannot prove future code won't reintroduce (CI guards).
- 2a authority denials: DB credential/config/import/credential-possession/
  shell/HTTP/SQL/MCP-escape rejections. Layers: static + admission +
  runtime (Sprite policy). Cannot prove arbitrary-Go containment (Go
  trust boundary — stated).
- 2b effect refusals: unauthorized/cross-tenant/stale/over-budget +
  takeover/hand-back fencing + hard-budget pause. Layers: unit (fencing
  logic) + PG18 integration (concurrency/race) + downstream conformance
  (authz is downstream logic on framework primitives — framework tests
  the primitives + the boundary, not business rules).
- UI/Edge denials + untrusted-content invariance: direct-DB/bypass
  rejections; policy/consent/budget/grant immutability under hostile
  content (downstream conformance + framework admit rules).
- Secrets/Connectors/egress (C4 family): embed-scan rejections; grant
  expiry/revocation fail-closed; path denials; bypass denials; scope
  denials; rotation race. Layers: static + PG18 + fake-provider.
- Config (14-item family): missing/malformed/range/unknown/conflict/
  stale/secret-bearing/target-incompatible + .env-in-app + reload rules.
- Effect/dispatch (D1 family): identity collision, loop/fan-out, dup
  dispatch, Unknown, lease collision, stale fence, cancel-during-wake,
  late callback, held/terminal redelivery, self-snooze regression.
- Sprite 2a: tenant/cache/temp isolation, warm/cold, restart, dup turn,
  stale-process fencing, replacement residue. One-shot: residue/clean/
  failed-cleanup/taint/orphan (if shipped).
- Machine/worker: process-tree kill, drain order, stop-intake, pool-close
  order, crash/restart, orphan sweep, kill_timeout sizing proof.
- Rolling update: in-flight compat, skew, migration failure, rollback,
  stale callback, mid-flight rotation, paired-config restore.
- Decommission: destruction proof, role/branch retire, zombie sweep,
  partial-failure reconcile, audit retention (no secrets).
- API v3 coding-agent adherence: accepted fixtures for Query/Command/Job/Batch/Flow; rejected malformed registration, wrong SDK import, private import, missing/mutated LogicalKey, invalid Permission/Version/Uses, unknown/dynamic CapabilityRef, `miniapp.json` mismatch, immutable-source/policy digest mismatch, Class A provider access, unsupported Batch/Flow binding, and runtime transaction/grant/target violations. Each fixture records the authoritative layer that rejects it and what the check cannot prove.
- Framework Capability System: each supported Layer 1 lifecycle facility has startup/readiness/shutdown/rotation tests; each Layer 2 Capability has descriptor/API/version, allowed and denied role/target, missing/expired/revoked/wrong-scope grant, output validation, cancellation/deadline, fake-adapter, and relevant runtime tests; each Layer 3 operation has Effect identity/dedupe/dispatch certainty/Unknown reconciliation/fencing tests. Add Capability add/remove tests including unknown ID rejection, stale declaration, removed ID denial, no private provider fallback, and preservation of the canonical survivor after package cuts.
- Factors/policies: 12-factor violation per factor; EX meta-tests
  (binding/proof/drift/divergence); Skill/policy drift.
- PG18 lane: every applicable DB suite green on PG18 (required gate);
  kernel T2 Neon PG18; owner-terminal hosted legs with endpoint-attributed
  transcripts. No PG19 row in this matrix (deferred, not incompatible).
- Downstream compat (where checkout available): role-boundary +
  public-contract tests vs pinned Miniapps; PG18-only (their lane).

No local/fake test proves live Fly/Neon behavior. Every hosted claim
needs an owner-terminal transcript (G6) or stays NOT RUN.

## 21. Legacy migration (code/docs)

- Code (§3/B1): G0 executes REMOVE/REPLACE in dependency order (leaves
  first, store/ last); each cut re-verified (build + import scan +
  admit corpus + task audit); no live data/credential/resource action;
  history preserved in git (no rewrites).
- Docs (Studio): §11 doc rewrites + §19 V0-G5-03 batch. Frozen plans/
  evidence/ratified ADRs: versioned amendment or forward-pointer, never
  silent edit. qa.md's Sprite question: ANSWERED by charter (2a
  persistent + one-shot) — record in migration guide, close the thread.
- Role-1/control-plane migration proposal (downstream + worktree drafts):
  governing docs get minimal successor wording (see below); historical
  plans get a forward pointer ("superseded by charter-v0.2.0 model —
  framework, not control plane; see <link>"), never rewritten.
  Successor wording pattern: "Role 1 governs X" → "The framework
  provides X via <mechanism: typed API/admit check/conformance test/
  runtime primitive>, enforced <where>; human approvals stay in
  <repo/CI/Fly/Neon owner process>"; "Studio control plane" → "Miniapp
  Studio framework (+ operator tooling where a trusted deployer acts)".
  Per-file edit list: worktree AGENTS.md (§1, §5/5.1, §8.6, §13.4, §18.6)
  + AGENTS_ROLE_BOUNDARIES.md (§1, governing sentence, §3.3, §5, §8.6,
  §13.4, §18.6) + downstream AGENTS.md:6 + handbook/plan2/plan3/role2a/
  review/p0-2/a-16 (exact lines in G5) + 4 historical plans/ pointers.
  SEPARATE owner-authorized downstream change (V0-G5-04) — never bundled
  silently into framework work. + one-line naming note: numbering stays
  2a/2b with no Role 1 (never invent 1a/1b).
- TB-policy v2 + prereq v3 + dev-contract: G0 drafts, owner approves
  (v1/v2 stay byte-identical archives per their own versioning rules).
- Agent and Capability guidance: root agent instructions are canonical; contradictory legacy material is amended or explicitly archived with forward pointers. `capability.md` remains a supporting design specification, not a second implementation plan; its v2-preservation statement is updated to identify this V3 plan as the current planning baseline. The public API examples must be verified against retained API v3 signatures; no invented calls.
- PG18-only governance: amend the charter's PG18/PG19 mandatory clauses through an explicit versioned, owner-approved amendment. Update all references in README, AGENTS, AGENTS_GUIDELINES, container contract, test tasks, CI, release docs, capability guidance, and downstream instructions. Keep historical v1/v2 records unchanged and forward-link the amendment.

## 22. Release checklist, RC, go/no-go, compatibility, rollback

- RC (V0-G6-01): cut from frozen G5 tree; full local matrix (PG18 sole required lane, all static/admit/conformance gates); evidence pack (proof.json
  style per gate + transcripts); release notes draft; migration guide;
  compat statement (API/module versions, config schema version, policy
  registry version, Capability catalog identity, framework contract digest,
  workflow-history/Effect-identity compatibility, DBOS non-requirement,
  and PG19-deferred status).
- Hosted acceptance (V0-G6-02/03, OWNER ACTION): Neon legs (PG18;
  branch/role/TLS/migration/backup proofs) + Fly legs (2a Sprite, 2b
  Machine, one-shot if shipped: deploy, boot-verify, lifecycle, egress,
  teardown proofs). Each leg: endpoint-attributed versioned transcript.
- Go/no-go (V0-G6-05): checklist = charter §13 candidate requirements
  (stable/frozen APIs and module surfaces, API v3 agent enforcement, complete Capability System, two-role contract enforced, Dapr decisions, 12 factors, typed config, Fly patterns, Neon contract, PG18-only lane, Effect proofs, EX traceability, framework manifest and Growth Gate, provenance/lifecycle runbooks, zero-CLI evidence, charter/doc alignment, migration guide, hosted acceptance). Any MUST red = no-go. Owner
  decides; agent prepares the pack, never self-releases.
- Compatibility: semver per module (sdk/runtime/t1/kernel); config-schema
  versioning (§9.13); policy-registry tightening semantics (§18, no silent
  grandfathering); workflow-history/Effect-identity stability across the
  release (G1-1/G1-4 rule it; G6 proves it).
- Rollback: release rollback = prior tag + prior config + prior policy +
  forward-compatible DB recovery (never snapshot-over-prod); deployment
  rollback per §16. Release artifacts: tags (root + nested, existing
  scheme), notes, evidence pack, migration guide.

## 23. Risks and owner decisions

Risks (prevention / detection / recovery):
- R1 Gateway outbox-family misclassified (Builder-scoped vs 2b primitive).
  P: forced G0 decision with disproportionate care (review #2). D: G1
  conformance gap. R: plan amendment (extract or remove).
- R2 Two River seams. Resolved in G1-2 by ruling; if unification proves
  invasive, documented split + seam tests (no silent overlap).
- R3 Connectors Machine-negative confirmed (expected). P: 2b path never
  assumes Connectors (C4). D: G2 verification. R: already the default.
- R4 Machine egress unverifiable (GAP-4). P: G4 resolution forced. D: G4
  tests. R: fail-closed posture (deny/justify) — EX-05 honest scope.
- R5 One-shot unprovable (kill-switch). P: G4 proof gate. D: G4 evidence.
  R: documented DEFER (release stays coherent without it).
- R6 G7 base-tree churn (OD-G0-4). P: owner merges first. D: G0 identity
  proof. R: plan carries rename as premise (rebase cost owned).
- R7 Removal cascade (40+ pkgs). P: reverse-dep order + per-cut re-verify.
  D: build/import/admit/task audits each cut. R: revert per cut.
- R8 RETIRED by PG18-only amendment (was: PG19 behavior delta). No v0.2.0
  PG19 work exists to risk; ID retained for traceability.
- R9 Scope creep into downstream/P4. P: boundary §4 + card scoping.
  D: G5-04 separation. R: stop + re-scope (P4 GO stays independent).

Owner decisions (genuine only; defaults recommended):
- OD-G0-1 deploy custody (default: operator-held, short-expiry).
- OD-G0-2 e2e/boundary_b (default: REMOVE).
- OD-G0-3 store-removal mechanics (default: single G0 commit).
- OD-G0-4 G7 base (default: owner merges first).
- OD-G0-5 ADR-004 hygiene (default: record amendment in G0).
- OD-G4-1 one-shot ship/defer (default: evidence decides; no bias).
- OD-G2-1 DBOS DEFER ratification (default: DEFER, gates stay).
- OD-G5-1 downstream alignment scope (default: proposal only, separate).
- OD-G6-1 release go/no-go (no default — evidence pack decides).
Queued non-v0.2.0 follow-up (not a decision, not a blocker): charter
amendment recording PG18-only scope (§4.6/§13/§14) — separate doc change
after v2 acceptance; charter stays frozen until then.
ADRs: ZERO expected (all closable from contracts/evidence/plan; TB-v2
is versioned policy, not ADR). Create ≤3 ONLY if G0/G1 hits a genuinely
owner-architectural fork — each needs a named decision + options +
consequences + approval ask.

## 24. Final adversarial review

E3's 12-check review stands for v1 (APPROVE, one fix applied — see
e3-adversarial-v1.log); it is not repeated. For THIS amendment, P5-D
runs the focused 7-item check (prompt5 §5): PG18 sole target, no
contradictory PG19 requirements, no mandatory PG19 lane/digest/CI/hosted
work, Neon-only + Managed prohibited intact, no weakened security/
lifecycle/acceptance requirements, history preserved + tracker on v2,
architecture un-reopened. Results live in amendment-pg18-v1.log. Check
(9) of the original 12 now reads: PG18 lane required + proven (PG19
deferred). Any BLOCKER found reopens the owning section via a new plan
version — never silent edit.

## 25. Framework Capability System — mandatory v0.2.0 feature

This section integrates the supporting `capability.md` design into the implementation plan. It is a required framework deliverable, not an optional documentation-only idea. The design is deliberately three-layered; the name “Capability System” refers to the complete operating model, while a singular **typed Capability** means only Layer 2.

### 25.1 Three distinct layers

**Layer 1 — Framework-managed lifecycle.** Common application machinery composed by the standard Go bootstrap/runtime libraries, scaffold, and process lifecycle. Application developers configure it and use approved hooks; they do not reimplement it per Miniapp. Includes typed configuration/validation, database pool construction and closure, health/readiness, structured telemetry, process lifecycle, graceful shutdown, River worker startup/drain/stop, and explicit administrative migration entrypoints. “Composed” means ordinary in-process Go packages, not a hosted Studio service, sidecar, daemon, remote control plane, hidden network dependency, or implicit grant. Migrations remain explicit admin operations and are not run automatically at every app boot.

**Layer 2 — Typed Capabilities.** A Capability is a discoverable, versioned, typed, governed framework-provided operation requested through a supported public API. It is not merely a package import, a string in a manifest, a permission, a raw provider client, or an arbitrary function pointer. Examples may include approved provider operations, scoped resource operations, or isolated execution only where a concrete supported v0.2.0 workload justifies it. Its declaration describes availability and requirements; authorization comes separately from trusted identity and a valid grant. The v0.2.0 set is compiled, versioned, reviewed framework code. Unknown IDs, unsupported versions, role/target mismatch, or absent policy binding fail closed. No arbitrary dynamic plugin loading or marketplace.

**Layer 3 — Durable Effects.** The existing Effect protocol remains the sole authority for consequential, asynchronous, externally dispatched, or uncertain operations. It supplies stable logical identity, durable dispatch, deduplication, retry classification, dispatch certainty, reconciliation, and fencing as applicable. An Effect is not another Capability and not a second workflow engine. A Layer 2 Capability with durable/uncertain consequences invokes through the existing Effect path. Pure calculations and safe synchronous operations are not forced through Effect without a durability reason.

The relationship is: business code expresses intent → typed Capability (where an operation is requested) → trusted identity/grant/scope validation → existing Effect authority when durability is required → approved adapter/provider → fenced, validated result and reconciliation. Layer 1 is composed around application execution. No declaration itself creates authority.

### 25.2 Eight-area catalog (primary inventory)

Every concrete catalog entry must state layer, responsibility, source mechanism, disposition, canonical survivor, owner package/API, role and target, authorization and EX policy bindings, implementation card, positive/negative/conformance tests, and evidence. The catalog must not become an independently maintained shadow registry: derive descriptors/docs from canonical typed APIs and metadata, and introduce a machine-readable generated catalog only where admission/Skills/tooling demonstrably require it.

| Area | Layer(s) | Framework-owned responsibility | Application-owned responsibility | Required evidence |
|---|---|---|---|---|
| Foundation | 1 | Bootstrap, typed config, validation, readiness, signals, graceful shutdown | Domain startup hooks and domain policy | Invalid-config startup denial; shutdown ordering and cancellation |
| Database | 1; Layer 2 only for explicitly scoped operations | PG18-compatible pool lifecycle, Neon endpoint/TLS checks, pool limits, migration tooling, test DB support | Domain schema, queries, transactions, records and authorization | `dbenv.Pool`, `sslmode=verify-full`, endpoint provenance before Store, Role 2a no DB handle; migration is explicit admin task |
| Background execution | 1 + 3 | River worker lifecycle/health/drain plus existing Effect-backed durable dispatch/recovery | Business job handlers and scheduling intent | Worker drain before pool close; transaction/dispatch atomicity as required; duplicate/retry/lease/cancel/restart tests |
| Security | 1 + 2 + 3 | Identity propagation, grants/broker, secret refs, environment projection, tenant/app isolation, enforcement hooks | Business authorization decisions | Declaration ≠ grant; Core validates consequential use; cross-tenant/scope/credential negatives |
| Infrastructure | 1 + 2 | Fly Machine/Sprite adapters, target binding, profiles, deploy/boot verification | App target intent within supported matrix | Static target matrix, immutable artifact/deploy checks, boot verification, egress, teardown/residue |
| Execution | 2 + 3 | Typed Capability APIs, execution envelope/adapters, cancellation, supervision, Effect dispatch/fencing, output validation | Domain operation semantics | No untracked dispatch; stable LogicalKey + call site; Unknown reconciliation; schema and process/isolation tests |
| Observability | 1 + 3 | Structured logs/traces/metrics, correlation IDs, execution timeline and operational signals | Business-relevant events/context | Correlation across logical effect, attempt, app/tenant, target, fence, retries, cleanup and terminal outcome; telemetry is not authority |
| Developer experience | Cross-cutting | Scaffolds, idiomatic examples, versioned Skills, `task framework:check`, admission diagnostics, conformance harness, remediation | Business types, domain logic, handlers, acceptance criteria | Agent guidance is not the boundary; examples use supported APIs; CI catches policy/Skill/template drift |

Dapr mappings are secondary and remain in §7. Do not create competing catalogs for Dapr, Capability, and policy. The actual source of each descriptor and rule must be named.

### 25.3 Capability descriptor contract

For every supported Layer 2 Capability, record or derive the following fields. A field may be omitted only where the operation demonstrably does not need it, and that omission must be clear from the canonical schema.

| Descriptor field | Required meaning |
|---|---|
| Stable ID and API version | Namespaced identity and compatibility version; no unversioned display-name identity |
| Purpose | Human-readable supported operation and use case |
| Input/output | Typed Go types and schema/version at process or trust boundaries |
| Allowed roles | Role 2a, Role 2b, UI/Edge, or trusted operator tooling; deny by default |
| Required grants | Permission scope, resource, expiry/revocation expectations; declaration never issues grant |
| Effect classification | Pure/local, bounded synchronous, read-only external, or durable/consequential/uncertain; justify Effect requirement |
| Targets/profiles | Approved Fly target(s), resource bounds, isolation/egress constraints; no dynamic placement engine |
| Lifecycle | Deadline, cancellation, cleanup/disposal, restart and recovery behavior |
| Outcome semantics | Typed result/failure classes, Unknown possibility, reconciliation behavior |
| Policy bindings | Applicable EX IDs and actual static/admission/runtime/infrastructure enforcement points |
| Observability | Correlation fields, audit events, metrics and terminal outcome |
| Verification | Positive, negative, race/failure, conformance and fake-adapter tests |
| Owner/compatibility | Maintainer, deprecation, migration, and release support |

Do not create a second application manifest or runtime registry. Extend the existing versioned Miniapp specification or approved typed registration only if G0/G1 prove that an extension is required; version that extension and test compatibility. Keep the SDK API, `CapabilityRef` references, primitive kinds in `spec/primitives.go`, EX policy registry, and generated Capability catalog semantically distinct.

### 25.4 Enforcement and execution contract

- **Typed API:** narrow public interfaces with typed inputs/outputs; constructors/context carry trusted identity/scope where required. Keep provider SDKs, raw credentials, Fly API details, DB handles, and broker exchange internals out of application-facing packages unless role policy explicitly allows a specific interface. Do not expose generic `Execute`, raw HTTP, raw SQL, or shell escape APIs where a bounded operation is intended.
- **Declaration/admission:** the app declares only needed Capability IDs/API versions through the existing versioned spec or typed registrations. Admission checks existence, supported version, role, target, required policy bindings, imports and declared uses. Unknown IDs, unrecognized versions, malformed manifests, unparseable registrations, undeclared privileged integrations and recognized bypass patterns fail closed.
- **Runtime authorization:** Core derives principal and app/tenant scope from authenticated workload identity, not untrusted request fields. It validates exact grant, resource scope, expiry/revocation, budget, and relevant business authorization at invocation. A declared but ungranted Capability is denied. Role 2a receives only a narrow operation/result interface; it never receives DB handles, raw business-provider credentials, or broad infrastructure credentials. UI/Edge uses Core APIs only.
- **Effect path:** for durable/consequential/asynchronous/uncertain operations, use the existing Effect protocol and PostgreSQL-backed authority. Bind identity to business LogicalKey + stable call-site identity, not attempt/time/random/source-line IDs. Keep attempts distinct. Persist dispatch and outcome; prove transaction atomicity where business-state mutation and dispatch must be atomic. Distinguish `NotDispatched`, `Dispatched`, `Unknown`; never blindly redispatch Unknown. Reconcile, attach, prove non-dispatch, or use documented idempotent same-identity recovery. Fence stale callbacks and validate output schemas before business logic consumes them.
- **Actual runtime/infrastructure boundary:** enforce identity, scope, target, deadline, cancellation, limits, retry bounds, network egress, child-process environment/process-tree cleanup, Sprite isolation/residue, readiness/drain/pool close and teardown. A manifest string is not enforcement. Every guarantee has a named enforcing component and positive + negative evidence.
- **Truthful guarantees:** `typed` means unsupported state is unavailable through the supported typed API; `detected` means blocking analysis catches specified patterns; `bounded` means runtime/database/OS/Fly boundaries cap authority or blast radius. Passing static checks never proves arbitrary Go code safe or sandboxed.

### 25.5 Adding/changing/removing a Capability

**Addition** follows ten steps: (1) establish a concrete generic use case and show it belongs in Studio; (2) search current APIs, callers, packages, Skills, spec, adapters, policies and tests; (3) classify Layer 1/2/3; (4) define the descriptor and public contract; (5) implement only the canonical package/adapter; (6) bind EX policies and LC stages to real enforcement; (7) add positive, negative, race/failure, grant, target, Effect, cleanup and conformance tests as applicable; (8) update scaffold, examples, Skills, docs, admission diagnostics and `framework:check`; (9) define compatibility/deprecation/rollback; (10) update eight-area catalog and evidence. No Capability is complete merely because its package compiles.

**Deprecation/removal** requires: inventory of importers/callers/manifests/generated code/Skills/templates/docs/tests/adapters/policies/grants/persisted references; reason and replacement selection; migration of contracts/callers before deletion; versioned deprecation window where consumers exist (or immediate fail-closed security disablement); grant revocation and credential/resource cleanup; removal of stale references; caller/importer absence proof; build/vet/admission/API/conformance/PG18 regression proof; and a negative test proving the removed ID is rejected. Block destructive removal if a required responsibility or durable authority would lose its sole implementation.

### 25.6 Lifecycle composition details

- One documented Go bootstrap path; a small explicit hook set; no hidden remote calls during package init or normal startup.
- Validate typed config before readiness; reject unknown fields/invalid combinations; no secret defaults or ambient environment inheritance.
- Construct and close shared resources centrally; handlers receive approved repositories/services, not new Neon pools per request.
- Check Neon endpoint/TLS before Store; `dbenv.Pool` and `sslmode=verify-full`; PG18 is required local test lane; Neon is hosted DB.
- Migrations use explicit admin command/task, identity, lock, deadlines and evidence; never run automatically on each web/worker boot.
- River workers start via framework lifecycle; stop intake, boundedly finish or fence in-flight work, then close pools.
- Standard health/readiness/telemetry; readiness only after required dependencies and safety checks.
- Local Docker PG18 proof is separate from Neon/Fly hosted proof; no hidden local-to-Neon or hosted-to-local fallback.

### 25.7 Capability completion gate

The complete system is accepted only when developers can discover supported lifecycle facilities and typed Capabilities; standard lifecycle is composed rather than rebuilt per Miniapp; Capability, grant, Effect and adapter remain distinct; admission and runtime reject unsupported/unauthorized/incompatible use; consequential operations use the existing Effect authority; role boundaries remain enforced; each reusable responsibility has disposition, owner, implementation and tests; legacy removals preserve contracts and dispatch; addition/removal processes exist; one representative Miniapp demonstrates focused business logic; and docs, Skills, scaffolds, admission and runtime agree. A reference example is illustrative only and must compile against the exact verified API v3 signature set.

## 26. v0.2.0 framework freeze and permanent Framework Growth Gate

### 26.1 Freeze boundary

The freeze occurs only at the approved v0.2.0 release boundary after G0–G6 and V0-G6-05. It freezes externally observable contracts and architectural commitments, not source files or implementation details. Frozen items include:

- Public Go package/API signatures and module boundaries, including Kernel K1–K8, SDK/API v3, T1/runtime contracts and supported exports.
- Role model and dependency direction: Role 2a, Role 2b, non-authoritative UI/Edge; framework is not a role; external coding agents are not an app role.
- Capability IDs/API versions, descriptor schema, role/target grants model, policy bindings and supported/deferred status.
- EX policy registry identity/semantics, lifecycle LC-1..LC-10 obligations, guarantee classes, and required negative tests.
- API v3 authoring contract, derived Miniapp contract, admission semantics, immutable-snapshot verification and runtime enforcement division.
- Templates, Skills, scaffold outputs, config schemas, manifest/spec schemas, target matrix, Fly/Neon assumptions, and PG18-only Studio compatibility commitment.
- Compatibility guarantees, migration/deprecation rules, conformance suites, and release evidence semantics.

Not frozen: private implementation, internal package organization that does not alter public contracts, performance/refactor work, non-observable test harness refactors, documentation corrections, and compatible bug/security fixes. Such work must continue to pass `task framework:check`, preserve frozen behavior, and update evidence/digests through the normal patch release process. No public behavior may silently enter v0.2.x.

### 26.2 Canonical frozen contract manifest

`framework-contract/v0.2.0.json` is the single immutable release manifest. Generate its content from retained canonical sources; do not hand-maintain duplicate versions of registries. It records at least: release tag and source commit; module and public API versions; API v3 identity; Kernel K1–K8 contract identity; T1 catalogue and runtime classes; roles and target mapping; Capability catalog reference/digest; EX policy registry version/digest; Skills and templates versions/digests; validators and static/admission/runtime enforcement identities; config/spec/manifest schema identities; Fly and Neon provider assumptions; PG18 local requirement and Neon hosted PostgreSQL contract; compatibility/migration constraints; explicit deferred/non-supported features; and source/artifact provenance. Avoid self-referential hashing; define exactly what bytes are digested and how the manifest digest is recorded.

Existing framework discovery metadata such as `FrameworkGetResponse` may be reused as a projection only after G0 determines its package survives the removal of hosted agent/MCP products. If retained, its values are generated from this manifest/canonical sources. If removed, the manifest is still canonical and any retained discovery API is generated from it. No parallel registry.

### 26.3 Required release gate

`task framework:check` is the permanent local/CI contract and release gate. It composes (rather than reimplements) existing `dev:check`, `policy:check`, `kernel:check` plus Kernel tests/inventory, `sdk:offline`, API v3 admission/derived-contract tests, Capability catalog/runtime/conformance tests, package/role/technology boundaries, API/export snapshots, Skills/templates/policy drift, manifest integrity, PG18 DB checks where applicable, and provenance/evidence completeness. It fails closed if a required check, policy binding, test, catalog entry, source digest, public-surface snapshot, or manifest field disappears. A passing narrow Kernel gate alone is not a framework freeze.

The gate must have meta-tests that intentionally remove a policy binding, remove a negative test, mutate a contract digest, introduce a stale Skill/template reference, add an unknown Capability, add a malformed API v3 registration, and alter a frozen API snapshot; each deliberate drift must fail. Keep proof of the checker itself.

### 26.4 Framework Growth Gate — eight mandatory criteria

Every proposal to add a public API, Capability, abstraction, framework-managed facility, provider/target, dependency, or architectural concept must answer all eight criteria. Any failed criterion means “keep app-local, reuse existing mechanism, defer, or reject” rather than add the abstraction.

1. **Generic responsibility:** Does it solve a recurring framework responsibility for arbitrary Miniapps, rather than business/domain policy? Explicitly apply ADR-0017 A–E.
2. **Evidence:** Is there demonstrated need in at least two independent Miniapps/workload classes, or a clearly stated cross-cutting safety invariant that must be enforced regardless of app count? One demonstration alone stays local unless it protects such an invariant.
3. **Existing mechanism:** Have the team searched SDK, Kernel, T1/runtime, Capabilities, Effects, River, grants/broker, adapters, policies and lifecycle hooks? Why can current mechanisms not solve it by extension?
4. **Minimal surface:** What is the smallest stable public interface? What is deliberately excluded? No generic API to solve a narrow case.
5. **Authority and proof:** Who owns state, identity, authorization, credentials, execution, lifecycle and outcomes? Which enforcement layers apply? Include explicit negative tests and residuals.
6. **Correct placement:** Does it belong in application business logic, Layer 1 lifecycle, Layer 2 Capability, Layer 3 Effect, UI/Edge, trusted operator tooling, Kernel, or a provider adapter? Respect dependency direction and role ownership.
7. **Compatibility:** Define versions, old/new coexistence, migration, deprecation, rollback, policy tightening and treatment of in-flight work. No silent grandfathering.
8. **Complete implementation:** Provide the API/contract, canonical implementation, Skills/scaffold/docs, static/admission/runtime enforcement, positive/negative/conformance tests, evidence and `framework:check` integration before marking it supported.

### 26.5 Change classes after freeze

| Proposal | Default treatment after v0.2.0 |
|---|---|
| Bug fix or security fix preserving public behavior | Allowed in patch release with regression evidence and frozen-contract check |
| Internal refactor/performance improvement | Allowed if observable behavior and contracts remain stable |
| Domain-specific feature or integration | Stays in the Miniapp unless Growth Gate proves framework-wide responsibility |
| Implementation of an existing Capability | Allowed within its frozen ID/version/contract and existing policy |
| New Capability or new framework-managed facility | Growth Gate + explicit owner approval; release/versioned addition, not silent v0.2.x expansion |
| New dependency, DB engine, PaaS, provider, target, workload or credential model | Explicit owner decision plus Growth Gate and compatibility/security evidence |
| New public API or breaking contract | Separately versioned contract and migration plan; breaking change is not a v0.2.x patch |
| New Kernel primitive / K9 / second store / provider behavior in Kernel | Prohibited under v0.2.0 freeze; requires separately approved future Kernel contract and owner architecture decision |
| New numbered application role or hosted Studio control plane/agent platform | Rejected; conflicts with governing architecture |

Kernel remains closed at K1–K8. Narrow additive changes within an existing primitive may be considered only under the existing Kernel-specific growth discipline, with explicit owner architecture approval, unchanged primitive inventory, conformance parity, and no new adapter/store/provider authority. A genuine new primitive requires a separately approved future Kernel contract version, never a quiet v0.2.0 patch.

### 26.6 Decision record and agent behavior

A Growth Gate proposal records: problem and affected apps/workloads; evidence; existing-mechanism search; domain-vs-framework classification; layer/role/package placement; proposed public contract; authority/credential/target map; EX/LC bindings; negative tests; compatibility/migration/rollback; owner; cost/operational consequences; decision and approver. The gate is a review/approval contract backed by repo checks and evidence—not an autonomous policy engine. Coding agents may prepare proposals but may not self-approve public contract expansion, waive a policy, add a dependency/provider/target, or change Kernel primitives.

## 27. API v3 coding-agent adherence contract

### 27.1 Required authoring path

Every coding agent implementing Miniapp business logic must:

1. Verify repository, branch, HEAD, worktree cleanliness/ownership, current framework version, and approved scope/card before editing.
2. Read canonical `AGENTS.md`, role-boundary guidance, the approved phase/card/ADR, the framework contract manifest, API v3 guide, and relevant versioned Skills.
3. Classify each change as Role 2a, Role 2b, UI/Edge, Shared Contract, Capability consumer, Test Fixture, Infrastructure, or independent Example. Name destination package and permitted/forbidden imports before coding; split mixed-role work.
4. Discover existing framework-managed lifecycle facilities and typed Capabilities; identify the minimal required Capability IDs/API versions, grants, target, and effect classification. Do not rebuild existing lifecycle or capability plumbing.
5. Implement business operations using the typed API v3 SDK forms (Query, Command, Job, Batch, Flow) and sealed/context-constrained interfaces as applicable. Business rules, domain entities, business authorization and business outcomes remain in the Miniapp.
6. Declare `Permission`, `LogicalKey`, `KeyedBy`, `Uses`, `Version`, and other required `Spec` fields honestly. Do not invent values, weaken validation, or declare a Capability as if it were a grant.
7. Run local static/admission checks and API v3 source-derived contract checks; resolve diagnostics by correcting the implementation, not disabling or bypassing checks.
8. Run runtime/conformance checks for facts static analysis cannot prove, including grants, target compatibility, dynamic refs, transaction profile, business-effect authorization, Effect dispatch certainty, output validation, budgets and fencing.
9. Supply positive and negative tests, including forbidden-role/package/import cases and capability denial cases; report hosted behavior as NOT RUN until separately authorized and evidenced.
10. Submit a PR/evidence packet with file-by-file role classification, public API/capability use, authority statement, dependency evidence, policy/manifest digest, test output, compatibility impact and remaining limitations.

### 27.2 Existing enforcement machinery to use and extend

- **Typed API:** `sdk/sdk.go`, `sdk/sites.go`, `sdk/task.go` and the canonical retained v3 package signatures. No invented signatures; examples and scaffolds are compiled against those APIs.
- **Import-aware source extraction:** `admit/v3register.go` verifies the exact SDK import path and extracts registrations. Malformed/unparseable registration is a blocking finding.
- **Static rules:** `admit/v3rules.go` currently defines the v3 rule families for permission, LogicalKey, unkeyed Query, version, CapabilityRef, site Uses, Class A provider restriction, Batch source, signal, Flow handler, class manifest and registration. Preserve rule identity and strengthen coverage through explicit tests; no rule weakening as a workaround.
- **Derived contract:** `admit/derived.go` derives contract facts from application source and compares them with declared `miniapp.json`; missing/mismatched declarations fail. Current single-source-tree limits and historical compatibility gaps must be recorded and closed only to the v0.2.0 scope—do not claim cross-version compatibility without a pinned fingerprint/compatibility mechanism.
- **Snapshot-bound verification:** use `admit/verify.go`/the canonical Verify authority to bind acceptance to immutable source snapshot plus policy/capability identity. G3 must confirm exact semantics and test that validation cannot be detached from the source snapshot.
- **Runtime policy:** `admit/policy.go` and canonical runtime enforcement fail closed on missing/malformed policy profiles and enforce finite limits/transaction constraints. Static findings do not replace runtime policy binding.
- **Skills:** `mcp/skills.go` (or its retained successor) supplies an allowlisted, digest-bound catalog with API/framework version, capability/permission/validator metadata. Skills teach correct use but are not enforcement authority. G0 must confirm whether this package remains after the hosted MCP/agent product removal; retain the framework catalog/contract behavior in a framework-owned package or remove the redundant transport while preserving the catalog function.
- **Discovery/manifest:** any retained `FrameworkGetResponse` must be a projection of the frozen manifest, not a parallel truth. The v0.2.0 manifest remains canonical even if the old MCP server is removed.

### 27.3 Static/runtime boundary (must be honest)

Static checks can block known import/AST/registration/manifest violations. They do not prove arbitrary Go source is free from every unsafe action. The v0.2.0 acceptance matrix must identify runtime obligations distinctly:

| Rule family | Static/source-derived part | Runtime/admission/infra part |
|---|---|---|
| Permission | Shape and required declaration | Binding to live policy, principal, scope and grant |
| LogicalKey | Requiredness, literal/determinism patterns within analyzer limits | Stable identity semantics and collision/dedupe behavior |
| Unkeyed | Only explicitly allowed Query classes | Runtime policy rejects other unkeyed execution |
| Version | Positive required version for async classes | Compatibility against admitted artifact and deployed contract |
| CapabilityRef | Reference shape and statically resolvable identifiers | Descriptor kind/version, support, grant, scope, limits and adapter availability |
| Site Uses | Membership for statically identifiable refs | Dynamic/unresolved refs are rejected; actual operation constrained to declaration |
| Class A provider use | Known provider/import patterns rejected | Runtime boundary denies forbidden network/provider authority where needed |
| Batch source | Required source declaration | Source/identity/authz and bounded batch execution |
| Signal | Known AST-level conventions | Actual delivery, replay, scope and lifecycle semantics |
| Flow handler | Literal handler resolution | Immutable routing/version binding and authorization |
| Class manifest | Static contract fields | Transaction profile/policy enforcement against deployed app |
| Registration | Import-aware extraction and malformed registration denial | Snapshot-bound acceptance and runtime registration compatibility |

Current documented limitations (including partial AST proof of LogicalKey determinism, capability declaration metadata requiring runtime verification, dynamic refs, policy binding, and any v3 classes not yet executable) become explicit G3 tasks and release criteria. Do not claim v3 machinery is complete merely because registrations compile or static rules pass.

### 27.4 Missing-Capability escalation

When an agent cannot meet a business requirement using an existing declared Capability, it must stop that affected operation and produce a bounded request containing: business need; why it is not domain-specific; existing capability/API search; intended typed input/output; role/target; required grant; Effect classification; policy/enforcement needs; tests; compatibility implications; and proof that no private provider call or raw credential fallback is being introduced. The request enters §26 Growth Gate. The agent can continue unrelated work but cannot bypass the missing capability.

### 27.5 Required adversarial agent tests

G3 must include deliberately invalid sample Miniapps that: use private Studio imports; access DB from Role 2a; call provider SDK/raw HTTP directly rather than declared Capability; declare unknown or unsupported Capability IDs/versions; use Capability declaration without grant; dynamically construct or smuggle unresolved refs; omit/mutate `LogicalKey`; mismatch `miniapp.json`; provide malformed registrations; add provider access to Class A; use unsupported target; bypass Effect for uncertain external work; return a stale callback; and remove/alter policy/Skill/catalog bindings. Each must fail at its named authoritative layer. Include accepted examples for each supported API v3 operation class and each v0.2.0 Capability class, compiled against the actual SDK.

---

## 28. V3 focused adversarial review and exit rule

V2's E3/P5 review records remain historical evidence for the earlier scope and PG18 amendment; they do not approve this V3 expansion. Before V3 is accepted, perform a focused review that verifies:

1. All v2 architecture decisions and the owner-approved PG18-only scope are preserved; charter conflict is visibly handled by an approved amendment before G6.
2. Capability System is a first-class implementation workstream with Layer 1/2/3 separation, eight-area catalog, descriptor, declaration-vs-grant distinction, Effect integration, lifecycle, removal, tests and owner mapping.
3. Capability contracts, `CapabilityRef`, `spec/primitives.go` kinds, policy registry and generated catalog are not conflated or maintained as competing sources of truth.
4. API v3 code-authoring, static admission, source-derived contract, immutable snapshot verification, runtime policy, and positive/negative conformance are mapped to concrete cards and release gates.
5. Static Go checks are not represented as proof of arbitrary source safety; runtime and infrastructure controls close the relevant boundaries.
6. Freeze manifest uses retained canonical sources; `FrameworkGetResponse`/MCP removal ambiguity is explicitly resolved; there is one contract authority.
7. The freeze and Growth Gate extend ADR-0017 and Kernel growth rules without adding a new policy engine, third role, or new Kernel primitive.
8. Contradictory agent instructions, docs, examples, PG19 lane requirements, and old hosted-control-plane assumptions are assigned to G0/G5 remediation.
9. Every new requirement maps to a card, dependency, test, evidence file, and named owner action where needed.
10. Release acceptance remains owner-authorized; no planning review or CI run self-authorizes credentials, hosted resource operations, merge or release.

**Exit:** no structural blockers; all remaining conditions are named owner decisions or ordinary implementation work with an assigned card. Any structural blocker reopens the owning section through V4 or a numbered amendment; never silently rewrite V3. V3 remains Proposed until the owner accepts it.



---

**Plan integrity note:** This V3 file is a complete proposed implementation plan derived from V2 and the Capability System design specification. It does not claim that any newly added card is implemented or passed. Historical evidence remains historical until revalidated against the exact current source commit. V2 and V1 must remain unchanged.
