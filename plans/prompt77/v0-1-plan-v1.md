# Miniapp Studio v0.1.0 — Canonical Implementation Plan v1

Target: `main` @ `9278e64` + worktree state in
`plans/evidence/v0-plan/baseline-v1.log`.
Mandate: `plans/prompt77/prompt.md` (frozen; plan only).
Status: PROPOSED — awaiting owner ratification. No implementation
authorized by this file.

## 1. Executive summary and release objective

Ship a coherent, production-minded Miniapp Studio v0.1.0: the
locked T1 foundation (11 builds + minirun mapping + 4 capability
decisions), the Mom-n-Pop Golden Path proving execution Classes
A–D with AI fully disabled, a complete Studio lifecycle
(requirements → handoff), Twelve-Factor operational hardening,
and an independently executable reference Miniapp — then freeze.
Evidence base: `plans/evidence/v0-plan/*-v1.log` (P0–P5).

## 2. Locked assumptions and non-negotiable boundaries

- Chain: Studio control plane → generated Miniapp → T1 → frozen
  T0 K1–K8 → Miniapp-owned PostgreSQL → providers. Handoff =
  independence (no live Studio dependency for business ops).
- Studio-owned Neon and Miniapp-owned Neon stay separate
  (database, credentials, authority).
- T0 K1–K8 frozen: no new primitives, redesign, private
  extensions, or duplicated authority. T1 eases use only.
- Classes A–D + D1 (River delivers; minirun/K5–K8 execute safely;
  Class D state is Miniapp-owned PG). DBOS stays bounded; no
  second Class D authority.
- Go-only; PostgreSQL-only; Neon mandatory; `sslmode=verify-full`;
  no mandatory frontend; no generic agent framework.
- T1 catalogue locked (12+4 for v0.1.0; `health`→lifecycle,
  `ministd`→runlib absorbed — never new packages).

## 3. Verified current-state inventory (summary)

Full matrices: `t1-matrix-v1.log`, `momnpop-v1.log`,
`gates-v1.log`, `carryover-v1.log`, `studio-v1.log`.

- Complete+verified: T0 K1–K8 (+K3-tx cancel, M5 26/26);
  kernel/minirun B/C; river/ + durable/ (decision1, live-proven);
  Studio lifecycle stages exist with tests (8/8 dirs).
- Implemented but incomplete: river/durable need T1 relocation +
  scope assessment; Studio stages lack per-stage acceptance +
  handoff proof; estimator slice is Class-A-only.
- Missing: 11 T1 core builds, webauth/approvals, Golden Path
  B/C/D/UI, T1 conformance suites, go/no-go gate wiring.
- Defective: none known in v0.1.0 scope (prompt76 adversarial
  remediation closed; F1-plan R1–R6 carried as pipeline/errorshape
  residuals — see §13/§15).
- Unverified/owner-action: TB8 live legs, TB11 response, admit
  reds, DB-suite re-runs, CI dry-run (prompt76 carryover).
- Future work: FW-AI1/AI2/DOC1/WF1-3/OBS/R2/R4/R5/R6/PERF/PROV.

## 4. T1 package-by-package matrix

Home + versioning: new `t1/` directory, own `t1/go.mod`
mirroring the kernel replace precedent (`replace … => ./t1`);
single module versioned by tags; per-package API review +
conformance (no per-package modules). Root-level bare names are
impossible (`policy/` is taken by the Studio TB gate — verified).

| pkg | v0.1.0 scope | conformance |
|---|---|---|
| config | Typed env deploy config, validation, fail-fast, secret refs+redact, machine-readable spec, immutable snapshots | parse/validate/defaults/redact units + deploy-validation leg |
| identity | workload/principal/tenant/delegation/execution ctx; ingress+worker propagation; K1-anchored, no K1–K3 replacement | propagation incl. River + durable-resume legs |
| policy | deterministic decision mechanics + verdict aggregation; meaning app-owned | determinism + aggregation units |
| evidence | run/decision/refusal records on K4/K8; telemetry≠evidence fence test | layering tests (diagnostic must not satisfy audit) |
| observe | OTel logs/metrics/traces/correlation; all transports; no high-cardinality/PII; failure never changes outcomes | stdout-stream + broken-exporter-green tests |
| lifecycle | startup/readiness/drain/flush (+absorbed health); never a supervisor | kill/restart drain-budget tests |
| resilience | deadlines/breakers/bulkheads/shedding; NO retry ownership (fence test vs K7/River) | breaker/bulkhead + no-retry-authority tests |
| providerkit | outbound HTTP boundary: normalize/validate/timeout/webhook-verify; integrations app-owned | normalization matrix + webhook negatives |
| httpbound | ingress routing/validation/middleware/limits; zero business logic | limit + adversarial-input tests |
| runlib | bounded execution helpers (+absorbed ministd safe utils) | helper units |
| minirun | NO new code: document kernel/minirun as the slot implementation | existing M5 suites (no duplicate authority) |
| evalkit | app conformance/fault-injection/adversarial harness (kerneltest is pattern reference, not importable) | self-hosting conformance |
| webauth | session + web security for the example human app | session/authn/authz + fixation tests |
| approvals | approval lifecycle mechanics for estimate flow (app-local; not Studio ceremonies) | lifecycle + dedup + authz tests |
| river | RELOCATE (`git mv`) + strip Studio coupling; D1 seam kept | existing conformance re-run post-move + T1 API review |
| durable | RELOCATE + scope to sequential MVP surface; extras defer | existing conformance re-run + scope audit |

