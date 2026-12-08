# Finding A Adversarial Review: W4 Audit-Chain Concurrency Correctness (v1)

Read-only review. Baseline: branch `vision-v2.2`, HEAD
`d8dc089fdad4004990f708825f0327d56fed0164`. Ordering
verified: `ba7b3be` (W4) → … → `f52c58f` (no
`store/promotion.go`, 000062 present) → `0d53a8c` (W9) →
HEAD. All experiments ran on disposable local Docker
PG18 (`w4-review-pg`, removed after) or via the repo's
own Docker gate; no shared/Neon systems touched.

## Verdicts

1. Reported root cause (id-allocation vs commit-order
   inversion breaking id-ordered verification):
   CONFIRMED — mechanism reconstructed, reproduced
   deterministically AND naturally.
2. Writer fork allegation ("chain forked", test message):
   REFUTED. The writer provably maintains a single
   linear chain under all interleavings (induction
   proof below + empirical: every observed failure is
   a 2-break adjacent inversion on a linear chain;
   bulk walk 100/100 reachable, 1 root).
3. Trigger `ORDER BY id DESC`: NOT an independent
   writer-side flaw. Given lock-through-commit, the
   lookup always selects the true tip (proven). Do not
   "fix" the trigger ordering.
4. `prev_hash` verification direction: SOUND for the
   id-order defect, but ONLY as full-graph verification
   per the A3 checklist — naive link-following alone is
   insufficient (see §A3).
5. GUC fail-open hypothesis (raised during this review):
   INVESTIGATED and REFUTED — RLS fails closed (proven
   empirically). No finding; recorded to prevent a
   wild-goose remediation.
6. W9 non-involvement: VERIFIED (zero audit refs;
   allowlist excludes audit; failure reproduced 6× at
   pre-W9 `f52c58f` with identical signature).
7. Audit continuity under promotion: NEVER ESTABLISHED
   (not preserved, not broken — absent; requirement
   undefined for the chain era).

## A1. Mechanism reconstruction (writer)

Per audit INSERT (trigger `app.audit_chain_trigger`,
BEFORE ROW, all inserts, no WHEN clause):

```
1. Executor evaluates defaults: NEW.id := nextval()   -- BEFORE trigger
2. Trigger fires: pg_advisory_xact_lock(hash('audit-chain-v1'), hash(tenant))
   -- xact-scoped: held THROUGH commit/rollback; serializes steps 3-6
   -- per tenant (hash collisions only over-serialize: safe direction)
3. pred := SELECT this_hash ... WHERE tenant AND this_hash NOT NULL
            ORDER BY id DESC LIMIT 1                    -- tip by max id
4. NEW.prev_hash := COALESCE(pred, '')                  -- '' = genesis root
5. canon := (to_jsonb(NEW) - hashes - at)::text || '|' || epoch(at)::text
6. NEW.this_hash := sha256_hex(prev || '|' || canon)
7. Row inserted; on COMMIT the lock releases
```

Critical ordering facts (PostgreSQL semantics, load-bearing):
- `nextval()` runs BEFORE the trigger (defaults evaluate first).
  Id allocation is therefore OUTSIDE the serialized section.
- The xact lock is held THROUGH commit, so each holder's
  lookup→insert→commit is atomic w.r.t. other appenders:
  holder N+1's lookup always sees holder N's committed row.
- `nextval()` is monotonic: every newly allocated id exceeds
  all previously allocated (hence all committed) ids.

**Linearity induction** (no fork possible): invariant — committed
hashed rows form one chain whose tip is the max-id row.
Base: first committer sees nothing → genesis root, tip by
vacuity. Step: holder's lookup returns the max-id committed
row = current tip T (own row not yet inserted; all prior
committers released); it links prev=T.hash; its own id exceeds
all committed ids, so on commit it becomes the new max-id =
new tip. Rollback: consumed id becomes a gap; next committer
re-links to the unaffected tip (verified: rollback leaves no
row, next lookup skips it). Same-transaction multi-insert:
self-chaining via same-xact visibility (later insert sees
earlier uncommitted row as tip — correct). Savepoint partial
rollback: same as rollback. Therefore: committed rows ALWAYS
form exactly one chain; the "fork" diagnosis in the test
message is wrong in every case.

