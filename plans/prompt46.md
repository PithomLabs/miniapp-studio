## prompt

Acknowledged. Prompt45 is closed and the factory boundary stands: no further Studio modifications for the
  Investigator.

  Standing by for the agent-driven milestone whenever you want to start it — business problem in, studio app
  workflow, independent miniapp workspace out.

give prompt for what next, Miniapp Studio should be smart enough to have a preflight check (e.g. if it involves GitHub, it should check first if the GitHub connector is set up already and once okay, it should plan, build, dry run and deploy to Sprites following the complete lifecycle then notify the user of the result, is that covered at all by Studio? That is how we are going to find out with this GitHub investigator example, I want concrete plan and action, I want result (not ceremonial planning)


## answer


You're describing the actual product experience Miniapp Studio should deliver: **an agent-driven miniapp factory, not a CLI that merely exposes lifecycle commands.**

The distinction matters. Studio should guide the coding agent from an ordinary business request to a working, independently generated application, while checking prerequisites and enforcing governance along the way.

## **1. Is this already covered?**

**Partially. The lifecycle machinery exists, but the intelligent preflight and end-to-end orchestration are not yet complete.**

| Capability                                                            | Current status                         |
| --------------------------------------------------------------------- | -------------------------------------- |
| Generate independent miniapps                                         | Implemented                            |
| Validate, test and review                                             | Implemented                            |
| Approval and deployment broker                                        | Implemented                            |
| Status, logs, stop and rollback                                       | Implemented                            |
| Generic configuration doctor                                          | Implemented for DB, LLM and Sprite     |
| Discover required connectors from a business request                  | Not established                        |
| Check existing connector availability and permissions before building | Not established as a unified preflight |
| Tell the agent exactly which prerequisites are missing                | Needs implementation                   |
| Agent-driven plan → build → fix → dry-run loop                        | Not established as one guided workflow |
| Real GitHub read execution                                            | Not yet demonstrated                   |
| Live Sprite deployment                                                | Blocked by P1-4                        |

The 14-verb lifecycle is real, but the existing POC still uses fixture-backed execution and declaration-only bundles.&#x20;

prompt41-s8-evidence.md

prompt41-s8-evidence.md



The existing doctor checks DB, LLM and Sprite surfaces, rather than providing a complete business-intent-to-connector readiness check.&#x20;

secrets.md



So there is a meaningful missing layer: **dependency discovery, preflight and agent orchestration.**

## **2. The experience we should build**

**1. Business intent**

"Build me an assistant that investigates failed GitHub Actions runs."

**2. Studio preflight**



Ready

&#x20;LLM





Ready

&#x20;GitHub Connector





Ready

&#x20;Required read permissions





Blocked

&#x20;Live Sprite deployment authorization



Identify missing prerequisites before expensive work begins.

**3. Agent-driven development**

Plan → Generate independent miniapp → Build → Validate → Fix → Test → Dry-run → Review.

**4. Governed deployment**

Approval → Package → Deploy → Run → Verify → Status → Logs.

Live mutations remain blocked until P1-4 is resolved.

**5. Business result**

Deliver the working miniapp, investigation report, test evidence, deployment status and outstanding actions to the owner.

Crucially, GitHub detection belongs to a generic connector-readiness mechanism. The Investigator remains an independent business miniapp. No GitHub investigation logic goes into Studio.

# **Prompt46 — Agent-driven Miniapp Factory and First Business Application**

This is the next milestone I recommend. It tests two things simultaneously:

1. Whether Studio is smart enough to guide a coding agent through the complete development lifecycle.
2. Whether the coding agent can actually use Studio to create an independent, useful business application.

The goal is to test the factory by manufacturing its first product—not to add the product to the factory.

# Prompt46 — Agent-driven Miniapp Factory: Preflight to Business Outcome

## Mission

Demonstrate that Miniapp Studio can act as an intelligent, agent-driven miniapp factory.

The coding agent receives a business problem in ordinary language, uses Miniapp Studio CLI as its control plane, checks dependencies and connector readiness, plans and generates an independent miniapp, develops and fixes it, validates and dry-runs it, prepares deployment, and reports the outcome to the owner.

The first business application is:

**GitHub Actions Failure Investigator**

It must be generated as an independent miniapp, outside the Miniapp Studio source tree.

This is an execution task, not a proposal-writing exercise. Inspect the existing capabilities, implement the genuinely missing generic platform functionality, execute the workflow, and produce a working result.

Do not stop after writing another plan.

---

## 1. Architectural contract

Preserve the permanent separation:

**Miniapp Studio — domain-agnostic factory**

Owns:

- Generic primitives and their registry.
- MiniappSpec and machine-readable contracts.
- Intent processing and generation.
- Dependency discovery and preflight.
- Validation, admission and testing.
- Connector readiness interfaces.
- Approval and authorization.
- Packaging and deployment.
- Execution, evidence, status and lifecycle management.

**Provider connectors — reusable integrations**

Expose authorized, scoped provider operations through generic connector interfaces and credential gateways.

They must not contain individual miniapps' business logic.

**Generated miniapps — domain-specific applications**

Own their:

- Business capabilities.
- Business workflow.
- Domain-specific prompts and interpretation.
- Data models and report formats.
- Business rules.
- Acceptance criteria and business tests.

The GitHub Actions Failure Investigator must not be implemented inside Studio core.

The existing `${input.*}` mechanism remains domain-agnostic.

Do not create a GitHub-specific primitive, built-in Investigator capability, or hardcoded GitHub execution branch in Studio.

---

## 2. First objective: implement generic dependency preflight

Determine exactly what Studio currently supports. Reuse existing functionality wherever possible.

The existing `dev doctor` and `studio app` lifecycle commands are not a substitute for an application-aware dependency preflight.

Studio must be able to inspect a business intent or proposed miniapp requirements and determine what is needed before expensive generation and development begin.

Implement the smallest generic preflight capability necessary.

Prefer an additive `studio app preflight` interface if existing contracts do not already provide this behavior.

### Preflight responsibilities

The coding agent identifies proposed dependencies from the user's business intent.

Studio deterministically checks:

**A. Model readiness**

- Is a valid default or explicitly selected model available?
- Are required credentials resolvable by the actual consumer?
- Is the model operation available?
- Are there configuration conflicts?

**B. Connector readiness**

- Is the required provider integration supported?
- Does the requested connection exist?
- Is it configured for the correct owner/tenant?
- Are the required operations available?
- Are permissions/scopes sufficient?
- Is its authentication state actually verified, or merely configured?
- Are any required capabilities missing?

For this first application, the required provider is GitHub with read-only access to workflow run metadata, jobs and logs.

Do not assume a configured connection means successful authentication.

**C. Workspace readiness**

- Is the independent miniapp workspace writable?
- Is its identity unique?
- Are required tools and configuration available?
- Can Studio safely create and manage the workspace?

**D. Runtime readiness**

- Is the intended deployment target supported?
- Is it configured?
- Can the current authorization policy permit the requested lifecycle?
- Is deployment genuinely available or blocked?

P1-4 remains unresolved. Live Sprite mutations must continue to refuse unconditionally.

### Preflight result contract

Each dependency must have an explicit machine-readable status:

- `ready`
- `missing`
- `misconfigured`
- `insufficient_permissions`
- `unverified`
- `blocked`

Every non-ready result must explain the problem and give the next appropriate action.

The business owner must receive understandable explanations.

The coding agent must receive structured remediation instructions.

Never reveal credential values, tokens or secret files.

If a connector is unavailable, report what needs connecting. Do not invent a connection, silently substitute a fake, or request secrets through prompts.

Keep provider names and operation scopes in dependency metadata, not in Studio's business-capability registry.

Add tests proving the preflight engine works for different unrelated providers and business domains.

---

## 3. Agent-driven workflow

The coding agent must use the actual Miniapp Studio CLI continuously.

It must not bypass Studio by independently implementing the complete lifecycle.

The intended workflow is:

`business intent → dependency discovery → preflight → plan → initialize → generate → develop → validate → fix → test → dry-run → review → approval → deployment readiness → result`

### Stage 1 — Receive business intent

The business problem is:

"Build an assistant that investigates failed GitHub Actions workflow runs. It should tell me what failed, which jobs and steps failed, show the relevant evidence, explain the likely cause, and recommend what I should do next."

The coding agent must treat this as a business request, not a request to modify Miniapp Studio.

### Stage 2 — Preflight

Before generation:

1. Identify the minimum required provider capabilities.
2. Invoke Studio preflight.
3. Inspect existing GitHub connector availability without exposing credentials.
4. Verify the required read-only permissions.
5. Check model and workspace readiness.
6. Check the eventual deployment target and its authorization restrictions.

If required dependencies are missing, report them clearly and stop the dependent live workflow.

Do not spend time building an application that cannot reach its required provider when the owner expects a live integration.

Fixture-backed development may proceed only as an explicitly identified alternative, not as proof that the dependency is ready.

### Stage 3 — Plan and generate

Once preflight is satisfactory:

- Produce a concise business-oriented miniapp plan in the independent workspace.
- Identify its business capability and required generic primitives.
- Initialize the workspace through Studio CLI.
- Generate the MiniappSpec using the Studio generator.
- Keep generated artifacts separate from the Studio repository.
- Validate the specification and declared dependencies.

The application identity is `github-actions-failure-investigator` or another appropriate unique name.

Do not hardcode a particular repository or workflow run.

### Stage 4 — Develop and fix

The coding agent must develop the miniapp inside its own workspace.

It must use Studio CLI repeatedly:

1. Validate.
2. Inspect structured diagnostics.
3. Correct the miniapp.
4. Validate again.
5. Test.
6. Correct failures.
7. Repeat until acceptance criteria pass.

Never fix a business application defect by adding its business logic to Studio core.

If a generic primitive is genuinely missing, add only that domain-agnostic primitive or contract extension to Studio, independently tested across at least two unrelated use cases.

If the requirement is specific to GitHub investigation, it belongs to the miniapp or provider integration boundary.

Do not introduce a general expression engine or unnecessary abstraction.

### Stage 5 — Implement the Investigator

The miniapp must:

- Retrieve workflow run metadata.
- Identify failed jobs and steps.
- Retrieve relevant logs.
- Extract supporting evidence.
- Separate observed facts from inferred causes.
- Assign appropriate confidence.
- Recommend corrective actions.
- Produce a readable business report.

Missing or inaccessible information must be clearly identified.

No fabricated evidence, unsupported certainty or silent fallback to fabricated data.

Read-only access only.

---

## 4. Testing and dry-run

Use Studio's existing testing and evidence machinery.

Create independent miniapp fixtures for:

1. Successful workflow.
2. Multiple failed jobs.
3. Failed step with meaningful logs.
4. Missing logs.
5. Inaccessible logs.
6. Malformed provider responses.
7. Credential-shaped log content.
8. Oversized responses.
9. Ambiguous failure evidence.

The generated application must produce correct expected results for these scenarios.

Distinguish fixture evidence from actual read-only provider observations.

If the GitHub connector is available and its use is separately authorized, perform an actual read-only verification and record its provenance.

Do not present fixtures as live GitHub evidence.

---

## 5. Review, approval and deployment

Exercise the existing review and approval lifecycle.

However, preserve the P1-4 prohibition:

- Live Sprite mutations remain disabled.
- Do not bypass the broker's live-mutation refusal.
- Do not treat the PTY ceremony as independent human authorization.
- Do not provision, deploy, execute, stop or roll back live Sprites.

Demonstrate the complete deployment mechanics using the local filesystem backend and SpriteDouble.

Generate a deployment-readiness report showing:

- Approved miniapp identity.
- Specification and artifact digests.
- Required runtime configuration.
- Connector dependencies.
- Deployment target.
- Authorization status.
- Exact reason live deployment is currently blocked.
- Steps remaining to enable live deployment.

The workflow must distinguish a locally rehearsed deployment from an actual Fly Sprite deployment.

---

## 6. Owner notification

At completion, Studio and the coding agent must provide a consolidated result.

The report must communicate:

- What was requested.
- What miniapp was created.
- Where its independent workspace is located.
- What dependencies were checked.
- What was ready or missing.
- What was generated.
- What passed validation and testing.
- What dry-run demonstrated.
- Whether an actual connector operation was verified.
- Whether deployment succeeded, was simulated, or was blocked.
- What the owner must do next.

Persist the result in the miniapp workspace and provide a concise terminal summary.

Do not send email, Slack messages or external notifications without an explicitly configured and authorized notification integration.

---

## 7. What may be changed in Miniapp Studio

Studio changes are permitted only for genuinely reusable, domain-agnostic capabilities required by this workflow.

Examples:

- Generic dependency declarations.
- Connector discovery and readiness checks.
- Generic preflight result contracts.
- Safe dependency-resolution mechanisms.
- Generic agent orchestration interfaces.
- Missing reusable primitives.
- Improved machine-readable remediation instructions.

Every retained Studio change must have a generic use case beyond the Investigator.

Prohibited:

- GitHub Investigator implementation in Studio.
- GitHub-specific business workflows in the interpreter.
- GitHub-specific OPS screens.
- Investigator-specific report models in Studio core.
- Hardcoded business capability branches.
- Provider credentials in agent workspaces.
- A parallel connector framework.
- A new general workflow engine.

The actual Investigator remains independently generated and managed.

---

## 8. Execution rules

This is an action-oriented task.

Do not respond with a ceremonial plan and stop.

Execute the following in order:

1. Inspect the current Studio CLI capabilities and actual dependency/connector infrastructure.
2. Identify precise gaps in the generic factory.
3. Implement the minimal generic preflight/orchestration additions genuinely required.
4. Build and test those shared capabilities.
5. Give the business intent to Studio through its CLI.
6. Use Studio CLI to generate an independent miniapp.
7. Develop and fix the miniapp in its own workspace.
8. Validate and dry-run through Studio.
9. Rehearse deployment using safe local mechanisms.
10. Produce the final business result and evidence report.

Avoid asking the owner questions already answered by the repository or configuration.

When a genuinely missing owner-supplied dependency prevents progress, report the exact missing item rather than inventing a value.

No commits or pushes. No destructive DB operations or migrations.

No live model, provider, Connector or Fly calls without the applicable owner authorization. Non-mutating live checks may be performed only within the existing conditional authorization and documented safety boundaries.

P1-4 remains a hard prohibition on all live Sprite mutations.

---

## 9. Definition of success

This milestone must prove that Miniapp Studio can:

1. Understand a business request through its agent-driven interface.
2. Determine the required dependencies.
3. Discover whether those dependencies are configured and authorized.
4. Explain missing prerequisites.
5. Plan and generate an independent miniapp.
6. Support coding-agent development and iterative correction.
7. Validate and test the application through Studio.
8. Produce trustworthy dry-run results.
9. Prepare a verifiable deployment artifact.
10. Govern and report lifecycle readiness.

The Investigator is the demonstration product, not a new Studio feature.

The decisive architectural test is whether a future invoice investigator, lead qualification assistant or employee onboarding application can use the same preflight, generation, validation, testing and lifecycle machinery without adding business-specific logic to Studio core.

## 10. Deliverables

Produce:

- A working generic preflight capability, where missing functionality is demonstrated.
- The independent GitHub Actions Failure Investigator miniapp workspace, to the extent its verified prerequisites permit.
- Required generic Studio regression tests.
- Independent miniapp acceptance tests and evidence.
- `docs/prompt46-mvp-evidence.md`.
- An owner-readable completion report.
- A precise remaining-work list for the first real Fly Sprite deployment.

Final verdicts:

**Factory capability:** What is genuinely implemented and proven?

**Business application:** What does the Investigator actually do?

**Connector readiness:** Is GitHub configured, authorized and verified?

**Deployment readiness:** What remains blocked by P1-4?

Do not claim a live miniapp when only fixtures have been tested.

**Final principle: A user describes a problem. The agent uses Studio to build the solution. Studio checks prerequisites, governs the lifecycle and reports the result. Business logic remains in the independently generated miniapp, never in the factory.**

## **My execution recommendation**

There are two outcomes worth measuring separately:

- **Factory success:** The coding agent can independently drive Studio through preflight, generation, validation, correction and testing without hand-written business logic entering Studio.
- **Product success:** The Investigator produces a correct, useful diagnosis from actual GitHub data.

The first can be substantially demonstrated now. The second depends on actual GitHub Connector readiness and an authorized read-only integration test.

And one hard boundary remains: **we can rehearse deployment, but we cannot deploy to a live Sprite until P1-4 is resolved.** I would rather have an honest, working independent miniapp with a precise deployment blocker than another misleading claim of end-to-end completion.