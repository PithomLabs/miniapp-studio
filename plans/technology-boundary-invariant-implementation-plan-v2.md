# Technology Boundary Invariant — Implementation Plan v2

| Field | Value |
|---|---|
| Document ID | `technology-boundary-invariant-implementation-plan` |
| Version | **v2** |
| Date | 2026-12-03 (UTC) |
| Status | READY FOR REVIEW |
| Supersedes | `plans/technology-boundary-invariant-implementation-plan-v1.md` (preserved unchanged) |
| Repository baseline | `PithomLabs/miniapp-studio`, `main` @ `0a2edcaa` (full SHA `0a2edcaaffec1127e1178e7ae5f311dba347175a`), 92 uncommitted entries at v2 creation (v1 baseline 90 + v1 + v2 artifacts), no stashes |
| Author/agent | Muse Code implementation-planning session (prompt76 mandate + Owner rulings on D1/D2/D3) |
| Scope | Planning only: repository investigation + this artifact. No source, config, CI, Taskfile, or documentation edits. |
| Authorization boundary | `plans/prompt76.md` §§1–8. Forbidden: implementation, migrations, provisioning, credential changes, kernel-surface changes, new adapters/engines, plan cascades. |

> Plan-versioning rule (`miniapp-studio-ultimate-roadmap-v2.md` §16): this file is
> immutable after publication. Any content change creates `-v3.md` with a
> `Supersedes` reference and change summary. Do not edit in place.

> **Change summary from v1:** incorporates the Owner's three rulings — D1: approve
> minirun/River composition with strict authority split (River: delivery, scheduling,
> queue retries; minirun/K5–K8: execution safety, claims, fencing, idempotency,
> reconciliation; never competing queue/scheduling authorities); D2: no blanket
> Docker PostgreSQL exception, migrate test infrastructure to Neon branches where
> feasible, any unavoidable test-only exception needs a separate explicit decision;
> D3: Studio policy precedence approved with no framework fork, fail-closed
> unsupported Class D combinations, no claimed override without a proven call path —
> plus the TB6 contract-verification constraint (no assumed composition or override
> without verifying the contracts). v1's investigation, inventory, register, and
> adversarial analysis are otherwise unchanged. Awaiting implementation approval.

---

## 1. Executive summary

**Architectural intent.** Establish the Owner-approved Technology Boundary Invariant
as enforceable machinery: Miniapp Studio stays technology-agnostic for business
application integrations while enforcing a closed infrastructure substrate — Go,
Neon-only PostgreSQL 18 with `verify-full` TLS, and River/DBOS governed per-operation
by Class A–D with ADR qualification. A coding agent or developer must be *unable* to
silently expand the substrate; violations fail closed in lint, admission, or CI.

**Current enforcement gap (verified, not assumed).** The repository already owns
strong fragments: `dbenv/neon.go` endpoint policy (exact-host binding, verify-full
only, loopback/private refusal), `admit/` static admission (import boundary, module
allowlist, transitive `go list -deps` denied-import scan, Class-D determinism gates,
fail-closed findings), `testdb/` Neon-first test provisioning, and a clean
dependency surface (`go.mod`: pgx + migrate-sources + DBOS pilot dep; no River, ORM,
second engine, or provider SDK in core). The gaps are: (a) no normative versioned
Technology Boundary Policy document; (b) no dependency-allowlist CI gate (DB drivers,
queue/workflow engines, provider SDKs) — `admit/` covers Miniapp sources, not the
framework's own `go.mod`; (c) no Class×Substrate admission binding to the prompt76
matrix — worse, **three substrate stories coexist** (framework `contract.checkSubstrate`
says D→DBOS-only; uncommitted `admit/classbind.go` says B→minirun Tick/C→minirun
RunBatch; prompt76/ultimate-roadmap say B/C→River, D→PG-native); (d) ADR-001 exists
only as `docs/DBOS.md`, written for the **wrong stack** (OpenLevel/Hono/pg-boss) —
its gates are sound but its substrate references need a Studio adaptation before any
DBOS exception can be evaluated; (e) two Neon-only violations in test/CI topology
(kernel Docker PG16/18 adapter tests; CI postgres service container — the latter
self-documented as owned by the ADR-007 Fly-native CI track); (f) `app_category_guidelines.md`
normatively teaches Class-D-means-DBOS (§6.5 skeleton, substrate table), conflicting
with the governing direction.

**Proposed end state.** One normative policy (§4); dependency + package-boundary lint
in CI; `studio app validate`/`preflight` enforcing Class×Substrate×ADR-evidence with
fail-closed missing metadata; Owner-ruled minirun/River composition (D1) bound into
admission only after its contracts are verified; ADR-001 Studio adaptation ratified;
test/CI topology migrated to Neon branches (D2: no blanket Docker exception; any
unavoidable test-only exception needs a separate explicit decision); conflicting
docs corrected through versioned updates; framework alignment via upstream request
with fail-closed unsupported Class D combos and no unproven override claims (D3);
all 12 adversarial scenarios blocked or detected with named residuals.

## 2. Repository baseline

- **Root:** `/home/chaschel/Documents/go/miniapp-studio`
- **Branch/HEAD:** `main` @ `0a2edcaaffec1127e1178e7ae5f311dba347175a` (`prompt73`)
- **Worktree:** 90 uncommitted entries — 43 modified (prompt74 WU-MCP2/WU-BC merge:
  `kernel/**`, `mcp/**`, `admit/**`, `approve/**`, `runner/**`, `tools/**`,
  `Taskfile.kernel.yml`, `Taskfile.mcp.yml`, `scripts/mcp/**`, `plans/roadmap8.3_status.md`)
  and 47 untracked (evidence bundles `plans/evidence/wu-{mcp2,bc,mcp2-wu-bc}/`,
  `plans/prompt74*.md`, `plans/prompt75*.md`, `plans/prompt76.md`,
  `plans/patterns*.md`, `docs/adr/kernel/`, new kernel/admit/mcp sources).
  Full list captured at investigation time; **all must remain untouched** (prompt76 §6).
- **Stashes:** none.
- **Toolchain observed:** Go 1.27.3 (repo `go.mod`); CI pins Go 1.26 (drift noted §10).
- **Key verified paths:** `admit/` (admission), `approve/` (review/approval),
  `cmd/studio/app*.go` (15 lifecycle verbs; `validate`/`preflight`/`review` are the
  admission surface — no `app check` verb exists), `dbenv/` (Neon endpoint policy +
  provisioning), `testdb/` (Neon-first test provisioning), `kernel/` (stdlib+pgx-only
  module), `kernel/pgstore/`, `kernel/minirun/`, `migratedb/` (custom pgx migrate
  driver), `store/` (Studio persistence + migrations), `w1pilot/` (bounded DBOS
  pilot), `server/` (DBOS executor wiring), `config/` (connector catalog),
  `.github/workflows/ci.yml` (single CI workflow), `Taskfile*.yml` (9 files),
  `docs/DBOS.md` (ADR-001 text), `docs/adr/` + `docs/adr/kernel/0001-*` (TxPolicy ADR).

