# Adversarial Review v2 — Unified Local Test Lifecycle (prompt81/prompt2)

Target: `5cab22a` → `bba8d67` (implementation) + `2738680`
(evidence publication) on `vision-v2.2`; review diff `936354b`
through `bba8d67` plus the publication commit.
Review date: 2026-12-08. Method: 6-angle research workflow
(identity, contract, cleanup/keep, lanes, guard/strategy,
evidence) + independent critic + synthesis; all decisive claims
re-verified by the reviewer against source. Read-only: no code
modified, no containers touched beyond read-only listing, peer
files unopened.

## 1. Verdict: APPROVE WITH CONDITIONS

The in-diff lifecycle is structurally sound and its exact-SHA
core is proven (fingerprints, counts, digests, and the red /
keep / collision / concurrent / SIGINT live drills), with no
unguarded production/shared mutation path in the active lanes.
Not PASS: the namespace assumption, StartTicks-error
conflation, and enforceability gaps are normative and must be
documented/fixed. Not BLOCKED: no in-diff unsafe path was
found, and the v1 red-exit leak is genuinely fixed.

Binding conditions (finite; §9): document the single-namespace
assumption (F2); discriminate or justify StartTicks errors
(F1); fix the CanVerify overclaim + matrix case (F3); curate
kernel-shard patterns (F8); enforce parked lanes (F7); fix doc
accuracy drifts (F9–F11); correct evidence wording (F15).
Explicitly NOT conditions (tracked separately): peer-blocked
shared worktree, B5/B6 first live runs, k18 Neon proofs.

## 2. Commit identity and reviewed scope (all verified)

- Branch `vision-v2.2`; local HEAD `2738680` == remote
  `origin/vision-v2.2` (`2738680999584c9b1d31759eb9cf294b0ad744c5`).
- Linear ancestry confirmed: `936354b` → `5cab22a` →
  `bba8d67` → `2738680`, no intervening commits.
- `5cab22a`: 27 paths (G1–G7 implementation).
- `bba8d67`: 5 paths, all modified within the same set
  (gofmt + allowlist counts; verified subset).
- `2738680`: PROVED evidence-only — 21 files, all status A,
  all under `plans/evidence/`, +4892/−0, zero code/Taskfile/
  CI/config changes.
- Implementation SHA under proof: `bba8d67`. Exactly 3 proof
  bundles attest it (06:36/06:39/06:41); the other 43 in-tree
  proofs attest 12 older SHAs (historical, expected).
- Review boundary `936354b..bba8d67` == the 27-file set; the
  publication commit adds nothing to it.

## 3. Lifecycle ownership map

Common contract: `internal/testlifecycle` owner labels
(`managed/pid/startns/boot/lane`); sweep discovers by managed
label only, lane-agnostic. Per-lane:

| Lane | Emission | Owner | Normal cleanup | Abnormal → reconciliation |
|---|---|---|---|---|
| devtest (local gate) | Go `OwnerLabels`, `studio-devtest-pg18-<pid>-<6hex>` | `dev test` process | bounded reap (90/60/30s) | labeled orphan → next preflight |
| B1 validate | Go labels, `studio-validate-<pid>-<hex>` | server process | daemon `--rm` (5m ctx) | inner 3m timeout → `--rm`; leftovers swept (proven live, T4) |
| B2 sandbox.Runner | Go labels, `phase-d-run-<hex>` | calling process | `defer rm -f` + timeout kill | SIGKILL strands to next sweep (fake-level only) |
| B3 migratedb | Go labels, `vb-pg-<pid>-<hex>` | test binary (`sync.Once`) | TestMain `rm -f` | timeout-kill strands to next sweep (fake-level only); pre-contract `vb-ambiguity` manual-only forever |
| B4 pgprobe | Go labels, `studio-versionprobe-<nano>` | testdb binary | `t.Cleanup rm -f` (registered pre-create) | go-test-timeout kill strands to next sweep (fake-level only) |
| B5 runtime-sh | shell labels, `ap1-pg18-$$-RAND` | script pid | `trap EXIT rm -f` | SIGKILL strands to next sweep; live run NOT RUN |
| B6 sos-bootstrap | shell labels, `vision-sos-bootstrap-$$-RAND` | script pid | `trap EXIT/INT/TERM rm -f` | as B5; live run NOT RUN |
| B7 miniapp1 | NONE (unlabeled, mutable tag) | human (manual) | manual `db:down` | PARKED comment-only; invocable (F7) |
| B8 hostexec | NONE (own regex sweep) | broker daemon (uninstalled) | own manager | explicitly latent, un-activated |
| estimator:db | NONE (unlabeled, mutable tag) | human (manual) | manual down | manual-only header, comment-only (F7) |

