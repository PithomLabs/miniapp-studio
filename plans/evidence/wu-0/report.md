# WU-0 completion report — Records and baseline truth

Target: `main` @ `b06bf9820393018ae99a39c09ab25970a41919e3` (reconfirmed at start; unchanged).
Worktree at start: 1 modified (`plans/roadmap8.3_status.md`, pre-existing
append) + 6 untracked prompt68 planning docs; no implementation dirt.

## Files changed by this unit

- `go-plane-prereqs.md` (new): N3 note verbatim from
  `personal_project:miniapp-studio/go-plane-prereqs.md` + provenance header.
- `docs/adr/0001-remove-dead-genbuild-lane.md` (new): D4 decision record.
- `plans/roadmap8.3_status.md` (append-only): dated WU-0 reconciliation note;
  pre-existing content byte-preserved.
- `plans/evidence/wu-0/` (new): this report + `callgraph-genbuild.txt`.

## Steps and results

1. N3 note placed verbatim; technical requirement unaltered. `HasGoFiles`
   verified still false-on-error (`admit/closure.go:71`); 4 call sites in
   `cmd/studio/appreview.go` (125, 231, 264, 338) all no-manifest
   tripwires. Source fix NOT implemented (out of scope by design).
2. `geninput`/`genbuild` call graph proven empty of production callers:
   `go list -deps` over cmd/wizard/generate/server → 0 references;
   reverse-import scan over `./...` (excl. the packages + tests) → 0;
   only in-lane import (`genbuild` → `geninput`), test-only comment
   (`internal/schemaeval`), and comment/error-string mentions
   (`spec/primitives.go`) remain. Transcript:
   `plans/evidence/wu-0/callgraph-genbuild.txt`. D4 recorded; removal
   itself needs separate authorization (not done here).
3. Status doc reconciled only where verified: N3 row now satisfied;
   nested-module claim re-verified (`kernel/go.mod` declares
   `github.com/PithomLabs/miniapp-kernel` in-tree); mom_n_pop
   planning-only claim re-verified (4 files, 0 `.go`). All other claims
   explicitly marked not re-verified.

## Tiers

- T1: docs audit + `go list` reference proof (above). No unit tests apply.
- T2: N/A (no database boundary crossed).
- T3: N/A (no external boundary crossed).

## Gaps / decisions

None. No frozen-boundary contact. Rollback: delete the three new files'
WU-0 additions (revert the appended note block).