## 3. Current-state inventory

### 3.1 Existing enforcement (verified present)

| Capability | Location | Notes |
|---|---|---|
| Neon endpoint policy | `dbenv/neon.go` (`CheckEndpoint`, `EndpointPolicy`, `wantTLSMode`) | Exact-host binding to provisioned Neon branch hosts; `verify-full` only (documents why `require`/`verify-ca` fail, citing pgx v5.13.0); explicit port; refuses loopback/private/unrecognized; live PG18+extensions check after pure check |
| DSN TLS upgrade | `cmd/studio/bind.go` (`normalizeDSNFile`) | Rewrites missing/weaker `sslmode` to `verify-full`; byte-identical passthrough when already correct |
| Neon-first test provisioning | `testdb/testdb.go` + `dbenv/` | `TEST_DATABASE_URL` + `NEON_*` binding; run DBs `studio_test_run_*`; URL database component ignored (anti-mispointing); test-only enforced by `TestNoProdTestDBImport` |
| Static Miniapp admission | `admit/admit.go` (`Check`/`CheckEx`) | Files-glob soundness, build-closure coverage, import boundary (Studio control-plane deny + manifest denies + justified `admit:allow` escape), Class-D determinism gates (time/rand bans + selector/dot-import defense), transport boundary (network denylist), crash-test presence, module allowlist + transitive denied-import scan over `go list -deps`, kernel seal. Fails closed incl. unverifiable checks |
| Class binding (new, uncommitted) | `admit/classbind.go` (`checkClassBinding`) + `admit/testdata/{fail,pass}-classbind-*` | Spec↔manifest↔source↔runtime cross-check; B→minirun Tick, C→minirun RunBatch, A→neither; D skipped (WU-RTD); runs only when `SpecRaw` non-empty |
| Lifecycle CLI | `cmd/studio/app.go` (15 verbs) | `validate` = deterministic admission; `preflight` = pre-generation dependency verification; `review` = human-readable card; `approve`/`deploy-request` = gated authorization. No `check` verb — §5 uses these equivalents |
| Review/approval records | `approve/` (`approve.go`, `review.go`) | Owner authorization surface for lifecycle gates |
| Dependency surface (root) | `go.mod` | Direct: `miniapp`, `dbos-transact-golang v1.9.0`, `golang-migrate`, `pgx/v5`, `mcp/go-sdk`, `sprites-go`, `x/mod,sys,term`. No River, ORM, second engine, second queue, provider SDK |
| Dependency surface (kernel) | `kernel/go.mod` | pgx only. Clean per T0 doctrine |
| Migration drivers | `migratedb/driver.go` + `store/migrate.go`, `dbenv/provision.go` | Custom pgx driver + `source/file`/`source/iofs` only; no `migrate/v4/database/{sqlite,postgres,...}` driver imports anywhere |
| DBOS containment | `w1pilot/` + `server/server.go:23,155` | Bounded W1 pilot (owner PILOT decision 2026-11-28, one family, 3 Class-D waits, no live-money effects); framework `executor/dbos` wiring. Only DBOS use in tree |
| Framework class/substrate vocabulary | `miniapp` module `contract/manifest.go` (`Class`, `Substrate{go,river,dbos}`, `checkSubstrate`) | A→go, B→river, C→river\|dbos, D→dbos-only; executors `classa/`, `dbos/` only |
| Provider-SDK leakage | (verified absent) | Repo-wide import scan for box/slack/github/fly/stripe/twilio/sendgrid/resend SDK paths: zero production imports (only test canaries + `invite-resend` verb false positives) |
| SQLite/testcontainer leakage | (verified absent) | `modernc.org/sqlite` in `go.sum` is transitive test-of-dependency only (`dbos …/sysdb.test`; migrate module graph); `mattn/go-sqlite3` graph-only via migrate. No Go file imports sqlite/testcontainers/dockertest |

### 3.2 Missing enforcement

