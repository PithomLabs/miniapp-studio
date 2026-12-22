# Miniapp Studio v0.2.4 — Implementation Plan

**Status:** PLAN (planning only; no code or infrastructure modified)
**Date:** 2026-12-22
**Inputs read:** `plans/prompt.md`, `plans/faq.md` (this workspace); Studio v0.2.3 tree; Oz repository; QM repository (read-only).

## 0. Evidence base and method

| Item | Recorded value |
|---|---|
| Studio release baseline | Tag `v0.2.3` = `754ed6a` (merge to `main`); release branch head `5cd9365`; release-input commit `e18bd02` |
| Framework contract | `framework-contract/v0.2.3.json` (digest `sha256:db4bf226…`) |
| Module family | Root `v0.2.3`, `kernel/v0.2.3`, `runtime/v0.2.3`, `sdk/v0.2.3`, `t1/v0.2.3` (`modules.lock`) |
| Toolchain / substrate | Go 1.27.3, PostgreSQL 18 only, Fly Machines + Fly Sprites, Neon |
| Miniapps pin | `PithomLabs/miniapps` @ `fed0cc0c…` (`.miniapps-pin`) |
| Oz | `github.com/PithomLabs/oz` @ `7d128d4`, pins `miniapp-studio v0.2.3` and `miniapp v0.1.0` |
| QM | `/home/chaschel/Documents/go/qm-main`, TypeScript/Node monorepo (~188k LOC `src/`), pattern source only |

**Register sources (authoritative, in order):** `docs/release-v0.2.3.md` "Known limitations", `framework-contract/v0.2.3.json` `deferred`, and the 18-item residual register `plans/agent-ready-durable-miniapps/phase5-evidence-index.md` §3 (R-1…R-18).

**Labels used:** **VERIFIED** (executed evidence), **PARTIAL** (mechanism exists, required property missing), **DEFERRED** (owner/scope decision), **NOT RUN** (never claimed as PASS), **DECISION** (owner approval required).

---

## 1. Verified v0.2.3 baseline and evidence-backed gap register

### 1.1 Baseline facts

- Five Go modules / 80 packages: root 34, `kernel` 13, `t1` 16, `sdk` 2, `runtime` 15.
- Canonical mechanisms and their owners: API v3 (`sdk/`, `runtime/`, `t1/`), `grants` (`grants/`), `fx` (`runtime/fx`), durable runtime (`runtime/execb` + `t1/durable` + `t1/river`), broker (`broker/`), receipts (`receipts/` + `kernel/receipts`), kernel K1–K8 (`kernel/`).
- Aggregate gates: `task framework:check` (frozen release gate), `task release:gates:hermetic` (15 gates), `task release:gates:db`, `task dev:test` (Docker PG18). There is no `task gate`.
- Workflow role/target admission exists (`admit/roletarget.go`: `2a→sprite`, `2b→machine`, isolated tasks, `local` dev-only). Package-level role declaration does not exist.
- No hosted acceptance was executed for v0.2.3 (`R-15`, NOT RUN).

### 1.2 Gap register