**Adversarial schedule (id-inversion, no fork):**
- State: tip T at max committed id k.
- Txn A: BEGIN; INSERT → id k+1 allocated; descheduled BEFORE
  trigger lock acquisition.
- Txn B: BEGIN; INSERT → id k+2 allocated; acquires lock;
  lookup sees tip k (A invisible); prev=hash(k); COMMIT
  (id k+2). Releases lock.
- Txn A resumes: acquires lock; lookup sees max committed
  k+2 (B's row); prev=hash(B); COMMIT (id k+1).
- Chain: …→k→(k+2)→(k+1): LINEAR, but link order inverts id
  order at the adjacent pair. The id-ordered verifier then
  reports exactly 2 linkage breaks (row k+1: prev≠LAG;
  row k+2: prev≠LAG) — matching EVERY observed failure
  signature in this review (7/7 failures: "2 total").

No schedule in this review's analysis (including aborts,
savepoints, multi-row transactions, cross-tenant
interleave, explicit-id inserts) produces two roots or two
tips from the writer. Setval-backward + tip-delete is the
sole theoretical exception and sits inside the acknowledged
superuser-rewrite exclusion (it requires privileged
operations the design already declares undetectable).

## A2. Execution-path graphs

**Writer (trigger) paths:**
- Normal append (GUC set or bypass role): lock → tip lookup
  (hit) → link → hash → insert. Converges linear.
- First row: lookup miss → genesis root (`prev=''`). The ONLY
  legitimate multi-root-creating path is none — exactly one
  genesis per tenant absent tampering.
- GUC-less insert, RLS-bound role: trigger computes (lookup
  empty → would-be genesis) BUT the row is then REJECTED by
  the RLS USING-as-WITHCHECK fallback — fail-closed, no row
  (proven empirically: `new row violates row-level security
  policy`). The framework comment claiming writes "never fail
  closed on context" misstates PostgreSQL semantics; the
  actual behavior is safer than documented.
- GUC-less insert, bypass role: lookup unfiltered → correct
  tip link (no RLS filtering to defeat). No genesis fork.
- Rollback/abort: id gap only; chain unaffected.
- Concurrent appends: serialized; worst case id-inversion
  (linear chain preserved).

**Verifier (function + wrapper) paths:**
- Empty tenant / all-NULL links: no rows → clean (correct).
- Recompute mismatch on any row → `content mismatch`
  (correct; catches updates and naive hash copies).
- LAG-walk over id order: assumes id order == chain order.
  CORRECT on sequential chains; FALSE-POSITIVE on inverted
  ids (E2 + bulk proof). Detects interior delete, content
  swap, manual fork, NULL-hole successor (all proven).
- Tip deletion: NO rows dangle → verifies clean (BLIND —
  inherent without tip anchoring; the A6 matrix row
  "Deleted predecessor → refusal" overclaims and must be
  scoped to interior deletion).
- Cross-tenant: function filters `$1`; tampering tenant B
  cannot affect tenant A's walk (existing test green).
- Go wrapper: tenant-required guard; error only wraps
  function output (no independent logic to fault).

## A3. What correct verification MUST establish (normative bar)

A replacement verifier is sufficient IFF it proves, per
tenant, over rows with non-NULL links (NULL policy below):
1. Recompute: every row's `this_hash` equals
   `sha256_hex(prev_hash || '|' || canonical(row))`
   with byte-identical canonicalization.
2. Root uniqueness: exactly ≤1 row with `prev_hash=''`
   (0 iff chain empty; 2+ is a fork → refuse).
3. Reference integrity: every non-root `prev_hash` equals
   some row's `this_hash` in the same tenant (dangling →
   refuse; interior deletion surfaces here).
4. Reachability: every hashed row reachable from the root
   via prev links (disconnected components → refuse).
5. Tip singularity: exactly one row is unreferenced-as-prev
   (0 tips with rows present, or 2+, → refuse; distinguishes
   fork from linear chain structurally, not by counting).
