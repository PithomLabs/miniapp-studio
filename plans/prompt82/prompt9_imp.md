# Prompt9 execution — completion report

**Baseline → final:** `vision/v02-impl` @ `2e93eb1` → **`e9b013b`** (5 commits, no push). All `AGENTS*.md` read in full mid-execution per owner instruction.

## Commits

| SHA | Scope |
|---|---|
| `1596a3e` | R-01 + R-06 (`t1/config`) |
| `f5baa7c` | R-05 (`runtime/fx`) |
| `8cd3729` | R-02 + R-03 (`admit`, `t1/config`) |
| `bd47c04` | G2-02 design package |
| `e9b013b` | Closeout evidence |

## R-01–R-06 dispositions

- **R-01 LANDED** — Secret-branch validation errors (`typed.go` checkValue/checkBounds/checkFormat) never echo raw or parsed values, load + Reload. Red-proven: pre-fix error contained the sentinel; post-fix withheld. Non-secret diagnostics preserved.
- **R-06 LANDED** — `Snapshot.String()/GoString()/MarshalJSON` render `Redacted()` only; sentinel absent from `%v/%+v/%#v/%s`/JSON. O-01 false "OPAQUE REFS" wording corrected in code (`Ref()` = raw value, never log/serialize/Role 2a).
- **R-05 LANDED (owner safeguard honored)** — `Dispatching→Dispatching` added solely as the EvReconcileFailed hold-recording edge. Verified it runs the state-guarded CAS UPDATE (`dispatch.go:292-295`): persists reconciler owner + verdict evidence; a stale hold loses cleanly (`won=false`) without overwriting a finished record — proven by a dedicated PG18 leg. No other transition touched; no production reconciler wiring (D-02 → G4).
- **R-02 LANDED disposition (owner safeguard honored)** — `Deprecated:` shims (zero production callers verified; removal tracked for freeze) + new admit rule `config/no-legacy-load` with import-qualifier resolution. Demonstrated both ways: 4 rejection fixtures fire; strict path, other-path same-name packages, receiver methods, `admit:allow`, and `_test.go` files pass; `TestFrameworkDotenvClean` over sdk/runtime/t1/kernel stays zero-finding (framework internals permitted). Red-proven by disabling the wiring.
- **R-03 LANDED** — `CheckRole`: ui-edge rejects Authority fields like 2a; empty-role legacy skip documented; no fabricated G4 role signal (D-01 intact).
- **R-04 / O-02 tracked-only** (per agreed scope; recorded in design §I + tracker).

## Tests actually run

- `task t1:test` — **clean 214/22/0** (pin 211→214 deliberate, +3 tests)
- `task runtime:test` — **clean 55/242/6**; `task runtime:test:db` — **PASS** on disposable Docker PG18; targeted `TestReconcileDispatchDB` verbose **PASS 0.24s observed** (executed, not skipped)
- `task dev:test` (P7) — **pass=242 fail=0 skip=3, exit 0**, transcript `plans/evidence/test-overhaul/localgate-20261211T033703Z-p1708343/`
- `./scripts/ci/hermetic-gate.sh` — **clean (49 classified skips, 0 failures)**; `go test ./admit/` full package ok
- **NOT RUN:** `kernel:test`/`sdk:test` (modules untouched; predecessor greens at `2e93eb1` carried, labeled as carried), `policy:check` (no dependency changes), hosted Neon/Fly (owner-terminal G6 only)

## Evidence & artifacts

- `plans/evidence/v0-2-0-impl/r01r06-secret-safety-v1.log`, `r05-dispatch-hold-v1.log`, `r02r03-legacy-uiedge-v1.log`, `g2-02-design-v1.log`, `prompt9-closeout-v1.log`
- **Design:** `plans/prompt82/g2-02-design.md` (§12 A–I; missing `c4-credentials-v1.log` recorded in §0, C4 sourced from V3 §12 + `prompt4.md:330-350`; all interfaces marked PROPOSED vs existing with `file:line`; `fx.Conn` untouched)
- **Tracker:** main-worktree `todo.md` updated (verdict, R-lines, F1 note, G2-02 design [x]/implementation [ ], activity log) — file is untracked on that worktree's branch, so it rides that worktree's normal process; unrelated dirty files there untouched

## Remaining

- **Dependencies:** D-01 (G4 role manifest), D-02 (G4 reconciler wiring), D-03/G2-05/G2-06 (rotation execution, in-flight revocation residual, discarded provider refresh rotation), G2-03 grant mapping ratification.
- **Owner-only decisions:** authorize G2-02 implementation card; push timing for `vision/v02-impl`.
- **Next implementation-ready card:** **G2-02 implementation** (fx `CredentialMinter` seam per design §C) — not started, per owner boundary.
