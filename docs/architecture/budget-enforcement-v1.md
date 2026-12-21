# Budget Enforcement (PH3-08) — HISTORICAL RECORD

> **Superseded 2026-12-21 for the current architecture.** This document records
> the `studio.orch_budgets` envelope implemented on the pre-v0.2 control plane,
> which was retired (`9755163`). The current authority is
> `studio.broker_budgets` with the pre-send reservation contract
> (`broker.Reserve/Settle/Release`); see
> `plans/agent-ready-durable-miniapps/phase5-integration-report.md` §5 and
> `docs/architecture/agent-ready-durable-miniapp-standard-v1.md` ARD-11.
> The table below is retained as history and is not a current enforcement claim.

Status: implemented state as of 2026-12-21. This document records what the
code actually enforces, not what the envelope is intended to enforce later.
Every row was checked against the named symbols.

Scope: the ten-dimensional agent execution envelope (ARD-11), its single
storage authority, the MCP adapter boundary, the `fx` per-attempt handle, and
the separate durable-workflow attempt budget of Class D.

## 1. One storage authority

Every envelope dimension is an ordinary row of the existing tenant-scoped
table `studio.orch_budgets` (`store/migrations/000041_orch_budgets.up.sql`,
extended with the `minor` unit by `000059_budget_minor.up.sql`). There is no
second ledger and no parallel budget service.

- Primary key: `(tenant_id, scope, unit)`; `ceiling` and `consumed` are
  non-negative bigints.
- RLS is enabled and forced with `tenant_isolation` on
  `current_setting('app.tenant_id')`; the application role holds only
  SELECT/INSERT/UPDATE.
- Envelope rows use `scope = 'agent.<dimension>'` (`orch/budgets.go`,
  `EnvelopeDimension.Scope`).
- Provisioning: `orch.SetEnvelopeCeiling` → `orch.SetCeiling`.
- Consumption: `orch.ConsumeEnvelope` → `orch.TryConsume`, whose guarded
  `UPDATE ... WHERE consumed + delta <= ceiling` is the arbiter under
  concurrency. A missing row is `ErrNoBudget`; an over-ceiling charge is
  `ErrBudgetExhausted`; both fail closed.
- Read-only inspection: `orch.EnvelopeStatus` and `server.BudgetStatus`
  (`server/budget.go`), surfaced by the MCP `budget_status` tool.

Canonical units (`orch/orch.go`): counts for turns, tool calls, peer calls,
fan-out, concurrency, retries and recursion; milliseconds for wall clock;
tokens for token use; minor (integer USD cents) for spend.

## 2. Ten-dimensional table

"Declared" means the dimension is part of the envelope definition, is
provisioned and readable, and has no production consumer that charges it
yet. PH4-07 is the conformance unit for the remaining dimensions.

