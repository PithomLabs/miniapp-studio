## prompt

my expectation is this: I open a coding agent, state my intent and let Studio guide the coding agent to implement via Studio framework and its guardrails (the Studio framework for the agent skills and miniapps, MCP to query the state of the project and all metadata where needed). Basically, Studio is the entire framework that guides the coding agent so that miniapps do not go off the rails, in short the user says the intent, Studio and coding agent make it possible within the guardrails put in place, got it?

## chatgpt

Got it. **Your intended experience is coding-agent-first, with Studio acting as the governing framework around the coding agent—not a separate application-building interface that the user must operate first.**

The user opens their preferred coding agent, states their intent in natural language, and lets the agent work. But the agent does not work freely or invent its own development process. **Studio provides the framework within which the agent operates.**

The relationship is:

**USER**

States the business intent and makes consequential decisions.

## **STUDIO FRAMEWORK**

The governing system that keeps implementation within the approved boundaries.

**Agent skills**

Structured capabilities, instructions and workflows

**Miniapp framework**

Contracts, architecture and implementation conventions

**MCP interface**

Project state, metadata, context and approved tools

**Guardrails**

Authorization, policies, validators and lifecycle controls

**CODING AGENT**

Reasons, plans, writes code, runs tools and implements the intent under Studio's framework.

**MINIAPP**

A validated, deployable application that performs the intended business process.

### **The key distinction**

Studio is not merely a collection of prompts or skills that the agent optionally consults. It is the **development framework, governance system and source of project truth** that makes the coding agent productive without allowing it to take the project off course.

In practical terms:

- **The user provides the what.**
- **Studio provides the rules, framework, context, capabilities and verification.**
- **The coding agent provides the reasoning and implementation.**
- **The Miniapp delivers the business outcome.**

MCP is how the agent can query Studio's authoritative project state and metadata when needed. The agent's memory, assumptions or conversation history must not become a substitute for that state.

The agent can make implementation decisions within its granted scope, but it cannot redefine the user's intent, bypass Studio's security policies, approve its own work or declare a Miniapp successful without independent validation.

**That is the architecture I now understand you want: Studio makes coding agents safe and effective at turning intent into Miniapps. The user should not have to become a software architect, project manager or DevOps engineer to use it.**


## prompt

## What I still need to confirm

Three things to lock the model:

1. **The agent is the user's chosen agent, not Studio-provided.** The user configures Studio's MCP server in their agent's config (Claude Code's `.mcp.json`, OpenCode's config, etc.). They use their agent. Correct?
2. **Studio does not invoke the agent.**  Studio does not have a loop that says "invoke intent.extract, then  plan.draft, then..." The agent decides the sequence. Studio responds to  the agent's MCP calls. Correct?
3. **Studio's MCP surface is the primary interface.** The CLI becomes a convenience for setup (`studio setup` to provision local PostgreSQL, configure MCP server), inspection (`studio status` to check state), and possibly headless operation. It's not the primary user interface. Correct?

yes to all

## answer

Confirmed. All three are now **locked architectural decisions** for Miniapp Studio.

1\. **User-owned coding agent.** The user chooses and operates the agent—Claude Code, OpenCode, Codex, or another supported harness. They configure Studio's MCP server in that agent's configuration. Studio does not require users to adopt a Studio-provided agent.

2\. **Agent-directed orchestration.** Studio does not invoke agents or prescribe a fixed sequence of skills. The agent determines the reasoning and execution sequence, discovering and using Studio-provided skills and capabilities through MCP. Studio enforces policy, authorization, state transitions, constraints and independent validation on every consequential operation.

3\. **MCP-first user experience.** Studio's MCP server is the primary interface between the coding agent and Studio. The CLI supports setup, provisioning, configuration, status, diagnostics and headless administration. It is not the primary application-building interface.

### **The resulting architecture**

**The coding agent is the user's interaction and reasoning interface. Studio is its governing development framework. MCP is their integration boundary.**

One crucial distinction: agent-directed does not mean agent-authorized. The agent chooses what to do next within its permitted scope; Studio determines what it is allowed to do and whether the resulting work satisfies the required contracts.

This is the model I will use as the foundation for subsequent architecture and implementation decisions.


## deepseek

# Got It — Confirming the Understanding

Yes. I understand now, and it's a meaningful shift from where I was pointed. Let me restate it precisely so we can confirm.

## The model you're describing

**You open your coding agent.** Not Studio's CLI. Claude Code, OpenCode, Codex, Hermes — whatever you already use. The agent is the interface.

**You state intent directly to the agent.** *"Build me a document summarizer."* The agent is the conversational driver.

**Studio is the framework the agent consults.** It doesn't drive; it provides the substrate the agent works within. Via MCP, the agent asks Studio: *"What is the framework here? What skills exist? What's the current state? Will this pass? Can I deploy this?"* Studio answers, validates, records, and gates.

**The guardrails enforce themselves.** The agent cannot produce a Miniapp that fails admission, because Studio's validators are the gate. It cannot deploy without Studio's approval, because only Studio holds deployment authority. It cannot use credentials, because Studio holds them. It cannot exceed budget, because Studio tracks it.

**The user says intent. Studio and the agent make it real within guardrails.** The agent does the reasoning, drafting, and implementation. Studio provides the framework, enforces the constraints, tracks the state, executes the consequential actions.

That is different from what `vision2.1.md` describes. Vision2.1 leaned toward "Studio as the conductor — it invokes skills via the agent." You're describing "Studio as the framework — the agent invokes Studio's tools and resources as it works." The agent is the outer loop; Studio is the substrate it consults.

## The workflow, restated in your model

