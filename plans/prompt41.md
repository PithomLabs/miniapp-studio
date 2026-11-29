## prompt

consolidate from attached files especially hearth.md for security implications, I want Miniapp Studio as CLI wizard that coding agents need to interact on a constant basis from prompt to deployment, the goal is sleek user experience and zero friction as much as possible, identify all the pain points from newbie perspective

## answer

# **Miniapp Studio: the agent-native CLI factory**

After consolidating all four documents, my recommendation is to make **Miniapp Studio a local-first, CLI-native control plane and agent-generation wizard, with a stable machine interface that coding agents must use throughout the miniapp lifecycle.**

The key idea is:

**The human describes the outcome. The coding agent helps create it. Studio determines whether it is valid, safe and authorized. The runtime executes it. Studio records what actually happened.**

This preserves the UNIX philosophy, your Class A–D execution architecture and the security boundary between the trusted control plane and untrusted execution environments.

There is one particularly important contribution from `hearth.md`: it demonstrates how to deploy software to Sprites reproducibly, but also identifies security weaknesses that Miniapp Studio must not inherit. I'll treat those as architectural constraints rather than optional hardening.

## **1. First, the consolidated product vision**

I would define Miniapp Studio as four cooperating capabilities:

| Component                            | Responsibility                                                                                                |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------- |
| **Studio CLI**                       | The human-friendly wizard and canonical interface for coding agents.                                          |
| **Miniapp generator**                | Translates intent into small, typed, composable business capabilities.                                        |
| **Policy and execution framework**   | Validates permissions, execution requirements, effects, retries, approvals and evidence.                      |
| **Deployment and lifecycle manager** | Provisions isolated execution environments, deploys versions, monitors them and safely stops or updates them. |

This is deliberately different from a typical agent builder.

A typical agent builder generates an agent prompt, gives it tools and lets it run.

Miniapp Studio generates a governed capability with a defined purpose, contract, execution model, permissions, test evidence and deployment identity.

The agent is not trusted merely because an LLM generated it.

### **The UNIX philosophy**

Consider a business process for handling invoices.

Instead of generating one giant invoice-processing agent, Studio might compose:

```
invoice.read
     |
     v
invoice.extract
     |
     v
invoice.validate
     |
     v
purchase-order.match
     |
     v
invoice.review
     |
     v
invoice.publish
```

Each miniapp performs one responsibility and exposes structured input and output.

The miniapps can be independently tested, permissioned, reused, versioned and composed. A business workflow connects them without making each miniapp responsible for the entire business process.

This distinction is important: **a miniapp is a reusable business capability, not necessarily an independently deployed microservice.**

You should not incur a separate server, database, deployment and operational burden for every tiny tool.

This is the central idea shared by DeepSeek, Gemini and Z: a common specification, generic execution foundation, reusable primitives and small generated capabilities.&#x20;

deepseek(2).md

gemini(3).md

z.md



## **2. The CLI should have two personalities**

This is the most important UX decision.

You have two very different users interacting with the same system:

1. A non-technical business owner who describes what they want.
2. A coding agent that needs exact, deterministic operations and machine-readable results.

Do not build two separate products. Give them two interfaces to the same control plane.

**OPS mode**

Default

## **Talk to Studio in plain English**

The user sees outcomes, permissions, testing, approvals, deployments and activity.

No class numbers, SQL, Docker, Go, manifests, API paths or Fly commands.

**DEV / Agent mode**

Machine interface

## **Structured contracts and execution evidence**

Coding agents see MiniappSpec, validation diagnostics, capability registries, test results, artifact hashes, execution receipts and typed errors.

A non-technical user could type:

```
$ studio

What would you like your assistant to do?

> Whenever a new invoice arrives in my folder,
  extract the amount and vendor, check it against
  the purchase order, and ask me before recording it.
```

Studio should respond conversationally:

```
I understand.

I'll create an Invoice Review Assistant.

It will:
  1. Find new invoices.
  2. Extract the vendor, amount and due date.
  3. Compare them with the purchase order.
  4. Prepare a review summary.
  5. Ask you before recording anything.

It can:
  - Read invoices in your selected folder.
  - Read the corresponding purchase orders.
  - Prepare a review record.

It cannot:
  - Delete or modify original invoices.
  - Initiate payments.
  - Publish records without your approval.

First, which folder should I use?
```

One question at a time. No giant form.

The wizard should automatically discover what can be connected and suggest sensible defaults.

**The user should never be asked to choose Class A, B, C or D.**

That is Studio's responsibility.

## **3. The CLI is also the contract coding agents must follow**

This is where your idea becomes particularly powerful.

The CLI must not just be a convenient collection of terminal commands. It should become the canonical operational protocol through which coding agents interact with Miniapp Studio.

For example:

```
studio
│
├── init
├── new
├── generate
├── validate
├── test
├── review
├── approve
├── deploy
├── status
├── runs
├── logs
├── stop
└── rollback
```

These are proposed command families, not claims that all of them currently exist.

A coding agent working on a miniapp must repeatedly invoke Studio at the lifecycle boundaries:

| Development stage | Coding agent's responsibility                      | Studio's responsibility             |
| ----------------- | -------------------------------------------------- | ----------------------------------- |
| Intent            | Interpret requirements                             | Maintain the authoritative intent   |
| Design            | Propose miniapp decomposition                      | Validate contracts and dependencies |
| Generation        | Produce specification and necessary implementation | Enforce the canonical schema        |
| Classification    | Recommend execution requirements                   | Validate category selection         |
| Security          | Declare required capabilities                      | Apply policy and scope checks       |
| Testing           | Generate and run tests                             | Evaluate acceptance evidence        |
| Review            | Explain proposed behavior                          | Generate the human-readable review  |
| Approval          | Request authorization                              | Enforce human authority             |
| Deployment        | Prepare release artifact                           | Validate and authorize deployment   |
| Operation         | Execute assigned work                              | Monitor, record and govern          |

The agent should never need to understand the internals of the deployment mechanism.

For example, the machine interface could support:

```
studio generate --intent-file intent.md --format json

studio validate invoice-review --format json

studio test invoice-review --dry-run --format json

studio review invoice-review --format json

studio deploy-request invoice-review \
  --target sprite --format json

studio status invoice-review --format json
```

The machine response should be structured and versioned:

```
{
  "state": "needs_human_approval",
  "miniapp": "invoice-review",
  "spec_version": 1,
  "spec_digest": "sha256:...",
  "validation": "passed",
  "test": "passed",
  "deployment": "not_started",
  "requires_human": true,
  "next_action": "review_deployment_request"
}
```

The exact JSON schema should be a formal contract.

It should also have stable exit codes, actionable errors and an explicit `next_action` field. Agents should not be forced to scrape terminal output or infer whether an operation succeeded.

### **One critical security rule**

An agent may:

- Generate a miniapp.
- Modify its implementation.
- Request validation.
- Execute permitted tests.
- Prepare a deployment request.
- Request human approval.

An agent may not approve its own deployment, expand its own permissions, or silently authorize consequential external effects.

The `studio approve` command must require a genuine owner-controlled interactive checkpoint. No `--yes`, fabricated confirmation text or scripted agent response should bypass it.

Approvals must be bound to the exact specification digest, target, permissions and requested operation. A material change invalidates the old approval.

This gives coding agents substantial autonomy without making them their own security authority.

## **4. The architecture: trusted Studio, constrained execution**

This is where I would combine the recommendations in Gemini and Z with the important security observations in Hearth.

**Local machine**

Trusted client

**Studio CLI**

Human wizard, coding-agent protocol, project context and local development workflow.

Authenticated control-plane API

**Miniapp Studio control plane**

Trusted authority

