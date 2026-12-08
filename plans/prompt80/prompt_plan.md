# Prompt 80 — Studio Developer Workspace: Implementation Plan

**Status:** Proposed plan — no code changed yet. Awaiting next instruction.
**Scope:** Roadmap A first slice (B0–B5 Developer Workspace) per `prompt.md`,
scoped by `miniapp-studio-minimal-ui-implementation-plan.md`,
presentation contract from `specs.md`.
**Sources read:** `plans/prompt80/prompt.md`, `plans/prompt80/specs.md`,
`plans/prompt80/Studio.html`, `plans/prompt80/Studio2.html`,
`plans/prompt80/miniapp-studio-minimal-ui-implementation-plan.md`,
root `AGENTS.md`, `AGENTS_ZERO_CLI.md`.

## Goal

Ship the smallest truthful Studio project workspace: one responsive page per
project showing the B0–B5 milestone strip, three activity buckets (Needs you /
Running quietly / Done today), inline-expandable evidence, and an instruction
composer — all rendered from authenticated server state with server-confirmed
mutations. The `prompt.md` prototype is the visual and interaction reference;
it is not the implementation.

## Success Criteria

1. One workspace page per authorized project renders B0–B5 honestly
   (not-started / in-progress / blocked / complete / unknown).
2. All three buckets populate from authoritative Studio data with correct
   empty / loading / error / stale states.
3. Deferred, failed, canceled, and superseded work is never labeled completed.
4. Every enabled action and instruction submission returns a server-confirmed,
   durable receipt or reference; nothing is faked client-side.
5. Project switching is authenticated, fully refreshes every section, and
   cannot leak cross-project data.
6. No Roadmap B screens, fake chat, fake ledger, or global pause control ships.
7. Repo gates pass; the diff stays limited to the UI plus minimal adapters.

## Approach

Execute the minimal-UI plan's Phase 0 → 4 spine with its Gates 0–4. Use
`specs.md` only for its presentation tightening (one domain-neutral item view
model, three bucket states as queries, evidence as label/value pairs) and
`prompt.md`/`Studio2.html` only for look, feel, and interaction anatomy. Do
not implement `specs.md`'s persistence proposal (universal `items` table,
projection engine, MiniAppSpec projection contract, `admit/` completeness
check) in this slice.

### Key Decisions

| # | Decision | Rationale | Rejected alternative |
|---|---|---|---|
| D1 | No new `items` table; `StudioItemView` is a server-side read adapter over existing records | ADR-0017 A–E filter: no premature generic abstraction; minimal-UI §5.1; keeps the diff narrow and reversible | `specs.md` BC-1/BC-2 universal table + projection engine now (new subsystem + spec-contract change; needs owner approval and proven need) |
| D2 | Server-rendered Go `html/template`, no new UI framework or client router | Go exclusivity (AGENTS.md §1); precedent `miniapps/mom_n_pop/estimator/server/`; control plane already serves a static approval page (`server/routes.go`) | JSON API + JS app shell (adds a second implementation language and client-side authority the prototype abused) |
| D3 | Include the B0–B5 milestone strip (minimal-UI §3.2) | Roadmap A requirement; prototype alone under-specifies developer progress | Prototype-only page with no milestone strip |
| D4 | No chat transcript, ledger modal, suggest chips, pause/resume, or dev toggle | All are simulated or unsafe in the prototype (minimal-UI §10); technical refs move into inline expanded details | Porting `prompt.md` JS behaviors 1:1 |
| D5 | Distinct lifecycle timestamps; calendar-day "today" in configured TZ | Prototype overwrites `at` on decide, defers into `complete`, and uses a rolling 24h window — all explicitly banned | Keeping prototype semantics |
| D6 | Browser auth/session model resolved in Phase 0, honoring open decision F1 | Approval ceremony is localhost-only today (`server/routes.go`); F1 forbids inventing operator sessions as a bypass | Assuming cookie sessions exist or minting them in this slice |
| D7 | Composer wired only to the real intake path (existing Box/control-plane contract) or shipped disabled | No fake submission (minimal-UI §3.5, §7 Gate 3) | Regex intent router from the prototype |
| D8 | All new code lives in module `github.com/PithomLabs/miniapp-studio-ui` at `/home/chaschel/Documents/go/miniapp-studio-ui` (owner instruction, 2026-12-07) | Explicit placement directive; keeps Studio repo to plan/tracker/evidence only | New route inside `miniapp-studio/server/` (superseded) |

## Steps

### Phase 0 — Contract reconnaissance (no code changes)

- P0.1 Survey branch state, `server/` routes/auth, `store/` records and
  `store/migrations/` up to the current head, existing approval/receipt APIs,
  and the Box prompt-intake path.
- P0.2 Locate the canonical B0–B5 definitions and status source; map each
  milestone to its read model or gate record.
- P0.3 Resolve the browser auth question (D6): what authenticates a human
  GET/POST today, and what F1 permits for this route.
- P0.4 Resolve the six minimal-UI §12 verification items (host route, B0–B5
  source, existing action endpoints, intake path, timezone source, flag gate).
- P0.5 Record gaps as backend dependencies. Deliverable: contract map
  (route, data sources, authz, actions, intake, verification commands).

