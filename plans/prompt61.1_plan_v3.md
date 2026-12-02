# K2 Remediation Implementation Plan v3 (prompt61.1)

Plan-only deliverable. No code, migration, test-execution, Neon,
credential, commit, or push authorization is granted by this file.

Target brief: `plans/prompt61.1.md`.
Review baseline: `plans/adv_review_k2.md` (APPROVED WITH CONDITIONS).
Historical evidence (read-only, preserved): `plans/k1-neon.log`,
`plans/k1-neon6.log`.
Supersedes: `plans/prompt61.1_plan_v2.md` (v2, preserved unchanged;
v1 likewise preserved).
Amendments in v3: single R7 escalation-trigger clarification per the
planning-approval disposition. Everything else is byte-identical to
v2: sequencing, scope boundaries, findings dispositions, migration
numbering, and all R0–R6 requirements unchanged.

## 0. Pre-execution grounding (already established in planning)

- `approve.Record` (`approve/approve.go`) is a file-based interactive
  ceremony: `Ceremony`/`WriteFile`/`ReadFile`/`ReadFile`/`Verify`
  against a live `Binding`. It has no persistence model, no
  transaction API, no tenant binding, and no single-use/consumption
  semantics. Reuse is therefore limited to fingerprint/binding/verify
  semantics; atomic grant-bound single-use consumption REQUIRES a new
  database ledger (review option (a)). Option (b) (narrowing the rule)
  is an Owner decision, not an implementer fallback.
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
consumption state.

#### R3.1 — Registration authority (who may mint a ceremony)

The ledger MUST NOT be writable by the application role. Ceremony
registration is a privileged write performed either by a
`SECURITY DEFINER` function owned by a lookup-style role (K1
`studio_lookup` precedent, with `SET ROLE`-correct ACLs and
no-PUBLIC postcondition) or by an explicitly named owner-terminal
registration path; the implementer picks the smallest option fitting
repository conventions and records the choice with rationale. The
application role receives at most the privilege needed to
verify-and-consume inside `Activate`'s transaction (row-level UPDATE
of the consumption marker on the exact bound row, or EXECUTE on a
consume function — never broad INSERT/UPDATE/DELETE on the ledger).
Any registration path validates tenant, actor, purpose
(`grant-activate`), and grant binding at write time and refuses
malformed or cross-tenant registrations fail-closed.

#### R3.2 — Artifact provenance (what the ceremony proves)

Each ledger row binds: ceremony id, tenant, exact grant id, actor
identity, purpose, and a provenance fingerprint derived from the
authorization artifact (reusing `approve` fingerprint/binding/verify
semantics where they fit — record which fields feed the fingerprint
and why). The fingerprint MUST cover the grant id and tenant so that
altering either invalidates the ceremony. Provenance fields are
immutable after registration: no application-role path may modify
them; consumption flips ONLY the consumption marker.

#### R3.3 — Verification inside Activate (all-or-nothing gate)

`Activate` verifies, in its own transaction before transitioning:
ceremony exists; tenant matches the grant tenant; actor is valid and
attributable; purpose is exactly `grant-activate`; grant binding is
the exact grant being activated; fingerprint matches the presented
artifact (recompute-and-compare, constant-time compare where the
artifact is secret-bearing); ceremony is unconsumed. ANY failure
refuses activation with an explicit error and consumes nothing.
Verification and consumption are atomic with the state transition:
consumption rolls back if activation rolls back, and concurrent
activation attempts cannot consume one ceremony twice (row lock /
conditional consume — proven by race test, not reasoning).

#### R3.4 — Ledger-write permissions (least privilege, parity-pinned)

`000053` grants the application role the minimal ledger privileges
from R3.1 and nothing more; the dbenv mirror and
`TestPrivilegeParity` gain matching rows (positive AND negative:
every withheld privilege asserted false on both live and test
roles). Any new definer function follows the K1 ACL pattern
(dedicated owner, explicit grantee, no PUBLIC, postcondition) and
joins the no-PUBLIC verification loop. RLS/ownership confines each
tenant to its own ceremony rows.

