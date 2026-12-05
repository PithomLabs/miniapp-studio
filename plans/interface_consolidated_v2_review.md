## deepseek

# Adversarial Review: `interface_consolidated_v2.md`

## Verdict

**APPROVED.** No structural blockers. The document is a coherent target contract for the Miniapp Application API. It correctly respects the frozen Kernel/T1 boundaries, specifies the identity model rigorously, embeds the three structural amendments from the prior review as first-class requirements, and does not attempt to resolve OD-1/OD-2 by assertion. It explicitly gates the two remaining Class D implementation questions and refuses to smuggle them into the facade.

Six clarifications are recommended before implementation begins. None is a blocker; all are implementation-detail gaps where the design intent is clear but the enforcement mechanism is underspecified. They are listed at the end for the implementation cycle to address.

---

## What the document gets right

### 1. The five registration forms correctly express four classes

The A/B/C/D taxonomy is preserved while adding the Query/Command distinction that the earlier interface conflated. This is the right call: reads and writes need different capability surfaces (`Reader` vs. `Writer`), and pretending they share a context type would have forced the compiler to allow writes from a Query handler — a class-boundary violation.

The five forms map cleanly:

- `Query` → `Reader` → synchronous read, no effects, `Unkeyed()` marker
- `Command` → `Writer` → synchronous write, `LogicalKey` required
- `Job` → `Task` → bounded retry, step journal
- `Batch` → `Item` → per-record, cursor, step journal
- `Flow` → `Run` → durable, waits, signals, version-pinned

### 2. The identity model is sound and complete

Section 4 is the strongest part of the document. The distinction between six identity types — Tenant, Principal, Operation, LogicalKey, Execution, Generation, Effect, Record, Start Invocation, Signal Delivery — is rigorous. The explicit statement that `Execution ID`, `generation`, `worker owner`, `retry count`, and `delivery attempt` are **never** inputs to EffectID is exactly the right invariant.

The `Start` convergence semantics (4.3) correctly distinguish:

- `LogicalExecutionID = H(tenant, callee_operation, callee_LogicalKey)` — where different ingress paths converge
- `StartInvocationID = H(...)` — where the caller's authority is verified

This means the same logical Job started by two different callers resolves to one execution, but each caller's authority is independently checked and attributed. That is correct.

### 3. The re-entry rule is structurally correct

Section 7.1 specifies that `Tx` commits the business write **and the step-completion marker atomically in the same PostgreSQL transaction**. This is the load-bearing property that makes Jobs and Batch items safe to re-enter. Without it, a Job that commits a write and crashes before marking the step would re-execute on retry; the atomic commit prevents that.

The StepID formula (`H(tenant, operation, LogicalKey, [record_id], step_site)`) is scoped to the logical execution and record, not to the transient worker attempt or fencing generation. This means redrive after fencing changes does not produce a new StepID — the step is recognized as already completed.

The document correctly distinguishes step-journaling (B/C — bounded) from the durable workflow journal (D — unbounded). Jobs and Batches do not become miniature Class D workflows; they remain bounded execution classes with per-step safety.

### 4. The signal contract is comprehensive

Section 9 specifies all the required semantics:

- Delivery mode (`Once` vs `Repeat`)
- Authorization via `Authorize(func(Principal, T) error)` — a **pure** policy function
- Approval with requester exclusion, content binding, one-shot semantics
- Business expiry as a distinct concept from infrastructure timeout
- External callback authentication via signed tokens
- Duplicate delivery rejection, self-approval rejection, late delivery rejection
- The required conformance matrix (13.5 cases)

The signal contract is more rigorous than anything in the earlier interface drafts.

### 5. Capability declaration forces explicit idempotency semantics

Section 10 rejects `IdempotencyUnspecified` at admission. Every adapter must declare either `ProviderHonorsEffectID` (with scope and retention window) or `NoProviderIdempotency`. This forces the adapter author to state honestly what the provider guarantees.

