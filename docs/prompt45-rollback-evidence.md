# Prompt45 Rollback Evidence — Restore Studio Architectural Boundaries

## Verdict

**The approved Studio baseline is restored.** All Prompt44 business-specific
implementation (Investigator capability, GitHub-shaped packages, canonical
Investigator spec, failure-interpretation logic, Investigator fixtures) has
been removed from Studio core. The sole retention is the `${input.*}` run-input
mechanism, generalized per owner decision D1 to domain-agnostic kinds and
re-covered by generic tests. All approved Prompt43 functionality is intact,
P1-4 still refuses live mutations, and the full suite is green (one
pre-existing environmental flake, proven unrelated — see §7).

## 1. Initial repository state

- HEAD: `a066db4` ("prompt43"), the approved Prompt43/config baseline.
- `git status --short` before changes:
  - Modified: `runner/dryrun.go`, `runner/interpreter.go`, `spec/types.go`,
    `spec/validate.go` (4 files, +111/−19).
  - Untracked: `github/`, `investigate/`, `plans/prompt44_plan_review.md`,
    `plans/prompt45.md`, `runner/inputs.go`, `runner/inputs_test.go`,
    `spec/inputs.go`, `spec/inputs_test.go`.
  - (`plans/prompt45_plan.md` was added by the planning step and preserved.)
- No unrelated user work was present; every tree delta was Prompt44-
  attributable or Prompt45 planning material.

## 2. Exact Prompt44 changes discovered

Implemented before the rollback (milestones M1-1 through M1-4):

- **M1-1** — Declared workflow inputs + `${input.*}` interpolation + runtime
  allowlist enforcement, with GitHub-specific kinds `github-repo` / `run-id`
  (4 tracked-file hunks + `spec/inputs*.go`, `runner/inputs*.go`).
- **M1-2** — `github/` primitives: endpoint builders, Run/Job/Step types,
  object→array normalizers, bounded log-archive extraction.
- **M1-3** — `github/` ReadClient with redirect policy, canned fake, matrix
  loader, 8-case `testdata/matrix` fixtures.
- **M1-4** — `investigate/` report builder (facts/hypotheses/redaction),
  canonical Investigator `spec.json`, embed/stamp helper.

Never implemented (verified via clean `git status` on those paths — nothing
to revert): M1-5 wizard/review, M1-6 E2E, M1-7 evidence, the D5
evidence-taxonomy change, and the generator-prompt extension. No migration,
CLI command, or contract changes were ever made for Prompt44.

## 3. Files and functionality reverted

Deleted with explicit paths (no `git clean`, no blanket commands):

- `investigate/` in full (5 files): failure interpretation, cause ranking,
  fact/inference models, canonical Investigator spec, embed helper, tests.
- `github/` Go code and tests in full: client, fake, normalizers, log
  extraction, matrix loader, endpoint builders, response types, all tests.
- The GitHub-flavored `spec/inputs_test.go` and `runner/inputs_test.go`
  (replaced by generic rewrites in §4, not preserved as-is).

A pre-deletion grep proved zero references to either package from the rest
of the tree, so removal required no rewiring; a post-deletion build, vet,
and full suite confirm nothing dangles.

## 4. Generic infrastructure deliberately retained (D1: GENERALIZE AND KEEP)

Retained: the run-input mechanism — `Workflow.Inputs` / `WorkflowInput` /
`Fixture.Inputs` declarations, `${input.*}` parsing and substitution,
exact-name matching, per-kind shape validation, per-segment encoding,
size/count bounds, and normalization + allowlist re-checks at runtime.

Generalized per the owner decision (GitHub-specific kinds removed):

- Kinds are now exactly `segment` (one safe path segment), `scoped-name`
  (exactly a `scope/name` pair), `integer-id` (positive bounded integer).
- Each kind fixes its segment structure, preserving the static-allowlist
  soundness proof (sentinels `s`, `o/r`, `1`).
- Interpolation stays restricted to declared inputs on approved workflow
  paths, followed by the existing normalization and allowlist validation —
  no expression or templating engine was introduced.

