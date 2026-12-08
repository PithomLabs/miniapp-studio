# Architect Brief: MiniappSpec v2 — API-Server-Only, UNIX-Composable, Business-Rules-Focused

## 1. Mission and authority

You are the architect. Design (do not yet implement)
MiniappSpec v2, a ground-up overhaul of the MiniappSpec
contract (`spec/`, documented in `plans/miniappspec.md`)
driven by three owner directives:

1. **A miniapp is an API server only. No UI.** Remove UI
   from the spec's scope and define what a miniapp serves
   instead.
2. **UNIX way, not monolithic apps.** Miniapps must be
   small, single-purpose, and composable like a pipeline:
   the typed output of one feeds the typed input of the
   next, with explicit contracts at every joint.
3. **Business rules first.** The spec exists to declare
   business rules, webhooks, and every aspect of business
   rules in Miniapp Studio terms — triggers, conditions,
   decisions, schedules, retries, approvals, effects.

This is a **design phase**. Produce the design artifacts
in §7. Do not modify implementation code, do not write
migrations, do not commit. Implementation starts only
after explicit owner approval of your design.

## 2. Required reading (in this order)

1. `plans/miniappspec.md` — current contract, end to end.
2. `spec/types.go`, `spec/validate.go` — the exact v1
   surface you are replacing or carrying forward.
3. `plans/rpa-platform-implementation-plan.md` §§3–5, 8–10
   — the frozen vocabulary (Automation, Trigger, Step,
   Gate, Effect, Evidence) and thin-slice sequencing.
4. `r0/doc.go`, `r0/core.go`, `r0/policy.go` — the
   **frozen** S1/R0 contracts. Your design must state
   explicitly what it reuses, extends, or obsoletes.
5. `plans/roadmap7_consolidated.md` — process-agnostic
   doctrine: the platform understands *how* to execute
   a process, never *what* it means.
6. Framework `contract.MiniappManifest`
   (`runner/register.go`, `tools/register.go`) — a
   second, different "manifest" concept already exists.
   Reconcile or rename; three competing spec languages
   is a failure mode.

## 3. Established facts (do not re-derive; build on them)

- v1 sections: app, data, ui, workflows, capabilities,
  business, policies, fixtures, presentation, metadata.
- UI consumers today: `render/`, `wizard/`, `genbuild/`,
  `geninput/`, `approve/review.go`. Your blast-radius
  analysis must cover all five.
- Triggers today: `manual` only. **No webhook support
  exists anywhere** in spec/runner/wizard/approve/
  deploy — v2 introduces it; nothing constrains you
  except the invariants in §5.
- Effects today: read-only, enforced at validation AND
  execution. Capability methods: GET-only.
- Approval fingerprinting, bundle digests, run records,
  and receipts pin spec bytes end to end; content hash
  is recomputed, never trusted.

## 4. Design questions you must answer explicitly

1. **API surface model.** What exactly does a v2 miniapp
   serve? (Endpoints derived from queries? From business
   capabilities? From workflows?) Define the mapping
   from spec sections to served routes, with authn/authz
   hooks per route.
2. **Composition contract.** What is the pipe? Define the
   typed-output → typed-input mechanism between miniapps
   (JSON over HTTP? content-addressed artifacts?),
   versioning across the joint, failure propagation, and
   how composition preserves tenant isolation.
3. **Business rules as first-class citizens.** Define the
   v2 rules model: authoring shape (declarative tables?
   expressions? constrained language — and its grammar),
   evaluation semantics (order, short-circuit,
   conflict resolution), testability (fixtures per
   rule), and versioning. Map the v1 `workflows` and
   `business` sections onto it or justify their removal.
4. **Webhooks end to end.** Trigger model, endpoint
   registration, signature verification, delivery
   identity and idempotency, retry/backoff bounds,
   replay windows, failure quarantine. Reuse the
   webhook requirements already frozen in the
   implementation plan — do not reinvent them.
5. **Capability operations v2.** Keep, reshape, or
   replace `capabilities.operations` for an API-server
   world. Decide: do miniapps call each other through
   the same operation model as external connectors?
6. **What dies, what migrates.** For each v1 section
   (especially `ui`, `presentation`, pages/components):
   delete, migrate mechanically, or carry forward —
   with a per-consumer migration note for the five UI
   consumers. v1 specs must either translate
   mechanically (provide the translation) or be
   declared unsupported with justification.
7. **Naming and layering.** Resolve `spec.MiniappSpec`
   vs framework `contract.MiniappManifest` vs tool
   manifests: one concept with one name and one owner,
   documented where each lives and which references
   which.
8. **R0 impact statement.** S1/R0 is frozen. State
   precisely which frozen contracts v2 reuses
   untouched, which it extends (and how, without
   breaking the freeze), and which it supersedes
   (requiring explicit owner un-freeze — flag, do
   not assume).

## 5. Invariants that must survive (non-negotiable)

- Closed vocabularies, strict decode, explicit bounds
  everywhere; unknown values rejected, never ignored.
- Tenant anchor compared per operation, never trusted
  from the spec alone.
- Content hash recomputed by every consumer; approval
  binds exact bytes; single-use atomic consumption.
- No secrets in specs (tripwire), redacted prompts,
  secret-free receipts, 0600/0700 workspace files.
- Size caps enforced while reading; bounded loops,
  timeouts, and responses.
- Display-string hygiene (no terminal-control/bidi in
  human-rendered fields).
- Deterministic canonical form; idempotent, crash-safe
  operations; evidence-first (claims require proof).

Anything in §4 that weakens one of these must be
flagged as an explicit trade-off with owner sign-off,
not silently adopted.

## 6. Deliverables (write to `plans/`)

1. `miniappspec_v2_design.md` — full v2 contract:
   sections, types, vocabularies, bounds, validation
   rules, composition semantics, webhook model,
   migration map v1→v2, and answers to all §4 questions.
2. `miniappspec_v2_plan.md` — sequenced implementation
   plan: work packages with dependencies, test strategy
   per package (contract tests first), evidence
   requirements, and rollback story.
3. A decision log of every judgment call with
   alternatives considered and rejected.

## 7. Process rules

- Read the §2 sources before drafting; cite file paths
  for every reuse or blast-radius claim.
- Ask the owner before proceeding past any §4 question
  whose answer materially changes scope — one question
  at a time, with your recommendation stated.
- No implementation, no migrations, no commits.
- End with an explicit verdict: READY FOR APPROVAL or
  BLOCKED (with blockers), plus the precise approval
  you need to proceed to implementation.