6. Duplicate detection: no two rows share `this_hash`
   (duplicate valid hashes are impossible via the trigger
   since `id` is inside the canonical bytes — any duplicate
   is manual tampering → refuse).
7. Tenant scope: all of the above computed within one
   tenant's rows; cross-tenant hash equality is meaningless
   and must neither help nor hinder (tenant filter first).
8. NULL policy: all-NULL-link rows are skipped PROVENANCE-side
   only as a verified prologue rule (prefix-only? see plan);
   a NULL hole MID-chain must refuse (successor dangles —
   current behavior, preserve it).
9. Empty chain verifies clean (no false positive).
10. Determinism: verdict independent of physical/id order
    (the fix's entire point — id may be used for
    PRESENTATION order only, never for linkage).

Items 2+4+5 jointly rule out "follows links but misses a
second component" — the failure mode of a naive
from-each-row link walk. Item 10 rules out id-ordered LAG.

## A4. Proposed prev_hash verification: direction SOUND, scope INCOMPLETE as one-liner

The tracker direction ("verify must follow prev_hash links")
is the correct fix for the id-order defect: link-following
is order-independent by construction, and §A2 proves the
writer maintains exactly the structure link-following
assumes. BUT the one-liner underspecifies: it must be the
full §A3 bar ( Roots/reachability/tip-singularity/duplicates
are where a naive implementation would silently pass a
tampered chain. Additionally: tip-truncation stays
undetectable under ANY link-following verifier — the
follow-up must either add tip anchoring or explicitly
record the residual (current matrix overclaims it).
No implementation exists yet (zero `prev_hash` references
in non-test Go/SQL outside 000062 + the test); assessment
is of the direction, which is approved with the §A3 bar
attached as acceptance criteria.

## A5. W9 promotion interaction: never establishes continuity

- `store/promotion.go` (921 lines): ZERO references to
  audit rows, hashes, or the chain verifier. `PromotionTables`
  allowlists exactly 7 `studio.*` tables; `app.audit_events`
  is excluded by allowlist (same pattern as webauthn).
- Therefore promotion neither copies audit rows, nor
  recomputes hashes, nor verifies the chain pre/post, nor
  anchors tips. Audit continuity is NEITHER preserved NOR
  broken by W9 — it is NEVER ESTABLISHED for the chain era.
- The vision requirement ("audit continuity" in the
  promotion paragraph) predates the chain and has no
  chain-era definition (preserve hashes? re-chain? verify
  post-copy?). The W9 handoff's "pre-existing, reported"
  characterization of the test failure is CORRECT (proven
  at `f52c58f`: 6 failures, identical 2-break signature,
  `store/promotion.go` absent there).
- Forward hazard (recorded, not a current defect): the
  promotion header asserts "no triggers may skew" imported
  tables. If audit rows EVER enter promotion scope, the
  BEFORE INSERT trigger WILL recompute hashes on import —
  deterministic-identical ONLY if canonical rendering
  matches across servers (see float residual below).
  Any future scope expansion must treat the trigger as
  a skew source and define continuity first.
- Residual (hardening, not a live defect): canonical form
  embeds `EXTRACT(EPOCH...)::text` (float rendering is
  settings-dependent by PG documentation). No divergent
  case found in sampling (6/6 identical across
  extra_float_digits 0/1); trigger and verifier share a
  server/config in every current path, so no live
  mismatch. Contrast `promotion.go`, which pins
  TIMEZONE/extra_float_digits for its checksums for
  exactly this reason. Recommend integer-ms
  canonicalization in the follow-up (cheap, removes the
  settings dependency). `to_jsonb` key order verified
  deterministic cross-server (length-then-lexicographic
  sort demonstrated); the migration header's "per server"
  phrasing is over-cautious, behavior is stable.

## A6. Evidence matrix (all firsthand, disposable resources)

| Row | Result |
|---|---|
| Empty chain verifies clean | PASS (existing test, suite green) |
| Sequential appends verify clean | PASS (E1 superuser + E1b app-role: 0 breaks) |
| Concurrent appends, no inversion | PASS (12/13 HEAD + 12/18 f52c58f runs green) |
| Concurrent appends, WITH inversion | CURRENT: false-positive linkage breaks (proven: E2 deterministic 2-break; bulk 4 breaks on 100/100-linear single-root chain; repo test 1/13 + f52c58f 6/18 same 2-break signature). POST-FIX REQUIRED: verify clean |
| Modified content | PASS — `content mismatch` (T3 + existing test) |
| Deleted predecessor (interior) | PASS — linkage break (T1 + existing test) |
| Deleted predecessor (TIP) | NOT DETECTED, by construction (T2: 0 breaks). Matrix row must be rescoped; anchoring or explicit residual required |
| Duplicated hashes | PASS — manual dup detected via recompute (T5); trigger-issued dupes impossible (`id` inside canonical bytes) |
| Forked/disconnected rows | CURRENT: detected as linkage breaks (T4: careful-tamperer second root → 2 breaks). POST-FIX REQUIRED: explicit fork/disconnect detection per §A3 items 2/4/5 |
| NULL prologue | PASS — skipped, suffix verified (existing test) |
| NULL mid-chain hole | PASS — successor dangles, break reported (T6) |
| Cross-tenant isolation | PASS (existing test green) |
| Writer-failure atomicity | PASS (existing test green) |
| GUC-less insert (app role) | FAILS CLOSED — row rejected by RLS, zero rows, zero breaks (E3). The hypothesized genesis fork is UNREACHABLE (see §A2) |
| Promotion preserves/breaks continuity | N/A — never establishes it (zero audit refs; allowlist exclusion verified) |

## A7. Numbered answers

1. Root-cause correctness: CONFIRMED. Commit-order vs
   id-order inversion breaking the LAG assumption is the
   complete mechanism (deterministic E2 + natural bulk +
   7 identically-signed repo failures).
2. prev_hash verification sufficiency: YES for the
   id-order defect, ONLY as the full §A3 bar; NO for
   tip-truncation (nothing link-local suffices).
3. `ORDER BY id DESC` independent writer flaw? NO —
   proven harmless for writing (linearity induction +
   empirical: every observed chain linear). Do NOT
   change the trigger's lookup; fix the verifier.
4. `f52c58f` baseline: VERIFIED (ordering
   W4→f52c58f→W9; no promotion.go; 6/18 failures,
   identical 2-break signature).
5. W9 non-involvement: VERIFIED (zero audit refs;
   mechanism independent of promotion).
6. R-ACC10/neon-integration/T2 BLOCKED/UNPROVEN: NO
   CHANGE (orthogonal; this review is local-only).
7. W4/W9 completion claims: W4 implementation DONE but
   its PROOF is invalid (no transcript — see Finding B;
   concurrency test asserts a false "fork" diagnosis and
   is nondeterministic) → reclassify proof to BLOCKED
   pending follow-up; W9 DONE stands (scope never
   included the chain; handoff attribution correct).
8. "Proven on untouched base" phrasing: VERIFIED
   accurate (ordering + signature match).

## Test gaps found (feed the follow-up plan)

- `TestAuditChainDetectsReorder` tests content-swap, not
  reorder (mislabeled; no true reorder/position test).
- No tip-deletion test (would codify undetectability —
  needs the anchoring decision first).
- `TestAuditChainConcurrentAppends` message asserts
  "forked" (wrong diagnosis baked into the suite;
  rewrite to assert link-linearity + verifier-clean).
- No app-role (non-bypass) chain test: the suite cannot
  observe RLS-gated behavior (cross-finding with B).
- No GUC-less rejection test (the fail-closed behavior
  I proved has zero regression coverage).

## Method note (read-only compliance)

Repo untouched: all SQL ran on disposable `w4-review-pg`
(PG18-alpine, removed after); repo tests ran via the
sanctioned Docker gate (its self-capturing localgate
transcripts are additive gate output, disclosed);
f52c58f runs used a disposable `/tmp` clone. Real
000062 file applied verbatim; no repo file created,
edited, or deleted by this review.
