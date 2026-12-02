# Adversarial Code Review: K2 Grant Model — Final Approval Gate

Independent technical review only. This verdict is not owner
authorization to commit, merge, deploy, or start K3.

## 1. Executive verdict

**APPROVED WITH CONDITIONS** — no fundamental blocker, but two High
findings must close before owner approval (both are bounded corrections
with precise tests, not redesigns).

Rationale: the lifecycle state machine, optimistic concurrency,
tenant isolation, privilege design, and audit atomicity are correct
and Neon-proven. The two High findings (multi-grant evaluation
semantics; unverified ceremony binding) are concrete defects in the
authorization decision and its gate — each fixable in days with a
bounded re-review — so BLOCKED overstates, and clean APPROVED would
misrepresent, the state.

## 2. Review baseline

- Branch `main`, HEAD `7136424eaf3833031a014709e8226cd759b36af2`.
- Working tree: 20 entries; tracked diff 5 files, +49/−0, all additive.
- Exact K2 files reviewed: `grants/grant.go`, `grants/grant_test.go`
  (new package, sole files); `store/migrations/
  000052_capability_grants.{up,down}.sql` (new); hunks in
  `cmd/studio/dev.go` (+1 package line), `dbenv/provision.go`
  (+mirror row + function EXECUTE), `receipts/receipts.go`
  (+ToolGrants + 5 action keys), `store/privilege_parity_test.go`
  (+table/function/no-PUBLIC rows), `store/provision_guard_test.go`
  (+`TestGrantEvaluationCanonical`, 33 lines).
- Non-K2/ambiguous: `plans/roadmap8*`, `plans/decision_note_plane_
  boundary.md` (other-track docs, read as context only);
  `plans/prompt61.md` (this brief); `plans/k1-neon{,6}.log`
  (evidence, read-only). No K2 code outside the listed files.
- Untracked files included (grants/, migration, logs — all read).
- Limitations: no Neon access in sandbox (DB behavior from logs +
  inspection only); no live/secret/credential operations performed.

## 3. Evidence reconciliation

| Test | Log | Observed | Invariant | Adequate? | Gap |
|---|---|---|---|---|---|
| TestGrantLifecycleDB | k1-neon 238s PASS; k1-neon6 238s PASS | full path + audit counts | lifecycle + ceremony-required + audit rows | Yes | — |
| TestGrantExpiryDB | k1-neon 33s PASS | expired denies w/ reason; future allows | DB-time expiry deny | Yes | boundary-equality unpinned |
| TestGrantConcurrencyDB | k1-neon 33s PASS | 8-way races, 1 winner each; version 1→2→3 | exactly-one-winner, no lost update | Yes | — |
| TestGrantCrossTenantDB | k1-neon 27s PASS | B denied/not-found; A intact | isolation + RLS | Yes | timing-oracle untested (accepted) |
| TestGrantRefusedDB | k1-neon 31s PASS | service/empty/alien/tenant/ghost refused; deactivation denies with reason | fail-closed inputs + liveness recheck | Yes | — |
| TestGrantAuditCleanDB | k1-neon 28s PASS | ≥3 rows; no token/secret/password/bearer substrings | no secret material in audit | Partial | allowlist-substring check only; actor attribution gap (K2-M2) untested |
| TestPrivilegeParity | k1-neon 394s PASS | incl. grant rows + 14-fn no-PUBLIC loop | least privilege + effective parity | Yes | — |
| TestGrantEvaluationCanonical | k1-neon 0.02s PASS | grep-guard over tree | single implementation | Partial | detects table-touching duplicates only, not decision-override wrappers (see §7) |
| TestGrantRejectsNulDBFree | k1-neon 0.00s PASS | NUL refused pre-SQL, nil pool | Go fail-fast | Yes | — |
| TestGrantIllegalTransitionsDB | k1-neon FAIL (bogus id → ErrConflict, want ErrNotFound); k1-neon6 55s PASS | full transition table + bogus-id triplet | illegal moves rejected; not-found explicit | Yes (post-fix) | — |