Justification: the mechanism satisfies every §4A criterion — domain-agnostic,
defined through generic spec contracts, safe by construction, independently
useful to unrelated miniapps, enforced through existing boundaries, and now
covered by generic regression tests across two unrelated example domains
(warehouse inventory, ledger). A negative test pins rejection of the legacy
`github-repo` kind so the domain coupling cannot silently return.

## 5. Files and user changes deliberately preserved

- All approved work: Prompt41 S1–S8, Prompt43 P1/P2 remediation, P1-4
  fail-closed enforcement, config/default-model implementation, secrets
  registry, approval binding/consumption, tenant isolation, broker/release
  integrity, CLI contracts, primitive registry.
- Historical material (untouched): `plans/prompt44.md`,
  `plans/prompt44_plan.md`, `plans/prompt44_plan_review.md`,
  `plans/prompt45.md`, `plans/prompt45_plan.md`, all prior evidence docs.
- Relocated per D3 (28 sample files + README, 29 total): the §5 raw
  provider-response samples moved from `github/testdata/matrix/` to
  `plans/ref/prompt44-matrix/` as frozen reference for the future
  agent-driven build. They participate in no Go package, build, or test.
  A secret-shape scan at relocation found exactly the two deliberately
  planted vendor-documentation example keys (AWS and Stripe docs examples,
  inert by design) and no real credentials.

## 6. Final architecture-boundary assessment

- No Investigator business logic remains in Studio core: no failure
  interpretation, cause ranking, report models, Investigator spec,
  Investigator fixtures, or GitHub-specific execution branches.
- Tree-wide grep for `investigat`, `github-repo`, `run-id`, `get_run`,
  `get_jobs`, `get_logs`, `InputRepo`, `InputRunID` across Go code and JSON
  specs returns only: (a) the intentional legacy-kind rejection tests, and
  (b) three pre-existing unrelated English uses of "investigation" in
  `dbenv/roles.go`, `store/migrate_diag.go`, and `hostexec/verify.go`
  (diagnostic comments in untouched files).
- CLI machine-readable contracts are unchanged: `cmd/studio` and `testrun`
  suites pass unmodified, and the retained spec additions are purely
  additive optional JSON fields.
- The generic lifecycle still governs an unrelated domain (existing
  invoice-review fixtures validate and execute), proving Studio governs
  business capabilities without knowing their implementation.
- The future GitHub Investigator is positioned as an independently generated
  miniapp built agent-driven in its own workspace — not started here.

## 7. Build and test results

Exact commands, all from the repository root:

- `gofmt -l .` → clean (no output).
- `go vet ./...` → pass.
- `go build ./...` → pass.
- `go test ./spec/ ./runner/ -count=1` → ok (generalized inputs + all
  pre-existing tests).
- `go test ./cmd/studio/ ./testrun/ -count=1` → ok (contracts + lifecycle).
- P1-4 focused: `go test ./cmd/studio/ -run
  'TestDeployGuards|TestSpriteSmokeGateOrder'` → both PASS (live-mutation
  refusal intact, no live call made).
- `go test ./... -count=1` → all packages ok except one
  `cmd/gateway` `TestCheckAgentSpawnIdentity` failure ("read |0: file already
  closed") under full-parallel load. Proven unrelated and pre-existing: the
  package imports neither `spec` nor `runner`, and it passes on focused rerun
  and full-package rerun (environmental pipe-close flake, same class as the
  previously recorded gateway flakes; untouched package).
- Confirmation rerun: `cmd/gateway`, `spec`, `runner`, `cmd/studio`,
  `deploy`, `approve`, `testrun`, `generate` → all ok.

## 8. Remaining issues

None blocking. Noted for the record:

1. The retained inputs mechanism is a new (additive, optional) spec API
   surface future miniapps may adopt; its contract is pinned by the generic
   regression tests added here.
2. The `cmd/gateway` parallel-load flake is pre-existing and untouched by
   this rollback; worth tracking independently, not caused here.
3. The next task per Prompt45 is to give the coding agent the business
   problem and require it to use `studio app` to create the Investigator as
   an independent miniapp. That work is explicitly **not started**.

## 9. Confirmation of no live operations

No live GitHub, OpenRouter, OpenCode, Connector, or Fly calls were made. No
resources provisioned, no secrets handled, no migrations run, no commits or
pushes performed. All verification was local (`go` toolchain only). The
relocated matrix samples contain no real credentials (§5).
