# WU-BC verification step 1 report — §10.5 row re-verification (read-only)

Target: `main` @ `b06bf9820393018ae99a39c09ab25970a41919e3`.
Method: delegated to an isolated read-only subagent; every cited test
body opened and read (no trust in names or prior reports). Parent
session additionally executed the T2 suite fresh (see addendum in
rows file).

## Result

All 28 §10.5 rows re-derived: **complete 4 · partial 15 · missing 7 ·
N/A 2.** Full per-row evidence (file:line implementation + test cites,
exact deltas) in `rows.md` in this directory.

Missing (capability absent — implementation required in WU-BC step 2):
rows 2 (B handler deadline), 6 (B durable cancel), 7 (B K3 tick entry),
19 (C CancelBatch), 20 (C K3 batch/item), 25 (admission/class
cross-check), 26 (approval/review class binding).

**Verdict: B/C RUNTIME COMPLETE is BLOCKED** (unchanged from plan).
No code, migration, or test was modified by this step.

## Tiers

- T1: `go test ./kerneltest/ -race` ok (subagent); read-only.
- T2: `task kernel:test:db` ok on PG16 + PG18 (parent, fresh).
- T3: N/A (WU-BC runtime boundary per exec plan).

## Carried to WU-BC step 2

- Implement the 7 missing capabilities + 15 narrowed partial deltas.
- Add `-race` to the PG leg (or record why not) before the M5 gate.