| # | Gap (prompt §2) | Register | Verified status | v0.2.4 disposition |
|---|---|---|---|---|
| 1 | `fx.Budgets` host binding/enforcement | R-1 | **PARTIAL.** Reserve/settle/release and UNKNOWN-hold implemented and PG18-tested (`runtime/fx/fx.go:820-906`, `broker/budget.go`). `execb.BindBudgets` has **zero non-test callers**; activation ratchet guards new hosts (`admit/fxbudget_activation_test.go`). | **CLOSE** (V24-P1-01) via canonical host helper, a reference host in `templates/` + pinned Miniapps, admission ratchet made final, exhaustion-before-send proof. |
| 2 | Class A approval activation | R-4 | **PARTIAL.** `execa.ReferenceApprovalPolicy` validates in-tx (`runtime/execa/approval.go`); only a test binds it. Class D Flow approvals remain authoritative. | **CLOSE** (V24-P1-03): bind the policy in the reference host; admission requires approval or Class D for consequential Class A; negative tests. |
| 3 | Broker integration, custody, RG-1 | R-5, R-6 | **PARTIAL.** Broker library complete (KEK AEAD, mint/consume/revoke, budgets); no host constructs it; `NewBrokerMinter` has only test callers. Workflow role/target matrix exists; package-level role declaration deferred. | **CLOSE broker wiring** (V24-P1-04). **DECIDE RG-1** (OD-24-04): role declaration is a public-contract change; default is documented deferral with the workflow matrix as the enforced layer. |
| 4 | Audit/receipt integrity, tamper-evident chaining | R-3, R-18 | **PARTIAL.** `verify-receipts` detects unilateral tampering; kernel audit is append-only but **has no hash chain**; the old Studio chain died with `store/`. | **DECIDE** (OD-24-02). Options in §5.4; default is a non-kernel receipts-chain + external checkpoint proposal under Growth Gate, not a kernel edit. |
| 5 | Authenticated ingress attribution vs asserted `created_by` | R-14 adjacent (no dedicated ID) | **PARTIAL.** `grants` requires `created_by` but calls it **asserted**, never authenticated (`grants/grant.go:238-241`); receipts record `AuthorityAsserted`. | **CLOSE/NARROW** (V24-P1-05): add an authenticated-actor adapter contract and authority kind; asserted remains only for dev/operator paths, with an admission guard for production. |
| 6 | Grant expiry enforcement/revalidation | R-7 | **PARTIAL.** `grants.Evaluate` enforces expiry on DB time; `fx` projection (`miniapp_effect_grants`) has **no expiry column** (owner decision PH4-D3: keep at decision layer); per-attempt and Class D apply-time rechecks exist. | **NARROW + DECIDE** (V24-P1-06): first prove whether an expired canonical grant can still authorize through the projection. If yes, OD-24-03 (A: keep documented, B: add projection expiry/revalidation). Do not silently reverse PH4-D3. |
| 7 | Reservation settlement/reconciliation after crash/UNKNOWN | R-2 | **PARTIAL.** Holds are conservative and never overspend; **no settle/release CLI**, and no path settles a retained reservation when an UNKNOWN effect is later resolved. | **CLOSE** (V24-P1-02): `studio-op` verbs `budget-reconcile`, `budget-settle`, `budget-release` + `task op:budget-*`, tenant-scoped, audited, exactly-once, refusing mismatched evidence. |
| 8 | Production Role 2a loop + authenticated Sprite→Core transport | not tested | **DEFERRED/OPEN.** No agent loop exists; `fly.SpriteContract` is lifecycle/turn with fakes only; inbound Sprite URL auth is org-level, not per-turn Core auth. | **CLOSE locally** (V24-P2): a minimal authenticated turn-transport contract + reference Sprite loop, proven end-to-end on PG18 with fakes; hosted proof owner-terminal. |
| 9 | Live Fly/Neon hosted acceptance | R-15 | **NOT RUN** for v0.2.3; historical v0.2.0 logs are not v0.2.3 evidence. | **OWNER-TERMINAL package** (V24-P4-04): Taskfile-driven acceptance matrix and evidence capture; never claimed until run. |

Other material residuals carried into v0.2.4 scope: R-10 (fan-out/recursion refusal), R-11 (reordered-signal test), R-12 (Taskfile-first evidence lanes), R-13 (operator audit best-effort), R-16 (renderer bidi/DEL), R-8/R-9/R-14 (recorded), R-17 (N/A: MCP surface retired).

---

## 2. v0.2.4 objectives, scope and non-goals

### Objectives

- **O1.** Close the production-activation gaps that keep v0.2.3 a library-complete but host-incomplete framework: budgets, reservations, Class A approval, broker minting, attribution.
- **O2.** Complete the Role 2a execution story: authenticated Sprite→Core turn transport, reference agent loop, checkpoint/restore and isolation contract.
- **O3.** Resolve the frozen/owner decisions honestly (audit chaining, grant expiry, RG-1) instead of leaving ambiguous residuals.
- **O4.** Assess the six QM-inspired candidates against the Growth Gate and adopt only those with demonstrated cross-Miniapp need.
- **O5.** Keep Oz independently coherent: contract-first, no silent dependency on unmerged Studio work.
- **O6.** Produce a complete, honestly labelled acceptance package, including the owner-terminal hosted legs.

### Scope (workstreams)

| ID | Workstream | Primary packages |
|---|---|---|
| W1 | Production activation closure | `runtime/fx`, `runtime/execb`, `runtime/execa`, `broker`, `grants`, `receipts`, `cmd/studio`, `runtime/cmd/studio-op` |
| W2 | Role 2a loop and Sprite lifecycle | `runtime/ingress` (+ new channel contract), `fly`, `gateway`, `agentenv`, `deploy` |
| W3 | Integrity/attribution decisions | `kernel` (read-only unless owner approves), `receipts`, `runtime/operator`, `grants` |
| W4 | Growth Gate candidates | `sdk`, `runtime`, `fly`, `t1` (only if approved) |
| W5 | Oz integration | contract artifact, module tags, documentation |
| W6 | Release and hosted acceptance | Taskfiles, `scripts/`, evidence packs |

### Non-goals (hard)

