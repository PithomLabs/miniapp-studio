**Yes, I agree with the security principle. But I would refine one important detail: you need separate security and deployment boundaries, not necessarily separate codebases.**

The attached document correctly identifies the fundamental risk: a compromised Sprite must not be able to compromise Studio's tenant records, credentials, approvals, or deployment authority. It defines Studio as the trusted control plane and Sprites as untrusted execution environments.&#x20;

security.md

security.md



## **1. The distinction: control plane versus execution plane**

I would organize the architecture like this:

**Control plane — Miniapp Studio**

Trusted

Fly Machines · Studio UI and backend

- Studio web UI and API
- Agent generator and lifecycle orchestration
- Tenant management, authorization and policies
- Approvals, governance and audit records
- Neon database and credential broker
- Job dispatch and deployment orchestration

**Controlled task and evidence exchange**

Scoped permissions · Short-lived credentials · Validated artifacts

**Execution plane — Builder**

Untrusted

Fly Sprites · Isolated agent workspaces

- Coding agents and agent harnesses
- Repository checkouts
- Generated code and dependencies
- Build, test and packaging operations
- Temporary files and execution logs

**Application runtime**

Isolated workloads

Fly Machines · Generated miniapps

- Deployed customer miniapps
- Application-specific configuration and credentials
- Independent runtime and scaling
- No direct authority over Studio

One clarification: your established Fly architecture uses Sprites for builder/agent workspaces and Fly Machines for long-running miniapp application runtimes. I would preserve that distinction rather than move application runtimes into Sprites as the attachment's diagram suggests.&#x20;

## **2. Does the UI need a separate codebase?**

**No. The UI and agent generator can live in the same repository and belong to the same control plane.**

Think about these as different architectural dimensions:

| Dimension           | What must be separated?                              |
| ------------------- | ---------------------------------------------------- |
| Codebase            | Not necessarily                                      |
| Deployment          | Yes, from untrusted execution                        |
| Runtime process     | Keep untrusted code out of the control-plane process |
| Credentials         | Strictly separated                                   |
| Database access     | Control plane only                                   |
| Network access      | Restricted and capability-based                      |
| Authorization       | Control plane retains authority                      |
| Audit and approvals | Control plane owns authoritative records             |

For example, this is a perfectly reasonable repository structure:

```
miniapp-studio/
├── cmd/
│   └── studio/              # Trusted control-plane server
├── web/
│   └── studio-ui/           # Browser-facing UI
├── internal/
│   ├── generator/           # Agent generation logic
│   ├── orchestrator/        # Task dispatch and lifecycle
│   ├── governance/          # Approvals and policies
│   ├── credentials/         # Credential broker
│   ├── evidence/            # Artifact validation
│   └── sprites/             # Sprite integration
├── contracts/
│   ├── task/
│   └── evidence/
└── ...
```

The trusted `studio` application is deployed on Fly Machines. The generated code and actual coding-agent execution are sent to isolated Sprites.

The browser UI is also not inherently trusted. The backend must enforce authorization regardless of what the UI displays or submits.

## **3. The critical security boundary: generation versus execution**

This is the distinction I would make absolutely explicit.

**Studio generates and governs agents. Sprites execute work performed by agents.**

For example:

| Operation                         | Responsible component                |
| --------------------------------- | ------------------------------------ |
| Define an agent's capabilities    | Studio                               |
| Generate an agent specification   | Studio                               |
| Select an execution environment   | Studio                               |
| Dispatch a development task       | Studio                               |
| Run coding agents                 | Sprite                               |
| Execute generated code            | Sprite                               |
| Build and test an application     | Sprite                               |
| Return artifacts and test results | Sprite                               |
| Validate returned evidence        | Studio                               |
| Approve a deployment              | Studio                               |
| Deploy the application            | Studio-controlled deployment process |
| Monitor and govern its lifecycle  | Studio                               |

The agent generator must never execute arbitrary generated code inside its own privileged control-plane process.

That is the boundary that matters—not whether the generator source code and UI source code share a Git repository.

## **4. What does "control plane pulls from execution plane" actually mean?**

I agree with the principle, but I would avoid interpreting it as a requirement that every result must use a literal pull protocol.

The real requirement is **authority remains with the control plane**.

A secure exchange could work like this:

1. **Studio authorizes a task**

   Studio creates a bounded task containing its tenant identity, task identifier, input snapshot, permitted capabilities, expiration and execution limits.
2. **Sprite executes the task**

   It receives only the permissions necessary for that specific job. It cannot access the Studio database, approval records or general-purpose platform secrets.
3. **Sprite submits results**

   It uploads artifacts and reports completion. These are untrusted claims, not authoritative facts.
4. **Studio retrieves and validates evidence**

   Studio obtains the artifacts, checks their integrity, executes independent verification where appropriate and records the results.
5. **Studio retains the decision authority**

   Acceptance, approvals, deployment and changes to authoritative tenant records remain governed by Studio.

A Sprite can push a notification or upload an artifact. That does not violate the architecture. What it must not do is directly mutate authoritative Studio records or grant itself additional authority.

## **5. Security rules I would make architectural invariants**

These should be written into the Studio architecture documentation.

1. **No execution-plane hosting of the control plane.** Studio UI/API and its authoritative services must never depend on a Sprite being available or trustworthy.
2. **No shared privileged credentials.** Builder Sprites never receive Studio's Neon credentials, tenant encryption keys, owner credentials or unrestricted Fly API tokens.
3. **Least-privilege task capabilities.** Every execution environment receives only the access necessary for its assigned task, preferably short-lived and revocable.
4. **No direct authoritative writes.** Execution environments cannot approve, accept, change policies, alter tenant configuration or write directly to Studio's governance records.
5. **Evidence is untrusted until verified.** Agent reports are claims. Studio independently validates what it can.
6. **Tenant isolation survives execution compromise.** Compromising one Sprite must not compromise another tenant, another workspace or Studio itself.
7. **Deployment authority stays in Studio.** A generated application cannot deploy itself into privileged infrastructure merely because its builder completed successfully.

## **6. My recommended architectural statement**

I would replace the original wording with this stronger, more precise definition:

**Miniapp Studio Control Plane and Execution Plane Security Boundary**

Miniapp Studio is the trusted control plane responsible for agent generation, lifecycle orchestration, tenant governance, authorization, credentials, approvals and deployment authority.

Execution environments, including Fly Sprites, are isolated and untrusted. They receive explicitly authorized, capability-scoped tasks and may return artifacts, execution results and evidence.

The control plane independently retrieves and validates execution outputs before incorporating them into authoritative records or making consequential decisions.

Execution environments must never host the control plane, possess its ambient credentials, directly modify its authoritative state, or exercise its approval and deployment authority.

**My final recommendation:** Keep one Miniapp Studio codebase for now. Establish a hard boundary between the trusted Studio application and untrusted agent execution through separate deployment units, runtime identities, credentials, network permissions and data access.

You do not need two repositories to achieve this. You need two different trust domains—and a contract governing everything that crosses between them.