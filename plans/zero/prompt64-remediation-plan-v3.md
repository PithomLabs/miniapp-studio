# Prompt64 Remediation Implementation Plan v3 (Phases 1–3 review findings)

Plan-only deliverable. No implementation, Neon, credential, commit,
or push authorization is granted by this file.

Target review: `plans/adv_review_prompt64.md` v1 (verdict BLOCKED:
10 HIGH, 14 MEDIUM, 6 LOW). Owner disposition: Phase 4 (WU-RTD)
unauthorized until remediation clears; H1 owner decision recorded
in §0. All findings below quote the review's IDs verbatim.

Supersedes: `plans/prompt64-remediation-plan-v2.md` (v2, preserved
unchanged; v1 likewise preserved). Amendments in v3 (bounded
corrections per `plans/prompt65.md`, no scope change):
(1) RU-A1 digest widened to the COMPLETE build closure (all
`go list` file categories, full build config incl. CGo
toolchain, deploy-by-recompute) plus a separate test-source
closure bound to crash-test evidence; (2) RU-R1/RU-R2:
TOCTOU honesty rule, fail-closed provider capability
contract, keyless-irreversible UNKNOWN rule, DB-time clock,
and the seven named acceptance tests; (3) RU-A8: normative
opaque `Bundle` API (unexported stores, method migration,
read-only accessors; `Stores` unexported; dryrun field
unexported); (4) RU-A3: `persisted:` escape deleted,
`crypto/rand`-in-D fails unconditionally; (5) RU-A5:
`testrun.Report` provenance contract (dual digests, command,
config, trusted-producer rule, per-failure-mode rejections).
All other units, matrices, and boundaries unchanged.

## 0. Accepted verdict, H1 owner decision, and sequencing

The BLOCKED verdict is accepted: every HIGH is a legitimate
release blocker and the reproduced [R] probes stand. No finding
here redesigns the architecture: the eight-primitive boundary,
Kernel isolation, and the single canonical `pgstore` adapter are
preserved by every work unit below. No ninth primitive, no second
adapter, no workflow engine, no DBOS.

**H1 owner decision (binding):** no Go Miniapp may be approved,
deployed, handed off, or executed unless admission has passed
against the EXACT source snapshot being approved. Approval binds
the manifest + Go source digests; any post-validation source
mutation invalidates the admission result and the approval
binding; a missing manifest never silently validates a Go
workspace. RU-A1 implements exactly this.