- Canonical MiniappSpec registry.
- Intent generation and policy engine.
- Capability registry and connector permissions.
- Admission and validation.
- Human approvals and governance.
- Deployment broker and lifecycle manager.
- Authoritative audit and evidence records.

Authorized task and immutable artifact

**Fly Sprite**

Untrusted execution

- Coding agent / generated miniapp.
- Isolated workspace and filesystem.
- Approved runtime capabilities.
- No Studio database credentials.
- No unrestricted Fly organization token.
- No raw provider API secrets.

Scoped connector gateway

**External services**

GitHub · Box · Slack · CRM · Accounting · Custom REST APIs

Untrusted claims and evidence returned for independent validation

A Sprite must not host the Studio control plane merely because it can host an agent or miniapp. Studio owns permissions, approvals, credentials, tenant data and deployment authority.

The CLI is the client of that trusted authority, not a privileged agent shell.

### **The canonical artifact**

I would make a versioned, content-addressed `MiniappSpec` the contract between every component.

It should describe:

| Section      | Purpose                                                    |
| ------------ | ---------------------------------------------------------- |
| Identity     | Miniapp ID, name, version and digest                       |
| Intent       | Business purpose and expected outcome                      |
| Interface    | Typed inputs and outputs                                   |
| Composition  | Dependencies and miniapp-to-miniapp connections            |
| Triggers     | Manual, webhook, scheduled or event                        |
| Execution    | Class A/B/C/D per tool                                     |
| Capabilities | Allowed operations and connector references                |
| Policies     | Tenant scope, effect type, approval requirement and limits |
| Placement    | Local, Sprite, Machine or hybrid                           |
| Reliability  | Idempotency, retry, timeout and concurrency policy         |
| Testing      | Fixtures, expected results and test evidence               |
| Provenance   | Generator version, source, approval and artifact identity  |

The LLM generates declarations, not unrestricted executable programs inside the trusted runtime.

Where custom Go code is needed, it is produced and tested in the isolated development environment, then compiled and admitted as an identified artifact.

This preserves the vision of one governed specification and one shared execution framework without introducing a separate runtime for every generated miniapp.&#x20;

gemini(3).md

z.md



## **5. Important correction: keep execution class separate from risk**

There is a significant inconsistency in the attached recommendations.

Gemini and Z use Class A–D to mean read-only, draft, reversible write and irreversible write. That is a risk taxonomy.

However, your established App Category Guidelines define Class A–D according to execution semantics:

| Canonical class | Meaning                               |
| --------------- | ------------------------------------- |
| A               | Synchronous ordinary operation        |
| B               | One-shot background job               |
| C               | Bounded batch or multi-step operation |
| D               | Durable business workflow             |

I would preserve that established definition.&#x20;

app_category_guidelines.md



Do not collapse these dimensions.

Studio should classify an operation along four independent axes:

| Dimension       | Question                                     |
| --------------- | -------------------------------------------- |
| Execution class | How must the work execute and recover?       |
| Effect risk     | What external consequences can it cause?     |
| Trust mode      | Dry-run, confirm or autonomous?              |
| Placement       | Where is it safe and appropriate to execute? |

For example, a simple database update can be Class A while still requiring human authorization. A Class D process can be a low-risk reporting process, even though it has long-running execution requirements.

This prevents the policy engine from becoming conceptually confused.

# **6. Hearth: what to adopt and what not to inherit**

This is the most important part of your attached material from a deployment-security perspective.

Hearth has a useful deployment mechanism for Fly Sprites. Its approach is not to build a container image or use `flyctl` to deploy a Machine. Instead, it sends a commit-pinned Git archive over the Sprite execution channel and installs the release through a versioned script already on the Sprite.&#x20;

hearth.md



I would adopt the following mechanisms.

### **A. Exact release identity**

Each deployment should be tied to:

- Exact Git commit SHA.
- Explicit allowlist of deployed files.
- Exact release script associated with that commit.
- Bundle SHA-256 digest.
- Immutable release directory.
- Verified running version.

