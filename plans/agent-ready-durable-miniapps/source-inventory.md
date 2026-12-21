# Source Inventory — Agent-Ready and Durable Miniapps

- **Assignment:** planning-only; see `plans/prompt.md` and `plans/context.md` (owner-supplied task folder).
- **Canonical repository:** `PithomLabs/miniapp-studio` (`/home/chaschel/Documents/go/miniapp-studio`).
- **Planning worktree:** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning`
- **Planning branch:** `planning/agent-ready-durable-miniapps`
- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5` (2026-12-09, `distance/a29-miniapps-pin`; default branch `main` was `9278e646…` at planning time and is 129 commits behind this base).
- **Agentic Web pin:** `cognizant-ai-labs/agentic-web` @ `588a6b150af31d513a3a8df1be2349d51eabeb58` (verified 2026-12-20 via the GitHub commits API against the local extracted tree `/home/chaschel/Documents/go/neuro-san-agentic-web`).
- **Evidence rule:** claims below are classified as IMPLEMENTED / PARTIAL / PLANNED / MISSING based on code and tests at the base commit, not on documentation alone. Line references are to the base commit.

---

## 1. Studio implementation inventory (by subsystem)

### 1.1 Governing agent documentation

| File | Responsibility | Status |
|---|---|---|
| `AGENTS.md` | Entry point: architectural invariants (§1), technology boundary (§2), navigation, root-cause/evidence workflow, command table, autonomy, prohibitions. Subordinates itself to task instructions, plans, ADRs and gates (lines 14–17). | IMPLEMENTED (doc) |
| `AGENTS_ZERO_CLI.md` | Agent/human split: agents do terminal work; credentials only via repo mechanisms/0600 files; blockers end in one consolidated owner action; verification self-executed and honestly labelled; human-owned operations enumerated (§5). | IMPLEMENTED (doc) |
| `AGENTS_GUIDELINES.md` | Engineering contract: evidence taxonomy, trust/credential boundaries, security pre-flight actor×resource matrix, untrusted-input rules, concurrency/idempotency/UNKNOWN handling, testing standard, sign-off checklist. | IMPLEMENTED (doc; one stale PG19 section, see §2) |
| `AGENTS_PROTOCOL.md` | AMDP-001: four interfaces (CLI/MCP/HTTP/UI) over one authority; authoring lifecycle stages 1–11. Explicitly a target protocol, not all implemented (line 262). | PARTIAL |
| `PRINCIPLES.md` | Investigation doctrine: facts vs inference, execution topology, local-first, isolation/authorization, evidence honesty. | IMPLEMENTED (doc) |
| `README.md` | Product framing, current limitations, Neon-first Postgres with RLS, connector-bound credentials. | IMPLEMENTED (doc; release text lags) |

### 1.2 Architecture decision record

`docs/adr/0001–0021` plus `docs/adr/kernel/0001`: all annotated “Decided”, but several are target architecture (“pre-implementation”, e.g. 0004–0016). Key ones for this assignment:

- `0010-frozen-authorities.md` — T0/kernel/minirun + API v3, T1 catalogue and K1–K8 are frozen; any change is an owner-level escalation.
- `0018-sg1-step-markers.md`, `0019-od1-replay-history.md`, `0020-od2-durable-tx.md`, `0021-b1-attempt-authorization.md` — durable-step markers, replay history, split-commit durable transactions, and effect-attempt authorization linearization.

### 1.3 Role model, `fx` Effect boundary, grants, broker

| Area | Evidence | Status |
|---|---|---|
| Role 2a/2b | `plans/prompt79/prompt.md:106–110`, `plans/prompt79/role2a.md` only; `AGENTS_ROLE_BOUNDARIES.md` and `plans/prompt82/charter-v0.2.0.md` do not exist at this commit (they are on `main`) | PLANNED at base |
| `fx` Effect boundary | `runtime/fx/fx.go:1–10` (v3 Effect driver: site→EffectID, Uses allowlist, per-attempt authorization, K7 retries, UNKNOWN reconcile-or-hold, replay); `runtime/fx/authorize.go:43–86` (grant re-read `FOR UPDATE` + write-once attempt row); migrations `runtime/fx/migrations/000001_fx_authz.sql`, `000003_grant_tenancy.sql`; ADR-0021 | IMPLEMENTED |
| Grants | `grants/grant.go` (single canonical lifecycle: pending→active→revoking→revoked; `Request`/`Activate`/`Revoke`/`Settle`/`Evaluate`); `store/migrations/000052_capability_grants.up.sql` with RLS; ceremony required for activation (`ErrCeremonyRequired`) | IMPLEMENTED |
| Credential broker | `broker/` (AES-256-GCM sealed refresh tokens, KEK, tenant/provider AAD, lease mint/consume/revoke), `docs/broker.md`; doc states `studio serve` does not yet construct a broker | PARTIAL (library complete, no server wiring) |
| Secrets/redaction | `docs/secrets.md`: one registry/parser/loader, 0600 audit, no secrets in CLI flags, `redactDSN`, `secretspan.RedactSpans` | IMPLEMENTED (detection non-exhaustive by design) |

### 1.4 Substrate decisions (PostgreSQL / Neon / Fly)

- ADR-004 (Neon mandatory) supersedes ADR-002 (Fly MPG PG17), amended from PG19 to PG18 (`docs/architecture/decisions/004-neon-first.md:5–14`); no self-hosted Postgres including Docker (line 22).
- ADR-007 makes Docker PG18 the dev default (`docs/adr/0007-docker-neon-profiles.md:12–20`); kernel TB8 retires the Docker flow (`Taskfile.kernel.yml:1–3`) while the root gate still uses Docker PG18 (`README.md:138–140`, `AGENTS.md:153`).
- PG18 enforced in `dbenv/dbenv.go:37–55`; Neon endpoint policy/TLS in `dbenv/neon.go:44–68`; production refusal in `dbenv/production.go:14–36`. Fly adapters under `fly/` (Machines, Sprites, Connectors, lifecycle).

### 1.5 Taskfile-first verification matrix

Root `Taskfile.yml` includes 18 area taskfiles. Relevant targets:

