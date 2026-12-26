# Miniapp Studio v0.2.11 release preparation progress

- **Status:** CLEAN-R VERIFIED; T release record prepared; clean-T verification is kept externally so T stays immutable.
- **Branch:** `feat/v0.2.11-framework-freeze`
- **Authoritative base:** `origin/main` `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3` (v0.2.10 merge)
- **Checkout:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **Superseded candidate:** R `7dfe98fa5c02278b8c9ec2bc44ad008e2d41f910`, T `ef7d49af28830c01005a461ed5f312550f619ad1`
- **R (verified source):** `b5348ac7698c6f0c098b48a8879c14d91752577f`
- **T (release record):** the commit carrying `framework-contract/v0.2.11.json` (`source_commit` = R), regenerated v0.2.11 `modules.lock`, this tracker, `plans/v0.2.11/release-report.md`, and `plans/v0.2.11/adv-review3-remediation-matrix.md`. No implementation changes are in T.
- **Toolchain:** Go 1.27.3 (`GOFLAGS=-buildvcs=false`)
- **Date:** 2026-12-27
- **Authority boundary:** local topic branch only. Push, PR, merge, tag, publication, live credentials, and hosted production operations require the owner authorization recorded for this release sequence.

## Phase status

| Phase | Status | Evidence / notes |
|---|---|---|
| A. Establish genuine baseline and reconcile adversarial findings | **PASS** | Genuine checkout based on `origin/main` `0369cb28`. `plans/v0.2.11/adv-review3-remediation-matrix.md` covers R-1 through R-4. Isolated snapshot untouched. |
| B. Reduce tool schemas to in-memory only | **PASS** | v1 is the sole persisted schema; `SchemaV2`/`NodeV2`/`OfV2`/`ValidateV2` are explicitly in-memory tool-description APIs. Public `ParseV2`, `CompatibleV2`, `SchemaV2.Marshal`, and `SchemaV2.Fingerprint` removed. |
| C. Schema correctness and safety regression coverage | **PASS** | Root and nested modifiers, `omitzero`, fixed-array metadata, missing elements, unknown/duplicate fields, malformed schemas, and Task/AgentStream/Batch Item/dispatch safety tests pass. |
| D. Framework freeze policy | **PASS** | `docs/architecture/freeze-guidance.md`, `AGENTS_FRAMEWORK.md` §1.2.1, `docs/release-v0.2.11.md`, `README.md`. |
| E. Public API inventory | **PASS** | `docs/release-v0.2.11.md` records module/package freeze surfaces and golden files. New standalone `wireschema/export_freeze_test.go` + `wireschema/testdata/exports.txt`; historical manifests and `policy/testdata/exports.txt` remain untouched and valid. |
| F. Extension-only rule, spec, inventory, migration plan | **PASS (spec/inventory only)** | `docs/architecture/library-extensions.md`, `docs/architecture/provider-integrations.md`. Existing providers preserved; no representative extension (owner-selected deferral). |
| G. Dependency-boundary tests and policy checks | **PASS** | `policy/provider_sdk_boundary_test.go`, `policy/boundary.go`, `runtime/agent/eino_boundary_test.go`, `runtime/voice/voice_boundary_test.go`. |
| H. Clean-R verification | **PASS** | Runtime hermetic `179/324/5`; runtime PG18 `511/0/5`; runtime race PASS; `compat:v0210` clean-R PASS; `release:gates:hermetic` all green; `release:gates:db` root `328/0/3` + runtime `511/0/5`; `framework:check` PASS; `ci-parity` PASS. Logs under `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/`. |
| I. Clean-T verification | **IN PROGRESS (external)** | Runs after the T commit; logs under `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-T/`. |
| J. GitHub release operations | **AUTHORIZED, NOT YET EXECUTED** | Push topic branch, open PR, verify PR checks, merge, tag, publish release, verify official proxy/sumdb. |

## Clean-R evidence

- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-test.log` — PASS `179/324/5`
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-test-db.log` — PASS `511/0/5`
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-race.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/compat/compat-v0210-v2.log` — PASS on target R, clean tree
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/release-gates-hermetic.log` — PASS all gates
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/release-gates-db.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/framework-check.log` — PASS
- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/ci-parity.log` — PASS

## Clean-T evidence

- `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-T/`

## Known blockers / not run

- Official v0.2.11 `proxy.golang.org`/`sum.golang.org` verification is post-publication and is run as the final authorized release step.
- Hosted Fly/Neon acceptance and live provider/voice tests are **NOT RUN**; ElevenLabs streaming remains deferred.
- Nested v0.2.10 module tags are absent on the Go proxy; only the root v0.2.10 module is a published baseline.
- Representative extension implementation and provider migration are deferred by owner scope.