This gives Studio a reproducible answer to: *What exactly did I deploy?*

Hearth already demonstrates this approach.&#x20;

hearth.md



### **B. Atomic deployment and rollback**

Adopt its release structure:

```
~/miniapp/
    current -> releases/<commit>-<sha256>/

    releases/
        <commit-A>-<hash-A>/
        <commit-B>-<hash-B>/

    data/
    config/
```

Upload and verify the release in a temporary directory, then atomically switch the `current` pointer.

Do not overwrite a running release in place.

A new deployment should become active only after:

1. Bundle integrity passes.
2. Release files are installed.
3. Services restart successfully.
4. Health checks succeed.
5. The running application reports the expected release identity.

Hearth verifies the deployed commit and version through a health endpoint and serializes deployments. Adopt both ideas.&#x20;

hearth.md



### **C. Do not inherit Hearth's authentication weakness**

Hearth relies partly on Fly's platform HTTP authentication and explicitly notes that its application has no app-level authentication. Its own analysis recognizes that a reachable URL without platform authorization can expose the entire application.&#x20;

hearth.md



For Miniapp Studio:

- Platform-edge authentication is one security layer, not the application's security boundary.
- Every UI and API route must enforce appropriate application authentication and authorization.
- Missing identity must fail closed.
- Private-looking URLs must not be treated as credentials.
- Scheduler and internal endpoints must not be public.
- Generated miniapps must only expose their declared business capabilities.

I would not put the Studio control plane on a Sprite. Only the generated execution workload should be deployed there.

### **D. Neon remains authoritative**

Hearth uses filesystem-backed state. That is not suitable for Miniapp Studio's authoritative business and governance records.

Preserve the existing Neon integration.

The Sprite filesystem can contain:

- Repository checkouts.
- Build artifacts.
- Immutable release files.
- Temporary working data.
- Non-authoritative diagnostics.

Neon should contain:

- Miniapp definitions and versions.
- Approval records.
- Invocation and run history.
- Event inbox and deduplication state.
- Effect ledger.
- External effect reconciliation.
- Deployment records.
- Evidence and authorization provenance.

This is essential because a Sprite checkpoint, restore or replacement must not erase the authoritative record.

Hearth itself identifies this distinction as one of the necessary adaptations when moving its strategy to Studio.&#x20;

hearth.md



### **E. Credentials never belong to the agent**

This rule needs to be absolute.

| Secret or credential                 | Where it belongs                                   |
| ------------------------------------ | -------------------------------------------------- |
| Sprites organization token           | Trusted deployment broker or protected CI secret   |
| GitHub/Box/Slack credentials         | Fly Sprites Connector gateway                      |
| Neon credentials                     | Trusted Studio backend                             |
| Tenant encryption keys               | Trusted credential infrastructure                  |
| Application-specific scoped identity | Issued through an appropriate capability mechanism |

Hearth's CI deployment secret and Sprites gateway pattern are useful, including restrictive file permissions and avoiding secrets in command-line arguments or logs.&#x20;

hearth.md

hearth.md



For Studio, I would make one further boundary explicit:

**A coding agent must not inherit the privileged deployment token simply because it invokes&#x20;**`studio deploy`**.**

Instead, the CLI creates a deployment request. The trusted deployment broker performs the actual Sprite mutation after owner authorization. The token remains in that broker or its protected CI environment.

Also reject the fallback proposed in DeepSeek of using direct API calls with temporary credentials when the Connector gateway is unavailable. That defeats the secret-isolation principle. Use another working, genuinely configured Connector or defer that integration.&#x20;

deepseek(2).md



### **F. Additional deployment weaknesses to avoid**

Hearth explicitly records an unpinned `curl | sh` toolchain installation and an unaudited Markdown renderer.&#x20;

hearth.md



I would make these mandatory rules:

- Pin and verify deployment tooling; don't trust an arbitrary installation script.
- Sanitize all generated Markdown and HTML, particularly external provider and agent output.
- Never interpolate user-derived data into shell commands.
- Allowlist executable operations and deployment paths.
- Keep only the web service exposed; keep internal workers and scheduler endpoints private.
- Treat code rollback and database migration rollback as separate operations.
- Do not claim Sprite restore reverses external API effects.

# **7. Identify the newbie pain points before designing the wizard**

This is where I think the product can become genuinely differentiated.

A non-technical person does not think in terms of Go handlers, agents, event triggers, APIs, permissions, databases or execution substrates.

They think:

- I want someone to do this repetitive task.
- I want it to work without me watching it.
- I don't want it to make an expensive mistake.
- I want to know what it did.
- I want to stop it when necessary.

Here are the pain points Studio needs to absorb.

| Newbie pain point                                    | What Studio should do                                                                                              |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| "I don't know what kind of agent I need."            | Infer the smallest useful miniapps and compose them.                                                               |
| "I don't know how to describe the task technically." | Accept ordinary language and ask clarifying questions conversationally.                                            |
| "I don't know whether this is one task or many."     | Automatically decompose work into single-purpose capabilities.                                                     |
| "I don't know which services I can connect."         | Show supported integrations and current connection status.                                                         |
| "I don't know how to connect my account."            | Guide the user through an authorized provider-connection flow.                                                     |
| "I don't know what permissions are safe."            | Explain the exact information and actions required, in plain English.                                              |
| "I don't understand Class A–D."                      | Classify operations automatically; expose details only in advanced mode.                                           |
| "I don't know what the agent will actually do."      | Provide an understandable preview of its behavior and limitations.                                                 |
| "I don't want it changing real data while testing."  | Provide fixtures, read-only tests and dry-run execution.                                                           |
| "How do I know the test is meaningful?"              | Distinguish simulated tests, fixture tests and real-provider verification.                                         |
| "I don't understand when I need to approve."         | Show the specific consequential action and its effects before approval.                                            |
| "I don't want to approve everything repeatedly."     | Remember unchanged approved scopes; invalidate approval only when relevant material changes.                       |
| "I don't know how to deploy an agent."               | Automatically choose and provision an appropriate execution target.                                                |
| "I don't know what a Sprite is."                     | Say "isolated computer" or "secure execution workspace."                                                           |
| "I don't know whether it's running."                 | Provide readable status and an activity feed.                                                                      |
| "I don't know why it failed."                        | Explain the failure, likely cause, evidence and next safe action.                                                  |
| "I'm afraid it might repeat an action."              | Enforce idempotency and deduplication; reconcile unknown outcomes.                                                 |
| "How do I stop it?"                                  | Provide a clear stop/disable control with immediate acknowledgement.                                               |
| "How do I undo something?"                           | Explain what can be reversed and what requires reconciliation or compensation.                                     |
| "Will it cost me money?"                             | Enforce run, rate, volume and spend limits; show estimates where available.                                        |
| "What happens if I change my mind?"                  | Version the specification, show the diff and ask for reapproval where necessary.                                   |
| "Where is my data?"                                  | Explain which account, tenant and system hold it.                                                                  |
| "How do I know it hasn't become more powerful?"      | Revalidate permissions and capabilities on every material version change.                                          |
| "What happens if the system crashes?"                | Recover from durable execution and business state; don't pretend filesystem snapshots are business-state recovery. |

These are not simply UI polish opportunities. Many of them require platform-level contracts.

## **8. Five UX principles for a truly low-friction experience**

I would make these binding design rules.

**1. Ask only what you need.**

Do not present twenty questions at the beginning. Ask one question when an important ambiguity prevents safe generation. Use sensible defaults for the rest.

**2. Explain outcomes, not infrastructure.**

Say "Your assistant will run in an isolated environment." Do not ask whether the user wants a Fly Sprite or Fly Machine.

