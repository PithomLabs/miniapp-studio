## DeepSeek

# Approval Review: `interface_consolidated_v3.md`

## Verdict

**APPROVED.** No structural blockers. The document is a coherent, internally consistent target contract that resolves every finding from the v2 reviews, respects the frozen Kernel/T1 boundaries, and honestly labels the three implementation gates (SG-1, OD-1, OD-2) as gates rather than asserting them. It correctly does not authorize implementation; it authorizes the next step of implementation *planning*, which is the right boundary.

---

## Why this is approved

### 1. Every v2 review finding is closed

The disposition table in §0.2 traces each DeepSeek and Z finding to its v3 treatment. Spot-checking:

- **Approval subject revalidation (C1):** §10.4 now requires `BindTo` to be re-evaluated at delivery inside a transaction-bound `ApprovalReader`, with explicit serialization against concurrent subject mutation and typed rejection of revision mismatches. The conformance matrix (§10.8) requires racing a real subject mutation against delivery and proving the result is linearizable.
- **Deterministic site enforcement (C2):** §6.1 specifies `Site` literals and `SiteFor(prefix, key)` with canonical encoding; static admission rejects detectable non-determinism; runtime detects identity/result-schema conflicts.
- **Flow-to-Start composition (C3):** §9.3 shows the `Tx`-wrapping pattern explicitly.
- **`Uses` enforcement (C4):** §11.4 makes runtime allowlist enforcement authoritative and static analysis defense-in-depth. The site-to-capability binding is pinned in the derived contract.
- **Batch source tenant binding (C5):** §12 uses declared `SourceConnectionRef`s resolved at execution time; no connection is captured at registration.
- **`Load` snapshot semantics (C6):** §6.2 and §23.2 make the replay-snapshot behavior explicit and provide the correct guidance (new site for fresh decisions).
- **Flow replay (F-2, F-3):** §8.1-§8.4 specify replay divergence detection, per-verb re-entry rules, and deterministic time/ID via `LoadReader.Now()`/`NewID()`.
- **Class A transaction bound (F-5):** §17.1 requires a finite platform-published default and rejects unbounded configurations.
- **Class A effect prohibition (F-6):** §17.2 makes this an explicit architectural decision with the UX consequence documented.

### 2. Structural gates are honestly labeled, not asserted

The document's strongest discipline is §24.5 — the "no facade-over-claim rule":

> "The application facade MUST expose only guarantees the underlying implementation can prove. A wrapper, interface, or method name cannot make a missing kernel/store property true."

This is the correct framing. SG-1 (step-result authority), OD-1 (Flow replay history), and OD-2 (durable transaction participation) are explicitly required to be resolved against real T1/Kernel interfaces before the corresponding class implementation begins. The document does not pretend these gates are already satisfied.

### 3. Frozen boundaries are respected

§24.1 explicitly states no new Kernel primitive, no T1 expansion, no second scheduler/lease/effect/idempotency authority, no second journal, no second cursor store. The existing River, `minirun.RunBatch`/`CursorStore`, K5–K8, and PostgreSQL-native Class D paths are the only authorities. This is exactly the discipline that prevents the facade from becoming a shadow platform.

### 4. The identity model is rigorous

§4 is the load-bearing correctness section, and it is precise:

- `EffectID` and `StepID` are derived from canonical `(tenant, operation, LogicalKey, [record_id], site)` and **never** include execution ID, generation, owner, retry count, or delivery attempt.
- `SignalDeliveryID` is derived from a versioned, domain-separated encoding with exactly one source identity form per delivery.
- `LogicalExecutionID` and `StartInvocationID` are correctly distinguished — convergence across ingress paths without losing caller attribution.
- Canonical input fingerprints reject same-key/conflicting-input requests.

The "execution identity is never part of logical effect identity" rule (Design Rule 3) is the single most important invariant in the document, and it is enforced throughout.

### 5. Class boundaries are correctly enforced by the type system

The five registration forms map cleanly to the four classes:

