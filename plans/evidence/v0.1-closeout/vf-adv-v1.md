# VF-ADV: adversarial review of the VA-follow-up fencing/tx semantics (v1)

Scope: the BUG-A/BUG-B diff only — `kernel/minirun/effect.go`
(recordDecision detachment), `kernel/minirun/effect_detach_test.go`
(new), `kernel/kerneltest/{bounds,compose,fences,lifecycle}.go`
(test + test-support). Method: line-level reads of the diff plus
`tick.go` (timeout path), `batch.go` (acquire/runItem/mapping),
`lease.go` (renewal), `context.go` (instrumented client),
`pgstore/atomic.go` (DecideAtomic bundle), `pgstore/pgstore.go`
(Claim/Adopt/Renew). No kernel execution in this review; behavior
claims cite the suites that pin them.

## Verdict: ACCEPT with two corrections applied (both in-tree)

## Finding 1 (fixed): onCharge assignment raced the HTTP path

The mock's `onCharge` field was assigned directly by the test while
the httptest server (started in the constructor) reads it on the
request path — an unsynchronized cross-goroutine func field. Real
overlap is unlikely (assignment precedes any request by milliseconds)
but -race-flaky by construction. Fix: `SetOnCharge` setter under the
existing mutex; handler already reads under lock. No caller besides
the new subtest uses the hook (nil-safe default preserves all other
suites — proven by the full green gate).

## Finding 2 (fixed): PENDING comment overclaimed redriveability

`preAttemptState` and its call-site comment described
missing/PENDING/ATTEMPTING as "all redriveable". Missing and
ATTEMPTING are (fresh-claim and AdoptAndDecide paths); PENDING has
no adopt path (BUG-C, filed below) — a crash between Open-commit
and Begin wedges until it lands. Accepting PENDING in the
never-started branch is acknowledgment of that tracked defect, not a
redriveability claim. Both comments now say exactly that.

## Probed and cleared

- Stale-worker commit via detached ctx: IMPOSSIBLE BY CONSTRUCTION.
  `pgstore.DecideAtomic` locks K6 first and re-verifies
  generation+undecided in-tx (mismatch → ErrFenced, zero writes);
  K5 must read ATTEMPTING with matching attempt number
  (conditional updates, rows-affected checked). Memory decider
  checks generation under the bundle mutex. Detachment changes
  liveness (whether the tx runs), never the predicates. Callers
  map every fenced variant to `mapKnownState` (read-your-winner).
- Unbounded background work: none. Detached ctx carries an explicit
  30s bound (mirrors `tick.go` recordCtx); sick stores fail loudly.
  Pre-existing pileup shape (N effects × 30s on a dead store)
  matches the tick path's existing behavior — noted, not new.
- Revocation racing the re-check: UNCHANGED. The re-check still runs
  before the bundle under the detached ctx (answer identical, only
  survivorship differs); the documented check-then-act window keeps
  its exact duration. Cancel-that-won still refuses in-tx per the
  lifecycle bundle.
- Record-after-withdrawal: CORRECT. A known outcome (attempt
  completed) recording despite caller withdrawal is truthful state;
  duplicates replay instead of re-firing. The caller still observes
  timeout/cancel via the separate tick/batch outcome path.
- Commit-ack ambiguity (VB-class): NOT A REGRESSION. Any ctx can die
  during commit-ack; detachment swaps a 150ms caller trigger for a
  30s bound — strictly narrower window in expectation. Ambiguous
  outcomes resolve via standard redrive (Lookup → replay or adopt);
  the op is never worse than undecided.
- quarantineAbandoned under detachment: IMPROVEMENT. Bug-outcomes
  now quarantine despite caller death, delivering the function's
  own "never wedge in ATTEMPTING" contract.
- Memory-backend drift: NONE. Memory stores ignore ctx; detachment
  is behavior-preserving there (full memory conformance green).