1. No QM Miniapp, no GRC product in Studio; Oz remains the assurance Miniapp.
2. No third Miniapp runtime role; Role 2a stays untrusted, Role 2b stays deterministic authority.
3. No ninth kernel primitive, no second kernel store/adapter, no kernel change without ADR-0010 owner approval.
4. No second authorization (`grants` stays sole), approval, Effect (`fx`), workflow, scheduler, credential or persistence system.
5. No public channel/scope/memory/watch/approval-card primitive without a Growth Gate proposal and owner approval.
4. No business-domain concepts (`Invoice`, `Policy`, `Risk`, …) in Studio core (ADR-0017).
5. No PG19 lane, no DBOS runtime, no new database/queue/engine/provider.
6. No re-litigation of PH4-D3 (grant expiry) without new evidence and an owner decision.
7. No claim that hosted Fly/Neon acceptance ran unless it ran in the owner's terminal.
8. No production deploy, push, tag or release from an agent session.

---

## 3. Proposed framework contracts and package boundaries

Design rule: every contract below names its owning module/package, its public surface, its explicit exclusions, and whether it touches `kernel/`, `t1/` or the v3 contract. **Declarations are never authorization.**

### 3.1 Activation-gap contracts (W1/W2)

| Contract | Owning package/module | Minimal surface | Exclusions / forbidden |
|---|---|---|---|
| Budget host binding | `runtime/execb` + `runtime/fx` (runtime module) | `Host.BindBudgets` remains the seam; add a canonical helper used by hosts and an admission ratchet; no new ledger | Must not read `orch_budgets`, must not bypass `broker.Reserve`; no client-side limit |
| Reservation reconciliation | `broker` (state machine) + `runtime/operator`/`studio-op` (verbs) | `ListRetained`, `Reconcile(reservationID, evidence)`, `Settle`, `Release`; audit receipts | No blind settle; no cross-tenant lookup; no second budget table |
| Class A approval activation | `runtime/execa` | Existing `ApprovalPolicy`; host binding only | No new approval engine; Execb Flow remains Class D authority |
| Broker minter wiring | `runtime/fx` + `broker` | Existing `NewBrokerMinter`, `CredentialBinding` | Raw refresh/access tokens never leave broker/fx; no token at rest in logs |
| Authenticated actor | `grants` + `receipts` | `Actor{ID, AuthorityKind}` with `authenticated` when a verifier is bound; asserted retained for dev/operator | A caller-supplied string is never labelled authenticated; no new identity store |
| Role 2a turn transport | `runtime/ingress` + a new `runtime/agentchannel` (runtime module) | Verify turn token (audience, expiry, replay), map principal, resolve tenant, carry provenance/auth strength, deliver approval decisions | No DB handle or provider credential in Role 2a; no second authz; `grants` decides |

### 3.2 Growth Gate candidate contracts (W4)

| Candidate | Proposed owner | Verdict for v0.2.4 | Reason |
|---|---|---|---|
| Scope/context | `sdk` (pure value) + `runtime/ingress` (construction) | **DEFER** (design spike only) | The need is real (Oz `oz_scopes`, Role 2a audience), but a public scope can drift into a second authorization system. Requires two-Miniapp evidence, no authorization methods, and Growth Gate approval. |
| Channel adapter contract | `runtime/agentchannel` → later public contract | **ADAPT after Role 2a** | Build the Sprite channel as the first concrete adapter; extract the generic contract only when a second adapter (Slack/API/CLI/MCP) consumes it. |
| Sprite lifecycle | `fly` (root module) | **PROPOSE** | Existing `fly.Lifecycle`/`SpriteContract` need checkpoint/restore/fork capabilities and post-restore isolation verification for Role 2a. Extend, do not replace. |
| Watch triggers | none | **REJECT for v0.2.4** | No cross-Miniapp evidence; a watch is expressible today as a Class D Flow with a timer wait, condition step and signal. A helper needs two Miniapps first. |
| Memory revisions | none | **REJECT for v0.2.4** | Assistant-shaped only; QM itself does not ship the append-only revision store (doc-only design); disclosure/provenance is application-specific. |
| Approval-card convention | docs + `runtime/operator` metadata | **DEFER UI; document convention** | Studio has no UI surface. The durable record + decision continuation already exist; a card is a projection. No second mechanism will be added. |

### 3.3 Package-boundary rules

- All new runtime behavior lives in the **runtime module**; pure types may live in the stdlib-only `sdk`; Sprite/provider behavior lives in `fly`; no new root→`kernel`/`t1` imports.
- `kernel/` and `t1/` are untouched unless an owner-approved ADR-0010 decision says otherwise (the plan assumes no).
- Any new public API is additive and versioned (`v0.2.4` manifest); no breaking change to API v3.