1. No normative versioned Technology Boundary Policy document (decisions scattered across roadmaps/prompts).
2. No framework-level dependency-allowlist gate: nothing rejects a future `river`-wrong-fork, second queue, ORM, or provider SDK entering root `go.mod` (`admit/` governs Miniapp sources, not the framework's own module).
3. No Class×Substrate×ADR admission binding to the prompt76 matrix: current gates bind B/C to minirun runners and skip D; nothing checks manifest substrate vs declared class vs ADR evidence, and nothing fails closed on missing class metadata.
4. No minirun-vs-River composition rule in code yet: River is approved but absent from code; minirun Tick/Batch is implemented but absent from the matrix. Owner ruling D1 (v2) decides the split; TB5/TB6 bind it into admission after contract verification.
5. ADR-001 not directly usable: `docs/DBOS.md` gates reference OpenLevel/Hono/pg-boss. No Studio-scoped ratification exists, so no DBOS exception can currently satisfy "ADR-001 gates" literally.
6. No endpoint-policy coverage audit: `dbenv.CheckEndpoint` exists, but no inventory proves every connection path (server, workers, tools, scripts, miniapps) traverses it.
7. No dependency-drift detection in CI (unpinned risk, new transitive infra deps).
8. No `studio app validate`/`preflight` rules for substrate declarations (River/DBOS/Neon) or ADR-evidence linkage.

### 3.3 Duplicated / conflicting rules (see also §10 register)

- **Three substrate stories:** framework `checkSubstrate` (D→DBOS-only) vs `admit/classbind.go` (B/C→minirun, D skipped) vs prompt76/ultimate-roadmap matrix (B/C→River, D→PG-native). Mutually inconsistent on D; minirun-vs-River unresolved on B/C.
- **Two DBOS postures:** `app_category_guidelines.md` (D-means-DBOS + DBOS skeleton) vs ultimate-roadmap-v2/v2.1 + roadmap7 + roadmap8_plan (PG-native default, DBOS exception-only via ADR-001).
- **Two test topologies:** `testdb/` Neon-first (ADR-004/006) vs kernel Docker PG16/18 (`Taskfile.kernel.yml`) and CI postgres service (`ci.yml`, self-documented R302 violation, ADR-007 track).
- **Two roadmap twins:** `miniapp-studio-ultimate-roadmap-v2.md` vs `-v2.1.md` differ by 2 lines (title + `schemaVersion` string) with identical version/date/status metadata — same authority, duplication hygiene issue.
- **Dangling references:** `rea.md`, `plan4.1`/`plan4.2`/`plan4.2(3).md` cited by `app_category_guidelines.md`/`patterns_plan.md` do not exist in-repo (`roadmap4.md` is an unrelated agent-gateway roadmap). `patterns_plan.md` also misstates ADR-Kernel-0001 as ratified (file status: PROPOSED; implementation uncommitted).

## 4. Normative policy design

**Canonical location:** new versioned document `docs/architecture/technology-boundary-policy-v1.md`
(alongside the future `kernel-growth-policy.md`; policies live in `docs/`, evidence in `plans/`).
It states the exact invariant:

> Miniapp Studio is technology-agnostic for business application integrations and
> implementation choices, around a closed infrastructure substrate: Go (framework
> language); PostgreSQL 18 on Neon with `verify-full` TLS (sole database); River and
> DBOS (sole queue/workflow technologies, selected per-operation by Class A–D with ADR
> qualification where required). No other database, queue, workflow engine, or
> infrastructure provider becomes a framework dependency or supported alternative
> without explicit Owner approval recorded in a new policy version.

**Matrix (governing, from prompt76 §1.2):** A = sync Go handler + Neon tx, no
queue/engine; B = River, transactional enqueue, independently retryable; C = River +
durable progress + per-record idempotency, DBOS only with workload evidence + ADR;
D = PG-native durable spine, DBOS only after ADR-001 gates + approval. Class is
per-operation; class/placement/trust independent; no permission inference from class
or placement; no dual-substrate authoritative routing; DBOS business-consequence and
net-complexity judgments are human-only (automation validates record completeness).

**Ruled composition (Owner decision D1, v2):** River owns job delivery, scheduling,
and queue retries. Minirun/K5–K8 own execution safety: claims, fencing, idempotency,
and effect reconciliation. The two must not become competing queue or scheduling
authorities: a workload's delivery/trigger authority is River alone, and its
execution-safety authority is minirun/K5–K8 alone. Admission binds this split only
after TB6 verifies both contracts (River's enqueue/transactional semantics against
K6-claim atomicity needs; the framework's substrate-check call path for any
precedence claim).

**Precedence (highest first):** (1) this policy (once Owner-approved) for substrate
questions; (2) Roadmap8.3 frozen boundaries (kernel K1–K8, authority domains,
no-live-Studio rule) — the policy must not contradict them; a conflict is a §14
escalation, not a silent override; (3) `miniapp-studio-ultimate-roadmap-v2[.1].md`
for product/execution direction; (4) ratified ADRs (`docs/adr/`, `docs/adr/kernel/`);
(5) agent instructions (`AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`); (6) older
roadmaps/prompts as historical records only. `app_category_guidelines.md` keeps its
taxonomy/selection-procedure value but loses normative substrate authority to this
policy pending its versioned correction (WU-TB9).

**Scope exclusions restated:** deployment topology (Fly Machines/Sprites), compute
placement, and trust boundaries stay under their own policies (§1.1: no silent
expansion). Application-owned choices (§1.3 list) are explicitly out of the
closed set; a Miniapp importing a provider SDK in application packages is compliant.

## 5. Enforcement architecture

### A. Dependency governance (framework `go.mod` + Miniapp modules)

- **Mechanism:** two complementary checks. (1) **Module-pattern denylist +
  allowlist for infra categories** enforced by a new `studio app validate`
  sub-check and a CI gate: banned module patterns (`*sqlite*`, `*mysql*`,
  `*mongo*`, `*redis*` as *primary stores*, `*temporal*`, `*asynq*`, `*machinery*`,
  `*kafka*`, `*nats*` as *job substrates*, ORM frameworks) fail on direct require;
  transitive matches fail only when an actual import path reaches production code
  (via `go list -deps`, reusing the `admit/` transitive-scan pattern). River
  (`riverqueue/*`) and DBOS (`dbos-inc/*`) are allowlisted *as modules*; their
  *use* is governed by §5-D admission, not by presence. (2) **Direct-vs-test-only
  classification:** `go list -deps` of production packages vs `./...`; any infra
  module reachable only from `*_test.go`/tooling is recorded test-only and
  CI-fails if a non-test import appears (same shape as `TestNoProdTestDBImport`).
- **Catches:** transitive driver smuggling (scenario 1), test-only leakage (10),
  unpinned drift (via `go.sum` completeness + a checked-in dependency inventory).
  **Cannot catch:** behaviorally-equivalent reimplementation in pure Go (e.g. a
  hand-rolled queue over pgx) — covered by package-boundary + admission rules, not
  dependency lint; and `replace` directives pointing at forks — covered by a
  dedicated `replace`-directive audit rule (any `replace` fails closed pending
  review).
- **Provider-SDK rule:** SDKs are banned from framework core package set only
  (registry in §5-B); explicitly allowed in Miniapp application packages. The
  check keys on *importing package*, never on the SDK name alone (scenario 3
  without breaking scenario-legal app integrations).

### B. Package and architecture boundaries

- **Core package registry:** versioned list of framework-core packages (kernel,
  server control-plane, store, admit/approve, dbenv, secrets, broker) that may
  import only: stdlib, pgx, migrate-sources, MCP/SPRITES transport SDKs, and the
  pinned `miniapp` framework module. Provider SDKs, queue/workflow engines (except
  the centralized River/DBOS adapters once they exist), and ORM/database drivers
  beyond pgx fail the boundary.
- **Centralized execution adapters:** River and DBOS integration lives behind
  framework contracts in exactly one package each (new `river/` adapter package;
  existing `w1pilot/`+`server` DBOS wiring consolidated or explicitly grandfathered
  with a sunset). Business logic depends on the contract, never on
  `dbos-inc/*` / `riverqueue/*` imports directly — enforced by the same AST import
  scan `admit/` already performs for kernel seal/transport rules.
- **No plugin escape hatch:** no interface/registry mechanism may accept an
  unlisted substrate implementation (scenario 9). Concretely: `contract.Substrate`
  remains a closed enum; any new value requires a framework version bump + policy
  update, and admission rejects unknown substrate strings fail-closed.
- **Kernel doctrine respected:** no new primitive, no kernel-surface change. All
  governance is Studio-side lint, blessed userland (future T1), templates, and
  admission — the patterns3 T0/T1/T2/KILL split is normative here.

### C. Class A–D conformance and admission

Admission = `studio app validate` (+ `preflight` for pre-generation dependency
verification), implemented in `admit/` + `approve/` + `cmd/studio/app*.go`:

- **Declarations required (fail-closed if missing/contradictory):** per-operation
  class (A–D), substrate (`go`/`river`/`dbos`/`pgnative` — note: `pgnative` does
  not exist in the framework enum today; WU-TB5/TB11 resolves), database (must be
  Neon), ADR reference + approval state + evidence links for any DBOS use, and
  idempotency/retry/recovery/progress attestations per class.
- **Consistency checks:** manifest class×substrate must match the §4 matrix;
  source must use the declared substrate's runner/client (extend `checkClassBinding`
  beyond minirun Tick/Batch: River worker entrypoints, DBOS workflow markers,
  PG-native journal usage); DBOS use without approved ADR-001 evaluation fails;
  dual-substrate authoritative routing for one workload fails; Class-D
  determinism/crash-test gates stay as-is.
