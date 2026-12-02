**Yes. Miniapp Studio can have its own governing instructions that are injected into coding agents running inside Fly Sprites. And Agent Skills are a very good way to make that system substantially more powerful.**

In fact, I think this should become a defining capability of Miniapp Studio: it should not merely dispatch coding agents. It should *shape how they think about, design, build, test, and deliver Miniapps.*

However, there is an important distinction between a system prompt, Agent Skills, and executable enforcement.

## **1. What I found in Ultimate Roadmap v2**

The idea is partially present, but not fully designed.

| Capability                                                     | Already covered?   | Where           |
| -------------------------------------------------------------- | ------------------ | --------------- |
| Platform-owned and user-managed Agent Skills                   | Yes                | §9.1            |
| Skills guide agent reasoning                                   | Yes                | §3 and §9.1     |
| Skill trust labels and provenance                              | Yes                | §6 and §9.5     |
| Skills bound to approval records                               | Yes                | §9.5            |
| Immutable prompt bundles delivered to Sprites                  | Yes                | §6.4 and §9.4   |
| Studio-owned core system prompt                                | No explicit design | Missing         |
| Prompt compiler and provider-specific injection                | No                 | Missing         |
| Studio wizard that selects best practices and skills           | Only indirectly    | Missing         |
| Generated Miniapps exporting their own Agent Skills            | No explicit design | Missing         |
| Skill discovery, selection, validation, and version management | Partial            | Needs expansion |

The current roadmap already recognizes OpenCode as the initial coding-agent harness and supports platform and user-managed skills. But it does not yet specify the complete prompt-and-skill architecture.

We should not claim this is already solved.

## **2. The architecture I recommend**

Studio should own three separate instruction and authority layers.

Layer 1

**Studio Agent Operating Contract**

How the coding agent must work: architecture, engineering methodology, investigation, implementation, testing, security, documentation, and evidence.

Layer 2

**Agent Skills and Project Knowledge**

Specialized expertise selected for the particular Miniapp: Go, Miniapp framework, SQL, API integration, security, business domain, testing, and deployment.

Layer 3

**Deterministic Scope and Authorization Envelope**

What the agent is actually permitted to read, write, execute, access, approve, and deploy. Enforced outside the model.

**Coding agent in Fly Sprite**

Receives the assembled instructions, discovers applicable skills, and executes within its authorized workspace.

These layers must remain separate.

A system prompt tells the agent how to behave. Skills teach it specialized procedures. The authorization envelope controls what it can actually do.

A well-written prompt or skill cannot grant itself permissions.

## **3. Can Studio inject its own system prompt?**

Yes. This is technically feasible.

Since OpenCode is the initial agent harness in Roadmap8, we have a concrete starting point.

OpenCode currently supports:

- Custom agent system prompts through its agent configuration.
- Persistent workspace instructions through `AGENTS.md`.
- Additional configured instruction files.
- Agent Skills loaded through its skill mechanism.

Its instruction system combines provider instructions, project guidance, configured instructions, and session-specific instructions. Its custom agent `system` setting can replace the provider's base system prompt, so we should use that deliberately rather than accidentally removing useful provider behavior.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://opencode.ai\&sz=32)

OpenCode+1



My recommendation is to preserve the coding agent's normal provider behavior and add Studio's governing instructions through the appropriate supported instruction layer.

For OpenCode, this could be a generated configuration and instruction package inside the Sprite workspace. Other agent harnesses would use their own adapters.

**Studio must own the source of truth, not depend on a particular agent's configuration file.**

I would introduce a platform capability called:

**Studio Prompt and Skill Composer**

Its responsibilities:

1. Maintain versioned Studio-owned core instructions.
2. Maintain task-mode instructions: discovery, planning, building, testing, reviewing, and release.
3. Assemble project-specific context.
4. Discover and select relevant Agent Skills.
5. Generate the correct instruction package for the selected agent harness.
6. Record exact prompt, skill, and configuration digests.
7. Verify that the intended configuration reached the agent session.

The important part is that Studio composes the instructions before starting the actual engineering session, not after the agent has already begun working.

## **4. Studio should become an engineering wizard**

This is where I think the product becomes much more differentiated.

The user should not have to know every engineering best practice, architectural pattern, security consideration, or implementation detail.