Each package ships contract doc + usage with Golden Path call
sites + the conformance above, or it is not done.

## 5. Capability inclusion/deferment decisions

Include (Golden Path needs): webauth, approvals, river, durable.
Defer with promotion conditions: aillib + toolbound (first
AI-enabled Miniapp), blobkit (first document-ingesting Miniapp).
Golden Path works AI-disabled; business suite passes with no
model/agent/AI dependency (CI leg asserts absence).

## 6. Mom-n-Pop Golden Path architecture and user journey

Base: out-of-repo estimator slice (deterministic pricing domain,
store, config, spec, tests) per momnpop-v1.log recommendation;
in-repo `miniapps/mom_n_pop/plans/*` feeds primitives analysis.
Code home: `miniapps/mom_n_pop/` after Copy-B import (owner
ratifies disposition at plan approval; out-of-repo path frozen
as provenance either way).

- **A Lead lookup** (sync): httpbound ingress → identity ctx →
  Miniapp-local authz → domain read in one PG tx.
- **B Customer follow-up** (River): business-tx enqueue →
  delivery/redelivery → minirun + K5/K6/K8 → transient-error
  and crash tests.
- **C Contact import** (10k bounded batch): stable batch id +
  input digest, per-record idempotency, durable cursor, partial
  failure, resume-without-reprocessing, tenant isolation under
  shared workers.
- **D Estimate approval** (durable, sequential-only): the
  mandate 8-step flow (validate → price → persist → durable
  wait → authenticated deduped approval → controlled issue →
  UNKNOWN reconcile → evidence/receipts) + restart/timer/
  cancel/version/fencing proofs. No parallel graphs,
  compensation, or migration tooling.
- **UI** (in the example app, never T1): Leads, Lead detail,
  Estimates, Approvals inbox, Imports, Receipts. Every action
  calls the canonical use case shared with CLI/webhook/River/
  Durable ingress (adapter-convergence conformance required).
- **Independence test** (all must hold): standalone `go build`;
  owned Neon config + state; runs with Studio stopped
  (kill-studio probe); zero Studio imports (policy-gate
  enforced); same T0/T1 contracts; swappable provider adapter
  (simulated provider default; live provider NOT RUN without
  owner creds).

## 7. Studio control-plane completion scope

Per-stage acceptance (requirements → generation → validation →
admission → approval → build → deployment → handoff) built on
the inventoried homes (generate/geninput/genbuild/admit/
approve/artifact/deploy + intake/control). Each stage gets:
actual-vs-required gap closure, acceptance criteria, and tests.
Explicit anti-goal: no business-runtime responsibilities inside
Studio (audit generate/admit/approve/deploy for runtime creep
during river/durable relocation). Handoff proof = §6
independence test, owned by the Golden Path work unit.

## 8. Twelve-Factor and operational-hardening matrix

Per patterns §4 responsibility split (Studio/framework/T1/
platform — not twelve packages): config/env + secrets (Factor
III + redaction), backing services (Neon/TLS/endpoint policy),
build/release/run (immutable digest-pinned artifacts), port
binding (bootstrap + httpbound), concurrency + disposability
(runlib/resilience/lifecycle drain), dev/prod parity (config +
evalkit conformance), logs-as-streams (observe), admin processes
(same release + config). Deployment checklist: startup config +
secret injection, TLS validation, migrations + safe init,
readiness/health in lifecycle, drain, telemetry, replacement/
recovery, backing-service failure, release identity + config
visibility, deploy/rollback/handoff, backup assumptions for
Miniapp-owned state (documented even where implementation is
out of scope).

