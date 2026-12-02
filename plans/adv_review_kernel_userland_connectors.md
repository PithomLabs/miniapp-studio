# Adversarial Review — Connector Abstraction Layer under the Kernel/Userland Plan

**Target:** `plans/kernel-userland-architecture-plan-v3.md` (with v1/v2
as incorporated context), scoped to the **connector abstraction
layer**: the generic runtime client (`Discover`/`Invoke`), dynamic
discovery, the grant record as the kernel/userland seam, the Composio
adapter, Custom API handling, and the Fly-managed vs Studio-managed
split. **Role:** deliberate adversary. This review enumerates perils,
pitfalls, and disadvantages only; silence on a topic is not approval,
and nothing here authorizes implementation. Design-only review; no
code, live calls, or migrations performed.

**Live grounding:** this review is written the same day Studio's own
Box intake hit gateway `403 "request is not supported by this
connector"` on documented calls that returned 200 thirteen hours
earlier (same sprite, same connector handle, fresh OAuth, allow-all
policy — see `plans/w2/evidence/box-20261202T050740Z.json`). Several
perils below are not hypothetical; they have same-day evidence.

**Verdict in one line:** the layer concentrates every hard problem —
enforcement stability, identity issuance, secret scope, revocation
availability, audit honesty — at exactly the seams the plan declares
"someone else's problem" (Fly's gateway, the Mini's receipts, a
future Stage 0). Each seam is load-bearing and at least one is
already observed failing.

## A. Trusting Fly's gateway as an enforcement point

### A1. Enforcement drifts without notice (OBSERVED TODAY)
The plan treats Fly's gateway as the stable enforcement half of the
split ("Fly enforces at request time", v3 §1/§4). Observed: identical
sprite + connector + call, 200 at W0, 403 since — with no dashboard
change, no notice, and an error string that matches none of the plan's
three documented refusal shapes cleanly. Consequences:
- Grant→actual mapping rots silently; "Fly enforces" is a hope, not
  an invariant.
- v3 §4 drift detection watches *console edits*, not Fly-side
  allowlist/behavior changes. The observed failure class is
  undetectable by the specified reconciler — the drift job compares
  Neon against Fly *configuration*, while the breakage is in Fly
  *behavior*.
- §5's negative tests, run once at acceptance, prove nothing about
  next week. Without continuous re-proof (a standing canary Minia-
  pp exercising granted calls on a schedule), every enforcement
  claim has an unknown expiry date. The plan specifies no canary.

### A2. The error taxonomy is free text wearing a uniform
`Invoke()` must normalize Fly's per-connector `messages[]` text into
`{ok, retryable, ambiguous, denied}` (v1 §6.4). That is a
string-matching classifier over someone else's error copy, and it is
the most safety-critical classifier in the system: misclassify
`denied` as `retryable` and you hammer a revoked credential (or mask
revocation for exactly the backoff window an attacker needs);
misclassify `retryable` as `denied` and valid flows die. Fly can
reword, recode, or add cases at any release with no contract. The
plan requires no fixture corpus of real Fly errors, no
misclassification budget, and no fallback when text matches nothing
(is unknown text `ambiguous`? forever? who resolves it?).

### A3. The 401/403 operands are operator-hostile
v3 needed a conventions paragraph because "Sprites gateway" vs
"Studio agent gateway" collide — and today's debugging shows the
operational cost: identical-looking 401s/403s from different layers
mean different things (non-Sprite origin vs endpoint-denied vs
connector-regression), and the plan's "observable refusal" story
assumes each layer's errors stay distinct and documented. Naming
collisions plus lookalike errors is how wrong-runbook incidents
happen. The plan should rename one side, not document the ambiguity.

## B. The seam: grants, discovery, and opaque IDs

### B1. `Discover()` is a lie waiting to happen
`Discover()` = S1 (live Fly state) ∩ Neon grants (desired state).
Two staleness directions, both bad: revoked-but-still-listed invites
calls that will fail (or worse — succeed during the window, see D1);
granted-but-unlisted hides capability with no deployment event, so
Mini behavior changes under operators with nothing in the changelog.
Worse: S1's per-Sprite scoping is *unverified* (v2 Stage-0 item). If
S1 is org-wide, every Miniapp learns every connection's existence
and metadata — connection enumeration across tenants before any
grant check runs. Discovery output being "display-only" (v1 §9) does
not un-leak it.

