# Phase 5 Integration Report

- Integration branch: `integration/agent-ready-phase5`
- Integration baseline: `origin/main` `aa4ff6131d7887a643954fff96a72c5f2cda5b7b`
- Checkpoint source (immutable): `backup/agent-ready-durable-miniapps` `1e7a8032b735fa74c2e3cf129ac8db0b7153f751`
- Checkpoint base: `87aa301ff2df49338a4fdb3648992487bd4919f5`
- Date: 2026-12-21

## 1. Method

The checkpoint was applied as a **no-commit 3-way cherry-pick** onto current
main, then reconciled path by path. No rebase, no checkpoint rewrite, no
restoration of retired packages.

## 2. Retired paths (main's deletion accepted)

All 19 modify/delete conflicts plus test files added under retired packages
were removed:

- `server/` (audit, intent, projectstate, validate + tests and budget gate)
- `mcp/` (contract, framework, server, skills + tests and budget gate)
- `orch/budgets.go` and its envelope test
- `store/rls_behavior_test.go`
- `cmd/studio/{mcp,toolkit,validatelocal}.go` (+ tests), `cmd/studio/mcp_budget_e2e_test.go`
- `deploy/broker.go`

The Phase 3 MCP-adapter budget dimensions (turns/tool_calls/peer_calls) have
no surviving host on this architecture; the budget guarantees were carried to
the runtime's reservation contract instead (§5).

## 3. Mechanical reconciliation

- **Module paths**: 7 runtime files rewritten from `miniapp-kernel`/`miniapp-t1`
  to `miniapp-studio/kernel`/`miniapp-studio/t1`.
- **Migration number collisions** (both sides added at the same version):
  - `runtime/fx/migrations/000005_request_digest.sql` → `000007`
  - `runtime/fx/migrations/000006_legacy_digest_marker.sql` → `000008`
  - `runtime/execa/migrations/000007_approval_records.sql` → `000008`
  - `runtime/fx/schema.go` and `runtime/execa/schema.go` embed lists updated.
- **Deliberate pins regenerated** after review:
  - `runtime/testdata/exports.txt` (carried-forward public API)
  - `runtime/migrate/manifest.json` (renumbered migrations)
  - `scripts/admit/agent-contract.golden` (framework-tool and skill sections retired)
  - `Taskfile.runtime.yml` countcheck pins `100/297/5`
  - `policy/testdata/inventory-v1.json` (+ `sdk`, `x/tools`)
  - `policy/deps.go` replace allow for the R-7 `sdk` module
- **Kept from main**: root/runtime `go.sum`, `scripts/ci/skip-allowlist.txt`,
  `plans/evidence/test-overhaul/localgate-latest.txt`.

## 4. Semantic adaptations

- `cmd/studio/contract.go`: the MCP framework-tool section and skill-catalog
  metadata were removed (both sources retired). Skills metadata is printed as
  a non-silent notice and re-homes under PH5-03.
- `cmd/studio/contract_agent_test.go`: framework-tool assertions removed;
  tamper fixture re-pointed at a surviving validator entry.
- `admit/provenance_test.go`: Class A fixture now supplies the approved
  runtime policy profile.
- `runtime/fx/rls_test.go`: call updated to the payload-digest signature.
- `deploy/bundle_h1_test.go`: main's version restored; the checkpoint's added
  tests depended on `liveDeployBinding` from the deleted deploy broker.
- `skills/catalog/miniapp.implement.command/SKILL.md`: main's version
  restored; the checkpoint's guidance is re-homed under PH5-03.

## 5. Budget enforcement (Owner requirement)

Main's `studio.broker_budgets` remains the **sole** budget authority. No
second ledger was introduced.

New contract (`broker/budget.go`, migration `000003_budget_reservations`):

- `reserved_minor` on the existing budget row plus
  `broker_budget_reservations` keyed by `(tenant, reservation_id)` with
  `reserved|settled|released` state.
- `broker.Reserve` locks the budget row, fails closed with
  `ErrBudgetUnconfigured` when no cap row exists (no implicit unlimited
  spending), is idempotent per reservation id, and refuses to oversubscribe.
- `broker.Settle` converts a hold to spend exactly once (idempotent;
  `actual <= held`); `broker.Release` returns room on a confirmed no-send.

`fx` integration (`runtime/fx`):

- Reservation id = the FX attempt identity
  `tenant/namespace/op/attempt-N`.
- Reserved before `Cap.Call`; the exact metered `SpendMinor` when known,
  otherwise the whole remaining cap (conservative; documented trade-off).
- Applied → settle; definitively not applied → release; unknown outcome →
  hold retained. A settle/release failure is never silent: the outcome turns
  ambiguous and the hold stays.
- Replay of a confirmed attempt never re-enters the send path, so it never
  reserves or charges again.
- The former post-hoc `RecordSpend` call was removed (no double charge).

Residuals: a crash between reserve and send leaves a hold until an operator
reconciles (no settle/release CLI yet); reconciliation does not yet settle
retained holds; the provider cost for unmetered sends is not observable, the
same limit main had. Credentialed reconcile traffic is read-only and stays
outside the reservation contract (no spend is recorded for it).

## 6. Verification