---

## 4. Growth Gate candidates and reuse justification

Every proposal uses `docs/architecture/growth-gate-template.md` (8 criteria + approval path). No candidate is authorized by this plan.

| ID | Candidate | Cross-Miniapp evidence | Security analysis required | Recommendation |
|---|---|---|---|---|
| GG-24-1 | Sprite checkpoint/restore/fork + isolation in `fly` | Role 2a (Oz, assistant-shaped Miniapps) + existing `fly` contract consumers | Credential/label/network/permission inheritance after restore; tenant separation; turn fencing | **Submit in v0.2.4** (owner approval gate) |
| GG-24-2 | Minimal scope/context value | Oz scopes; Role 2a audience; QM scope algebra | Must be provably non-authoritative; no policy methods; no tenant minting outside ingress | **Draft only**; implement only if two Miniapps confirm and owner approves |
| GG-24-3 | Channel adapter contract (auth, principal, tenant, audience, provenance, idempotency, strength, approval delivery) | Oz's own ingress/Slack; Role 2a transport | Route actor injection, replay, audience confusion, tenant spoofing | **Design spike after Role 2a**; no public primitive in v0.2.4 |
| GG-24-4 | Watch trigger | none demonstrated | Fire-key idempotency, authority recheck, untrusted output envelope | **Reject now**; revisit with two Miniapps |
| GG-24-5 | Memory revisions | none demonstrated | Cross-scope disclosure, provenance, retention | **Reject now** |
| GG-24-6 | Approval-card convention | Oz Slack approvals; QM cards | Card must never own the decision; stale/replayed card detection | **Document convention only**; no code |

Explicit rejection statement: QM is a TypeScript product with Slack-first UX, its own scope taxonomy, and product semantics; Studio extracts *patterns*, never QM code or product behavior. The only QM pattern with immediate, grounded need is the Sprite/sandbox lifecycle boundary, because Role 2a already exists as a Studio role.

---

## 5. Security, lifecycle, compatibility and migration analysis

### 5.1 Trust boundaries (deltas)

| Crossing | Control | Residual |
|---|---|---|
| Sprite (untrusted) → Core | Turn token: audience, expiry, replay dedupe, principal mapping, grants decision; Sprite holds no DB/provider credential | Token custody in Sprite memory; hosted egress policy |
| Host → `fx` budget | Broker-backed `BudgetAuthority`; reserve before send; fail closed without cap | Unmetered provider cost (R-9) |
| Approval decision → apply | Durable record + one-time consume + apply-time subject/grant recheck | Check-then-act revocation window (documented) |
| Caller → `created_by` | Authority kind explicit; authenticated only with verifier | No verifier ⇒ still asserted |
| Checkpoint restore | Post-restore credential/label/network/permission verification; refuse on unknown health | Provider support varies; fork may be unsupported |
| Watch/memory (if ever) | Would reuse grants, tenant context, provenance; no new authority | Rejected for now |

### 5.2 Lifecycle

- **Effect:** reserve → send → settle (applied) / release (confirmed no-send) / hold (UNKNOWN); operator reconcile only with evidence. No blind retry.
- **Approval:** bind → park → deliver → accept (immutable) → apply-time revalidate → one-time consume. Class A and Flow share invariants; one mechanism.
- **Sprite:** provision → wake → connect → turn (fenced) → checkpoint → sleep/destroy; restore/fork is a new gated transition with post-condition verification.
- **Durable Flow:** unchanged; watch stays a Flow expression, not a second engine.
- **Versioning:** workflow/capability mismatch holds; adoption audited.

### 5.3 Compatibility and versioning

- Framework contract becomes `v0.2.4` with a new manifest digest; `v0.2.3.json` is preserved history.
- Five module tags move together (`v0.2.4`, `kernel/v0.2.4`, `runtime/v0.2.4`, `sdk/v0.2.4`, `t1/v0.2.4`) only if each module actually changed; `modules.lock` is regenerated, never hand-edited.
- Admission tightening follows `admit.ClassifyTightening`: new budget/approval rules start `warn`, then `block-new` after the reference hosts pass; no silent grandfathering.
- Count-pinned suites (`kernel:test`, `t1:test`, `runtime:test`, `sdk:test`) and the exact skip allowlist must be updated with every added test/skip; new skips fail until classified.

### 5.4 Owner decisions embedded in this plan