The engine's obligation is also specified: "Once a provider's finite idempotency-retention window may have elapsed, the engine must reconcile through independent evidence or hold the outcome." This is the correct posture — no assumption that a provider remembers an idempotency key forever.

### 6. Async compatibility is correctly split between B/C and D

Section 13's distinction between Job/Batch compatibility checking (drain/migrate required for breaking changes) and Flow version pinning (immutable handler per execution) is the right call. B/C are bounded work and can be drained; D is long-lived and cannot.

The `miniapp contract --check` mechanism is the correct enforcement point — it derives the compatibility contract from the code, not from a hand-maintained schema.

### 7. Operator surface is properly separated

Section 14 exposes `Explain`, `ListHeld`, `Resolve`, `Redrive`, `Cancel`, `ContractCheck`, `ContractDiff` as operator tools, not business-handler verbs. The safety rules are specified: `Resolve` requires evidence and actor attribution; `Redrive` cannot manufacture a new EffectID to evade a held outcome.

This is the boundary that prevents the "unknown effect" problem from leaking into business code. Business handlers see confirmed or definite outcomes; operators see held work with provenance.

### 8. The final design rules are a genuinely useful summary

Section 22's fifteen rules are the right distillation. Rule 3 ("Execution identity is never part of logical effect identity"), rule 7 ("Every Job/Batch step that changes business state has engine-owned, atomic re-entry semantics"), and rule 15 ("No implementation may add a second authority") are the three rules that, if honored, prevent the failure modes from prior review cycles.

### 9. Explicit gates for OD-1 and OD-2

Section 20 does not pretend that Flow replay and durable transaction participation are solved. It states:

> "A facade must not pretend this exists if the current T1/Kernel path does not support it."

This is the correct honesty. The interface spec is a design intent; the implementation gates are explicitly labeled. A developer cannot read this document and mistakenly believe the Flow implementation is straightforward — Section 21 requires A → B → C → D → operator, which forces the developer to confront OD-1 before touching D.

---

## Clarifications needed before implementation

These are implementation-detail gaps. The design intent is clear, but the enforcement mechanism is not fully specified. They should be resolved during the implementation cycle for each class, not treated as design changes.

### C1 — Approval content binding enforcement is underspecified

Section 9.2 rule 8 requires that "if the subject changes, the old approval cannot authorize the changed content." The mechanism for detecting subject change is not specified.

The `BindTo(func(ctx miniapp.Run) ApprovalSubject)` binding returns a subject at Wait time. At delivery time, the engine must verify the current subject matches. How does the engine obtain the current subject when the Flow is parked?

Three plausible resolutions:
- (a) The engine re-runs `BindTo` at delivery time using a minimal Run context (reads only, no effects or waits)
- (b) The application provides a separate `RefreshSubject` function that the engine calls at delivery time
- (c) The subject identity includes a monotonic revision field, and the engine reads the current revision from a domain table