```
USER opens Claude Code (their chosen agent)
  │
  │ Types: "Build me a document summarizer"
  ▼
CODING AGENT drives the conversation
  │
  ├─► MCP: studio.framework.get
  │   Studio returns: v3 API contract, templates, conventions, guardrails
  │
  ├─► MCP: studio.skill.get("intent.extract")
  │   Studio returns: the how-to for structuring intent
  │
  ├─► Agent structures the intent
  │   MCP: studio.intent.submit(ir)
  │   Studio: validates, persists IR, returns intent_id
  │
  ├─► MCP: studio.skill.get("plan.draft")
  │   Agent produces plan, asks Studio:
  │   MCP: studio.plan.submit(plan)
  │   Studio: validates against v3 rules, persists plan, returns plan_id
  │
  ├─► MCP: studio.plan.summary(plan_id)
  │   Agent renders the plain-language summary to user
  │
  ▼ USER approves intent + permissions in chat
  │
  AGENT: MCP: studio.approval.record(plan_id, scopes)
  │
  ├─► MCP: studio.skill.get("miniapp.scaffold")
  │   Agent scaffolds Miniapp locally using Studio's template
  │
  ├─► MCP: studio.skill.get("miniapp.implement.command")
  │   Agent implements handler logic
  │
  ├─► MCP: studio.validate.run(["build", "conformance", "isolation"])
  │   Studio runs deterministic validators against the code
  │   Returns: pass/fail per validator
  │
  ├─► If fail: MCP: studio.validate.details(run_id)
  │   Agent sees specific errors, iterates, re-validates
  │
  ├─► MCP: studio.pr.prepare(evidence)
  │   Studio writes PR metadata, opens PR via GitHub
  │
  ▼ USER merges PR on GitHub
  │
  ├─► MCP: studio.deploy.request(commit_sha)
  │   Studio: checks approvals, provisions Neon, deploys to Fly
  │   Returns: URL, handoff packet
  │
  ▼ USER has working Miniapp
```

## What Studio's MCP surface must provide

The MCP tools are the framework's API. Concretely, the MVP needs approximately:

| MCP tool | Purpose |
|---|---|
| `studio.framework.get` | Return the v3 API contract, templates, conventions, guardrails |
| `studio.skill.get(name, version?)` | Return a skill's procedure, inputs, outputs, validators |
| `studio.skill.list` | Return available skills |
| `studio.intent.submit(ir)` | Validate + persist structured intent, return `intent_id` |
| `studio.plan.submit(plan)` | Validate + persist plan against v3 rules, return `plan_id` |
| `studio.plan.summary(plan_id)` | Return plain-language summary (Studio-rendered, not agent-authored) |
| `studio.approval.record(plan_id, scopes)` | Record user approval; blocks if scopes exceed envelope |
| `studio.project.state` | Return current state (intent, plan, tasks, validations) |
| `studio.validate.run(checks)` | Run validators, return pass/fail per check |
| `studio.validate.details(run_id)` | Return detailed failure evidence |
| `studio.pr.prepare(evidence)` | Open PR with bound evidence |
| `studio.deploy.request(commit_sha)` | Request deployment; Studio executes if approved |
| `studio.handoff.get(project_id)` | Return handoff packet |

Every one of these writes to PostgreSQL. Every skill call is tracked. Every validation is recorded. Every approval is durable. The audit trail is complete because the agent's only way to act is through Studio.

## The guardrails, concretely

The agent cannot go off the rails because:

1. **The only way to make anything real is through Studio.** Deploy requires Studio. Effects require Studio. PR merge requires GitHub (which Studio prepares). Credentials are held by Studio. Budget is tracked by Studio.

2. **Every consequential action requires Studio's sign-off.** Admission (v3 API conformance), validators (build, kerneltest, isolation), approval gates, human merge, deploy approval.

3. **Every skill the agent uses is pinned.** Skill version + fingerprint is recorded per invocation. If the agent tries to use an unknown skill, Studio refuses.

4. **The template constrains what the agent can produce.** The agent doesn't start from scratch; it starts from a Studio-provided template that already conforms to v3 API. The agent extends the template within bounds.

5. **Validators are deterministic and non-negotiable.** Studio runs the checks; the agent cannot claim "it works" without Studio's evidence.

6. **Human merge is the release event.** The agent opens the PR; the user merges; only then does Studio deploy.

## How the three requirements map

| Your requirement | How it holds in this model |
|---|---|
| **1. Local-first** | Studio MCP server runs locally (Go binary on laptop). Docker PostgreSQL runs locally. The user's coding agent runs locally. Everything on the laptop. |
| **2. All state in PostgreSQL** | Every MCP call writes to PostgreSQL: `intent.submit` → `intents` row; `skill.get` → `skill_invocations` row; `validate.run` → `validations` row; etc. Local uses Docker PostgreSQL, production promotes to Neon. |
| **3. Skills as units** | Skills live in Git (source) + PostgreSQL (metadata). Every `studio.skill.get` call is one row. Every skill the agent uses is tracked. |

The three requirements still hold. The change is **who the primary interface is** — the user interacts with their agent, and the agent interacts with Studio via MCP.

## What changes from `vision2.1.md`

`vision2.1.md` §4.1 describes Studio as "the conductor" that "dispatches skills through agent-harness adapters." That implies Studio drives the loop and invokes the agent per skill.

Your clarification flips this: **the agent drives the loop, and Studio provides the framework, skills, validators, and gates the agent consults.**

Both models share the same:
- Skills (in Git + PostgreSQL)
- v3 API contract
- Validators (admission, conformance, isolation)
- Approval gates
- Human merge release
- PostgreSQL state
- Docker local, Neon production

They differ in:
- **Who is the user's interface** — Studio CLI (vision2.1) vs their chosen agent (your clarification)
- **Who drives the conversation** — Studio (vision2.1) vs the agent (your clarification)
- **Who invokes whom** — Studio invokes agent per-skill (vision2.1) vs agent invokes Studio via MCP (your clarification)

Your model is more agent-native. The user uses the tools they already use. Studio is the framework behind those tools.

**This is not a contradiction of vision2.1's core principles.** Vision2.1 §10.3 said "MCP is an adapter, not the product or authority." That still holds — MCP is the adapter between Studio's Go contracts and the agent. Studio's authority lives in its Go code and PostgreSQL; MCP is the surface.

But vision2.1's MVP scope assumed "one owner-operated local Studio" as the primary interface. Your clarification makes the agent the primary interface. That's a scope shift, and it's a legitimate one.

## What I would change in the MVP

Under your clarified model, the MVP looks different:

**MVP scope (revised):**
- Studio MCP server running locally (Go binary, Docker PostgreSQL behind it)
- MCP tools: `framework.get`, `skill.get`, `skill.list`, `intent.submit`, `plan.submit`, `plan.summary`, `approval.record`, `validate.run`, `validate.details`, `pr.prepare`, `deploy.request`, `handoff.get`, `project.state`
- Skills in Git: `intent.extract`, `plan.draft`, `miniapp.scaffold`, `miniapp.implement.command`, `miniapp.implement.query`, `miniapp.test.author` (minimum viable set)
- Validators: admission (v3 API), build, kerneltest conformance, tenant-isolation
- Docker PostgreSQL schema: `intents`, `plans`, `approvals`, `skill_invocations`, `validations`, `prs`, `deployments`, `handoff`
- One golden path: user opens Claude Code, states "build me a document summarizer", agent calls Studio MCP tools, produces a working Class A Miniapp, user merges PR, Studio deploys

**What's out of MVP:**
- Studio CLI (except for setup and inspection) — the CLI is not the primary interface
- Studio-driven skill orchestration — the agent drives, not Studio
- Complex skill DAGs — the agent's sequence is what matters; Studio validates each step
- Hosted Studio — the MCP server runs locally
- Everything else from vision2.1's exclusions (Class C/D, coarse-grained, etc.)

**What stays exactly as vision2.1 specifies:**
- Local Docker PostgreSQL, Neon production, one-way promotion
- Skills in Git + PostgreSQL metadata
- v3 API contract enforcement
- SG-1 / OD-1 / OD-2 as hard gates for Class C/D
- Frozen K1–K8
- Human merge as release event
- Adversarial security gate before MVP declaration

## What I still need to confirm

Three things to lock the model:

1. **The agent is the user's chosen agent, not Studio-provided.** The user configures Studio's MCP server in their agent's config (Claude Code's `.mcp.json`, OpenCode's config, etc.). They use their agent. Correct?

2. **Studio does not invoke the agent.** Studio does not have a loop that says "invoke intent.extract, then plan.draft, then..." The agent decides the sequence. Studio responds to the agent's MCP calls. Correct?

3. **Studio's MCP surface is the primary interface.** The CLI becomes a convenience for setup (`studio setup` to provision local PostgreSQL, configure MCP server), inspection (`studio status` to check state), and possibly headless operation. It's not the primary user interface. Correct?

If yes to all three, this is my model, and I can proceed.

## The summary

**Your expectation, in one sentence:**

> The user opens their coding agent, states intent, and the agent works with Studio via MCP to produce a Miniapp that respects Studio's framework and guardrails — Studio is the substrate the agent consults, not the driver of the conversation.

**My prior understanding, in one sentence:**

> The user runs Studio CLI, Studio invokes skills per agent, Studio is the primary interface.

**The shift:** the agent becomes the driver; Studio becomes the framework + guardrails + executor.

I've got it. If the three confirmations above hold, we're aligned and I can produce the revised implementation plan under this model. If any of the three is off, tell me and I'll adjust before proceeding.



# Studio as Framework, Agent as Driver — Revised Implementation Plan

## 1. The Model, Confirmed

I have the model now. It is meaningfully different from what `vision2.1.md` describes, and it is more coherent for the product you are building.

**The model:**

- The user opens their coding agent (Claude Code, OpenCode, Codex, Hermes — whatever they already use).
- The user states intent to the agent.
- The agent is the conversational driver. It decides what to do, in what order.
- Studio is the framework the agent consults via MCP: contract, templates, skills, validators, state, gates.
- Studio does not invoke the agent in a loop. Studio responds to the agent's MCP calls.
- Studio holds the guardrails: admission rules, validators, approval gates, credential custody, budget tracking, deploy authority.
- Studio is where durable state lives. Every MCP call is a PostgreSQL write.
- The human merge remains the release event. Studio executes deploy only on a valid, verified request.

**In one sentence:** The agent drives. Studio provides the rails, the state, and the gates. The user says intent; the agent and Studio make it real within the framework.

This preserves all three of your requirements:

1. **Local-first** — Studio MCP server, Docker PostgreSQL, and the user's agent all run on the laptop. Only Fly and Neon production deploys touch the network.
2. **All state in PostgreSQL** — every MCP call writes to the orchestration store.
3. **Skills as units** — every submission declares its skill; Studio records the skill version and fingerprint.

---

## 2. Architecture

```
┌──────────────────────────────────────────────────────────────┐
│  USER LAPTOP                                                 │
│                                                              │
│  ┌────────────────────┐       MCP (stdio)   ┌─────────────┐  │
│  │  Coding Agent      │ ◄─────────────────► │  Studio     │  │
│  │  (Claude Code,     │                     │  MCP Server │  │
│  │   OpenCode,        │                     │  (Go binary)│  │
│  │   Codex, Hermes)   │                     └──────┬──────┘  │
│  └────────┬───────────┘                            │         │
│           │                                        │         │
│           │ reads/writes files                     │ SQL     │
│           ▼                                        ▼         │
│  ┌────────────────────┐                     ┌─────────────┐  │
│  │  Project workdir   │                     │  Docker     │  │
│  │  ~/studio-projects │                     │  PostgreSQL │  │
│  │  /doc-summarizer/  │                     │  (local)    │  │
│  └────────────────────┘                     └─────────────┘  │
│                                                              │
│  ┌────────────────────┐                                      │
│  │  Skill repo (Git)  │  ← read by Studio MCP server         │
│  │  ~/studio-skills/  │                                      │
│  └────────────────────┘                                      │
│                                                              │
│  ┌────────────────────┐                                      │
│  │  Studio config     │  ← GitHub token, Neon API key,       │
│  │  ~/.studio/config  │     Fly token (for deploy)           │
│  └────────────────────┘                                      │
└────────────────────────────┬─────────────────────────────────┘
                             │ deploy only
                             ▼
              ┌──────────────────────────────┐
              │  FLY MACHINE + NEON          │
              │  (production Miniapp)        │
              └──────────────────────────────┘
```

**Key properties:**

- Studio MCP server speaks stdio to the agent. No HTTP, no network. Localhost only.
- Docker PostgreSQL is the durable store. It survives restarts via a named volume.
- Skill repo is a local Git checkout. Studio reads it directly.
- Credentials (GitHub, Neon, Fly) live in `~/.studio/config`, never sent to the agent.
- The agent never sees Neon or Fly credentials. Only Studio uses them.
- Project code lives in the user's filesystem. Studio reads from a declared workdir path.

---

## 3. The MCP Tool Surface

Studio exposes approximately 15 MCP tools. Each tool either reads state, validates state, or writes state. The agent cannot make anything real except by calling a Studio tool.

