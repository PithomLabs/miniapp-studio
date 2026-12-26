# Miniapp Studio v0.2.11 — release report

- **Release:** v0.2.11 (Agent Runtime patch)
- **Branch:** `fix/v0.2.11-agent-runtime-compat`
- **Authoritative base:** `origin/main` `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3`
  (v0.2.10 merge)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **R (verified source):** `8b14f9c18ca4d9231991ccf6ee2add18c2825b06`
- **T (this release record):** the commit containing the regenerated
  `framework-contract/v0.2.11.json` (with `source_commit` = R),
  `modules.lock`, this report, and the updated preparation tracker.
  T adds metadata/reports only; it does not change implementation
  source or tests.
- **Go toolchain:** Go 1.27.3, `GOFLAGS=-buildvcs=false`
- **Status:** locally verified release candidate on a topic branch;
  **not pushed, not merged, not tagged, not published**; hosted
  Fly/Neon and live provider/voice checks are NOT RUN. Merge, tag,
  publication, and hosted operations remain owner authority.

## 1. Clean-R verification results

All results below were run with the branch clean at R
`8b14f9c18ca4d9231991ccf6ee2add18c2825b06`. Evidence naming R is kept
outside the release tree so T remains immutable; the repository
contains the pre-R development logs under `plans/evidence/v0.2.11/`.

| Gate | Result | Evidence |
|---|---|---|
| `task runtime:test` | **PASS** — `pass=179 skip=324 pkskip=5` | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/runtime-test.log` |
| `task runtime:test:db` | **PASS** — `pass=511 skip=0 pkskip=5` on Docker PG18 | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/runtime-test-db.log` |
| Full runtime race (`go test -race ./...`) | **PASS** | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/runtime-race.log` |
| `task release:compat:v0210` | **PASS** — actual published root `github.com/PithomLabs/miniapp-studio@v0.2.10`, sum `h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`; default v1 byte-identical; real v0.2.10 reader accepts default v1 and rejects the versionless `format: json/v2` envelope | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/compat/compat-v0210-v1.log` |
| `task release:gates:hermetic` | **PASS — all green** (fmt, vet, build, unit-root, race-kernel, race-t1, runtime-unit, receipts, policy, scripts, admit, admit-check, catalogue-lock, frozen-diff, deploy) | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/release-gates-hermetic.log` and `.../clean-R/hermetic/gates-20261226T115252Z.log` |
| `task release:gates:db` | **PASS** — root local gate `pass=328 fail=0 skip=3`; runtime PG18 `pass=511 skip=0 pkskip=5` | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/release-gates-db.log`; root proof `.../clean-R/dev-test-proof/proof.json` |
| `task framework:check` | **PASS (exit 0)** | `/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-R/framework-check.log`; copied root proof `.../clean-R/dev-test-proof/proof.json` |
| `go run ./cmd/frameworkgen -root . -release v0.2.11 -check` | **PASS** — `framework:manifest OK (release-contract v0.2.11 matches canonical sources)` | Run after T metadata generation |
| `task release:modules-lock:verify -- --release v0.2.11` | **PASS** — `moduleslock: lock is current` | Run after T metadata generation |

The clean-R compatibility log records:

```text
target_sha: 8b14f9c18ca4d9231991ccf6ee2add18c2825b06
target_tree_state: clean
module: github.com/PithomLabs/miniapp-studio@v0.2.10
module_sum: h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=
PASS candidate default output is byte-identical to v0.2.10 output
PASS candidate reader accepts published v0.2.10 output
PASS real v0.2.10 reader accepts candidate default output
PASS real v0.2.10 reader rejects explicit json/v2 output
== RESULT: PASS (published root v0.2.10 wire baseline; nested v0.2.10 tags absent, sdk/runtime baseline = tree-identical authoritative main) ==
```

## 2. T verification (external to T)

T is immutable once created. Verification artifacts that name T are
therefore stored outside the release tree under:

`/home/chaschel/Documents/go/worktrees/v0211-release-evidence/clean-T/`

Commands to be recorded there after the T commit:

- `task release:staged-consumer` — fresh empty module/build caches,
  file-backed GOPROXY, no `replace` directives, five staged v0.2.11
  module archives checked against `modules.lock`.
- `task release:compat:v0210` — published root v0.2.10 compatibility
  proof repeated at clean T.
- `go run ./cmd/frameworkgen -root . -release v0.2.11 -check`.
- `task release:modules-lock:verify -- --release v0.2.11`.

## 3. What is included

- Schema correctness:
  - `runtime/agent.toolParams` rejects root `Nullable`,
    `Omittable`, `StringNums`, `Fixed`, and non-zero `Len`.
  - `wireschema.structFields` treats `omitzero` as omission metadata;
    agent tool schemas reject it alongside `omitempty`.
  - `wireschema.ValidateV2`, `ParseV2`, and `CompatibleV2` validate
    malformed node structure and both operands.
  - Permanent regression tests cover root modifiers, `omitzero`,
    malformed fixed-array metadata, and directional `CompatibleV2`
    rejection.
- Execution safety:
  - Retryable Task and Batch Item turns refuse durable/mutating tools
    before model construction.
  - `agentCall.Execute` independently refuses mutating capabilities at
    dispatch.
  - Read-only tools remain usable; Flow agent turns remain refused.
  - Permanent tests now cover normal Task refusal, `AgentStream`
    refusal, Batch Item refusal, and dispatch refusal.
- Runtime reliability:
  - `TestAgentTurnUnknownToolDenied` preserves the operation `Uses`
    authorization check and expects its refusal.
  - `TestVoiceAgentFlowDB` uses the bound agent identity `"job-agent"`.
  - Runtime pins are `179/324/5` (hermetic) and `511/0/5` (PG18).
- Compatibility and migration:
  - Stable v0.2.10 `Node`/`Schema` and `json/v1` default.
  - Explicit `format: json/v2` envelope with `SchemaV2`/`NodeV2`,
    `OfV2`, `ParseV2`, `ValidateV2`, and `CompatibleV2`.
  - `NewEngine` still rejects all non-empty legacy `Config.Schemas`;
    `NewEngineWithToolSchemas` is the explicit migration path.
  - Full migration/rollback guidance is in
    `docs/release-v0.2.11.md`.

## 4. Known limitations and owner boundary

- Nested v0.2.10 module tags (`kernel/v0.2.10`, `runtime/v0.2.10`,
  `sdk/v0.2.10`, `t1/v0.2.10`) are absent on the Go proxy. The
  published-root proof is genuine for `wireschema`; sdk/runtime API
  comparisons are against the tree-identical authoritative `main` and
  are labelled accordingly.
- Official v0.2.11 proxy/sumdb verification is post-publication and
  owner-run (NOT RUN).
- Hosted Fly/Neon acceptance, live provider/voice tests, and ElevenLabs
  streaming are NOT RUN/deferred.
- No push, draft PR, merge, tag, or publication was performed by this
  implementation.
