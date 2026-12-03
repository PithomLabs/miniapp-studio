# ADR-0001: Remove the dead geninput/genbuild production lane (D4)

**Status:** Decided (WU-0, `plans/prompt68.2_plan.md` §13). Removal execution requires its own Owner authorization; this record authorizes nothing.

**Date:** 2026-12-03. **Target commit:** `b06bf98` (`main`).

## Context

Two MiniappSpec generation lanes exist in the tree. The live lane is
`wizard.Run` → `generate.Generate` (declaration-only LLM output, exactly-one
verified `miniappspec.json`, Studio provenance stamp). The second lane,
`geninput.Validate` + `genbuild.Build` (model input → deterministic builder),
was reported as having no production callers ("undispositioned").

## Reference proof (target commit, reproduced in `plans/evidence/wu-0/`)

- `go list -deps ./cmd/... ./wizard/... ./generate/... ./server/...`:
  no `geninput`/`genbuild` in any dependency closure.
- Reverse-import scan over `./...` (excluding the two packages themselves
  and `*_test.go`): zero production importers.
  - `genbuild/genbuild.go` imports `geninput` (internal to the dead lane).
  - `internal/schemaeval/eval.go` mentions `geninput.Validate` in a
    TEST-ONLY package comment; it imports no production code.
  - `spec/primitives.go` mentions `genbuild.Build` in comments and an
    error string only; not a caller.
- Remaining references are plans/docs and the packages' own tests.

## Decision (D4)

Remove the dead `geninput`/`genbuild` production lane in a separately
authorized cleanup step. The approved MiniappSpec → local-agent Go
generation workflow (WU-GEN) is the single planned source-generation path.

## Consequences

- Removal must delete the packages, their tests, and their testdata, and
  must fail if any production reference reappears (re-run this proof).
- Plans/docs references stay untouched (historical record).
- `spec/primitives.go` comment/error-string mentions may be reworded at
  removal time; no behavior depends on them.