- `Query` → `Reader` (read-only, `Unkeyed()` permitted)
- `Command` → `Writer` (write, `LogicalKey` required, may `Start`)
- `Job` → `Task` (bounded, step journal, no `Wait`/`Sleep`)
- `Batch` → `Item` (per-record, cursor, step journal, no `Wait`/`Sleep`)
- `Flow` → `Run` (durable, `Wait`/`Sleep`, version-pinned)

The sealed context interfaces (unexported marker methods) prevent application code from manufacturing privileged contexts. `SyncOperationRef[I]` vs `AsyncOperationRef[I]` makes a synchronous registration ineligible for `Start` at compile time. This is real compile-time enforcement, not advisory labeling.

### 6. The operator surface is correctly separated

§15 lists `Explain`, `ListHeld`, `Resolve`, `Redrive`, `Cancel`, `ContractCheck`, `ContractDiff` as operator actions with explicit safety requirements. The rule "an operator cannot mark an effect Applied or NotApplied without the required evidence" and "Redrive cannot manufacture a new EffectID" are the correct guards against the operator surface becoming a backdoor.

### 7. The document correctly stops short of authorizing implementation

§27 is unambiguous:

> "It is not an implementation plan, a claim that all required mechanisms already exist, or authorization to implement. The next step—when separately requested—is to have a coding agent inspect the actual repository, T1 and Kernel interfaces, and produce an implementation plan that maps every v3 contract requirement to existing authorities, implementation gaps, tests, and explicit SG-1/OD-1/OD-2 decisions."

This is the right boundary. Approving the contract is not the same as approving implementation. The document respects that distinction.

---

## Minor observations (not blockers)

These do not require changes before approval but may be worth tracking during the implementation-planning cycle:

**O1 — Class B/C semantic compatibility.** §14.3's compatibility rule for B/C covers input/step/source/cursor schema changes and effect-site bindings, but it does not explicitly require a Version bump for purely behavioral changes that don't change the derived contract. A handler whose pricing formula changed without a schema change would be "compatible" by the derived contract and could apply new behavior to in-flight Jobs. This is consistent with B/C being bounded work, and operators can drain before deploying any change, but the doc could be one sentence clearer that semantic (not just structural) behavioral changes are the developer's responsibility to drain for. Not a blocker — this is within the class's intended tradeoff.

**O2 — `ApprovalReader.DB()` naming.** The `ApprovalReader` is read-only in the sense that it exposes no write API, but its underlying transaction is lock-capable (not `READ ONLY`) to support `SELECT ... FOR SHARE`. The doc acknowledges this explicitly ("It is not a general-purpose Writer"), so this is clear enough in context. A comment in the type definition or a naming variant like `ApprovalReader` (with a `LockingDB()` accessor) would remove any ambiguity, but this is a stylistic preference, not a blocker.

**O3 — The `Aggregate` lock acquisition order.** §4.6 specifies that the lock is acquired after `BEGIN` and after establishing tenant/security context but before the handler callback. This is correct and specific. The implementation must ensure the tenant context is set within the transaction before the lock is acquired (otherwise the lock namespace could be wrong). The doc says "establish its trusted tenant/security context, then acquire the transaction-scoped advisory lock" which is the right order. Not a blocker, just worth verifying during implementation.

**O4 — Finite Class A transaction bound is a real prerequisite.** §17.1 says the platform must publish the concrete default and maximum "before the first implementation is accepted." This is honest but creates a dependency on the platform-policy work. Implementation of Class A cannot proceed without a concrete value. The implementation plan should treat "publish Class A transaction policy" as a Phase 0 deliverable.

**O5 — `ReadCapability` inside `Load` is contractually required to be idempotent.** §5.3 says "A ReadCapability MUST be side-effect-free, tenant-bound, and safe to repeat if the Load result was not committed." This is a contract requirement on adapter authors, and it is the correct requirement. But there is no runtime check that enforces it — a malicious or careless adapter could perform a remote read that has side effects. The adapter is trusted code, so this is acceptable, but the implementation plan should note that adapter review is part of the trust boundary.

None of these require a v4 before approval.

---

## Final determination

