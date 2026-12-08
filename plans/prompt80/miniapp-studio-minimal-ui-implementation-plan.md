# Miniapp Studio — Minimal UI Implementation Plan

**Status:** Proposed implementation plan  
**Scope:** Roadmap A — Developer Workspace (B0–B5)  
**Reference material:** `Studio.html` and `prompt(1).md`  
**Implementation posture:** Plan first; inspect the current repository and contracts before changing code.

## 1. Goal

Build the smallest useful Miniapp Studio interface: one responsive project workspace that lets a developer understand the project's progress, see what needs human attention, see what is running, inspect completed work and submit a new instruction through the existing Studio workflow.

The first release should make the current system legible without inventing functionality, duplicating orchestration, or creating a new frontend architecture. The UI is a thin presentation and interaction layer over existing Studio APIs, state and authorization rules.

The uploaded prototypes provide the visual and interaction reference:

- `Studio.html` demonstrates a narrow, single-column page with a project-independent shell, three activity groups, expandable evidence and a bottom composer.
- `prompt(1).md` extends that design with a project switcher, a unified item view model, action buttons, a chat-like composer, suggestions, an activity ledger and a developer-details toggle.

Use these as design references, not as production implementations. Their records and browser-side behavior are fixtures and simulations.

## 2. Product boundaries and locked decisions

### 2.1 Build Roadmap A first

This plan implements the **Developer Workspace** for B0–B5. All six milestones must be represented in the UI, even when a milestone is incomplete or its capability is not yet available. The displayed state must be honest: not started, in progress, blocked, complete or unavailable/unknown as appropriate. Use the canonical milestone names and definitions from the repository; do not invent labels or infer completion from a nearby activity item.

### 2.2 Preserve Roadmap B as a distinct experience

The Automation Operations Studio (R0–R8) remains a separate UI experience and is not part of this implementation. Do not quietly turn this first page into an operations/admin console or add R0–R8 screens to meet the B0–B5 goal.

The reusable concepts from the prototypes—project context, item cards, evidence, actions and activity buckets—may become shared UI primitives later. Reusing a primitive does not mean merging the two experiences into one navigation model or one operator workflow.

### 2.3 Keep the current platform architecture

- Reuse the current web stack, routes, authentication, project context, API clients and styling conventions discovered in the repository.
- Do not introduce a new UI framework, component library, state-management package, client-side router or real-time transport merely to build this page.
- Keep Go, Neon/Postgres, Fly.io and the existing orchestration/runtime boundaries as they are. The UI must not become a second workflow engine.
- Respect the existing Taskfile-first development and verification workflow. Do not create a new setup burden for the user.
- GitHub remains the source of truth for implementation changes and review.

## 3. Minimal information architecture

Ship one primary page per selected project. Avoid a dashboard full of panels and avoid separate detail pages in the first slice.

### 3.1 Header

- Studio wordmark.
- Current project selector, populated only from projects the signed-in user may access.
- One compact project/system status label. It must reflect actual server state; do not show “Running” merely because the page loaded.
- No settings menu unless it contains a real, supported action needed in this slice.

### 3.2 B0–B5 milestone strip

Place a compact six-step milestone strip near the top of the page. All B0–B5 entries remain visible at all times. Each entry shows its canonical label and truthful state. Selecting a milestone may reveal a small inline summary of its current evidence, blocker or next step; do not create six new pages.

A milestone is complete only when the authoritative milestone/gate data says it is complete. A green activity item, successful local test or agent claim is not sufficient on its own.

### 3.3 Three activity buckets

Retain the strongest organizing idea from the prototypes:

1. **Needs you** — a pending decision or review that genuinely requires a human response. Show the request, concise reason/context, relevant evidence and only the actions the backend authorizes for this user.
2. **Running quietly** — active work with a meaningful current state and a last-updated/heartbeat signal. Show blocked, failed, stale or unknown work explicitly; never paint it green just because it is active.
3. **Done today** — completed work with its completion time and receipt/evidence reference. “Today” must use the user's/project's configured timezone and calendar-day boundary, not a rolling 24-hour cutoff. Deferred, canceled, failed and superseded items are not successful completions; represent their real state rather than placing them in Done.

Use the same compact item-card anatomy for Studio build work and runtime/deployment events where those items belong in Roadmap A. The view model should be domain-neutral, but Roadmap A must not show unrelated customer-operations records simply because they can fit the same card shape.

### 3.4 Item details

Expand details inline. Show only useful evidence by default; put technical references such as work-unit IDs, hashes, commit/PR references, deployment IDs and audit/receipt IDs in the expanded area. This removes the need for a separate “Developer view” toggle in the first release.