### B2. The thin seam forces complexity somewhere (conservation of pain)
`{connection_id, allowed_operations[], account_ref?}` cannot express
endpoint subsets (v3 §2 admits it), account scoping (unresolved §3),
rate/quota, expiry semantics under skew, or data residency. v3's
honest options are (a) connection-per-operation-set — i.e.
connection sprawl growing as tenants × op-sets, each a dashboard/API
object to create, scope, rotate, and reconcile — or (b) a
Studio-side check that reintroduces the bypass problem §3 exists to
solve. The plan prices (a) as "a Fly-side scaling property, not
Studio code," which is true in the same sense that a flood is the
river's problem. Nobody is assigned the toil budget: who mints,
audits, and garbage-collects hundreds of near-identical connections,
and what breaks (rate limits? list pagination? human review?) first?

### B3. Opaque IDs are bearer strings, not capabilities
`account_ref`s (Composio IDs, Fly key-hash truncations) flow through
untrusted Minis to allowlist checks that do string equality. The plan
never establishes: uniqueness scope (per-project? global? recycled
after delete?), canonicalization (case, whitespace, encoding —
`U1` vs `u1` vs `U1\n`), or type confusion (a Composio ID presented
where a Fly truncation is expected). A confused-deputy test with
adversarially-shaped IDs (not just wrong-account happy-path) is
missing from §14/S5. Treating provider-minted strings as unforgeable
is the exact error the v2→v3 honesty pass fixed for operations but
left in place for identity.

## C. Composio: the abstraction leaks catastrophically

### C1. All three options are perils in different costumes
- **A (project per tenant):** multiplies Composio projects, admin
  keys, and connected-account estates by tenant count. The entire
  option rests on per-project account scoping that Stage 0 has not
  verified — if Composio keys are project-wide (the v1 top risk!),
  option A *is* the blast radius, relabeled. Admin-vs-agent key
  semantics are likewise assumed.
- **B (broker Sprite):** reintroduces the proxy the plan otherwise
  forbids, then concentrates *all tenants'* Composio traffic through
  it — the highest-value target in the architecture, a latency hop,
  and a SPOF, whose isolation depends on *two* unverified mechanisms
  (egress policy + connection policy) that must *both* hold. "Scoped
  to Composio only" is a sentence, not a bulkhead; pressure to route
  the next hard provider through the broker will be immediate.
- **C (per-account keys):** key sprawl squared (accounts × tenants),
  rotation choreography with no owner, and every key a new grant
  record to reconcile.
- **The default (disabled):** means Example A — Gmail via Composio,
  the plan's headline value proposition — ships dark. The architecture
  review should weigh a design whose flagship flow's status is "gated
  on proofs we have scheduled but not run."