| Decision | Options | Recommendation |
|---|---|---|
| Audit tamper-evidence | A no change + document; B receipts-layer hash chain; C kernel K4 chain (frozen); D external signed checkpoint | **B + D** now, **C only if owner reopens kernel** |
| Grant expiry | A keep decision-layer (PH4-D3); B projection expiry/revalidation | Run the discriminating test first; B only if it proves a real bypass |
| RG-1 role declaration | A defer (workflow matrix stays); B manifest role field; C package designation | **A** for v0.2.4; B/C need Growth Gate |
| Growth Gate slate | GG-24-1 only / + GG-24-2 / all | **GG-24-1** now; GG-24-2 draft |
| Hosted acceptance | Authorize owner-terminal run or leave NOT RUN | Owner |

### 5.5 Migration

- Additive DB migrations only in non-frozen packages: `runtime/execa` (Class A host activation needs none new), `broker` (none expected), `grants`/`receipts` only if the authenticated-actor change requires columns (prefer none: authority kind is a receipt detail).
- If grant expiry option B is approved: one `runtime/fx` migration adding `expires_at` to the projection + backfill from canonical grants + a bounded compatibility window.
- If audit option B/D is approved: `receipts` chain columns or a checkpoint artifact table; no kernel migration.
- Deprecations follow the legacy-shim pattern (deprecate → admission rule → removal at a version boundary).

### 5.6 Rollback

Every change is feature-gated by admission class or configuration. Rollback = revert the host binding and set the rule to `warn`; reservations remain conservative; no business Effect is auto-compensated. The release artifact, config, policy and migrations roll back together (`deploy.Rollout` discipline).

---

## 6. Taskfile-first implementation and verification inventory

Every repeatable operation ships as `scripts/<area>/*.sh` behind a Taskfile target; evidence is self-capturing `<stem>-vN.log` under `plans/evidence/v0-2-4/<work-unit>/`.

### 6.1 Existing targets to reuse

`framework:check`, `release:gates:hermetic`, `release:gates:db`, `dev:test`, `dev:test:neon`, `dev:check`, `dev:admit:check`, `dev:admit:consistency`, `dev:conformance:agent[:db]`, `dev:conformance:runtime:db`, `kernel:test[:db]`, `runtime:test[:db]`, `t1:test[:db]`, `sdk:test`, `policy:check`, `skills:check`, `op:*` (`report`, `verify-receipts`, `list-held`, `resolve`, `redrive`, `cancel`, `contract-check`, `contract-diff`), `g6:*`, `live:*`, `release:modules-lock[:verify]`, `release:frozen-diff`.

### 6.2 New targets

| Target | Script | Purpose | Gate |
|---|---|---|---|
| `dev:budget:activation` | `scripts/runtime/budget-activation.sh` | Prove a provider host binds `fx.Budgets`; exhaustion holds before send | `framework:check` |
| `op:budget-reconcile` / `op:budget-settle` / `op:budget-release` | `scripts/op/budget-reconcile.sh` | List retained reservations, settle/release with evidence, audit | `release:gates:hermetic` |
| `dev:classa:approval` | `scripts/runtime/classa-approval.sh` | Class A approval host activation + negative cases | `framework:check` |
| `dev:broker:integration` | `scripts/broker/integration.sh` | Broker minter through `fx` credential path; no plaintext at rest/logs | `framework:check` |
| `dev:attribution:check` | `scripts/grants/attribution.sh` | Authority kind asserted vs authenticated; production guard | `framework:check` |
| `dev:grant:revalidate` | `scripts/grants/revalidate.sh` | Discriminating expired-projection test | `framework:check` |
| `runtime:agentchannel:test[:db]` | `scripts/runtime/agentchannel.sh` | Turn token verify/replay/audience + Core mapping | `framework:check` |
| `fly:sprite:lifecycle` | `scripts/fly/sprite-lifecycle.sh` | Checkpoint/restore/fork capability + isolation post-conditions | `framework:check` |
| `dev:role2a:loop` | `scripts/runtime/role2a-loop.sh` | Reference Sprite loop against fake Core | `framework:check` |
| `g6:role2a:acceptance`, `g6:broker:acceptance` | existing `scripts/g6/*` | Hosted proofs | owner terminal |
| `live:v024:acceptance` | `scripts/live/v024-acceptance.sh` | Consolidated hosted matrix | owner terminal |
| `growth:check` | `scripts/policy/growth-check.sh` | Growth Gate proposals complete and not self-approved | `policy:check` |

### 6.3 Hygiene fixes (Phase 0, small but real)