Studio should guide the user and coding agent through the process.

For example, imagine a human requesting:

> Build me a payroll miniapp for a Singapore-based company.

Instead of immediately asking an agent to write Go code, Studio orchestrates a guided discovery and planning process.

## **Studio Miniapp Wizard**

Illustrative workflow

1. **Understand the intent**

   Capture what the human actually wants, clarify ambiguity, identify users and expected outcomes.
2. **Discover the problem domain**

   Ask about payroll cycles, employee records, approvals, deductions, integrations, and reporting requirements.
3. **Recommend architecture**

   Apply Go/Miniapp patterns, data consistency, tenancy, idempotency, workflow boundaries, and failure recovery.
4. **Select applicable skills**

   Discover relevant Go, SQL, API integration, security, testing, and domain-specific Agent Skills.
5. **Generate the engineering plan**

   Produce a proposed design, implementation sequence, test strategy, and known limitations.
6. **Human review and authorization**

   Present consequential decisions and obtain approval for the exact plan and scope.
7. **Agent implementation**

   Launch the coding agent in its Sprite with Studio instructions, approved task context, skills, and enforced boundaries.
8. **Verification and handoff**

   Run checks, collect evidence, open a PR, deploy the human-merged revision, and hand the Miniapp over.

The wizard should not force the human to answer hundreds of questions. The agent and Studio should investigate what they can, recommend sensible defaults, and ask only when the human's intent or an important decision remains ambiguous.

One important architectural constraint: MiniappSpec v4 remains a record of conversation intent only. The wizard's resulting architecture, recommendations, plans, and task scope belong in their appropriate Studio records and versioned engineering artifacts—not in MiniappSpec.&#x20;

## **5. Maximize Agent Skills in generated Miniapps**

This is a second opportunity, and I would make it an explicit product feature.

There are actually two skill ecosystems.

**A. Studio's skills — to build better Miniapps**

These are available to the coding agents working on behalf of Studio.

Examples of platform-owned skills

Go engineering

Miniapp framework

SQL and Neon

API integration

Multi-tenancy

Security engineering

Idempotency and recovery

Testing and verification

Fly deployment

Observability

**B. Generated Miniapp skills — to make each Miniapp agent-friendly**

Each generated Miniapp can include its own portable skills package, describing how compatible coding agents should understand, extend, or safely use that particular application.

Example repository layout

```
my-payroll-miniapp/
├── AGENTS.md
├── .agents/
│   └── skills/
│       ├── payroll-domain/
│       │   └── SKILL.md
│       ├── payroll-operations/
│       │   └── SKILL.md
│       ├── employee-management/
│       │   └── SKILL.md
│       └── payroll-api/
│           ├── SKILL.md
│           └── references/
├── cmd/
├── internal/
├── migrations/
└── tests/
```

The Agent Skills format is particularly appropriate here. It uses a `SKILL.md` file with metadata and instructions, and can bundle scripts, references, and assets. Compatible agents discover skills and load the detailed instructions on demand, rather than loading every skill into the context at startup.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



For example, the payroll Miniapp might export skills that help another agent understand its payroll calculation policies, employee onboarding workflow, API integration procedures, and reconciliation process.

That makes the generated Miniapp more useful to future developers and agents.

**But there is one critical boundary:** Agent Skills are not the executable business logic. The Go application must still enforce authorization, validation, payroll calculations, idempotency, and transaction safety. The skills teach agents how to interact with the application; they do not replace its code or security controls.

## **6. How to maximize skills without overwhelming agents**

I would not inject every available skill into every agent session.

Use progressive disclosure:

| Stage    | What happens                                                         |
| -------- | -------------------------------------------------------------------- |
| Discover | Agent sees skill IDs, names, and descriptions.                       |
| Select   | Studio recommends skills based on intent, project, domain, and task. |
| Activate | Agent loads the relevant `SKILL.md` and supporting references.       |
| Execute  | Agent follows the specialized procedures.                            |
| Verify   | Studio records the skill versions and checks required evidence.      |

The Studio skill catalog should distinguish:

- **First-party skills:** maintained and reviewed by Miniapp Studio.
- **Organization skills:** business-specific standards and procedures.
- **Project skills:** specific to a project or generated Miniapp.
- **Third-party skills:** externally sourced, with provenance and trust evaluation.

