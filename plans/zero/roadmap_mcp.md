**Yes. I strongly recommend giving Miniapp Studio an MCP interface.** In fact, it fits the headless/API-first direction better than building a web UI.

But I would make one architectural distinction:

**MCP should be an interoperability interface to Studio, not Studio's internal architecture or its source of authority.**

## **1. What MCP gives Miniapp Studio**

MCP allows AI hosts and coding agents to discover and invoke tools exposed by another system. It supports tools, resources and prompts, with standardized communication between hosts and servers.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://modelcontextprotocol.io\&sz=32)

Model Context Protocol



Imagine this:

External clients

**AI agents, IDEs, coding assistants, automation systems**

## **Miniapp Studio MCP Server**

Standardized tools, resources and prompts

**Canonical Studio API / Application Services**

Authentication · authorization · tenancy · approval · durable orchestration

**Neon**

State

**GitHub**

Code

**Fly.io**

Deployment

This means a compatible AI application can work with Miniapp Studio without requiring a custom integration for every host.

## **2. What should Studio expose?**

I would begin with a deliberately small MCP surface.

| MCP capability    | Example operations                                 | Permission            |
| ----------------- | -------------------------------------------------- | --------------------- |
| Project discovery | List projects, repositories, capabilities          | Read                  |
| Task management   | Submit work, inspect status, cancel eligible tasks | Scoped write          |
| Planning          | Retrieve plans, request revisions                  | Scoped write          |
| Evidence          | Read test results, PR details, deployment receipts | Read                  |
| Operations        | Inspect workflow state and blockers                | Read                  |
| Approval          | Approve an exact plan revision                     | Not exposed initially |
| Deployment        | Trigger deployment                                 | Not exposed           |

The distinction between submitting work and authorizing execution is essential.

An AI agent should be able to say:

> Miniapp Studio, build a payroll reconciliation Miniapp for this repository.

Studio can accept and freeze that request, generate a plan, and ask for human approval.

It must not interpret the MCP invocation itself as permission to implement, merge or deploy.

Your existing authority rules remain intact.

## **3. Why not make MCP the only API?**

Because MCP and a conventional application API solve different problems.

| Interface            | Primary purpose                                                |
| -------------------- | -------------------------------------------------------------- |
| REST/HTTP API        | Canonical application integration and deterministic operations |
| MCP                  | AI-agent discovery and tool interoperability                   |
| Box                  | Human intent and durable artifacts                             |
| Slack                | Human conversation and decisions                               |
| Coding-agent gateway | Controlled internal communication with generation harnesses    |

I would not replace the existing signed coding-agent gateway with MCP either. That gateway has a specific task-scoped security and artifact contract. MCP can complement it.

MCP also does not provide your durable workflow state, grant authorization, transaction guarantees, or approval semantics. Those remain Studio responsibilities.

## **4. Security: the most important consideration**

MCP makes capabilities discoverable and callable. That also introduces another security boundary.

The current specification explicitly warns that tools can expose arbitrary execution and data-access capabilities, and that implementers must provide consent and appropriate access controls.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://modelcontextprotocol.io\&sz=32)

Model Context Protocol



For Studio, I would impose these rules:

1. Every MCP request resolves to an authenticated actor, tenant and authorized client.
2. Every tool calls the same canonical backend services as the normal API.
3. No direct Neon access from MCP handlers.
4. No arbitrary shell, SQL, filesystem or Fly CLI execution tools.
5. Separate read and write permissions.
6. Every mutation is audited and idempotency-protected.
7. Human approval remains bound to immutable plan and prompt digests.
8. MCP access cannot bypass revocation, grant evaluation, budgets or lifecycle state.

For remote access, use Streamable HTTP with proper OAuth resource-server validation. Never simply forward an arbitrary incoming bearer token to downstream providers. The current Go SDK documents authorization middleware and specific protections against token passthrough and confused-deputy problems.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://go.sdk.modelcontextprotocol.io\&sz=32)

MCP Go SDK+1



## **5. Implementation recommendation**

You are building a Go platform, so I would implement the MCP adapter in Go rather than add a separate Node.js service.

The official Model Context Protocol Go SDK supports the current `2026-07-28` protocol, including Streamable HTTP and stateless operation.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://go.sdk.modelcontextprotocol.io\&sz=32)

MCP Go SDK+1



A useful detail: the current specification supports stateless requests, which can be routed across server instances without requiring protocol-level session storage. Its optional Tasks extension supports asynchronous operations. Studio can map those asynchronous interactions to its own durable task IDs, while retaining Neon as the authoritative state.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://blog.modelcontextprotocol.io\&sz=32)

Model Context Protocol Blog



I would specifically avoid:

- MCP Apps and their embedded interactive UI.
- Making MCP Tasks your workflow database.
- Automatically connecting arbitrary external MCP servers to privileged Studio operations.

## **6. My proposed product direction**



Recommended

**Miniapp Studio = Headless API-first platform + MCP interface + Box/Slack human interaction.**



I would implement this in three steps:

**Step 1 — Canonical API first.** Stabilize the service and application contracts. MCP must not become a shortcut around incomplete backend boundaries.

**Step 2 — MCP read-only integration.** Let external agents discover projects, retrieve task status, inspect plans and read evidence.

**Step 3 — Scoped MCP mutations.** Allow task submission, revision requests and carefully authorized operations, all through existing Studio policies.

Do not make MCP a prerequisite for completing K2 or the existing Roadmap8.3 milestones. Introduce it as an independently versioned adapter after the core API and authorization boundaries are stable.

**My architectural recommendation:** Make Miniapp Studio discoverable and operable by AI agents through MCP, while keeping the canonical API, durable orchestrator and Kernel independent of MCP. That gives Studio a much wider integration ecosystem without turning it into another bloated platform.

And importantly, this gives you a product that doesn't need a dashboard to be useful. Other AI applications can become its interface.

The next sensible architectural artifact would be a small, separate ADR titled *Miniapp Studio MCP Interface: Interoperability Without Authority Duplication*, without reopening the frozen roadmap.