# Re-review — W1 Remediation Verification (P6 round 2) — Report v1

**Round-1 report:** `plans/adv_review_prompt_devtest.md` (CHANGES REQUIRED).
**Brief:** `plans/prompt_devtest_rereview.md`. Design authority: w1-plan,
g-matrix, locking-note (all v1, re-read). Mode: independent, read-only;
builds/tests to `/tmp` only. No fixes implemented.

## 1. Baseline and scope reviewed

- HEAD `8df9d32` (`main`). Final state: 104 status entries; tracked diff
  43 files (+451/−969). Remediation delta vs round 1: `000044` pair (new),
  `orch/grant_audit_test.go` (new), `scripts/w1/hold-renew.sh` +
  `scripts/w1_test.go`, `envelope/envelope.go` + `envelope_test.go`,
  `orch/{orch,bridge,budgets,dedup,freeze,journal,leases,outbox,reaper,
  recover,unknown,revoke}.go` (reservation lines), `orch/logic_test.go`,
  `orch/store_test.go`, `orch/recover.go` (comment), `store/
  provision_guard_test.go` (needle), `fly/sprites.go` (comments).
- **Mid-review activity (bounded, verified clean):** a peer session saved
  `orch/recover.go` (comment-only addition) and touched `orch/
  store_test.go` during this review (epoch-verified); both were re-read
  after the saves and all claims below are against current content. A
  final newer-than-marker sweep shows zero further drift. No live
  G15 re-run landed (`plans/w1/evidence/` still 19 files, same names).
- Out of scope and NOT cleared: WU-3, RV-F2a/RV-F2b, G-F2-1, D6,
  production v4 consumers/authorization. Unchanged from round 1.

## 2. Per-finding re-verdicts

### W1-P1 (renew false-positive): CLOSED

- Rule is now exactly `post==201 AND delete_ok AND present AND
  (fresh OR after>=before)` with `delete_ok = (204) or (404 and fresh)`
  (`hold-renew.sh:96-100`) — matches the required rule, including the
  fresh-path semantics.
- Stub faithfully 409s POST-on-existing; stuck-renew case asserts exit 1
  with the mechanism documented in-test. `TestW1*` green.
- Adversarial proof (in `/tmp` copies, tree untouched): POST-500 variant
  → exit 1; DELETE-500 + POST-201 + tie variant → `verified_renewed:
  false`, exit 1. Read-before blindness cannot false-pass (post/delete
  gates carry the proof independently of `before` accuracy).
- Residual: live re-proof with the fixed script still pending (G15 evidence
  predates the fix; prior renews were true positives, so old evidence stands).

### W1-P2 (lease DELETE grant): CLOSED

- `000044` pair is a clean GRANT/REVOKE with accurate comments; ordered
  last (043 is previous max); `000038` verified unedited (no DELETE +
  older mtime). Down migration symmetric.
- `TestGrantCoverage` passes; verb→grant map verified accurate table by
  table against the Go code; studio_app-only grantee enforced.
- Adversarial proof: `/tmp` copy with `000044.up.sql` removed → test fails
  naming exactly `studio.orch_leases missing DELETE grant`.
- Residual: app-role execution proof needs Neon (test is static); 000044
  application pending owner `task dev:migrate`.

### W1-P3a (envelope dup/size): CLOSED

- `rejectDuplicateKeys` mirrors the proven house walk (ordering: size →
  dup → strict decode), depth-bounded by the stdlib decoder; 1 MiB cap
  first with house-mirror comment. Per-envelope dup cases + array-value
  negative control + exact-boundary size tests, all green.
- Adversarial proof (`/tmp` tests): receipt dup refused; sibling same-keys
  pass; 20K-deep nesting fails closed via strict decode (walk stays silent).
- Judgment (as briefed): beyond-draft strictness is ACCEPTABLE without a
  contract version — fail-closed narrowing, zero producers/consumers to
  break, flagged in code for architect confirmation.
- Nits (non-blocking): header COMPLETIONS list omits dup/size (only the
  function comment flags them); no drift-pin test vs `spec.MaxSpecBytes`.

### W1-P3b (tenant reservation): OPEN — narrow miss, new P3 below

- 25 direct `checkTenantID` sites verified, each the first statement
  (line-adjacent to its func); `AppendSystem` confirmed the sole
  exemption (required by `JournalRecorder`); reservation table (25 rows,
  nil-DBTX technique) + `ValidTenantID` table green; my 26-entry
  empty-tenant sweep (incl. transitive `CheckFrozen`) all refuse.
- Gap: `orch/revoke.go:CheckCredential` takes `tenant` but has no check —
  it reaches broker SQL on reserved tenants, violating the brief's
  "no entry can reach SQL on a reserved tenant" and leaving
  `AppendSystem` not actually sole. Outcome fail-closed in practice
  (no `global` broker enrollment exists; no callers exist). Filed as
  **R2-P3a** (P3): add the one-line check + reservation-table rows for
  `CheckCredential` (and `CheckFrozen`, currently transitive-untested).
- Counting note: implementation guards 25 direct sites; the brief's "24"
  appears off-by-one (unclear which entry it excludes). Material gap is
  only `CheckCredential`, regardless of counting.

### W1-P3c (reaper windows): CLOSED, with new residual P3

