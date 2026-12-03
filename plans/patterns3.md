# Kernel primitive extraction: brutal T0/T1/T2 sort of patterns1–2

**Status:** proposal. Inputs: `plans/patterns.md` (rev. 1, four apps),
`plans/patterns2.md` (rev. 2, five apps), frozen `plans/roadmap8.3.md`,
`plans/prompt74*.md`, `docs/adr/kernel/0001-txpolicy-cancel-authz.md` (proposed),
K3-tx gap evidence, K3 source.
**Hard rule (this document's constitution):** kernel primitives are domain-agnostic
mechanisms. Anything else is userland. No exceptions, no matter how many miniapps
want it.
**Verdict up front:** **zero new kernel primitives. One in-flight contract completion
(K3-TX, ADR-0001).** Everything in patterns2's G1–G12 goes to blessed userland (T1),
recipes (T2), or the kill list — including G1's verdict algebra, which patterns2
pitched for kernel and this document overrules (see §2.2).

## 0. Doctrine and tiers

Linux doctrine, adapted: the kernel owns **mechanisms that enforce isolation,
authority, and durability**; policy lives in userland. `libc` (rich, shared,
conformance-tested) is not the kernel, and that distinction is what keeps the kernel
auditable. For Studio:

A capability enters the kernel (T0) iff **all five** hold:

1. **Generic** — the contract names no business meaning: no dollars, documents,
   mail, models, or verdicts-over-proposals. Permission{Subject,Object,Operation}
   passes; SpendAction{recipient, amount_cents} fails.
2. **Irreducible** — it cannot be composed from existing primitives without losing a
   security property. The test is concrete: does userland composition leave a race,
   window, or bypass the kernel cannot close? Shared code, however critical, fails
   here (§3.7.6 test 2: "not merely shared code").
3. **Boundary-bearing** — it guards a trust boundary (who may act), enforces
   isolation (who is separated from whom), or guarantees durability/ordering the
   kernel already promises. Pure convenience fails here.
4. **Freezable** — types, errors, and ordering guarantees can be frozen for years.
5. **Post-handoff autonomous** — works on Miniapp-owned resources only, no live
   Studio (§3.7.1).

Tiers:

- **T0 Kernel** — K1–K8 + ratified changes only. §3.7.6 gate, stdlib+pgx,
  kerneltest conformance, digest-bound approval. Grows ~never.
- **T1 Blessed userland** — Studio-shipped, versioned Go modules with
  conformance-style suites, owned outside `kernel/`, evolving faster than T0.
  Templates default to them; admission lint mandates them where required. This is
  where 90% of G1–G12 belongs: no hand-rolling, shared tests, zero kernel-surface
  growth. Blessed ≠ kernel: substitution is permitted where the contract allows,
  and versions are not digest-bound to kernel approval.
- **T2 Recipes/specs** — docs, MiniappSpec extensions, fixture corpora, runbooks,
  report templates. No code ownership.
- **KILL** — do not build at any tier, with the reason recorded so future prompts
  don't re-litigate.

The one question that decides every row below: **"What breaks if this stays
userland?"** Inconvenience or duplication → userland. TOCTOU, unfenceable races, or
unenforceable isolation → kernel. Only one open item passes. That is the point.

## 1. Verdict table: every patterns2 gap, sorted

| ID | Mechanism | Verdict | Reason in one line |
|---|---|---|---|
| G1-algebra | Closed Verdict + WorstWins + Zone | **T1** (overrules patterns2) | Pure shared code; kernel status can't stop callers ignoring verdicts; K3 package doc already places policy evaluation in userland |
| G1-Classify | Conservative-default effect classification | **T1** | Heuristic over provider routes (domain knowledge); unknown→all-categories is policy, not mechanism |
| G2-gateway | Connector gateway HTTP client | **T1** | Provider adapter: explicitly excluded from kernel (§3.7.3); K7 already owns the retry mechanics |
| G2-tooloop | Agentic tool loop + terminal-tool shape | **T1** | Model-call wrapper: explicitly excluded (§3.7.3); empty-tool runs and skill allowlists are loop policy |
| G2-budget | Call/spend budget ledger | **T1** | Rate limiting + quota: excluded; K6-backed counters are userland composition |
| G2-router | Model routing by intent/performance | **T1** | AI-domain; fails genericity outright |
| G2-context | Gateway-unit context fitting | **T1** | AI-domain; fails genericity outright |
| G2-frame | Untrusted-span framing helpers | **T2** | Naming convention; a doc page, not a module |
| G3 | WriteReviewed provenance guard | **T1** | AI-memory domain; K4 already owns the sink mechanism |
| G4 | Canary issue/plant/scan | **T1** | Detection technique, evadable by design (§11.4: signal, not control); no stable security semantics to freeze |
| G5-pipeline | Named-step runner + repair menus | **T1** | Workflow/orchestration engine: explicitly excluded (§3.7.3) |
| G5-workers | Bounded worker pool | **T1** | Execution orchestration: excluded; budgets/fault-tests are loop policy |
| G5-delivery | Delivery journal + restore barrier | **T1+T2** | K5/K6 composition (journal) + ops runbook (barrier); no new durability primitive |
| G5-hold | Sprite Task hold + tick recipe | **T2** | Deployment recipe; Sprite API wrapper is a provider adapter |
| G5-loopguards | Automation recursion budgets | **T1** | Rate limiting + workflow: excluded from kernel, fine as lib |
| G6-attack | Attack-eval scaffold + fixtures | **T1 test helpers + T2 corpus** | Test scaffolding is never kernel; kerneltest stays kernel-only |
| G6-drill | Drill runner (prod path, stubbed connectors) | **T1 test helper** | Same; zero-prod-call assertion is test code |
| G6-fault | Fault-injection seams | **T1 test helpers** | Same; seams live in the T1 modules under test |
| G7-record | Run-record schema + report template | **T2** | Schema convention + template; consider MiniappSpec annex, never kernel |
| G7-undo | Per-item undo + honesty clause | **T1 types + T2** | Reversal is domain logic; saga patterns are orchestration |
| G7-status | /health + /api/status contract | **T2** | Operational convention; a spec page |
| G8 | Session cookies + CSRF + headers + demo mode | **T1** | Web-framework middleware; HMAC helpers are crypto recipes, and key custody is excluded |
| G9 | Intake/atomic/ids/singleflight/release | **T1 miniapp stdlib** | Boring helpers by definition; userland's finest hour |
| G11 | Approval categories/policies/expiry/receipts | **T1** | Human workflow engine: excluded; receipt-as-idempotency-key is K6+K8 composition |
| G12-bound | Route registry + strict JSON + degraded routing | **T1** | HTTP framework; strictness is valuable middleware, not a primitive |
| G12-cap | Signed expiring capability links | **T1** | Needs key custody (excluded); mint/verify-given-key is a crypto recipe |
| K3-TX | Tx-capable grant evaluation at cancel boundary | **T0 (ADR-0001, in flight)** | THE exception: opaque userland policy inside a kernel tx is TOCTOU by construction — irreducibility proven by the gap doc |

Two patterns from §2 of patterns2 need no action: P15 (already kernel law:
stdlib+pgx-only) and P27 (process, adopted in §6/§8 below).

## 2. T0: the kernel extraction (deliberately tiny)

### 2.1 The only open kernel work: complete K3-TX (ADR-0001)

**Standing:** `docs/adr/kernel/0001-txpolicy-cancel-authz.md` (proposed, six owner
amendments) + draft implementation in tree (`authz.TxPolicy`, `pgstore/lifecycle.go`,
`minirun/cancel.go`, migration `000007`). WU-BC rows 6/19 (+11/23 sub-parts) and M5
wait on ratification. This document **endorses the ADR's direction without
re-litigation** and records why it — and only it — qualifies as kernel work:

- **Generic:** `AllowsTx(ctx, tx, Permission) → (bool, error)` names no business
  meaning. Same vocabulary as K3.
- **Irreducible (proven, not asserted):** `k3-tx-gap.md` §3 evaluates six userland
  resolutions and rejects all six — check-then-act is the forbidden TOCTOU race,
  snapshots/advisory locks are unsound, attestation is forbidden, Memory-only is a
  half-measure. When every composition fails closed-form, the mechanism belongs
  below the composition layer. This is the §3.7.6 test 2 evidence, already written.
- **Boundary-bearing:** it closes the revoke-between-check-and-transition window on
  lifecycle state. Authorization consulted inside a kernel transaction that cannot
  join that transaction is not "degraded" — it is a different, broken protocol.
- **Freezable:** one interface method + `CheckTx` + lock-order norm (grant →
  lifecycle → K6) + tx-polarity pairing. No grant-table ownership change (Option A
  correctly rejected: no second authority system).
- **Autonomous:** pgx.Tx against Miniapp-owned Postgres; Memory polarity for tests.

**General rule extracted (apply forever):** *authorization consulted inside a kernel
lifecycle transaction MUST be transaction-capable; opaque userland policy on such a
path is TOCTOU by construction and the slice STOPS, exactly as WU-BC did.* The stop
was the system working. Future prompts must not "resolve" such stops with ordering
tricks (§4 of the gap doc documents the accepted check-then-act residual for
entry/item/effect paths — that residual is explicit, reviewed, and confined to
non-cancel paths; cancel stays in-tx-only).

**Scope lock:** TxPolicy is required ONLY at the two cancel entrypoints (ADR decision
5). Any proposal to widen TxPolicy to entry/item/effect checks must re-prove
irreducibility per path — the entry-path residual was consciously accepted, and
"consistency" is not irreducibility.

### 2.2 Overruled: verdict algebra stays T1 (patterns2 G1 corrected)

Patterns2 proposed a `policy` package (Verdict + WorstWins + Zone) as kernel or
"kernel-or-userland." **Overruled: T1, purely.** Four independent reasons, any one
sufficient:

1. **Kernel status cannot prevent the failure mode.** The risk is a miniapp
   aggregating wrong (best-wins, OR-aggregation, ignoring unknowns) or ignoring the
   verdict. Those are caller bugs in pure code. T0 membership changes nothing about
   them — only lint, review, templates, and conformance-style tests do, and all four
   work identically from T1. A kernel primitive that cannot enforce its own safety
   property is ceremony.
2. **It fails §3.7.6 test 2 on its face:** worst-wins over a closed set is the
   textbook case of "merely shared code" — pure, stateless, no boundary crossed, no
   durability, no isolation. Five independent implementations prove *demand*, and
   §3.6 rule 2 says demand is not the test ("does not become Kernel-owned merely
   because several Miniapps use it").
3. **The freeze already placed it.** `kernel/authz/authz.go` package doc: K3 "is not
   a business policy engine: standing policies, thresholds, approval rules, and
   lifecycle semantics live in Miniapp userland tables." Verdicts over business
   proposals ARE business policy. Moving them into K3 contradicts the frozen text
   more directly than anything in ADR-0001 (which adds a method, not a domain).
4. **§8.4's mandate covers Studio, not miniapps.** The roadmap requires worst-wins +
   ALLOW/REVIEW/BLOCK for Studio's deterministic decisions. Extending that mandate to
   Miniapp data-plane code would be a product-boundary change (§5: Studio "does not
   operate customers' business processes"), not a kernel addition.

**Reopen conditions (exact, so this stays overruled until evidence, not enthusiasm,
returns):** (a) a shipped miniapp bypasses the T1 `policy` module with a hand-rolled
verdict that fails adversarial eval where the T1 module passes — bypass evidence, not
hypothetical; or (b) the Owner ratifies a miniapp-facing verdict mandate equivalent
to §8.4. Until then, G1-algebra lives in §3 as the highest-priority T1 module.

### 2.3 Internal kernel layering (rule, not code)

To stop future category errors, the kernel has three internal layers with different
change gates:

- **Contracts (K1–K8):** vocabulary + evaluation interfaces + store interfaces.
  Change requires §3.7.6, full stop (ADR-0001 is the template).
- **Execution layer (`minirun`):** tick/batch/cancel lifecycles composing the
  contracts. May grow ONLY by composing existing contracts with no new public
  surface; any new public type, method, or semantic (e.g. a new cancel entrypoint
  shape) is a contract change and needs the ADR. Prompt74's "no generic cancellation
  framework" is this rule applied: cancel stays two concrete entrypoints, not a
  framework.
- **Adapter (`pgstore` + migrations):** the one canonical store. Forward migrations
  only; lock-order norms (ADR-0001 decision 10(g): grant → lifecycle → K6) are
  normative for every multi-row path, enforced by review + deadlock-freedom tests,
  never by convention alone.

### 2.4 Explicit non-additions (frozen; cite this section to close future asks)

| Ask | Frozen answer |
|---|---|
| K9 verdict/policy primitive | No (§2.2). T1. |
| Kernel-owned grants table (Option A) | No — rejected by Owner decision in ADR-0001. No second authority system. |
| Scheduler / cron / tick service in kernel | No — scheduling explicitly excluded (§3.7.3). T1 lib + T2 recipe. |
| Pipeline / worker-pool / workflow engine in kernel | No — orchestration engines explicitly excluded (§3.7.3). T1. |
| Gateway client / tool loop / router / model wrappers in kernel | No — provider adapters and model-call wrappers explicitly excluded (§3.7.3). T1. |
| Capability/credential broker, egress proxy | No — explicitly excluded (§3.7.3). No implicit direct-key fallback, ever (§11.2). |
| Second persistence adapter (SQLite/memory-as-prod/etc.) | No — Postgres-only v0 freeze (§3.7.1/K8). Memory stays test/CLI-only. |
| Generic cancellation framework | No — prompt74 constraint; two concrete TxPolicy entrypoints only. |
| HTTP boundary / session / CSRF in kernel | No — web framework is userland at every layer. T1. |
| Approval workflow / notification dispatch in kernel | No — explicitly excluded (§3.7.3). T1 on K5/K6/K8. |
| Delivery journal as new primitive | No — K5/K6 composition; journal placement is deployment topology (T2). |
| `CANCELED`/`CANCEL_REQUESTED` in K5/K6 vocabularies | No — prompt74 constraint; cancel lives in lifecycle records, terminal pairs stay (lifecycle × K6-failed-typed). |

Any row here reopens ONLY through §3.7.6 with irreducibility evidence of
k3-tx-gap.md quality (six rejected compositions, not one paragraph of enthusiasm).

## 3. T1: the blessed userland program (where G1–G12 actually get built)

Brutal does not mean nihilistic: the five apps prove these mechanisms get hand-rolled
badly when unowned. T1 is the answer — Studio-shipped, versioned Go modules with
conformance-style suites, living outside `kernel/`, evolving without §3.7.6. Ranked
by (blast radius × hand-rolled copy count):

| # | Module | Absorbs | Kernel seam | Conformance proof |
|---|---|---|---|---|
| T1-1 | `policy` — Verdict, WorstWins, Zone, purity contract, table-test scaffold | G1 (all five apps' decide/evaluate) | None (pure); admission lint bans ad-hoc verdict enums | SpriteGuard 15 + Airlock decide tables + Hearth any-ask as Go tests |
| T1-2 | `approvals` — categories, ask/allow, expiry, proposals, decision+execution receipts | G11 (Hearth), Airlock review claim | K6 (execute-once key) + K8 (receipts) | Double-decide idempotency, expiry sweep, untrusted-turn forcing |
| T1-3 | `httpbound` — registry, strict JSON, 404/405/413-before-read, degraded routing, capability links | G12 (Hearth), G8-half | None (middleware); key custody stays app-side | Port of Hearth Run-55 cases + edge-auth matrix |
| T1-4 | `aillib` — gateway client, tool loop (+empty-tool runs, skill allowlists, canary-arg scan), budget ledger, router, context fit | G2, G5-skills-half (Station, Airlock, Hearth) | K6 (budget claims); K7 (retry mechanics reused, not wrapped) | Scripted-fake-model suite: malformed args, unknown tool, no-submit, over-budget, allowlist violation |
| T1-5 | `runlib` — step runner, worker pool, delivery journal, loop guards, hold helper, serialization ladder | G5 (Station, Hearth, Doppel, Airlock) | K5/K6 (claims, outcomes, UNKNOWN); TxPolicy at cancel boundaries only | Fault-injection suite (Hearth Run-53 cases); restore-barrier tests; recursion-budget tests |
| T1-6 | `canary` — issue/plant/scan(raw+decoded) | G4 (Airlock, Doppel; closes Hearth D11) | None (detection lib) | Encoded-exfil corpus (base64/hex/URL, per-variable attribution) |
| T1-7 | `evidence` — run-record writer, report template, undo types, status types | G7 (all five) | K4 (sink) + K8 (receipts) as backends | Golden report fixtures; refusal-fidelity check (DENY == ALLOW detail) |
| T1-8 | `webauth` — HMAC sessions, CSRF check, security headers, rate limit, public-demo mode | G8 (Airlock) | None | Session forgery/expiry/replay negatives; header presence tests |
| T1-9 | `ministd` — intake validate, atomic write, run IDs, singleflight, restart sweep | G9 (all five) | K6 (sweep claims) | Traversal/corruption/double-apply negatives |
| T1-10 | `evalkit` — attack scaffold, drill runner, fault injector, shared fixture corpus | G6 (SpriteGuard, Airlock, Hearth) | None (test-only; never imported by prod paths — lint-enforced) | The corpus itself + "not a brick wall" controls |

T1 governance (without this, T1 rots into a second kernel):

1. **Location + deps:** outside `kernel/`; stdlib + pgx + T0 kernel imports only.
   Any T1 module importing another T1 module must declare it; cycles forbidden.
2. **No authority invention:** T1 modules enforce through T0 contracts (K3 check,
   K6 claim, K8 receipt) or not at all. A T1 module that mints its own authority
   (own grants, own bypass) is rejected in review — same rule as MCP ("no parallel
   queue," prompt74 §5).
3. **Conformance-style suites ship with the module** (right column above), run in CI,
   versioned with the module. A T1 module without its suite is not blessed — it's a
   gist.
4. **Substitution permitted where the contract allows:** miniapps MAY replace a T1
   module with their own implementation iff it passes the module's suite + admission
   lint. Blessed is the default, not the jail. (This is exactly why T1 is not T0:
   T0 forbids reimplementation per §3.6 rule 4; T1 merely makes it pointless.)
5. **Evolution:** minor versions freely; breaking changes with migration notes. No
   §3.7.6, no Owner ratification — but no silent upgrades either (Miniapp pins
   versions in go.mod per §3.7.4 habit).

## 4. T2: recipes and specs (docs with teeth)

| Item | Form | Source |
|---|---|---|
| Untrusted-span framing convention (`<document>` etc.) | Doc page + linter wordlist | P3/G2-frame |
| Memory hygiene rule (reviewed-decisions-only) | Doc page + review checklist | P3/G3 |
| Delivery-journal placement + restore barrier | Deployment runbook | P21/G5-delivery |
| Tick/wake recipe (hold, external cron, claim-vs-deliver) | Runbook + `sprite.Hold` snippet in T1-5 | P14/G5-hold |
| Run-record schema + status/stale semantics | Versioned spec (MiniappSpec annex candidate) | P11/P23/G7 |
| Strict-boundary checklist (404/405/413/auth-before-availability) | Review checklist backing T1-3 | P19/G12 |
| Adversarial fixture corpus (OCR confusions, injections, encoded exfil, Run-50 set) | Versioned data + T1-10 runner | P12/G6 |
| Honest-undo clause ("mail sent stays sent") | Template default text | P22/G7 |
| Approval-binding tuple for miniapps (mini §5.5) | Spec: what a pre-effect recheck must cover | P16/G11 |
| D07 rule ("ship the shared code first") | Process rule in contributing guide | P9/Hearth |

T2 items are enforced by template defaults (the golden template emits them
pre-filled) and review checklists, not by code. A T2 item that starts needing code
enforcement graduates to T1 — never directly to T0.

## 5. KILL list (do not build at any tier)

| Killed idea | Reason |
|---|---|
| Whole-machine checkpoint wrapper | Doppel subtlety stands: document, don't wrap. A wrapper invites mid-run self-restore. T2 one-pager at most. |
| Provider domain schemas (Box/Pinecone shapes) in framework | Domain data. App-owned, forever. |
| Behavior-memory vectors as a framework service | Doppel-domain. App-owned. |
| Framework-owned LLM SDK / model catalog | Provider adapter + catalog: excluded; embeds pricing/capability churn into platform code. T1-4 takes connection IDs, never model opinions. |
| Public-demo mode as a framework auth profile | Airlock-specific product decision. T1-8 may document the recipe; no blessed "demo mode" flag that miniapps enable without thinking. |
| Generic "undo framework" with automatic compensation | Compensation is domain logic; automatic compensation is a saga engine (excluded). T1-7 undo *types* + app-written reversals only. |
| Second T0 verdict vocabulary alongside §8.4 | One vocabulary (ALLOW/REVIEW/DENY). T1-1 aliases WARN→REVIEW once, documents it, never again. |
| Kernel-side prompt/guardrail helpers | Prompts are business logic; guardrails are model-domain. Even T1 keeps them as validated structs, never prose templates.

## 6. Enforcement without kernel status (how T1/T2 bite)

Kernel membership enforces itself through §3.7.5 (path registry, import lint,
kerneltest, digest binding). T1/T2 need equivalent teeth, or miniapps will
hand-roll around them. All of this is Studio-side (admission, templates, review) —
not kernel work:

1. **Admission lint rules (new, mechanical):** no ad-hoc verdict enums outside T1-1
   (AST grep for `ALLOW|DENY|QUARANTINE` stringly enums); no `http.ServeMux`
   bypass around T1-3's registry for miniapps declaring HTTP ingress; no prod-path
   import of T1-10 (`evalkit` test-only); no private `kernel/*` imports (already
   §3.7.5 rule 2 — extend the same check to T1 internal packages).
2. **Template defaults (golden template <500 lines):** emits T1-1/T1-2/T1-7 wiring,
   T2 framing + hygiene + honesty-clause text, and the evalkit scaffold pre-filled.
   The default path must be shorter than the hand-rolled path — that is the entire
   enforcement strategy for T2.
3. **No-duplication review (human):** §3.7.5 rule 4 already makes semantic
   duplication a PR rejection criterion for T0. Extend the checklist to T1: a second
   verdict aggregator, second strict-JSON decoder, or second worker pool is rejected
   with a pointer to the blessed module (the D07 rule, institutionalized).
4. **Substitution gate:** where a miniapp replaces a T1 module, admission requires
   the module's suite green against the replacement + a written reason. This keeps
   T1 honest too — a blessed module nobody would substitute is a module earning its
   place.

## 7. §3.7.6 pre-assessment (for the record)

- **ADR-0001 (TxPolicy):** the §3.7.6 vehicle for the only T0 change in this
  document. Status: proposed + owner-amended ×6 + draft implementation in tree.
  Nothing in patterns3 widens it. Ratification unblocks WU-BC rows 6/19 and M5.
- **No other ADR is recommended by this document.** In particular: no K9 verdict
  primitive (see §2.2 + reopen conditions), no grants-table ownership change
  (Option A stays rejected), no adapter addition, no vocabulary change.
- **Future §3.7.6 filings must meet the k3-tx-gap.md bar:** enumerate every
  userland composition, reject each in closed form (race named, window measured,
  or authority invented), and only then propose the contract. "Five apps need it"
  is T1 evidence, never T0 evidence.

## 8. Roadmap fit and acceptance

**Fit (no frozen boundary moves):** eight primitives stay eight; K3 gains one method
via the already-open ADR vehicle, not a ninth box; §3.7.3 exclusions are respected
verbatim (every excluded item lands in T1/T2/KILL, none in T0); product boundary
untouched (Studio still operates nothing post-handoff; miniapps still own their
business effects); prompt74 constraints honored (no generic cancellation framework,
K5/K6 vocabularies frozen, single adapter, B/C cancel in minirun + TxPolicy only).
The K3-tx STOP is recorded as correct process, and §2.1's general rule makes it
repeatable.

**Acceptance gates (brutal, measurable):**

1. ADR-0001 ratified; WU-BC rows 6/19 + 11/23 sub-parts implemented per §10.2
   verbatim; M5 re-derived green across Memory/PG16/PG18/`-race`.
2. T1-1 through T1-4 shipped with suites (the four highest-leverage modules);
   golden template uses them with zero hand-rolled duplicates (lint proves it).
3. "Second implementation" test: one app core (SpriteGuard guard or Hearth
   approvals) reimplemented on T0+T1 with ≥60% non-business LOC reduction and
   identical verdicts on the shared attack corpus.
4. Zero new `kernel/` public surface beyond ADR-0001 (diff the public API against
   the frozen list; any drift fails the gate).
5. Zero D07 findings ("duplicate-then-extract") in the next two miniapp reviews.
6. This document's §2.4 table cited to close at least one future "should X be
   kernel?" ask without a meeting. (If the table doesn't get cited, it failed.)

## Appendix A. Inputs and provenance

- `plans/patterns.md` — rev. 1: P1–P15, G1–G10 (four apps).
- `plans/patterns2.md` — rev. 2: P1–P27, G1–G12 (five apps). Overruled on exactly
  one point: G1-algebra's kernel candidacy (§2.2). Everything else survives as
  T1/T2 with its evidence intact.
- `plans/roadmap8.3.md` — frozen: §3.6 boundary rules, §3.7 K1–K8 + exclusions +
  §3.7.6 gate, §8.4 Studio verdict mandate, §11.2–11.4 Doppel/SpriteGuard lessons.
- `plans/prompt74*.md` + `plans/evidence/wu-bc/k3-tx-gap.md` — the live boundary
  dispute and its correct STOP.
- `docs/adr/kernel/0001-txpolicy-cancel-authz.md` — the Option-B resolution vehicle.
- `kernel/authz/authz.go` — K3's frozen "not a business policy engine" text, which
  decides §2.2 reason 3.

## Appendix B. Do the five apps rely on a coding agent? (No — and why it matters)

**No. All five are deterministic programs that call models as bounded components:**

- Airlock: Ollama tool loop (3 fixed tools, ≤6 calls/doc, schema-only answer);
  model-written snippets run in a jail. Task-scoped extraction, not agentic coding.
- Doppel: the LLM writes explanations after the deterministic verdict. It never
  decides, never acts.
- Station: Jev typed Q&A, Ollama scriptwriting, headless Claude on a fixed repair
  menu with `--tools ""` (zero tools: it can answer, never act). Models are oracles;
  the "agent" is the scheduled pipeline program.
- SpriteGuard: Ollama proposes the next tool call over fixed spend tools. Proposer
  only — no code, repo, or deployment surface.
- Hearth (closest, still no): Hearth's own code owns the tool loop (`agent.py`);
  the chat model is an interchangeable brain with a pinnable Mock; self-update PRs
  require human-gated merge with CI checks. No embedded OpenCode/Claude; runs fully
  in Mock with zero model.

**Why not:** (1) authority — open-ended agents can't be worst-wins aggregated;
(2) bounded cost — fixed tools/caps/budgets per invocation vs. unbounded sessions;
(3) survivability — Sprites sleep, processes restart; durable state resumes, agent
sessions don't; (4) evaluability — $0.00-take evals and drill buttons need replayable
production paths; (5) blast radius — an agent's shell/repo/network surface is what
these apps exist to contain. Station's `--tools ""` Claude is the exception proving
the rule: an agent CLI stripped to an oracle.

**Kernel implication:** this is roadmap §3.4 in the wild (miniapps are deterministic
programs; models are declared, bounded, untrusted inputs). It confirms §3.7.3's
exclusion of model-call wrappers and forbids any future agent-runtime primitive:
a kernel that hosted agent loops would contradict the data-plane contract. T1-4
(`aillib`) stays a library of bounded calls — never a session, never a harness.

## Appendix C. Frameworks the five apps use (none) — a constraint on T1

| App | HTTP | Persistence | Frontend | Tests | Frameworks |
|---|---|---|---|---|---|
| Airlock | stdlib `http.server` + static HTML | SQLite via stdlib, no ORM | Static HTML | `unittest` | Zero |
| Doppel | `node:http` builtin | JSON files | Vanilla JS | `node --test` | Zero |
| Station | None (batch → static files) | Files + local state | Static HTML via jinja2 | `pytest` (dev) | Zero |
| SpriteGuard | stdlib HTTP for local serve | SQLite via stdlib | None (CLI + status) | stdlib tests | Zero |
| Hearth | stdlib `http.server` + own registry | Markdown/JSONL + locks | Preact+htm vendored, no build | unittest + node --test + Playwright | Zero |

Dependencies that exist are **capability libraries** (Pillow, lxml, openpyxl, pypdf,
Playwright) — file-format muscle, never control flow. Nothing owns their lifecycle:
no router, ORM, DI container, migration runner, validation framework, or middleware
chain. Each app IS the framework for its one job, which is precisely why Hearth's
strict boundary is ~100 lines over stdlib instead of a configuration battle — and
why Hearth vendors Preact rather than installing at deploy (no build-time supply
chain).

**Constraint on the T1 program:** blessed modules must be libraries, never
frameworks — called, not calling; no lifecycle ownership, no magic. T1-3 is helpers
around stdlib `http.ServeMux` in Hearth's registry-over-stdlib shape, not a router;
T1-5's runners take explicit `fn` handlers with bounded contracts (the `Tick`
shape), never a harness. Any T1 proposal that inverts control, owns a process
lifetime, or requires a build step fails review on this appendix alone.
 |


