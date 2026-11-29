# Prompt45 Plan — Reverse Prompt44 Changes, Restore Studio Boundaries

## 0. Objective and scope

Execute [Prompt45](prompt45.md): remove Prompt44 business-specific implementation from
Miniapp Studio, restore the approved Prompt43/config baseline, deliberately
disposition each generic-infrastructure change, verify, write
`docs/prompt45-rollback-evidence.md`, and **stop** — no Investigator build after.

This is a planning document. No source changes are authorized by this plan;
execution awaits explicit owner GO.

## 1. Researched findings (pre-filled; execution must re-verify)

HEAD is `a066db4` ("prompt43"), the approved Prompt43/config baseline. The full
Prompt44 footprint in the working tree is exactly:

**Modified tracked files (4)** — all hunks verified Prompt44-only (M1-1 inputs
wiring); no unrelated edits:

| File | Prompt44 content |
|---|---|
| `spec/types.go` | `Workflow.Inputs`, `WorkflowInput`, `InputRepo`/`InputRunID` kinds, `Fixture.Inputs` |
| `spec/validate.go` | `checkInputs`, `checkTemplatePath`, `checkStep` inputs threading |
| `runner/interpreter.go` | `Deps.Inputs`, `run.wfInputs`/`run.inputs`, upfront resolution, `execRead` template resolution |
| `runner/dryrun.go` | fixture-inputs wiring + upfront resolution |

**New untracked files (4)** — M1-1 mechanism + tests:

- `spec/inputs.go`, `spec/inputs_test.go`
- `runner/inputs.go`, `runner/inputs_test.go`

**New untracked directories (2)** — M1-2/M1-3/M1-4:

- `github/` — client, fake, normalizers, log extraction, matrix loader, 8-case
  `testdata/matrix`, tests (≈40 files)
- `investigate/` — report builder, canonical `spec.json`, embed/stamp helper,
  tests (5 files)

**Untouched (verified via clean `git status`)**: `generate/`, `testrun/`,
`wizard/`, `cmd/`, `approve/`, `deploy/`, `docs/`, all migrations. The D5
evidence-taxonomy change and the generator-prompt extension were planned but
**never implemented** — nothing to revert there.

**Zero cross-references**: nothing outside `github/` and `investigate/` imports
or names the new packages, so removal needs no rewiring.

**Planning material**: `plans/prompt44.md` and `plans/prompt44_plan.md` are
tracked (already preserved). `plans/prompt44_plan_review.md` and
`plans/prompt45.md` are untracked — preserve both; never delete.

**No unrelated user work** is present in the tree; the rollback touches only
Prompt44-attributable changes.

## 2. Decisions for the owner

### D1 — `${input.*}` mechanism: generalize (recommended) vs full revert

The mechanism (declared inputs, placeholder parsing, exact-name matching,
bounds, segment encoding, allowlist re-check) is domain-agnostic, safe by
construction, and independently useful — it satisfies §4A. Only the kind
vocabulary is domain-tainted (`github-repo`, `run-id`).

- **Recommended: retain the mechanism, generalize the kinds** to
  `segment` (exactly one safe path segment), `scoped-name` (exactly a
  `scope/name` pair), `integer-id` (positive bounded integer). Fixed segment
  structure per kind preserves the static-allowlist soundness argument
  (sentinel substitution proves every well-formed value). Rewrite the tests
  with generic, non-GitHub domains and paths. This honors "do not arbitrarily
  remove sound generic abstractions merely because Prompt44 first exposed the
  need."
- **Fallback: full revert** of the 4 tracked files (file-scoped restore) plus
  deletion of the 4 new files, returning to byte-identical baseline. Simpler,
  but discards real platform value the next miniapp will re-derive.

### D2 — `github/` package: full removal (recommended) vs slim retain

Assessment per §4B: the package is Investigator-shaped, not a reusable
provider integration — its endpoint set is exactly the Investigator's three
operations, its fixtures are Investigator acceptance cases, and it has no
other consumer. The redirect policy and size bounds are sound mechanics, but
keeping them preserves the coupling Prompt45 exists to remove.

- **Recommended: remove `github/` entirely.** Preserve the design knowledge
  (endpoint paths, redirect/auth policy, bounds, matrix case list) in the
  evidence doc and rely on git history for the future agent-driven build,
  where a GitHub connector can be built as a proper provider integration
  driven by a real miniapp's needs.
- **Alternative: retain a slim adapter** (client + normalize + logs, minus
  matrix/fake/investigator fixtures). Rejected by default: still an
  Investigator-shaped hole in core with zero consumers.

### D3 — §5 matrix raw fixtures: relocate as reference (recommended) vs delete

The raw provider-response samples and per-case notes are useful test vectors
for the future agent-driven Investigator build, but they must not live in the
Go build or test tree.

- **Recommended: relocate** `github/testdata/matrix/*/{run,jobs}.json`,
  `logs/`, and `note.txt` to `plans/ref/prompt44-matrix/` (outside all Go
  packages), documented as frozen provider samples. Delete the loader and all
  Go code that consumes them.
- **Alternative: delete outright.** Also acceptable; git history retains them.

## 3. Execution phases

### Phase 0 — Re-verify boundary, freeze inventory

1. Re-run `git status --short`, `git diff --stat`, `git log --oneline -5` and
   confirm the tree still matches §1 (no new unrelated work has landed).
2. Re-confirm zero references to the new packages from the rest of the tree.
3. Write the rollback inventory (file-by-file disposition table from §1 plus
   the D1/D2/D3 resolutions) **before** applying any change. The inventory
   goes into the evidence doc (§6).