- **Machine vs human split:** machines verify presence, shape, version pins,
  matrix membership, evidence-link existence, and code-vs-declaration consistency.
  Humans judge: DBOS business-consequence/net-complexity (ADR-001 Gate 3/4),
  forcing-workload genuineness, and exception approvals. Automation must never
  auto-approve a DBOS exception.
- **Minirun composition (Owner-ruled D1, v2):** admission binds the ruled split —
  River = delivery/scheduling/queue-retry authority; minirun/K5–K8 =
  execution-safety authority (claims, fencing, idempotency, reconciliation);
  never competing queue/scheduling authorities. Minirun Tick/Batch alone does not
  satisfy a River declaration and vice versa. Binding lands only after TB6's
  contract verification proves both sides (no assumed composition).

### D. Neon and connection-policy enforcement

- **Unify on `dbenv.CheckEndpoint`:** audit every DSN-consuming path (server boot,
  workers, `tools/`, `scripts/`, Miniapp templates, w1pilot bootstrap) and route
  construction through the endpoint policy (exact-host binding + `verify-full` +
  explicit port + live PG18 check). Fail closed on unapproved endpoints, weaker TLS,
  unknown hosts (scenarios 4–5). `bind.go normalizeDSNFile` remains the DSN-file
  upgrade path; direct `pgxpool.New` on unvalidated DSNs becomes a lint finding.
- **Per-environment:** local dev/agent/CI/PR/staging/prod/app envs each bind a Neon
  branch via `NEON_*` metadata (§5.4 doctrine); no local/Docker/Testcontainers
  fallback anywhere in the policy path. Credential/branch provisioning prerequisites
  are documented per environment with owner-terminal commands; no credentials are
  invented or assumed.
- **Kernel PG16/18 + CI service containers:** handled in WU-TB8 (exception-vs-migration
  decision), not silently grandfathered.

### E. CI, Taskfile, and developer experience

- One deterministic command, e.g. `task policy:check` (new `Taskfile.policy.yml`
  included from root), running: dependency-pattern gate, `go.sum` completeness,
  package-boundary scan, admission suite on fixtures (positive + negative), and
  endpoint-policy unit proofs. No undocumented shell steps; JSON + human diagnostics
  naming the violated invariant and the approved path.
- CI (`ci.yml`) runs the gate on PRs touching `go.mod`/`go.sum`, `admit/`,
  `dbenv/`, `cmd/studio/app*`, templates, or any new dependency. Drift detection:
  scheduled + PR-diff mode reporting added/removed modules against the checked-in
  inventory.
- Reuse, don't duplicate: extend `admit/` (AST + `go list -deps` machinery),
  `dbenv/` (endpoint policy), existing Taskfile/CI shapes. If the repo already owns
  an equivalent gate when WU-TB10 lands, extend it instead of adding a second engine.

## 6. Implementation work units

Sequenced; each independently verifiable. "Verification commands" are deterministic
and Taskfile-first where a target exists.

### WU-TB0 — Baseline lock (no changes)

- **Objective/scope:** record HEAD, worktree inventory, and tool versions as the
  immutable evidence baseline for all later units. Read-only.
- **Paths:** none modified. Reads: `git` metadata, `go version`, `task --version`.
- **Deps:** none (read-only; no prerequisites).
- **Approach:** capture `rev-parse HEAD`, full `status --short`, toolchain versions
  into the execution evidence log (not into this plan).
- **Verification:** `git rev-parse HEAD && git status --short | wc -l` matches §2.
- **Tests:** none (evidence only). **Acceptance:** baseline log committed to the
  work-unit evidence bundle. **Risks/rollback:** none; if HEAD moves mid-execution,
  re-run TB0 and re-verify affected citations.

### WU-TB1 — Normative policy document

- **Objective/scope:** author `docs/architecture/technology-boundary-policy-v1.md`
  per §4 (invariant, matrix, precedence, scope exclusions, approval-to-expand rule).
- **Paths:** new `docs/architecture/technology-boundary-policy-v1.md` (+ mkdir).
- **Deps:** TB0. **Approach:** transcribe §4 verbatim; no new normative content
  beyond §4 without Owner review; include versioning header per §16-style metadata.
- **Verification:** file exists; contains invariant block, matrix table, 6-level
  precedence list; `git status` shows exactly one added file from this unit.
- **Tests:** positive — policy lint (headers present); negative — N/A (doc).
- **Acceptance:** Owner approves the policy text (approval recorded, not assumed).
- **Risks:** approval withheld → all enforcement WUs stay unblocked technically but
  lack normative authority; do not proceed past TB2 without it (stop condition).

### WU-TB2 — ADR-001 Studio adaptation

- **Objective/scope:** produce a Studio-scoped ADR-001 ratification vehicle adapting
  `docs/DBOS.md` gates to the approved stack (River for pg-boss references,
  Go handlers for Hono, Studio for OpenLevel; Gates 1–4, complexity score,
  REJECT/DEFER/PILOT/ADOPT, decision template, §§7–8 engineering constraints
  preserved). No gate-weakening.
- **Paths:** new versioned doc (e.g. `docs/adr/0003-…` per repo ADR numbering —
  confirm next number at execution; `docs/adr/` currently holds 0001/0002 + `kernel/`).
  `docs/DBOS.md` untouched (historical record).
