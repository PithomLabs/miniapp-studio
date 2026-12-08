## The tightening: one record, three states, everything else is a detail

The previous plan had a mistake: it treated Build and Run as different feeds, with different payload types (`DecisionPayload`, `StatusPayload`, `ReceiptPayload`). That's three shapes where one is enough — and it's domain-coupled, because it assumes there's a meaningful difference between a business decision and a build decision.

There isn't. **An item is an item.** What changes between buckets and between domains is not the shape — it's the *state*. And there are exactly three states, mapping to the three buckets:

| Bucket | State | Meaning |
|---|---|---|
| Needs me | `pending` | Waiting on a human. Includes escalations, failures, blocked steps. |
| Running quietly | `active` | The system is working. Includes queued, in-flight, watching. |
| Done today | `complete` | Finished. Includes successful, resolved, cancelled, filed. |

That's the entire state machine. A failed deploy is `pending` with `detail: "deploy failed"`. A cancelled order is `complete` with `detail: "cancelled by you"`. A watching monitor is `active` with `detail: "watching"`. The state is mechanical; the meaning lives in the content.

---

## The one metadata

```go
type Item struct {
    ID       string    `json:"id"`
    Project  string    `json:"project_id"`
    At       time.Time `json:"at"`
    State    State     `json:"state"`   // pending | active | complete
    Title    string    `json:"title"`   // "Review invoice INV-1042"
    Detail   string    `json:"detail"`  // why it's in this state, in plain language
    Evidence []Pair    `json:"evidence"` // [{label, value}] — provenance, domain-agnostic
    Actions  []Action  `json:"actions"`  // only populated when state == pending
    Ref      Ref       `json:"ref"`      // pointer to the source of truth

    // Decision state — only meaningful when state == pending
    DecidedAt *time.Time `json:"decided_at,omitempty"`
    DecidedBy string     `json:"decided_by,omitempty"`
    Decision  string     `json:"decision,omitempty"`
}

type State  string
const (Pending State = "pending"; Active State = "active"; Complete State = "complete")

type Pair   struct{ Label, Value string }

type Action struct {
    Label  string `json:"label"`            // "Approve" / "Sign off" / "Retry" / "Grant"
    Kind   string `json:"kind"`             // primary | secondary | danger
    Effect string `json:"effect"`           // reversible | irreversible | none
    Digest string `json:"digest,omitempty"` // binding artifact for approve ceremony
}

type Ref struct{ Kind, ID string }         // {Kind: "invoice", ID: "INV-1042"}
```

That is the whole schema. **Nine fields.** No `DecisionPayload`, no `StatusPayload`, no `ReceiptPayload`. No build variant, no runtime variant. One struct, three states.

The `Evidence` field is where domain richness goes — but as **label/value pairs**, not typed sub-structs. "Source: INV-1042.pdf · received 9:14am" is a pair. "Rule: approval required when mismatch > 1%" is a pair. "Fixtures: 12/12 green" is a pair. "Commit: sha256:9f3c…e2" is a pair. The shell renders them uniformly; the domain decides what pairs to include.

The `Ref` field is the *only* domain-aware field — it's a pointer to the real record (`invoice:INV-1042`, `spec:v1.0`, `build_unit:W3`). The shell never inspects it; it only uses it to link "See details" to the source system.

---

## The one table

```sql
CREATE TABLE items (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL,
    at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    state       TEXT NOT NULL CHECK (state IN ('pending','active','complete')),
    title       TEXT NOT NULL,
    detail      TEXT NOT NULL,
    evidence    JSONB NOT NULL DEFAULT '[]',
    actions     JSONB NOT NULL DEFAULT '[]',
    ref_kind    TEXT,
    ref_id      TEXT,
    decided_at  TIMESTAMPTZ,
    decided_by  TEXT,
    decision    TEXT
);
CREATE INDEX ON items (project_id, state, at DESC);
CREATE INDEX ON items (project_id, at DESC);
```

One table serves every domain, every pattern, every Miniapp, and the build console itself. There is no `workfeed_events` and `build_workfeed_events`. There is no per-pattern table. There is `items`.