| Dimension | Unit | Authoritative storage | Enforcement location | Consumption boundary | Applicable execution class | Lifetime |
|---|---|---|---|---|---|---|
| turns | counts | `studio.orch_budgets`, scope `agent.turns` | Adapter registration wrapper `chargeAgentBudget` (`mcp/server.go`, `mcp/framework.go`) → `mcpBudgetGate` (`cmd/studio/mcp.go`) → `Server.ConsumeAgentBudget` (`server/budget_gate.go`) → `orch.ConsumeEnvelope` | Exactly once per MCP tool invocation by an `agent-worker`, before the handler runs | Role 2a agent-worker MCP session; other classes are not charged | Durable tenant row; `consumed` only grows until the row is re-provisioned (no per-turn reset) |
| tool_calls | counts | `studio.orch_budgets`, scope `agent.tool_calls` | Same wrapper and binding as turns | Same invocation as turns | Role 2a agent-worker | Same durable row |
| peer_calls | counts | `studio.orch_budgets`, scope `agent.peer_calls` | Same wrapper and binding as turns; charged only for non-read tools (`budgetDimsFor`) | Same invocation, when the tool kind is command or protected | Role 2a agent-worker; read tools do not cross the peer boundary | Same durable row |
| fanout | counts | `studio.orch_budgets`, scope `agent.fanout` | Declared only. The MCP boundary deliberately does not charge it (`budgetDimsFor` comment); child fan-out happens at `sdk.Start` in the execution engines. No production consumer yet (PH4-07) | None today | Intended Role 2a / Class D child starts | Durable row |
| concurrency | counts | `studio.orch_budgets`, scope `agent.concurrency` | Declared only. Real concurrency is bounded separately by the `fx` provider limiter (`runtime/fx/limits.go`: `miniapp_fx_rate`, `miniapp_fx_conc`, `miniapp_fx_slots`) and the database pool | None via the envelope; an `fx` slot is acquired per provider attempt | All effect classes through `fx`; envelope intended for Role 2a | Envelope row durable; `fx` slot is lease-based (`ConcSlotTTL`) |
| retries | counts | `studio.orch_budgets`, scope `agent.retries` | Declared only. Real retry bounds are K7 `kernel/retry.Policy.MaxAttempts` in `fx`/`execb`, the River job attempt budget, and the Class D durable attempt budget (§3) | None via the envelope | `fx`/`execb` for every effect class; River and durable runtime for Class D | Per operation / workflow attempt |
| recursion | counts | `studio.orch_budgets`, scope `agent.recursion` | Declared only. Static flow recursion is rejected by `flowtranslate` (`flow/recursion`); durable step order is finite by definition. No production consumer (PH4-07) | None today | Intended Role 2a / Class D | Durable row |
| wall_clock | milliseconds | `studio.orch_budgets`, scope `agent.wall_clock` | Declared only. `max_execution_seconds` is not read by the runtime. Real elapsed-time bounds are context deadlines, K6 leases (`fx.DefaultLeaseTTL`), the execb batch item timeout, and armed wait timers | None via the envelope | All execution classes through the adjacent bounds | Per attempt / lease / wait |
| tokens | tokens | `studio.orch_budgets`, scope `agent.tokens` | Declared only; `budget_status` reads it. No token metering exists. The `fx` handle is dimension-agnostic, so a host closure could charge it when one is bound | None today | Intended Role 2a | Durable row |
| spend | minor | `studio.orch_budgets`, scope `agent.spend` | Declared only for the envelope. `budget_status.agent_spend_minor` is an explicitly unmeasured estimate from active plan asks; `fx.Driver.Budget` is a per-attempt callback whose host closure decides what to charge, and no production host binds one in this tree | None via the envelope; at most one `fx` callback per provider attempt when bound | All effect classes through `fx` once bound | Durable row; `fx` charge per attempt |

Adapter charge rule (`mcp/framework.go`, `budgetDimsFor`): every dispatched
tool costs one `turns` and one `tool_calls`; command and protected tools add
one `peer_calls`. Reads add nothing beyond turn and tool call. `budget_status`
is excluded by name and never consumes.

The charge happens in the single registration wrapper, so every tool path
(canonical reads, agent tools, owner tools, skills, framework tools) passes
through it exactly once. The per-handler class matrix still decides whether
the call itself is allowed; a class-denied call therefore costs the caller a
turn/tool but never reaches a provider.

## 3. Role 2a ephemeral execution limits vs Class D durable workflow budgets

These are different enforcement contexts with different counters. They must
not be treated as interchangeable.

