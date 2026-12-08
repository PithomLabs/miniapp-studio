# W4 Follow-up + Test-Gate Remediation Plan (v1)

Plan only — no implementation authorized by this document.
Conventions: each work item ends with evidence gates that must
be filed before the item closes. "Gated run" below means
`task dev:test*` with proof.json showing endpoint + counts.

## Part 1 — W4-followup: link-ordered verification

### F1. Verifier replacement (new migration 000064; NEVER edit 000062)

Rationale: 000062 is committed and may have applied beyond
local Docker; in-place edits would fork applied history.
- New migration `000064_audit_verify_links.{up,down}` that
  `CREATE OR REPLACE`s `app.verify_audit_chain(TEXT)` only.
  No trigger changes (writer proven correct — see review
  §A1; do not touch the trigger's lookup/lock/hash).
- Down migration restores the 000062 function body verbatim
  (keeps downgrade available; note it restores the
  id-ordered false-positive behavior — acceptable for a
  down path, documented in-file).

### F2. Normative verifier spec (acceptance = all hold)

Per tenant, over rows with non-NULL links (NULL policy F3):
1. Recompute every `this_hash` with byte-identical
   canonicalization (reuse the exact expression; add a
   cross-check test locking the expression text? No —
   lock BEHAVIOR: recompute must agree with trigger-
   issued hashes on a generated corpus).
2. Root rule: 0 roots iff no hashed rows; exactly 1 root
   (`prev_hash=''`) otherwise; 2+ roots → refuse
   (`fork: N roots`, naming all root ids).
3. Reference integrity: every non-root `prev_hash` must
   equal some same-tenant row's `this_hash`; else refuse
   (`dangling link`, naming row + missing hash prefix).
4. Reachability: every hashed row reachable from the root
   following prev links (recursive CTE over links, NOT
   ids); unreachable rows → refuse (`disconnected`,
   naming ids). This plus (2) rules out silent second
   components.
5. Tip singularity: exactly one row unreferenced-as-prev;
   0 or 2+ → refuse (`tip count`, naming rows). (Together
   with (2)+(4): linear-chain shape proof.)
6. Duplicate `this_hash` between distinct rows → refuse
   (`duplicate hash`; trigger-issued dupes are impossible
   since `id` is inside the canonical bytes, so any dup
   is manual tampering).
7. Tenant scope: all of the above computed within
   `tenant_id = $1` rows only; hashes never compared
   across tenants.
8. NULL policy (explicit, tested): leading-NULL prologue
   rows skipped; NULL-hole mid-chain refuses (successor
   dangles — preserve current behavior); empty chain
   verifies clean.
9. Determinism: verdict identical regardless of physical
   or id order — proved by the inversion corpus (F4).
   `id` may order PRESENTATION only, never linkage.
10. Reason taxonomy: `content mismatch` (recompute),
    `fork`, `dangling link`, `disconnected`,
    `tip count`, `duplicate hash` — each naming row ids;
    FIRST break (lowest id) + total preserved in
    `ChainBreakError` (Go wrapper unchanged in shape).

Explicit NON-requirement: tip-truncation detection is
IMPOSSIBLE link-locally — do not claim it. Record as
residual with two options: (a) out-of-band tip anchoring
(future design), (b) accept + disclose (recommended now:
matrix row rescoped to interior deletion).

### F3. NULL-prologue rule (decision, small)

Adopt: NULL-link rows are skipped wherever they appear;
skipping must not HIDE a break (successor linkage still
checked against hashed predecessor — i.e., NULL rows are
transparent to linkage, and a NULL row with hashed rows
on both sides still breaks via the successor). Test both.

### F4. Regression corpus (deterministic; the old race test stays supplementary)

New `store/audit_chain_links_test.go` (DB-backed, gated):
- Explicit-id inversion (150/200 shaped PLUS multi-pair
  and non-adjacent inversions): old verifier fails (pin
  the old behavior in-test? No — old function is replaced;
  instead assert NEW verifier clean + assert chain shape
  1-root/1-tip/all-reachable via SQL).
- Each tamper from review §A6 (interior delete, content
  update, careful fork, dup hash, NULL-hole, second root)
  asserting the EXACT new reason strings.
- Tip deletion asserting CLEAN VERDICT + a code comment
  citing the anchoring residual (locks in the disclosed
  limitation so no future reader assumes coverage).
- Cross-tenant tamper isolation (keep existing).
- True reorder test: swap two rows' POSITIONS by id?
  Ids are immutable — instead: swap two rows' `prev_hash`
  pointers (valid recomputes? No — recompute covers
  prev_hash? CHECK: canonical excludes prev/this hashes,
  so swapping prev pointers keeps recomputes valid while
  breaking linkage → the TRUE reorder test the old suite
  lacked). Assert refusal.
- Rewrite `TestAuditChainConcurrentAppends`: keep the
  16×5 race as a stress leg asserting verify-clean, but
  change the failure message from "chain forked" to the
  correct diagnosis; add an app-role (non-bypass, GUC-set)
  variant proving RLS-visible chaining; add a GUC-less
  app-role variant asserting INSERT refusal (pins the
  fail-closed behavior proven in review §A2).
- Rename/repurpose `TestAuditChainDetectsReorder` to the
  content-swap test it is.

### F-05. Canonicalization hardening (small, same migration window)

- Replace `EXTRACT(EPOCH...)::text` with integer
  milliseconds (`(EXTRACT(EPOCH FROM at)*1000)::bigint::text`)
  in BOTH trigger and verifier in the same migration
  (000064 may also `CREATE OR REPLACE` the trigger
  function for this alone — hash values CHANGE for new
  rows; old rows keep old hashes: verifier must accept
  BOTH canonicalizations during transition — specify:
  try v2 first, fall back to v1; record which verified).
  Rationale: removes the settings-dependent float
  rendering; follows the `promotion.go` precedent.
  Acceptance: mixed-era chain verifies;Epoch-setting
  fuzz (extra_float_digits 0/1/3) leaves verdicts
  unchanged (new test).
- jsonb key order: no change (proven stable); correct
  the "per server" comment to cite jsonb key sorting.

### F6. Evidence + matrix update

- Update the A6 matrix in the W4 log: tip row rescoped
  (interior-only), reorder row replaced by true
  pointer-swap, concurrency row asserting link-clean.
- File proof.json transcripts for the new corpus
  (counts + endpoint + exit code) and link transcript
  IDs from the follow-up log (see Part 2 rule E4).

Exit criteria W4-followup: 000064 applied clean on
fresh + upgraded Docker DBs; new corpus green over
5 consecutive gated runs; old race test green over
5 consecutive gated runs (flake check); down/up
round-trip green; `VerifyAuditChain` Go doc updated
(tip residual disclosed); tracker W4 proof-BLOCKED
cleared by owner-linking the new evidence.

## Part 2 — Test-gate remediation

### G1. Minimal test-command contract (normative)

- `go test ./...` (bare): HERMETIC-ONLY contract. Valid
  for packages whose tests need no database. MUST NOT be
  cited as evidence for DB-backed suites; a bare `ok`
  on a DB package proves nothing and must never appear
  in evidence as a pass.
- `task dev:test` (full local Docker gate): the ONLY
  command whose output may support "suite green" claims
  for DB-backed packages. Proof = proof.json (counts +
  endpoint + exit + tasks) linked by transcript ID.
- `task dev:test:focused PKGS=…`: same contract, scoped
  packages (allowed for affected-only runs with
  justification; carry-prior-greens must cite THEIR
  transcripts).
- `task dev:test:neon` / `test:release`: owner-terminal
  hosted legs; unchanged authority rules.

### G2. Skip-message fix (small code change)

- Split the policy-error skip message: when NO binding
  of any kind exists → `no database binding (need
  local Docker gate or Neon binding)`; reserve `live
  Neon proof pending` for genuinely hosted-only proofs.
  Acceptance: bare-run message no longer names Neon
  for Docker-capable suites; existing T2 semantics
  preserved (test the message strings).

### G3. CI binding (structural)

- Option A (recommended): run `task dev:test` (or a
  documented subset) as a CI job with Docker available
  (GitHub runners support it), replacing reliance on
  bare `go test` for DB suites. Remove or scope-down
  the bare root leg to hermetic packages.
- Option B (minimal): keep bare `go test` but add a
  skip-budget enforcer: fail the job if skip count
  exceeds a pinned per-package budget (checked into
  CI config; budgets ratchet down, never up without
  review). This converts silent skips into loud ones.
- Either way: document why the postgres SERVICE exists
  (only nested-module or direct-URL suites use it) or
  remove it if unused after the change.
- Actions liveness itself (silent since Nov 27) is a
  separate owner-track precondition — CI fixes are
  moot until runs execute.

### G4. Release-gates honesty

- Either execute the DB suites named in the echo block
  (preferred: make `release:gates` depend on a Docker-
  capable environment) or rename the umbrella to state
  it is hermetic-only (e.g., `gates:hermetic`) and add
  a separate explicitly-DB umbrella. The current shape
  (echoing DB suites as text under a passing gate) is
  the exact partial-run-green pattern the AGENTS rules
  forbid. No behavior in between.

### G5. Evidence-linkage rule (process, effective immediately)

- Every "suite green" claim in tracker/logs MUST cite
  transcript ID(s) with pass/fail/skip counts +
  endpoint kind (Docker/Neon) + exit code, OR link a
  proof.json. Unlinked claims are UNPROVEN by default.
- Backfill: none required (do not rewrite history);
  apply to new claims; the reclassifications in the
  Finding B review stand as the record for old ones.

### G6. App-role chain leg (cross-finding)

- Add the GUC-set + GUC-less app-role legs from F4
  above (pins RLS-visible chaining + fail-closed
  refusal). Generalize later: an app-role smoke leg
  for each RLS-gated table is future work, out of
  this plan's scope (record as residual).

Exit criteria test-gate: G2 message fix merged with
message tests; G3 option chosen + implemented (CI
config in repo; local `act`-style dry-run or documented
reason it can't run); G4 renamed-or-executing; G5 rule
added to AGENTS_TODO evidence section (versioned edit
per its own rules); W4/W9 reclassifications recorded
in tracker (verbatim text below).

## Part 3 — Tracker state recommendations (verbatim; NOT applied)

W4 line — replace proof clause with:
`- [x] [agent] W4/NSP-04 audit chain — implementation
  complete (000062 trigger+verify + wrapper + 9 tests);
  PROOF BLOCKED pending W4-followup (concurrency test
  asserts false fork diagnosis; no filed transcript;
  see w4-concurrency-adversarial-review-v1.md; do not
  treat prior green as acceptance).`

W9 line — append (keep DONE):
`  Audit note: promotion never touches audit rows
  (allowlist excludes app.audit_events); chain-era
  audit continuity is UNDEFINED (no copy/verify/
  anchor path) — open follow-up item, not a W9
  defect. Rehearsal-green claim downgraded to
  UNVERIFIABLE-AS-ATTRIBUTED (transcripts unlinked);
  rerun + link on next promotion change.`

New follow-up items (add under active work):
`- [ ] [agent] W4-followup link-ordered verification
  (000064 + corpus + canonicalization) — proven by
  gated transcripts per w4-followup-and-test-gate-
  plan-v1.md Part 1 exit criteria.`
`- [ ] [agent] Test-gate remediation (G2–G6 above) —
  proven by merged message fix + CI/binding change +
  evidence rule + reclassifications recorded.`

## Part 4 — Sequencing

1. W4-followup F1–F4 (verifier + corpus) FIRST — it
   unblocks honest W4 proof and needs no gate changes.
2. F5 canonicalization in the same migration window
   (single 000064 review).
3. G2 message fix (small, independent — any time).
4. G3/G4 CI+release decisions (owner input on hosted
   posture; implementation after).
5. G5 rule + tracker reclassifications (with this
   review's delivery).
6. F6 evidence filing closes W4-followup; G6 rides F4.

No production migration, Neon execution, or release
promotion is authorized by this plan. Down migration
000064 must be exercised (round-trip test) before any
shared-branch use, with the evidence-destruction caveat
(dropping chain columns destroys audit evidence —
downgrade is a last resort, never routine).