- **Deps:** TB1 (policy must exist to reference the adapted gates).
- **Approach:** line-by-line stack substitution with a substitution table;
  preserve gate semantics; add Studio specifics (minirun/K5–K8 as the "existing
  application infrastructure" in Gate 4 Alternative A; Neon branch evidence rules).
- **Verification:** substitution table covers every pg-boss/Hono/OpenLevel mention;
  Gates 1–4 + score + decision set present verbatim in intent.
- **Tests:** doc-review checklist (each §9A–G question answerable for w1pilot as a
  worked example). **Acceptance:** Owner ratifies the adapted ADR.
- **Risks:** ratification withheld → DBOS exceptions remain unevaluable; TB5's
  DBOS path stays fail-closed (safe default, recorded).

### WU-TB3 — Dependency governance gate

- **Objective/scope:** mechanical framework-dependency gate: module-pattern
  denylist/allowlist, direct-vs-test-only classification, `go.sum` completeness,
  `replace`-directive audit, checked-in inventory.
- **Paths:** new package (e.g. `policy/deps/` + tests) or extension of `admit/`
  (decide at execution; prefer extension if the AST/`go list` machinery fits);
  new `Taskfile.policy.yml` target; CI wiring in `.github/workflows/ci.yml`.
- **Deps:** TB1 (policy defines banned categories).
- **Approach:** implement §5-A checks; seed inventory from current `go.mod`
  (recorded §3.1); classify `modernc.org/sqlite`/`mattn/go-sqlite3` as
  transitive-test-only with proof (no production import path).
- **Verification:** `task policy:check` green on clean tree; red on fixture
  `go.mod` with banned direct dep, test-only leak, unpinned addition, `replace`.
- **Tests:** positive — current tree passes; negative — one fixture per banned
  category + transitive-smuggling fixture + `replace` fixture.
- **Acceptance:** gate runs in CI on dependency-touching PRs; diagnostics name
  invariant + approved path. **Risks/rollback:** false positives on new legitimate
  deps → allowlist update process documented; gate is additive (no existing
  behavior removed).

### WU-TB4 — Package-boundary registry + lint

- **Objective/scope:** versioned core-package registry + import-boundary lint
  (provider SDKs, engines, drivers beyond pgx banned from core set per §5-B).
- **Paths:** registry file (e.g. `policy/boundary/core-packages-v1.json` or Go
  const); lint in `admit/` or `policy/`; tests.
- **Deps:** TB1. **Approach:** enumerate core set from §2 paths; AST import scan
  reusing `admit/` machinery; provider-SDK rule keys on importing package.
- **Verification:** `task policy:check` includes boundary scan; fixture Miniapp
  with SDK-in-core fails, SDK-in-app-package passes.
- **Tests:** positive — tree + golden Miniapp pass; negative — SDK-in-core,
  engine-import-in-handler, driver-beyond-pgx fixtures.
- **Acceptance:** CI-enforced; zero findings on current tree (verified clean §3.1).
- **Risks:** core-set drift as packages are added → registry review checklist on
  new-package PRs (documented, not automated).

### WU-TB5 — Composition markers derivation (design; precedes TB6)

- **Objective/scope:** derive the enforceable code markers from the Owner-ruled D1
  composition (River: delivery/scheduling/queue retries; minirun/K5–K8: execution
  safety — claims, fencing, idempotency, reconciliation; never competing queue/
  scheduling authorities). Records what "River backed by Neon" means in code
  (riverqueue library + Neon tx enqueue) and what minirun-only satisfies
  (PG-native attestations, never a River declaration).
- **Paths:** decision record inside the TB1 policy (amendment) or standalone
  versioned note; no code.
- **Deps:** TB1. **Approach:** no alternative evaluation needed (D1 ruled);
  translate the ruling into per-class authority split + exact admission markers
  (River worker entrypoints, minirun Tick/Batch usage, forbidden dual-authority
  shapes).
- **Verification:** decision record names the split + markers + the TB6
  contract-verification questions each marker must survive.
- **Tests:** N/A (design). **Acceptance:** marker set complete and traceable to
  the D1 ruling. TB6 blocks on this output (not on code).
- **Risks:** markers prove unverifiable against real River/framework contracts →
  narrow the marker set (fail-closed), never loosen the ruling; residual gaps
  escalate per §14, not via assumption.

### WU-TB6 — Class×Substrate×ADR admission binding

- **Objective/scope:** extend `admit/` + `studio app validate`/`preflight` with
  §5-C checks: declarations (class, substrate incl. new `pgnative` handling,
  Neon DB, ADR ref/state/evidence, per-class attestations), matrix membership,
  code-vs-declaration consistency (River/DBOS/PG-native markers beyond current
  minirun-only binding), DBOS-without-ADR failure, dual-substrate failure,
  fail-closed missing metadata.
- **Paths:** `admit/` (extend `checkClassBinding`, new substrate/ADR checks +
  `testdata/` fixtures), `cmd/studio/appvalidate.go` (or current validate path —
  confirm at execution), `approve/review.go` (surface substrate/ADR on review card).
- **Deps:** TB1, TB2 (ADR reference shape), TB5 (ruled markers).
- **Entry gate — contract verification (Owner constraint, v2):** before implementing
  any composition or override check, TB6 must produce contract-verification evidence:
  (a) River's actual enqueue/transactional semantics (pinned library version + API
  refs) proven compatible with K6-claim atomicity needs — no assumed composition;
  (b) the framework `checkSubstrate` call path traced end-to-end (callers, effect of
  a Studio-side FAIL on a framework PASS) — no claimed override without a proven
  call path. Unverifiable markers stay unimplemented (fail-closed); the gap is
  recorded, not papered over.
- **Approach:** implement verified checks incrementally behind the existing
  fail-closed `Finding` chain; D-rules respect current WU-RTD deferral
  (determinism/crash gates stay; substrate binding added without claiming a D
  runtime); unsupported Class D combinations fail closed per D3 until the
  framework genuinely supports the matrix.
- **Verification:** contract-verification evidence first (cited APIs + call-path
  trace); then `studio app validate` on fixture miniapps: matrix-conformant
  passes; each violation class (missing metadata, wrong substrate, DBOS-no-ADR,
  dual-substrate, code-mismatch, unsupported-D-combo) fails with named invariant.
- **Tests:** positive — conformant A/B/C/D fixtures; negative — one fixture per
  violation class + adversarial (substrate string smuggling, unknown substrate) +
  framework-pass/Studio-fail precedence fixture (proves the D3 override call path).
- **Acceptance:** admission suite green incl. `-race`; review card shows class/
  substrate/ADR state; every enforced marker traces to verified contract evidence.
  **Risks/rollback:** additive findings only; existing `admit/` behavior preserved
  (prove via current suite green).

### WU-TB7 — Neon/endpoint coverage + provisioning prerequisites

- **Objective/scope:** audit every DSN-consuming path into `dbenv.CheckEndpoint`;
  document per-environment Neon branch/credential prerequisites with owner-terminal
  commands; add lint finding for unvalidated `pgxpool.New` on raw DSNs.
- **Paths:** audit reads server/workers/tools/scripts/templates/w1pilot; code
  changes confined to routing gaps + lint rule + docs.
- **Deps:** TB1. **Approach:** enumerate DSN construction sites (`grep` + review);
  route each through policy; record prerequisites per §5-D environments without
  inventing credentials.
- **Verification:** coverage table (path → policy call site) complete; lint flags
  a fixture direct-pool construction.
- **Tests:** positive — all covered paths resolve under a test policy; negative —
  unapproved endpoint/weak-TLS/unknown-host fixtures refused (extend `dbenv/`
  negative tables where gaps found).
- **Acceptance:** zero unrouted production DSN paths; prerequisites doc reviewed.
- **Risks:** a path legitimately needs non-Neon (none known) → §14 escalation, not
  silent exception.

### WU-TB8 — Test/CI topology migration (Neon-only preserved)

- **Objective/scope:** resolve the two Neon-only violations: (a) kernel Docker
  PG16/18 adapter tests (`Taskfile.kernel.yml`); (b) CI postgres service
  (`ci.yml`, R302 violation, ADR-007 track). Per Owner ruling D2 (v2): migrate to
  Neon branches; **no blanket Docker PostgreSQL exception.** Any single unavoidable
  test-only exception requires its own separate explicit Owner decision — this unit
  grants none. Regenerate affected evidence.
