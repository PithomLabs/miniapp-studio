**Direct answer: No — not for production, and it violates the architecture. It can work for a Hacksgiving demo with specific precautions, but it is not safe as the permanent home for Miniapp Studio.**

The question conflates two things that the Miniapp Studio architecture deliberately separates: the **control plane** (Studio, which holds the authoritative record of all tenant data, approvals, credentials, and deployment state) and the **execution plane** (Sprites, which run untrusted agent code and agent-generated applications). Putting Studio on a Sprite collapses that boundary, and the security consequences are severe.

---

## Why it is not safe

### 1. Sprite URLs have no authentication by default

Fly's own documentation is explicit: *"Public means no authentication: anyone with the URL reaches whatever the HTTP service serves. Don't make a URL public if it exposes secrets, tokens, or internal endpoints, and put your own auth in front of anything real."* The Sprites service skill reinforces this: *"Never expose secrets, environment dumps, arbitrary files, unfiltered logs, or debug/admin endpoints"* and *"Confirm before creating a new public surface."*

If you make the Studio UI accessible to users outside your Fly organization, you must either:
- Make the Sprite URL public (no auth — anyone with the URL reaches Studio), **or**
- Keep it private (org members only — external users cannot access it without a Fly bearer token, which is impractical for a browser-based multi-tenant SaaS UI).

Neither is acceptable for Studio, which holds every tenant's conversations, approval decisions, artifact digests, and deployment records.

### 2. Studio is the control plane; Sprites are the execution plane

The architecture (from `writeup2.md` and `roadmap4.md`) is unambiguous:

| Component | Runs on | Trust level | Holds |
|---|---|---|---|
| **Miniapp Studio** | Fly Machines | Trusted production | Authoritative tenant data, approvals, credentials, deployment records |
| **Builder Sprite** | Fly Sprites | Untrusted | Agent code, checkouts, temporary artifacts |
| **Runtime Sprite** | Fly Sprites | Untrusted | Deployed applications |

The whole point of the split is that **Sprites are assumed compromised**. A malicious repository, a prompt-injected document, or a buggy agent can compromise a Sprite. If Studio lives on the same Sprite, that compromise becomes a compromise of the entire platform — every tenant, every approval, every deployment record.

### 3. Sprites are not designed for multi-tenant web serving

Sprites provide Firecracker isolation and a public HTTPS URL, but they are not a multi-tenant web server environment. They lack:
- Session management and CSRF protection for browser-based UIs
- Rate limiting and DDoS protection at the application layer
- WAF or request filtering
- Tenant-aware request routing (Sprites are per-organization, not per-tenant)
- The operational controls (logging, monitoring, alerting) that a control plane requires

The Sprites documentation itself frames the URL as suitable for *"demos, webhooks, or non-sensitive work"* — not for hosting the platform's authoritative record.

### 4. The trust boundary is inverted

In a correct architecture, the control plane **pulls** from the execution plane. Studio dispatches tasks to Sprites; Sprites report evidence back to Studio. The control plane never trusts the execution plane to host it.

Putting Studio on a Sprite inverts this: the execution plane now hosts the control plane, and the control plane's credentials (Fly API tokens, Neon connection strings, tenant encryption keys) become reachable from the same environment that runs untrusted agent code. This is the exact failure mode the architecture was designed to prevent.

---

## When it *can* work (and how to mitigate)

For the **demo**, where the judges need to see Studio running and the data is synthetic or limited to one design partner, a Sprite-hosted Studio is pragmatic. If you do it:

1. **Keep the Sprite URL private** (org members only). Do not make it public.
2. **Put your own authentication in front** — a simple bearer token gate, or a magic-link flow — so that even org members cannot access it without a second check.
3. **Use synthetic or throwaway data** — no real tenant credentials, no real approval records, no production Neon connection strings.
4. **Explicitly label it as a demo surface** — in the UI, in the README, in the pitch: *"This is a demo instance of Studio. Production Studio runs on Fly Machines."*
5. **Rotate all credentials after the demo** — the Sprite will have held Fly API tokens and Neon credentials for the demo; rotate them and destroy the Sprite when the demo is over.

The judges will not penalize you for running Studio on a Sprite for the demo. They will penalize you if you claim it is the production architecture.

---

## The correct production architecture

Studio belongs on a **Fly Machine**, not a Sprite:

```
┌──────────────────────────────────────────────────────┐
│  Fly Machine — Miniapp Studio (Control Plane)       │
│  • Multi-tenant web UI (authenticated, CSRF, WAF)   │
│  • Tenant-scoped conversations, approvals, artifacts │
│  • Credential broker (Fly API, Neon, provider keys)  │
│  • Deployment orchestration                          │
└───────────────────────┬──────────────────────────────┘
                        │  governed dispatch
                        ▼
┌──────────────────────────────────────────────────────┐
│  Fly Sprites — Builder & Runtime (Execution Plane)  │
│  • Agent code, checkouts, temporary artifacts        │
│  • Deployed miniapp applications                     │
│  • NO Studio, NO credentials, NO approval records   │
└──────────────────────────────────────────────────────┘
```

The Fly Machine has:
- A stable, authenticated web surface (Fly's edge TLS + your auth).
- A private network connection to Neon.
- No agent code, no untrusted repositories, no prompt-injected documents.
- The credentials it needs, scoped to the control plane only.

The Sprites have:
- Firecracker isolation.
- No control-plane credentials.
- No approval records.
- No tenant data beyond what the specific task needs.

**This is the architecture the roadmap already specifies.** The question of whether to expose Studio on a Sprite is answered by the architecture: you don't, because the architecture says Studio runs on a Machine.

---

## The bottom line

**Safe for demo (with private URL, own auth, synthetic data, explicit labeling) — yes. Safe as the production architecture — no.** The control-plane/execution-plane separation is not a design preference; it is the reason the platform can claim tenant isolation, approval durability, and credential safety. Putting Studio on a Sprite would undermine all three.

If the demo requires Studio to be reachable by external judges, use a Fly Machine with a public URL and your own authentication. If the demo budget only allows a Sprite, keep it private and scope the demo to what a private URL can support. Either way, do not present the Sprite-hosted Studio as the production architecture — the judges will see through it, and the architecture you have built deserves better than that.


## prompt

tell me the security posture of Fly Sprites (sandbox) as persistent Linux environments for development and agents from the perspective of four environments (dev, preview, staging and prod)

## answer

Fly Sprites security posture across dev, preview, staging and prod
My overall assessment: Fly Sprites provide a strong execution-isolation boundary for development and autonomous coding agents. They are not, by themselves, a complete environment-security model. Their most important security characteristics are hardware isolation, persistent writable state, configurable outbound networking, and external service connectors.

For Miniapp Studio, I would use Sprites extensively in the development lifecycle—but I would not treat one persistent Sprite as a safe workspace that can freely move from development to production.
1. What security does a Sprite actually provide?

Strong isolation foundation
 Requires configuration

Security property	Fly Sprite behavior	Assessment
Compute isolation	Each Sprite is a Firecracker microVM with its own kernel, CPU/memory allocation and network namespace	Strong
Filesystem isolation	Its own persistent ext4 filesystem	Strong boundary; persistence increases the need for hygiene
Persistence	Files, packages, repositories and on-disk databases survive sleep	Convenient, but creates a long-lived compromise surface
Checkpoint and restore	Whole-filesystem, copy-on-write checkpoints; automatic checkpoints are available	Excellent recovery mechanism, not a security guarantee
Outbound network	Unrestricted by default; external network policy can impose a domain allowlist	Must be configured
Credentials	Connectors can make external calls without giving provider credentials to code inside the Sprite	Valuable, but does not prevent misuse of connector permissions
Inbound access	Sprite URL is private by default; it can be made public	Keep private except for deliberate previews and webhooks

Fly describes the isolation as hardware-based, rather than relying only on process or container namespaces. That makes Sprites meaningfully different from simply putting an agent in a conventional container. 

fly.io+2

The important qualification is that isolation controls where code runs; it does not decide what the code is allowed to do. An agent can remain completely inside its microVM and still delete its project, push unwanted code, abuse an authorized connector, or send data to an allowed external destination. Fly explicitly distinguishes host isolation from permission control. 

fly.io+1

2. The four-environment security model
The key architectural distinction is that preview is untrusted code evaluation, staging is trusted release verification, and production is controlled execution. They should not share the same persistent workspace or credentials.
Development
Recommended

LONG-LIVED SPRITE · HUMAN + AGENT DEVELOPMENT

Use a persistent Sprite per developer/project. This is where agents can install dependencies, modify repositories, run builds, debug, and retain their working context.

Controls: Dev-only credentials, synthetic or development data, restricted Git permissions, and an outbound allowlist for required Git, package registries, model APIs and development services. No production credentials or deployment authority.

Keep a known-good checkpoint and regularly review persistent state. A developer Sprite should be treated as a mutable workspace, not as a trusted release artifact.

Preview
Recommended with strict isolation

SHORT-LIVED SPRITE · UNTRUSTED CODE

Treat every unreviewed pull request, generated code change and agent experiment as potentially hostile. Use an independent Sprite for each preview or isolated execution task, created from a known-good baseline.

Controls: No production secrets, no access to development or staging databases, synthetic data, tighter egress restrictions, private URLs by default, and limited Git permissions. Expose a preview URL publicly only when needed, with appropriate application-level authentication.

Destroy the execution environment when its task is complete, retaining only reviewed source changes, test results and required evidence. Do not promote its filesystem or checkpoint into staging.

Staging
Restricted access

DEDICATED TEST ENVIRONMENT · RELEASE VERIFICATION

Run the staging application on a separate Fly Machine deployment. If a Sprite is needed for QA agents, integration tests or diagnostic work, give it a separate staging identity and filesystem.

Controls: Staging-only credentials and database roles, staging provider accounts, controlled test datasets, restricted egress, and no production access. Agents may run approved tests and inspect staging results, but should not obtain production deployment credentials.

Staging should verify the actual immutable artifact intended for production—not a copy of someone's development workspace. Reset test data and verify the environment against a defined baseline.

Production
No persistent agent workspace

PRODUCTION FLY MACHINES · CONTROLLED RELEASE

Do not use a developer's persistent Sprite as production infrastructure. The production Miniapp should run on Fly Machines, with its own production database and application identity.

Controls: No general-purpose agent shell access to production, no production database credentials in Sprite filesystems, no unrestricted production connector, and no direct agent-controlled deployment. Release through a controlled pipeline using an approved artifact and explicitly authorized deployment identity.

For production diagnostics, a separate, isolated support Sprite could receive read-only logs and metrics. Any exceptional production mutation should go through a narrow, auditable capability with explicit authorization.

This distinction fits Miniapp Studio's existing responsibility boundary: agents build and verify Miniapps in isolated environments; deployed Miniapps own their runtime and business operations on Fly Machines.
3. The biggest risks are persistence, networking and credentials
These deserve more attention than the microVM boundary itself.
A. Persistent state means compromise can survive an agent session
Fly documents that a Sprite's filesystem persists across sleep, including installed packages, Git repositories and databases. Its checkpoints cover the entire writable filesystem, including files, permissions and on-disk databases. Restoring one replaces the filesystem with the saved state. 

Fly.io+1

That is excellent for development, but creates several risks:
- An agent can leave modified shell startup files, Git hooks, binaries, scripts or background service configurations.
- Malicious or compromised dependencies can remain installed between sessions.
- Credentials written to environment files, configuration files or local databases can survive long after the agent task ends.
- A checkpoint taken after compromise can preserve the compromise.
My recommendation: treat checkpoints as recovery points, not as proof of a clean environment. Keep a trusted baseline outside the writable workspace. Use a fresh Sprite when changing trust levels. Do not assume restoring a checkpoint reverses external actions, such as pushed commits, API calls or leaked credentials.
B. Outbound network access must be explicitly restricted
Important default configuration
Fly's agent-sandbox documentation says a Sprite starts with unrestricted outbound access. You can apply a domain allowlist from outside the Sprite, and code inside cannot widen that policy. 

Fly+1

I would implement the following approach:
Environment	Egress policy
Dev	Allow required development destinations
Preview	Narrow allowlist; no general-purpose internal service access
Staging	Only approved test, monitoring and staging service destinations
Prod support	Read-only telemetry destinations only

A subtle point: a domain allowlist is not equivalent to a complete data-loss-prevention system. A permitted Git host, model API or package registry could still become an unintended data-exfiltration route. Domain access should therefore be combined with minimal credentials, data minimization and application-level authorization.

I would also make testing of private network ranges, link-local addresses and cloud metadata endpoints an explicit acceptance gate rather than assuming the domain allowlist covers every such case.
C. Connectors improve credential isolation, not authorization
Useful security feature
Fly Connectors let code call external services through a connection ID. The provider credential does not have to enter the Sprite. Fly documents GitHub, Slack and OpenRouter examples, as well as connections to other HTTP APIs. 

Linux computers for agents+1

This is an important improvement over putting long-lived API tokens into .env files.

But there is a critical distinction:
- The agent might not be able to extract the underlying credential.
- The agent can still potentially exercise the permissions granted through that connector.
For example, a GitHub connector authorized to push code can still be misused to push unwanted changes. A Slack connector may still send unauthorized messages.

I would use separate connections for each environment, with the smallest possible scopes. Dev should not have the production deployment connection. Preview should not inherit a developer's broad GitHub or Slack permissions. Production support should default to read-only.
D. Public URL exposure must be deliberate
Fly's current Sprite documentation says URLs are private by default, requiring an authentication token. They can be made public, which exposes the Sprite's HTTP service to the Internet. 

Fly.io+1

That makes the private-by-default behavior useful for developer environments.

For preview applications, do not confuse the fact that the Sprite has an HTTPS URL with the fact that the application running there is safe to expose. Public access should be an explicit decision, with application-level authentication and no sensitive data or administrative endpoints exposed.
4. Vendor-level security and what remains unverified
Fly publishes meaningful infrastructure-security information. Its December 2, 2026 security questionnaire reports:
- SOC 2 Type II, with an audit period from August 1, 2025 through July 31, 2026.
- Annual third-party penetration testing, most recently conducted July 13, 2026.
- Host-level IP filtering, encrypted inter-node WireGuard traffic, vulnerability management and security monitoring. 
  
  Fly Docs+1
These are encouraging platform-level controls.

There is one important due-diligence distinction: Fly's public security questionnaire describes encryption-at-rest details specifically for Fly Volumes. The Sprite product documentation describes a persistent filesystem backed by tiered storage and object storage, but the public material I reviewed does not establish that its storage and checkpoint implementation has precisely the same encryption, key-management and retention characteristics as Fly Volumes. 

Linux computers for agents+1

Before placing sensitive customer data or production credentials into Sprites, I would verify the following with Fly:
1. Whether the Sprites service and its persistent storage/checkpoint infrastructure are explicitly included in the current SOC 2 report's scope.
2. Encryption at rest, key ownership and checkpoint protection.
3. Checkpoint retention, deletion guarantees and data-remanence behavior.
4. Data residency and backup locations for Sprite filesystems and checkpoints.
5. Organization-level access controls, API-token permissions and auditability of Sprite management operations.
I would not infer these product-specific guarantees solely from Fly's broader platform security posture.

5. Recommended Miniapp Studio architecture
This is the structure I would adopt:
Studio control plane

Owns provisioning, environment identities, permissions, policy enforcement, evidence and promotion decisions.


Dev Sprite

Persistent, per project/developer. Dev credentials.


Preview Sprites

Isolated per PR/task. Fresh baseline. Short-lived.


Staging QA Sprite

Independent identity. Staging-only access.


Prod support Sprite

Optional. Isolated diagnostics; read-only access.




GitHub — human-controlled source of truth

Reviewed changes and approved commits are promoted through the release pipeline. Never promote an entire writable Sprite filesystem between trust levels.


Fly Machines — deployed Miniapps

Independent staging and production applications with separate identities, databases, secrets and network policies.


I would enforce these additional rules across all four environments:
Rule	Why it matters
Never share one Sprite across trust levels	Prevents persistence and compromise from crossing environment boundaries
Never put the Sprite management token inside the guest environment	Keeps management authority outside agent-controlled code
Never store production credentials in dev, preview or staging Sprites	Reduces credential compromise blast radius
Use synthetic or appropriately anonymized data for agent work	Prevents real customer data from entering less-trusted environments
Use separate connectors and identities per environment	Prevents accidental cross-environment actions
Promote reviewed source and immutable artifacts, not disks	Makes release provenance understandable and reproducible
Log agent tool calls, connector use and policy decisions	Provides evidence beyond the agent's final report

6. Final assessment
Strong fit for the development lifecycle
My architectural judgment, based on Fly's published capabilities and the controls above.
Environment	Suitability
Dev	High
Preview	High, with strict isolation
Staging	Conditional
Production runtime	Use Fly Machines instead


The central design principle:

Use Sprites as isolated, persistent computers for people and agents to do work—not as a mechanism for promoting trust. Trust should be established through source review, controlled credentials, deployment policy and independent verification.

This is particularly important for Miniapp Studio: a compromised coding agent should be able to damage its own workspace, not another project, staging, production or the Studio control plane.

My strongest recommendation is to preserve the persistent Sprite-per-project model for development, introduce isolated per-PR/per-task Sprites for preview, keep staging as a separate deployment and test identity, and exclude persistent interactive Sprites from the production runtime.

The remaining due-diligence items are worth resolving before using Sprites to hold sensitive customer information, but they do not undermine the basic architectural case for using them as development and agent sandboxes.