- `Taskfile.t1.yml`: `t1:test:db:neon` calls missing `scripts/mompop/neon-t1.sh` → fix or remove.
- `Taskfile.op.yml`: mixed `dir: runtime` with `./runtime/cmd/studio-op` and `./cmd/studio-op` paths → one correct form.
- `.github/workflows/policy.yml`: stale `server/`, `store/`, `miniapps/` paths.
- `AGENTS_FRAMEWORK.md` §5.2 cites nonexistent `task t1:check`.
- `docs/v0.1/gates.md` references retired `task release:gates` / `task mompop:test`.
- `admit.HasGoFiles` masks walk errors as "no Go files" (N3) → propagate errors + regression test.
- Reconcile the Docker-PG18 vs Neon-first wording across `README.md`, `AGENTS.md` and `docs/dev-contract.md` against actual Taskfile behavior.

---

## 7. Test matrices

Legend: **E** existing coverage to retain, **N** new v0.2.4 row. Every row needs a Taskfile log with command, exit code, SHA and honest PASS/FAIL/SKIP.

### 7.1 Unit / hermetic

| ID | Invariant | Test | Expected |
|---|---|---|---|
| V24-U01 | Nil budget checker never silently passes when a host is provider-calling | `admit` activation ratchet + `runtime/fx` unit | Unbound host rejected; bound host arms gate |
| V24-U02 | `created_by` authority kind cannot lie | `grants`/`receipts` unit | Asserted never labelled authenticated; verifier-bound path is |
| V24-U03 | Reservation state machine is exactly-once and tenant-scoped | `broker/budget_test.go` | Double settle/release refused; cross-tenant refused |
| V24-U04 | Class A approval policy rejects wrong principal/subject/digest/revision/expired/used | `runtime/execa/approval_test.go` | Denied with zero mutation |
| V24-U05 | Turn token: audience, expiry, replay | `runtime/agentchannel` unit | Each negative refused |
| V24-U06 | Checkpoint/fork capabilities are explicit | `fly` unit | Unsupported returns typed refusal; supported verifies post-conditions |
| V24-U07 | Scope value (if approved) has no authorization methods | `sdk` unit/structural | No policy/grant/DB imports |
| V24-U08 | Watch/memory/approval-card add no authority | Structural test | No new runtime path in v0.2.4 |

### 7.2 Integration (Docker PG18)

| ID | Invariant | Test | Expected |
|---|---|---|---|
| V24-I01 | Exhausted budget holds before provider send | `runtime/fx/budget_test.go` + host binding | Zero provider calls |
| V24-I02 | UNKNOWN retains reservation; resolved effect reconciles | broker + fx + operator | Settle only on confirmed apply; release only on confirmed no-send |
| V24-I03 | Class A approval consumed once in-tx | `runtime/execa` | Happy path once; all negatives mutate nothing |
| V24-I04 | Broker mint/consume end-to-end | `runtime/fx/credential_test.go` + broker | No plaintext token at rest/in logs |
| V24-I05 | Authenticated actor persisted and receipted | grants + receipts | Authority kind correct |
| V24-I06 | Expired canonical grant cannot authorize attempt | fx + grants | Denied, or documented if projection cannot see expiry |
| V24-I07 | Sprite turn maps to trusted Core identity | agentchannel + ingress + grants | No body-supplied tenant; denial without grant |
| V24-I08 | Restore/fork isolation | fly + fakes | Stale credentials/labels/network/permissions refused |

### 7.3 Adversarial

| ID | Attack | Expected |
|---|---|---|
| V24-A01 | Forged/expired/replayed turn token | Refused before Core work |
| V24-A02 | Cross-tenant reservation reconcile | Refused, zero rows touched |
| V24-A03 | Budget cap row deleted | Fail closed, no send |
| V24-A04 | UI/model tries to create/approve an approval | No path exists |
| V24-A05 | Restore inherits old credential or permissive network | Refused and reported |
| V24-A06 | Wrong KEK generation / superseded credential | Typed refusal, no mint |
| V24-A07 | Caller-supplied `created_by` claims authentication | Labelled asserted; production guard refuses |
| V24-A08 | Prompt-injected Sprite output tries to reclassify effect/tenant | Inert; Core decisions unchanged |

### 7.4 Concurrency / crash

| ID | Scenario | Expected |
|---|---|---|
| V24-C01 | Concurrent reserves at the cap | Never oversubscribe |
| V24-C02 | Crash between reserve and send | Reservation retained; reconcile with evidence |
| V24-C03 | Concurrent settle/release | Exactly one wins |
| V24-C04 | Concurrent approval consume | One winner, others denied |
| V24-C05 | Concurrent turn vs checkpoint/restore | Fencing refuses stale turn |
| V24-C06 | Duplicate/reordered Sprite turn delivery | Idempotent convergence; no double effect |

### 7.5 Hosted acceptance (owner terminal; NOT RUN until executed)

