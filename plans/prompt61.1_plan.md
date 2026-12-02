# K2 Remediation Implementation Plan v1 (prompt61.1)

Plan-only deliverable. No code, migration, test-execution, Neon,
credential, commit, or push authorization is granted by this file.

Target brief: `plans/prompt61.1.md`.
Review baseline: `plans/adv_review_k2.md` (APPROVED WITH CONDITIONS).
Historical evidence (read-only, preserved): `plans/k1-neon.log`,
`plans/k1-neon6.log`.

## 0. Pre-execution grounding (already established in planning)

- `approve.Record` (`approve/approve.go`) is a file-based interactive
  ceremony: `Ceremony`/`WriteFile`/`ReadFile`/`Verify` against a live
  `Binding`. It has no persistence model, no transaction API, no
  tenant binding, and no single-use/consumption semantics. Reuse is
  therefore limited to fingerprint/binding/verify semantics; atomic
  grant-bound single-use consumption REQUIRES a new database ledger
  (review option (a)). Option (b) (narrowing the rule) is an Owner
  decision, not an implementer fallback.
- `app.audit_events` app-role privileges originate in `000002`
  (framework-table grant block). Any M3 revocation is a forward
  migration under the correct owner role plus parity-test updates.
- `approve/owner.go` identity is workspace-file-based, not an
  authenticated production identity. M2 cannot "reuse" it as server
  authentication; the plan threads explicit actor data and labels its
  trust level honestly.
- Migration `000052` is now review-baselined and FROZEN. All schema
  work is forward-only (`000053` for the H2 ledger; `000054` reserved
  for M3 if revocation proves safe). The `000051`/`000052` edit
  dispensation does not extend past review baseline.
- K2 working tree at planning time: HEAD `7136424`, 5 tracked files
  modified (all additive, +49/−0), `grants/` + `000052` + logs +
  other-track plans untracked. R0 re-verifies this; any drift stops
  execution for reconciliation, never silent absorption.

## 1. Work units and sequencing

Order is dependency-driven: error taxonomy (R2) lands before the
`Activate` rewrite (R3) so H2 builds on settled semantics; H1 is
independent and goes first as the highest-value decision fix.

### R0 — Baseline and attribution record (no code)

1. Capture branch, HEAD, `git status`, full tracked-diff stat, and
   untracked inventory; diff against the §0 snapshot and stop on
   unexplained drift.
2. Re-read `plans/adv_review_k2.md` §§2–4 and locate each finding's
   CURRENT implementation (never trust review line numbers).
3. Confirm zero production callers of `grants.Store` (test-only sweep)
   and record the result; this is the K3-boundary proof R3–R6 must
   preserve.
4. Open `plans/k2-remediation-report.md` with §A filled; findings B–F
   are completed per-WU, not reconstructed at the end.

Acceptance: report §A complete; baseline matches or drift is
reconciled with the Owner; no source file touched.

### R1 — K2-H1: authorizing-first evaluation

Rewrite the `Evaluate` lookup so an authorizing row wins whenever one
exists: order by the existential predicate
`(state = 'active' AND (expires_at IS NULL OR expires_at > now()))`
first, then a STABLE tie-break (`updated_at`, then `id`) so identical
timestamps cannot flap. When no row authorizes, return a deterministic
representative refusal; never report `no-grant` when a matching but
non-authorizing row exists. Single `Evaluate` only — no second query
path, no parallel implementation. Preserve RLS scoping and fail-closed
deny on any DB error.

Regression tests (Neon): older-active + newer-expired → ALLOW;
older-active + newer-pending → ALLOW; older-active + newer-revoking →
ALLOW; newer-active + older-expired → ALLOW; only-expired → DENY with
expiry reason; only-pending/revoking → DENY with state reason; no
match → DENY no-grant; multiple valid → deterministic ALLOW;
same-timestamp candidates → deterministic; cross-tuple (tenant /
subject / object / operation) → no match. Cover NULL expiry and the
exact `expires_at = now()` boundary.

Acceptance: all H1 tests green on Neon; `TestGrantEvaluationCanonical`
still green; refusal taxonomy truthful in every case.

### R2 — K2-M1: error classification

In `Activate`/`Revoke`/`Settle` lookups, map ONLY
`errors.Is(err, pgx.ErrNoRows)` to `ErrNotFound`; propagate all other
DB errors with cause preserved. `Evaluate` keeps deny-on-error
(explicitly out of scope for reclassification).

Regression tests: missing grant → `ErrNotFound` (existing bogus-id
triplet must stay green); closed-pool operation → NOT `ErrNotFound`
(DB-free, nil/closed pool — no Neon needed); error text preserves the
underlying cause.

Acceptance: DB-free classification tests green locally; illegal-
transition and concurrency suites re-green on Neon (affected scope).

### R3 — K2-H2: verified single-use ceremonies (long pole)

Forward migration `000053`: ceremony ledger recording ceremony id,
tenant, grant binding, actor, purpose, fingerprint/provenance, and
consumption state. `Activate` verifies (exists, tenant match, valid
actor, `grant-activate` purpose, exact-grant binding, unconsumed) and
consumes atomically in its own transaction: consumption rolls back
with activation, and concurrent activation cannot double-consume
(row lock / conditional consume — prove with a race test). Reuse
`approve` fingerprint/binding/verify semantics where they fit; do NOT
duplicate the approval package or build a general framework. Request /
Revoke / Settle acquire NO ceremony requirement.