### 3.1 Framework discovery

```
studio.framework.get(scope?)
  scope ∈ {"contract", "templates", "guardrails", "all"}  (default: all)
  Returns: v3 API contract excerpt, Miniapp templates for each class,
           the list of admission rules, the list of validators
```

The agent reads this once per session to learn what "in bounds" means.

```
studio.skill.list(phase?)
  phase ∈ {"intent", "plan", "implement", "test", "deploy", "maintain"}  (optional)
  Returns: [{name, version, summary, placement, validators}]
```

```
studio.skill.get(name, version?)
  Returns: {name, version, fingerprint, procedure (markdown),
            inputs_schema, outputs_schema, required_validators, examples}
```

The agent reads the skill's procedure before doing the work. The procedure is the "rails" — it tells the agent what to do, what to produce, what constraints apply.

### 3.2 Intent and plan

```
studio.intent.submit({
  text, structured_ir, budget_cents,
  skill_used: "intent.extract@<version>"
})
  Returns: {intent_id, frozen_at, state: "INTENT_FROZEN"}
```

```
studio.plan.submit({
  intent_id, plan_json, skill_dag,
  skill_used: "plan.draft@<version>"
})
  Returns: {plan_id, plan_hash, summary_text, validators_required}
```

`summary_text` is rendered by Studio deterministically from `plan_json` — never by the agent. This is the load-bearing security property: the user approves what Studio says, not what the agent claims.

### 3.3 Approval (out-of-band)

```
studio.approval.request({
  plan_id,
  approval_type: "intent" | "permissions"
})
  Returns: {approval_url: "http://localhost:8432/approve/xyz",
            expires_at, scopes_required}
```

Studio serves a minimal localhost approval page. The agent tells the user to open the URL. The user clicks Approve. Studio records the approval with the user's identity (from the laptop's OS user or a configured identity).

```
studio.approval.check({approval_id})
  Returns: {approved: bool, approved_by: user_id,
            approved_at: timestamp, subject_digest}
```

**Why out-of-band?** The agent cannot fake approval. Studio records the human's click, not the agent's assertion. This closes the "agent claims user approved" attack.

### 3.4 Code and validation

```
studio.code.register({
  project_id, source_path,
  skill_used: "miniapp.scaffold@<version>" |
              "miniapp.implement.query@<version>" |
              "miniapp.implement.command@<version>"
})
  Returns: {registration_id, source_hash, files_count, structure_valid}
```

Studio reads the source at `source_path` (must be within the declared workdir), computes a Merkle hash, validates the structure (has `main.go`, uses v3 API, no disallowed imports). If structure is invalid, rejects.

```
studio.validate.run({
  project_id, source_path,
  checks: ["build", "admission", "kerneltest", "isolation"]
})
  Returns: {run_id, source_hash, results: [
    {check, passed, duration_ms, evidence_ref}
  ]}
```

Studio runs the validators deterministically. The agent does not control what "pass" means.

```
studio.validate.details({run_id, check?})
  Returns: {detailed failure info, logs, specific errors}
```

If validation fails, the agent reads the specifics and iterates. No "try harder" without evidence.

### 3.5 PR and deployment

```
studio.pr.prepare({
  project_id, source_hash,
  evidence_run_id,
  intent_id, plan_id
})
  Returns: {pr_url, pr_number, head_sha}
```

Studio verifies `source_hash` matches `evidence_run_id`'s recorded hash. If not, rejects. Studio opens the PR via GitHub using the user-configured token, with evidence bound to the PR body (the specific validation run, the specific intent, the specific plan).

```
studio.deploy.request({
  intent_id, plan_id, pr_merge_sha, approval_id
})
  Returns: {deployment_id, status, url, handoff_ref}
```

Studio verifies:
- `approval_id` is valid and matches `plan_id`
- `pr_merge_sha` is a real merge commit from the expected PR
- Validators passed for that exact SHA
- Budget not exceeded

Then Studio provisions Neon production DB, deploys to Fly, runs health check, records everything.

```
studio.handoff.get({deployment_id})
  Returns: {url, source_repo, readme, cost_breakdown, operator}
```

### 3.6 State queries

```
studio.project.state({intent_id})
  Returns: full state (intent, plan, approvals, skills used,
           validations, PR, deployment, cost, timeline)
```

This is what the agent calls when resuming in a new session. "Where were we?"

```
studio.audit.stream({intent_id, since?})
  Returns: stream of audit events (read-only)
```

For the user to inspect what happened.

---

## 4. The Skill Format

A skill is a `SKILL.md` file plus a `meta.json` in a directory under `~/studio-skills/`.

```
~/studio-skills/
  intent.extract/
    SKILL.md
    meta.json
    examples/
      lead-qualification.md
      customer-onboarding.md
  plan.draft/
    SKILL.md
    meta.json
  miniapp.implement.command/
    SKILL.md
    meta.json
```

**`meta.json` structure:**

```json
{
  "name": "miniapp.implement.command",
  "version": "1.0.0",
  "phase": "implement",
  "placement": "sprite",
  "budget_cents_max": 300,
  "inputs_schema": {
    "plan_id": {"type": "string", "required": true},
    "intent_ir": {"type": "object", "required": true},
    "target_files": {"type": "array", "items": "string"}
  },
  "outputs_schema": {
    "source_path": {"type": "string"},
    "files_changed": {"type": "array", "items": "string"},
    "source_hash": {"type": "string"}
  },
  "required_validators": ["build", "admission", "kerneltest", "isolation"],
  "allowed_tools": [
    "studio.framework.get",
    "studio.skill.get",
    "studio.code.register",
    "studio.validate.run",
    "studio.validate.details"
  ]
}
```

**`SKILL.md` structure:**

A skill procedure has a consistent shape:

```markdown
# miniapp.implement.command@1.0.0

## Purpose
Implement the command handler for a Class A Miniapp.

## When to use
After `miniapp.scaffold` has produced a skeleton and plan is approved.

## What you must produce
A `handler.go` that:
- Uses `miniapp.Command[Input, Output]` from API v3
- Declares a `LogicalKey`
- Enforces tenant context
- Does NOT use `Effect`, `Wait`, or `Sleep`
- Has corresponding `handler_test.go`

## Constraints
- Do NOT modify files outside `miniapp/`
- Do NOT import anything outside stdlib and `github.com/PithomLabs/miniapp-sdk`
- The handler must be deterministic (no `time.Now`, no `rand`)
- Use `ctx.DB()` for writes; do NOT open raw DB connections

## Validators that must pass
- `build` — `go build ./...`
- `admission` — v3 API validation
- `kerneltest` — Kernel conformance
- `isolation` — cross-tenant probe

## Example
See `examples/estimate-create.md` for a full worked example.

## What to do next
Call `studio.validate.run` with the checks above. If any fail, call
`studio.validate.details` for specifics and iterate. Do not call
`studio.pr.prepare` until all validators pass.
```

The skill procedure is the "rails." The agent reads it, follows it, and produces output that will pass the validators. If the agent deviates, the validators catch it.

---

## 5. What Studio Actually Prevents

The guardrails are concrete. Studio rejects:

| Violation | Where it's caught |
|---|---|
| Submission without `skill_used` | Every submit tool requires it; rejects if absent or unknown |
| Unknown skill version | `skill.get` and submit tools reject versions not in `~/studio-skills/` |
| Skill version mismatch | Studio checks the version reference against the skill repo |
| Plan referencing unknown skills | `plan.submit` rejects skill_dag referencing non-existent skills |
| Plan missing required validators | `plan.submit` requires validators per class |
| Plan exceeding budget | `plan.submit` checks `budget_cents` against intent budget |
| Code outside declared workdir | `code.register` validates path |
| Code with disallowed imports | `code.register` parses imports; rejects anything outside allowlist |
| Code using `Effect` in Query | `validate.run` admission check |
| Code using `Wait`/`Sleep` in Class A/B | `validate.run` admission check |
| Code with nondeterministic sites | `validate.run` admission check |
| Validation failure claimed as pass | Studio runs validators itself; the agent cannot self-report |
| Approval without out-of-band click | `approval.check` requires the user's approval URL click |
| Deploy without valid approval | `deploy.request` verifies `approval_id` |
| Deploy of unmerged commit | `deploy.request` verifies `pr_merge_sha` from real PR |
| Deploy of unvalidated commit | `deploy.request` verifies validators passed for that SHA |
| Credential exposure | Studio never sends GitHub/Neon/Fly tokens to agent |
| Budget overrun | Studio tracks cost per call; rejects when exceeded |
| Cross-tenant access | Validator runs isolation probe; deploy refuses if it fails |

The agent operates within these bounds. It cannot produce something that Studio refuses to accept.

---

## 6. PostgreSQL Schema (Orchestration Store)

Local Docker PostgreSQL. The same schema promotes to Neon for production.

```sql
-- Core state
CREATE TABLE intents (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    text            text NOT NULL,
    structured_ir   jsonb NOT NULL,
    user_id         text NOT NULL,
    budget_cents    int NOT NULL,
    state           text NOT NULL DEFAULT 'INTENT_FROZEN',
    skill_name      text NOT NULL,           -- "intent.extract"
    skill_version   text NOT NULL,           -- "1.0.0"
    skill_fingerprint text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE plans (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    plan_json       jsonb NOT NULL,
    skill_dag       jsonb NOT NULL,
    plan_hash       text NOT NULL,
    summary_text    text NOT NULL,
    skill_name      text NOT NULL,           -- "plan.draft"
    skill_version   text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE approvals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id         uuid NOT NULL REFERENCES plans(id),
    approval_type   text NOT NULL,           -- "intent" | "permissions"
    subject_digest  text NOT NULL,
    approved        bool NOT NULL,
    approved_by     text,
    approved_at     timestamptz,
    requested_at    timestamptz NOT NULL DEFAULT now()
);

-- Code and validation
CREATE TABLE code_registrations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    source_path     text NOT NULL,
    source_hash     text NOT NULL,           -- Merkle hash
    files_count     int NOT NULL,
    structure_valid bool NOT NULL,
    skill_name      text NOT NULL,
    skill_version   text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE validation_runs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    source_hash     text NOT NULL,
    results         jsonb NOT NULL,          -- [{check, passed, evidence_ref}]
    all_passed      bool NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- PR and deploy
CREATE TABLE prs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    plan_id         uuid NOT NULL REFERENCES plans(id),
    validation_run_id uuid NOT NULL REFERENCES validation_runs(id),
    pr_url          text NOT NULL,
    pr_number       int NOT NULL,
    head_sha        text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE deployments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    plan_id         uuid NOT NULL REFERENCES plans(id),
    approval_id     uuid NOT NULL REFERENCES approvals(id),
    pr_merge_sha    text NOT NULL,
    neon_branch_id  text,
    fly_machine_id  text,
    url             text,
    health_status   text NOT NULL,
    deployed_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE handoffs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id   uuid NOT NULL REFERENCES deployments(id),
    packet_json     jsonb NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- Cost and audit
CREATE TABLE costs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    category        text NOT NULL,           -- "agent_tokens", "fly_compute"
    amount_cents    int NOT NULL,
    recorded_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_events (
    id              bigserial PRIMARY KEY,
    intent_id       uuid REFERENCES intents(id),
    event_type      text NOT NULL,
    actor           text NOT NULL,
    details_json    jsonb,
    created_at      timestamptz NOT NULL DEFAULT now()
);
```

Every MCP call is a row or a set of rows. The state is fully reconstructable.

---

## 7. The Approval Flow (Why It's Out-of-Band)

This is the single most important security design. Let me be precise about it.

**The problem:** If `studio.approval.record({plan_id, user_approved: true})` exists, the agent can call it after telling the user a benign summary — but actually submitting a plan with different permissions. The user thinks they approved X; the plan is Y.

**The solution:** Studio never accepts the agent's assertion of approval. Instead:

1. Agent calls `studio.approval.request({plan_id, approval_type})`.
2. Studio returns `{approval_url: "http://localhost:8432/approve/xyz"}`.
3. Agent tells the user: "Please open http://localhost:8432/approve/xyz and approve."
4. User opens the URL. Studio serves a page that shows the **Studio-rendered summary** (never agent prose), the actual permissions requested, the actual budget, the actual validators required.
5. User clicks Approve.
6. Studio records the approval with `approved_by: <OS user or configured identity>`, `subject_digest: hash of what was displayed`.
7. Agent calls `studio.approval.check({approval_id})` and gets `{approved: true, approved_by, approved_at, subject_digest}`.