No active bypass found: direct `go test ./pgstore/` stays
in-test guarded; Neon flags refused (`dev.go:839-843`);
legacy runner has zero callers; lane registry empty
fail-closed; parked/manual/hostexec/legacy explicitly
out-of-contract.

## 4. Lifecycle state analysis

- **Red exit: FIXED.** Red gates return `silentExit`; the single
  `os.Exit` lives in `main` after defers (`main.go:24,27`).
  Proven live (`TestDevTestRedGateReapsContainer`).
- **Bounded cleanup:** 90s parent / 60s sweep / 30s per-rm on an
  independent context; continue-on-error with truthful
  removed/kept/failed accounting. Gap: `os.RemoveAll(runDir)`
  outside the budget chain (F6, local-FS only).
- **First signal:** cancels, SIGKILLs child, reaps, reports —
  proven live. **Second signal:** deliberate documented
  abandon via exit(130/143), proven at seam only; deferred up
  to ~90s if it lands during the backstop; live e2e unproven
  (F5 INFO).
- **Identity:** Dead requires positive proof (ESRCH / tick
  mismatch / boot mismatch); everything else Unknown→kept,
  pinned by a 21-case matrix. Caveats: StartTicks errors
  conflated (F1); cross-namespace unstated gap (F2);
  ESRCH-before-CanVerify comment overclaim (F3).
- **Collision:** fail-closed on all six paths (live drill for
  live incumbent); created-gate prevents refused-incumbent
  removal. Residual: reap-by-bare-name window (F4).
- **Keep:** D3 exemption precedes verdict in safe mode only;
  running-kept persistence + explicit release proven live.
  Stopped-kept vanish via `--rm` (F13, document).
- **SIGKILL:** strands at worst a labeled orphan, reaped at
  next safe reconciliation. No independent supervisor —
  cleanup-at-next-reconciliation, stated plainly.