Also in k1-neon.log but NOT K2 tests (pre-existing, other packages):
`TestGrantRefusesNonRunDB` (`testdb/`) and `TestGrantCoverage`
(`orch/`, W1 table coverage) — names collide with the K2 track;
verified unrelated, not misattributed.

## 4. Findings

### K2-H1 — High — Evaluate decides on the latest-updated row only
- **Location:** `grants/grant.go:318-324` (`ORDER BY updated_at DESC
  LIMIT 1` + single-row decision).
- **Violated invariant:** the documented contract ("allow iff an
  active, unexpired grant covers…", grant.go:304-306) is existential
  over matching grants; the code checks exactly one row.
- **Scenario:** tenant holds G1 active+unexpired (updated T1) and G2
  active-but-expired (updated T2>T1; expiry never touches
  `updated_at`) for the same subject/object/operation — reached by
  ordinary overlapping grants. Evaluate selects G2 → denies, though
  G1 authorizes. Symmetric case: newer pending/revoking row shadows
  an older active row. Ties can flap allow/deny across calls.
  Fail-closed (denies valid access — availability, not bypass), but
  the core decision is wrong in reachable states. No test covers
  multi-grant overlap.
- **Impact:** legitimate authorization denied; nondeterministic
  decisions on ties; misleading `no-grant`/`state`/`expired` reasons.
- **Correction:** order authorizing rows first (`ORDER BY (state =
  'active' AND (expires_at IS NULL OR expires_at > now())) DESC,
  updated_at DESC LIMIT 1`) so an authorizing row wins when one
  exists, else report the best row's failure mode; add a regression
  test with overlapping grants (newer expired/pending + older active
  → allow; reverse → deny with the right reason).

### K2-H2 — High — Ceremony binding unverified (presence-only gate)
- **Location:** `grants/grant.go:181-183,207` (`checkRef` shape-only;
  stored verbatim; never compared to anything).
- **Violated invariant:** brief §4E sub-requirements — ceremony
  identity, ownership, tenant, purpose, and grant association
  checked; no replay/substitution across grants or tenants. Any
  non-empty ≤256-char string activates any grant in any tenant, any
  number of times. The `approve.Record` ceremony primitive exists
  (`approve/approve.go:110-122`) but nothing binds `ceremony_ref`
  to it. Blast radius today is zero (no production callers), but
  this review gates the baseline K3 will build on.
- **Impact:** activation gate bypassable by string forgery once wired.
- **Correction (either):** (a) ceremony ledger table (id, tenant,
  grant_id, actor, purpose, fingerprint, single-use marking) verified
  + consumed inside `Activate`'s tx, with replay/substitution tests;
  or (b) owner decision explicitly narrowing the ratified rule to
  "ceremony evidence recorded; verification owned by a named admin
  surface," with that surface's enforcement as a K3 gate. Do not
  leave the strong requirement beside the weak implementation.

### K2-M1 — Medium — Transition SELECTs conflate all DB errors into ErrNotFound
- **Location:** `grants/grant.go:190-192,240-242,281-283` (`if err !=
  nil → ErrNotFound`).
- **Scenario:** connection loss, serialization failure, or permission
  error during Activate/Revoke/Settle is reported as "no such grant".
  Authorization stays fail-closed, but revocation liveness is at
  risk: an operator/caller trusting `ErrNotFound` concludes there is
  nothing to revoke while an active grant stands. (Evaluate's
  lookup conflation is correct-by-design — deny on error.)
- **Correction:** `errors.Is(err, pgx.ErrNoRows)` → `ErrNotFound`,
  else propagate the raw error; regression test with a closed pool
  asserting NOT-ErrNotFound (DB-free-able).

### K2-M2 — Medium — Audit actor attribution hardcoded; created_by unverified
- **Location:** `grants/grant.go:369-378` (`AuthorityID:
  "local-operator"` always); `Request` `created_by` free-form
  (`grant.go:112-157`, no validation).
- **Scenario:** every grant receipt claims `local-operator` regardless
  of caller; `created_by` accepts any string including empty. Subject/
  object/operation are reconstructible via grant join; the actor is
  not. Activation — the most sensitive transition — is unattributable.
- **Correction:** thread actor identity into `Store` methods (or
  document K3-owned attribution as a binding K3 gate); require
  non-empty `created_by` at minimum; extend audit test to assert
  actor fields.

### K2-M3 — Medium — Audit store permits rewrite/delete by app role
- **Location:** live grants on `app.audit_events` (UPDATE/DELETE held
  by app role, parity-pinned in `store/privilege_parity_test.go`).
- **Scenario:** any app-role code path (including a future buggy K3
  caller) can UPDATE/DELETE grant audit rows; K2's "cannot be silently
  rewritten" cannot hold on this store. Pre-existing F0 design, not
  K2-introduced; K2's own emission is correct and atomic. Verified no
  current writers use UPDATE/DELETE on the table.
- **Correction:** follow-up (non-blocking for K2): revoke UPDATE/
  DELETE on `app.audit_events` after impact analysis, or scope the
  claim to completeness-with-atomicity and track tamper-evidence
  separately.

### K2-L1 — Low — NULL-expiry semantics undocumented
- `expires_at IS NULL` means never-expires (relied upon by tests);
  stated nowhere in code or migration comments. One-line doc fix.

### K2-L2 — Low — API sharp edges
- `Revoke`/`Settle` return sparse structs (Tenant/ID/State/Version
  only) vs full structs from `Request`/`Activate`; `Settle` on an
  already-`revoked` grant errors instead of idempotent success
  (crash-recovery unfriendly); `Activate` permits already-expired
  grants (harmless — Evaluate denies — but noisy audit). Document or
  smooth each; no security impact.

## 5. K2 definition-of-done matrix

| Requirement | Status | Evidence |
|---|---|---|
| Lifecycle pending→active→revoking→revoked | PASS | Code + CHECK + lifecycle/illegal-transition tests, Neon green |
| One canonical Evaluate | PASS | Sole implementation; guard test (table-touch scope noted §7); no second path found by sweep |
| Expiry on database time | PASS | `now()` in SQL; skew-proof; boundary `<=` (pin boundary test — observation) |
| Optimistic concurrency | PASS | SELECT FOR UPDATE + conditional UPDATE + version; 8-way races, version chain asserted |
| Activation-only ceremony | PARTIAL | Presence-gated only at activation (correct scoping); binding unverified (K2-H2) |
| Least-privilege grants + parity | PASS | SELECT/INSERT/UPDATE, no DELETE; 14-fn no-PUBLIC loop checks effective access; parity green |
| Complete audit trail, no secrets | PARTIAL | Atomic emission, allowlisted keys, clean substring audit; actor gap (K2-M2), store mutability (K2-M3) |
| Named Neon evidence | PASS | All 9 claimed tests green in logs; illegal-transitions fixed + re-proven in k1-neon6 |

## 6. Scope and K3 boundary

- K2 stayed in scope: 2 new files + 1 migration pair + 5 additive
  hunks, all grant-model; no unrelated changes bundled (other
  untracked plans belong to other tracks and were not reviewed as code).
- No K3 admission implementation or scaffolding found: zero production
  callers of `grants.Store` (tests only); no approval binding, agent
  dispatch, or admission path references grants.
- Changes remain uncommitted; no commit/push/deploy/migration/live
  action was performed or authorized by this review.

## 7. Final recommendation

A short enumerated correction list followed by one bounded re-review:

1. Fix K2-H1 (authorizing-first evaluation + multi-grant regression test).
2. Fix K2-H2 (ceremony ledger + single-use verify, or owner decision
   narrowing the rule with a named K3 enforcement gate).
3. Fix K2-M1 (ErrNoRows discrimination + closed-pool test).
4. Fix K2-M2 (actor threading or documented K3 binding + created_by floor).
5. Record K2-M3 decision (revoke audit UPDATE/DELETE after impact
   check, or scoped claim + tracked follow-up).
6. Fold in K2-L1/L2 (one-line doc + API smoothing).

Re-review scope: the corrected hunks + new tests only (Neon re-run of
the touched suites + DB-free suite). K2 is NOT yet ready for owner
approval; it will be when Highs close and Mediums are fixed or
explicitly deferred with rationale. K3 remains unauthorized.
