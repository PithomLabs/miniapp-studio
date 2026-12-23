## question

but seriously, does any Miniapp need a repurposed Miniapp Studio-flavored QM? Is it that the whole purpose of Studio is to incorporate its best practices as Studio library in any Go-based miniapp

## answer

**You're right to push back. The honest answer is: no Miniapp needs "QM as a Miniapp," and Studio's job is to make QM's *patterns* framework libraries, not to ship a QM product.**

Here is the reframe.

## What QM actually is, split three ways

| Layer | QM thing | Studio reality |
|---|---|---|
| **Already framework** | Approvals, durability, idempotency, receipts, tenancy, authz, credential custody | Studio already has it — API v3, `grants`, `fx`, broker, receipts, kernel. QM adds nothing here. |
| **Pattern worth a library** | Scope as authorization unit; channel adapter contract (Slack/API/CLI/MCP); sandbox lifecycle (checkpoint/fork); watch triggers; approval-card UX convention; memory revision pattern | Studio does not yet formalize these as reusable primitives. These are the real extraction. |
| **Product decision** | Slack-first UX; the specific tool catalog; what gets remembered; "team assistant" as a product; the DM vs channel defaults | Belongs in a *specific Miniapp* built on Studio — not in Studio itself. |

## Which Miniapps need what

- **Tool-shaped Miniapps** (invoice batch, CRM-read, doc-to-decision, placement workflow) need **almost none of QM**. They use Studio's existing primitives — API v3, `grants`, `fx`, durable Flow, receipts — and none of QM's scope/memory/sandbox patterns. Building "QM as a Miniapp" would give them nothing.
- **Assistant-shaped Miniapps** (Oz, a team assistant, a customer-facing assistant) need QM's **patterns** — scope, channel adapter, sandbox, watch, approval cards, memory. But they need the *patterns as framework libraries*, not a dependency on a QM Miniapp.

## The strategic correction

**Don't build "QM as a Miniapp." Do this instead:**

1. **Extract QM's patterns into Studio framework libraries** — reusable, versioned, admitted:
   - **Scope primitive** — `scope = (tenant, project/room, principal, role)` as the addressable authorization unit. Every Miniapp uses it.
   - **Channel adapter contract** — the seven-point contract from your Oz plan (verify, map, resolve, classify, idempotency, auth strength, approval delivery). Every Miniapp that wants Slack/API/CLI/MCP channels uses it.
   - **Sandbox lifecycle** — checkpoint/fork contract on Fly Sprites 2. Every Miniapp with Role 2a uses it.
   - **Watch triggers** — "condition monitor → signal → Class D flow" as a first-class primitive. Every Miniapp with background work uses it.
   - **Memory abstraction** — append-only revision pattern with CAS. Only assistant-shaped Miniapps use it, but it belongs to the framework so they don't each reinvent it.
   - **Approval card UX convention** — the "digest + risk + policy + expiry + satisfied control" card format. Reusable UX pattern for any Miniapp with approvals.

2. **Oz stays a Miniapp** — because governance is a *product*. Someone wants to buy "organizational GRC," not "a GRC library."

3. **"Team assistant" is a legitimate Miniapp — built by someone using Studio, not by Studio.** If you want to demo it, build it as a proof-of-Studio Miniapp. But it's not the same category as Oz.

4. **The scope of Studio's work changes.** Studio should not ship a "QM Miniapp." Studio should ship:
   - The **scope primitive** (library)
   - The **channel adapter contract** (framework)
   - The **sandbox lifecycle contract** (framework)
   - The **watch trigger** (framework)
   - The **memory abstraction** (library, assistant-shaped Miniapps only)
   - The **approval card convention** (framework UX)

   Then Oz, a team assistant, or any other assistant-shaped Miniapp built on Studio gets QM-quality behavior *for free*.

## Why "QM as a Miniapp" was the wrong instinct

- **Wrong level of abstraction.** QM's UX is a *product decision* — Slack cards, DM defaults, "team assistant." Studio's job is the *framework* — primitives any Miniapp can compose into whatever UX the product wants.
- **Wrong reuse argument.** "QM as a Miniapp" helps only if someone wants *exactly* QM. "QM patterns as libraries" helps *every* Miniapp that wants a piece of QM's shape (scope, sandbox, channels, watch, approval cards).
- **Wrong strategic positioning.** Studio's differentiation is "the framework that makes governance, durability, and accountability the default." Building a QM clone would be competing with QM on QM's turf. Building QM's best patterns into Studio's primitives makes Studio the better choice for *every* Miniapp someone builds — including a QM clone someone else wants to make.

## The one-sentence answer

**No Miniapp needs a QM-in-Studio clone. But many Miniapps — especially assistant-shaped ones — need QM's *patterns* to be framework libraries: scope-as-authority-unit, the channel adapter contract, sandbox lifecycle, watch triggers, the memory abstraction, and the approval card convention. Studio's job is to ship those as primitives; Oz remains a Miniapp because GRC is a product; a "team assistant" is a Miniapp someone else builds on Studio — not Studio's job to ship.**