- Attempt-that-ran flag soundness: EXACT. Flags set as the first
  statement of each attempt fn — `ran=false` implies the attempt
  never entered (no early return precedes the flag), so no outcome
  can exist; any terminal state then fails loudly. `ran=true` keeps
  the original full-strength terminal assertions byte-identical.
  Suite truncation (kernel_effects per suite) rules out cross-run
  contamination of the never-started branch.
- fire-then-fence determinism: EXACT. Fault arms synchronously on
  the recorded charge (post-unlock hook, atomic bool set);
  fence-loss strictly follows the charge at any RTT. All original
  assertions preserved verbatim (conflict, unrecorded, charges==1,
  resume runs/total/calls==1/1/2, Confirmed).
- fence-before-start determinism: EXACT. Fault arms at attempt
  entry (post-Begin by construction); the POST strictly follows
  observed Done (channel, no timing). calls==0 proves the provider
  was never contacted; the resume proves single-charge
  conservation (total==1, calls==1, Confirmed).
- Subtest isolation: exact. Disjoint namespaces per subtest,
  disjoint providers/stores, suite-level truncate per Test entry,
  fresh memory maps per leg. S4 shard patterns match the top-level
  Test name — subtests do not disturb sharding.
- Unit-test determinism (effect_detach_test): EXACT. Rendezvous
  channels order decide-entry → cancel → release; no sleeps. RED
  on pre-fix code (`context canceled`, nothing recorded), GREEN
  post-fix (3/3). Pins winner path; adopter/quarantine share the
  same `recordDecision` code by construction.

## Residuals (out of scope, documented)

- R1: Renewal RPC budget (ttl/3) vs extreme RTT: at +5ms/chunk
  proxy delay the 50ms renewal ctx suicides spuriously (charge
  suites red; tick green). Kernel timing assumption, violated only
  far beyond hosted reality (6-run hosted record shows no suicide
  signature). Recommend a Neon RTT-variance (P99) probe as
  follow-up; revisit if H5 shows fence-loss shapes.
- R2: BUG-C (PENDING/NoEffect + expired K6 has no adopt path) is
  REAL, PRE-EXISTING, and filed separately — discovered by, but
  not caused by, this follow-up. Judged release-blocking; needs
  its own mandate + fencing review. This follow-up deliberately
  does not fix it (scope + review-quality).
- R3: X=15 proxy reds are honest boundaries (150ms caller ctx
  cannot survive ~300ms+ claim chains; renewal suicide) — not
  regressions. The mandate's +2ms criterion greens 10/10 both
  suites.

## Evidence pointers

- Unit RED→GREEN: pre-fix FAIL log (throwaway /tmp/kprefix run),
  post-fix 3/3 PASS.
- Proxy RED→GREEN: `/tmp/red_baseline.log` (pre, exit=1, 10/10
  both) → `/tmp/green_both.log` (post, exit=0, 10/10 both +
  10/10 both subtests). Matrix: X=0 green; X=2 green; X=5/15
  residuals per R1/R3 (`/tmp/matrix_*.log`).
- Full gates: `task kernel:test` (race) green (observed this
  session); full pgstore Docker suite + `task dev:test` PENDING at
  review time — this review's ACCEPT is conditional on those two
  landing green (see tracker; review to be countersigned with
  transcripts).

## Countersignature (gates landed)

- Full pgstore Docker PG18 suite, `-race`: exit=0, 153 PASS / 0
  FAIL (`/tmp/full_pgstore.log`, 151s).
- `task dev:test` complete local gate: pass=961 fail=0 skip=19
  pkgs=19 in 120s (proof.json exit 0,
  `plans/evidence/test-overhaul/localgate-20261205T232231Z-p2600987/`).
- `task dev:check` (gofmt+vet+build): green after aligning one
  struct field in the new unit test (formatting only).
- Post-review code deltas (setter, comment honesty) are covered by
  the above gates (both suites + race re-ran green after them via
  the proxy matrix and full runs).

Conditional ACCEPT → FINAL ACCEPT. No fencing/tx finding left open
within this follow-up's scope. BUG-C and R1 remain tracked
separately.
