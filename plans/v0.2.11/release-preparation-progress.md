# Miniapp Studio v0.2.11 release preparation progress

- **Status:** CLEAN-R VERIFIED; T release record prepared; staged-consumer proof
  is run against clean T and stored externally so T stays immutable.
- **Branch:** `fix/v0.2.11-agent-runtime-compat`
- **Authoritative base:** `origin/main` `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3`
  (v0.2.10 merge; fetched from `origin`)
- **Checkout:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **R (verified source):** `8b14f9c18ca4d9231991ccf6ee2add18c2825b06`
- **T (release record):** the commit carrying
  `framework-contract/v0.2.11.json` (`source_commit` = R), v0.2.11
  `modules.lock`, `plans/v0.2.11/release-report.md`, and this tracker.
  No implementation changes are in T.
- **Toolchain:** Go 1.27.3 (`GOFLAGS=-buildvcs=false`)
- **Date:** 2026-12-26
- **Authority boundary:** topic branch only. No push, draft PR, merge, tag,
  publication, live credentials, or hosted production operation is authorized.

## Phase status

| Phase | Status | Evidence / notes |
|---|---|---|
| A. Published-baseline compatibility proof | **PASS at clean R** | `task release:compat:v0210` against actual published root `github.com/PithomLabs/miniapp-studio@v0.2.10` (`h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`): default v1 byte-identical, old reader accepts candidate v1, and old reader rejects the versionless `format: json/v2` envelope. Log: `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/compat/compat-v0210-v1.log`. Nested v0.2.10 tags are absent; sdk/runtime doc comparison uses authoritative `main` and is labelled. |
| B. Additive compatibility redesign | **PASS** | Stable `Node`/`Schema`/json/v1 default and v0.2.10 `Parse` semantics; separate opt-in `SchemaV2`/`NodeV2`/`OfV2`/`ParseV2`/`ValidateV2`/`CompatibleV2`; `format: json/v2` envelope with no `version`; root and nested tool modifiers rejected; `omitzero` treated as omission metadata. |
| C. Agent hardening, docs, and metadata | **PASS** | Root modifiers, `omitzero`, malformed fixed-array metadata, directional `CompatibleV2`, permanent dispatch/stream/batch safety tests; runtime pins `179/324/5` and `511/0/5`; runtime DB failures fixed; docs and migration/rollback notes completed; frameworkgen defaults v0.2.11. |
| D. Clean-R gates and evidence | **PASS** | See clean-R gate table below. |
| E. Independent review | **NOT STARTED** | Clean-R implementation candidate has not been independently re-reviewed after the final commit. |
| F. T release record and draft PR | **IN PROGRESS** | T metadata/report prepared. Clean-T staged-consumer and compatibility logs are kept externally under `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-T/`. Push/draft PR is not authorized. |

## Clean-R gate results

| Gate | Result | Evidence |
|---|---|---|
| `task runtime:test` | **PASS** — `179/324/5` | `.../v0211-release-evidence/clean-R/runtime-test.log` |
| `task runtime:test:db` | **PASS** — `511/0/5` | `.../v0211-release-evidence/clean-R/runtime-test-db.log` |
| Full runtime race | **PASS** | `.../v0211-release-evidence/clean-R/runtime-race.log` |
| `task release:compat:v0210` | **PASS** | `.../v0211-release-evidence/clean-R/compat/compat-v0210-v1.log` |
| `task release:gates:hermetic` | **PASS — all green** | `.../v0211-release-evidence/clean-R/release-gates-hermetic.log` |
| `task release:gates:db` | **PASS** — root `328/0/3`, runtime `511/0/5` | `.../v0211-release-evidence/clean-R/release-gates-db.log` |
| `task framework:check` | **PASS (exit 0)** | `.../v0211-release-evidence/clean-R/framework-check.log` |

`...` expands to `/home/chaschel/Documents/go/worktrees`.

## Pre-R development evidence retained (not final)

- `plans/evidence/v0.2.11/verification/` — pre-R dirty/commit logs,
  including the preserved runtime pin failure before count correction.
- `plans/evidence/v0.2.11/compatibility/` — pre-R published-v0.2.10
  compatibility logs.
- `plans/evidence/v0.2.11/staged-consumer/staged-consumer-v1.log` —
  preserved pre-R failure caused by the pre-regeneration modules.lock.
- `plans/evidence/test-overhaul/` — existing historical local-gate
  evidence; the clean-R framework run evidence is copied to
  `.../v0211-release-evidence/clean-R/dev-test-proof/`.

## Accepted behavior changes

1. `agent.NewEngine` rejects every non-empty legacy `Config.Schemas`
   map with the migration error; use `NewEngineWithToolSchemas` and
   `wireschema.OfV2`.
2. Durable/mutating agent tools are disabled in retryable Task/Item
   turns until model tool plans have record-once replay; read-only tools
   remain usable.
3. Agent tool schemas reject nullable, omittable/`omitempty`/`omitzero`,
   `,string`, fixed arrays (including `[0]T`), maps, interfaces/`any`,
   and opaque shapes at bind time. Root modifiers are rejected too.
4. Bound agent identities, tool narrowing, and bounds are enforced.

## Known blockers / not run

- Official `proxy.golang.org`/`sum.golang.org` verification of v0.2.11
  is post-publication and owner-run (NOT RUN).
- Hosted Fly/Neon acceptance and live provider/voice tests are NOT RUN;
  ElevenLabs streaming remains deferred.
- Nested v0.2.10 module tags are absent on the proxy; only the root
  module is a published v0.2.10 baseline.
- No push, draft PR, merge, tag, or publication has been performed.
