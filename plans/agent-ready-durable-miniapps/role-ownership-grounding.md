# Role 2a/2b Ownership Grounding (PH0-04)

- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning`
- **Purpose:** establish the exact Role 2a/2b package ownership rules from actual code and plans **before** making any role-scoped admission rule mandatory (Owner guardrail 7).
- **Verdict:** a mandatory role-scoped admission rule **cannot be grounded at this commit**; it is deferred pending an explicit role-declaration mechanism. Generic agent rules proceed independently.

## 1. Question

Can admission identify a package as Role 2a (bounded agent runtime) versus Role 2b (deterministic Core) and enforce "Role 2a must not hold a database handle / business authority"?

## 2. Sources examined

- `plans/prompt79/prompt.md:106–110`, `plans/prompt79/role2a.md:1–19`
- `AGENTS.md:31–65` (invariants)
- `AGENTS_ROLE_BOUNDARIES.md` (only exists as an **untracked** artifact in the canonical dirty worktree; absent from the base commit and from `main`)
- `admit/admit.go:51–85` (`Manifest`, `WorkflowDecl`)
- `mcp/server.go:93–118`, `mcp/auth.go:36–45,88–96,148`, `mcp/agent.go:125–128`
- Package dependency survey (`go list -deps`) over root-module packages

## 3. Findings

1. **Role 2a is a deferred product role, not an implemented runtime.** The plan defines Role 1 as authoring MCP, Role 2a as an agentic Miniapp in a Sprite, Role 2b as a deterministic service Miniapp in a Machine, and states: "The current MVP prioritizes Role 1 and Role 2b. Role 2a is deferred unless an approved product requirement proves it essential" (`plans/prompt79/prompt.md:106–110`). `role2a.md:13–19` records the frozen-contract, governance and validation reasons.

2. **The only role-boundary document found describes a Miniapp, not the Studio framework.** The untracked `AGENTS_ROLE_BOUNDARIES.md` assigns `distance/agent/` to Role 2a and `distance/core/`, `distance/db/` to Role 2b, forbids Role 2a from importing Core persistence/effect packages, and forbids direct DB credentials in Role 2a (lines 44–48, 179, 205–212, 281–283). It is **not in the base commit**, and no `distance/` packages exist in the Studio repository.

3. **The implemented agent actor is an MCP principal class, not a package.** The runtime recognizes `ClassTenantRead`, `ClassOwnerControl` and `ClassAgentWorker`; an agent worker must carry a registered `AgentID` or it is refused (`mcp/server.go:93–118`). Keyring entries bind the worker identity and store only hashes (`mcp/auth.go:36–45,88–96,148`). Framework tools gate on that class (`mcp/framework.go:603,618–619,665,680–681`).

4. **Admission has no role field.** `admit.Manifest` carries id, owner, workflows, allowed/denied modules, contract and credential names; `WorkflowDecl` carries class, files, crash tests, substrate, ADR reference and database (`admit/admit.go:51–85`). Nothing tells `admit` that a file belongs to Role 2a.

5. **A blanket "no DB in agent packages" is not applicable to the framework.** Root-module dependency survey shows DB/kernel dependencies in `sandbox` (13), `agentlaunch` (13), `runner` (12), `orch` (12), `mcp` (13), `control` (13) and `gateway` (13). Role 2a code would be Miniapp-level (like `distance/agent/`), outside Studio framework packages; the framework itself is shared infrastructure.

6. **Existing runtime separation is real where identity exists.** The MCP adapter enforces principal class and agent identity; Core tools remain the authority (`mcp/framework.go`, `mcp/agent.go`). This is a runtime control, not a package-ownership rule.

## 4. Conclusion and recommendation

- **Do not make a role-scoped admission rule mandatory now.** Doing so would require inventing a role marker (manifest field or package designation) that does not exist, and would risk misclassifying shared framework packages. That would itself be an unapproved framework expansion.
- **Implement now (role-independent, grounded):** agent-reachable Miniapp operations must be API v3 registered; mutating capabilities must declare kind, idempotency, limits and budget; Miniapp handler paths must not implement shadow authorization; runtime principal key-class validation stays authoritative (PH1-08 scope, minus the role-DB rule).
- **If role-scoped enforcement is wanted later:** add an explicit role declaration (for example a manifest `role` field or an approved package designation) through the framework-growth/ADR process, then enforce. Recorded as a deferred item in `decisions.md`.
- Guardrail 1 (runtime accessor across API v3 classes A–D) is unaffected by this grounding and proceeds.

## 5. Evidence

- `git show main:AGENTS_ROLE_BOUNDARIES.md` → absent (file is untracked in the canonical worktree only).
- `grep -n 'Role 2a|Role 2b' plans/prompt79/prompt.md` → lines 107–110.
- `grep -n 'Role|role' admit/admit.go` → no role field.
- `go list -deps ./<pkg> | grep -cE 'pgx|miniapp-studio/kernel'` → counts in §3.5.
- `sed -n '93,118p' mcp/server.go` → principal classes and agent identity refusal.