STOP GATE (no silent weakening): if the ledger cannot deliver any
§4-contract bullet without an Owner decision, stop, document the exact
conflict in the report, and await direction. Never ship presence-only
acceptance relabeled as verification.

Regression tests (Neon unless noted): missing / unknown / arbitrary-
string / wrong-tenant / wrong-actor / wrong-purpose / other-grant /
replayed-consumed ceremonies all rejected; concurrent single-ceremony
race consumes exactly once; activation+consumption roll back together
(DB-free-able via forced failure, else Neon); creation/revocation/
settlement need no ceremony; valid activation leaves durable auditable
evidence.

Acceptance: all H2 tests green; ceremony cannot cross grants/tenants
or replay; `Activate` happy-path suites still green.

### R4 — K2-M2: honest actor attribution

Remove hardcoded `local-operator`. Thread explicit actor identity
through grant operations into audit emission; require nonempty,
shape/length-validated `created_by` at the API boundary. Because K2
has no authenticated production caller, the audit representation must
label trust honestly: asserted-but-unauthenticated actor data must
never be recorded as authenticated (new authority kind or equivalent
explicit marker — implementer's smallest choice, reviewer's check).
No caller-supplied string is treated as authenticated identity; no
actor is invented when none is available. No K3 scaffolding to "fix"
attribution — the future production adapter owns authenticated
identity, recorded as a binding K3 gate in the report.

Regression tests: empty/invalid `created_by` rejected; actor present
and consistent across creation/transition rows; zero events default
to `local-operator`; no credentials/tokens in any event (extend the
 existing secret-substring audit).

Acceptance: attribution tests green; audit rows honest about trust.

### R5 — K2-M3: audit UPDATE/DELETE disposition (explicit either way)

Impact analysis first: enumerate every reader/writer of
`app.audit_events` across packages and migrations (grep + test sweep).
If UPDATE/DELETE are provably unused: forward migration `000054`
revoking them from the app role under the correct owner role
(`SET ROLE` precedent), preserving INSERT/SELECT; update parity
expectations; verify EFFECTIVE privileges on Neon, not just
statements; down migration must not restore PUBLIC or the insecure
state (prefer documented non-reversibility per the 000051 guardrail).
If any legitimate feature needs them: make NO global privilege change;
narrow the K2 audit claim to what is enforced (atomic append-only
EMISSION, not store immutability), record the gap + affected writer +
follow-up owner, and strip any immutability overclaim from comments.

Acceptance: report §B-M3 records revoke-with-evidence OR scoped-claim
with named follow-up — silence is not a disposition.

### R6 — K2-L1/L2: docs and API smoothing

- L1: document `expires_at IS NULL` = never expires in Go API comments
  and migration-adjacent schema docs. No behavior change.
- L2: (a) `Revoke`/`Settle` return complete authoritative structs via
  the existing RETURNING pattern; (b) `Settle` on already-revoked is
  idempotent success with NO version bump and NO duplicate transition
  audit; (c) `Activate` refuses already-expired grants using DATABASE
  time (SELECT the expiry + `now()` comparison in SQL, dedicated error
  — never Go-clock comparison, never misreported as not-found).

Regression tests: struct-completeness assertions; double-settle
idempotence (version pinned, single settle audit); expired-grant
activation refused with the dedicated error while `Evaluate` still
denies it independently.

Acceptance: L2 tests green; no public-API redesign beyond the three
listed edges.

### R7 — Gates, evidence, report

1. Local: `gofmt`, `go vet` (affected packages), `go build ./...`,
   DB-free grant tests, canonical-evaluation guard.
2. Owner-terminal Neon (affected-tests-only): full `TestGrant*` set
   (all H1/H2/L2 tests are new or touched), `TestPrivilegeParity`
   (M3/R3 privilege surface), plus any suite whose code path changed.
   Exact commands go in the report; historical logs stay untouched.
3. Complete `plans/k2-remediation-report.md` §§B–F per the brief's
   schema: per-finding root cause / correction / files / tests /
   result / limitation; security confirmations incl. zero-K3-callers
   re-verification; exact test evidence (no bare "all pass");
   blockers; readiness verdict (re-review-ready or not-ready with
   remaining items). Never declare Owner approval.

## 2. Authorization boundaries (binding on execution)

- No K3: no production grant callers, dispatch, admission, approval
  binding beyond H2's ledger, or new authorization entry points.
- No commits, pushes, merges, deploys, branch operations, credential
  handling, or shared/production Neon work. Disposable run DBs only,
  owner-terminal, via existing `task dev:*` targets.
- No edits to `000052` or earlier migrations; no unrelated-track
  changes; no destructive Git commands; preserve all passing behavior
  listed in brief §2.
- Standing principles apply: Taskfile-first/zero-manual-CLI,
  affected-tests-only Neon scoping, SKIP≠PASS evidence discipline,
  stop-and-report on unexpected deltas.

## 3. Risks and decision points

1. H2 ledger-vs-`approve` fit (resolved in planning: ledger required;
   R3 STOP GATE covers residual impossibility — Owner decision, not
   implementer weakening).
2. M3 revoke blast radius (resolved by R5 impact analysis; scoped
   claim is an acceptable evidence-backed outcome).
3. M2 trust labeling shape (implementer choice, re-review check).
4. Neon batch runtime (prior full-grant runs ~5–8 min; affected-only
   scoping keeps R7 bounded).