- Root module hermetic suite: PASS.
- Runtime module hermetic suite: PASS.
- `task dev:admit:check`: PASS.
- `task policy:check`: PASS.
- `task runtime:test` (curated pins): PASS.
- Full hermetic release gate: **ALL GREEN** on the committed tree
  (`f2f1d27`): fmt, vet, build, unit-root, race-kernel, race-t1, runtime-unit,
  receipts, policy, scripts, admit, admit-check, catalogue-lock, frozen-diff,
  deploy at `plans/evidence/agent-ready-durable-miniapps/gates-20261221T121056Z.log`.
  Commits: integration `3d8ff40`, review remediation `a5df124`, re-pin
  `f2f1d27`, retry-test fix `9b44b90`. Final gate run at `9b44b90`: ALL GREEN,
  `plans/evidence/agent-ready-durable-miniapps/gates-20261221T123026Z.log`.
- Docker PG18 runtime suite: **PASS** on the final commit
  (`ph5-integration-runtime-db-v3.log`; v2's harness capture was truncated).
- Root PG18 database lane (`task release:gates:db`): **PASS** 282 pass / 0 fail /
  3 owner-only T2 skips, proof
  `plans/evidence/agent-ready-durable-miniapps/localgate-20261221T122609Z-p1678941`.
  Earlier proofs were taken on the uncommitted worktree; this post-remediation
  rerun on the committed tree is the binding evidence.

## 7. Capabilities not carried (semantics changed)

- **MCP adapter and framework-tool contract sections**: retired with `mcp/`.
  The agent contract now contains Miniapp operations, provider
  capabilities and validators only; the golden digest was re-recorded
  deliberately (`sha256:ccb15a15...`).
- **Skill-catalog metadata in the contract**: the reader lived in `mcp/`.
  It is not emitted (non-silent notice) and re-homes under PH5-03.
- **MCP budget dimensions (turns/tool_calls/peer_calls)**: no MCP host
  survives. Budget enforcement is now the runtime reservation contract over
  `broker_budgets`; the dimension vocabulary has no consumer here.
- **`orch_budgets` envelope**: retired. The reservation table is part of the
  broker budget authority, not a second ledger.
- **Deploy broker-wired H1 tests**: discarded with `deploy/broker.go`; main's
  deploy tests stand.
- **Class A approval reference policy**: carried forward in `runtime/execa`
  (implemented and tested; not activated by an in-repo host).

## 8. Phase 5 re-anchored scope (canonical rows: `todo.md` §8, plan §9)

| ID | Re-anchored scope on current main | Dependencies |
|---|---|---|
| PH5-01 | **Framework interoperability**: the machine-readable artifact is `studio contract emit --format json` (digest-verified, `contract verify/check`); document it as the external-agent interop surface, with `sdk/` API v3 as the authoring boundary and `connector/` descriptors as capability metadata. The MCP server is retired; no tool-generation revival. | integration baseline |
| PH5-02 | **Standard publication**: one document mapping ARD-1..ARD-13 to the surviving mechanisms, marking retired/not-applicable items explicitly (MCP adapter, `orch_budgets` envelope, Studio control plane). | PH5-01 |
| PH5-03 | **Agent guidance**: update `AGENTS.md`/`AGENTS_FRAMEWORK.md` and `skills/catalog`; re-home the skill-catalog metadata reader into a surviving package (`policy` already owns skills generation) so the contract can carry skills again; remove guidance that references the retired control plane. | PH5-02 |
| PH5-04 | **End-to-end acceptance**: a reference Miniapp built with API v3 through the SDK, admitted by `admit`, contract-checked by `cmd/studio`, executed through `runtime` on Docker PG18, with one consolidated adversarial review and a final evidence pack. | PH5-03 |

Verification lanes for Phase 5: `task dev:conformance:agent`,
`task release:gates:hermetic`, `task runtime:test:db`,
`task release:gates:db`.

## 9. PH5-03 skills metadata

- `policy.NewSkillCatalog` (stdlib only) is the one loader; `studio contract
  emit --skills` reads it and emits 14 installed skills deterministically.
- Skill manifests referenced only retired MCP tool names
  (`project_state`, `intent_submit`, `plan_submit`, `plan_summary`,
  `skill_list`, `skill_get`). Those references were cleared so the contract
  describes the current framework; the names are recorded here rather than
  silently dropped.
- Tests: `policy` loader (shipped catalog, absent catalog, malformed/unknown
  field/name mismatch/bad semver/duplicate capability/bad class/missing body/
  oversize/traversal), contract determinism incl. the skills section.
- `task dev:admit:check` PASS; contract golden and framework manifest
  regenerated deliberately.

## 10. PH5-04 independent external-agent demonstration

A fresh subagent session (no prior conversation context) received only the
Standard, interoperability doc, emitted contract, skills catalog, SDK and the
`pass-v3` fixture shape, with no implementation hints. It built
`/tmp/opencode/ph5-external-miniapp` (repository untouched): API v3 Query +
Command, logical-key idempotency, no identity in inputs, closed response
projection, finite limits/retention, UNKNOWN-safe provider adapter, 8 tests.

Independent verification by the integrating agent: `go vet` clean,
`go test` PASS (8 tests), `contract check` MATCH
(`sha256:2a76a191…`), admission `ADMITTED` (`admit.CheckEx` with a dev-checkout
framework root and the workspace runtime profile). Evidence:
`plans/evidence/agent-ready-durable-miniapps/ph5-04-external-agent-v1.log`.

Honest scope: this is a reproducible fresh-subagent demonstration, not
verification by an independent third-party model vendor, and the Miniapp is a
Role 2b Class A Core with a provider capability, not a Role 2a agent loop.

Friction reported (candidate PH5 follow-ups): no published capability example;
no CLI for full admission; provenance options undocumented; contract bootstrap
and the same-file LogicalKey constraint undocumented; templates still target
`go 1.24` with a checkout placeholder.