## 9. Codebase cleanup and v0.1.0 tightening scope

H1 dead-code + dependency audit (gated removals) · H2 Studio
error-semantics pass · H3 ctx/cancel/deadline propagation audit
(recordCtx pattern as reference) · H4 race + crash-matrix for
NEW code only · H5 migration + bootstrap audit (Studio +
durable + Golden Path on Neon) · H6 secret/PII sweep of new
surfaces (0600-patterns precedent). Full statements in
harden-v1.log. No cosmetic refactors, ever.

## 10. Dependency-ordered implementation phases

- **Phase 1 — Foundation:** t1/ scaffold + module + gates;
  observe, identity, config; minirun mapping doc; Copy-B
  import ruling executed.
- **Phase 2 — Mechanics:** lifecycle, resilience, providerkit,
  httpbound, runlib, policy, evidence, evalkit; river/durable
  relocation + scope audits.
- **Phase 3 — Capabilities:** webauth, approvals.
- **Phase 4 — Golden Path:** A→B→C→D slices + UI + adapter
  convergence + independence proof (AI-disabled throughout).
- **Phase 5 — Studio + hardening:** per-stage acceptance, H1–H6,
  Twelve-Factor matrix closure.
- **Phase 6 — Docs + gates + freeze:** human docs set, gate
  wiring, go/no-go evidence, freeze execution, release notes.

Each phase ends with its gates green before the next begins;
phases never overlap on shared files.

## 11. Concrete work units

Conventions: scope names exact packages/files; tests are
red-then-green with deterministic barriers/seams; evidence is
versioned logs under `plans/evidence/v0-impl/`; rollback = revert
the unit's commits (units land separately; never bundled).

- **WU-T1HOME** — t1/ scaffold: `t1/go.mod` (+ root replace),
  package skeletons with contract docs, per-package conformance
  harness wiring, policy-gate + boundary-registry entries for
  the new home. Deps: none. Accept: `go build ./...`,
  `task policy:check`, empty-suite green. Risk: low.
- **WU-RIVER-MOVE + WU-DURABLE-MOVE** — `git mv` into `t1/`,
  strip Studio coupling, scope audits (durable MVP surface
  check), rewire 1 production importer + fixtures. Deps:
  WU-T1HOME. Accept: existing conformance re-green post-move
  + T1 API review record. Risk: import churn (small blast
  radius, verified).