### 3.5 Instruction composer

Keep one simple bottom composer, using the prototype's “Ask or tell Studio…” placement as a reference. Its purpose is to submit a durable project instruction/request through the existing Studio prompt-intake workflow (including the existing Box-driven control-plane path where that is the current contract).

Do not implement a regex-based chat simulator or a second agent loop in the browser. After submission, show the server-confirmed receipt/status for the accepted instruction and let the normal Studio workflow produce subsequent items. If the real intake endpoint/contract is not available, do not fake a successful submission; leave the composer out of the enabled MVP or clearly mark it unavailable until the backend contract exists.

## 4. What to keep, simplify and defer

| Prototype element | First-release decision | Reason |
|---|---|---|
| Narrow single-column shell and warm neutral palette | Keep | Clear, quiet and responsive; already demonstrated in both references |
| Project switcher | Keep, but bind to authorized server data | Needed for multi-project context; remove hard-coded sample projects |
| Needs you / Running quietly / Done today | Keep | Smallest useful operational model for a project workspace |
| Expandable evidence | Keep | Supports auditability without adding screens |
| Prompt composer | Keep only when wired to the real instruction intake | Avoid false conversational/agent capability |
| Suggested prompt chips | Defer | They are convenient but not essential to the first useful slice; add only when based on real supported actions |
| Chat transcript / typing animation | Defer | The current implementation is simulated and adds state without proving a real conversation contract |
| Full ledger modal and keyboard shortcut | Defer | Start with recent items; add paginated history when a real history API and user need are established |
| Developer-view toggle | Remove | Put technical references in expanded details instead |
| Headline money/KPI metric | Remove from the generic workspace | The sample metrics are domain-specific and should not be fabricated for developer projects |
| Pause all / resume | Defer | Requires precise backend semantics, authorization and safe treatment of in-flight work; the mock behavior is not safe to copy |
| Toast-only action feedback | Replace with inline server-confirmed state | A disappearing toast is not an adequate record of a consequential action |

## 5. Data and API approach

### 5.1 Treat the item shape as a UI view model, not a new database mandate

The extended prototype's single `Item` shape is a useful presentation idea: pending build/spec work and runtime work can share a card anatomy. Do not assume this requires creating a new universal `items` table or replacing existing domain models.

First map the existing APIs and persistence records. Adapt them into a small read model for the page. A starting view-model shape is:

```text
StudioItemView
  id
  project_id
  kind                 # typed, domain-neutral reference/category
  bucket               # needs_you | running | done_today
  status               # exact lifecycle state; not inferred from label text
  title
  summary
  occurred_at
  updated_at
  completed_at         # nullable; never overwrite occurred_at
  actions[]            # server-authorized action descriptors
  evidence[]           # typed evidence/reference records
  reference            # stable source type + source ID
```

This is a UI adapter proposal, not a request to migrate the database. Reuse existing persisted records and IDs wherever possible. Do not create a new persistence table solely to make the page render.

### 5.2 Server is authoritative