**"Done today"** is a query: `WHERE state='complete' AND at > now() - interval '24 hours'`. **"Needs me"** is `WHERE state='pending'`. **"Running quietly"** is `WHERE state='active'`. The buckets are views, not schemas.

---

## The projection architecture

The `items` table is a **read model**. Domain events live in the domain's own tables (invoices, fixtures, deployments, tickets — whatever). A **projection** maps domain events to items.

```
Domain event (rich, per-domain)
    │
    ▼
Projection (per-Miniapp, declarative)
    │
    ▼
items (universal, single table)
    │
    ▼
Shell (universal, single UI)
```

**The projection is the only per-Miniapp code.** It's a mapping function: "when invoice mismatch detected, emit `pending` item with title `Review invoice {number}`, evidence from {vendor, amount, po_amount}, actions from {approve, reject}, ref `invoice:{id}`." That mapping is data, not code — it's a small YAML/JSON file the implementer writes as part of the MiniAppSpec.

The shell never reads domain tables. The domain never writes to the shell. The projection is the seam.

This is **CQRS**, applied with discipline: domain events are the write model; items are the read model; the projection is the only coupling.

---

## How build and run collapse

The previous plan had separate feeds for build and run. That's wrong. Both are just items.

| Activity | Projection emits |
|---|---|
| Spec generated | `{state: pending, title: "Approve spec v1.0", ref: {spec, v1.0}}` |
| Spec approved | `{state: complete, title: "Spec v1.0 approved", ref: {spec, v1.0}}` |
| Fixture running | `{state: active, title: "Running fixtures", detail: "8/12 green"}` |
| Fixture failed | `{state: pending, title: "Fixture failed: duplicate submit", actions: [retry, adjust, abort]}` |
| Invoice mismatch | `{state: pending, title: "Review INV-1042", ref: {invoice, INV-1042}}` |
| Payment sent | `{state: complete, title: "Paid $2,300 to Initech", ref: {invoice, INV-1039}}` |

The shell doesn't know which is build and which is run. It doesn't need to. The `Ref.Kind` (`spec`, `fixture`, `invoice`, `payment`) is used only for "See details" routing — clicking it fetches the source record from the domain system.

**One feed per project.** The `Build | Run` toggle from the previous plan is deleted. Instead, the project switcher lists projects; each project has one feed; the feed shows everything happening in that project — whether that's a build step or a live invoice. During a build, the feed is mostly build items; after deploy, it shifts to runtime items. There is no mode.

---

## The chat box, tightened

The chat handles six intents, all of which reduce to **queries against `items` plus mutations on the domain**:

| Intent | Implementation |
|---|---|
| **Status** ("what's blocking?") | `SELECT * FROM items WHERE project=? AND state='pending'` → summarize |
| **Show** ("show me the spec") | `SELECT * FROM items WHERE ref_kind='spec' ORDER BY at DESC LIMIT 1` → drill down |
| **Defer** ("skip for now") | `UPDATE items SET state='complete', decision='deferred' WHERE id=?` → dependent items stay pending |
| **Change** ("threshold to $200") | Emit a domain change event → new spec → new pending item |
| **Pause** ("pause everything") | `UPDATE items SET decision='voided' WHERE state='pending'` → domain handlers see voided |
| **Build** ("build me X") | Emit intent domain event → projection creates pending "Approve plan" item |

The chat never inspects domains. It queries `items` and calls domain mutators. **The chat is domain-agnostic by construction.**

---

## What this collapses

| Previous plan | Tightened plan |
|---|---|
| `WorkfeedEvent` with `DecisionPayload`/`StatusPayload`/`ReceiptPayload` | One `Item` struct, one `State` field |
| `workfeed_events` + `build_workfeed_events` tables | One `items` table |
| Separate build feed and run feed | One feed per project |
| `Build \| Run` toggle | Deleted |
| Per-pattern instrumentation | Per-Miniapp projection (declarative, part of spec) |
| Shell has mode awareness | Shell has zero mode awareness |
| Build console is a separate Miniapp | Build console *is* a Miniapp using the same projection contract |
| `workfeed.Emit()` instrumentation in 8 files | Projection layer in one place; domain systems unchanged |

The projection layer is the only new subsystem. Everything else is a query.

---

## The projection contract