| ID | Leg | Evidence |
|---|---|---|
| V24-H01 | Neon PG18 migrations and RLS for changed schemas | `dev:test:neon` log |
| V24-H02 | Fly Sprite lifecycle, checkpoint/restore, isolation | `g6:*` / `live:*` log |
| V24-H03 | Role 2a loop against hosted Core | `live:v024:acceptance` |
| V24-H04 | Broker KEK custody and lease mint in deployment | owner log |
| V24-H05 | Oz on v0.2.4 (after pin bump) | Oz gate + Studio contract check |
| V24-H06 | Restore drill | `g6:restore-drill` |

---

## 8. Phased implementation roadmap

| Phase | Cards | Depends | Exit criteria | Evidence |
|---|---|---|---|---|
| **P0 Baseline & governance** | P0-01 re-verify baseline (`framework:check`); P0-02 hygiene fixes §6.3; P0-03 Growth Gate intake (GG-24-1/2); P0-04 owner decision pack; P0-05 docs reconciliation | none | Clean tree, green baseline, decisions recorded | Baseline log, decision records |
| **P1 Production activation** | P1-01 budget host binding; P1-02 reservation reconcile; P1-03 Class A activation; P1-04 broker minter; P1-05 authenticated attribution; P1-06 grant-expiry discriminating test; P1-07 conformance + task lanes | P0 | All PG18 rows green; no provider-calling host passes unbound; reconcile CLI audited | `plans/evidence/v0-2-4/activation/` |
| **P2 Role 2a & Sprite lifecycle** | P2-01 turn transport contract; P2-02 Core verifier + grants mapping; P2-03 reference Sprite loop; P2-04 checkpoint/restore/fork + isolation; P2-05 adversarial/concurrency; P2-06 hosted proof package | P1-05, P0-03 | Local end-to-end turn with fake Sprite; no DB/provider creds in 2a; hosted legs NOT RUN | `plans/evidence/v0-2-4/role2a/` |
| **P3 Extraction candidates** | P3-01 scope spike; P3-02 channel design note; P3-03 watch/memory/approval-card dispositions; P3-04 Growth Gate proposals; P3-05 implement only approved | P0-03, P2 (for channel) | Every candidate has an explicit verdict; no unapproved primitive | Growth Gate proposals |
| **P4 Oz integration & release** | P4-01 finalize Oz matrix; P4-02 contract-first integration check; P4-03 release-candidate gates; P4-04 live acceptance (owner); P4-05 v0.2.4 release/tags/manifest; P4-06 Oz pin-bump plan | P1–P3 | `framework:check` + hermetic + DB green; hosted honestly labelled; Oz pin plan recorded | Release evidence pack |

Critical path: P0-01 → P0-04 → P1-01 → P1-02 → P1-05 → P2-01 → P2-02 → P2-03 → P4-03 → P4-05.
P1 and P3 can run in parallel after P0. P2 depends on P1-05 and GG-24-1 approval. P4 depends on all.

---

## 9. Oz integration and release sequencing

### 9.1 Dependency matrix (condensed)

| Capability | Studio v0.2.3 | v0.2.4 candidate | Oz responsibility | Gate |
|---|---|---|---|---|
| Grants lifecycle/evaluation | Released, used | semantic-only changes | role→grant mapping, catalog, SoD | Growth Gate only for group grants |
| Tenant tx context (`pgutil`) | Released, used | scope candidate | Oz RLS policies, composite FKs | - |
| Approval record authority | Released, used | Class A/Flow assessment | exact-action binding, strength, business linkage | G2 |
| `fx` Effects | Released, unused by Oz | budget/settlement closure | risk classification, integrations | G1, G9 |
| Receipts/audit integrity | Released, unused | hash-chain decision | business evidence append-only | G4 |
| Broker custody | Released, unused | broker integration | never give 2a secrets | G3, G10 |
| Role 2a Sprite runtime | `fly` present, unused | Sprite lifecycle + transport | workload identity, narrow Core endpoint, planner | G7 |
| Channel adapter | No contract | design only | Slack/API/CLI/MCP adapters | Growth Gate |
| Scope primitive | None | draft only | `oz_scopes`, object namespace | Growth Gate |
| Watch / memory / approval card | None | rejected/deferred | app-specific | Growth Gate |
| Live hosted proof | NOT RUN | planned | deployment Taskfiles | G6, owner |

Oz today imports only `grants`, `pgutil`, `dbenv` and `miniapp/approvals`; its plans assume API v3, `fx`, Flow approvals, receipts and broker. The matrix must be re-checked at each Studio release.

### 9.2 Release sequencing