- Project lists, milestone states, item buckets, status, evidence and allowed actions come from authenticated server responses.
- Project scoping and tenant authorization are enforced server-side on every read and mutation. A project selector is not an authorization boundary.
- Actions are explicit typed operations, not inferred by matching button text (for example, the mock's “Not yet”/“defer” regex).
- Each consequential action is bound to the current item revision or digest where the existing contract supports it. Reject stale/conflicting decisions and refresh the current item.
- The server performs authorization, policy checks, concurrency/fencing checks, durable state transition and receipt creation. The browser must not manufacture a receipt or declare success before the server confirms it.
- Use an idempotency key or the existing idempotent command mechanism for action and instruction submission. Disable duplicate submits while a request is in flight.
- Keep evidence references resolvable to their underlying artifact/log/receipt, subject to the user's permissions.

### 5.3 Preserve lifecycle semantics

The mock currently changes an item's timestamp when a decision is made and moves deferred items into the completed bucket. The production read model must retain distinct event timestamps and lifecycle states. At minimum, distinguish:

- when the item was created/observed;
- when it was last updated;
- when it was completed, deferred, canceled or failed;
- what decision/action was taken, by whom and against which revision.

Only truly completed work belongs in Done today. Deferred work must remain visibly deferred or snoozed, not be represented as completed.

### 5.4 Refresh strategy

Start with initial server rendering or one authenticated page-data request, then refresh after a successful mutation and when the user explicitly refreshes/navigates. Reuse an existing event stream/polling mechanism if one is already part of the platform. Do not add WebSockets, SSE or a new background polling service solely for the first UI slice.

## 6. Safety, trust and UX rules

1. **No fake success.** A click is not a completed action. Show pending/in-progress/error states until the server returns the durable result.
2. **Human authorization stays explicit.** The UI only presents actions the backend says the current user can take. An agent recommendation or generated plan is not itself authorization.
3. **Review before irreversible actions.** Where an action changes a deployed artifact, external system or durable policy, display the target/version/diff and impact before confirmation. Preserve the existing approval/digest contract; do not weaken it for convenience.
4. **No broad pause control in this slice.** A real pause function must define what happens to queued, running and in-flight work, and must be separately authorized and confirmed.
5. **Honest health states.** Stale heartbeat, missing telemetry, worker failure and unknown status must not appear as healthy green activity.
6. **No cross-project leakage.** Switching projects must refresh every page section and must never briefly display data from the previous project under the new project label.
7. **Accessible by default.** Use semantic buttons/forms, keyboard-operable menus and disclosure controls, visible focus, screen-reader labels, sufficient contrast, reduced-motion support and mobile-friendly action targets.
8. **No invented metrics or dates.** All counts, dates and statuses must come from authoritative data and use a consistent timezone policy.

## 7. Implementation phases and verification gates

### Phase 0 — Repository and contract reconnaissance

**Work**

- Inspect the current branch, repository instructions, existing frontend entry point/routes, templates/components, auth/session model, project APIs and styling conventions.
- Locate the canonical B0–B5 definitions/status source and map each milestone to the existing read model or gate/evidence record.
- Map existing Studio item/event/approval/receipt APIs and the current Box prompt-intake path. Identify which actions are already supported end-to-end.
- Identify existing UI/test commands from the Taskfiles and existing browser-test setup, if any.
- Record the exact gaps; do not assume the mock's field names or endpoint names exist.

**Gate 0**

A short contract map exists: route, data source for B0–B5, project authorization, item sources, real actions, instruction intake and verification commands. No new framework or backend persistence requirement is introduced without evidence.

### Phase 1 — Freeze the minimal interaction and view model

**Work**

- Write a one-page UI contract for the header, milestone strip, three buckets, item expansion and instruction composer.
- Define the presentation mapping from existing backend state to `StudioItemView` and define exact bucket/state semantics.
- Define empty, loading, stale, error and unavailable states.
- Document actions that can be enabled now versus actions that remain unavailable/deferred.
- Confirm that Roadmap B stays a separate experience and is not added to this route.

**Gate 1**

Each visible element has a real source of truth or is explicitly marked unavailable. No UI action depends on button-label parsing, mock data or client-side authority.

### Phase 2 — Build the read-only project workspace

**Work**

- Reuse the repository's current rendering technology and existing design tokens where available.
- Implement the responsive header and authorized project selector.
- Render all B0–B5 milestones with truthful status labels and evidence links/inline details.
- Render Needs you, Running quietly and Done today from server data using one reusable item-card/disclosure pattern.
- Add empty/loading/error/stale states before connecting mutations.
- Keep the visual style close to the references: narrow reading width, restrained warm neutral surfaces, simple typography, compact borders and a forest-green accent. Match the existing application theme where it conflicts; do not add a separate design system.

**Gate 2**

The page is useful and truthful in read-only mode. It renders across at least one representative project with incomplete and complete milestones, pending attention, active work and completed receipts. Project switching is correctly scoped.

### Phase 3 — Wire the minimum real interactions

**Work**

- Wire only the decision actions that already have complete backend authorization and durable receipt semantics.
- Show action context and evidence inline; require a confirmation step when the existing policy/action contract requires it.
- On submit, show a pending state; on success, refresh from the server and display the real receipt; on conflict/error, preserve the item and explain the current state.
- Wire the composer to the existing instruction-intake path. Return a server-confirmed request/receipt reference; let normal orchestration create subsequent work items.
- Do not wire Pause all, simulated resume, regex chat intents or fake “build started” responses.

**Gate 3**

A complete browser-to-server-to-durable-state path is proven for each enabled action and for instruction submission. Duplicate requests are safe, authorization failures are handled, and the UI never shows a fabricated receipt or status transition.

### Phase 4 — Hardening and release

**Work**

- Add focused tests for view-model mapping, all three buckets, B0–B5 completeness, project scoping, action state transitions and timezone boundaries.
- Add browser-level tests for project switching, disclosure controls, successful action, rejected/stale action, composer submission and server errors.
- Verify mobile layout, keyboard navigation, focus handling, accessible names, contrast and reduced-motion behavior.
- Run the repository's existing Taskfile gates and tests. Keep the diff limited to the UI and the smallest necessary adapters/contracts.
- Ship behind the repository's established feature-flag/release mechanism if one exists; otherwise follow the current deployment/review practice rather than inventing a new one.

**Gate 4**

All prescribed repository checks pass; no cross-tenant/project leak is possible through the new route; enabled actions have real end-to-end proof; unavailable functions are not represented as working.

## 8. Minimum test matrix

| Area | Required cases |
|---|---|
| B0–B5 | All six always render; incomplete states remain visible; complete only from authoritative gate data; unknown status is explicit |
| Buckets | Empty and populated states; item appears in exactly the right bucket; deferred/failed/canceled are not mislabeled as completed |
| Project switch | Authorized project list only; all sections refresh together; no stale content flash; unauthorized project ID is rejected server-side |
| Actions | Allowed action succeeds and returns persisted receipt; forbidden action is rejected; stale revision/digest conflicts; duplicate submit is idempotent |
| Composer | Blank request ignored; accepted request gets durable reference; backend unavailable is explicit; no client-side fake response |
| Evidence | Source references render safely; missing/expired evidence is handled; sensitive fields remain permission-scoped |
| Time | Calendar-day “today” uses configured timezone; original/updated/completed timestamps remain distinct |
| Resilience | Loading, empty, network error, stale data and partial backend failure are all understandable |
| Accessibility | Keyboard-only operation; visible focus; semantic controls; usable mobile targets; reduced motion |

## 9. Explicitly out of scope for the first release

- Roadmap B R0–R8 screens, ops/admin dashboards or customer-facing operations views.
- A full chat product, natural-language intent router or client-side agent orchestration.
- Full ledger/history modal and advanced filters; add only when a real paginated history contract is available.
- Bulk approve/defer, global pause/resume, policy editing and destructive controls without a complete backend safety contract.
- New database tables, a new event bus, a real-time transport or a UI framework solely for this page.
- Business-specific invoice/vendor/finance metrics as default Studio content. Those are illustrative fixtures, not generic developer-workspace semantics.

## 10. Known prototype issues not to carry into production

- `prompt(1).md` uses `SEED_ITEMS` and `SEED_PROJECTS`; all lists and headline values are fixtures.
- Approval/defer behavior mutates browser state. The approval path creates random receipt IDs in JavaScript instead of receiving persisted receipts from the server.
- Chat uses a small regex intent list and a timer; unknown input returns a canned capability list. This is not a real assistant or prompt workflow.
- “Pause all” marks pending items voided and reports workers resumed/paused without proving that workers changed state.
- Deferred items are moved to `complete`/“Done today”, collapsing distinct lifecycle states.
- The original `at` timestamp is overwritten when a decision occurs, losing the event's original time.
- “Done today” is currently implemented as a rolling 24-hour window, not a local calendar day.
- Running health is largely inferred from display text (for example, whether `detail` contains “stuck”) rather than authoritative health/heartbeat data.
- The sample dates and business metrics must not be copied into the real app.

These are acceptable shortcuts in a static prototype, but they are not acceptable production semantics.

## 11. Definition of done

The minimal UI is ready when:

- One project workspace page represents every B0–B5 milestone honestly.
- The three buckets are populated from authoritative Studio data and support clear empty/error/stale states.
- The shared item card can display the different work-item kinds relevant to Roadmap A without creating a new universal database model.
- Project switching is authenticated and correctly scoped.
- Every enabled action and instruction submission is backed by a real server contract, policy check and durable receipt/reference.
- Technical evidence is available inline without a separate developer-mode screen.
- The first release does not implement Roadmap B, fake chat, a fake ledger, or an unsafe global pause control.
- Existing Taskfile/repository verification gates pass and the change remains narrowly scoped.

## 12. Assumptions and items to verify during Phase 0

No clarification is required to write this plan. The following are deliberately verification tasks rather than assumed facts:

1. Which existing route/template or frontend entry point should host this page?
2. What backend read model is currently authoritative for each B0–B5 milestone?
3. Which item/event/approval/receipt endpoints already exist and which actions are safe to expose today?
4. What is the exact current prompt-ingestion endpoint/path from the UI into Studio and Box?
5. What is the project's configured timezone source for the “Done today” bucket?
6. Is there an established feature flag/release gate for this route?

If a capability is missing, record it as a backend dependency; do not fill the gap with mock behavior.

---

**Recommended execution order:** Phase 0 → Phase 1 → Phase 2 → Phase 3 → Phase 4. The first shippable checkpoint is the read-only Roadmap A workspace (Gate 2); real interactions are enabled only after their server contracts pass Gate 3.