| Target | Behavior | Classification |
|---|---|---|
| `dev:check` (`Taskfile.dev.yml:335`) | gofmt/vet/build | Safe, read-only |
| `policy:check` (`Taskfile.policy.yml:7`) | policy tests + `go run ./policy/cmd/check` | Safe, read-only |
| `kernel:check` (`Taskfile.kernel.yml:70`) | fmt/vet/module boundary | Safe, read-only |
| `kernel:test` (`:17`) | kernel unit+conformance, `-race`, pinned pass/skip counts | Safe (no DB) |
| `mcp:test` (`Taskfile.mcp.yml:16`) | MCP unit suite, DB legs skip | Safe |
| `t1:test`, `runtime:test`, `sdk:test`, `mompop:test` | module hermetic gates with count pins | Safe |
| `dev:test` (`Taskfile.dev.yml:347`) | full local gate on disposable Docker PG18 | Mutates local containers/DB; needs Docker |
| `dev:test:focused` (`:357`) | selected packages, same Docker lane | Same |
| `dev:test:neon` (`:372`) | narrow hosted proof after a matching Docker proof | Owner terminal; remote DB |
| `dev:test:release` (`:382`) | `test` → `test:neon` → `mcp:t2` | Owner terminal; services |
| `kernel:test:db` (`Taskfile.kernel.yml:25`) | PG18 adapter conformance on Neon | Owner-held Neon branch |
| `mcp:t2` (`Taskfile.mcp.yml:36`) | live MCP legs on disposable Neon | Owner terminal |
| `dev:miniapps:sync` (`Taskfile.dev.yml:342`) | fetch pinned Miniapps commit into cache | Network + cache mutation |
| `dev:migrate`, `dev:init`, `dev:reset`, `dev:serve`, broker/invite/attest tasks | DB/secret mutations | Requires binding |
| `release:gates:hermetic` (`Taskfile.release.yml:9`) | hermetic gates with evidence pack | Runs tests; writes evidence |

### 1.6 Test architecture

- **Test lifecycle contract:** `internal/testlifecycle/testlifecycle.go:1–16` — single ownership contract for Docker test containers (labeled owner identity, fail-safe reaping of only positively dead owners, pinned `postgres@sha256:…` image at lines 40–45).
- **Local vs hosted lanes:** `cmd/studio/devtestlocal.go:1–9` (complete gate on disposable Docker PG18, Neon credentials stripped, machine-readable proof); `cmd/studio/devtestneon.go:1–9` (Neon preflight, refuses stale proofs, narrow hosted suite); `cmd/studio/devtestreap.go`.
- **Evidence labelling:** `testrun/testrun.go:1–14` (fixture/read-only/dry-run/live-effect/crash levels; three-state pass/fail/inconclusive).
- **Isolation harness:** `testrunner/main.go:1–10` (loopback relay, readiness gate, network-isolation negative checks).
- **E2E:** `e2e/boundary_b` is owner-terminal acceptance tooling (`e2e/boundary_b/doc.go:1–10`), not an automated lane.
- **Conformance/adversarial suites:** 472 non-Miniapp `_test.go` files; notable `kernel/kerneltest/conformance.go` (+ fences/redrive/effects/cancel), `t1/durable/store_conformance_test.go`, `sandbox/conformance.go`, `gateway/supervisor_security_test.go`, `approve/display_hostile_test.go`, `admit/credentials_test.go`, `store/rls_behavior_test.go`, `store/privilege_parity_test.go`, `runtime/fx/{authorize,grant_tenant,keyless,limits}_test.go`, `runtime/execb` security/expiry tests.

### 1.7 Database policies and migrations

- `store/migrations/` holds ~130 files (~57 tables, 60 `FORCE ROW LEVEL SECURITY`, 69 `CREATE POLICY`). Tenant policies key on `current_setting('app.tenant_id', true)` (`store/migrations/000002_schema.up.sql:96–120`).
- Historical RLS defects are recorded in migration headers (policies forced but never enabled; fixed by `000004_rls_enable.up.sql`, `000016_enable_rls.up.sql`), so raw policy counts are not coverage proof.
- RLS is tested as the app role (`store/rls_behavior_test.go:8–70`), and live-role vs test-role grants are pinned (`store/privilege_parity_test.go:12–35`).
- Audit is append-only for the app role and hash-chained (`store/migrations/000054_audit_append_only.up.sql`, `store/audit_chain.go:1–40`).
- `migratedb/` is a bounded-context golang-migrate driver for Neon; `dbenv/` owns roles, PG18 gate, production guard; `testdb/testdb.go:1–26` provisions a run-scoped DB as `studio_app_test` (NOBYPASSRLS).

### 1.8 Data minimization, custody, injection, budgets

| Concern | Evidence | Status |
|---|---|---|
| Data minimization | ADR-0008 (SOS = orchestration facts only), ADR-0015 (synthetic/schema-only test data), broker stores no token columns, fx authz rows store no results, `secretspan` redaction; no unified retention engine beyond policy fields (`sdk/policy`, `orch/reaper.go`) | PARTIAL |
| Credential custody | 0600 handoff, registry audit, connector boundary, tenant grant store; broker unwired to server | PARTIAL/IMPLEMENTED |
| Prompt-injection defenses | Doctrinal: untrusted repo/issue content (`docs/architecture/lifecycle-threat-model.md` T1/T2), agent requests as proposals, approval separation, MCP policy string (`mcp/framework.go:711`). Concrete: hostile-display tests, secret-span refusal, capability-scoped tools, no self-approval. No dedicated injection classifier/containment suite. | PARTIAL |
| Budgets/limits | `studio.orch_budgets` with RLS (`store/migrations/000041_orch_budgets.up.sql`), atomic `TryConsume` (`orch/budgets.go:17–30`), intent/plan refusal (`server/intent.go:86–90`, `server/plan.go:72–90`), read-only `budget_status` MCP tool (`mcp/framework.go:170–185`, `server/budget.go:22`), provider rate/concurrency limits (`runtime/fx/limits.go`, migration `000002_limits.sql`) | IMPLEMENTED |

### 1.9 API v3, typed capabilities and admission

**Where API v3 lives**

