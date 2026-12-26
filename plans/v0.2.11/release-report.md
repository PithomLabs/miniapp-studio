# Miniapp Studio v0.2.11 — release report

- **Release:** v0.2.11 (Agent Runtime patch / framework freeze)
- **Branch:** `feat/v0.2.11-framework-freeze`
- **Authoritative base:** `origin/main` `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3`
  (v0.2.10 merge)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **Superseded candidate:** R
  `7dfe98fa5c02278b8c9ec2bc44ad008e2d41f910`, T
  `ef7d49af28830c01005a461ed5f312550f619ad1`
- **R (verified source):**
  `b5348ac7698c6f0c098b48a8879c14d91752577f`
  (`test: freeze wireschema public exports for v0.2.11`)
- **T (this release record):** the commit containing this report,
  `plans/v0.2.11/adv-review3-remediation-matrix.md`, the updated
  `framework-contract/v0.2.11.json` with `source_commit` = R, and the current
  v0.2.11 `modules.lock`. T adds metadata/reports only; it changes no
  implementation source or tests.
- **Go toolchain:** Go 1.27.3, `GOFLAGS=-buildvcs=false`
- **Status:** locally verified release candidate on the topic branch.
  Official v0.2.11 proxy/sumdb verification is post-publication and owner-run;
  hosted Fly/Neon and live provider/voice checks are NOT RUN.
- **Independent review verdict:** ACCEPT; closeout condition was to include the
  post-T `wireschema` export-freeze files in a new R, regenerate T metadata,
  and verify the exact final tree before release.

## 1. Clean-R verification results

All results were produced on a clean tree at R
`b5348ac7698c6f0c098b48a8879c14d91752577f`. Verification logs naming R are kept
outside the release tree so T remains immutable.