**The v3 contract is approved as the target application API for Miniapp Studio.**

It is:
- Internally consistent.
- Complete with respect to the v2 review findings.
- Honest about implementation gates (SG-1, OD-1, OD-2).
- Respectful of the frozen Kernel/T1 boundaries.
- Clear that the contract is a target, not a claim of existing implementation.
- Correct that the next step is implementation *planning*, not implementation.

The document's final design rule — *"No implementation may add a second authority or cross a frozen Kernel/T1 boundary to make the facade convenient"* — is the load-bearing discipline that prevents the "maximal engine, minimal API" thesis from becoming a facade over a shadow platform. The approval is unconditional because the document honors that rule throughout.

**Next step (separate authorization required):** commission the implementation-planning cycle described in §27. The implementation plan must map every v3 contract requirement to actual T1/Kernel interfaces, identify gaps, resolve SG-1/OD-1/OD-2 with named ADRs, and produce the Class A → B → C → D sequencing. Approval of this contract does not authorize implementation of any class.


## Z

# Adversarial Review — interface_consolidated_v3.md

**Target:** `upload/interface_consolidated_v3.md` (Consolidated Interface v3, 2026-12-05; supersedes v2)
**Predecessor reviews:** `adv_review_interface_consolidated_v2.md` (findings F-1…F-6) and the consolidated v2 reviews (DeepSeek C1–C6)
**Date:** 2026-12-05

---

## Verdict

**APPROVED — no structural blockers found.**

v3 incorporates every v2 finding substantively (not cosmetically), adds sound new contracts where the v2 reviews exposed ambiguity, keeps every frozen boundary intact, and gates the three hard implementation questions (SG-1, OD-1, OD-2) behind named ADRs with an explicit no-facade-over-claim rule. The findings below (P-1…P-5) are implementation-plan obligations and small contract polish; none reopens the design. Per §27, this approval is of the *contract*; implementation authorization remains a separate, explicitly requested step.

## 1. Incorporation verification (all v2 findings, checked against the text)

| v2 finding | v3 treatment | Verdict |
|---|---|---|
| F-1 Flow crash/replay family missing | §8.3 + §20.4: kill between every relevant verb-site pair, restart an independent runtime, per-edge cases (Tx→Effect, ambiguous Effect, terminal failure, Wait entry→delivery→restart, Deliver-before-Wait→restart, duplicate wakeups, Sleep before/after due, "never driverless") | Incorporated, thorough |
| F-1 replay determinism family | §8.1 site-sequence determinism (fail-closed divergence) + §20.5 | Incorporated |
| F-1 tenant-isolation suite | §20.9 across every ingress including operator paths and replay/recovery | Incorporated |
| F-1 authorization-at-effect-execution | §16.3 + §20.12: revocation blocks new mutating attempts; already-authorized attempt completes; linearization point defined; reconciliation never mutates; confirmed effects immutable | Incorporated, semantics are the correct ones |
| F-2 D verb re-entry table | §8.2 full Load/Tx/Effect/Wait/Sleep table (first execution / replay after completion / interrupted before completion) | Incorporated |
| F-3 deterministic clock/IDs | §5.3 `LoadReader.Now()`/`NewID()` recorded as Load results; §0.1.9; §20.13 replay conformance | Incorporated |
| F-4 site→capability pinning | §11.4 pins site → capability name + schemas + declaration fingerprint; §14.2 derived contract; §3.3 admission; §20.8/§20.13 | Incorporated |
| F-5 Class A bound | §17.1 named finite default, finite override maximum, fail-closed startup, no per-op knob; ambiguous commit reconciled by LogicalKey (§2.1, §20.11) | Incorporated |
| F-6 Class A decision record | §17.2 + §23.1 with the 5-step UX pattern and the tradeoff owned explicitly | Incorporated |
| v2 minor notes | Sealing via unexported markers (§3, §5, §10, §11, §12), migrations → release tooling (§24.6), trigger attachment (§3.4), pending-delivery durability (§9.4), canonical fingerprints (§4.1/§4.4), Authorize purity honesty (§10.2), verb counting (§0) | All incorporated |