**Gate 0:** Contract map exists; no new framework or persistence introduced
without evidence. (Minimal-UI Gate 0.)

### Phase 1 — Freeze the UI contract (docs only)

- P1.1 One-page contract: header, milestone strip, three buckets, item
  expansion, composer; exact bucket/state semantics
  (`needs_you` / `running` / `done_today` as queries over lifecycle state).
- P1.2 `StudioItemView` mapping from existing backend state: id, project_id,
  kind, bucket, exact status, title, summary, occurred/updated/completed-at
  (never overwrite occurred_at), server-authorized actions, typed evidence,
  stable source reference.
- P1.3 Empty / loading / stale / error / unavailable states for every
  section; enabled-vs-deferred action list; Roadmap B exclusion confirmed.

**Gate 1:** Every visible element has a real source of truth or is marked
unavailable. No label-parsed actions, no mock data, no client authority.

### Phase 2 — Read-only workspace

- P2.1 New control-plane route + `html/template` views reusing the prototype's
  anatomy: sticky header with authorized project selector and honest status
  label; B0–B5 strip; three buckets sharing one card/disclosure pattern.
- P2.2 Design fidelity targets from `Studio2.html`: ≤780px narrow column,
  warm-neutral tokens, serif display + sans body, forest-green accent,
  compact borders; ≤640px responsive rules; `prefers-reduced-motion` support.
- P2.3 Initial server render, then refresh after mutation or explicit user
  refresh only; reuse an existing event/poll mechanism if one already exists,
  otherwise none.
- P2.4 Project switching re-queries all sections server-side; unauthorized
  project IDs rejected server-side.

**Gate 2:** Read-only page is useful and truthful on a project with mixed
milestone/item states; switching is correctly scoped.

### Phase 3 — Minimum real interactions

- P3.1 Wire only actions with complete backend authorization + durable
  receipt semantics today. Typed operations bound to item revision/digest;
  stale/conflict refreshes the item; idempotent submit with in-flight
  disable; pending state until the server confirms; receipt rendered inline.
- P3.2 Wire the composer to the real intake path; return the server-confirmed
  request reference and let normal orchestration produce follow-up items.
- P3.3 Explicitly not wired: pause/resume, bulk defer, chat intents,
  "build started" simulation, dev toggle.

**Gate 3:** Browser-to-server-to-durable-state proof per enabled action and
for intake; duplicates safe; auth failures handled; zero fabricated receipts.

### Phase 4 — Hardening and release

- P4.1 Focused tests: view-model mapping, bucket correctness, B0–B5
  completeness, project scoping, transitions, timezone boundaries.
- P4.2 Browser-level tests: switching, disclosures, success/reject/stale
  actions, composer submit, server errors; a11y pass (keyboard, focus,
  names, contrast, targets, reduced motion) and mobile layout.
- P4.3 Repo gates (see Validation Plan); established flag/release mechanism
  if one exists, else current review practice. No new setup burden.

**Gate 4:** All prescribed checks pass; no cross-tenant leak via the new
route; unavailable functions not represented as working.

## Validation Plan

- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`;
  `task dev:check`; `task policy:check` only if a dependency changes
  (none expected — stdlib `html/template` only).
- Unit/integration (affected-only, `-race` on touched packages):
  view-model mapping, bucket/state semantics, B0–B5 completeness,
  scoping, idempotent actions, timezone day-boundary; narrow via
  `task dev:test:focused` where it fits.
- Browser-level: switching, disclosures, action success/reject/stale,
  composer submit, error states; manual a11y + mobile pass.
- Highest-risk validation: Gate 3 end-to-end proof per enabled action
  (durable receipt, conflict handling, idempotent retry) and the Phase 0
  auth finding (D6) — if no lawful browser auth exists, the route stays
  localhost-gated or blocked, never session-invented.
- Evidence: versioned `<stem>-vN.log` transcripts under the work unit's
  evidence dir; one tracker at `plans/prompt80/todo.md` updated at every
  phase boundary. No commits without an explicit in-session request.

## Risks / Open Questions

1. **Browser auth (D6/P0.3)** — the control plane has no browser session
   story today and F1 stays open. The plan is conditional until Phase 0
   resolves what may authenticate this route. (Blocks P2.1 routing shape.)
2. **B0–B5 source of truth (P0.2)** — canonical definitions not yet
   located; if no authoritative gate data exists, the strip ships as
   explicit unknown states, not inferred greens.
3. **Intake contract (P0.4)** — composer ships disabled if the real
   Box/control-plane path is unavailable. Not a blocker for Gate 2.
4. **`specs.md` follow-on (BC-1/BC-2/BC-6/BC-7)** — universal `items`
   table, projection engine, dogfood console, `admit/` check. Revisit
   only after this slice proves the read adapter insufficient; each
   needs its own owner-approved plan (spec-contract + schema impact).
5. None of the above requires owner input to start Phase 0.

## Out of Scope

Roadmap B (R0–R8); chat product / intent router; ledger modal; bulk
actions; pause/resume; policy editing; new tables, buses, transports, or
frameworks; business-metric headlines; Class D (WU-RTD); any F1/G-01
bypass; any production database operation.