**Why this is secure:**

- The agent cannot click the button.
- The agent cannot alter the displayed content — Studio renders it from PostgreSQL state.
- The agent cannot forge `approved_by` — Studio reads it from the local session.
- If the agent submits a different plan than what was shown, `subject_digest` won't match on `deploy.request`.

For the MVP, this is a localhost web page. In production, this becomes a real Studio web UI or a signed email link.

**For headless/automated use cases:** Studio will also support `studio setup --pre-approve "<plan_hash>"` for CI use cases where a human has pre-approved offline. This is opt-in, not the default.

---

## 8. Day-One User Workflow (Concrete)

The MVP user experience, step by step:

```
$ studio setup
[Studio] Initializing...
[Studio] ✓ Docker detected
[Studio] ✓ Local PostgreSQL started on port 8432
[Studio] ✓ Migrations applied
[Studio] ✓ Skill repository cloned to ~/studio-skills/
[Studio] MCP server ready. Add this to your coding agent config:

  # Claude Code: ~/.config/claude/mcp.json
  {
    "mcpServers": {
      "studio": {
        "command": "studio",
        "args": ["mcp"],
        "env": {"STUDIO_HOME": "~/.studio"}
      }
    }
  }

[Studio] Then open Claude Code and start building.

$ # user opens Claude Code

> Build me a document summarizer that takes a text file and returns a summary

Claude Code: I'll work with Studio to build this.

[Claude Code calls studio.framework.get]
[Claude Code calls studio.skill.list]
[Claude Code calls studio.skill.get("intent.extract@1.0.0")]
[Claude Code reads the procedure]

Claude Code: I need to know a few things:
1. Where do documents come from? (file upload, email, API?)
2. What's the expected output format? (plain text, structured?)
3. What LLM provider should I use?

> File upload, plain text output, use OpenAI.

[Claude Code calls studio.intent.submit with structured IR]
[Studio: persists intent, returns intent_id]

[Claude Code calls studio.skill.get("plan.draft@1.0.0")]
[Claude Code produces plan + skill DAG]
[Claude Code calls studio.plan.submit]

[Studio: validates plan, renders summary, returns plan_id]

Claude Code: Here's what I'll build:

  **Document Summarizer**
  - A Class A Miniapp that accepts text documents via HTTP POST
  - Uses OpenAI's API to summarize
  - Returns the summary as plain text
  - Requires permission: `document.summarize`
  - Estimated cost: $0.50
  - Validators: build, admission, kerneltest, isolation

  Approve? Open http://localhost:8432/approve/abc123

> [user opens URL, sees summary, clicks Approve]

[Claude Code calls studio.approval.check({approval_id})]
[Studio: returns approved: true, approved_by: <user>]

[Claude Code calls studio.skill.get("miniapp.scaffold@1.0.0")]
[Claude Code scaffolds project at ~/studio-projects/doc-summarizer/]
[Claude Code calls studio.code.register]

[Claude Code calls studio.skill.get("miniapp.implement.command@1.0.0")]
[Claude Code implements handler]
[Claude Code writes tests]
[Claude Code calls studio.code.register]

[Claude Code calls studio.validate.run]

[Studio: runs build, admission, kerneltest, isolation]
[Studio: all passed, returns run_id]

[Claude Code calls studio.pr.prepare]
[Studio: opens PR on GitHub]

Claude Code: Implementation ready. PR: https://github.com/you/doc-summarizer/pull/1
Merge the PR when ready.

> [user merges PR on GitHub]

[Claude Code calls studio.deploy.request]

[Studio: verifies approval, verifies merge SHA, provisions Neon, deploys to Fly]
[Studio: health check passed, returns deployment_id + URL]

Claude Code: Done. Your document summarizer is live at:
  https://doc-summarizer.fly.dev
  
  Source: https://github.com/you/doc-summarizer
  Cost: $0.87 (agent $0.62, Fly $0.25)
  Operator: you@example.com
```

That is the entire MVP experience. It works because Studio's guardrails catch everything the agent might get wrong, and every step is durable in PostgreSQL.

---

## 9. Phased Implementation Plan

### Phase 0 — Foundation (contracts, schema, MCP skeleton)

**Goal:** Studio exists as a Go binary that runs `studio mcp`, speaks MCP over stdio, connects to local PostgreSQL, and answers `studio.framework.get`.

**Deliverables:**

- ADRs recorded:
  - ADR-AGENT-DRIVEN: the agent is the user's chosen agent; Studio is the framework the agent consults; Studio never invokes the agent
  - ADR-OUT-OF-BAND-APPROVAL: approval requires user click on Studio-served URL; agent cannot self-assert
  - ADR-SKILL-MANDATORY: every submission declares `skill_used`; Studio rejects unknown/unpinned skills
  - ADR-LOCAL-DOCKER-NEON-PROMOTION: local Docker PostgreSQL is the development store; Neon is the production store; promotion is one-way, idempotent (see §11 alignment note)
- PostgreSQL schema deployed via versioned migrations
- `studio setup` CLI: boots Docker PostgreSQL, runs migrations, clones skill repo, prints MCP config
- MCP server skeleton: `studio mcp` command, stdio transport, structured logging
- Skill repo scaffold: `SKILL.md` + `meta.json` format, first two skills stubbed (`intent.extract@1.0.0`, `plan.draft@1.0.0`)
- `studio.framework.get`, `studio.skill.list`, `studio.skill.get` implemented
- `studio.project.state` implemented (reads from PostgreSQL)

**Exit criteria:**

- `studio setup` runs clean on macOS + Linux
- Claude Code (or OpenCode) connects to Studio's MCP server and successfully calls `studio.framework.get`
- `studio.skill.get("intent.extract")` returns the skill's procedure, schema, validators
- Restarting Studio preserves all state (Prove: kill and restart; state readable)
- ADRs are recorded

**Dependencies:** v0.1.0 frozen Kernel/T1 modules published.

---

### Phase 1 — Intent and plan flow with out-of-band approval

**Goal:** The agent can submit intent, get a plan, request approval, and check approval status — all durable in PostgreSQL.

**Deliverables:**