Dependency order (review §11, adopted): H1 decision (done, above)
→ Area 1 admission/authority → Area 2 recovery/execution (rooted
at H5's fenced-lease mechanism) → Area 3 contract completion →
Area 4 verification/hygiene → re-verification gate → WU-RTD
reconsideration decision. Exact sequence is the Deps-field graph
(mechanically verified acyclic): admit.go chain
A2→A3→A4→A5→A6→A8 (A1 first where named); effect chain
A8→R1→A7→C4→C2→R4; R2/R5 after R1; R3 after R2; V2 after
C2+R5+A8; V3 after R4+R5; V4 last; C1, V1 free. Migrations
ship one-per-unit in dependency order:
000004 (RU-R1 fence+lease + RU-R5 resolve-evidence column,
co-authored, reviewed as one migration), 000005 (RU-R2 cursor
version+digest), 000006 (RU-C2 audit/receipt fields).

## 1. Area 1 — Admission and authority (H1–H3, M8–M14)

### RU-A1 — H1 approval/deploy enforcement binding (B1: complete build closure)
Purpose: make admission verdicts bind approval, deploy, handoff,
and review; close the delete-manifest, approve-anyway, and
mutate-after-validate bypasses. The digest binds the COMPLETE
buildable snapshot: every input capable of changing the
resulting executable, or the plan states the residual
explicitly (none known). Digest input (pinned format,
versioned): manifest bytes; `go.mod` + `go.sum` bytes;
effective build configuration — GOOS, GOARCH, CGO_ENABLED,
GOAMD64/GOARM + applicable arch feature settings, build tags,
GOFLAGS, Go toolchain identity (`go version`), and when CGo
is enabled the CGo toolchain identity + effective flags
(`go env CC/CXX` + compiler `--version` line), else a
`cgo-disabled` marker; sorted `(logical path, sha256)` over
the FULL `go list` closure for the target platform, all
categories — GoFiles, CgoFiles, CFiles, CXXFiles, MFiles,
HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles,
EmbedFiles (verified against `go help list`; IgnoredGoFiles
explicitly excluded as non-build inputs). Generated sources
are covered because admission runs on the generated tree
(generation provenance itself out of scope, documented).
Hermeticity rules (part of the digest contract): local
`replace` directives pointing outside the workspace are
REJECTED; symlinks resolve to content per RU-A4's policy
(loop = loud finding). Deployment reproduces the configuration
by rebuilding from the shipped bundle + recorded config and
recomputing the digest (mismatch refuses); it never trusts
the workspace. SEPARATE test-source closure: TestGoFiles +
XTestGoFiles digested independently with the exact test
command/config/toolchain recorded; any test-source change
invalidates crash-test evidence via digest mismatch (see
RU-A5). Files: `admit/` (closure + config + test-closure
digest computation), `cmd/studio/appreview.go` (validate
computes + returns digests; review/approve recompute +
compare), `approve/approve.go` (Binding gains admission
digest fields incl. test closure; ceremony displays the
signal), `deploy/bundle.go` (`shippedFiles` gains manifest +
recorded closure file lists + effective config so deploy
re-verifies). Scope: binding + re-verify + staleness
rejection only. Excludes: changing ceremony semantics
(display addition only). Deps: none (owner decision
recorded). Acceptance: CLI tests proving approve/deploy
refuse (i) failing manifest, (ii) code mutated after
validate — one case EACH for `go.mod`, embed asset, CGo
file, header, assembly, build-tag flip, and GOFLAGS change,
(iii) `.go` files with no manifest, (iv) outside-workspace
replace; test-source mutation invalidates crash evidence
(via RU-A5's gate); valid workspace approves with digests
bound; ceremony shows PASS + digest prefixes. Evidence: CLI
transcripts + binding JSON. Risks: bundle-format ripple —
contain by additive fields + consume-side version check;
rollback = revert binding extension (spec-only fallback with
explicit recorded gap, never silent).

### RU-A2 — H2 glob soundness
Purpose: unmatched/nested/`**` Files globs fail closed with real
recursive coverage. Files: `admit/admit.go` (matchAny). Scope:
`**` support (recursive walk match) + unmatched-glob finding
(parity with crash_tests) + nested-dir coverage. Excludes:
matcher semantics (RU-A3). Deps: none. Acceptance: fixtures —
`**` covers nested files (positive), unmatched glob rejected,
nested-only file flagged; pre-fix shapes fail. Evidence: fixture
matrix. Risks: glob-semantics bikeshed — contain by documenting
`**` = recursive, `*` = single level, relative to manifest dir.

### RU-A3 — H3 matcher hardening + B4 temporary crypto/rand rule
Purpose: close method-call and dot-import evasions; fail closed
on `crypto/rand` in Class D bodies until Phase 4 implements the
non-replayed boundary. Decisions: (1) forbid `math/rand` and
`time` IMPORTS in Class D bodies (no spelling evades an import
ban), keeping selector checks as defense-in-depth; (2) B4
temporary rule: `crypto/rand` calls in Class D bodies FAIL
admission unconditionally (same AST machinery, `crypto/rand`
path keyed). NO comment escape exists for this rule — not
even `persisted:`-prefixed (a comment is assertion, not
proof). A future exception requires an enforceable framework
boundary plus evidence that the generated value is persisted
and reused during replay (the Phase 4 non-replayed boundary,
still carried per standing record). Files: `admit/` +
fixtures. Scope: as listed. Excludes: the Phase 4 boundary
itself. Deps: RU-A2 (admit.go chain order). Acceptance:
fixtures for `r.Intn()`
method form, dot-imported `Now()`, aliased imports (all
flagged); `crypto/rand` in D flagged with or without any
admit:allow comment; `crypto/rand` in Class A clean.
Evidence: fixture matrix.

### RU-A4 — M8 module boundary + M9 symlinks
Purpose: sound dependency scope and scan coverage. Files:
`admit/` (checkModules, goFiles) + fixtures. Scope: segment-
boundary prefix matching (`mod` ≠ `mod-evil`, `mod/sub` allowed);
transitive inspection via `go list -deps` on the workspace (fail
closed on toolchain error, same pattern as modules/unverified);
symlink resolution with loop + depth policy (default: resolve,
max depth 8, loop = loud finding). Excludes: vendoring policy.
Deps: RU-A3 (admit.go chain order). Acceptance: boundary
fixture (evil denied, sub
allowed); transitive helper importing `store` flagged; symlink-
hidden import flagged; symlink loop rejected loudly. Evidence:
fixture matrix. Risks: `go list -deps` needs a buildable tree —
fixture go.mods cover it; toolchain absence fails closed (pinned).

### RU-A5 — M11 manifest strictness + M12 review parity + M14 crash-test proof
Purpose: strict manifests, review that reflects admission,
crash tests that must exist AND be green. Files: `admit/`
(decode: trailing-data reject by decoding a SECOND value and
requiring `io.EOF` — `Decoder.More()` is unreliable for this;
read-error classes:
NotExist→absent path, others fail closed; id/owner cross-check
against appID/tenant — decided: cross-checked, not self-
declared, because review renders them as attribution),
`appreview.go` (review runs Check: invalid declarations flagged
in-card; validate/review/approve envelopes ALL carry
`admission`), crash-test provenance rule: the manifest's
crash-test globs must match `_test.go` files AND a trusted
`testrun.Report` must prove them green. Report contract
(extends the existing format — additive fields only):
`testrun.Report` gains build-source closure digest,
test-source closure digest, toolchain + effective
config, exact test command + workflow/class, verdict,
execution time. Generation: ONLY the Studio runner's own
report writer (local `studio app test` run) produces a
qualifying report; verification recomputes BOTH digests plus
command/config equality and requires verdict passed. A
workspace-provided JSON status file alone NEVER satisfies
the gate. Stale (digest mismatch on either closure),
missing, forged (content inconsistent with recomputation),
incomplete (crash checks absent for a declared Class D
workflow), or command-mismatched reports fail admission.
(No signature scheme in v0 — digest equality + local-run
trust is the bar; signatures are explicit future hardening,
out of scope, not silently assumed.)
Scope: as listed; no new report pipeline (extend testrun.Report).
Excludes: executing tests inside admission (evidence-file model
instead). Deps: RU-A1 (envelope parity needs the binding
fields; test-closure digest needs RU-A1's digest computation),
RU-A4 (admit.go chain order).
Acceptance: trailing-data/mismatch/read-error tests at admit +
CLI layers; invalid-manifest review test (flagged);
envelope-parity test across three verbs; per-failure-mode
report rejection tests (stale/missing/forged/incomplete/
command-mismatch — one fixture each); green-path test with a
Studio-produced report passing the gate. Evidence: CLI
transcripts.

### RU-A6 — M13 default-deny inversion
Purpose: handoff boundary fails closed for new packages. Files:
`admit/` (deny→pinned-allow: ONLY `spec` contract language +
`miniapp-kernel` + stdlib + manifest `allow_modules`; everything
else under `miniapp-studio/` denied), completeness test
enumerating root-module packages (unclassified new package fails
the suite). Scope: rule + test + threat-assumption doc comment
(ambient authority in Miniapp environments). Excludes: changing
any Miniapp (none import Studio today). Deps: RU-A5
(admit.go chain order). Acceptance:
completeness test green; per-authority-package boundary tests
(deploy/fly/gateway/connector/control/runner/hostexec/agentlaunch/
secrets all flagged). Evidence: package matrix.

### RU-A7 — M10 DoEffect abandonment quarantine
Purpose: invalid attempt outcomes quarantine instead of wedging.
Files: `kernel/minirun/effect.go` + conformance. Scope: on
non-terminal outcome from attempt func, Decide UNKNOWN with
evidence naming the caller bug, then return the error (never
leave ATTEMPTING). Excludes: H9 re-auth (separate unit).
Deps: RU-R1 (DoEffect signature/fence shape first).
Acceptance:
invalid-outcome test proves UNKNOWN + preserved evidence +
closed attempt, memory + pg. Evidence: suite output.

### RU-A8 — B3 opaque Miniapp-facing API (new unit)
Purpose: the object returned by `minirun.OpenStores` exposes
ONLY authorized compositions — raw journal/retry/resolve,
receipt mutation, pools, transactions, and stores are
unreachable from Miniapp code by construction, not convention.
Exact public API (normative — the implementation must match
this shape): `type Bundle struct` with UNEXPORTED fields;
methods `Tick`, `RunBatch`, `DoEffect`, `DoRetry`, `DoResume`,
`DoResolve`, `ResumeEffect` (compositions, all authz-checked);
read-only outcome accessors `TickResult`, `BatchReport`,
`EffectOutcome` (values only, no handles); `Close() error`.
Explicitly ABSENT: any method returning `journal.Store`,
`receipts.Store`, `*pgxpool.Pool`, `pgx.Tx`, `audit.Sink`
(append is composition-internal), or cursor handles; any
setter/mutator outside the compositions. `minirun` re-exports
the few journal/receipt types compositions need in signatures
(`Key`, `Effect`, `Attempt`, state consts, `ErrNoEffect`,
`ErrFenced`) as Go type aliases — one canonical definition.
Admission allowlist (NOT `internal/` — rejected with rationale:
the allowlist must distinguish type-use from store-use, and
`internal/` cannot express "types yes, stores no"): Miniapp
files may import ONLY `miniapp-kernel/{identity,tenant,authz,
audit,idempotency,retry,minirun,dryrun}` + stdlib + manifest
`allow_modules`; `miniapp-kernel/{journal,receipts,pgstore}`
in Miniapp files is a finding. Companion changes: REMOVE
`pgstore.Pool()` export (same-package tests use the field
directly). Constraint on RU-R4: new APIs hang off `Bundle`
(or take it) and use minirun aliases in Miniapp-visible
signatures. Files: `admit/` (package rule + fixtures),
`kernel/pgstore` (remove Pool), `kernel/minirun` (Bundle,
aliases, OpenStores), `kerneltest` (constructor + surface
tests). Scope: as listed. Excludes: changing what minirun
itself may import (same-module composition is the authorized
path). Deps: RU-A1 (wired admission makes the import rule
enforceable), RU-A6 (admit.go chain order — package rule lands
last in the file). Acceptance: (i) fixture calling raw Retry/
Resolve fails admission (import rule); (ii) fixture mutating
receipts outside `DoEffect` fails admission; (iii) fixture
seeking pool/tx access fails (no accessor exists — plus a
reflect method-set test asserting `Bundle` exposes no
Store/pool/tx-returning method); (iv) alternate-path sweep —
`go list`-based test asserting no Miniapp-allowed package
re-exports a denied one; OpenStores round-trip test; alias
identity test. Evidence: fixture matrix + suite output.
Risks: over-narrow allowlist breaking legitimate Miniapps —
contain by keeping the list in ONE const block with
per-entry rationale comments.

## 2. Area 2 — Recovery and execution safety (H5–H10, M1, M7)

### RU-R1 — H5 fenced leases (B2: age alone is not fencing)
Purpose: crashed/audit-failed/empty-actor ticks recover by rule,
never by raw SQL — with PROOF the old worker cannot double-
execute. Core admission: NO record-layer mechanism can un-fire
an in-flight provider call, and the Fence.Check→provider-call
race CANNOT be closed by checking (TOCTOU is fundamental) — so
the design contains the CONSEQUENCE, never claims to eliminate
the race: (1) K6 fenced leases: claims carry `(generation,
lease_until, claimed_at)`; `Adopt` takes over ONLY expired
leases, single-winner via conditional generation bump; `Renew`
extends iff generation matches. (2) Cooperative stand-down:
attempt functions receive a `Fence` handle (`Check() error`
verifies live generation); long handlers MUST check before each
provider call — a resumed old worker observes mismatch and
stands down WITHOUT recording or calling. Runners check before
invoking handlers and re-check before every record transition.
(3) Stable idempotency-key passing with an explicit provider
capability contract: every provider call carries the K6-derived
key (`idempotency.Join`, owned by this unit as the canonical
derivation); each provider adapter DECLARES
`IdempotencyKeys: supported | best-effort | none`, and
undeclared providers default to `none` (fail closed).
Key-honoring providers physically cannot double-apply.
(4) Keyless-irreversible rule: for operations whose providers
lack reliable idempotency or fencing support, an expired lease
must NOT automatically authorize re-execution while the prior
request may have succeeded — the operation enters or remains
UNKNOWN and requires reconciliation or explicit owner
intervention (authorized Resolve with owner-attributed
evidence) before another effect attempt. No silent auto-retry
on this path, ever. (5) ONE authoritative clock: database time.
Adopt/Renew/lease-expiry evaluate `now()` INSIDE single
conditional SQL statements (no Go timestamp enters the
decision — worker-local skew cannot cause premature
adoption); Memory takes an injected clock. K5 linkage: K5
attempt numbers remain the record fence (a superseded
generation's Decide fails `ErrFenced` — already implemented);
DoEffect binds the two by verifying K6 generation immediately
before Decide AND relying on K5 number-fencing for the
residual race window. Plus: pre-claim validation (actor + key
shape before Claim in Tick AND DoEffect paths) and the
`tick.adopted` audit event (operator story, no SQL). Files:
`kernel/idempotency/` (ClaimedAt, generation, Adopt, Renew,
Fence, Join, capability contract), `kernel/pgstore` (000004
migration: fence + lease columns), `kernel/minirun` (redrive
+ renewal loop), `kerneltest`. Scope: as listed. Excludes:
batch redrive (RU-R2 reuses Adopt). Deps: RU-A8 (Bundle
method shape lands before behavior units edit it). Acceptance
— ALL of: pause-before-Check adopt/resume (one effect);
pause-after-Check-but-before-provider-request adopt/resume
(one effect at key-honoring providers via stable keys;
UNKNOWN + owner path at keyless providers); key-honoring
single-charge proof; keyless no-automatic-duplicate proof;
renewal-failure stand-down (no provider call after failed
Renew); DB-unavailability behavior (closed-pool + documented
outage runbook); clock-skew suites both directions (Memory
injected clocks; PG immune by single-`now()` construction,
pinned by a test asserting the Adopt SQL references `now()`
and takes no timestamp parameter); concurrent-adopt
single-winner; crash-injection; audit-failure recovery;
empty-actor pre-claim rejection — memory + pg16 + pg18 +
`-race`. Evidence: suite output. Risks: fence-generation
subtlety — adversarial tests required, not optional. (Closes
O10: the doc invitation is replaced by the Adopt+Renew rule.)

### RU-R2 — H6 redrive fencing + H7 resume identity + M1/M7 cursors
Purpose: one unit for batch execution safety (shared files).
Design: (1) H6: redrive path Adopts the item key (RU-R1
mechanism: lease + fence generation + Renew, DB-time clock) —
concurrent drivers serialize, losers await/error, never
double-execute; multi-instance story documented (any driver
may win; losers must not run; renewal keeps the winner fenced
during long items). Layering rule (correction-2 coherence):
batch-level Adopt covers DRIVER mechanics only; whether a
redriven item's provider call may re-fire is governed INSIDE
the handler by DoEffect under RU-R1's capability contract —
handlers performing external effects MUST route through
DoEffect, so a keyless-irreversible item redrives into
UNKNOWN + owner path (EffectUnknownError surfaces as the item
error) instead of silently re-firing. Direct provider calls
from batch handlers bypass this protection and are forbidden
by review checklist (static enforcement deferred as recorded
follow-up, not silently assumed). (2) H7: the cursor PERSISTS
a digest of the complete ordered item-ID list (`items_digest`,
ordered item-ID list (`items_digest`, sha256 over uvarint-
length-prefixed IDs — same canonical recipe as RU-C2);
every resume recomputes it from the presented items and
refuses on mismatch BEFORE any fast path (reordered,
substituted, and prefix-shifted same-length lists all
refuse); terminal path asserts `Completed+Failed == Total`
whenever err == nil. (3) M1+M7: versioned Cursor (version
field, conditional Save → ErrStaleCursor; terminal statuses
immutable — completed/aborted never overwritten);
CursorKey/Cursor Validate; CheckCursor conformance (both
stores; invalid status/offset refusal, overwrite semantics);
batch.go adopts versioned saves. Files:
`kernel/minirun/batch.go`, `kernel/pgstore` (000005 migration:
cursor version + items_digest columns — own file per the
one-per-unit migration split), `kerneltest`. Scope: as
listed. Excludes: K6 API beyond Adopt/Renew (RU-R1). Deps:
RU-R1 (Adopt/Renew API). Acceptance: concurrent-driver
single-execution test (slow handler, N drivers, memory+pg);
crash-then-resume test; keyless-item redrive test (DoEffect
handler: redrive yields UNKNOWN-surfaced item error, zero
provider re-calls — counted mock); reorder/substitute/
prefix-shift refusal tests; digest-tamper test (corrupted
stored digest refuses); coherence assertion test; cursor
suite green both stores; interleaved-driver monotonic-offset
+ terminal-stability test. Evidence: suite output.

### RU-R3 — H8 collision-free key composition
Purpose: end separator injection. Design: adopt RU-R1's
`idempotency.Join(parts...)` escaping constructor (`%`→`%25`,
`/`→`%2F`, total over arbitrary segments) at the batch item-key
composition point (replacing raw `batchKey + "/" + itemID`) +
conformance collision-pair tests (both orders, `/`-bearing IDs,
memory+pg) + adversarial key-shape matrix (empty segments,
`%`-heavy, unicode, 256-boundary lengths). Scope: batch adoption
+ tests (Join itself ships in RU-R1). Excludes: schema change
(keys stay single-column; escaping is total). Deps: RU-R1 (Join
API), RU-R2 (batch.go order: composition swap lands on finished
redrive code). Acceptance: collision pairs execute + decide
independently on both stores; shape matrix green. Evidence:
suite output.

### RU-R4 — H9 authorized lifecycle + atomic composition
Purpose: every retry/resume/resolve/reconcile asks authorization;
decide+receipt+audit compose atomically or reconcilably.
Design: (1) new authorized compositions on DoEffect's level —
`DoRetry`/`DoResume`/`DoResolve` taking the Policy and
re-checking K3 before each fence transition (revocation between
attempts denies); raw `journal.Retry/Resolve` remain callable
Go but unreachable from Miniapp files via RU-A8's package rule
(documented composition-only + enforced boundary, not bare
trust). (2) ATTEMPTING recovery: DoEffect on an in-progress op
returns typed `EffectInProgressError` (explicit, documented);
`ResumeEffect` re-checks authz, then reconciles via RU-R1
(stale→adopt-and-decide per caller outcome fn carrying the
Fence handle; fresh→error). (3) Atomicity: `pgstore` gains a
tx-scoped effect bundle (journal+receipts+audit bound to one
pgx.Tx); DoEffect uses it when Stores carry a Transactor
(memory bundle: bundle-level mutex transaction); crash between
pairs becomes impossible on PG, mutex-atomic on memory.
Files: `kernel/minirun/effect.go`, `kernel/pgstore` (tx bundle,
no new tables), `kerneltest`. Scope: as listed. Excludes:
changing journal primitives' signatures (composition layer
only). Deps: RU-R1 (Adopt/Renew/Fence), RU-R2 (CheckBatch
evolution order), RU-A7 (M10 first), RU-C4 (propagation
semantics first), RU-C2 (digest fields exist before
composition asserts them) — shared-file order: R1 → A7 →
C4 → C2 → R4, with R2 before R4's CheckBatch additions.
Acceptance: revocation-between-attempts test
(revoke→retry refused), authorized-retry success test,
crash-injection between each write pair with defined recovery,
success-path receipt+audit read-back assertions (closes the §9
gap for DoEffect/Tick/Batch success paths — read-backs added
to all three suites). Evidence: suite output + race logs.

### RU-R5 — H10 resolve-evidence persistence
Purpose: quarantine accountability survives. Design: `Effect`
gains `ResolvedEvidence string` + `kernel_effects` column;
`Resolve` writes it; `Lookup` returns it; Memory mirrors.
Scope: field + column + surface. Excludes: attempt-shape
changes. Schema: ships in 000004 alongside RU-R1's fence
columns (RU-R1 owns the file; RU-R5 contributes one column +
its test — co-authored in listed order, reviewed as one
migration). Deps: RU-R1 (migration file). Acceptance:
resolve-then-read-back round-trip identical, memory + pg.
Evidence: suite output.

## 3. Area 3 — Frozen Kernel contract (H4, M3–M5)

### RU-C1 — H4 K7 trio (jitter, Retry-After, typed classes)
Purpose: complete K7 per roadmap §3.7.1 + §3.7.5(3). Design
(breaking Runner signature accepted: v0 module, only in-repo
callers): `type Class int { Retryable, Terminal, Ambiguous }`;
`fn func(attempt int) (Class, retryAfter time.Duration, err
error)`; `Policy` gains `JitterFraction` + `Rand func() float64`
(required iff fraction > 0; seeded in tests); effective delay
= `max(policyDelay, retryAfter)`; when `MaxBackoff` is set and
the effective delay exceeds it, the loop STOPS with typed
`ErrRetryAfterExceedsCap` (never retries early in violation
of the server minimum, never silently over-sleeps past the
local bound — the caller escalates: extend cap, abort, or
reconcile); uncapped policies honor Retry-After fully.
Ambiguous returns a typed error the caller maps to UNKNOWN
(never retried); helper `OutcomeForClass` pins the
class→K5-outcome mapping (Retryable→FAILED-retryable,
Terminal→FAILED, Ambiguous→UNKNOWN). Files: `kernel/retry/`,
`kerneltest`. Scope: as listed; update existing Runner
callers (kerneltest only). Excludes: provider classifiers
(userland). Deps: none. Acceptance: seeded-jitter
determinism, Retry-After honored (delay ≥ header), cap-
refusal typed error (no early retry, no over-sleep),
class-mapping tests, Ambiguous-never-retries test — the
§3.7.5(3) list, all green. Evidence: suite output. Risks:
signature break ripples to dryrun/example callers —
enumerate with grep before editing; rollback = revert (no
migration involved).

### RU-C2 — M5 K4/K8 typed fields
Purpose: contract rows complete. Design: `audit.Event` gains
Object, CorrelationID, Provenance, Digest (validated shape
when present; existing four stay required); `receipts.Receipt`
gains Actor, Digest; DoEffect computes digest as hex sha256
over a CANONICAL byte encoding (uvarint length-prefix per
field, fixed order op→attempt→outcome→evidence — never
separator-joined strings, which are ambiguous); the recipe +
one fixed test vector (pinned expected hex) live beside the
code. PG columns via 000006 (NOT NULL DEFAULT '' keeps old
rows valid — matches existing `DEFAULT ''` style). Files:
`kernel/audit/`, `kernel/receipts/`, `kernel/pgstore`
(000006 columns + read/write paths), `kernel/minirun`
(DoEffect), `kerneltest`. Scope: as listed. Excludes:
correlation-ID generation policy (caller-chosen IDs; documented).
Deps: RU-R1 (migration lineage order), RU-C4 (DoEffect edit
order). Acceptance:
conformance round-trip of every contracted field both stores,
DoEffect-written receipt completeness assertions. Evidence:
suite output.

### RU-C3 — M3 divergence pins
Purpose: one behavior per case, both implementations. Decisions:
(a) evidence rule = TrimSpace-everywhere (pgstore trims in Go
before SQL; Memory unchanged); (b) deep-copy returns on every
Memory read path (audit Events, idempotency Lookup, journal
Lookup/Attempts, receipts List, cursor Load); (c) empty
representation = non-nil empty (PG impls normalize; Memory
already). Files: `kernel/pgstore`, memory impls, `kerneltest`.
Scope: as listed. Excludes: API changes. Deps: RU-C2
(receipts/audit read paths settle before divergence pins).
Acceptance: whitespace/aliasing/nil-empty conformance cases
green both stores. Evidence: suite output.

### RU-C4 — M4 evidence-failure rule
Purpose: one consistent rule — evidence-write failure fails the
operation everywhere (no silent downgrades). Audit every `_ =`
emit/Fail/save in tick/batch/effect (including effect.denied);
propagate with both errors attached (operation error + evidence
error, so neither is lost). Files: `kernel/minirun`.
Scope: as listed. Excludes: degraded-mode design (explicitly
rejected: mandatory means mandatory). Deps: RU-A7 (DoEffect
edit order: RU-A7 → RU-C4 → RU-R4, matching the dependency
arrows; RU-R4 in turn depends on RU-C4, not the reverse). Acceptance: failing-sink tests (erroring
audit.Sink impl) for tick/batch/effect failure AND denial
paths assert loud errors naming both failures. Evidence:
suite output.

## 4. Area 4 — Verification and hygiene (M2, M6, L1–L6)

### RU-V1 — M2 migrate lock
Purpose: safe concurrent first boot. Design: `pg_advisory_lock`
on a fixed Kernel key around the whole Migrate run (defer
unlock; lock failure = error), + boot-contract doc comment
(safe for concurrent boot; single-flight via advisory lock).
Files: `kernel/pgstore/pgstore.go`. Scope: as listed. Excludes:
down-runner (see L4). Deps: none. Acceptance: N-parallel
fresh-DB Migrate test (all succeed, schema converges), both
PG versions. Evidence: suite output.

### RU-V2 — M6 plan completeness
Purpose: goldens prove payloads, not just control flow.
Design: complete (not narrowed) — snapshot receipt evidence,
attempt close-evidence, audit details, idempotency results,
cursor offsets/statuses/reports; audit compared IN ORDER;
key rendering unambiguous (`%q`-quoted segments). Files:
`kernel/dryrun`. Scope: as listed. Excludes: provider-ref
semantics (opaque strings). Deps: RU-C2/RU-R5 (new fields
included once they exist — sequence after), RU-A8 (dryrun
field shape settled). Acceptance: drift
tests per axis (evidence/result/cursor/order/missing-key),
each failing pre-fix. Evidence: suite output.

### RU-V3 — L1–L6 hygiene batch
Purpose: close all six LOWs in one reviewable unit. (a) L1:
T1 gate runs `./...` (covers dryrun) + `-race` on memory
suites; fix `cmd`→`command` in both Taskfiles; gate-output
test asserting dryrun+race execute (a Taskfile `--dry-run`
listing test? Simpler: CI script test that greps the gate —
decide at implementation, keep it mechanical). (b) L2:
reflect-based typed-nil guard in `authz.Check` + DoEffect
policy check (documented: Go cannot detect typed-nil without
reflect; single-purpose, test-covered) — denial, never panic.
(c) L3: reword rxIdent comment (charset parity, stricter
length). (d) L4: down migrations delete version rows +
down-then-migrate convergence test on scratch DB. (e) L5:
Decide requires non-empty evidence (matches Retry/Resolve;
UNKNOWN without reason is exactly H10's hole) + attempt-row
RowsAffected assert. (f) L6: remove stray `kernel/{...}`
brace dir; resolve stale miniapp1 Taskfile — VERIFIED this
cycle: `miniapps/leadestimate/` no longer exists (prompt62
churn removed the untracked tree; Taskfile.miniapp1.yml
dangles) → park the Taskfile with a header note pointing at
`mom_pop_miniapp/estimator` as the surviving reference (no
deletion without owner confirmation). (g) O8: sync mode.md
§§4–5 API spellings (`dbos.Recv`, `WaitUntil`,
`framework.Idempotent`, `effects.Intent`) to the implemented
surface (or mark each as illustrative with a pointer to the
real API name) — doc-only, no behavior change. Files: as
listed. Scope: as listed. Excludes: Miniapp 1 recovery
(separate owner decision — flagged, not folded in). Deps:
RU-R4, RU-R5 (effect.go and journal settled before hygiene
touches them). Acceptance: each LOW's review-stated evidence + O8
doc diff with no stale API names remaining. Evidence: suite
+ gate output.

### RU-V4 — Re-verification gate (closes the program)
Purpose: prove the remediation, not just land it. Steps:
(1) full T1 + T2 (pg16+pg18) + `-race` green; (2) every [R]
probe from the review re-executed as a committed regression
test (H2×3 shapes, H3×2, M9, M11, M8, H5, H6, H7, H8, H10,
M10, M3-alias, M2-race — enumerated checklist, each ticked
with test name); (3) §9 conformance-gap closure audit (every
listed gap has a green test); (4) clearance recommendation
against §5 below. Files: none new (evidence only). Deps: all
units. Acceptance: the clearance checklist itself. Evidence:
full gate transcript + checklist.

## 5. WU-RTD clearance criteria (reconsideration gate)

Phase 4 may be reconsidered ONLY when ALL hold (review §12,
adopted): H1 resolved per the §0 owner decision with binding
+ staleness + no-manifest tests green; H2/H3/H4 closed;
H5/H6/H9/H10 closed; M1/M2/M7/M9/M13/M14 closed; H7/H8/M3/M4/
M5/M6/M10/M11/M12/L1–L6 closed OR per-item owner-accepted with
recorded rationale AND no RTD dependence on the affected path
(note: H7/H8 touch resume/key machinery RTD inherits — in
practice they block too); full T1+T2 (pg16+pg18) + `-race`
green; every [R] probe re-executed green as a regression test;
one bounded independent re-review of THIS remediation with no
remaining HIGH findings. Anything short keeps Phase 4
unauthorized.

## 6. Boundaries (binding)

- Planning only until this plan is separately approved; then
  implement units in Deps-field order (verified acyclic):
  admit.go chain A2→A3→A4→A5→A6→A8 plus A1 first where named;
  effect chain A8→R1→A7→C4→C2→R4; R2 and R5 after R1; R3 after
  R2; V2 after C2+R5+A8; V3 after R4+R5; V4 last; C1, V1 free.
  No parallel same-file edits across units without explicit
  sequencing; dependency direction lives ONLY in Deps fields.
- Preserve roadmap8.3, all eight Kernel contracts (this program
  COMPLETES them; it changes none — no §3.7.6 ADR needed), the
  single pgstore adapter (000004/000005/000006 extend it in
  dependency order; no second store), and existing
  work/uncommitted changes.
- No new primitive, adapter, workflow engine, DBOS, provider
  integration, business-app code, runtime activation beyond the
  units above, commits, pushes, or deployments.
- Standing principles apply: Taskfile-first, affected-tests-only
  Neon scoping (none expected — all T2 is disposable docker),
  versioned evidence logs, SKIP≠PASS, stop-and-report on
  unexpected deltas or any new foundational issue (e.g. a fix
  that turns out to require a contract change escalates
  immediately — it does not get smuggled in).