- Frozen design authority is text: `plans/api/interface_consolidated_v3.md` (1921 lines; classes §2 at 119–171, capabilities §11 at 1096–1278), cited by `plans/api/v3_implementation_plan.md:4–9`, which is PLAN-only (`:2–4`).
- Authoring surface: `sdk/` nested module ("Miniapp API v3 authoring surface", `sdk/sdk.go:1–22`). Operation kinds `sdk/sdk.go:109–119` (`OpQuery//A`, `OpCommand//A`, `OpJob//B`, `OpBatch//C`, `OpFlow//D`); capability types `sdk/refs.go:140–197`; fail-fast validation `sdk/sdk.go:239–266`; `App.Operations()` `sdk/sdk.go:153–158`.
- Contract pin: `admit/verify.go:42` (`AdmitVersion = "1.0.0"`), `:107–109` (contract version exactly `"v3"`).
- Agent-facing declaration: `mcp/contract.go:19` (`mcp-framework/1`), `mcp/framework.go:704–713` (`api_v3: "v3"`), `server/projectstate.go:47–52`, skill metadata `mcp/skills.go:31`.
- **Not API v3:** `spec/` is the MiniappSpec contract (v1 `spec/types.go:3–5`; v4 snapshot `spec/v4.go:9–35`), and `envelope/` is the v2.2 plan/intent/command/receipt contract.
- **`api/` is PLAN ONLY:** `api/README.md:9–17`; only `README.md` and `IMPLEMENTATION_PLAN.md` exist.

**Operation classes A/B/C/D (layered enforcement)**

- Definition: v3 §2 table `plans/api/interface_consolidated_v3.md:119–171`; constants `spec/types.go:84–110`; SDK kinds `sdk/sdk.go:109–119`.
- AST mapping: `admit/v3register.go:45–51`, `:54–66` (`V3Class()`).
- Spec level: `spec/types.go:327–369` (`Axes`, `EffectiveAxes`, `AutonomousAllowed`), enforced `spec/validate.go:311–343`.
- Manifest level: `admit/admit.go:51–85` (`WorkflowDecl{Class,Files,Substrate,…}`), class must be A|B|C|D at `:229–238`.
- Cross-checks: spec↔manifest `admit/classbind.go:35–64`; manifest↔source↔runtime `:75–283` (B uses `minirun.Tick`, C `RunBatch`, A neither, D durable markers; substrate agreement).
- SDK fail-fast: `sdk/sdk.go:239–266` (Unkeyed only on Query, LogicalKey rules, Version ≥1 for async, Class A provider ban, Batch source).
- Runtime binding: `runtime/execb/execb.go:248` (Job), `runtime/execb/batch.go:120` (Batch), `runtime/execb/flow.go:123` (Flow); Class A executor in `runtime/execa`.
- Plan-side restriction: plans may declare only A/B (`mcp/contract.go:227–231`, `envelope/plan_contract.go:55–59`); `framework_get`/`project_state` advertise only A,B (`mcp/framework.go:709`, `server/projectstate.go:50`); plan-vs-code coherence `server/validate.go:577–600`.

**Typed capabilities**

- Declaration: `sdk/refs.go:140–148` (`CapabilityDeclaration`), `:150–159` (`Connection`), `:161–176` (`ProviderRequest/Response`), `:178–190` (`Capability[Request,Response]` with `Ref/Call/Reconcile/Classify`), `:192–197` (`ReadCapability`); `Spec.Uses` `sdk/sdk.go:46–58`.
- Binding/validation: `runtime/execb/execb.go:162–202` (`BindCapability` stores `caps`, `conns`, `declOf`), `:204–245` (`ValidateDeclaration` enforces §11.1–11.3 kind/idempotency/retention/limits); read-only binding `runtime/execb/taskverbs.go:59–99`.
- Invocation/enforcement: `runtime/fx/fx.go:104–120` (`Call` carries `Uses`, `Cap`, `Decl`), `:162+` (`Execute`), `:665–676` (`checkUses` allowlist), `:678–688` (`checkDecl` mutating-kind gate), response schema binding `:88–102`.
- Static side: `admit/v3rules.go:168–176` (R5 identifier form + declared-in-package), `:177–194` (R6 `Effect` capref must be in `Uses`); declaration content deliberately runtime-only (`:16–19`).
- Spec provider capabilities: `spec/types.go:304–325`, validated `spec/validate.go:262–309`.
- `capability/` is **not a registry**: it is a snapshot refresh service crossing `tools.Manifest()` with bound handlers and live connectors (`capability/capability.go:1–22`, `:102–111`, `:160–255`; states `:43–48`; operator wiring `Taskfile.dev.yml:248–258`, `cmd/studio/devrefresh.go`).
- Planned typed face: `api/IMPLEMENTATION_PLAN.md:171–174`, `:228–230`, `:276–283`.

**Admission/static checks**

- Pipeline: `admit/admit.go:209–295` (`CheckEx`): manifest decode → identity → class → credentials → globs → `checkV3Suite` → imports → determinism → transport → crash tests → module closure → kernel → optional spec class binding → runner usage → coverage → crash proof → substrate.
- Extraction: `admit/v3register.go:130–196` (import-aware AST walk for `Query/Command/Job/Batch/Flow` with `Spec` literals), `:202–298` (registration parse), `:360–411` (`parseV3Spec`), `:442–491` (verb sites), `:546–622` (signals/approvals).
- Rules: `admit/v3rules.go:40–44` lists IDs (`v3/permission`, `v3/logicalkey`, `v3/unkeyed`, `v3/version`, `v3/capability-ref`, `v3/site-uses`, `v3/classa-provider`, `v3/batch-source`, `v3/signal`, `v3/flow-handler`, `v3/class-manifest`, `v3/registration`); implementations `:123–222`; approvals `:256–297`.
- Verify authority: `admit/verify.go:86–165` with validators `v3-admission`, `derived-match`; static-only V1 (`:20–26`).
- Runtime policy: `admit/policy.go:34–71` (`CheckRuntimePolicy`) is standalone and **not called from `CheckEx`**.
- Digest: `admit/digest.go:50–91`. Derived contract: `admit/derived.go:84–104`, `:168–202` (`DeriveContract` from AST), `:219+` (`CompareContract`).
- Wiring: no dedicated `admit` Taskfile task; tests run via release gate `scripts/release/gates.sh:41` and hermetic gate `scripts/ci/hermetic-gate.sh:28` (`task release:gates:hermetic`, `Taskfile.release.yml:9–12`). Production call sites: `server/validate.go:453–457`, `cmd/studio/validatelocal.go:82–93`, `cmd/studio/contract.go:74–134`, `server/register.go:91–106`, `pr/gh.go:111`.