4. If the tree has diverged from §1 (new files, new hunks, or unrelated user
   work), stop and re-plan rather than improvising.

### Phase 1 — Remove business-specific implementation

- Delete `investigate/` entirely (report builder, canonical spec, embed
  helper, tests): failure interpretation, cause ranking, fact/inference
  models, and Investigator fixtures are business logic per §3.
- Delete `github/` entirely (per D2), except: relocate matrix raw fixtures
  per D3 **before** deleting the directory.
- Delete `spec/inputs_test.go` and `runner/inputs_test.go` in their current
  GitHub-flavored form (Phase 2 rewrites generic coverage if D1-generalize;
  nothing replaces them if D1-revert).
- No registrations, CLI commands, wizard prompts, or docs reference the
  removed code (verified zero-refs), so no further rewiring exists. Confirm
  again post-deletion with a tree-wide grep for `investigat`, `github-repo`,
  `run-id`, `get_run`, `get_jobs`, `get_logs`.

### Phase 2 — Disposition the inputs mechanism (per D1)

**If D1-generalize:**

1. `spec/types.go`: keep `Workflow.Inputs`, `WorkflowInput`, `Fixture.Inputs`;
   replace kind consts with `segment`, `scoped-name`, `integer-id`; scrub
   GitHub references from comments.
2. `spec/validate.go`: keep `checkInputs`/`checkTemplatePath` structure;
   accept the three generic kinds; sentinel `scoped-name` → `o/r` (fixed
   two-segment structure preserves the soundness proof).
3. `spec/inputs.go`: unchanged (already generic); keep.
4. `runner/inputs.go`: rename the repo branch to `scoped-name` (same
   two-segment validation/encoding), run-id branch to `integer-id`; keep
   bounds, exact-name matching, and error shapes.
5. `runner/interpreter.go`, `runner/dryrun.go`: keep wiring (already generic).
6. Rewrite `spec/inputs_test.go`, `runner/inputs_test.go` with generic domains
   (e.g. inventory/ledger paths, scoped names, integer ids) — no GitHub
   endpoints, repos, runs, or jobs. Keep the traversal, oversize, malformed,
   and off-scope injection cases: the security coverage stays, the domain
   goes. Include at least two unrelated example domains to demonstrate
   domain independence (§7 boundary test).

**If D1-revert:** file-scoped `git checkout -- spec/types.go spec/validate.go
runner/interpreter.go runner/dryrun.go` (explicit paths only — never blanket),
delete the 4 new files, and verify byte-identical restoration via `git status`
and `git diff --stat` (both empty for these paths).

### Phase 3 — Boundary proof

1. Tree-wide grep: no `github`, `investigat`, `run-id`, `github-repo`, or
   Investigator op/workflow identifiers remain in Go code, tests, or specs.
2. Contract check: `studio app` machine-readable envelopes unchanged
   (D1-generalize adds no envelope keys; `inputs`/`Inputs` are additive
   spec JSON fields — confirm no CLI contract test breaks).
3. Confirm the generic lifecycle still governs an unrelated domain via the
   existing invoice-review fixtures (proves Studio governs business
   capabilities without knowing their implementation).

### Phase 4 — Verification gates

In order: `gofmt -l` (clean), `go vet ./...`, `go build ./...`, affected
package tests (`spec`, `runner`, plus any package touched), the Prompt43
regression tests, P1-4 live-mutation refusal tests, then the complete
non-destructive suite where feasible. Record exact commands, counts, and
durations. No live GitHub/OpenRouter/OpenCode/Connector/Fly calls, no
migrations, no secrets handling.

### Phase 5 — Evidence and stop

Write `docs/prompt45-rollback-evidence.md` with all nine §8 sections, plus a
concise verdict on whether the approved baseline is restored. Report and
**stop**. Do not begin the Investigator build.

## 4. Explicit prohibitions

- No `git reset --hard`, no blanket `git checkout`, no `git clean`; only
  explicit-path deletions and explicit-path restores.
- No changes to Prompt41 S1–S8, Prompt43 remediation, P1-4 enforcement,
  config/secrets/approval/tenant/broker code, or CLI contracts.
- No deletion of `plans/prompt44.md`, `plans/prompt44_plan.md`,
  `plans/prompt44_plan_review.md`, `plans/prompt45.md`, or any evidence doc.
- No commits, pushes, provisioning, migrations, or live calls of any kind.
- No new Studio features, no Investigator implementation, no scope expansion.

## 5. Risks and fallbacks

| Risk | Mitigation |
|---|---|
| Tree diverged since research | Phase 0 re-verification gate; stop and re-plan on mismatch |
| Hidden references to removed code | Zero-ref grep before and after; build + vet + full suite as backstop |
| D1-generalize introduces subtle contract drift | Additive-fields-only rule; existing CLI contract tests must pass unmodified |
| Over-deletion of shared helpers | Nothing is shared (zero refs); deletions are explicit paths, reviewable in `git status` |

## 6. Acceptance checklist (§9 mapping)

- [ ] No Investigator business logic in Studio core (grep + review).
- [ ] Only domain-agnostic infrastructure retained (D1/D2/D3 resolutions
      recorded with justification).
- [ ] Prompt43 functionality intact (regression suites green).
- [ ] P1-4 refusal re-verified (existing tests green).
- [ ] No unrelated work discarded (inventory vs final `git status`).
- [ ] `docs/prompt45-rollback-evidence.md` complete (9 sections + verdict).
- [ ] No live operations performed (explicit confirmation).
- [ ] Execution stopped at the restored baseline; no Investigator build begun.