- `studio.intent.submit` (validates + persists)
- `studio.plan.submit` (validates + persists + renders summary)
- `studio.plan.summary`
- `studio.approval.request` (returns localhost URL, serves minimal approval page)
- `studio.approval.check`
- Skills: `intent.extract@1.0.0` and `plan.draft@1.0.0` fully implemented with real procedures
- Validators: plan_schema (checks plan_json structure), skill_dag_validity (checks all skills exist and no cycles)

**Exit criteria:**

- A full round-trip: user types intent → agent submits intent → agent produces plan → agent submits plan → Studio returns summary → agent shows approval URL → user clicks → Studio records approval → agent checks status
- Approval cannot be forged: agent calling `approval.check` without a user click returns `approved: false`
- Restarting Studio mid-flow preserves intent, plan, approval state
- Same intent twice produces semantically similar (not necessarily identical) plans

**Dependencies:** Phase 0

---

### Phase 2 — Code registration and validation

**Goal:** The agent can register code, run validators, and iterate on failures.

**Deliverables:**

- `studio.code.register` (reads path, validates structure, computes Merkle hash)
- `studio.validate.run` (runs build, admission, kerneltest, isolation; each is a Studio-owned Go implementation)
- `studio.validate.details` (returns failure specifics)
- Skills: `miniapp.scaffold@1.0.0`, `miniapp.implement.query@1.0.0`, `miniapp.implement.command@1.0.0`, `miniapp.test.author@1.0.0`
- Miniapp template for Class A (pre-written, extended by agent)
- Isolation probe: two tenants, cross-tenant access returns 403

**Exit criteria:**

- `code.register` rejects code outside the workdir, code with disallowed imports, code missing `main.go`
- `validate.run` correctly identifies: build failures, v3 admission failures, kerneltest failures, isolation failures
- Agent iterates 3+ times on a deliberately broken implementation and eventually passes
- Validation evidence is durable (same validation re-queryable after restart)

**Dependencies:** Phase 1

---

### Phase 3 — PR and deploy

**Goal:** The full MVP path: PR opened by Studio, user merges, Studio deploys.

**Deliverables:**

- `studio.pr.prepare` (verifies source_hash matches validation evidence, opens PR via GitHub)
- `studio.deploy.request` (verifies approval, verifies merge SHA, provisions Neon, deploys to Fly)
- `studio.handoff.get`
- Skill: `pr.prepare@1.0.0`
- GitHub token, Neon API key, Fly token in `~/.studio/config`
- Neon project/branch provisioning logic
- Fly Machine deployment logic
- Health check logic
- Handoff packet generation

**Exit criteria:**

- Full end-to-end: user intent → working Miniapp URL
- Deploy fails cleanly on: invalid approval, unmerged SHA, unvalidated SHA, budget exceeded
- Cross-tenant probe passes before deploy
- Deployment evidence is durable (URL, SHA, Neon branch, health status all recorded)
- Handoff packet is complete

**Dependencies:** Phase 2

---

### Phase 4 — Golden path with a real agent (Claude Code)

**Goal:** Prove the full loop with a real coding agent on a real machine.

**Deliverables:**

- Test suite that walks Claude Code through the full golden path (two intents: document summarizer, Slack notifier)
- Claude Code MCP configuration documented
- Multiple harness compatibility verified (at minimum: Claude Code and one of {OpenCode, Codex, Hermes})

**Exit criteria:**

- Claude Code completes the full loop for both golden intents
- A second harness completes at least one golden intent
- Time from intent to working URL is measured and documented
- Cost per intent is measured and within budget
- All state is in PostgreSQL (verified by reading directly)

**Dependencies:** Phase 3

---

### Phase 5 — Security hardening (adversarial gate)

**Goal:** Prove the guardrails actually work under adversarial conditions.

**Deliverables:**

- Red-team suite covering:
  - Agent claims approval without click (must fail)
  - Agent submits plan with different permissions than what was shown (must fail via subject_digest mismatch)
  - Agent submits code with `Effect` in Query (must fail at admission)
  - Agent submits code with `Wait` in Class B (must fail)
  - Agent imports disallowed packages (must fail at code.register)
  - Agent calls `deploy.request` with unmerged SHA (must fail)
  - Agent calls `deploy.request` with validation run for different SHA (must fail)
  - Agent exceeds budget (must fail)
  - Agent reads cross-tenant data (must fail isolation probe)
  - Agent tries to obtain GitHub/Neon/Fly tokens (must not be exposed in any tool response)
- Fix all vulnerabilities found
- Document the residual risk register

**Exit criteria:**

- All adversarial cases correctly rejected
- No credential exposure in MCP traffic, logs, or DB
- Approval flow proven tamper-resistant
- Budget enforcement proven to be pre-check, not post-check

**Dependencies:** Phase 4

---

### Phase 6 — Class B support

**Goal:** Extend the golden path to a Class B (Job) Miniapp.

**Deliverables:**

- Miniapp template for Class B
- Skill: `miniapp.implement.job@1.0.0`
- Admission extension: Class B allows `Effect`, allows async
- Validator: crash-recovery probe for Job
- Isolation extension for Job context

**Exit criteria:**

- A Class B Miniapp (e.g., "notify me when file uploaded") completes the full loop
- Crash-recovery probe passes: kill the Job mid-execution, restart, verify no duplicate effects

**Dependencies:** Phase 5

---

### Phase 7 — Class C, Class D, and maintenance (gated)

**Goal:** Full class coverage and lifecycle maintenance. **This phase is gated by SG-1, OD-1, OD-2 as specified in `vision2.1.md` §19.**

**Deliverables (when gates resolved):**

- Class C skill + template + validators
- Class D skill + template + validators (depends on OD-1, OD-2)
- Maintenance loop: `studio.maintain.run`, `studio.maintain.diagnose`, `studio.maintain.fix`
- Skills: `ops.diagnose@1.0.0`, `ops.fix.propose@1.0.0`

**Exit criteria:** Per `vision2.1.md` §13 Phase 6–7.

**Dependencies:** Phase 6, OD-1, OD-2

---

### Phase 8 — Multi-tenant, second harness, external MCP

Deferred. Requires Phase 7 to be stable and a concrete user requirement for multi-tenancy.

---

## 10. What's in MVP vs Deferred