**Generated contracts and skills**

- MCP framework registry: 17 frozen tool names `mcp/contract.go:23–43`, kind map `:55–75`, exact-set test `mcp/contract_test.go:22–51`; schemas `mcp/framework.go:398` (reads), `:466` (commands); registration `mcp/server.go:127–187`.
- Single schema source: `mcp/tools.go:64–72` reuses `tools.InputSchema`; `tools/register.go:100–110` ("no second schema source exists"); canonical manifest `tools/register.go:112–142`, handler bindings `:163–201`.
- Skills catalog: `mcp/skills.go:16–43` metadata (`api_v3`, `classes`, `capabilities`, `validators`, `placement`, `trust`); loader `:128–155` validates only name/version/description/semver/framework_min; served `mcp/server.go:164–175`, `cmd/studio/mcp.go:193–200`.
- Toolkit bundle: `cmd/studio/toolkit.go:27–59` (validator catalogue, sources, contract), `:115–180` (manifest of digests + skill identities), `:199–225` (verify).
- Not capability-contract generators: `generate/` (intent→MiniappSpec), `genbuild/` (GenerationInput→Spec), `geninput/` (model-facing input contract).
- Wire schemas: `wireschema/wireschema.go:1–17`, `:100–128` (`Of`), `:357–439` (`Compatible`); consumed `runtime/fx/fx.go:88–102`, `:352–356`, `runtime/execa/start.go:122–152`.

**Status of this area**

- IMPLEMENTED: spec types/validator with four axes; envelope schemas; SDK v3 registration shapes + fail-fast; AST extraction, rules R1–R11, derived contract, Verify V1, tree digest, class binding; runtime capability binding/declaration validation/`Uses` enforcement; MCP framework contract; skills loader; toolkit packaging; capability snapshot refresh.
- PARTIAL: `Verify` is static-only (`admit/verify.go:20–26`); `server/validate.run` hardcodes `Class: "A"` (`server/validate.go:454`); agent contract surfaces are thin (`mcp/framework.go:709–712`, `server/projectstate.go:50`); `skill.json` v3 fields parsed but not validated (`mcp/skills.go:128–155`); `CheckRuntimePolicy` not in `CheckEx`; static capability checks stop at names (kind/idempotency/retention/limits bind-time only, `admit/v3rules.go:16–19`, `runtime/execb/execb.go:204–245`); AP1-OP operator surface open (`plans/vision/todo.md:274`).
- PLANNED ONLY: the entire `api/` module including the typed `Capability`/`CapabilityOf` face.
- MISSING: one agent-readable capability contract generated from existing declarations; any export of runtime-bound capability declarations (`Host.declOf`/`conns`, `runtime/execb/execb.go:95–100`, has no accessor).

### 1.10 Trusted Core, kernel and durable execution

**Identity and authorization**

- Ingress takes `(tenant, principal)` from a Miniapp-supplied resolver and 401s empties (`runtime/ingress/ingress.go:43–45,86–90`). `runtime/internal/tenantctx` wraps `t1/identity`: `Install` only at trust boundaries, `VerifyInstall` denies ambient/explicit tenant disagreement (`tenantctx.go:6–16,29–44`), `Resolve` denies absent/invalid (`:48–57`). `kernel/tenant` is propagation, not a boundary (`kernel/tenant/tenant.go:1–8`).
- Core enforcement: `kernel/authz.Check` is default-deny, rejects typed-nil policies, maps any error to deny (`kernel/authz/authz.go:52–89`); `CheckTx` evaluates in-tx (`:104–134`). `minirun.DoEffect` authorizes before claiming and re-checks at decide (`kernel/minirun/effect.go:114–116,495–503`). Class A checks ingress+authz before opening a tx (`runtime/execa/execa.go:166–175,216–233`). Per-attempt authorization is a real tx: grant row `FOR UPDATE` + attempt row (`runtime/fx/authorize.go:43–86`). MCP gates by key class (`mcp/server.go:93–118`; `mcp/agent.go:125–126,165–166`).
- Residual: decide-boundary re-check is check-then-act, documented (`kernel/minirun/effect.go:79–88`, `plans/evidence/wu-bc/k3-tx-gap.md`). In-tx cancel now exists via `TxPolicy` (`kernel/pgstore/lifecycle.go:296+`, `kernel/minirun/cancel.go`).

**Durable engine (`t1/durable` + `runtime/execb`)**

- `Resume` claims K6 and treats fence installation as the linearization point before any mutation (`t1/durable/runtime.go:281–345`); every mutation verifies the installed generation atomically (`t1/durable/pgstore.go:126–232`), monotonic installs (`:132–133`). Steps replay from `priorResults` and markers (`runtime.go:380–462,582–594`); signal consumption records the step pointer so crash-before-checkpoint recovers (`pgstore.go:335–445`; `recovery_test.go:657–688`). K8 receipts append per step and reconcile when checkpoint/receipt crash (`runtime.go:515–580`; tests `:266,354,420`). `runtime/execb` adds flow-site markers/cursor enforcement (`runtime/execb/flow.go:649–794`), step K6 fencing (`runtime/execb/steps.go:64–129`), delivery/approval validation.

**Property verdicts**