A projection is a list of rules. Each rule has a trigger (a domain event) and a template (what item to produce). The MiniAppSpec carries the projection rules; `admit/` validates them; the runtime executes them.

```yaml
projection:
  - on: invoice.received
    emit: {state: active, title: "Matching {invoice.number}", ref: {invoice, "{invoice.id}"}}
  - on: invoice.mismatch_detected
    when: "mismatch.kind == 'new_vendor' || mismatch.amount_delta > threshold"
    emit:
      state: pending
      title: "Review {invoice.number}"
      detail: "{invoice.vendor} · {invoice.amount} billed, PO says {po.amount}"
      evidence:
        - {label: Source, value: "{invoice.doc_path} · received {invoice.received_at}"}
        - {label: Rule,   value: "Approval required when {mismatch.kind}"}
      actions:
        - {label: Approve, kind: primary, effect: irreversible, digest: "{invoice.digest}"}
        - {label: Not yet, kind: secondary, effect: none}
      ref: {invoice, "{invoice.id}"}
  - on: payment.sent
    emit: {state: complete, title: "Paid {amount} to {vendor}", ref: {payment, "{payment.id}"}}
```

That's the whole contract. Domain events on the left; items on the right. The implementer writes this YAML (or the classifier generates it from intent, and the owner approves it). `admit/` checks that every domain event has a projection, and that every projection with `effect: irreversible` emits `pending` — the same completeness rule as before, but now applied at the projection layer instead of scattered across 8 files.

---

## The tightened implementation plan

| ID | Title | Effort | What changed from prior plan |
|---|---|---|---|
| **BC-1** | `items` table + `Item` struct + state machine | 1d (was 3d) | One table, one struct, three states |
| **BC-2** | Projection engine — YAML rules → domain events → items | 4d | New; replaces the per-file instrumentation |
| **BC-3** | Shell frontend (single feed, no Build/Run toggle) | 3d (was 4d) | Deleted the mode toggle |
| **BC-4** | Decision routing: item action → `approve/` ceremony → complete item | 2d (was 3d) | Simpler: one route, not build+run variants |
| **BC-5** | Chat box: 6 intents → queries against `items` + domain mutators | 3d (was 4d) | Simpler: domain-agnostic by construction |
| **BC-6** | Projections for the build pipeline itself (dogfood) | 2d | The build console's own projection rules |
| **BC-7** | `admit/` contract check: every irreversible transition emits `pending` | 1d | Same rule, now at projection layer |
| **BC-8** | Pause/resume + stuck detection | 1d (was 2d) | Query-driven, not event-driven |

**Total: ~2.5 weeks** (down from 3.5–4). The savings come entirely from collapsing three payload shapes, two tables, and two feeds into one each.

---

## Acceptance criteria, tightened

1. **One table.** `items` is the only feed storage. No domain system writes elsewhere for feed purposes.
2. **One struct.** `Item` has no sub-types; all variance is in `Title`, `Detail`, `Evidence`, `Actions`.
3. **Three states.** Every item is `pending`, `active`, or `complete`. No other states.
4. **Projection-only coupling.** Removing a Miniapp's projection rules stops its items from appearing; no other system change required.
5. **Domain-agnostic shell.** The shell binary contains zero domain names, zero pattern names, zero build/run distinction.
6. **Chat is domain-agnostic.** Chat handlers query `items` and call domain mutators by `Ref`; the chat never inspects domain internals.
7. **Build console dogfoods.** BC-1 through BC-8 are tracked in a live instance; the projection rules for the build pipeline are in its MiniAppSpec; the receipts link to real audit events.
8. **Evidence is pairs.** No typed evidence sub-structs; every piece of provenance is a `{label, value}` pair.

---

## The one-sentence tightening

**Replace three payload shapes, two tables, and two feeds with one `Item` struct, one `items` table, and one feed per project — where every item is a state claim (`pending`, `active`, or `complete`) plus plain-language title and detail, plus domain-agnostic evidence pairs, plus optional actions, plus a pointer to the source of truth — and the only per-Miniapp code is a declarative projection that maps domain events into items, so the shell, the chat, the decision routing, and the build console itself are all domain-agnostic by construction and the entire abstraction reduces to nine fields and three states.**