- Specified remediation complete: retention doctrine comment (horizon +
  claim TTL, W2 pinning declared), `checkWindow` refusal on all four
  entries before SQL, genuine backdating in `TestReaperDryRunPurgeDB`
  (2h age, 1h windows), DB-free refusal tests green. No production
  callers exist, so "no production path passes a destructive window" holds.
- Residual (new finding **R2-P3b**, P3, execution-proven): sub-second
  positive windows truncate (`float64(d/1e9)` → 0) and degenerate to
  purge-all — demonstrated in `/tmp` (500ms window reaches SQL). Same
  pattern exists in outbox `Claim`'s TTL (immediate full reclaim).
  Fix: ceil to seconds or refuse sub-second + test. `Claim` needs the
  same treatment (flagged as follow-up; outside W1-P3c's file scope).

### W1-P3d (bridge transitions): CLOSED

- Edge table (retired terminal), atomic predecessor filter
  (`state = ANY(...)`, race-safe under row locking), same-identity
  re-register refusal with new-identity recommission path — all sound.
- Tests: `TestBridgeEdgesTerminal` pins the table (retired empty, six
  edges, no unknown states); `TestBridgeRegisterCheckDB` covers
  illegal/resurrect/recommission (DB execution pending with the batch).
- Recommission design judged sound: new identity required (auditable),
  state resets to provisioning (must re-earn ready), allow-list
  re-verified; concurrent recommissions linearize harmlessly.
- Noted (by design, not a gap): same-state re-set refused (verified no
  self-edges); diagnostic SELECT can mislabel under races but outcome
  stays refusal-correct.

### W1-P3e (guard needle): CLOSED

- `dbenv` needle added; header comment now states direct-import scope
  explicitly and records symbol-level graduation as future work. Claim
  matches enforcement exactly. Test green.

### W1-P3f (mutex comment): CLOSED

- Both comments (`chkMu` field + `CreateCheckpoint`) now qualify
  in-process scope and state the cross-instance lease prerequisite.
  Verified textually; behavior unchanged (was already correct in-process).

## 3. New findings

- **R2-P3a (P3)** — `CheckCredential` bypasses tenant reservation
  (`orch/revoke.go:18-30`). Scenario: future in-path caller passes
  reserved `global` (or a `global`-named tenant pre-W2-reservation)
  with a broker enrollment present → authorization verdict issued for
  the control namespace. Root cause: omission from the per-entry sweep
  (interface takes tenant but reads as "delegating"). Regression test:
  reservation-table rows for `CheckCredential` + `CheckFrozen` with nil
  source/DBTX asserting `ErrReservedTenant`. Fail-closed today (no
  enrollments, no callers) — non-blocking.
- **R2-P3b (P3)** — sub-second reaper windows truncate to purge-all
  (`orch/reaper.go`, `float64(d/time.Second)`; same pattern
  `orch/outbox.go:70`). Scenario: a future caller passes 500ms →
  interval 0 → purges/dry-runs all terminal rows. Execution-proven in
  `/tmp`. Fix: ceil sub-second up (or refuse <1s) + boundary tests;
  apply the same to `Claim`'s TTL. Non-blocking (no callers).

## 4. Carried conditions (re-verified current)

- Orch DB suites (15 tests incl. reworked reaper/bridge paths): code
  re-inspected (backdating shapes, edge paths, tenant predicates all
  correct); execution still requires the owner Neon batch (a peer run
  was observed in flight; results not in-tree, not used).
- 000044 application: owner `task dev:migrate` only; pair sound.
- G15 live re-proof with fixed scripts: pending (evidence set unchanged).
- `TestNoProdDbenvImport`: still fails identically (same offender);
  pre-existing, unrelated.
- Full offline suite: green except the above; `go vet ./...`, `gofmt`,
  `/tmp` builds, `-race` selections all clean.

## 5. Verdict

**APPROVED WITH CONDITIONS.**

- Blocking C1: W1-P3b closure — add the `CheckCredential` (+ `CheckFrozen`
  row) reservation coverage; the named acceptance ("all entries", "no entry
  reaches SQL") verifiably fails without it. Closure evidence is the green
  table (no re-review needed for this 5-line fix).
- Non-blocking C2: R2-P3b closure — sub-second window handling in reaper
  (+ `Claim` TTL) with tests; specified P3c acceptance is met, this hardens
  beyond it. May ride with rationale; must land before any reaper scheduler.
- Blocking C3: owner Neon batch PASS for the orch DB suites (15 tests);
  SKIP is not PASS. (Observed at report time: a peer `devtest3.log` run is
  actively in flight — mid-migration, growing; its results are not in-tree
  and were not used. Re-check the finished log before closing C3.)
- Blocking C4: G15 live re-proof with the fixed renew script (one genuine
  advance run evidencing del+post+advance); stub refusal evidence already
  in-tree covers the negative leg.
- Non-blocking: P3a nits (header list, drift-pin test); carried
  pre-existing items (dbenv test, server-suite slowness).
- Not authorized or cleared: commits, merges, WU-3, production, cutover,
  D6, live operations beyond the already-owned Neon/renew procedures.

## 6. Blocked work (precise)

1. G15 closure: C4 live re-proof.
2. Orch rollout reliance: C3 Neon PASS + C1/C2 fixes landed.
3. Persistent branch: 000036–044 application via owner migrate.
4. W2 intake (first real envelope/orch callers): P3a nits + tenant-
   creation reservation (W2+) + R2-P3a/b closures.
5. Unchanged: D6 decision, WU-3/RV gates, production generation/cutover.