**3. Make permissions concrete.**

Show:

- What it can read.
- What it can create.
- What it can modify.
- What it cannot touch.
- When it needs permission again.

Avoid vague language such as "This agent needs access to Box."

**4. Make every test understandable.**

Show a clear distinction between:

- Example data.
- Real read-only data.
- Dry-run proposed actions.
- Actual external effects.

Never show fixture output as evidence of a successful live run.

**5. Make the safe path the easiest path.**

A user should be able to approve a safe, bounded deployment with minimal interaction. But a consequential external write, payment, public exposure or production deployment must retain an explicit authorization gate.

My rule would be:

> Zero friction for reversible, bounded work. Deliberate friction for consequential actions.

# **9. What I would build in the POC**

I would not build the entire web-based Studio UI in the remaining time.

I would build the CLI wizard, its machine interface, one real miniapp, the real admission gate, one real Sprite deployment and one real Connector interaction.

The CLI is the canonical interface. A future web UI should call the same underlying services, not implement its own business logic.

POC scope

| Priority | Build                                                   | Why                                            |
| -------- | ------------------------------------------------------- | ---------------------------------------------- |
| P0       | `studio` interactive wizard                             | Proves the plain-English experience            |
| P0       | Canonical MiniappSpec                                   | Establishes the permanent artifact             |
| P0       | Intent-to-spec generation                               | Shows AI generation                            |
| P0       | Deterministic admission/validation                      | Makes guardrails real                          |
| P0       | Human-readable review card                              | Makes the product usable by non-techies        |
| P0       | Real dry-run and test evidence                          | Proves the agent is not blindly trusted        |
| P0       | Real Sprite deployment                                  | Proves isolated execution                      |
| P0       | Real Sprites Connector call                             | Proves genuine integration                     |
| P0       | Owner approval gate                                     | Proves authority separation                    |
| P0       | Activity/evidence feed and kill switch                  | Proves operational control                     |
| P1       | Multiple composable miniapps                            | Demonstrates UNIX-style composition            |
| P1       | Full Class A–D execution routes                         | Incrementally activates the complete framework |
| P2       | Full catalog, multi-tenancy UX, visual workflow builder | Later productization                           |

### **Choose one golden path**

The invoice example in DeepSeek and Z is a good demonstration for a non-technical audience:

> "When I put an invoice into my folder, extract the vendor and amount, check it against the purchase order, prepare a record, and ask me before publishing it."

It is understandable without technical knowledge and demonstrates multiple single-purpose miniapps.

However, check connector availability before committing to Box, Slack or email. The attached research says GitHub, Slack and Pushover were confirmed, while Box still required checking.&#x20;

z.md



If Box is not available, do not bypass the Connector gateway to save the demo. Use an actual available Connector and adjust the example. Your real GitHub CI incident is a strong fallback for demonstrating Studio's own dogfooding and repair workflow.

I would not build a multi-day Class D approval flow in this POC. Demonstrate the Class A/B/C contracts and the policy boundary you actually implement; leave full DBOS durable approval waiting as a clearly identified roadmap capability.

## **10. The deployment lifecycle should follow Hearth's strongest ideas**

For generated miniapps, I would use this lifecycle:

```
Local authoring
      |
      v
Generate MiniappSpec
      |
      v
Validate + admit
      |
      v
Test + dry-run
      |
      v
Human review + authorization
      |
      v
Create immutable release artifact
      |
      v
Trusted deployment broker
      |
      v
Isolated Fly Sprite
      |
      v
Health check + release identity
      |
      v
Running miniapp
      |
      v
Evidence returned to Studio
```

Deployments should be:

- Exact-version identified.
- Content-addressed.
- Restricted to allowlisted paths.
- Serialized for each deployment target.
- Installed into immutable release directories.
- Activated atomically.
- Health-checked against the expected version.
- Reversible at the application-release level.

