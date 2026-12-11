# Milestone report — G2-07 factor-gap closure

**HEAD:** `111d99a` on `vision/v02-impl` (local only; push of `954cb3e..111d99a` requires your range approval per AGENTS_DEVT.md §6 — not yet requested/granted for this range).

## Landed this turn

| SHA | Scope |
|---|---|
| `954cb3e` | **Factor IV** — admit `config/no-embedded-dsn` (any postgres DSN literal in Miniapp prod code fails; env-driven config unaffected; framework self-scan clean) |
| `6c1306e` | **Factor XI** — observe value-pattern scrubbing (Bearer/DSN-password/key=value), `api_key` denylist gap found by new test and closed, retention/cardinality doctrine in `doc.go` |
| `111d99a` | **Factor VIII doctrine + G2-07 closeout** — per-component bounds inventory/rules; 12-factor disposition record |

## Dispositions (per c1 matrix ownership — nothing dropped)

- **III** closed earlier (G2-01 + N-06) · **IV** admit gap closed now (deploy contract → G5) · **XI** framework slice closed now (per-app conformance remains app-side guidance) · **VIII** doctrine closed now
- **I→G3, II→G1+G3, V→G3+G4, VI→G4/G5, VII→G4, IX→G4, X→G5/G6, XII→G4/G6** — remainders owned by their matrix-assigned cards, recorded in `g207-closeout-v1.log` + tracker (G2-07 marked `[x]` *as scoped*, with remainders explicitly tracked — not claimed as fully built)

## Gates observed

admit full suite PASS · observe tests PASS (incl. new scrubbing suite) · `t1:test` **clean 216/22/0** · `runtime:test` **clean 61/256/6** (pins curated per new tests). **NOT RUN:** PG18 lanes this turn (no DB-code changes in IV/XI slices — admit/observe are hermetic; last full-lane PASS stands at `ad00da3` range), P7 (no dependency/count impact beyond t1 pin — labeled NOT RUN, not carried as fresh), hosted lanes (owner-terminal).

## Next

**G2-08** Capability authorization boundary per mandate DAG — but note `AGENTS_DEVT.md` §6: commits `954cb3e..111d99a` are **not yet push-approved** (your approval covered through `ad00da3`). Say the word on either range approval or G2-08 proceed-to-implement locally; I continue local work under the mandate regardless and will queue the push for your range approval at the next checkpoint.
