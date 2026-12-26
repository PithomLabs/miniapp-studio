# Miniapp Studio v0.2.11 release preparation progress

- **Status:** CLEAN-R VERIFIED; T release record prepared; clean-T verification is kept externally so T stays immutable.
- **Branch:** `feat/v0.2.11-framework-freeze`
- **Authoritative base:** `origin/main` `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3` (v0.2.10 merge)
- **Checkout:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **Prior release candidate superseded:** R `8b14f9c18ca4d9231991ccf6ee2add18c2825b06`, T `ce64b60c95bab4b7b2f20987401878838ed030b3`
- **R (verified source):** `7dfe98fa5c02278b8c9ec2bc44ad008e2d41f910`
- **T (release record):** the commit carrying `framework-contract/v0.2.11.json` (`source_commit` = R), regenerated v0.2.11 `modules.lock`, this tracker, `plans/v0.2.11/release-report.md`, and `plans/v0.2.11/adv-review3-remediation-matrix.md`. No implementation changes are in T.
- **Toolchain:** Go 1.27.3 (`GOFLAGS=-buildvcs=false`)
- **Date:** 2026-12-26
- **Authority boundary:** local topic branch only. No push, draft PR, merge, tag, publication, live credential, or hosted production operation is authorized.

## Phase status

| Phase | Status | Evidence / notes |
|---|---|---|
| A. Establish genuine baseline and reconcile adversarial findings | **PASS** | The genuine checkout is based on `origin/main` `0369cb28`; prior R/T existed on the previous branch. `plans/v0.2.11/adv-review3-remediation-matrix.md` records R-1 through R-4 against the genuine tree. The isolated snapshot was not modified. |
| B. Reduce tool schemas to in-memory only | **PASS** | v1 remains the sole persisted schema; `SchemaV2`/`NodeV2`/`OfV2`/`ValidateV2` are explicitly in-memory tool-description APIs. Removed public `ParseV2`, `CompatibleV2`, `SchemaV2.Marshal`, and `SchemaV2.Fingerprint`. Updated `runtime/agent/agent.go`, `runtime/execb/agent.go`, `wireschema/wireschema.go`, tests, compatibility probes, and docs. |
| C. Schema correctness and safety regression coverage | **PASS** | Root and nested modifiers, `omitzero`, fixed-array metadata, missing elements, unknown/duplicate fields, and malformed schemas reject fail-closed. Permanent tests cover Task, AgentStream, Batch Item, dispatch, read-only, and bind effect/kind mismatch paths. |
| D. Framework freeze policy | **PASS** | `docs/architecture/freeze-guidance.md` declares the v0.2.11 freeze and accepted/prohibited change classes; `AGENTS_FRAMEWORK.md` §1.2.1 and `docs/release-v0.2.11.md` point to it. |
| E. Public API inventory | **PASS** | `docs/release-v0.2.11.md` records the module/package freeze surfaces and golden files. Existing export-freeze tests remain intact; adding `wireschema` to the historical policy golden was deliberately rejected because it invalidates historical v0.2.0/v0.2.3 manifests. |
| F. Extension-only rule, spec, inventory, migration plan | **PASS (spec/inventory only)** | `docs/architecture/library-extensions.md` and `docs/architecture/provider-integrations.md`. Existing providers inventoried and preserved; no provider migration or representative extension implementation (owner-selected deferral). |
| G. Dependency-boundary tests and policy checks | **PASS** | `policy/provider_sdk_boundary_test.go` pins provider SDK refusal in core and allowance in application/extension packages; `policy/boundary.go`; existing `runtime/agent/eino_boundary_test.go` and `runtime/voice/voice_boundary_test.go`. |
| H. Clean-R verification | **PASS** | Runtime hermetic `179/324/5`; runtime PG18 `511/0/5`; full runtime race PASS; `release:gates:hermetic` all green; `release:gates:db` root `328/0/3` + runtime `511/0/5`; `framework:check` PASS; `ci-parity` PASS; `compat:v0210` PASS; all logs under `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/`. |
| I. Clean-T verification | **IN PROGRESS (external)** | Commands run after the T commit; logs under `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-T/`, including `task release:staged-consumer`. |
| J. Remote delivery | **NOT AUTHORIZED** | No push, draft PR, merge, tag, or publication was performed. |

## Clean-R evidence

- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/runtime-test.log` — PASS `179/324/5`
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/runtime-test-db.log` — PASS `511/0/5`
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/runtime-race.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/compat/compat-v0210-v1.log` — PASS on target R, clean tree
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/release-gates-hermetic.log` — PASS all gates
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/release-gates-db.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/framework-check.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-R/ci-parity.log` — PASS

## Clean-T evidence

- `/home/chaschel/Documents/go/worktrees/v0211-freeze-evidence/clean-T/`

## Known blockers / not run

- Official v0.2.11 `proxy.golang.org`/`sum.golang.org` verification is post-publication, owner-run, **NOT RUN**.
- Hosted Fly/Neon acceptance and live provider/voice tests are **NOT RUN**; ElevenLabs streaming remains deferred.
- Nested v0.2.10 module tags are absent on the Go proxy; only the root v0.2.10 module is a published baseline.
- Representative extension implementation and provider migration are deferred by owner scope.
- No push, draft PR, merge, tag, or publication has been performed.