- **Paths:** `Taskfile.kernel.yml`, `.github/workflows/ci.yml`, `testdb/` docs,
  kernel `pgstore` test wiring (migration path).
- **Deps:** TB1.
- **Approach:** (a) move kernel adapter legs to Neon branches; if Neon cannot
  provide PG16-vs-18 version legs, STOP that leg and file a separate explicit
  exception request (narrow: version-compat testing only, localhost-only,
  `sslmode=disable` confined to that target, no production code path) — do not
  proceed on an assumed exception. (b) Coordinate with ADR-007 Fly-native CI
  track: no duplicate CI rebuild here; this unit tracks linkage + interim
  containment. Never downgrade conformance: PG16+PG18+race legs preserved in
  every outcome.
- **Verification:** migrated suites green with versioned evidence; any exception
  request filed separately with Owner sign-off recorded, or the leg marked
  BLOCKED pending it.
- **Tests:** full kernel T2 + CI suite in the migrated topology.
- **Acceptance:** zero unowned violations; zero assumed exceptions. **Risks:**
  Neon branch provisioning latency → schedule owner-terminal runs early;
  PG-version coverage gap → separate decision request, not silent continuance.

### WU-TB9 — Documentation conflict remediation

- **Objective/scope:** versioned corrections for §10 register items: `app_category_guidelines.md`
  Class-D substrate sections (DBOS-default → PG-native-default + ADR-001 pointer;
  §6.5 skeleton annotated, not silently rewritten); v2/v2.1 dedup note; dangling
  `rea.md`/`plan4.x` citations annotated; `AGENTS_GUIDELINES.md` dependency rule
  addition (separate docs-only change per §17 precedent).
- **Paths:** versioned doc updates only (new versions per §16; historical bytes
  preserved).
- **Deps:** TB1, TB2 (corrections point at the new policy/adapted ADR).
- **Approach:** per-item disposition from §10; each correction states supersession
  and reason; no history rewrites.
- **Verification:** register shows zero open items; every changed doc carries
  version metadata + `Supersedes`.
- **Tests:** doc-link audit (no dangling refs introduced). **Acceptance:** Owner
  accepts corrected docs. **Risks:** low; docs-only, fully revertible.

### WU-TB10 — CI/Taskfile gates + drift detection

- **Objective/scope:** `task policy:check` (`Taskfile.policy.yml`), CI wiring,
  drift detection (scheduled + PR-diff inventory compare), diagnostics quality.
- **Paths:** `Taskfile.policy.yml` (new), root `Taskfile.yml` include line,
  `ci.yml` job wiring, inventory file (e.g. `policy/deps/inventory-v1.json`).
- **Deps:** TB3, TB4, TB6 (gates to wire).
- **Approach:** compose existing checks behind one target; PR-path filtering per
  §5-E; scheduled drift job; diagnostics name invariant + approved path + doc link.
- **Verification:** clean-tree green; fixture-PR red with actionable diagnostics;
  drift job detects a seeded inventory delta.
- **Tests:** gate-level tests (each sub-check mocked red once); CI dry-run on a
  scratch branch (no merge).
- **Acceptance:** required-status wiring documented for Owner to enable; no
  redundant second policy engine added. **Risks:** CI minutes/scheduling →
  path-filtered triggers keep cost bounded.

### WU-TB11 — Framework contract alignment (external dependency)

- **Objective/scope:** resolve `miniapp` module `checkSubstrate` D→DBOS-only vs
  §4 matrix + missing `pgnative` substrate value + missing River/PG-native-D
  executors. Output is a version requirement + upstream change request, not a fork.
- **Paths:** none in-repo except the version pin (`go.mod`) once a fixed framework
  release exists; request tracked as an external dependency.
- **Deps:** TB1 (policy states the required contract).
- **Approach:** file precise upstream requirements (D matrix relaxation to
  DBOS-with-ADR + PG-native; `SubstratePGNative` value; executor roadmap).
  Interim (Owner ruling D3, v2): Studio admission enforces the §4 matrix
  independently — framework check necessary, never sufficient — with **no
  framework fork or vendor patch**, and **unsupported Class D combinations fail
  closed** until the framework genuinely supports the matrix. No precedence claim
  ships without TB6's proven call-path evidence (framework-pass/Studio-fail
  traced end-to-end, not asserted).
- **Verification:** upstream issue/request recorded with acceptance text; interim
  admission precedence documented and tested (framework-pass/Studio-fail fixture
  proving the actual call path); unsupported-D-combo fixtures fail closed.
- **Tests:** precedence + fail-closed-D fixtures. **Acceptance:** either fixed
  framework version pinned, or interim precedence rule Owner-accepted as durable
  with its call path proven in-tree.
- **Risks:** upstream latency → interim rule carries the invariant; never fork or
  vendor-patch the framework (KILL-list discipline); unproven override claims are
  rejected in review like missing tests.

## 7. File-level change inventory

**New files:**

| Path | Content | By |
|---|---|---|
| `docs/architecture/technology-boundary-policy-v1.md` | Normative policy (§4) | TB1 |
| `docs/adr/0003-*-dbos-adoption-studio.md` (exact number at execution) | ADR-001 Studio adaptation (§6-TB2) | TB2 |
| `policy/deps/*` or `admit/` additions + `policy/deps/inventory-v1.json` | Dependency gate + inventory | TB3 |
| `policy/boundary/*` (registry + lint) | Package-boundary gate | TB4 |
| `admit/testdata/*substrate*`, `*adr*`, `*dual*` fixtures | Admission fixtures | TB6 |
| `Taskfile.policy.yml` | `policy:check` + drift targets | TB10 |
| Versioned doc corrections (new-version files per §16) | §10 dispositions | TB9 |

**Modified files:**

| Path | Change | By |
|---|---|---|
| `admit/*.go` (extend `checkClassBinding`, new checks) | Substrate/ADR/declaration binding | TB6 |
| `cmd/studio/appvalidate.go` (confirm exact file at execution) | Surface new findings | TB6 |
| `approve/review.go` | Substrate/ADR on review card | TB6 |
| Root `Taskfile.yml` | Include `Taskfile.policy.yml` | TB10 |
| `.github/workflows/ci.yml` | Gate wiring (additive; ADR-007 track untouched) | TB10 |
| `Taskfile.kernel.yml` and/or `testdb/` docs | Only if TB8 chooses migration over exception | TB8 |
| DSN call sites (only gaps found in TB7 audit) | Route through `CheckEndpoint` | TB7 |
| `go.mod` pin | Only when TB11's fixed framework release exists | TB11 |

**Explicitly untouched:** `kernel/**` (no surface change), `docs/DBOS.md` and all
historical records (superseded by reference, never rewritten), deployment topology
files, credentials/secrets, `go.sum` except via reviewed dependency changes.