1. **During v0.2.4 development:** Oz stays pinned to Studio `v0.2.3`. No Oz branch consumes an unmerged Studio commit.
2. **Contract-first:** Studio publishes the v0.2.4 contract artifact (`studio contract emit/verify`) and module tags. Oz diffs its assumed capabilities against the artifact (`op:contract-diff` pattern) before bumping.
3. **After `v0.2.4` tag only:** Oz bumps `miniapp-studio` to `v0.2.4`; new admission rules are consumed via the declared tightening class. If a primitive is optional, Oz adopts it incrementally.
4. **Before the bump, Oz must resolve or record:** the `miniapp v0.1.0` skew (owner decision), direct SQL into `studio.operators`/`studio.workload_bindings`, hard-coded `app.tenant_id`/`studio_app`, migration-lineage discovery assumptions, and the FK-less approval reference.
5. **Concurrency:** Oz application work (GRC domain, identity, access, evidence, Slack) proceeds independently against v0.2.3. Studio's W1/W2/W4 proceed in parallel. Only the integration step is serialized on the v0.2.4 release.

---

## 10. Risks, structural blockers and owner decisions

### Genuine structural blockers

1. **No in-repo production host by design.** Studio is a framework; Miniapps are hosts. "Host activation" can only be demonstrated by a reference host/template and the pinned Miniapps checkout, not by a Studio binary. If the owner requires a specific production host, that is a Miniapp decision outside this repo.
2. **Kernel is frozen (ADR-0010).** Tamper-evident kernel audit chaining cannot be implemented without an explicit owner decision; the non-kernel alternatives have a narrower guarantee.
3. **`t1/` catalogue is locked.** Watch triggers cannot become a new `t1` package without a catalogue/Growth Gate change; the plan therefore expresses watch through existing durable Flow primitives.
4. **Hosted acceptance is owner-terminal.** No agent session can close V24-H01..H06.
5. **Growth Gate approvals.** The scope/channel/other candidates cannot be implemented without owner approval; the plan deliberately does not assume them.

### Risk table

| Risk | Impact | Mitigation |
|---|---|---|
| Activation work grows a second authority | Architecture violation | Reuse `fx`, broker, grants, Execb approvals; explicit exclusions; structural tests |
| Scope/channel extraction becomes a second authz or ingress | Security | No policy methods; grants decides; Growth Gate; negative tests |
| Sprite restore inherits stale permissions | High | Post-restore verification; refuse on unknown; tenant separation tests |
| Reservation reconcile settles wrongly | Financial/audit | Evidence-required settle; exactly-once; tenant-scoped; audit |
| Audit-chain decision overreaches | Frozen-layer violation | Owner decision; non-kernel options first |
| Count-pinned suites break | CI churn | Update pins with every test; exact skip allowlist |
| Oz silently depends on unmerged work | Integration break | Contract-first; pin stays v0.2.3; diff gate |
| `miniapp` version skew | Semantic drift | Owner decision before Oz bump |
| Docs contradict code (Docker vs Neon) | Wrong verification claims | Phase 0 reconciliation against actual Taskfiles |
| Hosted legs never run | Release overclaim | Explicit NOT RUN; acceptance package owner-executes |

### Owner decision register

| ID | Decision | Recommendation |
|---|---|---|
| OD-24-01 | Approve v0.2.4 scope (W1–W6) | Approve |
| OD-24-02 | Audit tamper-evidence: A/B/C/D | B+D now; C only if owner reopens kernel |
| OD-24-03 | Grant expiry: keep PH4-D3 or add projection expiry | Decide after V24-I06 evidence |
| OD-24-04 | RG-1 role declaration: defer / manifest role / package designation | Defer for v0.2.4 |
| OD-24-05 | Growth Gate slate: GG-24-1 only / + GG-24-2 | GG-24-1 now; GG-24-2 draft |
| OD-24-06 | Remaining candidates (channel/watch/memory/approval-card) | Reject/defer as in §3.2 |
| OD-24-07 | Authorize hosted acceptance | Owner-terminal only |
| OD-24-08 | Oz pin bump and `miniapp` skew resolution | After v0.2.4 release |
| OD-24-09 | Broker KEK custody for deployed environments | Owner operation |
| OD-24-10 | Release authority for v0.2.4 | Owner |

---

**Summary:** v0.2.4 is a production-activation and Role 2a completion release, not a six-primitive expansion. It closes budgets, reservation reconciliation, Class A activation, broker minting and attribution; builds the authenticated Sprite→Core turn path on the existing `fly` contracts; decides the audit/grant/RG-1 questions honestly; and admits at most one QM-inspired Growth Gate extension (Sprite lifecycle) while rejecting or deferring the rest until cross-Miniapp evidence exists. Oz stays on v0.2.3 until v0.2.4 is tagged and its contract diffed.