- **WU-T1PKG ×11** — one unit each: config, identity, policy,
  evidence, observe, lifecycle, resilience, providerkit,
  httpbound, runlib, evalkit (evalkit last: it serves the
  others' fault tests where natural): contract + impl + §4
  conformance + docs. Deps: WU-T1HOME (observe/identity/
  config first per patterns priority). Accept: package
  conformance green + Golden-Path-call-site review (no
  speculative API without a caller by Phase 4). Risks:
  scope creep into app meaning (fenced by contract reviews).
- **WU-T1MINIRUN-DOC** — minirun slot mapping doc (kernel
  surface for apps, callable list, frozen-semantics
  restatement). No code. Deps: none.
- **WU-WEBAUTH, WU-APPROVALS** — app-local mechanics + boundary
  conformance (no K3/Studio-ceremony duplication). Deps:
  identity + httpbound (webauth), policy (approvals).
- **WU-GOLDEN-A/B/C/D** — one slice each per §6 (domain +
  ingress + tests + crash/recovery proofs). Deps: T1 pkgs
  each slice needs; D needs durable-relocate + approvals.
  Accept: slice acceptance + AI-disabled leg green.
- **WU-GOLDEN-UI + WU-GOLDEN-CONVERGE** — 6 screens on canonical
  use cases; adapter-convergence conformance (UI/CLI/webhook/
  River/Durable call identical ops). Deps: A–D slices.
- **WU-GOLDEN-INDEP** — independence battery: standalone
  build, owned-Neon config, kill-studio probe, zero-Studio-
  import gate, provider-swap probe. Deps: full app. Accept:
  all six §6 criteria evidenced.
- **WU-STUDIO-STAGES** — per-stage gap closure + acceptance
  tests + runtime-creep audit. Deps: none (parallel-safe;
  no shared files with T1/Golden units).
- **WU-HARDEN (H1–H6)** — per harden-v1.log. Deps: code it
  inspects exists (schedule late Phase 5).
- **WU-DOCS** — human docs set (§5 mandate list) + config
  reference + boundary explainer; agent docs stay split
  (AGENTS.md / AGENTS_ZERO_CLI.md, no duplication).
- **WU-GATES** — wire every §12 gate to Taskfile + CI parity;
  go/no-go evidence pack structure.
- **WU-FREEZE** — freeze execution: catalogue lock check,
  release notes, version metadata, v0.1.x maintenance rules
  activation. Deps: all green.

## 12. Release gates and go/no-go checklist

Gates (from release-v1.log): gofmt · vet · build · unit ·
-race (touched + kernel full) · T1 conformance · kernel
conformance (frozen) · policy:check + boundary lint ·
admission checks · Golden Path e2e (A–D + AI-disabled) ·
Neon integration (PG18; PG16 NOT RUN unless authorized) ·
migration fresh+upgrade · tenant isolation + perms · TLS/
endpoint · crash/restart/workers · config/redaction/auth/
correlation/PII/drain/bounds/ambiguity suites · CI≡Taskfile
parity · per-gate evidence (PASS/FAIL/BLOCKED/NOT RUN;
exact-identity comparisons; live legs name DB version+env).

Go/no-go (ALL required): T1 + capability contracts done ·
Golden Path A–D green · AI-disabled proven · independence
proven · gates green · zero unresolved blockers · docs
accurate · artifacts reproducible · backlog explicit ·
frozen-boundary audit passes · release notes + version ready.

## 13. Deferred future-work backlog

FW-AI1/AI2/DOC1/WF1-3/OBS/R2/R4/R5/R6/PERF/PROV per
backlog-v1.log (IDs, severities, promotion conditions).
Rule: S0 never defers for schedule; any item promotes the
moment its condition fires, even mid-release (then it blocks).

## 14. Frozen-boundary and change-control rules

Per release-v1.log freeze rules + T1 LOCKED change-control
(ADR + need + reuse justification for any catalogue change).
Post-freeze: classified critical fixes or separately
authorized enhancements only. v0.1.x: critical fixes;
reopen conditions + promotion path as recorded there.

## 15. Risks, residuals, owner decisions, external deps

- Residuals ledger: backlog-v1.log (F1/G-01 open; adv MINOR
  open→docs gate; R1–R6 pipelined; prompt76 owner items
  individually dispositioned in-plan; PG16 NOT RUN).
- Owner decisions: (1) ratify this plan; (2) Copy-B import
  disposition; (3) live-Neon legs + PG16 project (if wanted);
  (4) any S0 found during implementation (stops the line).
- External deps: Neon (branch provisioning), Go toolchain,
  OTel SDK, River/DBOS pinned versions. No new vendors.
- Top risks: T1 scope creep into app meaning (mitigate:
  contract reviews + no-caller-no-API rule); Golden Path UI
  sprawl (mitigate: 6-screen cap + convergence tests);
  estimator-Docker-vs-Neon rework (mitigate: early P4
  ruling — recommend Neon-only).

## 16. Final definition of done

v0.1.0 ships when: §12 go/no-go fully green with evidence;
Golden Path demonstrable end-to-end AI-disabled; reference
Miniapp runs post-handoff without Studio; docs accurate;
backlog explicit; freeze rules active; release notes cut.
Then: no feature work in frozen scope. The framework
defines execution; T1 supplies mechanics; the Kernel
guarantees safety; the Miniapp owns meaning; Studio
delivers the software.

## Completion report (planning track)

- Plan file path: `plans/prompt77/v0-1-plan-v1.md` (this file).
- Repository baseline inspected: `main` @ `9278e64`, clean
  except the mandate dir; evidence in `plans/evidence/v0-plan/`.
- Main scope decisions: t1/ home + own go.mod (kernel
  precedent); minirun maps to frozen kernel (no new code);
  river/durable relocate (low-cost, verified); webauth/
  approvals build; aillib/toolbound/blobkit defer;
  health→lifecycle + ministd→runlib absorption; estimator
  slice as Golden Path domain base.
- Release blockers found: none structural; adv_review2 MINOR
  doc item + estimator-Neon alignment carried as plan items.
- Deferred work categories: AI/tooling/docs capabilities,
  advanced workflow, perf, providers, R-series residuals
  (13 FW items with promotion conditions).
- Owner decisions: plan ratification; Copy-B import
  disposition; live-Neon/PG16 wants; any in-flight S0.
- Confirmation: no application code, tests, commits, tags, or
  deploys were modified or executed for green claims in this
  track; inspection commands only. Uncommitted work preserved
  (nothing to preserve — tree was clean).
