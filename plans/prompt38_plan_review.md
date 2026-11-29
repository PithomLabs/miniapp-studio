Adversarial review — Prompt 38 execution plan
APPROVED
No structural blockers

Verdict: APPROVED WITH REQUIRED AMENDMENTS.

The five-phase execution plan is logically sound. It has the right order: inspect evidence first, consolidate reviews, establish the architecture baseline, produce traceable work packages, and adversarially review the final deliverables.

I would not redesign the five phases or delay the assignment. However, there are several amendments worth making before execution, particularly because integration architecture is now a first-class requirement.
1. What passes adversarial review
Area	Assessment
Five-phase sequencing	Pass
Z/Claude counted as one review	Pass
Independent DeepSeek review	Pass
Repository-first verification	Pass
F0 status not assumed	Pass
R0-min and W1-driven development	Pass
Work-package traceability	Pass
TODO and owner-decision registers	Pass
Scope restrictions and no implementation	Pass

The particularly important strength is the requirement that every finding ultimately maps to a work package, a TODO, or an explicit rejection with rationale. That prevents an attractive architecture document from becoming a collection of unimplemented recommendations. 
prompt38_plan.md

The five phases also have clear responsibilities and a bounded final report. 
prompt38_plan.md

2. Required amendments
These do not require changing the five-phase structure.
A. Expand Phase 1's integration source inventory
The plan currently requires reading the roadmap reviews, Ultimate Roadmap, Mom-n-Pop plan, and category guidelines. 
prompt38_plan.md

It should explicitly include the previous integration work:
- miniapp-studio-implementation-plan-consolidated(2).md, especially §6.
- miniapp-studio-consolidated-direction-v2.md, especially §7.
- miniapp-studio-consolidated-direction-v3.md, especially its integration sections.
- connectors.md.
- The new four-plane integration architecture discussion incorporated into Prompt 38.
Also require fresh inspection of Fly's official documentation, rather than relying only on the November 24 API contract recorded in an earlier plan.

This matters because Fly's current ecosystem documentation has evolved: it now describes different provider connectors, Composio tools, agent-specific integration packages, and other connection models. 

Fly+2

B. Make the four integration planes explicit architectural contracts
The plan already includes the four-plane model, but it needs to insist that each plane has independently defined identity, authorization, credential ownership, and execution context.
Plane	Required distinction
Coding-agent integrations	MCP, Skills, plugins, hooks, native agent integrations
Fly infrastructure	Fly MCP, APIs, CLI, SDK
Sprite API gateway	Fly-managed external API access for authorized Sprites
Miniapp business integrations	Go Connector Adapters, tenant Connections, F0 Credential Broker

The most important correction:

Do not require all coding-agent tool calls to pass through Miniapp's business runtime.

A developer's coding agent using authorized GitHub or Fly development tools is a different execution scenario from a customer Automation updating a CRM record.

The latter must use the Miniapp-governed path:

Automation → Capability → Connector Adapter → Tenant Connection → Credential Broker → Provider

It must also produce the relevant Effect and Evidence records.

The assignment should explicitly reconcile the older proposal that routed all Sprite-agent connector calls through runtime.Service with this separation. The old proposal must not silently become the universal integration architecture. 
miniapp-studio-implementation-plan-consolidated(2).md

C. Add connector authority and isolation classification
This is an important security issue that the integration design must not overlook.

A Fly Connector's Sprite access policy does not necessarily mean the downstream provider account is isolated per tenant.

For example, Fly's current documentation describes a Composio integration using a project API key whose permissions can cover multiple connected accounts. It also describes a Supabase integration whose service-role credential bypasses RLS. 

Fly

Therefore, require each integration design to declare:
- Which provider identity and account it uses.
- Whether its credentials are shared or tenant-specific.
- Which downstream accounts the credential can access.
- Whether it bypasses provider-side authorization controls such as RLS.
- Whether access can be restricted per tenant, per account, per operation, or only per Sprite.
- Its effective risk classification and permitted runtime environments.
Never treat permission to call a connector as proof of tenant-level isolation.
D. Strengthen integration acceptance tests
Add these mandatory scenarios to the integration track:
Scenario	Required result
Same provider connected to a coding agent and a tenant Automation	Separate identities and permissions
Sprite can access a Fly Connector	Does not automatically authorize a business Automation
Tenant A and Tenant B use the same provider	Their Connection and credentials remain isolated
Agent attempts an undeclared API operation	Rejected
Agent attempts to obtain raw provider credentials	Rejected
Automation executes a write	Governed by Capability policy, Gate and Effect
Provider credential is revoked	Subsequent execution fails closed
Connector has broad downstream authority	Risk explicitly surfaced; restricted use enforced

The integration design should also produce an agent compatibility matrix. Fly currently documents different support packages and integration mechanisms for different coding-agent clients; a single universal plugin assumption would be inaccurate. 

Fly+2

E. Correct the F0 close-out terminology
The plan properly requires verification of migrations 000031–000033 and Prompt36 state. 
prompt38_plan.md

One refinement: don't presume the purpose or status of each migration from its number. Inspect the actual filenames, SQL, migration history, and live evidence independently.

Also, since F0 has already received an APPROVED verdict and live Neon verification, the implementation roadmap should describe this as F0 baseline verification and residual-gap assessment, not a new F0 implementation phase.

Only actual outstanding gaps should become work packages. Do not reopen completed remediation without contradictory evidence.
3. Final decision
Prompt 38 execution plan
Approved

No structural blockers. Preserve the existing five-phase execution sequence.

Required before execution: incorporate amendments A–E into the assignment plan. They refine source coverage, integration boundaries, security requirements, acceptance tests, and F0 status discipline. They do not require another owner approval cycle.

One final architectural principle should be written into Prompt 38:
Miniapp Studio must be independent of any particular coding agent, external connector gateway, or provider ecosystem. Agents are replaceable clients, connector gateways are replaceable infrastructure, and provider adapters are replaceable implementations. The platform owns tenant authorization, capability contracts, execution governance, and evidence.

That is the integration architecture worth building toward.

My recommendation: proceed with Prompt 38 after incorporating these amendments.