| Aspect | Role 2a ephemeral execution limits | Class D durable workflow budgets |
|---|---|---|
| Authority | `studio.orch_budgets` `agent.*` rows | `durable_workflows.attempts` and `durable_steps.attempts` (`t1/durable/pgstore.go`), River job attempts (`t1/river`), K7 attempts (`kernel_attempts`) |
| Enforced by | MCP adapter wrapper, synchronously in the agent process before dispatch | PG-native durable runtime (`t1/durable/runtime.go`, `IncrementAttempts` then `n > def.MaxAttempts`), River client retry, `fx`/`execb` K7 retry |
| Granularity | Per MCP tool call (turn/tool/peer) | Per durable workflow turn/attempt, plus per effect attempt |
| Default | Missing row refuses the charged dimension | `durable.DefaultMaxAttempts = 25`; River client budget is twice that (`t1/river.DefaultClientMaxAttempts`) for River-only burns |
| Failure | Immediate denial, handler and provider never run | Workflow marked FAILED, claim failed, `workflow.failed` audit event; River redelivery/sweep recovers stuck work |
| Lifetime | Durable aggregate row, but the agent execution context is ephemeral and there is no per-session reset API | Owned by the workflow instance; survives process death, replay and redelivery |
| Substitution | Cannot bound durable workflow attempts | Cannot bound agent tool calls |

The shared point is PostgreSQL persistence and, for the envelope, tenant
RLS. The counters are not shared: consuming an agent turn does not consume a
durable attempt, and exhausting a durable workflow does not exhaust the
agent envelope.

Adjacent bounded mechanisms (not envelope dimensions): `fx` provider
rate/concurrency limits, K6 leases, K7 retry policy, River `MaxAttempts`,
the durable `Definition.MaxAttempts`, execb statement/lock timeouts, and the
execb batch item timeout.

## 4. Honest residuals

1. Seven dimensions (`fanout`, `concurrency`, `retries`, `recursion`,
   `wall_clock`, `tokens`, `spend`) are stored, provisioned and readable but
   have no production consumer that charges them yet. PH4-07 is their
   conformance unit.
2. `orch.RequireEnvelope` (deny unless every dimension is provisioned) has no
   production caller. Default deny currently applies per charged dimension,
   not to the envelope as a whole.
3. `SetBudgetGate(nil)` binds no gate: the class matrix still decides the
   call, but nothing is charged. The production `studio mcp serve` always
   binds `mcpBudgetGate`.
4. `tokens` and `spend` are not metered from provider usage; the status
   estimate is labelled `measured: false` and must not be read as spend.
5. No production host binds `fx.Driver.Budget` in this tree. The handle is
   enforced per provider attempt when a host supplies it.

## 5. Grounding index

- `orch/budgets.go`: `EnvelopeDimension`, `EnvelopeDimensions`, `Unit`,
  `SetEnvelopeCeiling`, `ConsumeEnvelope`, `RequireEnvelope`,
  `EnvelopeStatus`.
- `mcp/framework.go`: `BudgetDimension`, `BudgetGate`, `budgetDimsFor`,
  `chargeAgentBudget`, `budgetStatus`.
- `mcp/server.go`: `Adapter.Server` registration wrapper.
- `server/budget_gate.go`: `ConsumeAgentBudget`, `envelopeDimension`.
- `server/budget.go`: `BudgetStatus`.
- `cmd/studio/mcp.go`: `mcpBudgetGate`, adapter wiring.
- `runtime/fx/fx.go`: `Driver.Budget`, `ErrBudgetExhausted`,
  `oneProviderTry`.
- `runtime/fx/limits.go`: `acquireRate`, `acquireConc`, `acquireLimits`.
- `t1/durable/runtime.go`: `DefaultMaxAttempts`, attempt check.
- `t1/river/adapter.go`: `DefaultClientMaxAttempts`.
- `kernel/retry/retry.go`: `Policy`, `Runner`.

## 6. Deployment prerequisite: fx budget binding

This is a **mandatory activation condition**, not a statement that the control is
currently enforced in production:

> No provider-calling production host may be enabled for agent-originated work
> until it binds and verifies the mandatory `fx` budget enforcement hook.

- The MCP adapter path charges turns, tool calls and peer calls today.
- `fx.Driver.Budget` is implemented and tested, but **no production host binds it**
  in this tree, so per-provider-attempt budgets are **not** claimed to be
  production-enforced.
- A host that calls providers on behalf of agents must bind and verify the hook;
  deployment admission rejects it otherwise once the PH4-07 conformance rule lands.
- Seven envelope dimensions remain stored but uncharged (PH4-07); tokens and spend
  are not metered.