Neon remains the authoritative store for Studio state. The Sprite filesystem is not an alternative source of truth.

This combines Hearth's useful release mechanism with Studio's stronger requirements for application authentication, Neon migrations and governance evidence.&#x20;

hearth.md



# **11. The final product experience**

Here is the experience I would aim to have working.

**Miniapp Studio**

OPS

# **What would you like to automate?**

"I want an assistant that checks new invoices, extracts their details, matches them with purchase orders and asks me before saving the result."

**Your assistant has been designed**

**It will use four specialized capabilities**

Invoice reader

Read

Invoice extractor

Analyze

Purchase-order matcher

Compare

Invoice recorder

Approval required

**Permissions**

- Can read the authorized invoice and purchase-order folders.
- Cannot delete or modify original documents.
- Cannot initiate payments.
- Must ask before publishing records.

**Testing**

Specification validation

Passed

Sample-data test

Passed

Live read-only connector test

Passed

**Execution**

Isolated Sprite

**Version**

v1 · sha256 verified

Conceptual review card. The statuses shown illustrate the intended interface, not completed test evidence.

The activity feed should subsequently say things like:

```
10:04  New invoice detected.
10:04  Original document read successfully.
10:05  Invoice details extracted.
10:05  Purchase order matched.
10:05  Waiting for your approval.

10:07  You approved the invoice record.
10:07  Record published successfully.
10:07  Evidence saved.
```

If an external action times out and its outcome is uncertain, it must say that the result is being checked—not falsely report failure and blindly retry.

## **12. My final architectural decisions**

These are the decisions I would lock before coding:

| Decision                  | Recommendation                                                            |
| ------------------------- | ------------------------------------------------------------------------- |
| Primary interface         | Go-based Studio CLI wizard                                                |
| Coding-agent interface    | Same CLI with versioned JSON contracts                                    |
| Human interface           | OPS mode, conversational and non-technical                                |
| Technical interface       | DEV mode, MiniappSpec and evidence inspection                             |
| Canonical artifact        | Versioned, content-addressed MiniappSpec                                  |
| Generator                 | LLM-assisted intent-to-declaration generation                             |
| Execution                 | One framework and policy engine routing to the appropriate A–D substrate  |
| Composition               | UNIX-style typed inputs and outputs                                       |
| Security                  | Default-deny, capability-scoped, tenant-aware                             |
| Approval                  | Owner-controlled, action-specific, digest-bound                           |
| Execution isolation       | Fly Sprites for untrusted agent/generated-code execution                  |
| Credentials               | Trusted control plane and Sprites Connector gateway                       |
| Authoritative persistence | Existing Neon integration                                                 |
| Deployment                | Trusted broker, immutable releases, atomic switch and health verification |
| Future web UI             | Additive client of the same Studio services                               |

**One final caveat about the CLI:** it is an excellent canonical interface for coding agents and an excellent POC wizard, but a terminal alone is not a mass-market interface for people who have never used one. Let the coding-agent harness act as the natural-language front end initially; the eventual visual Studio should consume exactly the same contracts and authorization services.

## **What I would tell the coding agent**

The next implementation instruction should be very focused:

> Build Miniapp Studio as a CLI-native, dual-mode agent factory. Establish the canonical MiniappSpec, intent-to-spec generation, deterministic admission, plain-English review, dry-run testing, human authorization and one real Sprite deployment through a trusted deployment path. Preserve the security boundaries, Neon authority and immutable deployment model. Do not build a separate Studio inside the Sprite, do not expose deployment credentials to the coding agent, and do not turn the Class A–D execution taxonomy into a risk scale. Make the CLI the only supported lifecycle interface for the agent, with stable machine-readable contracts. Demonstrate one complete miniapp from natural-language intent to verified execution and a working kill switch.

**The winning idea is that Miniapp Studio makes professional software-engineering discipline accessible to people who cannot program.**

It should hide complexity, not remove the safeguards that make the system trustworthy.