DeepSeek C1–C6 (§0.2) were also verified in the text: approval subject revalidation with linearizable race-proofing (§10.4, §20.2), deterministic site constructors (§6.1), Run-to-Start composition inside Tx (§9.3), runtime-authoritative Uses enforcement (§11.4), per-tenant source connection resolution (§12, §20.6), and Load-as-recorded-snapshot (§6.2, §23.2). None is cosmetic; each closes a real hole.

## 2. Newly added contracts — adversarial probes (cleared)

1. **Approval revalidation (§10.4).** Digest covers canonical View + identity/revision + presentation schema + renderer version; the approver UI renders the stored pinned View, never live data; delivery re-reads the subject under a lock-capable transaction so a mutation cannot commit between revalidation and acceptance unnoticed; the applying Tx re-checks the approved revision in its own transaction. The race window is closed at three layers, and §20.2 requires racing the real mutation path. Sound.
2. **Snapshot-stable Batch sources (§12.1).** Repeating the empty-cursor read must resolve to the same snapshot; shifting live listings are inadmissible; materializing a snapshot is an external effect that must go through effect-safe verbs, not hide inside `Source.Read`. This closes a record-identity dedup hole that would otherwise be found in production. Sound.
3. **Constrained provider transport (§11.2).** Relative paths only, credential headers rejected, redirects rejected, sealed `Connection`, SDKs must ride the same transport. Partially unenforceable in Go, but §18.2/§18.3 keep the hard-enforcement/lint distinction honest, so no overclaim. Sound.
4. **Idempotency retention tri-state (§11.1) and limits tri-state (§11.3).** Zero no longer ambiguously means "never expires" or "unlimited"; conservative window anchored no later than first outbound attempt start; `Scope` derived by the engine from connection metadata, never operation input. Sound.
5. **LogicalKey tombstones (§4.4).** Non-reusable keys with identity state that must not be GC'd while work is pending/held/unresolved. This is the necessary price of duplicate protection; storage is bounded by business key cardinality (see P-5). Sound.
6. **Aggregate lock placement (§4.6).** Transaction-scoped advisory lock acquired after BEGIN as the first application-visible operation, released at commit/rollback, never held across provider calls/waits; one lock per Tx; no lock-ordering cycle is introduced by the contract itself; hash collisions degrade concurrency without breaking isolation (§20.10). Sound.
7. **Deliver-before-Wait (§9.4).** Durable buffer, no in-memory window, business expiry starts at Wait commit; Approval deliveries before the Wait opens are rejected without consumption — you cannot approve what was never shown. Sound.
8. **Class A ambiguous commit (§2.1, §17.1).** A timeout is not proof of rollback; outcomes reconcile by stable LogicalKey and the atomic command-result record; §20.11 tests the lost-commit-response duplicate. Sound.
9. **Flow loop-until-condition pattern.** Verified against §8.1/§8.2/§10.3: iteration counts derived from recorded Wait results remain deterministic on replay, and a replayed completed Wait returns its consumed event rather than the next queued one; N events require N distinct sites. No determinism trap.
10. **Sync/async compile-time split (§3).** `SyncOperationRef`/`AsyncOperationRef` with unexported seals make Query/Command ineligible for `Start` at compile time. Sound.

## 3. Structural-blocker scan (examined and cleared)