- **Non-/proc:** documented keep-everything degradation, never
  false support (modulo F3's comment).

## 5. Local testing strategy assessment

Categories verified accurate with canonical commands,
prerequisites, ownership, cleanup, skips, and evidence:
hermetic/unit (fail-closed both directions),
Docker-backed (`dev test` full db gate — see F9 wording),
DB-backed (PG18-only, prod refused), sandbox/build
(digest-pinned), hosted/owner-infra, parked/manual-only.
Hunts found: no mutable tags in active Go/shell paths, no raw
committed DSNs outside tests/samples, no silent skips (every
skip names its precondition), no runner/guard bypasses.
Distinguished: clean-tree hermetic gate (proven) vs
peer-blocked shared worktree (separate dependency) vs local
Docker gate (proven) vs hosted/Neon (correctly NOT RUN here).
Accuracy drifts: `dev:test (full)` wording (F9), 19-vs-20
package count (F10), `LabelLane` list (F11).

## 6. Adversarial test matrix (23 rows)

| # | Scenario | Result |
|---|---|---|
| 1 | Red gate reaps + nonzero exit | PASS (live) |
| 2 | Bounded cleanup (90/60/30, indep ctx) | PASS (live; F6 residual) |
| 3 | First signal cancels + reaps + reports | PASS (live) |
| 4 | Second signal escapes 130/143 | PASS AT SEAM ONLY (live NOT TESTED) |
| 5 | Second signal during backstop immediate | NOT TESTED (deferred ≤~90s) |
| 6 | PID reuse → Dead | PASS (matrix) |
| 7 | Reboot → Dead | PASS (matrix) |
| 8 | ESRCH → Dead | PASS (matrix; ESRCH+!CanVerify combo NOT TESTED) |
| 9 | EPERM → Unknown | PASS (matrix) |
| 10 | Unexpected signal error → Unknown | PASS (matrix) |
| 11 | Empty/malformed pid/start/boot → Unknown | PASS (matrix) |
| 12 | !CanVerify live → Unknown | PASS (matrix) |
| 13 | StartTicks-error-after-Signal0 → Dead | FAIL (conflation; F1) |
| 14 | Cross-PID-namespace | NOT TESTED + structural gap (F2) |
| 15 | Collision: live refused + preserved | PASS (live) |
| 16 | Collision: foreign/unverifiable refused | PASS (fake pins) |
| 17 | Legacy safe-invisible, force-only | PASS (fake) |
| 18 | Keep survives + explicit release | PASS (live; running-only) |
| 19 | Force overrides keep/live, never own/foreign | PASS (fake) |
| 20 | ownName never removed | PASS (fake, incl. force) |
| 21 | Concurrent runs isolated, zero residue | PASS (live) |
| 22 | Per-lane emission + Go/shell consistency | PASS lanes 1–5 (pins + re-run); B5/B6 code-only (NOT RUN live) |
| 23 | Orphan reconciliation by common sweep | PASS live B1; fake B2–B6; live B2–B6 NOT TESTED |

## 7. Findings

- **F1 — Medium:** `internal/testlifecycle/testlifecycle.go:161-166`
  returns Dead on ANY StartTicks error (ENOENT conflated with
  EACCES/corrupt); test pins generic errBoom, not ENOENT.
  Violates D2 positive-death (contract §2 lists unreadable
  facts as unknown-causes). Practical severity negligible
  (same-user stat fails only on exit; foreign-uid exits
  earlier via EPERM→Unknown). Fix: discriminate
  ENOENT→Dead, else→Unknown + pin both. (Reviewer-verified.)
- **F2 — Medium:** no PID-namespace comparison anywhere;
  `CanVerify` passes in-container; contract never states the
  single-namespace assumption. Containerized Studio would
  label container-local pids a host sweep could wrong-dead.
  No repo evidence of split-namespace deployment. Fix:
  document + file namespace-detection follow-up.
  (Reviewer-verified absence.)
- **F3 — Low:** `testlifecycle.go:125-127` (+
  `devtestreap.go:23-24`) overclaim CanVerify=false ⇒
  keep-everything, but ESRCH→Dead precedes the gate
  (`:137-140` before `:149-151`). Safe direction; untested
  combo. Fix comment + matrix case. (Reviewer-verified.)
- **F4 — Low:** reap removes by bare name without label
  re-check (`devtestlocal.go:237-241`); cross-run kill needs
  external rm + exact-name reuse (recycled pid + 1/16M or
  test-only fixed name). Compensated by unique naming +
  created gate. No test covers the window.
- **F5 — Low:** second signal during `backstop()` deferred
  up to ~90s (`devtestreap.go:240-248` + cap-2 buffer);
  escape works, not immediate; untested.
- **F6 — Low:** `os.RemoveAll(runDir)` outside timeout
  budgets (`devtestlocal.go:242`); local-FS only, unpinned.
- **F7 — Low:** parked lanes comment-only:
  `Taskfile.miniapp1.yml:1-13` header vs invocable
  `miniapp1:db:up` (`:36-37`, blind rm + unlabeled mutable
  tag) via root include (`Taskfile.yml:14`); same shape
  `estimator-pg`. Add `internal:true` or failing
  precondition. (Reviewer-verified.)
- **F8 — Medium (fail-closed, not a safety hole):**
  `scripts/mompop/kernel-shards.sh:83-86` KSH patterns omit
  the 3 guard tests, so `kernel:test:db:neon` exits 2 before
  sharding. Curate patterns. (Reviewer-verified.)
- **F9/F10/F11 — Low:** strategy-doc accuracy (`dev:test
  (full)` wording, 19-vs-20 packages, `LabelLane` list).
- **F12–F15 — Info:** `--force`-without-`--prune` ignored;
  keep persistence running-only; collision design notes;
  evidence wording overstatements (S3 shell-syntax, F2
  double-signal; soften to asserted-/seam-only).

## 8. Evidence assessment

**Proven:** exact SHA + linear ancestry + evidence-only HEAD;
fingerprint byte-identity (independently recomputed incl.
symlink); all bundle counts by recount (360/0/4, 139/0/0,
21/0/3, 22/22 lifecycle, kernel 200/53/8 + policy);
PG18 5-way digest identity + Go/PG16 pins (re-verified
literals); same-run transcript/bundle linkage; code-level
guards, lanes, pins.
**Asserted-only (transcript, no bundle):** DURING=1/AFTER=0
(AFTER covers the `studio-devtest` prefix only — correctly
scoped, not every lane), prune 1/0/0, B1 attribution
(strongly corroborated), migratedb 47.7s, T8/T11 drills, F1
repro, S3 shell-syntax.
**NOT RUN (conceded):** B5/B6 live, k18 Neon, OD-2/OD-5/W9/W10.
Transfer to HEAD holds (empty lane-path diff).

## 9. Minimal remediation recommendations

1. Document single-namespace assumption (F2) + follow-up.
2. Discriminate StartTicks errors or justify in contract §2 (F1).
3. Fix CanVerify comments + matrix case (F3).
4. Curate KSH patterns; fix doc counts/lists (F8–F11).
5. Enforce parked lanes (F7).
6. Soften S3/F2 evidence wording (F15).
Tracked, non-blocking: B5/B6 watched runs, B2–B4 live demos,
live double-signal e2e, machine artifacts for transcripts.

## 10. Direct answers

**A.** Yes for active lanes — one schema, one label-discovered
sweep, no active bypass. Out-of-contract by design (and
documented): parked/manual, hostexec-latent, vb-ambiguity,
legacy pre-label. Parked enforceability is comment-only (F7).
**B.** Yes with F1/F2/F3/F5 caveats: red/bounded/signals/
reuse/reboot/unknown/collision/keep/reconciliation are
structurally correct as analyzed in §4.
**C.** No unguarded production/shared mutation path found in
the active diff; kernel guard is guard-first and fail-closed
with no second-DSN bypass. Residuals: deliberately-stamped
prod passes by design; `test:db` lacks countcheck; two
removal sites act without per-target re-verification
(compensated, F4).
**D.** COMPLETE is substantiated for `bba8d67` with split
confidence: proven (SHA, identity, counts, digests,
linkage, guards/lanes/pins); source-only (B5/B6, B2–B4
recovery, parked/hostexec); untested (namespace, live
2nd-signal e2e, combos, windows); owner-deps correctly
NOT RUN. Asserted-only transcripts corroborate.
**E.** Residual guarantee: SIGKILL strands at worst a labeled
orphan reaped at next safe reconciliation; second signal
abandons via 130/143 (deferred ≤~90s in backstop); partial
setup leaves nothing unowned; running-kept survive every
safe reconciliation until explicit `rm -f`; legacy
safe-invisible/force-only; non-/proc documented
keep-everything (modulo F3); guarantee holds within one
PID+boot domain (F2 unstated).

## 11. Review-discipline notes

Read-only throughout; no containers created, stopped, or
removed; no Neon contact; peer files unopened (hence
`devseedui.go` docker behavior and the 7-vs-8 skip detail
stay explicitly unverified and isolated from the verdict).
No tests executed by this review; verdicts rest on inspected
bodies (reviewer re-read every decisive file:line: ancestry,
evidence-only status, proof SHAs, os.Exit inventory,
ClassifyOwner, namespace absence, digests, keep exemption,
KSH patterns, parked headers) plus in-commit artifacts.