| Property | Verdict | Evidence |
|---|---|---|
| Idempotency scoping | IMPLEMENTED | K6 key = tenant+namespace+key (`kernel/idempotency/idempotency.go:38–42`), PG PK (`kernel/pgstore/migrations/000001_core.up.sql:30`), provider key escapes full identity (`idempotency.go:158–172`); isolation test (`kernel/kerneltest/conformance.go:269–278`); step namespace (`runtime/execb/steps.go:33–41`), durable claim (`t1/durable/runtime.go:312`), batch item key (`kernel/minirun/batch.go:400`). |
| Same-key/different-payload rejection | PARTIAL | Covered for Class A Command (`input_fingerprint`, `runtime/execa/execa.go:223,275–296,318–321,345–361`; tests `execa_test.go:126,187`), async Start (`start.go:321,405–407`; `start_test.go:152`), batch resume (`items_digest`, `kernel/minirun/batch.go:258,284–289`), signal identity (`runtime/execb/deliver.go:84–99`; `signals_test.go:468`), Studio approval key reuse (`server/approval.go:73–86`). **Missing for K6/effect identity**: no payload digest in the key (`idempotency.go:38–42`, `minirun/effect.go:54–56`) and `ids.EffectID` hashes tenant/op/key/site only (`runtime/internal/ids/ids.go:119–125`), so different input at the same Effect site silently replays the first result; MCP intent convergence returns the original row without payload comparison (`server/intent.go:113–121`). |
| Revision checks/fencing | IMPLEMENTED | Journal attempt fencing (`kernel/journal/journal.go:105–109,216–218`; `kernel/pgstore/effects.go:121–157`); K6 generation (`idempotency.go:100–104`; `pgstore.go:259–272`); batch cursor version (`kernel/pgstore/cursors.go:79–83`); durable fence/CAS (`t1/durable/pgstore.go:126–232`); approval subject revision (`execb/deliver.go:265`, `execb/taskverbs.go:428`). Tests `kerneltest/fences.go:46–179`, `pgstore/atomic_test.go:77`, `t1/durable/recovery_test.go:830–1100`. |
| Transactional effects (bookkeeping) | IMPLEMENTED | `DecideAtomic` = fenced decide + receipt + audit in one tx (`kernel/pgstore/atomic.go:37–165`; memory twin `kernel/minirun/atomic.go:58–79`); Command business write + result row (`execa.go:236–337`); step marker + business write (`execb/steps.go:172–194`, `taskverbs.go:343–359`); signal + resume enqueue (`deliver.go:112–134`). Tests `kerneltest/lifecycle.go:607–736`, `pgstore/atomic_test.go:77,184`. Provider call is external by design. |
| Duplicate signals | IMPLEMENTED | Delivery identity `(tenant, flow, signal, event_id)` converges same value, conflicts on different value (`execb/deliver.go:84–117`; migration `000002_delivery.sql:9–18`; tests `signals_test.go:443,468,971,1022,1198`). Durable queue has no dedup; duplicates are inert by first-wins consume (`t1/durable/pgstore.go:312–333`; `recovery_test.go:729–800`). |
| Unknown outcomes | IMPLEMENTED | Journal UNKNOWN quarantine, resolve only with evidence (`kernel/journal/journal.go:4–19,249–272`); `DoEffect` never blind-retries (`minirun/effect.go:141–147,418–427`); fx single reconcile step and hold (`runtime/fx/fx.go:254–308`), keyless re-call gate (`:382–411`), finite-retention hold (`:475–527`); operator resolve (`runtime/operator/resolve.go:31–59`). Tests `fx_test.go:256,276`, `kerneltest/effects.go:118–159`, `kerneltest/fences.go:795–864`, `t1/durable/recovery_test.go:571–688`. Residual: UNKNOWN can stand indefinitely; reconciliation is bounded per delivery, not globally. |
| Readback | IMPLEMENTED | fx `recordedResponse` (schema-checked replay, `fx.go:310–366`), `mapKnownState` (`effect.go:429–450`), terminal replay (`:141–147`), batch completed replay (`minirun/batch.go:298–308`), Command dedup readback (`execa.go:288–296`), durable prior results (`t1/durable/runtime.go:582–594`). Tests `kerneltest/lifecycle.go:837–919`, `fx_test.go:163`. |
| Approvals bound to payload/revision | IMPLEMENTED | Studio ceremony binds spec/bundle/admission/test digests and permissions, recomputed from live inputs (`approve/approve.go:40–79,203–240`; tests `approve_test.go:35,196,337`), presence proofs are process-ephemeral HMACs (`approve/v2binding.go:39–96`). Flow approvals pin subject id+revision+digest, revalidate `FOR SHARE`, compare-and-accept (`execb/deliver.go:198–303`; `approval_lock.go:152–176`), re-check at apply time in the applying tx (`execb/taskverbs.go:384–434`; migration `000002_delivery.sql:23–34`). Tests `signals_test.go:684,726,761,792,809`, `approval_enforce_test.go:344,385,421,480`. MCP cannot complete an approval (`mcp/framework.go:160–163`; AST fence `mcp/approval_test.go:147`). |
| Budgets/limits | PARTIAL | Provider rate/concurrency limiter is real and PG-authoritative (`runtime/fx/limits.go:78–206`; `limits_test.go:195,243`), as are tick/batch bounds (`kernel/minirun/batch.go:187–222`; `kerneltest/bounds.go`) and K7 retry budgets (`kernel/retry/retry.go`; `fx.go:69–71`). MCP budget is read-only status in this adapter (`mcp/framework.go:170–185,844–860`; `budget_test.go:26`); spend enforcement lives outside it (`server/plan.go:159–161`). No budget enforcement in fx. |
| Receipts/evidence | IMPLEMENTED | K8 write-once per (op, attempt) (`kernel/receipts/receipts.go:100–145`; `pgstore/effects.go:336–339`; `000002_effects.up.sql:34–44`), receipt+audit commit atomically with decision (`atomic.go:115–163`), evidence mandatory (`journal.go:204–206`; `atomic.go:46–48`), digest cross-links receipt/audit (`effect.go:452–470`). Durable step receipts + reconcile (`t1/durable/runtime.go:515–580`). Tests `kerneltest/effects.go:440`, `lifecycle.go:837–877`, `t1/durable/recovery_test.go:266,354,420`. Studio receipts allowlist detail keys (`receipts/receipts.go:49–68`). |
| Credential custody | IMPLEMENTED | MCP keyring stores only SHA-256 hashes, constant-time compare, secure file open (`mcp/auth.go:36–45,54–100,128–148`); broker KEK-encrypts refresh tokens at rest, tenant/provider-bound AEAD (`broker/store.go:42–47,74–92,359–390`; `broker/crypto.go:14–23`; `broker/kek.go:11–24`); approval proofs process-ephemeral (`approve/v2binding.go:48–96`); secret files owner-only/no-symlink (`secrets/secure.go:23–45`), DSN redaction (`secrets/dsn.go:17`). Tests `approve/v2binding_test.go:16,25`, broker/secrets suites. |

**Supporting machinery**

