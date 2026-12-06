> SUPERSEDED — provenance only. The governing vision is `vision2.2.md`
> (implemented per `plan2.md`). Do not cite this file as authority.
> Content below preserved byte-identical.

## prompt

my workflow is like this. I state my intent about a  fine-grained business process (e.g. create a voice agent, summarize this, notify me via Slack etc) or a coarse-grained business process (automate this workflow blah blah blah), how do you envision Miniapp Studio to accomplish those two goals along with coding agents or agent harness (OpenCode, Codex, Hermes), how does this actually work per your vision


## answer

My vision is that **Miniapp Studio should turn almost any business intention—from a single useful capability to an entire business process—into a working, independently deployable Go application.**

The important part is that it should not require you to think like a software engineer. You describe what you want. Studio figures out what needs to be built, asks questions where necessary, organizes the work, uses coding agents to implement it, verifies the result and eventually hands you working software.

There is one fundamental architectural distinction:

**The coding agent builds the software. The software performs the business process.**

I would make that the central mental model for understanding Miniapp Studio.

# **1. One platform, two types of intent**

I see two natural entry paths.

Path A

**Fine-grained intent — "Build me this capability."**

Examples:

- Create a voice agent for handling customer inquiries.
- Summarize uploaded documents.
- Notify me through Slack when something happens.
- Create an API that converts invoices into structured records.
- Build a customer-support assistant.

The result is usually a small, focused Miniapp or an extension of an existing one.

Path B

**Coarse-grained intent — "Automate this entire workflow."**

Examples:

- Automate customer onboarding.
- Handle incoming leads, qualify them, prepare proposals and notify sales.
- Process invoices, detect discrepancies, request approval and update accounting.
- Automate recruitment from application through interview scheduling and candidate evaluation.

The result is a larger Miniapp implementing a coordinated business process with multiple operations, states, integrations and exception handling.

These are not two different platforms or two different architectures.

They are two different levels of business intent that converge on the same software-generation and delivery lifecycle.

# **2. How I envision the complete system**

Your existing architecture has three planes and two orchestration loops. I would preserve that architecture.

## **Human intent**

You describe what needs to happen, in ordinary language.

Box

Slack

Studio interface

## **1. Studio control plane**

The durable brain and authority of the software factory.

- Understands and freezes your intent.
- Determines scope and complexity.
- Requests clarification.
- Creates plans and approval records.
- Controls budgets, permissions and lifecycle.
- Verifies results and deployment eligibility.

Authorized dispatch and artifact exchange

## **2. Generation plane**

Coding-agent harnesses act as replaceable software engineers.