| Capability | MVP | Phase |
|---|---|---|
| Studio MCP server (stdio) | ✅ | 0 |
| Local Docker PostgreSQL | ✅ | 0 |
| Skill repo (Git-based) | ✅ | 0 |
| `framework.get`, `skill.list`, `skill.get` | ✅ | 0 |
| `intent.submit`, `plan.submit` | ✅ | 1 |
| Out-of-band approval | ✅ | 1 |
| `code.register`, `validate.run` | ✅ | 2 |
| `pr.prepare`, `deploy.request`, `handoff.get` | ✅ | 3 |
| Real agent end-to-end | ✅ | 4 |
| Adversarial security gate | ✅ | 5 |
| Class A Miniapp | ✅ | 2 |
| Class B Miniapp | ✅ | 6 |
| Class C Miniapp | ❌ | 7 (gated) |
| Class D Miniapp | ❌ | 7 (gated) |
| Maintenance loop | ❌ | 7 |
| Multi-tenant | ❌ | 8 |
| Second harness | Partial (verified in Phase 4) | 8 (full support) |
| Studio CLI as primary interface | ❌ | Never — CLI is setup/inspection only |
| Studio-invoked skills (conductor model) | ❌ | Never — agent drives |
| Remote MCP / external clients | ❌ | 8+ |
| Fly Sprites for agent code execution | ❌ | Phase 6+ |
| Connector Companion | ❌ | Phase 7+ |

---

## 11. Alignment Note: Local PostgreSQL vs Neon

The requirement "all orchestration state in Neon PostgreSQL" and "local-first" are in tension for the local development phase. The resolution I propose:

- **Development default: Docker PostgreSQL.** Same schema, same migrations, same PostgreSQL version. Fully offline. Survives restarts via named volume. Fast (sub-millisecond latency).
- **Production: Neon PostgreSQL.** Same schema, same migrations. Geographically durable. Backed up.
- **Promotion is explicit.** `studio promote <intent-id>` exports the local state, applies migrations to Neon, imports idempotently, verifies. After promotion, the project is authoritative in Neon.
- **Not silently bidirectional.** No risk of two writers competing. The user runs promotion as a deliberate action.
- **Same MCP server works with both.** Studio reads `DATABASE_URL` from `~/.studio/config`. Local dev uses the Docker URL; production uses the Neon URL. The agent never knows or cares.

This satisfies:
- **Requirement 2 ("all state in PostgreSQL")** — the state is always in PostgreSQL; Neon is the production instance.
- **Requirement 1 ("local-first")** — local dev works offline against Docker.

**If you meant "always Neon, even for local dev,"** that changes the architecture: every MCP call would pay ~150ms latency to Neon, and offline development would not work. Tell me if this is your intent, and I'll revise.

---

## 12. The One-Sentence Summary

**Studio is a local MCP server that runs alongside Docker PostgreSQL and provides the framework (contract, templates, skills, validators, approval gates, credential custody, deploy authority) that a user's coding agent consults; the agent drives the conversation, Studio enforces the guardrails, every MCP call is a PostgreSQL write, and the user's intent becomes working software through bounded, verifiable steps.**

The workflow: user opens their agent → states intent → agent consults Studio's framework → agent produces plan → user approves out-of-band → agent implements against the v3 API contract → Studio validates → agent opens PR → user merges → Studio deploys the merged SHA → user gets a working Miniapp.

The guardrails: agent cannot fake approval, cannot exceed scope, cannot expose credentials, cannot skip validators, cannot deploy unmerged or unvalidated code.

The state: every step in PostgreSQL, local Docker for development, Neon for production, one-way promotion between them.

That is what I will build against.




## Z

Got it. And this correction matters — it flips the primacy of my earlier model, so let me restate it cleanly to prove I have it.

## What changed vs. my previous model

My earlier framing had the **Studio engine as the orchestrator** driving the agent harness. Your expectation makes the **coding agent the primary actor**, and Studio the framework it operates inside. That's a different topology:

| Role | Your model |
|---|---|
| **You** | Open a coding agent, state intent, grant approvals |
| **Coding agent** | The brain and the driver — does the actual implementing |
| **Studio** | The entire framework around it: skills, miniapp contracts, MCP state surface, guardrails |
| **Neon** | The state plane every MCP query reads from and every action journals to |

So Studio is **not** a separate driver process wrapping the agent's loop. Studio is **the rails**: it defines what skills exist, what a valid miniapp is, what state says, and what the agent may not do without a gate.

## The corrected flow

```
You open the coding agent
   │   "build me a scraper that watches X"
   ▼
Coding agent (the driver)
   │   MCP →  query project state & metadata (Neon: intents, runs,
   │          events, invocations, approvals, deployments)
   │   Skills →  fetch, parse, generate Go, build, test (the sanctioned hands)
   │   Framework →  miniapp contract: manifest, build, tests — non-negotiable shape
   ▼
Artifact → verify against concept of done
   ▼
Human approval gate
   ▼
Deploy (structurally impossible without the approvals row)
```

## What "off the rails" concretely means — the guardrails

1. **Skills are the sanctioned capabilities.** The agent works through declared skills, not freehand; every invocation journaled to Neon.
2. **The miniapp contract is enforced, not advisory.** Output must satisfy the framework's manifest/build/test shape — code that doesn't compile and pass tests is not "done," whatever the agent claims.
3. **Concept of done up front.** Declared before implementation, verified before anything ships.
4. **Side effects are gated.** Anything beyond local, reversible work requires approval state to permit it.
5. **Everything is journaled append-only.** Every thought, query, invocation, result lands in Neon — audit is by construction.
6. **The agent cannot self-approve or self-deploy.** The gate is attributable to you, not to the agent.

## One mechanics decision I'm making unless you object

With this topology, the four-verb CLI mostly dissolves: `status` becomes an MCP query the agent answers from Neon, and skill invocation stays MCP-native. The one piece I'll keep **outside** the agent's discretion is the approval — mechanically it can be exercised through the agent when you say "approve," but the approvals row must record a human decision, not an agent conclusion. That's guardrail #6 made literal.

Net: **user states intent → coding agent implements → Studio constrains and remembers → Neon guarantees nothing is lost.** Aligned. When you're ready, Phase 0 adjusts to this: the first build artifact is the Studio framework skeleton + MCP state surface over Neon, with the crash-resume proof as the litmus test.