- Migrations: checksummed, dense versions, advisory lock, per-migration tx, drift/unknown-applied/pre-history fail closed (`runtime/migrate/migrate.go:1–30,167–300`; tests `migrate_test.go:124–312`).
- **Adding a `runtime/fx` migration requires three coordinated changes** (learned on ADR-0023): the SQL file, the pin in `runtime/migrate/manifest.json`, and the explicit `//go:embed` + `MigrateTestDB` list in `runtime/fx/schema.go`. The migrate test fails on a missing manifest pin; the DB lane fails on a missing test-embed entry.
- Flow translation (Class D): static default-deny verification of Flow handlers, straight-line subset, duplicate-site rejection, manifest fingerprint (`flowtranslate/flowtranslate.go:1–65,71–95,169–220`; tests `flowtranslate_test.go:14,62,133,208`). Pins site order/verb/capability/signal/approval, not runtime payloads.
- Retry (K7): pure policy/class library, Ambiguous never retried (`kernel/retry/retry.go:1–40`).
- Dry run: memory-only harness with golden plan diffs, no external effects (`kernel/dryrun/dryrun.go:1–30`).
- Attestations: append-only verification claims with TTL; grant nothing (`attest/attest.go:1–60`).
- Envelope: strict schema validation (`envelope/receipt.go:1–60`).
- MCP contract: frozen tool registry/kinds (`mcp/contract.go:1–100`), strict request decoding (`mcp/tools.go:41`), skills allowlist with traversal-shaped names rejected (`mcp/skills.go:58–80`), no-invoke fence proves no shell/SQL/filesystem escape (`mcp/noinvoke_test.go:121,410`).

**Notable gaps**

1. No payload binding in K6/effect identity: conflicting input at the same Effect site silently replays the first outcome (`idempotency.go:38–42`, `ids.go:119–125`).
2. Durable step rows can be overwritten by name (`t1/durable/pgstore.go:218–228`); version adoption's compatibility gate does not detect step reordering (`t1/durable/runtime.go:657–659`).
3. Decide-boundary revocation is check-then-act (documented, `minirun/effect.go:79–88`).
4. MCP budget is status-only in the adapter; DB-backed safety suites skip without DSNs.

---

## 2. Documentation-vs-code gaps (verified)