- **Step journal vs frozen authorities.** §24.2 (SG-1) requires the StepID/result representation to be mapped to existing approved authorities, names the K6-composed per-step claim in `kernel/pgstore` as a candidate "only if proven," and mandates STOP + ADR otherwise. §7.3 forbids a separate B/C journal. This is exactly the gate placement the v2 review required. Not a blocker.
- **Atomic Tx + marker (OD-2).** §6.3/§7.1 make the same-transaction requirement normative, §7.1 explicitly rejects a post-commit marker write (crash would duplicate the write), and §24.4 blocks non-atomic dual-write without a recovery/reconciliation proof. Honest. Not a blocker.
- **D replay history (OD-1).** §24.3 requires a named ADR proving verb-site history in the existing PostgreSQL-native path; §24.5 forbids the facade from asserting a property the implementation cannot prove. Honest. Not a blocker.
- **Class A provider-read prohibition (§23.1).** Stricter than the v2 finding required (it bans even read-only provider calls in Class A). It is a deliberate, owned tradeoff with the UX consequence documented (§17.2). Defensible: one uniform rule (any provider access ⇒ async class) is simpler to enforce and impossible to "accidentally" bypass via a supposedly read-only adapter. Accepted; see P-4.
- **Revocation semantics.** The linearization point (attempt authorization/claim commit) is defined; reconciliation is explicitly non-mutating; confirmed effects are immutable evidence. No contradiction with §15's error model. Not a blocker.
- **Frozen boundary restatements (§24.1)** are consistent with every mechanism v3 introduces: the connector, approval-reader lock helper, and aggregate lock are each tied to "existing approved authority" with a stop rule. No new competing authority is created by the contract.

## 4. Findings (non-blocking; carry into the implementation plan / contract polish)

- **P-1 — Policy identity derivation must be specified.** §10.7/§14.2 make "authorization policy identity/version" part of the derived contract, but Go closures have no inherent stable identity. The implementation plan must define the derivation (recommend an explicit developer-declared policy version identifier parallel to `Spec.Version`, or a build-provenance fingerprint of the declaration site). The fail-closed "refuse/hold delivery if the pinned policy version is unavailable" fallback is correct and must remain.
- **P-2 — One-shot signal reuse across multiple Wait sites.** §10.3 correctly defines that reusing a one-shot declaration at another Wait site does not reset it, so a second Wait under the same declaration starves. The semantics are right, but ContractCheck SHOULD flag (or admission SHOULD reject) a one-shot signal mapped to more than one `wait_site` in a single Flow version, so the trap is caught before deployment rather than by an expiring-or-hanging Wait in production.
- **P-3 — Delivery-transaction lock capability.** §10.4 requires the approval delivery transaction to be lock-capable (not READ ONLY) and to host application `SELECT … FOR SHARE` reads through `ApprovalReader`. The implementation plan must confirm the existing signal-delivery authority can do this; if its transactions are read-only by policy, that is an explicit ADR item alongside SG-1/OD-1/OD-2. The contract already constrains this to an existing approved authority — the plan just has to verify it.
- **P-4 — Record the Class A read prohibition as a product decision.** §23.1's ban includes read-only provider calls (address validation, enrichment previews, similar request-path features). The tradeoff is owned and defensible, but product documentation should state it so a future work unit does not re-litigate it as a defect.
- **P-5 — Tombstone/compaction design.** §4.4's never-reuse rule implies permanent per-(tenant, operation) key identity state with detailed results compactable but identity/conflict state retained. The implementation plan should include that storage design explicitly, keeping the never-GC-while-pending/held/unresolved rule intact.
- **Minor — `LoadReader.Now()`/`NewID()` wording.** §5.3 says "the first returned value is recorded as the Load result"; the operative rule is that a completed Load's callback is never re-executed (§8.2), so the recorded *return value* covers any number of internal reads within one callback. One clarifying sentence would remove the ambiguity; no behavior change.

## 5. Carried-forward conditions (unchanged from v2 review)

1. SG-1, OD-1, and OD-2 each require a named ADR with an owner, proven against the actual T1/Kernel interfaces, before B/C step journaling and before Class D facade implementation. §25's dependency order already enforces this; keep it.
2. §20's conformance obligations — especially the kill-and-restart families (§20.3/§20.4), the approval race (§20.2), and the tenant-isolation suite (§20.9) — are acceptance criteria, not aspirations; tests that time out are unproven (§20 preamble).
3. No implementation begins from this document alone; the next step is the reconciliation plan v3 itself calls for in §27.

**Bottom line:** v3 does what a consolidation should — it converts review findings into normative, testable contract language, refuses to resolve the hard implementation questions by assertion, and keeps the developer surface small without transferring correctness work back to the application. No structural blocker stands between this contract and an implementation-planning effort.