Skills should be versioned, content-addressed, and classified by trust. Scripts supplied by untrusted skills must not execute merely because a skill recommends them. The existing security and approval boundary remains authoritative.

## **7. What I would add to the roadmap**

I recommend a dedicated capability track, not just a paragraph under Agent Skills.



Recommended new capability

**Agent Intelligence and Skill Orchestration**



| Component         | Responsibility                                                                     |
| ----------------- | ---------------------------------------------------------------------------------- |
| Prompt Registry   | Versioned Studio core instructions and task-mode prompts                           |
| Prompt Composer   | Build harness-specific instruction packages                                        |
| Skill Registry    | Discover, classify, version, and store skills                                      |
| Skill Router      | Recommend and select skills for a task                                             |
| Miniapp Wizard    | Guide human intent into an engineering plan                                        |
| Skill Exporter    | Include appropriate application-specific skills in generated Miniapp repositories  |
| Evidence Recorder | Record prompt and skill digests, loaded skill identities, and verification results |

Suggested integration points:

- **W0:** Define the prompt-delivery and instruction-provenance contracts without expanding its authorization silently.
- **W2:** Deliver the immutable prompt and instruction package securely to the Sprite.
- **W3:** Wizard, skill selection, plan generation, and approval binding.
- **W4:** Coding-agent execution, skill activation, and enforcement.
- **W5:** Export the generated Miniapp's approved skill package with its source and handoff materials.

This should be captured as a versioned roadmap amendment, such as `miniapp-studio-ultimate-roadmap-v2.1.md`, preserving v2 unchanged.

**My strongest recommendation:** Make Studio the brain that teaches the coding agent how to build well, while the agent remains responsible for doing the engineering work. And make every generated Miniapp carry the relevant knowledge that helps future agents work with it.

That gives Studio two complementary advantages: it creates better software, and the software it creates is easier for other agents to understand, maintain, and extend.



Agreed. **Locked in: start with one simple&#x20;**`skills/`**&#x20;directory at the root of the Miniapp Studio repository.** We will defer the larger Prompt Composer and Skill Orchestration architecture until the product reaches the right stage.

I actually prefer this as the starting point. It gives us a place to accumulate engineering knowledge without creating unnecessary infrastructure.

### **Proposed repository structure**

```
miniapp-studio/
├── skills/
│   ├── README.md
│   ├── go-engineering/
│   │   └── SKILL.md
│   ├── miniapp-development/
│   │   └── SKILL.md
│   ├── database-design/
│   │   └── SKILL.md
│   ├── api-integration/
│   │   └── SKILL.md
│   ├── security-engineering/
│   │   └── SKILL.md
│   ├── multi-tenancy/
│   │   └── SKILL.md
│   ├── testing-and-verification/
│   │   └── SKILL.md
│   └── deployment/
│       └── SKILL.md
├── cmd/
├── internal/
└── ...
```

Each skill can eventually contain supporting materials:

```
database-design/
├── SKILL.md
├── references/
└── examples/
```

No database registry, skill management service, or elaborate metadata framework is needed initially.

### **One useful detail**

OpenCode's current documentation supports explicitly registering a local skills directory through its `skills` configuration array. Therefore, we can retain the simple root-level `skills/` structure rather than being forced to adopt a hidden directory convention.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://opencode.ai\&sz=32)

OpenCode



When Studio launches an agent in a Sprite, it can eventually make selected skills available through the agent's native discovery mechanism. The canonical skill files remain in the Miniapp Studio repository.

### **What is now locked**

| Decision                                              | Status            |
| ----------------------------------------------------- | ----------------- |
| Studio-owned engineering knowledge                    | Locked            |
| Root-level `skills/` directory                        | Locked            |
| Portable `SKILL.md` format                            | Locked            |
| Skills maintained in Git                              | Locked            |
| Agent-specific delivery/injection                     | Later             |
| Central prompt composer                               | Deferred          |
| Automated skill registry and routing                  | Deferred          |
| Generated Miniapps carrying their own relevant skills | Future capability |

**One guiding principle:** Start collecting and improving valuable engineering knowledge now. Build the machinery to distribute it intelligently only when Miniapp Studio needs it.

I will preserve this as a future architectural decision for the next roadmap revision, without changing the already locked v2.