## 8. Test and verification strategy

- **Positive:** clean-tree `task policy:check` green; conformant A/B/C/D fixture
  miniapps pass `studio app validate`; all covered DSN paths resolve under a test
  endpoint policy; full existing suites (`admit/`, `dbenv/`, `testdb/`, kernel T1,
  `go vet`, `gofmt`) green with `-race` where the repo already races.
- **Negative:** one executable fixture per violation class — banned direct dep,
  transitive prod-reaching dep, test-only leak, `replace` directive, SDK-in-core,
  engine-in-handler, missing class metadata, wrong substrate, DBOS-without-ADR,
  dual-substrate routing, code-vs-declaration mismatch, unknown substrate string,
  unapproved endpoint, weak TLS, direct-pool construction. Each must fail with the
  named invariant + approved path (diagnostic-content assertions, not just exit codes).
- **Regression:** current `admit/` + `dbenv/` + `testdb/` suites unchanged-green;
  w1pilot pilot behavior unchanged (grandfathered, still bounded); kernel T1/T2
  conformance untouched in outcome (topology per TB8 decision).
- **CI tests:** gate runs on dependency/boundary/admission/template-touching PRs;
  drift job seeded-delta test; scratch-branch dry-run before required-status wiring.
- **Environment-dependent:** Neon-branch legs (endpoint live checks, `testdb`
  provisioning, w1pilot DBOS paths) run owner-terminal with versioned evidence;
  unavailable credentials yield BLOCKED + precise runbook, never silent skip
  (scenario 12).

## 9. Migration and compatibility plan

- **Dependencies:** current `go.mod` is already compliant (no banned modules) —
  TB3 records it as the baseline inventory; no dependency migration needed. The
  `modernc.org/sqlite`/`mattn/go-sqlite3` graph entries are classified
  transitive-test-only with proof, not removed (removal would require forking
  migrate/DBOS dependency graphs — forbidden).
- **Documents:** corrections via new versioned files only (§16); historical bytes
  preserved; index/pointer updates reference `Supersedes` chains.
- **Templates/generators:** golden template gains substrate/ADR declaration
  fields + pre-filled compliant defaults; existing generated apps migrate on
  their own lifecycle (no forced regeneration) but new admissions enforce the
  matrix from the TB6 landing date.
- **Test infrastructure:** TB8 migrates kernel/CI legs to Neon branches with
  evidence regeneration; any single unavoidable test-only exception needs its own
  separate explicit Owner decision (D2 — no blanket exception);
  `testdb/` Neon-first path unchanged and already compliant.
- **Applications:** w1pilot continues under its bounded PILOT decision; its first
  ADR-001 evaluation under the adapted ADR (TB2) is backfilled as the worked
  example, not as a retroactive violation.
- **Compatibility:** all gates additive (new findings, new targets, new docs).
  No existing passing behavior turns red except genuine violations, each listed
  in the execution evidence with disposition.

## 10. Documentation conflict register

| # | Item | Conflict | Disposition (WU-TB9) |
|---|---|---|---|
| C1 | `app_category_guidelines.md` substrate table (line ~546), §6.5 DBOS skeleton, line ~820 "approval is a DBOS event", §7.5 | Class-D-means-DBOS normative vs §4 PG-native default | Versioned correction: DBOS-default → PG-native-default + ADR-001 pointer; skeleton annotated as exception-pattern, not default; taxonomy/selection content preserved |
| C2 | `docs/DBOS.md` (ADR-001) stack refs | OpenLevel/Hono/pg-boss vs Studio/Go/River | Adapt in TB2 vehicle; original preserved as historical record |
| C3 | Framework `contract.checkSubstrate` D→DBOS-only; missing `pgnative`/River executors | External module contradicts §4 matrix | TB11 upstream request + interim Studio-admission precedence |
| C4 | `miniapp-studio-ultimate-roadmap-v2.md` vs `-v2.1.md` | 2-line twin with identical version metadata | Dedup note + single canonical pointer; no content change (both agree with §4) |
| C5 | Dangling `rea.md`, `plan4.1`/`plan4.2`/`plan4.2(3).md` citations; `patterns_plan.md` ADR-0001-ratified misstatement | Unverifiable references | Annotate as unlocatable/superseded in corrected docs; `patterns_plan.md` advisory-only, never normative |
| C6 | `AGENTS_GUIDELINES.md` (no dependency rule; known §2.3 MiniappSpec contradiction per v2 §4.1) | Agent-facing gaps | Separate docs-only change: add technology-boundary dependency rule; §2.3 per its own authorized fix |
| C7 | `ci.yml` Go 1.26 vs repo Go 1.27.3 | Toolchain drift | Align in TB10 (or record if intentional) |
| C8 | `admit/classbind.go` B/C→minirun binding vs §4 B/C→River matrix | Code-level story conflict | Resolved by TB5 composition rule, then TB6 rebinds admission accordingly |

Aligned (no action): `roadmap7.md`, `roadmap8_plan.md` (ADR-001 authority,
PG-native presumption); `mom-n-pop-rpa-platform-plan.md` (own ADR-001 per Class D);
`mode.md` DBOS refs (explicitly illustrative); `roadmap8.3.md` frozen boundaries.

## 11. Risk and failure-mode analysis

