# Prompt 80 — UI contract (Phase 1 deliverable)

Date: 2026-12-07. Frozen presentation semantics for the v1 workspace.
Reads the contract map (`plans/prompt80/contract-map.md`); nothing here
invents a source, state, or action.

Amendment 2026-12-08 (milestone 3, owner-commissioned): the B0–B5
strip section below is SUPERSEDED by
`plans/prompt80/milestone-gates.md` (live derivation replaces the
baseline snapshot). All other sections stand.

Amendment 2026-12-08 (zero-CLI enforcement, owner-commissioned):
loopback browsers without a cookie are logged in implicitly from
the owner-minted local token file and handed a strict cookie by
the server (HttpOnly + Secure + SameSite=Lax, asserted by the
gate's `cookieflags` check). No manual cookie step exists. No
issuance: a missing/invalid local token still answers 401 naming
`task ui:session-mint`.

Amendment 2026-12-08 (Roadmap A completion, owner GO): R5 below
is promoted from interim ruling to FINAL per
`plans/prompt80/mapping-decision.md` (outcome iii — the SOS and
apps lineages are genuinely disjoint; no Studio migration
proposed). The page carries a permanent scope note ("Project
scope: SOS records for this project only — … have no project
mapping and are not shown here"), asserted by the gate's
`prohibitions` check. Apps-lineage exclusion is by design, no
longer a backend dependency. `dev seed-ui` plants one app +
deployment + run as negative controls (adversarial states:
succeeded/live) that must render nowhere.

Amendment 2026-12-08 (Roadmap A completion, owner GO): Running
rows now disclose one stored timestamp in Details — Updated
(intents/plans `updated_at`) or Started (`validation_runs`
`started_at`; that table carries no `updated_at`). Minute
precision, explicit UTC, same stamp as the strip. No health
classification is rendered anywhere: no SOS source exposes
heartbeat or health, and inferring it from text or lifecycle
state is banned — Running holds exact non-terminal lifecycle
states only. Blocked/failed surface through the B0/B1 strip and
Done receipts with real styling. Needs-you accepts all four
approval subject kinds (intent/plan/capability/deploy) with
ceremony links; terminal intents/plans reconcile through their
linked approval decisions and never linger in Running.

Amendment 2026-12-08 (Roadmap A completion, owner GO + P5
approval): the Composer paragraph below is SUPERSEDED — the
composer is live. Server-rendered form posts to the single UI
route `POST /p/{id}/intake`; the UI relays to Studio
`POST /v1/intake/submit` with the operator's cookie token as
bearer (Studio revalidates; P4 — UI keeps zero write
privileges). CSRF via double-submit cookie + hidden field
(HttpOnly + Secure + SameSite=Lax, no rotation); idempotency via
UUID v4 minted per form render (double submits converge;
`duplicate` disclosed); title = first instruction line ≤200
bytes. Acceptance renders only from a 200 receipt
(intent/digest/state); refusals render explicit cause + remedy
(never success); 5xx/outage renders unknown-outcome + retry with
the same key. Tokens never enter HTML. Gate `prohibitions`
asserts the live form; `readonly` asserts intake 401/403 and
unchanged counts. `dev seed-ui` ensures a dev budget envelope so
fresh dev DBs are composer-ready.

## Ruling R5 — project scope is SOS-lineage only

`studio.projects` (SOS) and `studio.apps` (Phase-A) have no join path:
no FK, no shared key. V1 scopes the page to one SOS project and shows
only project-keyed rows: `approval_requests`, `intents`, `plans`,
`validation_runs` (+ checks), `source_snapshots` as evidence links.
Apps-lineage activity (builds, turns, questions, conversations,
deployments) and tenant-level `prompt_bundles` are excluded from v1
buckets — rendered nowhere, not guessed — pending a Studio-owned
apps↔projects mapping (backend dependency). Cost if wrong: Running
looks thin until the mapping lands; the alternative (tenant-wide mixed
buckets) would break per-project scoping honesty.

## Page contract

Header: "Studio" wordmark; project selector listing exactly the
session tenant's `studio.projects` rows (id + name); one status label.
The label reads "Ready" whenever the page renders, because a render
proves this request's queries succeeded; "Unavailable" exists only as
the 503 page (no separate ping+parity probe — the queries ARE the
probe). No settings menu.

B0–B5 strip: six entries, always visible, canonical names from
ultimate-roadmap-v2.1 §7. Each shows the versioned baseline label +
date ("Functional · baseline 2026-11-27") and an inline expander with
scope text and live evidence links (row counts + deepest link the
contract map names). Unknown stays "Unknown", never inferred.

Buckets (one feed per project; no Build/Run toggle):
- Needs you = `approval_requests` with state `pending` AND
  `expires_at` in the future. Sole v1 action: link "Open ceremony"
  to `GET /v1/approvals/{tenant}/{id}` (R3 — UI never completes).
- Running quietly = intents `submitted`; plans `draft|proposed`;
  validation_runs `queued|running`. No health color beyond stored
  state. No per-row heartbeat line: no source exposes one, and an
  "Xs ago" label without a heartbeat would imply liveness the page
  cannot prove; rows show title + exact stored state only.
- Done today (UTC calendar day, labeled) = approval_requests
  `approved|denied|expired` by `decided_at`; validation_runs
  `passed|failed` by `finished_at`; plans `approved|superseded`
  by linked approval `decided_at` (fallback: `updated_at` labeled
  "last update — decision time not separately recorded").
  Failed/denied/expired/superseded keep their real state and styling;
  never green, never "completed" language.
- Snapshots are evidence links (digest refs) only, never bucket items.

Item expansion: inline disclosure with evidence pairs (label/value,
plain text, HTML-escaped) plus technical refs (ids, digests, versions,
receipt/audit ids). No separate developer toggle.

Composer: rendered disabled with explicit text ("Instruction intake
is not available yet — prompts arrive via Box/Slack; backend
dependency"). No fake submit, no draft persistence.

## StudioItemView (server-side read adapter; no new table)

```go
type StudioItemView struct {
    ID          string         // stable source key, e.g. "approval:<id>"
    ProjectID   string
    Kind        string         // approval | intent | plan | validation
    Bucket      string         // needs_you | running | done_today
    Status      string         // exact stored state, never paraphrased
    Title       string
    Summary     string
    OccurredAt  time.Time      // created/started; never overwritten
    UpdatedAt   time.Time
    CompletedAt *time.Time     // nil unless a real decision/finish time exists
    Actions     []ItemAction   // v1: ceremony links only (see below)
    Evidence    []EvidencePair // label/value, escaped at render
    Reference   SourceRef      // source table + source ID
}
type ItemAction struct {
    Label string // e.g. "Open ceremony"
    URL   string // absolute ceremony URL; no POST actions exist in v1
}
```

Mapping rules: Title/Summary derive from stored columns only
(intent title, plan summary, approval subject_type+digest short,
validation validator_set + snapshot short). Evidence pairs per
source: digests, versions, scopes, verdicts, timestamps, decided_by
(`approver`, empty-aware). Reference always names table + id.

## Section states (all five, every section)

- Empty: "No pending approvals." / "Nothing running." /
  "Nothing completed today (UTC)." — never a zero-metric headline.
- Loading: skeleton text "Loading …" (server render; no spinner JS).
- Stale: banner "Data as of {RFC3339}; refresh failed: {reason}" with
  a refresh link, shown only when serving a previous good render.
- Error: 503 page "Studio data unavailable" with NO reason text
  (deliberate: raw DB errors must not reach browsers); 401 page
  "No operator session — ask the owner to provision one (F1 stays
  open; this page cannot mint sessions)"; 403 "Unknown project".
  DB failures during session lookup are 503, never 401.
- Unavailable: per-source "Evidence unavailable: {reason}" inline
  where one query fails but the page still renders.

## Enabled vs deferred

Enabled v1: read-only page, project switching, disclosures, ceremony
deep-links, disabled composer with honest copy. Everything else is
deferred: mutations of any kind, chat/intents, ledger modal, suggest
chips, pause/resume, bulk actions, dev toggle, KPI headlines.
Roadmap B stays a separate experience; no R0–R8 surface here.

## Read inventory (exact queries)

1. `SELECT id, tenant_id, binding_id, expires_at FROM
   studio.session_lookup($1)` — cookie → session or 401.
2. `SET LOCAL app.tenant_id = $tenant` per request (RLS).
3. `SELECT id, name FROM studio.projects` (+ id-exists check).
4. Needs/Running/Done selects per mapping above with explicit
   state lists; Done filters on UTC day boundary of the
   completed timestamp. Counts use the same predicates (no drift).