| Gate | Result | Evidence |
|---|---|---|
| `task runtime:test` | **PASS** — `pass=179 skip=324 pkskip=5` | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-test.log` |
| `task runtime:test:db` | **PASS** — `pass=511 skip=0 pkskip=5` on Docker PG18 | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-test-db.log` |
| Full runtime race (`go test -race ./...`) | **PASS** | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/runtime-race.log` |
| `task release:compat:v0210` | **PASS** — actual published root `github.com/PithomLabs/miniapp-studio@v0.2.10`, sum `h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`; default v1 byte-identical; real v0.2.10 reader accepts default v1 and rejects the versionless in-memory v2 envelope; candidate v1 parser reads v0.2.10 output | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/compat/compat-v0210-v2.log` |
| `task release:gates:hermetic` | **PASS — all 15 gates green** | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/release-gates-hermetic.log` |
| `task release:gates:db` | **PASS** — root local gate `pass=328 fail=0 skip=3`; runtime PG18 `pass=511 skip=0 pkskip=5` | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/release-gates-db.log` |
| `task framework:check` | **PASS (exit 0)** | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/framework-check.log` |
| `task release:gates:ci-parity` | **PASS** | `/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-R/ci-parity.log` |

Clean-R compatibility log header:

```text
target_sha: b5348ac7698c6f0c098b48a8879c14d91752577f
target_tree_state: clean
PASS candidate default output is byte-identical to v0.2.10 output
PASS candidate reader accepts published v0.2.10 output
PASS real v0.2.10 reader accepts candidate default output
PASS real v0.2.10 reader rejects the versionless in-memory v2 envelope
PASS candidate v1 parser rejects the versionless in-memory v2 envelope
PASS candidate v1 parser reads v0.2.10 output
== RESULT: PASS (published root v0.2.10 wire baseline; nested v0.2.10 tags absent, sdk/runtime baseline = tree-identical authoritative main) ==
```

## 2. T verification (external to T)

Because T is immutable and verification logs name it, clean-T logs are kept under
`/home/chaschel/Documents/go/worktrees/v0211-final-release-evidence/clean-T/`.
Commands executed after the T commit:

- `task release:compat:v0210`
- `task release:staged-consumer`
- `task release:gates:hermetic`
- `task release:gates:db`
- `task release:gates:ci-parity`
- `task framework:check`
- `go run ./cmd/frameworkgen -root . -release v0.2.11 -check`
- `task release:modules-lock:verify -- --release v0.2.11`

## 3. Deliverables from prompt9

| Deliverable | Status | Location |
|---|---|---|
| Exact adversarial-finding remediation matrix | **Complete** | `plans/v0.2.11/adv-review3-remediation-matrix.md` |
| Verified R/T identities and history relationship | **Complete** | This report; framework contract `source_commit` = R; branch descends from authoritative `origin/main` |
| Final v0.2.11 release-gate report | **Complete** | This file plus external clean-R/T evidence |
| v0.2.11 framework freeze policy in canonical guidance | **Complete** | `docs/architecture/freeze-guidance.md`, `AGENTS_FRAMEWORK.md` §1.2.1, `docs/release-v0.2.11.md`, `README.md` |
| v0.2.11 public API inventory | **Complete** | `docs/release-v0.2.11.md` “Public API inventory (v0.2.11)”; module export goldens including new `wireschema/export_freeze_test.go` and `wireschema/testdata/exports.txt` |
| Provider integration inventory | **Complete (inventory)** | `docs/architecture/provider-integrations.md` |
| Library-extension architecture specification | **Complete (specification only)** | `docs/architecture/library-extensions.md` |
| Representative working extension library | **Deferred by owner scope** | Owner selected freeze-only + spec/inventory only; not implemented |
| Migration plan for existing providers | **Complete (plan only)** | `docs/architecture/provider-integrations.md` |
| Updated dependency-boundary tests and policy checks | **Complete** | `policy/provider_sdk_boundary_test.go`; existing `runtime/agent/eino_boundary_test.go`, `runtime/voice/voice_boundary_test.go`; `policy/boundary.go` |
| Owner handoff with remaining decisions and post-publication verification | **Complete** | This report and `docs/release-v0.2.11.md` known limitations |

## 4. Implementation summary

### 4.1 In-memory-only tool schemas

- `wireschema.Schema`/`Node` remain the only persisted schema contract; default
  `Of`/`OfValue`/`MustOf` remain `json/v1` with byte-identical output.
- `wireschema.Parse` retains v0.2.10 reader semantics: any non-empty `version`
  plus root kind is accepted.
- `wireschema.SchemaV2`/`NodeV2`/`OfV2`/`ValidateV2` are explicitly in-memory
  agent tool-description types. `SchemaV2` uses a versionless
  `{"format":"json/v2",...}` marker as an accidental-marshal guard.
- Removed public `wireschema.ParseV2`, `wireschema.CompatibleV2`,
  `SchemaV2.Marshal`, and `SchemaV2.Fingerprint`. `runtime/agent.buildTools`
  uses an internal `json.Marshal` byte count for the prompt-size bound.
- `runtime/execb` validates tool shapes with `ValidateV2` and rejects root and
  field-level `Nullable`, `Omittable`, `StringNums`, `Fixed`, and non-zero
  `Len`.
- `wireschema.structFields` treats both `omitempty` and `omitzero` as omission
  metadata; agent tool schemas reject the resulting `Omittable` nodes.
- Standalone export freeze: `wireschema/export_freeze_test.go` pins
  `wireschema/testdata/exports.txt`, including explicit absence checks for the
  removed v2 APIs. It is independent of `policy/testdata/exports.txt`, so
  historical `framework-contract/v0.2.0.json` through `v0.2.10.json` remain
  valid and unchanged.

### 4.2 Execution safety

Unchanged production boundary and permanent tests:
- `runtime/execb.retrySafeAgentTools` rejects durable tools before model
  construction.
- `runtime/execb.agentCall.Execute` independently refuses mutating capabilities
  at dispatch.
- `Host.Invoke` and `BatchWorker.run` both obtain hooks through
  `agentHookFuncs`.
- Read-only tools remain usable; Flow agent turns remain refused.
- Tests cover normal Task, AgentStream, Batch Item, dispatch, read-only, and
  bind-time effect/kind mismatches.

### 4.3 Framework freeze and extension-only policy

- `docs/architecture/freeze-guidance.md` states the v0.2.11 freeze: accepted
  core changes are limited to reproducible bug fixes, security fixes, necessary
  reliability/compatibility corrections, and documentation corrections matching
  behavior.
- Core changes require a demonstrable defect/regression, reproduction test,
  focused correction, regression coverage, and compatibility/release-gate
  evidence.
- New framework capabilities, general abstractions, external providers in core,
  speculative APIs, and architecture-changing refactors without a defect are
  prohibited.
- `docs/architecture/library-extensions.md` specifies provider-neutral
  operations, use of existing `sdk.Capability`/`ReadCapability`/declarations,
  SDK confinement, honest idempotency/limits/error declarations, management-plane
  separation, and ordinary independently versioned Go library extensions.
- `docs/architecture/provider-integrations.md` inventories the six model
  providers, two voice providers, connector SDK categories, and the absence of
  a production vector store; it classifies current integrations and defines the
  incremental migration sequence without removing any provider.

## 5. Known limitations and owner boundary

- **No representative extension library was implemented**; owner selected
  freeze-only with specification and inventory only. Provider migration remains
  a follow-up.
- Nested v0.2.10 module tags (`kernel/v0.2.10`, `runtime/v0.2.10`,
  `sdk/v0.2.10`, `t1/v0.2.10`) are absent on the Go proxy. The published-root
  proof is genuine for `wireschema`; sdk/runtime API comparisons use the
  tree-identical authoritative `main` and are labelled.
- Official v0.2.11 `proxy.golang.org`/`sum.golang.org` verification is
  post-publication and owner-run.
- Hosted Fly/Neon acceptance, live provider/voice tests, and ElevenLabs
  streaming are **NOT RUN** or deferred.
- Tagging and publication follow merge of the verified topic branch; merge,
  tagging, and publication were explicitly authorized by the owner for this
  release sequence.