[OpenCode | 品牌](https://images.openai.com/static-rsc-4/kH3duxD1_7vwQSgyp54cN-3UeA2trxwZhok-qPn9iP3VC7Ee9rg5L_VhEdouvjvQJmIom6imSYbc5BVt4Tyh7C0Bu8mrEVstntTVJquhc3NJkzm7rtiqepI1PtYxQgwQz_4K0TPj24wODXIaY-GZKeBO2oH09ioQVBSU3NxKsSw?purpose=inline)

OpenCode

[Codex : que vaut l’agent de coding IA d’OpenAI en 2026 ?](https://images.openai.com/static-rsc-4/Bi_OfKeetc_AEiX_IFGZwDZrxlScfnzqUt55aBFxOmXPZuXMUuaXALqtLvs4fZpCLo5g8tbhOoOOkNDh7yuzyC1jgLaenQqXn4Cxy14eHCwNTZEviFQqo8mgWcqgsDWB2N4GHhuefQY5c-R1qr3PcTYChG1Y5_jhRvbotKsQkAQ?purpose=inline)

Codex

[Hermes Agent: Open-Source AI Agent With Memory and Skills](https://images.openai.com/static-rsc-4/H9rASkQ7crjm6IklhMUN2rzCO_YeuZlb3XS7r-9VI8-qY5OeJ4yC4Q3I41dcLRQHfQ6wxa0xFS41wHwdMkVAJO0ugGKX5gUdDV6ZaasQ9cG_sx08cGP9P105Dh9iDPP668WYBoHdWn_VXbYAAZ8tJc4HbMIBi2FzEQgduWx9EgU?purpose=inline)

Hermes

Investigate → plan → implement → test → correct → prepare artifacts and PR.

## **3. Miniapp data plane**

**Your actual business application**

A versioned, deterministic Go application using the Miniapp framework, its own persistence and approved integrations. It executes the process independently of Studio.

**Human handoff**

You receive the deployed application, source repository, operating instructions, configuration requirements, evidence and ownership information.

This is the architecture frozen in Roadmap v8.3: Studio owns durable authority and orchestration; the harness owns its temporary reasoning and coding session; the delivered Miniapp owns business execution.&#x20;

roadmap8.3.md

roadmap8.3.md



# **3. Path A: What happens when you ask for a small capability?**

Let's take your example:

> Create a voice agent that answers customer questions, summarizes the conversation and sends me a notification through Slack when a customer needs human assistance.

### **Step 1 — Understand your intent**

You do not write technical requirements.

Studio begins by identifying the desired outcome.

It might ask:

- Who will use the voice agent?
- Which language or languages?
- What information can it access?
- Which actions can it perform?
- When should it escalate to a human?
- What should the Slack notification contain?
- Which voice and telephony providers are acceptable?

It asks questions only where the answers materially affect the implementation or authorization.

### **Step 2 — Determine the smallest appropriate solution**

Studio examines whether an existing Miniapp, reusable T1 capability or approved integration can be composed to achieve the objective.

It should avoid building everything from scratch.

The proposed solution might look like this:

**Voice Agent Miniapp**

**Incoming voice call**

**Voice processing and conversation logic**

Approved speech and model providers

**Conversation summary**

**Escalation decision**

**Slack notification**

This is illustrative business architecture, not a requirement to introduce a new runtime or orchestration engine.

### **Step 3 — Build it**

Studio creates a bounded task for a coding agent.

The agent:

- Inspects the repository and available capabilities.
- Selects applicable skills.
- Prepares the Go implementation.
- Integrates the approved voice provider.
- Implements the Slack notification adapter.
- Writes tests and documentation.
- Reports the completed artifacts.

Studio validates the result and presents the implementation for review.

### **Step 4 — Deploy and hand over**

After your approval and the required human GitHub merge, Studio verifies the merged revision and deploys the exact qualifying artifact.

You receive the working application and its operating instructions.

Now the voice agent can handle calls and send notifications without Studio having to keep a coding-agent session alive.

That distinction matters enormously.

**The voice agent may use AI at runtime. But it is not OpenCode, Codex or Hermes running indefinitely.** It is an application whose AI interactions and permissions have been deliberately implemented and bounded.

# **4. Path B: What happens when you ask Studio to automate an entire workflow?**

Now consider:

> Automate my customer onboarding process from the moment a customer signs up until they become an active customer.

Studio must do more than generate a few API handlers.

It needs to understand the business process.

### **Step 1 — Discover the actual process**

The agent conducts a requirements investigation.

It may discover that the process involves:

1. Customer registration.
2. Identity verification.
3. Customer classification.
4. Document collection.
5. Internal approval.
6. Account provisioning.
7. Welcome communication.
8. CRM update.
9. Follow-up scheduling.

It asks about exceptions:

- What happens when verification fails?
- What if documents are incomplete?
- Who approves a high-risk customer?
- Can an account be activated before payment?
- What happens if the CRM is unavailable?
- Can the customer retry?

This is where coarse-grained requests are materially different. The system must discover business rules, not simply translate sentences into code.

### **Step 2 — Produce a process design**

The agent returns a proposed workflow.

**Customer onboarding workflow**

1. **Registration**

   Receive customer information.
2. **Verification**

   Validate identity and documents.
3. **Decision**

   Approved

   Continue onboarding.

   Rejected

   Notify and hold.
4. **Provisioning**

   Create customer account and establish approved services.
5. **Communication**

   Send welcome message and Slack notification where appropriate.
6. **Completion**

   Record evidence and assign the post-handoff owner.

Studio validates that the proposed plan includes the important details: authorized operations, state transitions, integrations, permissions, failure behavior, budgets and acceptance criteria.

You approve the plan, not merely the agent's confidence in it.

### **Step 3 — Translate the business process into the Miniapp execution model**

This is an important part of your architecture.

The developer describes the business intent. The framework determines how the work should be safely executed.

Depending on the business process, operations can use different execution classes:

| Class | Execution model  | Example                                                     |
| ----- | ---------------- | ----------------------------------------------------------- |
| A     | Synchronous      | Validate customer information                               |
| B     | Background job   | Send a welcome email                                        |
| C     | Batch processing | Process 5,000 customer records                              |
| D     | Durable workflow | Onboarding spanning several days with approvals and retries |

The coding agent implements the business logic using the existing framework and its contracts.

The runtime handles execution mechanics, including claims, idempotency, retries, recovery and durable state where necessary.

This is precisely why the existing T1 and K1–K8 architecture matters. You should not need to reinvent execution safety inside every Miniapp.&#x20;

patterns_plan2(1).md



### **Step 4 — Test and deploy**

The agent implements the application and its tests.

Studio checks:

- Does the workflow satisfy the approved business requirements?
- Are the authorization boundaries enforced?
- Are tenant and object ownership constraints correct?
- Are retries safe?
- Are external effects reconciled after failures?
- Does the application recover after interruption?
- Are all required integration and security tests passing?

Then the same PR, human merge, exact-artifact deployment and handoff process applies.

The resulting Miniapp runs the onboarding process. The Studio coding agent is no longer responsible for operating it.

# **5. Where OpenCode, Codex and Hermes fit**

This is one of the most important decisions to preserve.

I would not build Miniapp Studio around OpenCode, Codex or Hermes.

I would build an **agent-harness-neutral generation layer**.

**Studio generation interface**

**Agent Harness Adapter Contract**

- Start and terminate a phase session.
- Stream structured progress.
- Ask questions and receive answers.
- Execute approved development tools.
- Respect cancellation and budgets.
- Return files, diffs, test results and artifacts.
- Support session recovery where available.

**OpenCode**

Initial

**Codex**

Adapter required

**Hermes**

Adapter required

One Studio workflow contract. Different harness-specific adapters.

Your frozen roadmap specifies OpenCode as the initial supported harness while permitting other compatible harnesses through the adapter boundary.&#x20;

roadmap8.3.md



The important point is that these harnesses are not automatically interchangeable.

For example, they might differ in:

- How they report questions.
- How they stream structured events.
- How they handle cancellation.
- How they resume sessions.
- How they enforce tool permissions.
- How they report process exit and generated artifacts.

Studio should implement an adapter and a conformance test suite for each.

A harness that cannot enforce or report a required capability should not be silently treated as equivalent to one that can.

### **Multiple harnesses can collaborate**

There is also an interesting possibility.

Suppose Studio receives a large business-automation request.

It could use:

- One harness for repository investigation and architecture.
- Another for implementation of an isolated component.
- A third for focused security review.

But Studio owns the task graph, concurrency limits, isolated worktrees, authorization, integration and final acceptance.

The agents do not acquire authority from one another simply because they collaborate.

The architecture already supports bounded, dependency-aware parallelism and isolated task worktrees.&#x20;

roadmap8.3.md



# **6. The piece I consider most important: Studio should know when not to use a coding agent**

I would make this a fundamental optimization.

Not every request deserves a full coding-agent session.

Consider these three requests:

| User intent                                            | Appropriate response                                                                        |
| ------------------------------------------------------ | ------------------------------------------------------------------------------------------- |
| Build a simple document summarizer                     | Generate a small Miniapp using existing capabilities                                        |
| Build an integration connecting three systems          | Use an agent to investigate and implement the missing integration                           |
| Automate an enterprise workflow with complex approvals | Conduct requirements discovery, produce a structured plan, then implement a durable Miniapp |

Studio should reuse approved packages, templates and integrations whenever possible.

It should avoid generating unnecessary code and avoid turning a simple capability into an elaborate agent workflow.

There is also a scope boundary worth making explicit: under the frozen v8.3 roadmap, Studio is the software factory, not the general-purpose operator of customer business processes after handoff. A request to *build a summarizer* belongs here. A request for Studio itself to perform a one-time customer operation is a different product responsibility.&#x20;

roadmap8.3.md



# **7. How the experience should ultimately feel**

Imagine your Studio interface eventually presents something like this:

**Miniapp Studio**

Concept

# **What would you like to build?**

Describe the business outcome. Studio will help turn it into working software.

Build a voice agent that handles customer inquiries, summarizes conversations and sends me Slack notifications when human intervention is needed.

Go / Miniapp

Voice integration

Slack integration

Human escalation

**Studio's initial interpretation**

A focused application that can be implemented using existing Miniapp contracts and approved provider integrations, subject to requirements clarification.

**Proposed work**

Clarify voice and escalation requirements

Prepare technical implementation plan

Generate Go implementation

Test and validate integrations

Prepare PR and deployment evidence

Or describe an entire business process you want to automate.

The interface should feel like talking to someone who understands your business. The complexity of Go, database schemas, API contracts, execution classes, retries, deployment and integrations should remain mostly behind the scenes.

But Studio should never hide consequential decisions. It should expose what it plans to build, what permissions it needs, what it will connect to, how much it expects to consume and what you are approving.

# **8. My final architectural recommendation**

I would preserve your locked design and make the following product principle explicit:

**Miniapp Studio is an intent-to-software platform, not an intent-to-agent-execution platform.**

That means:

- Fine-grained intent produces focused, reusable Miniapps or extensions.
- Coarse-grained intent produces complete business-process Miniapps.
- OpenCode, Codex, Hermes and future harnesses provide interchangeable engineering labor through adapters.
- Studio remains the durable authority and coordinator.
- T1 supplies reusable, secure application capabilities.
- K1–K8 supply the frozen execution-safety foundation.
- Generated Miniapps execute business processes independently.
- GitHub remains source truth, human merge remains release authorization, and Studio deploys the exact qualifying artifact.
- Humans own operation after handoff.

**The real product opportunity is that users should be able to describe business outcomes at any level of detail, while Miniapp Studio takes responsibility for figuring out the appropriate software architecture and producing the working application.**

You should not have to decide whether a request needs a handler, a worker, a batch processor, a durable workflow, an LLM integration or a particular coding-agent harness.

That is the work Studio should absorb.

LOCKED — PRODUCT ARCHITECTURE

Miniapp Studio is now governed by the following product principle:

**Miniapp Studio is an intent-to-software platform, not an intent-to-agent-execution platform.**

The decisions are locked:

1\. **Two intent paths:** Fine-grained requests produce focused Miniapps or extensions. Coarse-grained requests produce complete business-process Miniapps.

2\. **One unified platform:** Both paths use the same Studio control plane, generation plane and Miniapp data plane.

3\. **Harness-neutral generation:** OpenCode is the initial supported harness. Codex, Hermes and future harnesses integrate through compatible adapters. No harness owns Studio authority or durable workflow state.

4\. **Studio owns orchestration:** It handles intent, clarification, planning, authorization, budgets, lifecycle, evidence, validation and deployment gates.

5\. **T1 provides application capabilities:** Reusable, secure-by-default Go application patterns and integrations.

6\. **K1–K8 remain frozen:** They provide the portable execution-safety foundation. No new Kernel primitives are implied.

7\. **Miniapps own business execution:** Generated applications operate independently of Studio and do not require a permanent coding-agent session.

8\. **Human-controlled delivery:** GitHub remains source truth; human merge authorizes release; Studio deploys the exact qualifying artifact.

9\. **Human ownership after handoff:** Studio's responsibility ends at verified deployment and handoff, not ongoing operation of the customer's business process.

10\. **Security by construction:** All generated applications and agent actions remain subject to the previously locked security architecture.

### **Governing design rule**

> The user describes the business outcome. Studio determines the appropriate software architecture, capabilities, execution model and engineering workflow. Coding agents implement within authorized boundaries. The resulting Miniapp executes the business process.

**This is the locked product direction for future Miniapp Studio architecture, roadmaps, implementation plans and coding-agent instructions.**

No implementation authorization or amendment to the frozen Kernel is implied.


## prompt

one of the advantages of Fly sandboxes (sprites) is its built-in connector support which is a massive win for developers saving them time on integration effort, how can Studio-generated apps leverage those sandboxes while still preserving the high security requirements, the goal is that we need to leverage Fly sprites and Fly Machines wherever applicable that will maximize those 2 Fly engines using the same maximal engine, minimal interface principle

## answer

I think this is a major opportunity for Miniapp Studio. **Fly Sprites should become more than coding-agent workspaces: they can also provide a secure integration execution layer for Studio-generated applications.**

The key is to use the two Fly compute engines for what each does best, and let Studio hide their operational complexity behind a small number of framework interfaces.

My recommendation is:

**Fly Machines execute the business application. Fly Sprites provide isolated execution and credential-mediated integration capabilities. Studio decides which capabilities each workload is allowed to use.**

There is one important technical distinction: Fly's current Connectors are explicitly designed for Sprites. They keep provider credentials in Fly's control plane and inject them when an authorized Sprite makes an API request. The public documentation does not establish equivalent direct Connector access from an ordinary Fly Machine.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



That distinction shapes the architecture.

# **1. Use both engines as complementary infrastructure**

Fly describes Sprites and Machines as sharing the Firecracker substrate, but serving different workloads. Sprites provide persistent, checkpointable, hardware-isolated environments that can sleep when idle. Machines provide stable, always-on execution for production applications.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

fly.io+1



I would assign them these responsibilities:

**Fly Sprites**

Isolated capability engine

[Run a Static Website · Fly Docs](https://images.openai.com/static-rsc-4/2OPAFGeuD5xzX7Ii0MxyeGsJAIWQvi4W2R8mTQq7xFtJGR9xER32j5DLg5cmIIO0F999MRiDpfl8DuMzCgL8iL6ub2YVNrAABPL1oXfGscT0DUUbR1Ol2eDjT5ejzHMwOgsR8AOyRbNZc4bybshMuYNPwkBqCt1EbzdmjYZUXns?purpose=inline)

[fly.io](https://fly.io/docs/languages-and-frameworks/static/?utm_source=chatgpt.com)

- Coding-agent workspaces.
- Build, test and security-testing execution.
- Untrusted code execution and previews.
- Access to Fly Connectors without exposing provider credentials.
- Optional application-specific integration services.

**Fly Machines**

Application execution engine

[Fly Machines · Fly Docs](https://images.openai.com/static-rsc-4/BaJ-MBO_9kYHcZplHFUcjpN4zPHkws343VJS84YEE1bSjAW3lzKRkWhDZHgPsTpdNAdG1aCzDM6YDk6isZMOV-AY_H-Yws-Da3V1oFmOGke4JSYVb5ll4n6cDbAJX-AgK5kXDxKsLgPhtFs8H-xZic71qBQo0WjZWdbY8_bmqUw?purpose=inline)

[fly.io](https://fly.io/docs/machines/?utm_source=chatgpt.com)

- Studio's durable control plane.
- Deployed Go Miniapp applications.
- HTTP APIs and webhook receivers.
- Durable workers and scheduled processing.
- Business-process execution and persistence integration.
- Latency-sensitive application services.

This does not mean every Miniapp needs both engines. Use a Sprite only when its isolation, checkpointing, sandboxing or Connector capability provides a concrete advantage.

It also preserves the existing product architecture: the generated Miniapp remains an independently executable Go application deployed to Machines, rather than becoming a coding-agent session.&#x20;

roadmap8.3.md



# **2. The missing piece: an application-specific Connector Sprite**

This is the main architectural opportunity.

Consider your voice-agent example. You want an application to:

- Receive customer calls.
- Summarize conversations using an LLM.
- Send Slack notifications.
- Create or update CRM records.

The main Miniapp should still run on a Fly Machine.

But Fly Connectors currently operate through Sprites. Rather than giving the Machine raw provider credentials, introduce an optional **Connector Companion Sprite**.

**Proposed runtime topology**

**Miniapp Runtime — Fly Machine**

The actual Go application. Owns business rules, authenticated users, tenant context, database transactions, authorization and K5–K8 effect safety.

Private, authenticated, narrowly scoped API

**Connector Companion — Fly Sprite**

A small trusted service with no coding agent, no Builder checkout and no production development tools.

It receives approved, typed integration requests.

**Fly Connector Gateway**

Injects stored provider credentials into authorized outbound API requests. The raw provider token never enters the Sprite.

**External services**

Slack

OpenAI

Anthropic

CRM

Email

Fly Connectors perform the credential mediation. The Companion Sprite provides a restricted, application-specific interface to that capability.

This is an architectural proposal, not a claim that Fly provides this companion service as a ready-made product.

### **Why this is preferable to giving the Builder Sprite production access**

The Builder Sprite runs arbitrary coding-agent commands, dependencies and generated code. It is deliberately a high-risk development environment.

Giving it production Slack, CRM or payment credentials would turn a repository compromise or prompt injection into a potential business-data compromise.

The Connector Companion has a different security role:

- It does not run OpenCode, Codex or Hermes.
- It does not receive the application repository or arbitrary development commands.
- It has no direct access to Studio's authoritative database.
- It receives only specifically authorized integration requests.
- It can use only its assigned Fly Connector bindings.

**Builder Sprites and production Connector Sprites must be separate security identities.**

# **3. Use the Connector capability without surrendering application security**

Fly Connectors are powerful because they solve a problem developers normally have to solve themselves: storing API credentials, injecting them into requests, refreshing OAuth tokens and restricting which environments can use them.

The current Fly model offers several useful controls:

| Fly capability                            | How Studio should use it                                            |
| ----------------------------------------- | ------------------------------------------------------------------- |
| Credential stays encrypted outside Sprite | Never distribute raw provider credentials to agents or Miniapp code |
| Per-Sprite identity                       | Bind connections to specific application or integration workloads   |
| Default-deny access                       | Require explicit Connector grants                                   |
| Name-prefix and label restrictions        | Separate Builder, CI, test and production integration Sprites       |
| Endpoint path allow/block patterns        | Restrict each Connector to necessary API endpoints                  |
| OAuth token refresh                       | Avoid implementing provider token refresh in every Miniapp          |
| Connector discovery                       | Let the coding agent discover already-authorized integrations       |

These are documented Fly Connector capabilities.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



There is also a useful recent improvement: since December 3, an agent can run:

```
sprite-env connectors find slack
```

The result distinguishes connected, restricted, available and unavailable connectors. That can considerably reduce the amount of manual integration discovery required during development.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly.io Changelog



I would make this part of Studio's harness instructions, but with one important rule:

**Finding a connector does not authorize its use.**

The coding agent can discover what is available. Studio determines what is approved. The human controls the necessary provider consent and permission expansion.

### **The four layers of integration security**

For a production Miniapp, I would require four independent checks:

1. **Fly Connector authorization:** Is this particular Sprite allowed to use this connection?
2. **Provider authorization:** Does the provider credential have the necessary OAuth scopes or API permissions?
3. **Miniapp authorization:** Is this authenticated user or workload allowed to perform this business action?
4. **Effect safety:** Can the operation be executed without duplication, and can an ambiguous outcome be reconciled?

The Connector is not a substitute for the other three.

For example, permitting a Slack API path does not necessarily mean the application should allow notifications to every channel. The Miniapp must still validate the destination and business authorization. Fly's documented path restrictions should be treated as an infrastructure control, not an object-level authorization system.

Also, hiding an API token does not prevent an authorized but compromised Sprite from using the Connector to retrieve data or invoke permitted operations. Returned data needs its own access, logging and redaction controls.

## **4. What a generated Miniapp would actually do**

Let's use the voice agent again.

**Example: customer-service voice agent**

**Incoming call**

The Miniapp Machine receives the call and executes the application logic.

**Conversation processing**

The Go application invokes its approved model capability. The application authorizes access to the relevant customer records.

**Business decision**

Is human intervention required?

The application decides using its defined business rules.

**Summary**

Store the conversation summary in the application's own database.

**Escalation**

Check the authorization for the notification.

**Connector Companion Sprite**

Receives a typed, authenticated Slack-notification request. Verifies the permitted channel and operation, then uses the Fly Slack Connector.

**Slack notification delivered**

Notice what the application developer does not have to implement:

- Slack token storage.
- OAuth token refresh.
- Direct provider credential injection.
- A separate credentials database.
- Provider-specific secret rotation logic for that connection.

They implement the business operation. Studio and the Fly integration layer supply the infrastructure.

### **One important placement detail**

Machines can communicate with Sprites over a private network using the recently introduced Sprites-Fly6PN integration. Fly announced that Machines can resolve and reach a Sprite through `<sprite_name>._peer.internal`, after configuring the WireGuard peer.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly.io Changelog+1



I would investigate this as the preferred private Machine-to-Connector-Sprite path, rather than exposing a generic public integration proxy.

It should still pass a dedicated security and connectivity test before becoming a mandatory platform dependency.

# **5. How I would divide the workloads**

This is the placement policy I recommend for Miniapp Studio.

| Workload                        | Fly engine                    | Reason                                                                                      |
| ------------------------------- | ----------------------------- | ------------------------------------------------------------------------------------------- |
| Studio orchestrator             | Machine                       | Durable, always-on control plane                                                            |
| Coding-agent Builder            | Persistent Sprite             | Isolated workspace, checkpoints and development Connectors                                  |
| Independent coding tasks        | Task-isolated Sprite/worktree | Prevents concurrent tasks from sharing uncontrolled state                                   |
| CI and security testing         | Isolated Sprite               | Arbitrary code and malicious test execution containment                                     |
| Application preview             | Sprite                        | Convenient, persistent, reversible preview environment                                      |
| Production Miniapp API          | Machine                       | Stable application service                                                                  |
| Production durable workers      | Machine                       | Reliable business-process execution                                                         |
| Optional Connector Companion    | Dedicated Sprite              | Access to Fly Connectors without exposing provider credentials                              |
| Realtime voice/media processing | Machine                       | Avoids introducing an unverified sleeping-Sprite dependency into the latency-sensitive path |

This is not an arbitrary division. It follows Fly's own distinction between an agent's stable home and the sandbox where potentially dangerous code executes.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

fly.io+1



There is also a second possibility worth keeping open: some isolated, on-demand application tasks may be executed directly in Sprites. Sprites support services and can wake on incoming requests. However, I would not change the frozen default of deploying delivered Miniapps to Machines just to exploit that feature.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.fly.io\&sz=32)

Fly.io+1



### **Keep the Builder and Connector Companion separate**

[My AI Workflow as a Frontend Engineer - DEV Community](https://images.openai.com/static-rsc-4/pP2NaoS-3Yv_WWkuJdQFZzB78JfElvW-adqG4QUPLOpVMC_FQE1vsM8oH34Uz43BWKJ1AQUPFcEPp7lLHj8BTx5u2BxlbQLMvkqqWvLKE87lbliyLmoOX3CPQxl06dQvYrbXDBu133Ezj8a_i84h5DwBEfdeP-9Yy2lJhRfVYsg?purpose=inline)

**Builder Sprite**

Has repository, build tools and coding-agent sessions. It receives only development Connector grants, such as an approved GitHub repository and model API.

No production business connectors

[Isometric server rack in protective glass box. Data protection, cloud storage network and infrastructure.](https://images.openai.com/static-rsc-4/rnQSEjHWFVGPsvXh-IQK6eUxznJ-OPM67pVhW9DvsQg5ZWNi1yiOzOvrgQtxw8jSFh07bqmWjjfdE-XFr1VBZUbmoHN1X4ONdWqXwFswr4nYeblBrFy8bYCTc05PhwM7hTt2bbm0JrMRVzhCc5C2_Nnceg0AfEwhdnHjd7j0da6CqEeXXN--Ynqqx-yzZLVB?purpose=inline)

**Connector Companion Sprite**

Runs a narrow, trusted integration adapter. No autonomous agent, customer repository, general shell interface or broad development tools.

Restricted production Connector grants

I would provision a Connector Companion only where an application needs it, with a distinct security identity for each tenant/application trust boundary. I would not create one organization-wide Sprite holding every customer's production integrations.

# **6. What the minimal Studio interface should look like**

This is where your *maximal engine, minimal interface* principle becomes especially powerful.

The Miniapp developer should not need to learn the Fly Sprites API, Connector gateway URLs, Fly Machine lifecycle or WireGuard configuration just to build a business integration.

They should see a small collection of application capabilities.

For example:

```
type SlackNotifier interface {
    SendEscalation(ctx context.Context, notice EscalationNotice) error
}

type DocumentSummarizer interface {
    Summarize(ctx context.Context, input Document) (Summary, error)
}

type CRMContacts interface {
    Upsert(ctx context.Context, contact Contact) (ContactID, error)
}
```

These are illustrative T1-style contracts, not proposed new Kernel primitives.

Internally:

- T1 implements the typed provider adapters.
- The Miniapp runtime enforces business authorization.
- A Connector Companion handles authorized provider transport when needed.
- Fly Connectors handle credential mediation.
- Fly Machines execute the application.
- The existing Kernel handles identity, tenancy, authorization contracts and effect safety where applicable.

Most important: **do not expose an unrestricted generic HTTP proxy as the normal Miniapp integration interface.**

A business application should request `SendEscalation`, not `POST any URL with arbitrary headers and payload`.

That makes the integration interface small while preserving the full underlying capabilities of Fly.

### **Where connector configuration belongs**

I would bind connector configuration to the existing `studio-plan/v1` runtime contract and the immutable task approval envelope.

That record should identify:

- Provider and connection reference.
- Owning tenant, workspace and application.
- Development, test or production purpose.
- Permitted operations and provider scopes.
- Required data access and classifications.
- Rate, cost and request limits.
- Expiry and revocation conditions.
- The exact runtime artifact and policy revision using the connection.

Do not make MiniappSpec an authorization document or put raw credentials into it. Keep the existing distinction between user intent, policy, approval and runtime configuration.&#x20;

roadmap8.3.md

miniappspec_v3.md



# **7. Security conditions I would make non-negotiable**

There are several issues I would resolve before implementing this architecture.

**A. Fly Connector permissions are not end-user permissions.**

A Connector recognizes the Sprite's identity. It does not know which customer user initiated an action inside a Miniapp.

The Companion must authenticate the calling Machine and validate a short-lived, narrowly scoped authorization assertion, bound to the application, tenant, operation, destination, expiry and request identity.

The Miniapp itself must perform the actual user/object authorization first.

**B. Never make the Companion a general-purpose proxy.**

It must reject arbitrary URLs, arbitrary provider paths and unrestricted payloads. Expose typed, allowlisted operations with validated request schemas.

**C. Preserve multi-tenant credential isolation.**

Fly Connectors are configured at organization level, with access granted to specific Sprites. We need a proof that independent customers can maintain independent OAuth connections and scopes within the intended Fly organization topology.

Do not assume one shared Slack connection can safely represent hundreds of customer workspaces. If Fly's connection model cannot provide the necessary separation, use customer-specific Fly organizations or an appropriate isolated credential broker.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



**D. Do not assume Connectors support every integration protocol.**

Fly documents HTTP API Connectors. Custom API upstreams must be publicly reachable; private and loopback addresses are blocked. This makes them suitable for many SaaS REST integrations but does not establish support for every streaming voice, WebSocket or private-network integration.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



For real-time audio, telephony streaming or similarly latency-sensitive operations, keep the primary path on a Machine until a Connector-based alternative has demonstrated the required behavior.

**E. Keep effect safety in the Miniapp's own database.**

The Companion must not introduce another effect journal or workflow authority. The Miniapp's existing K5–K8 contracts and its own PostgreSQL persistence remain responsible for claims, idempotency, fencing, UNKNOWN outcomes and reconciliation.

The Companion is a restricted transport and credential-mediation component, not a second business runtime.

# **8. One implementation question worth answering before committing to the design**

Fly has recently expanded its Connector ecosystem substantially. Its current documentation lists GitHub, Anthropic, OpenAI, Slack, Fly Machines, Neon and community integrations, among others. Availability varies by organization.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+2



I would run a focused technical proof against the actual PithomLabs Fly organization:

| Proof                | What we need to establish                                                                   |
| -------------------- | ------------------------------------------------------------------------------------------- |
| Connector discovery  | Harness can discover configured and restricted providers                                    |
| Customer isolation   | Separate customer connections remain independent                                            |
| Sprite identity      | Only the intended Companion Sprite can use a production Connector                           |
| Endpoint restriction | Disallowed API paths are rejected                                                           |
| OAuth lifecycle      | Refresh, expiry and revocation behave correctly                                             |
| Machine-to-Sprite    | Private authenticated invocation works over Fly6PN                                          |
| Failure behavior     | Sleeping, unavailable or restarted Companions do not cause duplicate business effects       |
| Data protection      | Provider tokens and sensitive response data do not leak into logs, checkpoints or artifacts |

This should be a bounded T1/infrastructure proof, not a new Kernel design exercise.

# **My final architectural recommendation**

I would formally describe the model this way:

## **Miniapp Studio on Fly.io**

**One platform. Two compute engines. Three execution roles.**

**1. Control and orchestration**

Fly Machines host Studio's durable control plane.

**2. Isolated capabilities**

Fly Sprites host coding agents, untrusted execution, CI/security tasks and optional Connector Companions.

**3. Delivered business applications**

Fly Machines host independent Go Miniapps and their durable business processes.

**Developer-facing principle**

Miniapp developers declare business capabilities and required permissions. Studio selects the appropriate compute engine, provisions the necessary Connector access and enforces the security boundaries.

The most valuable outcome is that a developer can write a Miniapp that sends a Slack notification, summarizes a document with an LLM, updates a CRM and sends an email without individually implementing the infrastructure for four different credential systems.

But the resulting application does not receive unrestricted access to those four services. It receives four narrowly defined capabilities, with permissions and execution boundaries determined by Studio and enforced by the application and infrastructure.

**That is how I would maximize both Fly engines without sacrificing your security architecture:**

- Sprites give us powerful, isolated execution and credential-mediated integrations.
- Machines give us stable, durable application execution.
- T1 gives developers the minimal integration interface.
- T0 remains the authority for Studio operations.
- K1–K8 remain frozen.
- No raw production credentials enter coding-agent environments.

The important distinction is that we should exploit Fly Connectors as a native infrastructure advantage, rather than reinventing their credential-management functionality, while retaining independent Studio authorization for every consequential business operation.

**Maximum use of Fly's native capabilities. Minimum surface area exposed to Miniapp developers. No surrender of security authority.**

LOCKED — ARCHITECTURE DECISION

The **Fly Sprites, Fly Machines, and Fly Connectors architecture** is now locked as the target direction for Miniapp Studio.

## **1. Core principle**

**Maximum use of Fly's native capabilities. Minimum surface area exposed to Miniapp developers. No surrender of security authority.**

Fly Machines and Fly Sprites have distinct responsibilities. Studio chooses and orchestrates them; generated applications should not need to understand their infrastructure details.

## **2. Locked compute responsibilities**

| Component                       | Responsibility                                                             |
| ------------------------------- | -------------------------------------------------------------------------- |
| **Fly Machines**                | Studio control plane and production Miniapp execution                      |
| **Builder Sprites**             | Coding-agent workspaces, generation, development and previews              |
| **CI/security Sprites**         | Isolated testing, validation and adversarial execution                     |
| **Connector Companion Sprites** | Narrow, trusted, production Connector access for approved app capabilities |

Production Miniapps remain deterministic Go applications running on Fly Machines. We do not move production Miniapps into Sprites merely to gain Connector access.

## **3. Connector Companion architecture**

The production integration path is:

**Miniapp on Fly Machine**

Business logic, user authentication, object authorization and effect safety

Private, authenticated, delegated request

**Connector Companion Sprite**

Narrow typed operations; no coding agent, Builder checkout or unrestricted proxy

Authorized Connector invocation

**Fly Connector**

Credential injection and provider API access

**External provider**

Slack, Airtable and other approved services

The Companion exposes application-specific capabilities, not a generic HTTP proxy. For example, Miniapp developers use a typed capability such as `SlackNotifier.SendEscalation`, not unrestricted access to Slack's API.

## **4. Locked security rules**

1. **No production connectors in Builder Sprites.** Development and testing connectors must be separately scoped and use non-production credentials.
2. **Default deny.** Fly Connector access is restricted by Sprite identity, labels or name prefixes, endpoint paths and provider-side scopes.
3. **No credential exposure.** Provider credentials remain under Fly Connector's credential-management boundary, not in generated code, prompts, MiniappSpec or artifacts.
4. **No implicit authorization.** A Fly Connector grant does not authorize an end user to perform a business operation.
5. **Delegated authority is narrow.** Companion requests must be authenticated and bound to the tenant, app, provider, operation, resource, expiry and idempotency context.
6. **No second effect authority.** The Miniapp's own Postgres-backed K5–K8 contracts remain responsible for durable effect state, idempotency, retries and reconciliation.
7. **Tenant isolation is mandatory.** Never assume one shared provider connection safely represents independent customer tenants.
8. **No new Kernel primitive.** This is T1/userland infrastructure, not a reason to expand K1–K8 or introduce K9.

## **5. Developer experience**

Miniapp developers receive stable, typed application capabilities. Studio and T1 handle the infrastructure decisions:

- Discovering available provider Connectors.
- Mapping business capabilities to provider operations.
- Configuring approved Connector bindings.
- Applying authorization and tenant boundaries.
- Managing credentials and provider scopes.
- Handling durable effects and failure semantics.

Connector discovery is not Connector authorization. An available Connector is not automatically an approved capability.

Connector bindings belong in the existing `studio-plan/v1` runtime contract and approved authorization envelope, not in MiniappSpec.

## **6. Explicit proof gates**

These are implementation prerequisites, **not reasons to reopen the architectural direction**:

| Proof gate                       | Required evidence                                                                                                        |
| -------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| Machine → Sprite connectivity    | Prove Fly6PN private connectivity, authentication, lifecycle and failure behavior                                        |
| Multi-tenant Connector isolation | Prove independent customer OAuth connections and resource isolation in the intended Fly organization topology            |
| Companion authorization          | Adversarially verify tenant, app, operation, resource, destination, expiry and replay restrictions                       |
| Connector lifecycle              | Prove credential refresh, revocation and failure handling                                                                |
| Runtime suitability              | Measure latency, availability, concurrency and wake/sleep behavior                                                       |
| Streaming suitability            | Keep real-time voice, WebSocket and media paths on Machines until Connector/Companion streaming behavior is demonstrated |

If Fly's native Connector model cannot provide the required tenant isolation, we must use a suitable isolation boundary or an app-owned credential broker. We must not weaken tenant security to preserve architectural convenience.

## **7. What this decision does not authorize**

This locks the architecture, not its implementation. It does not authorize repository modifications, commits, pushes, deployments, or changes to frozen Kernel contracts.

**Final architectural rule:**

Miniapp Studio owns the authority and lifecycle. Fly Machines run the business applications. Fly Sprites provide isolated execution. Fly Connectors provide protected provider access. T1 makes those capabilities usable through small, typed contracts. The generated Miniapp retains its own business authorization and durable effect authority.

**Architecture direction locked.**&#x20;


## prompt

what exactly are the benefits of MCP support in Miniapp Studio per our vision above


## answer

MCP's biggest benefit to Miniapp Studio is **making the generation and control planes interoperable with external tools without hard-wiring Studio to one coding-agent harness or one vendor integration**.

It helps Studio turn a user's intent into a working, tested, deployable application. It does **not** replace Studio's authority, the Miniapp runtime, or the provider-integration architecture we just locked.

The key distinction is:

- **MCP supports how Studio and its coding agents work.**
- **T1 capabilities and Fly Connectors support how generated Miniapps work after deployment.**

That separation is important to the product vision: the customer receives an independent business application, not an application that needs a coding agent or an MCP session to keep functioning.

## **1. The concrete benefits**

### **A. Coding-agent portability**

This is probably the most important benefit for our architecture.

We start with OpenCode, but our vision explicitly allows us to replace or add Codex, Hermes and other coding-agent harnesses.

Without a common integration protocol, each harness tends to need its own integrations for GitHub, documentation, databases, deployment tools, testing infrastructure and other services.

With MCP, we can expose approved tools and contextual resources through a common interface. Different MCP-capable harnesses can consume those capabilities without Studio having to redesign its entire integration layer for each one.

**Result:** We can change the coding-agent engine without rebuilding the Studio platform around it.

MCP provides standardized tools, resources and prompts, with capability discovery and protocol negotiation.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



### **B. Agents can work with real project context**

Instead of relying entirely on large prompts containing copied documentation, agents can retrieve the information relevant to their current task.

For Miniapp Studio, examples include:

| Context                         | What the agent gains                                      |
| ------------------------------- | --------------------------------------------------------- |
| Architecture documents and ADRs | Current architectural decisions and constraints           |
| GitHub repository               | Source code, issues, PRs and project structure            |
| PostgreSQL / Neon               | Approved schema and database information                  |
| Fly.io                          | Approved infrastructure information and deployment status |
| Test infrastructure             | Test results, failures and diagnostic evidence            |
| Box                             | Approved project instructions and planning documents      |

MCP resources make contextual data accessible through a standardized interface. Tools allow the agent to perform structured operations against connected systems.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



This makes the coding agent less dependent on manually assembled context and reduces the temptation to guess about the actual repository or infrastructure.

### **C. One integration can serve multiple agents**

Imagine Studio has a GitHub MCP integration.

OpenCode can use it today. Codex or Hermes can use the same integration later, provided their harnesses support the relevant MCP capabilities.

The same principle applies to Box, Slack, Fly, Neon and other approved services.

We avoid building a separate collection of tool implementations for every coding agent.

This is particularly valuable because **the coding-agent harness is replaceable, but Studio's integrations and authority should remain stable.**

### **D. Better task execution and verification**

MCP can give an agent structured access to operations such as:

- Inspecting repository state and project configuration.
- Retrieving relevant documentation and implementation plans.
- Running approved test and validation commands.
- Inspecting test results and CI failures.
- Gathering deployment and infrastructure diagnostics.
- Preparing GitHub changes within its authorized scope.

That makes the agent more capable of completing a phase with actual evidence rather than simply reporting that it believes the work is done.

However, MCP does not decide whether a phase has passed. **Studio's own validators remain the acceptance authority.**

### **E. A more extensible integration ecosystem**

We do not have to implement every integration ourselves.

We can use suitable existing MCP servers and create specialized Studio-owned servers where our governance, workflow or security requirements demand them.

This allows Studio to gain integrations incrementally without allowing its core architecture to become dependent on any one provider's proprietary API.

## **2. How this fits our three-plane architecture**

**Studio control plane**

Authority

Uses approved integrations to coordinate projects, retrieve instructions, manage lifecycle, maintain state, enforce authorization, collect evidence and control delivery.

**Coding-agent generation plane**

MCP's primary value

OpenCode, Codex, Hermes and future harnesses use MCP tools and resources to investigate, implement, test and prepare deliverables.

**Miniapp data plane**

Independent runtime

Generated Go applications run independently on Fly Machines, using T1 capabilities and their own authorization and durable effect contracts.

The crucial boundary: MCP must not turn the coding agent into Studio's control plane, or make a deployed Miniapp dependent on the coding agent.

Studio's durable outer orchestration loop remains responsible for approvals, lifecycle, retries, state and reconciliation. MCP is an integration protocol used within that architecture.

## **3. An additional opportunity: MCP as an output of Miniapp Studio**

There is another interesting product opportunity.

So far, we've considered MCP as a way for Studio and its coding agents to use external capabilities. But Studio could also generate Miniapps that expose selected business capabilities through an MCP server.

For example, suppose a customer asks:

> Build a customer onboarding application and make its capabilities available to our internal AI assistants.

Studio could generate a Miniapp with application operations such as:

| Exposed MCP capability           | Business purpose                  |
| -------------------------------- | --------------------------------- |
| `get_customer_onboarding_status` | Retrieve onboarding status        |
| `create_onboarding_case`         | Start an onboarding process       |
| `get_missing_documents`          | Identify outstanding requirements |
| `request_document_review`        | Initiate an authorized review     |
| `get_onboarding_summary`         | Retrieve a business summary       |

Other MCP-compatible AI systems could interact with that Miniapp through a standardized interface.

This makes the generated application potentially useful beyond its own UI.

**But this should be an optional application capability, not a mandatory feature of every Miniapp.** Its operations still go through the Miniapp's normal authentication, object authorization, tenant boundaries and K5–K8 effect safety.

## **4. What MCP must never become**

This is where our security architecture matters most.

| MCP is                                     | MCP is not                                  |
| ------------------------------------------ | ------------------------------------------- |
| A standardized integration protocol        | Studio's authority system                   |
| A tool-discovery mechanism                 | Permission to execute every discovered tool |
| A way to retrieve contextual resources     | A trusted source of policy                  |
| A way to invoke structured operations      | A durable workflow engine                   |
| A way to connect different agent harnesses | An agent identity or authorization system   |
| An extensibility mechanism                 | A substitute for T1 capabilities            |

The protocol itself does not guarantee that a tool is safe or that the caller is authorized to perform its business operation. MCP's own security guidance calls for application-level authorization, consent and access controls.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+2



Our existing security decision therefore applies:

- T0 decides whether an operation is authorized.
- T1 provides safe, reusable application contracts.
- MCP transports the approved interaction.
- Studio records authoritative evidence.
- Human approval remains necessary wherever our approved policy requires it.

An agent must not gain GitHub merge, production deployment, secret access or policy-changing authority merely because an MCP server exposes a corresponding tool.

## **5. How I would prioritize MCP in Studio**

RECOMMENDED PRIORITY

| Priority | Capability                                  | Why                                                                |
| -------- | ------------------------------------------- | ------------------------------------------------------------------ |
| 1        | Harness-compatible MCP client integration   | Enables agent portability                                          |
| 2        | Scoped project context and resource access  | Improves agent accuracy                                            |
| 3        | Controlled GitHub, Box and Slack operations | Supports the actual project lifecycle                              |
| 4        | Approved Fly, Neon and testing operations   | Enables implementation and verification                            |
| 5        | Studio-owned MCP server                     | Makes Studio capabilities consumable by other approved clients     |
| 6        | Optional Miniapp MCP endpoints              | Makes generated business capabilities available to external agents |

I would not make every external integration MCP-only. Where a direct, native Go integration provides better reliability or control, Studio can use it behind the same internal capability boundary.

## **6. What does this mean for&#x20;**`task mcp:t2`**?**

I would keep its role separate from the larger product opportunity.

The outstanding MCP T2 evidence is a release-closeout dependency. It should establish confidence in the MCP implementation and its tested behavior; it does not, by itself, establish that all six capabilities above have been implemented.

I would not expand the v0.1.0 closeout scope just to pursue the broader MCP roadmap.

**My architectural conclusion:** MCP is valuable because it makes Miniapp Studio an extensible, harness-independent software factory. It allows different agents to use the same approved project capabilities, while Studio retains authority and generated applications remain independent after handoff.

That is exactly the kind of leverage we want from the principle we've established: **a maximal engine behind a minimal interface.**


## prompt

having discussed about security, the vision above and MCP support, how would you prioritize these after v0.1.0 release? the goal is to have Studio generate a working miniapp without end users worry about the technical details behind the scenes using the "maximal engine, minimal interface" principle, the ultimate aim is that users should only express their intent and let Studio, Fly and Neon and all the machinery required to do its thing by delivering the ultimate smooth optimal experience for the users 


## answer

My recommendation is to prioritize **the experience of getting a working Miniapp, not the infrastructure used to create it**.

The ultimate product should feel almost effortless:

> A user describes a business problem. Studio understands the desired outcome, figures out what needs to be built, builds it, tests it, provisions everything, deploys it, and hands over a working application. The user never needs to understand how any of that happened.

That is the real meaning of **maximal engine, minimal interface**.

I would organize post-v0.1.0 development around six priorities, with security operating as a mandatory condition across all six.

# **1. The experience we are actually building**

The desired customer journey should look something like this:

1 · User expresses intent

**"I need an application to manage our customer onboarding process."**

The user describes the business outcome, not a technical specification.

2 · Studio understands and plans

**"I understand what you need. Here's what the application will do."**

Studio identifies missing business information, reuses existing capabilities, and determines the appropriate solution.

3 · User approves meaningful decisions

**"This application needs access to your customer records and permission to send onboarding notifications."**

The user authorizes relevant data access, integrations, spending boundaries and consequential actions in ordinary business language.

4 · Studio does everything else

**Building → Testing → Provisioning → Deployment**

Studio coordinates agents, Sprites, Machines, Neon, Connectors, GitHub, validation and deployment.

5 · Working Miniapp delivered

**"Your application is ready."**

The user receives a working application, access instructions and a clear handoff. The application operates independently.

There should be no requirement for the user to choose Go, PostgreSQL, Neon, Fly Machines, Sprites, MCP, an AI model, a framework, a database schema, Docker or a deployment strategy.

Those are Studio's decisions.

One important distinction: the goal is not literally zero user involvement. Users must retain authority over sensitive data access, external account connections, spending limits and other consequential actions. But they should approve **business outcomes and permissions**, not infrastructure configurations.

# **2. My recommended post-v0.1.0 priorities**

## **Priority 1 — Build the first complete intent-to-Miniapp golden path**

Highest product priority

Do not start by expanding the number of features, providers, coding agents or infrastructure abstractions.

Start by proving that Studio can generate and deliver one genuinely useful Miniapp from an ordinary natural-language request.

The golden path should include:

| Stage                | What Studio must handle                         |
| -------------------- | ----------------------------------------------- |
| Intent intake        | Understand what the user wants                  |
| Clarification        | Ask only essential business questions           |
| Solution planning    | Determine what should be built                  |
| Capability selection | Reuse existing functionality where possible     |
| Generation           | Have the coding agent build the application     |
| Validation           | Independently verify functionality and security |
| Source control       | Manage the GitHub workflow                      |
| Infrastructure       | Provision the required Neon and Fly resources   |
| Deployment           | Deploy the exact approved artifact              |
| Handoff              | Deliver the application and transfer ownership  |

The first golden path should be narrow enough to finish, but complete enough to prove the architecture.

**Important:** Preserve the existing GitHub rule: GitHub remains code truth, and human merge authorizes release. Hide the technical workflow behind a straightforward review and approval experience; do not bypass the authorization boundary.

### **Exit criterion**

A non-technical user can provide an intent and receive a working, deployed Miniapp without using a terminal, configuring infrastructure or manually coordinating coding agents.

That is our first meaningful product milestone.

## **Priority 2 — Make security a paved road, not a collection of security features**

Mandatory release gate

I would not defer security until after the golden path.

The first golden path must already use the secure architecture. Its security coverage must then be completed and adversarially demonstrated before opening the platform to real customer data and broader production use.

I would organize this around our already-locked architecture.

| Boundary              | What must become automatic                                                                                              |
| --------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| T0 Trusted Kernel     | Platform identity, tenant authority, authorization, grants, revocation and authoritative audit                          |
| T1 Miniapp Foundation | Secure HTTP boundaries, object-level authorization, tenant-aware data access, validation and safe provider integrations |
| Builder execution     | Isolated Sprites, bounded network access, no production credentials                                                     |
| Runtime execution     | Secure Fly Machine deployment, workload identity and tenant isolation                                                   |
| Database              | Neon role isolation, RLS, migration controls and verified TLS                                                           |
| External integrations | Narrow capability grants, Connector restrictions and revocation                                                         |
| Artifact pipeline     | Dependency verification, provenance and exact-artifact deployment                                                       |

Three principles deserve particular attention.

**First: agents are untrusted.** A coding agent must never be allowed to grant itself permissions, change Studio policy or approve its own work.

**Second: generated applications are also untrusted until verified.** Their code must pass mandatory functional and security conformance checks, including object-level and cross-tenant authorization tests.

**Third: no production secrets in the Builder.** Fly's Connectors provide an important credential-protection mechanism for authorized Sprites, but Connector access remains distinct from application-level authorization.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



I would not introduce K9 or reopen frozen K1–K8. Strengthen T0, T1 and the infrastructure enforcement points instead.

## **Priority 3 — Build the Intent Compiler and Solution Planner**

This is arguably the most important intelligence layer in Studio.

The user should not need to know what kind of software they need. Studio should figure that out.

I would build a system that transforms:

**Natural-language business intent**

**Intent understanding and business requirements**

**Capability discovery and solution planning**

**Focused Miniapp**

A single capability or extension, such as a voice agent or notification service.

**Complete Miniapp**

An end-to-end business-process application, such as customer onboarding.

**Approved implementation plan**

The planner should automatically determine:

- Whether an existing capability already solves the problem.
- Whether a focused Miniapp or complete business application is appropriate.
- Which T1 capabilities and application patterns to compose.
- Which execution class and registration form are suitable.
- What data, integrations and permissions are necessary.
- What infrastructure, resources and runtime characteristics are needed.
- What tests demonstrate that the requested business outcome works.

Our existing A–D execution classes and API design v3 become important here.

The planner should also optimize for the simplest sufficient solution. It should not generate an entire software project when an approved reusable capability can meet the user's intent.

**The user sees the proposed business outcome. Studio owns the technical solution.**

## **Priority 4 — Automate Fly and Neon as one infrastructure engine**

Major operational leverage

This is where we turn the platform into something that feels almost magical to the user.

The user should not know or care whether a task needs a Sprite, a Machine, a Neon branch, a separate database role or a Connector Companion.

Studio should decide.

I would formalize the responsibilities as follows:

[Fly Io Icon & Logo | Dashboard Icons & Logos](https://images.openai.com/static-rsc-4/MYSRGb4BdIFRzsQ-m-PWzL-_MWF7IQ2EmnCja9kH_-0C-8xq7qHbSp7V3_0LRDsPoTvgIFNawN7yQYvUAC3QeZwIt0ZShY3HaZOzSfmsrxOmbEegxTBroVnWRljLUymZP7JHS8L7AVj4PF_J5SU0s_UMo7x5DoV-LRWdrLXQ69o?purpose=inline)

**Fly Sprites**

Isolated generation, agent execution, validation, previews and untrusted code.

[@fly.io on Bluesky](https://images.openai.com/static-rsc-4/pqF_6wd2_WofYk7RZUFmcHJrXmizpNsRsrRXlLPOSq0pIgb_zLhUveg_N_Q3n39RDgR5AP_mA_HeqFr2IHMA8SXrBl8B5VHPTjQ8hA0hwyWf26HbhII6Kw4FRhy6GX5HNFaMNUPEJcjCfTaAcnKIRvmet0lDChsEw8_fFYcMVAo?purpose=inline)

**Fly Machines**

Studio control plane and production Miniapp execution.

[Cloudflare D1 vs Neon vs Supabase](https://images.openai.com/static-rsc-4/tlFs0r3FPzK22EYDgBLmp_22ciqjxiCOpgrq5Ig1DYvzAuYAP_JcQphWoYXx5KC_-j8N9f87UKezm0qDIpXJQ1JSLcjLaq0kP6SLyb-UYaOVewWY3tAppGbMW8sUihP-5WpVbweR7z0GsD8kji6m183a6oQk44zkTwwTaDvc8XU?purpose=inline)

**Neon**

PostgreSQL provisioning, branches, roles, migrations and application data.

[Fly.io Reviews Oct 2025: Pricing & Features | SoftwareWorld](https://images.openai.com/static-rsc-4/CuiT-uv0kc8hHA18uKoixrQ0piD-OJO7i_E8l8tRQf6kuO1kUGBC5bL1yjx29DIlDbexP0lkdVy87pV-VEU-SbgxQxN1bPRI3acN4Cgoiwcnv5YxZZI8ytJJKrphVCFNHY7hubcMoay4uOjkpNc0V9nT9-8znxpsjUxKoGwxmHM?purpose=inline)

**Fly Connectors**

Credential-mediated provider access through narrowly authorized Sprites.

The automation should cover:

**Fly:** Sprite lifecycle, isolated workspaces, checkpoints, network restrictions, Machine provisioning, deployment, health verification and appropriate scaling.

**Neon:** Project and branch lifecycle, environment separation, secure role creation, migration execution, connection management, backup and recovery procedures.

**Integration:** Approved third-party connections, permission mapping, credential refresh and revocation, and tenant-specific isolation.

A couple of important implementation details:

- Fly documents Sprites as persistent, isolated Linux environments, with Connectors that mediate external credentials. These are precisely the capabilities we should exploit rather than recreate.&#x20;

  [image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

  Linux computers for agents+1

- Neon recommends that agents use branches rather than production databases, with restricted access and anonymized data when appropriate. Its role-creation behavior also deserves explicit scrutiny: roles created through its Console/API/CLI can receive elevated `neon_superuser` membership by default, so Studio's provisioning logic must not assume that a newly created role is automatically least-privileged.&#x20;

  [image](https://www.google.com/s2/favicons?domain=https://neon.com\&sz=32)

  neon.com+1



The user should see none of this complexity.

## **Priority 5 — Mature MCP support and harness portability**

Important enabler, not the main product

I would deliberately place MCP after the first successful golden path and core infrastructure automation.

MCP is strategically important, but it is not what customers ultimately buy. They buy a working Miniapp.

The first MCP investment should be in the generation plane.

I recommend:

1. A stable MCP client integration behind the coding-agent adapter.
2. A governed tool catalog for approved GitHub, Box, Slack, Fly, Neon and testing capabilities.
3. Per-project and per-phase permissions.
4. Standardized access to contextual resources, such as architecture decisions, plans and repository information.
5. Harness interoperability, proving that a second coding agent can use the same approved capabilities.

The current MCP specification supports resources, prompts and tools, but the protocol does not itself guarantee business authorization or safe tool execution. Those controls must remain with Studio.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



I would also distinguish three different MCP opportunities:

| MCP role                                                                         | Priority        |
| -------------------------------------------------------------------------------- | --------------- |
| MCP client for coding agents to consume approved tools                           | High            |
| Studio-owned MCP server exposing selected Studio capabilities to external agents | Later           |
| Generated Miniapps exposing selected business functions through MCP              | Optional, later |

The last one is especially interesting: it would allow a customer's other AI assistants to interact with the Miniapp using approved business capabilities.

But I would not make MCP a required dependency of every generated application.

Also, do not turn MCP into the Studio control plane. Studio should use its own authorized, deterministic provider adapters for critical provisioning and lifecycle operations. Fly's published MCP interface, for example, explicitly excludes general deployment workflows and application provisioning.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly



**MCP should make Studio more extensible, not more dependent on external agent infrastructure.**

## **Priority 6 — Expand the capability ecosystem and make both intent paths excellent**

Once the first golden path works reliably, broaden the range of things Studio can produce.

This includes:

- Focused capabilities and Miniapps.
- Complete business-process applications.
- Rich composition of existing T1 capabilities.
- More provider integrations and reusable patterns.
- More execution classes and API forms.
- Optional MCP interfaces for generated applications.
- More coding-agent harnesses.

The important thing is to build a compounding capability ecosystem.

Every successfully solved problem should improve Studio's reusable building blocks, so subsequent Miniapps require less bespoke implementation.

The platform should become progressively better at choosing when to reuse, compose, extend or generate.

# **3. The sequencing I would actually enforce**

Here is how I would govern the roadmap.

| Order | Workstream                     | Completion test                                                                                   |
| ----- | ------------------------------ | ------------------------------------------------------------------------------------------------- |
| 0     | Complete v0.1.0 closeout       | All existing release gates, including outstanding MCP T2 and BUG-C work, are closed with evidence |
| 1     | Golden intent-to-Miniapp path  | One non-technical user can receive a working deployed application                                 |
| 2     | Security enforcement           | All mandatory security gates pass adversarial verification before real customer production use    |
| 3     | Intent Compiler and Planner    | Studio reliably chooses the right solution without technical decisions from users                 |
| 4     | Fly + Neon automation          | Provisioning, execution, testing and deployment are automated                                     |
| 5     | MCP and harness portability    | A second harness can use the same governed integration capabilities                               |
| 6     | Capability ecosystem expansion | Both focused and complete application requests are handled reliably                               |

Security is not genuinely deferred to step 2: its existing T0/T1 and infrastructure invariants are embedded in step 1. Step 2 represents completion of the broader security evidence and external-production readiness gate.

I would also run a narrow feedback loop throughout: observe real intent submissions, identify where Studio asks too many questions, where it makes poor architectural choices, where generation fails, and where infrastructure or validation introduces unnecessary friction.

# **4. What the user interface should look like**

I would resist building a complicated developer dashboard as the primary customer interface.

The main experience should be an intent workspace.

**Miniapp Studio**

Concept

# **What would you like to accomplish?**

Describe the business problem. Studio will figure out the best way to solve it.

I want an application that...

Describe your desired outcome in your own words.

Create my Miniapp

**Studio takes care of**

Understanding intent

Choosing capabilities

Security and validation

Infrastructure

Building and testing

Deployment

You remain in control of access, permissions and important approvals.

The user can always inspect technical details, but they should be progressive disclosure, not the default experience.

The visible lifecycle should be simple:

**Understanding → Planning → Building → Testing → Ready**

No endless stream of agent logs, Docker output, database errors, Fly Machine IDs, MCP tool invocations or Git operations.

When something goes wrong, Studio should translate the problem into a meaningful message, recover where safe, and ask for intervention only when necessary.

# **5. What I would deliberately postpone**

There are several tempting directions that I would not prioritize yet:

| Defer                                                               | Reason                                                         |
| ------------------------------------------------------------------- | -------------------------------------------------------------- |
| Supporting many coding-agent harnesses immediately                  | First prove one reliable production factory                    |
| Building a large MCP server ecosystem                               | MCP interoperability is an enabler, not the product            |
| Generating MCP endpoints for every Miniapp                          | Only needed when a business use case warrants it               |
| Supporting every possible database and cloud                        | Neon and Fly are our chosen initial platform foundation        |
| Building a sophisticated infrastructure control panel for customers | It contradicts the minimal-interface principle                 |
| Full automation of every imaginable business workflow               | Prove a few valuable workflows before broadening               |
| Moving production applications into Sprites                         | Machines remain the production runtime                         |
| A permanently operating agent inside every Miniapp                  | Generated applications should be independent and deterministic |

This protects the project from becoming an impressive infrastructure platform that still requires technically sophisticated users to operate.

# **6. How we measure whether Studio is succeeding**

I would introduce a handful of product-level measures rather than measuring progress by the number of features implemented.

| Measure                                   | What it tells us                                           |
| ----------------------------------------- | ---------------------------------------------------------- |
| Intent-to-working-app time                | How quickly users receive actual value                     |
| Technical decisions required from users   | Whether complexity is truly hidden                         |
| Successful generation and deployment rate | Whether the software factory is reliable                   |
| Independent validation pass rate          | Whether applications actually satisfy requirements         |
| Security conformance rate                 | Whether automation is safe                                 |
| Recovery without human intervention       | Whether Studio can handle failures                         |
| Cost per successfully delivered Miniapp   | Whether the engine is efficient                            |
| Reuse rate of approved capabilities       | Whether the platform compounds its engineering investment  |
| Post-handoff independence                 | Whether Miniapps function without Studio or a coding agent |

I would establish baselines first rather than inventing percentage targets without actual operational data.

# **My strongest recommendation**

There is one strategic distinction I would make the foundation of all post-v0.1.0 decisions:

**Do not build Miniapp Studio to make coding agents better at coding. Build Miniapp Studio to make users independent of needing to know how software gets built.**

Coding agents are replaceable workers. MCP is an interoperability layer. Fly is the execution platform. Neon is the database foundation. T1 is the reusable application foundation. T0 is the authority boundary.

None of those is the product by itself.

The product is the ability to translate intent into a working, secure, maintainable business application with as little user effort as possible.

I would use this as the north star for every architecture proposal and implementation plan:

# **Intent in. Working software out.**

Studio determines the solution, assembles the machinery, governs the agents, validates the result, provisions the infrastructure, deploys the application and hands over ownership.

**The user owns the business intent. Studio owns the complexity of turning it into software.**

That is the platform I would build.&#x20;


## prompt

let me make this very clear, I do not want Studio to get bloated or go out of proportions, it should maximize the coding agents as the brains and the Studio-generated miniapps as the hands while Studio orchestrates everything, also I want Studio to be local-first so it knows when to leverage Fly sprites and/or Fly Machines from design to implementation to deployment to maintenance of miniapps across the entire software development lifecycle, got it? Would making Studio an MCP server itself the ultimate product we need to realize the vision? if you have better ideas, now is the time to elaborate your vision


## answer

Yes. And I think this clarification makes the vision substantially better. It also exposes an architectural decision we should make now, before Studio accumulates more components.

**Miniapp Studio should be a local-first, agent-powered software lifecycle orchestrator. It should not primarily be an MCP server, a cloud management dashboard, or another coding-agent framework.**

The three responsibilities should be unmistakable:

- **Coding agents are the brains.** They understand, reason, design, implement, investigate and recommend.
- **Studio is the conductor.** It understands the user's intent, coordinates agents, assigns work, chooses execution environments, enforces authority, validates outcomes and manages the entire software lifecycle.
- **Generated Miniapps are the hands.** They execute the actual business processes as deterministic, independent applications.

Fly and Neon provide the machinery. MCP helps connect the brains to tools and context. Neither should become the center of the product.

The experience we are after is:

**User expresses intent → Studio figures out the solution → agents build it → infrastructure is provisioned automatically → Studio verifies and deploys it → the Miniapp works → Studio continues maintaining the software.**

The user should not have to become a software architect, DevOps engineer, database administrator or AI-agent operator to achieve that.

# **1. The product I would actually build**

I would describe Studio as an **Intent-to-Software Lifecycle Engine**.

Not an autonomous agent that happens to write code. Not an MCP server that exposes a collection of tools. An orchestrator that can use different agents, tools and execution substrates to deliver and maintain software.

Its responsibility is to manage one continuous lifecycle:

## **01**

**Understand**

Interpret business intent and discover requirements.

## **02**

**Design**

Determine the simplest sufficient software solution.

## **03**

**Plan**

Decompose the solution into verifiable work.

## **04**

**Build**

Delegate implementation to the best available coding agents.

## **05**

**Verify**

Test functionality, security, reliability and cost.

## **06**

**Deliver**

Provision infrastructure and deploy the approved artifact.

## **07**

**Maintain**

Observe, diagnose, update, repair and improve the software.

This should be one lifecycle engine, not seven independent subsystems with seven competing workflow authorities.

And I would preserve the existing principle that coding agents are replaceable. OpenCode can be our initial harness; Codex, Hermes and others can become alternatives. Studio's lifecycle, security contracts and project state must not depend on any particular agent.

# **2. Local-first must be a fundamental architectural property**

This is where I would make a particularly important distinction.

**Local-first does not mean local-only. It means local is the default home of Studio, and cloud infrastructure is provisioned when the work genuinely needs it.**

I envision a small Go-based Studio application running on the user's computer.

It owns the primary interactive experience, project context, local workspace, task coordination and policy decisions.

It should be usable without first provisioning a Fly Machine or requiring an always-on cloud control plane.

That means:

- Projects can be opened, inspected and understood locally.
- Local repository state remains immediately accessible.
- Agents can work with local project context.
- Planning and suitable validation can happen locally.
- Remote work can be dispatched when local execution is unsuitable.
- Cloud operations can be queued when connectivity is unavailable.
- Once connected, Studio reconciles outstanding work with remote resources.

This does not force us to use local LLMs. The reasoning model may be hosted by a provider. What remains local-first is the project control experience and orchestration, not necessarily inference.

A critical distinction is that **model inference location and code execution location are separate decisions**. An agent can reason through a hosted model while executing untrusted code inside an isolated Sprite.

## **The three execution environments**

This is the heart of the design.

| Environment   | Studio should use it for                                                                                  |
| ------------- | --------------------------------------------------------------------------------------------------------- |
| Local machine | User interaction, project coordination, planning, local repository operations and lightweight execution   |
| Fly Sprite    | Isolated agent workspaces, implementation, builds, tests, previews, parallel workers and security testing |
| Fly Machine   | Production Miniapps and intentionally long-running services                                               |

Fly itself describes Sprites as persistent, hardware-isolated Linux environments, with checkpoints and sleep/wake behavior. Machines are positioned for long-running services and production workloads.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



I would use those native differences rather than flattening them into one generic compute abstraction.

## **3. One placement brain, not three separate infrastructure products**

Studio should have one component whose job is to answer:

**Where should this particular piece of work execute?**

I would call it the *Execution Placement Engine*. It is a policy-driven decision component inside Studio, not another standalone product or agent.

Its decisions should consider:

1. Security and trust level.
2. Whether code is untrusted.
3. Required compute and memory.
4. Execution duration.
5. Network and data locality.
6. Required persistence and availability.
7. Cost and customer budget.
8. Whether the activity needs to run while the user's computer is offline.

Here is how I would apply it throughout the lifecycle.

| Lifecycle activity           | Default placement                      | Reason                                          |
| ---------------------------- | -------------------------------------- | ----------------------------------------------- |
| Understand intent            | Local Studio + coding agent            | Lightweight, interactive                        |
| Architecture and planning    | Local Studio + coding agent            | No need to provision infrastructure             |
| Repository analysis          | Local, or Sprite for isolation         | Depends on trust and workload                   |
| Implementation               | Sprite for isolated agent work         | Safe, persistent workspace                      |
| Parallel coding tasks        | Multiple task-scoped Sprite workspaces | Independent execution                           |
| Local preview                | Local environment or Sprite            | Minimize setup friction                         |
| Unit and integration testing | Local or Sprite                        | Keep test execution isolated                    |
| Database integration testing | Sprite + isolated Neon branch          | Realistic environment without production access |
| Production deployment        | Fly Machine                            | Long-running application runtime                |
| Production database          | Neon                                   | PostgreSQL application data                     |
| Post-deployment diagnosis    | Coding agent in Sprite                 | Isolated investigation and reproduction         |
| Software updates             | Coding agent in Sprite                 | Build and validate changes safely               |
| Production application       | Fly Machine                            | Independent Miniapp operation                   |

I particularly like the persistent-project-Sprite approach already present in our architecture: one persistent project workspace, with task-isolated worktrees for individual assignments. It gives agents continuity without allowing parallel tasks to interfere with one another.

The key design principle is that Studio does not need to use Fly for everything. It needs to know precisely when Fly provides a real advantage.

**Local is the default. Sprite is the isolated worker. Machine is the production home.**

## **4. Maintenance must become part of Studio's responsibility**

There is one important change to our previous product boundary.

Previously, we defined Studio's responsibility as ending at deployment and handoff. Your latest clarification changes that: Studio should remain responsible for the software lifecycle after deployment.

I agree.

But I would carefully distinguish two kinds of responsibility:

Studio responsibility

**Maintain the software**

- Application health and technical failures.
- Security and dependency updates.
- Performance and resource utilization.
- Database migrations and compatibility.
- Regression investigation.
- Bug fixes and improvements.
- Deployment integrity and rollback.

Miniapp responsibility

**Execute the customer's business process**

- Customer onboarding.
- HR workflows.
- Payroll calculations.
- Notifications.
- Approvals and business rules.
- Data processing and application operations.

Studio maintains the software. The Miniapp executes the customer's business process.

That prevents Studio from becoming a giant business-process management platform itself.

### **The maintenance loop**

I would make this a permanent part of the architecture:

**Production Miniapp on Fly Machine**

Health, errors, performance, deployment and runtime signals

**Studio detects and classifies an issue**

**Coding agent investigates in an isolated Sprite**

Reproduce, diagnose, propose a durable fix

**Studio validates the proposed fix**

Tests, security checks, compatibility and evidence

**GitHub PR → Human authorization → Deployment**

Continuous lifecycle

The existing human-merge requirement remains intact. Agents investigate and prepare changes; Studio verifies them; the human retains release authority under the current policy.

There is also a practical consequence of local-first architecture:

**If the user's computer is switched off, a purely local Studio cannot continuously react to production events.**

I would not solve that by making the entire Studio cloud-dependent.

Instead, introduce an optional, very small Fly-hosted maintenance relay when always-on maintenance is enabled. Its responsibilities would be limited to receiving events, retaining pending work, and dispatching tasks under previously authorized policies.

It cannot grant itself authority, alter policy, approve deployments or bypass the human merge boundary. When it needs an actual coding agent, it dispatches a bounded task to a Sprite.

That gives us two operating modes:

- Local-first maintenance when the user runs Studio.
- Optional managed maintenance while the local Studio is offline.

The second mode should be an extension of the same lifecycle engine, not a second Studio.

## **5. MCP: make Studio both a consumer and a provider, not just a server**

Now to your central question.

**Would making Studio an MCP server itself be the ultimate product? No. But I absolutely would give Studio an MCP interface.**

The distinction is architectural, not cosmetic.

MCP is a protocol for communication between AI applications and servers that expose tools, resources and other capabilities. Its architecture explicitly places orchestration responsibility with the host application, while servers provide focused capabilities.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



That means MCP cannot replace Studio's durable orchestration, lifecycle management, execution placement, authority or evidence systems.

I would use MCP in three ways.

### **A. Studio consumes MCP capabilities**

Studio and its agent integrations should be able to connect to approved external MCP servers.

Examples include approved capabilities for GitHub, documentation, infrastructure and external services.

The important point is that Studio controls which capabilities are made available to which task.

### **B. Studio exposes a local MCP interface to its coding agents**

This is where I would make MCP a first-class integration.

A coding agent should be able to interact with Studio through a narrow, project-aware interface.

Examples:

| Tool or resource             | Purpose                                   |
| ---------------------------- | ----------------------------------------- |
| `studio.project.context`     | Retrieve approved project context         |
| `studio.plan.get`            | Read the approved implementation plan     |
| `studio.task.get`            | Retrieve assigned work and scope          |
| `studio.task.report`         | Report progress and findings              |
| `studio.evidence.submit`     | Submit test and validation evidence       |
| `studio.environment.request` | Request an approved execution environment |
| `studio.approval.request`    | Request human authorization               |
| `studio.lifecycle.status`    | Inspect lifecycle state                   |

These are illustrative interfaces, not a recommendation to immediately implement every operation.

An agent should not receive an unrestricted `fly.create_machine`, `neon.drop_database`, `github.merge_pull_request` or generic shell-administration tool simply because it uses MCP.

It should request capabilities through Studio. Studio makes the authorization decision.

### **C. Studio exposes a controlled MCP server to external clients**

This is the future-facing product surface.

Imagine using an external AI assistant and saying:

> Build an application to automate our customer onboarding process.

The assistant can discover Studio, submit the intent and follow the build process through its MCP interface.

Or another coding agent could ask Studio for project status, request a diagnostic investigation or submit a proposed maintenance task.

That is powerful because Studio becomes a reusable software-production capability rather than a tool tied to one UI.

But I would expose **business-level Studio operations**, not the entire machinery.

Fly has also announced a unified MCP server for managing Fly resources, including Machines, volumes, apps and Sprites, currently described as beta. That can be useful to our integration strategy, but we should not give coding agents unrestricted access to it.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly.io Changelog



My recommendation

Build the internal Studio capability interface first. Expose it through MCP for compatible agents. Later, expose a stable, authenticated remote MCP endpoint for external clients.

MCP should be an adapter over Studio's internal Go contracts, not the foundation of those contracts.

## **6. The architecture I would keep deliberately small**

I would resist creating a sprawling architecture with individual products for every responsibility.

I see one Studio Core with five responsibilities.

# **Miniapp Studio Core**

Local-first Go application. One durable lifecycle authority.

**1. Intent and Planning**

Understand the desired outcome, resolve requirements, choose reusable capabilities and produce an implementation plan.

**2. Agent Orchestration**

Coordinate OpenCode, Codex, Hermes and future coding agents through replaceable harness adapters.

**3. Execution Placement**

Choose local, Sprite or Machine execution according to workload, policy, security, cost and availability.

**4. Lifecycle and Authority**

Own task state, approvals, budgets, policy, tenant boundaries, evidence, validation, deployment and maintenance.

**5. Provider and Protocol Adapters**

Connect Fly, Neon, GitHub, MCP and other approved services through narrow typed interfaces.

**One lifecycle engine**

Intent → Design → Build → Verify → Deploy → Maintain

A few rules should prevent this from becoming bloated:

- No separate orchestration engine for each coding agent.
- No parallel durable workflow authority.
- No generic cloud abstraction that erases the differences between Sprites and Machines.
- No production coding-agent process embedded inside every Miniapp.
- No mandatory MCP dependency for generated Miniapps.
- No second security Kernel or expansion of frozen K1–K8.
- No generic multi-cloud ambitions before the Fly and Neon experience is excellent.

This is a small core with powerful adapters, not a collection of independent products.

# **7. What the user should actually see**

I would make the customer-facing Studio interface remarkably simple.

Four primary experiences are sufficient:

**Create**

"Describe what you want to accomplish."

Intent is the starting point. No technical configuration required.

**Review**

"This is what Studio plans to build, and these are the permissions it needs."

Business-level decisions and meaningful approvals.

**Progress**

"Your application is being built. The tests have passed."

Plain-language progress, not an endless stream of agent logs.

**Operate**

"Your application is healthy. Two updates are available."

Application lifecycle, health, maintenance and important interventions.

The underlying system can be extremely sophisticated. The interface should not be.

# **8. The development priorities I would now establish**

I would not rush into making a public MCP server or adding more Fly integrations. I would build the architecture in this order after v0.1.0.

| Order | Priority                                | Outcome                                                                            |
| ----- | --------------------------------------- | ---------------------------------------------------------------------------------- |
| 1     | Local-first Studio Core                 | Studio works locally without requiring an always-on cloud control plane            |
| 2     | Agent orchestration and harness adapter | Coding agents become interchangeable brains                                        |
| 3     | Local/Sprite/Machine placement engine   | Studio autonomously chooses the right execution environment                        |
| 4     | Complete intent-to-Miniapp path         | A user receives a working application from natural-language intent                 |
| 5     | Lifecycle maintenance                   | Studio can diagnose, repair, update and safely redeploy applications               |
| 6     | MCP integration                         | Agents consume Studio capabilities; external clients can eventually consume Studio |
| 7     | Capability ecosystem                    | Reusable solutions make future Miniapps progressively easier to generate           |

Security is a constraint on all seven, not an item that can be postponed.

The first complete golden path should already use the frozen security architecture and mandatory conformance tests. Broader adversarial evidence remains a production-readiness gate.

# **9. One important architectural issue: who owns Studio when the computer is offline?**

This is the one area I would explicitly design before implementation.

Local-first must not accidentally mean that shutting down the user's computer stops all lifecycle responsibilities.

I recommend two execution modes:

| Mode                     | Authority and operation                                                                             |
| ------------------------ | --------------------------------------------------------------------------------------------------- |
| **Local Studio**         | Primary user-controlled experience, project state, policy, interactive orchestration and local work |
| **Managed Studio Relay** | Optional always-on event reception and narrowly delegated background task dispatch                  |

The relay is not another complete Studio instance. It is a small remote extension for cases where continuous monitoring or maintenance is required.

Its authority must derive from explicit, signed, expiring delegation from Studio. Anything outside that delegation waits for the owner.

This preserves local-first control without pretending that an offline computer can perform continuous monitoring.

Also, local-first need not mean single-user forever. Team collaboration and remote access can be added as synchronization and delegated access capabilities without turning every installation into a mandatory centralized SaaS control plane.

# **10. My final vision**

I would describe the entire system this way:

# **Intent is the interface. Software is the outcome.**

**The user**

Describes the problem and approves meaningful business and security decisions.

**Miniapp Studio**

The local-first conductor: remembers the project, understands intent, coordinates work, chooses infrastructure, governs authority and manages the complete software lifecycle.

**Coding agents**

The interchangeable brains: reason, design, build, investigate, test and improve.

**Fly Sprites and Fly Machines**

The elastic execution machinery: isolated development and production execution.

**Neon and T1**

The data and reusable application foundations.

**Generated Miniapps**

Independent business applications that execute the work customers actually care about.

I would add one north-star rule:

**Studio should never make the user operate the machinery that Studio exists to orchestrate.**

This has several consequences:

- The user should not choose between Sprites and Machines.
- The user should not need to select an AI coding agent.
- The user should not configure MCP servers.
- The user should not provision Neon databases.
- The user should not manually assemble a deployment pipeline.
- The user should not need to understand application maintenance.

The user expresses intent. Studio decides how to achieve it, within explicit authority and budget. Agents do the reasoning and implementation. The infrastructure supplies execution. Miniapps deliver the business outcome.

And one boundary deserves explicit recognition: **this vision extends our previous deployment-and-handoff endpoint into ongoing software lifecycle stewardship.** It does not make Studio responsible for running the customer's business processes; those remain in the Miniapps.

My strongest recommendation is therefore:

**Do not build an MCP server and call it Miniapp Studio. Build the local-first software lifecycle orchestrator, and make MCP one of the ways the world can interact with it.**

That is a much bigger product idea, but it does not require a much bigger core. It requires a very disciplined core with excellent agents, excellent placement decisions and excellent lifecycle automation.

I would use this as the basis for a revision to the canonical product vision and architecture roadmap, superseding the earlier assumption that Studio's responsibility ends at deployment and handoff.&#x20;