The document should specify which pattern is used. This affects the class D implementation gate (OD-1), the conformance test matrix (17.2's content-change case), and the `Approval` builder API.

**Recommendation:** Specify that `BindTo` is callable at delivery time in a limited Run context (reads only). This is the smallest change to the current spec.

### C2 — Site determinism enforcement

Section 6.1 and 6.3 require sites to be deterministic, but the engine has no mechanism to verify this at admission or runtime. If a developer accidentally uses `time.Now()` or `uuid.New()` in a site name, the identity model silently breaks.

**Recommendation:** Add an admission check that site names are either:
- String literals, or
- Expressions derivable only from the operation input or record ID

Static analysis in the build step can catch the common cases. Document that non-literal sites must be deterministic, and add a conformance test case that verifies two calls with identical input produce identical sites.

### C3 — Run → Start composition

Section 8 says `Start` requires `Writer`, and Section 5's matrix shows `Run` has `Tx` but not `Start` directly. A Flow that wants to spawn a sub-Job must do so via `Tx`:

```go
miniapp.Tx(ctx, "start-job", func(w miniapp.Writer) (any, error) {
    _, err := miniapp.Start(w, "site", job, input)
    return nil, err
})
```

This works, but the doc does not show this pattern. A developer reading Section 5's matrix might conclude Flows cannot start Jobs.

**Recommendation:** Add one sentence to Section 8 clarifying the composition pattern for Run→Start, or add an explicit `Start` capability to the `Run` context that internally wraps the Tx pattern.

### C4 — `Uses` completeness check mechanism

Section 3.1 requires `Uses` to declare capabilities, and Section 3.3 says "Every effect site is backed by a capability in `Uses`." Section 17.6 tests that "Disallowed capability use is rejected."

But the mechanism for verifying `Uses` is complete at admission is not specified. Options:
- (a) Static analysis of handler code for `Effect` call sites
- (b) Dynamic test run that records all effect calls and compares to `Uses`
- (c) `Load`/`Effect`/`Tx` calls accept the capability ID and runtime-checks against `Uses` (current implied behavior)

Option (c) is likely the intent — runtime rejection of undeclared capabilities. But if so, the admission check verifies syntax (the declaration is well-formed) rather than semantics (all effects are declared). A developer could submit a Miniapp with incomplete `Uses` that passes admission but fails at runtime on a specific input.

**Recommendation:** Specify whether admission uses static analysis (reject at build time) or runtime enforcement (reject at first violation). If runtime, add a conformance test that exercises every effect site with representative input and verifies all declared `Uses` are matched by actual effect calls.

### C5 — Batch source context connection binding

Section 11 requires `SourceContext.Connection()` to be "bound to this source and trusted tenant." But how is a source bound to a tenant?

The registration is `miniapp.Batch(app, "contacts.import", spec, contactSource{}, handler)` — the `contactSource{}` is an instance. Is the engine expected to bind this instance to a tenant at registration time, or at execution time?

Two patterns:
- (a) Sources declare their required connections via an interface method, and the engine resolves them per-tenant from the capability registry
- (b) Sources are registered per-tenant with a specific tenant-bound connection

**Recommendation:** Specify that Batch sources follow the same pattern as capabilities — they declare required connections via a `SourceConnection` interface, and the engine resolves them per-tenant at execution time. This is consistent with how `Capability` currently works.

### C6 — Load semantics: snapshot vs. live read

Section 6.1 says `Load` records the result for replay. Section 7.1 says re-entry returns the recorded result rather than re-querying.

This is by design — Load is for replay, not for live reads. But the naming is slightly misleading. A developer who uses `Load` to read fresh data may be surprised by the replay semantics.

**Recommendation:** Add a clarifying sentence to Section 6.1: "`Load` reads are journalled snapshots. On re-entry, the recorded result is returned regardless of the current state of the underlying data. Business logic that requires fresh data on every attempt should use `Tx` with a read-only transaction, not `Load`."

---

## Non-blocking observations

### O1 — Business code between steps is not enforced

Section 7.2 states that "Direct business database writes, remote mutations, filesystem side effects, and unmanaged background work between steps are outside the contract." The enforcement is "static admission where detectable and prohibited by the programming model."

This is consistent with Section 16.2's honest statement that Go cannot sandbox arbitrary code. A developer who imports `net/http` and makes a direct call between steps will bypass the framework, and the framework has no runtime way to detect it.

This is an accepted limitation, not a defect. But implementers should be aware that "the programming model prohibits it" is a discipline, not an enforcement mechanism.

### O2 — `B-1` reference in Section 7.1

Section 7.1 says "An `Effect` uses the stable B-1 `EffectID`" — but B-1 is not defined in the document. This is likely a reference to the first structural amendment (Stable logical identity) from Section 0, or a typo. Minor documentation fix.

### O3 — Repeat signal ordering

Section 9.2 rule 5 specifies "the engine returns them in the declared deterministic order (provider sequence when available, otherwise accepted-commit order)." This is well-specified but requires the engine to maintain per-signal queues with deterministic ordering. Implementers should note this is a state-management requirement, not just a delivery-order preference.

### O4 — `Sleep` and durable timer persistence

Section 6.5 specifies `Sleep` as a durable timer. The engine must persist the sleep's start time and duration, and on process restart, resume the sleep from the remaining duration. This is implicit in "survives process restart" but should be explicitly added to the Class D conformance matrix in Section 17.

### O5 — Flow version pinning mechanism

Section 13.3 requires that "no deployment may silently reinterpret a Flow already waiting at a durable site." The mechanism for pinning a Flow to its version is not fully specified — is it a database field on the execution record, or a handler registry keyed by version? Implementation detail, but worth noting for the OD-1 design cycle.

---

## Structural assessment summary

| Concern | Assessment |
|---|---|
| **Identity model** | Complete and correct. EffectID excludes execution/generation. LogicalKey required for all mutating async work. |
| **Re-entry semantics** | Correct. Tx commits business write + marker atomically. StepID excludes transient execution identity. |
| **Signal contract** | Comprehensive. Authorization, expiry, content binding, external callbacks all specified. |
| **Credential custody** | Correct. Tenant-bound connections, no credential exposure. |
| **Capability idempotency** | Explicit declaration forced. Provider retention windows respected. |
| **Class boundaries** | Preserved. Type system enforces class-appropriate verbs. |
| **Operator surface** | Separated from business API. Held-work resolution requires evidence. |
| **Async compatibility** | Correctly split between B/C (drain/migrate) and D (pin). |
| **Implementation gates** | OD-1 and OD-2 explicitly labeled as gates, not resolved by assertion. |
| **Kernel/T1 boundaries** | No new primitive, no T1 expansion, no second authority. |
| **Conformance matrix** | Comprehensive. Covers identity, signals, re-entry, batch, compatibility, credentials, class boundaries. |

---

## Approval

**The document is approved as the target application contract for Miniapp Studio v2.**

The three structural amendments from the prior review are correctly incorporated. The document respects the frozen Kernel v0 boundary. The identity model is rigorous. The re-entry semantics for Jobs and Batch are the load-bearing safety property that makes Class B/C safe under River's at-least-once delivery. The signal contract is more comprehensive than any prior draft. The operator surface is correctly separated. The implementation gates (OD-1, OD-2) are honestly labeled.

The six clarifications (C1–C6) should be resolved during the implementation cycle for each class, with Class D requiring C1 (approval binding enforcement) to be resolved before the OD-1 gate closes.

The document's final sentence — *"The target is a small developer API backed by a strong engine—not a small API that leaves correctness work to the application."* — is the correct framing, and the document delivers on it.

**Recommendation:** Proceed to Phase 0 contract verification and Class A implementation per Section 21. The clarifications can be resolved incrementally as each class is implemented. No design-level changes required before the first implementation commit.


## Z

# Adversarial Review — interface_consolidated_v2.md

**Target:** `upload/interface_consolidated_v2.md` (Consolidated Interface v2, 2026-12-05)
**Reviewer:** adversarial review pass per the established review discipline (findings must name the invariant at risk and the failure mode; verdict must be justified against the frozen constraints)
**Predecessor:** `download/plans/engine_minimal_interface.md` (v1) and the prior review that produced N-1…N-6
**Date:** 2026-12-05

---

## Verdict

**APPROVED — no structural blockers found.**

The identity model is sound, the atomicity fixes are placed at the correct boundary, the UNKNOWN posture satisfies the reconciliation requirement at the right layer, no frozen boundary is crossed, and the two unresolved implementation questions (OD-1, OD-2) are honestly gated rather than asserted away. Approval is conditional on incorporating findings **F-1 and F-2** (amendments to the contract's own acceptance criteria, in the same way N-1…N-6 were incorporated) before this document is promoted to implementation authority, and **F-3…F-6** in the corresponding work units. None of the findings require a redesign.

## 1. What was verified (the soundness core)

1. **Logical identity is execution-free.** `EffectID = H(tenant, operation, LogicalKey, [record_id], effect_site)` with an explicit ban on execution ID, generation, owner, attempt, and retry count as inputs (§4.1, §22.3), canonical domain-separated encoding mandated (§4.1 final), and fencing-neutrality tested (§17.1.6). Redrive reuses the original identity and refuses to manufacture a new one to evade an unknown result (§14, §17.1.5). This closes the "idempotency key changes with the worker" class of failure permanently.
2. **The B1 incident class is structurally closed.** `Start` and `Deliver` are transaction-bound to the currently open `Writer`; the business decision and the continuation commit or roll back together (§8), and the crash-between-decision-and-delivery scenario is an explicit conformance test (§17.2). Early deliveries are buffered pending consumption with per-event dedup identity (§9.2.5).
3. **UNKNOWN is hidden from business code without weakening the invariant.** The application receives confirmed or definite-failure outcomes only (§6.3, §15); unresolved effects are parked, operator-resolved with mandatory evidence (§10.3, §14), never blindly retried (rule 11, §17.6). The estimator's MVP requirement for an UNKNOWN/reconciliation path is satisfied at the engine/operator layer, which is the correct layer — business code cannot mishandle a state it can never see. Provider idempotency declarations now include scope and *retention*, with explicit refusal to trust an expired provider dedupe window (§10) — this closes the N-1 hole correctly.
4. **Approval is content-bound and requester-excluding.** Subject identity/revision + canonical content digest; changed content voids a prior approval (§9.2.6–8), over-limit rejection via pure `Authorize` (§9.2.7), rejected deliveries never consume a one-shot signal (§9.2.3), and the full signal matrix is a required suite (§9.5, §17.2).
5. **No second authority is created or smuggled.** River stays delivery; minirun/K5–K8 stay execution safety; the step journal is explicitly gated by the §20 stop-rule (new primitive/package/journal ⇒ stop and ADR); `Start`/`Deliver` must map to the existing transaction/continuation authority; Batch cursor stays on the existing `minirun.RunBatch`/`CursorStore` path; Class D stays on the PostgreSQL-native path with its immutable version pin (§13, §20). The T1 catalogue and K1–K8 are untouched (§0, §20).
6. **The B/C vs D asymmetry is coherent.** Bounded classes get step-level re-entry safety without becoming workflows: no `Wait`/`Sleep`, bounded retry, compatibility-checked versions with explicit drain/migrate disposition before breaking changes (§7.3, §13.1–13.3), while D alone carries long-lived suspension and immutable version pinning. The table at §7.3 prevents the "miniature Class D" drift by contract, not by exhortation.
7. **Go honesty is preserved.** §16.2 states plainly that Go types are not a sandbox, `ctx.DB()` is a deliberate role-constrained escape hatch, and enforcement combines admission, DB roles/RLS, credential custody, deployment controls, and conformance. No guardrail is claimed that the language cannot deliver (the Rea lesson is applied: no stub validators presented as enforcement).
8. **Implementation order and acceptance discipline hold.** A → B → C → D with D behind the OD-1/OD-2 gates, operator surface last, N-1…N-6 promoted from review findings to acceptance criteria (§0, §21). The §18 responsibility table leaves exactly the business decisions with the developer and everything else with the engine — the maximal-engine/minimal-interface posture is intact.

## 2. Findings requiring incorporation

**F-1 — Conformance matrix gaps (§17). Required before implementation authority.**
The §17 families cover identity, signals, Task/Item re-entry, Batch/cursor, compatibility, capabilities, and class boundaries — but omit exactly the families where past incidents lived:
- **No Class D Flow crash/replay family.** There is no test for killing a Flow process between each pair of verb sites (Tx→Effect, Effect→Wait, Wait resumption, Sleep re-arm) in an independent runtime and verifying recorded results are returned, effects are not duplicated, duplicate wakeups are safe, and the flow never becomes driverless. Retrospect Lesson 13 ("recovery tests must perform real recovery") and the evalkit crash-recovery family demand this. It is the single largest hole in the document's own acceptance mechanism.
- **No replay-determinism/double-execution family.** §5.2/§7.2 make between-verb purity normative, but nothing executes the same logical Flow twice and compares the verb-site sequence. Without this, divergence (a re-execution branching differently between sites) is undetectable until production.
- **No tenant-isolation-through-ingress suite.** §17.6 covers cross-tenant provider connections; §17.1 covers convergence. Nothing asserts that Tenant A cannot read or mutate Tenant B's business data through *any* ingress (HTTP, schedule, webhook, Start, signal, redrive). The retrospect invariant table lists this as a generated-test requirement; add it.
- **Authorization-at-effect-execution is undecided.** §16.1 enforces permissions at operation ingress; §8.1 verifies caller authority to initiate. Whether permission revocation stops *new effect attempts* on already-running work is stated nowhere and tested nowhere (§17 has no case for it). Decide the semantics (recommendation: revocation stops new attempts; committed effects are irreversible evidence) and add the test.

**F-2 — Class D verb re-entry semantics are underspecified. Required before implementation authority.**
§7.1 defines re-entry for `Load`/`Tx`/`Effect` on Task/Item, but `Run` has no equivalent table: what replay does at a completed `Wait` (must return the recorded decision, not re-consume), at a `Sleep` (must re-arm idempotently at the same site, not double-schedule), at a definitively **failed** effect (whether the provider call re-attempts under the same `EffectID` within the K7 retry budget, or the recorded failure replays — these have opposite business consequences for transient provider failures), and how execution retry policy interacts with replay. §7.3's table contrasts properties but not re-entry behavior. State the `Run` re-entry semantics explicitly and mirror the §17.3 kill-between-sites tests for Flows (see F-1).

**F-3 — No engine clock; the determinism rule has no API to comply with. Should-fix in the Class D work unit.**
§5.2 requires between-verb code to be pure, but the context exposes no `Now()` or equivalent (§5's table lists DB/Load/Tx/Effect/Wait/Sleep only). As specified, a handler that needs the current time has no compliant way to get one except `time.Now()` — a nondeterminism source the contract itself forbids. Expose an engine-provided clock (authoritative database time, consistent with §9.3's expiry persistence) or require time to be obtained through `Load`; add the same guidance for randomness/UUID generation. This is one symbol; it removes the largest everyday source of replay divergence.

**F-4 — Per-site capability binding is not pinned in the derived contract. Should-fix in admission/contract tooling.**
`Uses` allowlists capabilities per operation (§3.3), but the site→capability mapping is not part of the derived contract checks (§13.2 lists "capability references" generically). A site that silently switches to a different capability across versions passes the current checks. Pin site→capability in the derived contract and in §3.3 admission.

**F-5 — Class A "bounded transaction" has no declared bound. Should-fix.**
§2 declares Command "a bounded transaction," but `Spec` (§3.1) has no timeout/deadline and §3.3 does not validate one; §19 defers bounds to engine policy. As written, the bound is undeclared rather than just unexposed. Document the engine-enforced default, the deployment-policy override point, and admission's refusal of unbounded configurations — "policy lives outside the declaration" is fine; "nobody owns the bound" is not.

**F-6 — The Class A external-effect prohibition is a deliberate narrowing; record it as a decision. Should-fix (documentation).**
§2/§16.1/§17.7 forbid all external effects in Class A — stricter than the earlier class contract, where a mutating Class A operation could use the effect path. The tightening is correct (synchronous provider calls in a request path are precisely the estimator's failure pattern, and `Command`+`Start` yields the same result with better durability), but it has a product-visible consequence: any feature needing a synchronous provider-backed response must be modeled as Command → Start → async completion. Record this as an explicit architectural decision with its UX consequence, so a future work unit does not "restore" Class A effects to satisfy a use case.

## 3. Minor notes (implementation-level; no contract change required)

- **Context sealing** (§5): sealing requires the unexported-method capability-token pattern; an exported interface with exported methods can be implemented (and faked) by application code. Spell this out so the seal is real, not asserted (the Rea `GuardRunContext` lesson).
- **`miniapp.Schema(migrations)`** in the §3 example vs §19, which assigns migration bootstrap to release/runtime tooling — pick one owner.
- **`miniapp.Triggers(...)`** (§12) shows a bare call; state its attachment point (per-operation registration) so triggers cannot dangle.
- **Pending-delivery durability**: §8 guarantees committed continuations cannot be lost; add one sentence making pending (pre-consumption) signal deliveries durable through restart, so `Deliver`-before-`Wait` has no crash window.
- **Canonical input fingerprint** (§4.3) needs the same canonical-encoding discipline §4.1 requires for hashes; otherwise "same key, conflicting input" detection is encoding-dependent.
- **`Authorize` purity** (§9.2.2) is normative-only; admission can lint the obvious cases (DB/Effect/HTTP calls in the closure) — state that residual enforcement is review + conformance, consistent with §16.2's honesty.
- **Verb count**: §6's "five verbs" excludes `Start`/`Deliver` (§8) and the operator surface (§14); the naming is fine, but the API-size claim should count all three surfaces.

## 4. Structural-blocker scan (examined and cleared)

Each candidate blocker was adversarially probed; none survives as a blocker:

1. **Step journal vs "no second journal."** The Load/Tx completion markers and recorded results (B/C, and verb-site history for D) are new durable state beyond today's ratified scope — but §20 explicitly refuses to smuggle it: if it needs a new primitive, package, or journal, the work stops and seeks an ADR. The gate is in the right place. Requirement carried forward: the OD-1 resolution must explicitly classify the step journal (most plausibly as K6-composed per-step claims in the canonical `kernel/pgstore`; if not, stop per §20).
2. **Atomic Tx + completion marker (OD-2).** Achievable only because engine K1–K8 state and business tables share the Miniapp-owned PostgreSQL; the document demands proof rather than claiming cross-store atomicity. Honest gate, correctly placed.
3. **Replay divergence between verb sites.** Inherent to the re-execution model; normatively banned (§5.2, §7.2), detectable by the F-1 determinism family. This is the same constraint Restate's model imposes — a known, bounded cost, not a soundness break.
4. **Hiding UNKNOWN vs the MVP reconciliation requirement.** Satisfied at the engine/operator layer (§10.3, §14, §17.6, rule 11); the requirement was that the *system* reconcile, not that business code manage the state.
5. **B/C without immutable handler pinning.** Compatible with durability: in-flight work is protected by input-schema/cursor compatibility checks, step journals keyed to logical identity, and an explicit drain/migrate/held disposition before breaking changes (§13.3, §17.5). The asymmetry with D's pin is justified by class lifetime.
6. **River delivery retries alongside engine execution retries.** Two pre-existing authorities kept distinct by §1.2/§19/§20, matching the authority table in the retrospect (Lesson 3). No new authority.
7. **`Start` convergence and input conflicts.** `LogicalExecutionID` excludes the caller; callers converge; same-key/conflicting-input is rejected, not silently attached (§4.3, §17.1.1–4). The developer-bug failure mode is loud, not silent.

## 5. Follow-through

1. Incorporate F-1 and F-2 into §17/§7 as acceptance criteria (v2.1), in the same manner N-1…N-6 were incorporated.
2. Bind OD-1 and OD-2 to named ADRs with owners before WU-BC/WU-RTD implementation; no facade code before both are decided.
3. Carry F-3 into the Class D work unit, F-4 into admission/contract tooling, F-5 into the runtime/engine policy documentation, F-6 into the architecture decision record.
4. Preserve §21's implementation order and §20's stop-rules unchanged.

**Bottom line:** the contract earns approval on its identity discipline, its atomicity placements, its refusal to expose infrastructure states to business code, and its honesty about what Go can and cannot enforce. The findings are completeness amendments to the contract's own proof obligations — none of them reopens the design.