1. `AGENTS_ROLE_BOUNDARIES.md` and `plans/prompt82/charter-v0.2.0.md` are absent at the base commit despite being part of the requested governing set (they exist on `main`).
2. `AGENTS.md:98–99` points to `plans/roadmap8.3_status.md`, which does not exist in this worktree.
3. `AGENTS_GUIDELINES.md:364–380` and the checklist at `:473` still mandate PG19 at `127.0.0.1:5434`; `AGENTS.md:160–164` supersedes that with the amended ADR-004 PG18/Neon rule. Governing docs disagree.
4. `docs/dev-contract.md:25` lists `dev:test-full`, which does not exist (`Taskfile.dev.yml` has test/focused/prune/neon/release).
5. `docs/architecture/technology-boundary-policy-v1.md:5–12` says PROPOSED/not enforceable, while `AGENTS.md:70` calls it authoritative and it is wired into `policy:check`.
6. ADR-004 forbids Docker Postgres everywhere (line 22), yet ADR-007, `README.md:138–140`, `AGENTS.md:153` and `Taskfile.dev.yml:347` use Docker PG18 locally; kernel TB8 says the Docker flow is retired. No visible ADR-004 amendment covers Docker.
7. ADRs 0004–0016 are target decisions (“pre-implementation”); implementation varies (e.g. `store/promotion.go` dry-run exists, `approve/webauthn.go` exists, but ADR-0011's exact-artifact chain is not demonstrably complete).
8. `README.md:93–96` describes a v0.1.0 release while the v0.2.0 charter targets later.

## 3. Classification summary (Studio governance/security/verification)

| Area | Status |
|---|---|
| Governing agent docs | IMPLEMENTED (docs; one stale PG19 section) |
| ADR record set / ADR process | PARTIAL (records exist, statuses inconsistent; no process doc) |
| Role 2a/2b model | PLANNED at base commit |
| `fx` Effect boundary | IMPLEMENTED |
| Grants / authorization | IMPLEMENTED |
| Credential broker | PARTIAL (library complete, server wiring absent) |
| Secrets/redaction | IMPLEMENTED (detection non-exhaustive) |
| PG18/Neon/Fly substrate | PARTIAL (policy/guards implemented; conflicting Docker rules) |
| Taskfile-first verification | IMPLEMENTED (lanes cleanly separated) |
| Test lifecycle / isolation harness | IMPLEMENTED |
| RLS / tenant isolation | IMPLEMENTED and tested |
| Verification authority (`admit.Verify`) | PARTIAL (V1 static validators only; execution validators pending, `admit/verify.go:20–26`) |
| Data minimization | PARTIAL |
| Prompt-injection containment | PARTIAL |
| Budget/limit mechanisms | IMPLEMENTED |

---

## 4. Agentic Web source inventory

- **Local tree:** `R = /home/chaschel/Documents/go/neuro-san-agentic-web` (extracted `agentic-web-main`), no `.git`. Pinned to `cognizant-ai-labs/agentic-web` @ `588a6b150af31d513a3a8df1be2349d51eabeb58`, verified via the GitHub commits API on 2026-12-20.
- **Specification:** standalone `worldwide_agentic_web_mvp_spec.md` = **MVP Profile 0.3, 18 Nov 2026** (`:5`); byte-identical copy at `R/docs/worldwide_agentic_web_mvp_spec.md`. The challenge accepts Profile 0.2 or 0.3 (`R/README.md:469–470`).
- **Runtime provenance:** patched copy of nsdeploy commit `53a787c` (2026-11-11) (`R/skills/agentify-website/runtime/README.md:6–8`); conformance check version **1.0.0** (`R/conformance/criteria.mjs:23`).
- **Relevant source areas:** `R/conformance/` (`check_site.mjs`, `criteria.mjs`, `manifest_rules.mjs`, `network_rules.mjs`, `page_rules.mjs`, `address_rules.mjs`, `guard_proxy.mjs`, …), `R/skills/agentify-website/runtime/` (`engine.js`, `runner.js`, `actions.js`, `action-transport.js`, `mcp.js`, `byok.js`, `kernel.js`, `trace.js`, `sandbox*.js`), `R/examples/*_agentified`, `R/docs/`, `R/tests/`.

### 4.1 Spec vs reference implementation vs gaps (13 topics)

| Topic | Specification requires | Implementation enforces | Remaining gap |
|---|---|---|---|
| 1. Manifests/network definitions | `agent-manifest.json` index; network entries with `name`/`front_man`/`hocon`; data-only HOCON/JSON, no includes/env (`SPEC:28–34,97–102,271–280`) | Fetch with `credentials:"omit"`, only `networks[0]` runs (`engine.js:203–222`); build validates entry matches network, static deployment, router/discovery (`build_network.mjs:806–898`); HOCON subset, no includes/substitutions (`hocon.js:1–9`) | No published manifest schema; only `networks[0]`; conformance N1 treats non-full `hocon` as site-relative (`README.md:433`) while spec permits absolute (`SPEC:248–251`) |
| 2. Peer discovery/policies/origins | Exact network-name match; consent before each third-party contact; per-hop policy; HTTPS except local dev (`SPEC:222–262`) | `peerOf` folder+decoded name (`remote.js:59–68`); exact-match refusal (`engine.js:467–489`); exact-origin allowlist or open-minus-deny (`:89–102`); recheck every hop (`:288–296,469,511`); consent before fetch (`runner.js:622–662`); always-allow per origin in memory until reload | Policy check happens **after** consent card (`runner.js:629–662`); `requestConsent` defaults to allow without UI hook (`engine.js:185–192`); conformance P5 partner consent only warns |
| 3. Composition/execution budgets | Finite depth, invocations, remote calls, concurrency, elapsed time; SHOULD be network-configurable within runtime maxima (`SPEC:212–215`) | Fixed per message: 4 partner calls, 1/partner, 24 invocations, 90 s, concurrency ≤4 (`engine.js:579–587`; `runner.js:68–98`); depth 5 + cycle check (`remote.js:29–34,99–111`); `max_steps` configurable | Only `max_steps` configurable; `max_execution_seconds` never read (`kernel.js:130–139`); other values are constants; dialogs pause the 90 s clock |
| 4. Tool/action registration, schema validation | JSON Schema inputs; runtime validates args; exact catalog dispatch (`SPEC:111–112,200–205`) | `ActionRegistry.register` requires fields/effect/availability enums/`callerOrigins`/timeout 100–300000 ms/object schema; bounded JSON Schema subset; `validateData` on registration, prepare, execute, output (`actions.js:14–54,94–115,151–160,185`) | Model-supplied args for agent/MCP/coded tools are **not** validated (`runner.js:809–813`; `mcp.js:91–97`); MCP descriptor `tools:[...]` restriction ignored; `pattern` unsupported |
| 5. Read/write/irreversible classification | Effect supplied at registration; runtime shows destination + arguments before write or irreversible (`SPEC:82–86,200–205`) | Site-declared `read` / `write` / `irreversible`, default `write` (`actions.js:97–99`); model cannot change marks (`index.js:114–119`); irreversible top-site action uses dialog; partner bridge opens window for any non-read (`runner.js:540–564`; `action-transport.js:172,216–224`) | Spec also asks confirmation for `write`; documented non-conformance (`site_actions.md:114–118`; `SKILL.md:216–219`); conformance P4 only fails marked-irreversible violations, unmarked writes WARN |
| 6. Runtime-owned confirmation | Runtime, not model, owns confirmation; executed action, origin, args, request ID, receipt bind to reviewed proposal (`SPEC:421–422`) | `execute` awaits `confirm` on the complete cloned payload; `null` cancels (`actions.js:162–165`); validated presentations memoized per `turnId/componentId` (`engine.js:526–556`); receipts `requestId = invocationId:i` (`actions.js:166–194`) | Binding is logical, not cryptographic; receipts unsigned, page-memory only; site code can replace the dialog callback (`site.js:52–56`) though execution still passes through it |
| 7. Cross-origin action transport | Extension outside minimum profile; actions stay on owning origin with its auth (`SPEC:82–86,264–269`) | MessageChannel bridge `nsdeploy-actions-v1`; client verifies `event.source` + exact `event.origin` (`action-transport.js:83–123`); bridge enforces `callerOrigins`, validates args, dedupes request IDs, one concurrent call, filters `sly_data`, validates output (`:198–242`); reads hidden iframe, writes popup (`:113–119,172,216–218`) | `callerOrigins` matches the embedding page, not the asking site; `"*"` shares reads globally (`linking.md:77–80,105–114`); timeouts 10 s/15 s/180 s; timeout/closure = “outcome unknown” with no idempotency guarantee; popup/framing/CSP/sandbox residuals |
| 8. Private context / `sly_data` | Deny-by-default across sites; fields named; only permitted fields return; never in ordinary request/response text (`SPEC:119–120,253–255,402–408`) | `filterSlyData` implements list/dict/boolean rules; `"*"` is a literal field name; unnamed values never pass (`kernel.js:49–74`; test `:127–134`); `to_downstream`/`allow.sly_data`, `to_upstream`/`from_downstream` (`runner.js:669–685`; `engine.js:453–457`); no model request holds sly_data; trace values redacted (`engine.js:664`; `kernel.js:35–43`) | Request text unfiltered → prompt injection can make the model repeat a secret; action normal results not filtered (`actions.js:178–186`); page-held sly_data readable by any origin script |
| 9. MCP interoperability, credentials | MCP baseline; approve before third-party discovery/call; CORS; auth separate from BYOK; interactive MCP auth needed (`SPEC:122–128,200–201,257–259,326–329,410–412`) | Streamable-HTTP JSON-RPC, protocol `2025-06-18`, initialize/tools-list/tools-call, SSE/progress, session ID, redirects refused (`mcp.js:1–11,24–98`); consent gates cross-origin discovery/calls, same-origin skips (`runner.js:38–53,263–285,596–614`); peer policy per hop (`engine.js:509–519`); headers only from `sly_data.http_headers` (`engine.js:515`; `mcp.js:9`) | No OAuth/browser credential acquisition, refresh, or endpoint-scoped store; cached clients keep first headers (`engine.js:512–518`); no WebMCP; static `agent_mcp` facade declared unavailable |
| 10. BYOK / publisher-funded inference | Key browser-only, only to selected router, never in URLs/manifests/prompts/args/traces/analytics/peers; peer inherits caller router; deletable profiles (`SPEC:345–377`) | Origin-scoped `localStorage`, `sessionStorage` setup, loopback-only host cookie 180 d `Path=/` (`byok.js:1–21,109–113,170–197`); key only as `Authorization` to chosen router (`llm.js:52–63,75–76,120–123`); peers use caller router (`engine.js:104–109,274–282`); publisher `base_url` gets no key; build rejects `byok_router == base_url` | No isolation from other JS on the origin; loopback cookie readable by local pages; publisher-funded proxy publicly callable and runtime sends no `max_tokens` (`bundle_and_hosting.md:366–380`) |
| 11. Traces, receipts, errors, unknown outcomes | Distinguish HTTP/tool response from verified business outcome; post-write timeout = unknown; never repeat an unknown write; fail closed; observable execution SHOULD (`SPEC:207–210,414–425`) | `TraceBus` spans (compile/model/tool/MCP/remote/REST) with sequence/timestamps/export v1 (`trace.js:1–68`); user-safe execution stream (`execution-stream.js:63–205`); receipts `succeeded` / `cancelled` / `unknown` / `not_started`; throw/timeout → unknown, remaining plan `not_started`, never auto-retried (`actions.js:162–194`); bridge timeout/closure unknown (`action-transport.js:127,137`); discovered HTTP actions `response_received`/`businessOutcome:"unverified"` (`discovered-actions.js:123–124`); provider errors summarized and key-stripped (`llm.js:133–149`) | Receipts/traces in-memory, unsigned, lost on reload; model may retry unless instructed (`network.hocon:57–58`); failed partner call can display as done (`linking.md:341–342`) |
| 12. Browser lifecycle / ephemeral execution | Tab-scoped for page lifetime; scheduled/background/durable work needs a hosted runtime (`SPEC:55–61`) | Runtime in page; history cap 24 messages; sly_data and consent memory-only; persisted state is BYOK profiles + link bindings (`engine.js:123–132,614–620`); coded tools in module Worker, CSP-enforced no network/eval, 15 s timeout (`sandbox-worker.js:1–44,66–75`; `sandbox.js:19–34,66`) | No durable tasks/background execution/receipts after reload; partner fetches have no timeout; no offline/service-worker execution |
| 13. Security and conformance | Peer definitions untrusted; coded tools only in isolated Worker with SRI; explicit-destination consent; fail closed; private context by exception; user-owned writes; observable execution (`SPEC:379–425`) | `check_site.mjs` Stage-1 hackathon gate, 28 checks from `criteria.mjs:39–236`: HTTPS, CORS, manifest fields, network parse/data-only/agents/front/instructions/references/grounding/private-context/coded-tool bundle/secret scan, page P1–P6 (network runs, real model, grounded capability, irreversible confirmation, partner consent, key egress); deliberately relaxed readings (`network_rules.mjs:10–19,480–482`; `conformance/README.md:1–20,411–452`); SRI-verified coded tools, no imports, CSP required (`sandbox.js:102–129`; `sandbox-worker.js:69–75`); Trusted Types supported | P4 relaxed and P5 warn-only (`criteria.mjs:215–228`); does not exercise cross-site action transport, MCP auth, end-to-end sly_data absence, or BYOK absence at peers; no full-spec conformance suite |

---

## 5. Existing Studio mechanisms to reuse (do not rebuild)

**API and contract authorities**

- `sdk/` operation registration and fail-fast (`sdk/sdk.go:109–119,239–266`); `spec/` types and validator (`spec/types.go:84–110,327–369`; `spec/validate.go:311–343`); `wireschema` derivation/compatibility (`wireschema/wireschema.go:100–128,357–439`).
- Contract-generation inputs that already exist: `tools/register.go` (`Manifest`/`InputSchema`, single schema source), `mcp/contract.go` + `mcp/framework.go` schema tables, `admit.DeriveContract` (`admit/derived.go:168–202`), `spec.CapabilitiesSection`, `skills/catalog` metadata, and runtime `grants.ListTenantCapabilities`.
- Admission: `admit.CheckEx` pipeline, `v3rules`, `classbind`, `policy`, `verify`, `digest`; release/hermetic gates (`scripts/release/gates.sh`, `scripts/ci/hermetic-gate.sh`).

**Authorization and identity**

- `kernel/authz` default-deny `Check`/`CheckTx`; `grants/` lifecycle + `capability_grants` RLS; `runtime/fx` per-attempt authorization transaction (ADR-0021); `runtime/internal/tenantctx` + `t1/identity`; MCP key-class gates; RLS policies in `store/migrations/`.

**Durable execution and operations**

- `t1/durable` + River delivery; `runtime/execb` Job/Batch/Flow; SG-1 step markers + split-commit (ADR-0020); K6 idempotency, K5 journal, K8 receipts, K4 audit; `runtime/fx` UNKNOWN reconcile-or-hold; `flowtranslate`; `kernel/retry` (K7).

**Approvals**

- `approve/` owner ceremony (spec/bundle/admission/test digests, WebAuthn presence, hostile-display tests); `runtime/execb` Flow approvals (subject id + revision + digest, `FOR SHARE` revalidation, apply-time re-check). MCP cannot complete approvals.

**Evidence and observability**

- K8 receipts, K4 hash-chained audit, journal attempts, `receipts/` detail allowlist, `secretspan` redaction, `testrun` evidence labelling.

**Budgets and limits**

- `orch_budgets` + atomic `TryConsume`; `runtime/fx` provider rate/concurrency limiter; K7 retry budgets; `minirun` tick/batch bounds; MCP `budget_status` read-only tool.

**Verification infrastructure**

- `internal/testlifecycle`, `testdb`, `testrunner`, `testrun`, `dbenv`, the Docker PG18 local lane and the narrow Neon lane.

**Agentic Web ideas to reuse, adapt or reject (design-level only)**

- **Reuse as design:** bounded JSON Schema subset validated at every stage; effect declared by the site definition, never the model; runtime-owned confirmation bound to the reviewed payload; explicit `unknown` outcome with no auto-retry; deny-by-default, named-field private context; per-hop peer-policy recheck; minimal retention; coded tools in a CSP-isolated worker with SRI.
- **Adapt:** browser consent → durable, principal/revision-bound Studio approvals; page-memory receipts → K8/K4 durable evidence; per-origin in-memory consent → durable grants; browser `sly_data` → server-enforced typed projections; page request IDs → persistent idempotency keys.
- **Reject as authority:** consent, CORS, origin allowlists or JSON Schema as authorization; ephemeral receipts as accountability; BYOK `localStorage` for business/provider credentials; browser-only execution for durable business work.