### C2. Test-execution gating has unexamined side effects
Grants require successful *test executions* (v1 §6.3/§8). Test calls
against real providers have side effects (sent emails, created
issues, spent quota), need sandbox-vs-prod routing the plan never
specifies, and prove nothing durable (TOCTOU: tested-now ≠ healthy-
at-invoke — today's connector decayed in 13 hours *after* passing).
The plan needs: which operations are test-safe, who pays for and
cleans up test executions, and re-verification triggers. Without
them, "test-execution grants" is a phrase authorizing unscoped
production writes during provisioning.

## D. Sync, revocation, and the split brain

### D1. Revocation availability = Fly API availability (critical)
v3 §4: "Fly unreachable → no grant changes land (fail closed)."
Grant *changes* include *revocations*. An attacker holding a live
grant during a Fly outage (or a Fly-side incident like today's 403s)
cannot be revoked — the single most time-critical security operation
fails closed in the wrong direction (closed to the defender). There
is no break-glass revocation path that works without Fly, and the
specified break-glass override "emits evidence" without saying what
it *does* — if it permits without Fly, it is a bypass path needing
extreme scrutiny; if it doesn't, revocation has a single point of
failure owned by someone else.

### D2. Reconcile-toward-Neon is the wrong direction for revocations
Out-of-band Fly-side edits are "security findings" with policy
"reconcile-toward-Neon." Consider the legitimate emergency: an
operator kills a connector at Fly during an incident. The drift job
dutifully reports it — then reconciles *Neon's (permissive) state
back onto Fly*, re-adding access the operator just pulled. Revocation
must reconcile toward *most-restrictive*, never toward a single
source. The plan's direction is backwards for exactly the case where
getting it wrong re-arms an attack.

### D3. `pending`/`revoking` states need consumers that don't exist yet
Neon-side `pending` (authorizes nothing) and `revoking` (denied) are
only as good as every admission/invoke path checking them — including
old runtime clients with static-manifest fallbacks (see F1), cached
S1 snapshots, and in-flight executions. The plan names the states but
not the audit proving every consumer honors them. Partial adoption =
silent authorization of denied grants.

## E. Operations: toil moved, not removed

### E1. Descoping Custom API admin creates drift-by-design
v2 deferred the Studio apply flow: operators now configure Custom
APIs in the Fly console, and Studio discovers them. Every new
provider becomes a console ticket (toil, no Studio audit, no
versioning, no rollback) — and worse, *normal workflow* now looks
exactly like what §4's drift job reports as "security findings."
Console state that Studio didn't write is either a finding or it
isn't; the plan makes routine provisioning indistinguishable from
tampering, which guarantees alert fatigue followed by ignored
alerts. The "no Studio release per provider" win survives on paper
while operators pay per provider in toil.

### E2. No quotas, budgets, or bulkheads at the layer that spends money
Connectors are paid, rate-limited provider calls behind shared keys
and shared connections. The layer specifies no per-Mini/per-tenant
quota, no spend budget, no backoff coordination across Minis sharing
a connection. One Mini can burn a shared Composio/project quota or
trip provider rate limits and DoS every tenant on the connection —
noisy neighbor with no bulkhead and no attribution (receipts record
the call, not a budget it never checked against). The W1
orchestrator budgets exist elsewhere in this repo and are never
connected to this design.

### E3. The audit trail is a target and a bill
Every invocation emits receipts carrying account IDs + capability
graph — sensitive metadata (v1 §9 admits it) at high volume, with
retention "unresolved" (v1 §15/§17). Open costs: Neon storage growth
with no cap or lifecycle; read-access rules for cross-tenant
aggregates (who can query "all Gmail users"?); and the trail itself
as reconnaissance (account IDs + capability map = attack plan). An
audit design without retention, access, and cost answers is a
liability wearing an evidence costume.

### E4. "Purely additive" migration means two authz systems forever
v1 §16: legacy Minis "run exactly as today" through "current paths."
That is a second, ungated authorization regime running alongside the
new one indefinitely — the new boundary has a permanent hole labeled
"legacy," two audit trails with different fidelity, and per-Mini
migration toil (each with test calls, see C2) with no sunset date
and no sunset criterion. The acceptance gate should require either a
sunset or an explicit forever-two-systems risk acceptance. It has
neither.

## F. Client honesty and the self-reported audit

### F1. Old runtimes don't honor new revocations
The client ships with "static-manifest fallback" and "graceful"
degradation on older runtimes (v1 §10). A baked manifest is
*frozen authorization data*: revocations, expiries, and `pending`/
`revoking` states (D3) never reach a Mini that doesn't poll, and
there is no forced-update story, no maximum-staleness bound, and no
downgrade attack analysis (what stops a Mini from *claiming* an old
runtime to keep the permissive fallback?). "Additive changes only"
is a wire-compat rule, not a security property.

### F2. The audit is self-reported by the untrusted party
v1 §7 step 6: the Miniapp runtime emits its own invocation evidence.
The Mini is explicitly "untrusted for authz" (v1 §7) — yet its
receipts are the audit trail. A compromised or malicious Mini lies
in its receipts (omits the exfil call, reports `denied` for the call
it made) and nothing in the design cross-checks: there is no
gateway-side log reconciliation, no provider-side corroboration
specified. Audit that assumes honest clients proves compliance
theater, not what happened.

### F3. No proxy means no independent observation
v2/v3 forbid the general-purpose Studio proxy. Price: no
request/response capture for forensics, no DLP on connector
exfiltration, no Studio-side rate limiting, no kill-switch besides
Fly revocation (see D1's availability trap). The design trades away
the only chokepoint that sees plaintext in both directions, then
fills the gap with client-emitted receipts (F2). When a Mini
exfiltrates customer data through a connector, the evidence file is
written by the suspect.

## G. Identity issuance: labels nobody owns

### G1. Label-namespace minting without an issuer
Tenant onboarding "mints one label namespace per tenant" (v3 §2:
`t-<id>-*` prefixes). *Where is that enforced?* If Miniapp
operators (tenants) set their own Sprite labels at provisioning, the
policy input is self-attested and prefix-squatting across tenants
(`t-victim-*`) is a one-line attack. If Fly binds labels to tenants,
cite it — v3 doesn't. The enforcement chain is: Studio assigns
labels (§1) → Fly enforces by label. The first link (who can assign
which labels, verified how, audited where) is unspecified, and a
policy enforced on self-asserted attributes is decoration.

## H. Structural and process perils

### H1. Stage 0 holds every load-bearing unknown
S1 scoping semantics, Composio key scoping, egress-policy
enforcement, AccessPolicy consumption, endpoint-rule API behavior —
each is a Stage-0 "verification item" on which a designed component
depends. If Stage 0 answers "no" across the board, no option in §3
survives, the enforcement rows in §1 have no enforcement, and the
remaining architecture is "disabled by default." The plan never names
the all-no outcome as the base case or prices it. A design review
should demand: the architecture that survives *adverse* Stage-0
answers, presented first, not as a fallback footnote.

### H2. Three versions, three enforcement stories
v1: Studio checks + gateway routes. v2: backend adapter as the only
Composio path, gateway refuses the rest. v3: Fly-native Sprite
policy as primary enforcement, Studio writes-but-never-rechecks.
Each version relocates the trust anchor. That velocity is honest
iteration, but it means no single enforcement story has survived
contact with implementation — and v3's story ("Studio does not
re-check direct calls at runtime," §1) is the most trusting yet,
adopted the same week live evidence showed Fly enforcement
regressing silently (see A1). Confidence should be decreasing with
each relocation, not increasing.

### H3. Test-call authority has no sandbox story (see also C2)
Stages 1–3 lean on "successful test calls" for grant minting,
connector setup, and re-enabling after updates. There is no
definition of a safe test call per provider class, no sandbox vs
production routing, no idempotency requirement, no cleanup
obligation, and no cost accounting. Today's 403s add the sharpest
form: a test call that passes during provisioning proves nothing
about the call an hour later. Authority minted from a point-in-time
probe, with no revalidation schedule, decays exactly the way we just
watched it decay.

## What would have to be true (demands, not suggestions)

1. A standing enforcement canary: a scheduled Mini exercising
   granted calls per connector, alerting on behavior change (A1).
   Acceptance-gate proofs expire without it.
2. Revocation that works during a Fly outage, or a written,
   risk-accepted statement that it doesn't — plus reconcile-toward-
   most-restrictive for removals (D1, D2).
3. Label issuance authority named and enforced, or labels demoted
   from the trust chain (G1).
4. Gateway-side or provider-side corroboration for receipts, or the
   audit trail relabeled as self-reported telemetry (F2, F3).
5. Quotas/budgets connected to invocation (or a written acceptance
   of unbounded shared spend + noisy-neighbor DoS) (E2).
6. The all-no Stage-0 architecture presented as the base case (H1).
7. Sunset criteria for the legacy authz path, or forever-two-systems
   risk acceptance (E4).
8. Forced-update/max-staleness for runtime authz data (F1).
9. A test-call safety contract per provider class (C2, H3).
10. Rename one gateway (A3). This one is cheap; its absence signals
    how the expensive ones will go.

Reviewed files: `plans/kernel-userland-architecture-plan-v1.md` (475
lines), `-v2.md` (149 lines), `-v3.md` (185 lines), all read in full;
live evidence `plans/w2/evidence/box-20261202T050740Z.json` and W0
`plans/w0/evidence/box-20261201T155127Z.json` for A1. No code read
beyond cited paths, no commands run beyond file reads, no state
changed. The plan authors' honesty improvements across v1→v3 (the
operation-subset correction, the bypassable-backend admission, the
in-Sprite proof burden) are real and acknowledged — this review
argues the remaining gaps are structural, not polish.