| Risk | Likelihood / impact | Mitigation in this plan |
|---|---|---|
| Transitive-dependency loophole (banned engine arrives via a dependency's dependency) | Medium / high | `go list -deps` production-reachability scan (TB3), not just direct requires; inventory diffing catches drift |
| Pure-Go reimplementation bypass (hand-rolled queue over pgx evades module lint) | Medium / medium | Package-boundary + admission code-marker checks (TB4/TB6); module lint never claimed to catch this (§5-A limits stated) |
| Test-only leakage into prod binaries | Low / high | Direct-vs-test-only classification + `TestNoProdTestDBImport`-shaped guards (TB3); negative fixtures |
| `replace`-directive fork smuggling | Low / high | Dedicated `replace` audit rule, fail-closed pending review (TB3) |
| False positives blocking legitimate app SDKs | Medium / medium | SDK rule keys on importing package (core vs app), with SDK-in-app-package positive fixtures (TB4) |
| DSN path bypassing endpoint policy | Medium / high | TB7 coverage audit of every construction site + direct-pool lint finding |
| DBOS auto-approval creep (automation judges business consequences) | Low / critical | Machine/human split in §5-C + TB6: automation validates record completeness only; exception approval is human-gated with no auto path |
| Governance gap: policy approved but gates lag | Medium / medium | Stop condition in TB1 (no enforcement past TB2 without approved policy); gates land before any new-substrate work |
| Framework upstream latency (TB11) | Medium / low | Interim Studio-admission precedence carries the invariant; no fork |
| Doc-correction drift (agents read stale Class-D-DBOS text) | High until TB9 / medium | TB9 prioritized right after TB2; corrected docs cross-link the policy; scenario 11 covered |
| Kernel/CI topology exceptions become permanent | Low / medium | D2: no blanket exception exists to go permanent; any single exception needs its own separate explicit decision with narrow scope + re-review trigger |

## 12. Acceptance criteria

Objective, measurable; all must hold:

1. Normative policy `docs/architecture/technology-boundary-policy-v1.md` exists and
   carries Owner approval (recorded, not assumed).
2. ADR-001 Studio adaptation ratified; every pg-boss/Hono/OpenLevel reference
   accounted in its substitution table.
3. `task policy:check` green on the clean tree; red with named-invariant
   diagnostics on every §8 negative fixture class.
4. `studio app validate` enforces declarations + matrix + ADR-evidence + code
   consistency on A/B/C/D fixtures; missing/contradictory metadata fails closed.
5. Zero unrouted production DSN paths (TB7 coverage table complete).
6. Kernel PG16/18 + CI topology migrated to Neon branches (D2: no blanket
   exception); any single unavoidable test-only exception carries its own separate
   explicit Owner decision. PG16+PG18+race conformance preserved; evidence regenerated.
7. §10 register shows zero open items; corrected docs carry version metadata.
8. CI runs the gate on dependency/boundary/admission/template-touching PRs; drift
   job detects a seeded delta.
9. `git` audit: no `kernel/**` surface change, no historical rewrite, no credential
   or topology change, no second policy engine.
10. All 12 §5 scenarios dispositioned with no unowned residual (see §15 table).

## 13. Execution sequence and dependencies

```text
TB0 (baseline)
 └─► TB1 (policy) ─┬─► TB2 (ADR adapt) ──► TB9 (doc fixes) ──┐
                   ├─► TB3 (dep gate) ──────────────────────┤
                   ├─► TB4 (boundary) ──────────────────────┤
                   ├─► TB5 (composition) ──► TB6 (admission)┤─► TB10 (CI gates)
                   ├─► TB7 (endpoint audit) ────────────────┘
                   ├─► TB8 (test/CI topology) [Owner decision inside]
                   └─► TB11 (framework upstream) [external; interim rule meanwhile]
```

Smallest coherent order: TB0 → TB1 → (TB2 + TB5 in parallel; both design-only) →
(TB3 + TB4 + TB7 in parallel; independent code) → TB6 (needs TB2+TB5) → TB9 (needs
TB1+TB2) → TB10 (needs TB3+TB4+TB6) → TB8 and TB11 proceed on their own tracks
(TB8 needs an Owner decision; TB11 needs upstream latency). No unit duplicates
another's work; shared files (`ci.yml`, `admit/`, root Taskfile) get single-writer
scheduling at execution time.

## 14. Owner decisions / structural blockers

v1 raised three decisions; all three are now **ruled** (recorded verbatim in
substance below). No open Owner decisions remain in v2 — the outstanding step is
implementation approval of this plan version.

- **D1 — RULED: approve composition.** River owns job delivery, scheduling, and
  queue retries. Minirun/K5–K8 own execution safety: claims, fencing, idempotency,
  and effect reconciliation. They must not become competing queue or scheduling
  authorities. Bound into §4, §5-C, TB5 (markers), TB6 (verified binding).
- **D2 — RULED: no blanket Docker PostgreSQL exception.** Neon-only stands as the
  rule. Migrate test infrastructure to Neon branches where feasible (TB8). Any
  unavoidable test-only exception requires a separate, explicit decision — TB8
  grants none and stops the affected leg pending it.
- **D3 — RULED: Studio policy precedence approved, no framework fork.** Request
  the upstream framework correction (TB11). Until the framework genuinely supports
  the approved substrate matrix, unsupported Class D combinations fail closed. No
  override claim ships without its actual call path proven (TB6 entry gate +
  precedence fixture).

No other blockers: no live access, credentials, or migrations are needed to execute
TB0–TB7/TB9–TB10; TB8 owner-terminal runs use the standard Neon-branch workflow
with versioned evidence slots. TB6's contract-verification constraint (§6) is the
standing guard against assumed composition or override: unverifiable markers stay
unimplemented and fail closed.

## 15. Adversarial analysis (prompt76 §5 scenarios)

| # | Scenario | Disposition | Control |
|---|---|---|---|
| 1 | Unsupported DB driver via transitive dep | **Block** | TB3 production-reachability scan over `go list -deps` + inventory drift; direct require fails faster |
| 2 | New workflow engine imported while declaring Class B | **Block** | TB3 (module pattern) + TB6 (code-vs-declaration: undeclared engine markers fail) |
| 3 | Provider SDK leaks into framework core | **Block** | TB4 package-keyed SDK rule; SDK-in-app-package explicitly passes (positive fixture) |
| 4 | Non-Neon managed PG claimed as compliant | **Block** | TB7 exact-host branch binding; unknown hosts refused before dial |
| 5 | Weaker TLS / unrecognized endpoint bypass | **Block** | `verify-full`-only + unknown-host refusal (existing `dbenv/`, coverage-completed by TB7) |
| 6 | Class C adopts DBOS without evidence/approval | **Block** | TB6 DBOS-without-approved-ADR-001 finding; no auto-approval path exists |
| 7 | Class D silently uses ad-hoc custom workflow | **Block** | TB6 code-marker consistency (declared substrate vs used runners) + D determinism gates; unknown-substrate strings fail closed |
| 8 | Generated app bypasses `studio app check` | **Block** (via equivalents) | Admission is `validate`/`preflight` + review/approve/deploy-request chain; deploy-request requires prior gates (no `check` verb exists — verified §3.1); bypass = missing gate evidence = deploy refusal |
| 9 | Plugin/adapter escape hatch for unsupported infra | **Block** | Closed `Substrate` enum + unknown-value rejection (TB6/TB11); no generic plugin architecture permitted (§6 constraints) |
| 10 | Test-only dep reaches production binaries | **Block** | TB3 direct-vs-test-only classification + prod-import guards; fixtures per test-only module |
| 11 | Stale docs cause obsolete Class-D-DBOS implementation | **Detect→Block** | TB9 corrections + policy cross-links reduce exposure; residual: an agent reading only stale text pre-TB9. TB6 admission still blocks the resulting DBOS-without-ADR code, so the failure converts to a blocked build, not a shipped violation |
| 12 | CI skips enforcement for missing Neon credentials without reporting | **Detect** (residual owned) | TB10 diagnostics must enumerate skipped sub-checks with reasons (BLOCKED/NOT RUN, never PASS); residual: a misconfigured CI could still misreport — mitigated by required-status wiring + seeded drift canary, but perfect CI self-policing is out of scope and stated as such |

No scenario is left unowned. Scenario 12's residual (CI integrity itself) is the
only accepted non-blocked residual, contained by required-status + canary + the
standing rule that skips are never green.