#### R3.5 — Anti-forgery requirements (threat-specific)

- Forged registration: app-role INSERT into the ledger (or any
  unprivileged registration path) must fail by privilege, not by
  convention — proven by a negative-privilege test attempting the
  write as the test role.
- Artifact alteration: flipping any fingerprinted bit (grant id,
  tenant, purpose, actor) fails verification.
- Grant/tenant substitution: a ceremony minted for grant G in tenant
  T activates nothing else — cross-grant and cross-tenant activation
  attempts are refused and the ceremony remains unconsumed.
- Replay: an already-consumed ceremony is refused on second use;
  consumption is single-writer (exactly-once under concurrency).
- Rollback safety: activation failure after verification leaves the
  ceremony unconsumed and the grant un-transitioned (one atomic unit).

Request / Revoke / Settle acquire NO ceremony requirement. Do NOT
duplicate the approval package or build a general framework.

STOP GATE (no silent weakening): if the ledger cannot deliver any
§4-contract bullet without an Owner decision, stop, document the exact
conflict in the report, and await direction. Never ship presence-only
acceptance relabeled as verification.

#### R3.6 — Regression tests (Neon unless noted)

Correctness: missing / unknown / arbitrary-string / wrong-tenant /
wrong-actor / wrong-purpose / other-grant ceremonies rejected;
pending creation needs no ceremony; revocation/settlement need no new
activation ceremony; valid activation succeeds with durable auditable
evidence. Adversarial: forged app-role ledger registration refused by
privilege (negative test as test role); altered artifact refused;
grant-substitution and tenant-substitution refused with ceremony left
unconsumed; replayed/consumed ceremony refused; concurrent
single-ceremony race consumes exactly once (N-way, one winner);
verification-then-rollback leaves grant pending AND ceremony
unconsumed (forced-failure atomicity test).

Acceptance: all H2 tests green; ceremony cannot cross grants/tenants,
replay, or be forged through the app role; `Activate` happy-path
suites still green.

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
2. Neon verification (authorization clarified):
   - Taskfile-first: all database verification runs through the
     repository's existing `task dev:*` targets (e.g.
     `task dev:test -- -run '…'`). No hand-assembled `go test`
     invocations against Neon, no manual migration commands, no
     new one-off scripts outside the Taskfile convention.
   - Disposable database only: verification targets the
     per-process disposable run databases created by the dev-test
     harness. No shared, persistent-branch, or production database
     is in scope; no branch creation, no Neon settings changes, no
     credential operations.
   - Owner-terminal escalation: Neon execution happens ONLY in the
     owner's terminal session after explicit per-batch Owner
     authorization. The implementer supplies the exact commands and
     prerequisites, marks Neon verification PENDING until owner-side
     evidence lands, and never claims database verification passed
     without the owner's log. Affected-tests-only scoping applies;
     historical logs (`k1-neon.log`, `k1-neon6.log`) stay untouched
     and new evidence lands in new files.
   - Escalation trigger (planning-approval disposition): owner-terminal
     execution is permitted only after the normal authorized Taskfile
     execution path has been attempted and explicitly denied or
     established as unavailable. Record the failure or unavailability
     and obtain separate, explicit Owner authorization for that
     specific batch. Taskfile-first remains mandatory; owner-terminal
     execution does not authorize manual SQL or hand-assembled test
     commands.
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
2. H2 registration-authority choice (definer function vs named
   owner-terminal path — implementer picks smallest fitting
   convention, records rationale; re-review checks the privilege
   boundary, not just the happy path).
3. M3 revoke blast radius (resolved by R5 impact analysis; scoped
   claim is an acceptable evidence-backed outcome).
4. M2 trust labeling shape (implementer choice, re-review check).
5. Neon batch runtime (prior full-grant runs ~5–8 min; affected-only
   scoping keeps R7 bounded).
