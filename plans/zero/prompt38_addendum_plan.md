# Plan to Implement Prompt 38 Addendum — Dual-Surface Deployment Architecture

## Goal

Execute the Prompt 38 addendum assignment: amend the completed
Prompt 38 deliverables with the Centralized Control Plane /
Distributed Agent Workspaces decision, so Machine/Sprite
responsibilities, the MCP bridge, identity/authorization,
credential boundaries, and deployment topology are frozen
before S1/R0 — without restarting Prompt 38 or writing a
competing plan.

## Success Criteria

- `plans/rpa-platform-implementation-plan.md` carries a named
  **Centralized Control Plane, Distributed Agent Workspaces**
  decision section plus coherent updates to topology,
  integration, identity, API, security, packages, MVP scope,
  mappings, acceptance tests, traceability, TODOs, and risks.
- `plans/rpa-platform-consolidated-review.md` updated only
  where the decision changes a disposition or adds a finding.
- Every new claim traces to inspected repo code or
  dated official docs; reuse claims cite real paths; absent
  inputs are stated, never fabricated.
- The §13 adversarial challenge list is worked through and
  material contradictions fixed in-draft.
- Final report delivers the §33-equivalent verdict for the
  amendment; S0–S6 sequencing still coherent afterward.

## Approach

Treat this as a surgical amendment pass, not a second
architecture exercise: freeze the deployment decision first,
then propagate it section by section through the existing
plan, verifying each touched claim against the tree or
current docs as you go.

## Steps

1. **Reconcile inputs.** Re-read the addendum's three
   Q&A answers plus §1–§15; confirm the governing
   principle (agents replaceable clients, gateways
   replaceable infrastructure, adapters replaceable
   implementations; platform owns authorization,
   contracts, governance, evidence). Note the prior
   `runtime.Service`-routing proposal as superseded-by-
   bounding, per review amendment B.
2. **Audit reuse surfaces (read-only).** Inspect: framework
   `transport/mcp` (+ `spikeharness/mcpstdio`) for the MCP
   transport to reuse; `server/` HTTP app, handlers,
   templates, login/session; `fly/` (sprites-go v0.2.2
   wrappers: connectors REST, lifecycle, sprites) + fakes
   and parity tests; F0 secrets/broker/RLS; Taskfiles;
   Roadmap A/B surfaces. Record implemented/tested/
   demonstrated/planned/unverified per surface (guardrail
   2: docs or a wrapper never count as a working
   end-to-end integration).
3. **Verify Fly platform facts fresh.** From current
   official docs (record verification date): Machines
   API/networking, Proxy + autostop/autostart semantics,
   Sprites API/lifecycle, connector gateway + access
   policies, per-agent integration packages, MCP transport
   compatibility, private networking. Critically: verify
   the supported Sprite→Machine connectivity path — adopt
   authenticated outbound HTTPS as baseline; private
   `.internal`/Flycast only on demonstrated support.
4. **Freeze the decision section.** Write the named ADR
   section **inside** `plans/rpa-platform-implementation-plan.md`
   (an ADR-style decision section, not a separate plan or
   competing authority — guardrail 1): Sprite profile (MCP
   bridge, stdio default,
   optional Streamable HTTP, no UI/public API/DB
   authority), Machine profile (UI + versioned API +
   webhook ingress, single Go app initially), optional
   future remote MCP, and the transport-independence
   invariant (same domain services + authorization model
   across UI/API/MCP).
5. **Propagate through the plan.** Update, in order:
   deployment topology; integration architecture (four
   planes with per-plane identity/auth/credential/execution
   contracts + per-integration authority/isolation
   declarations); agent-step/identity contracts;
   API responsibilities; security/trust boundaries
   (7 credential classes, scoped revocable agent identity,
   broker-exclusive business path); work packages + deps
   (new bridge/bootstrap packages kept off the W1 critical
   path unless security-required); MVP scope; A/B
   mappings; acceptance tests (16 scenarios + failure
   injection + cross-tenant negatives); traceability;
   TODO/owner registers; risks.
6. **Agent compatibility matrix.** Per agent (Claude Code,
   Codex, OpenCode, Antigravity+): native mechanism, MCP
   config method, Skills support, auth/permission behavior,
   verified bootstrap, limitations, MVP classification —
   from inspected sources only.
7. **Adversarial review.** Work the §13 failure-mode list
   (duplicate logic, identity sprawl, overprivileged
   tokens, raw-credential exposure, infra/business
   confusion, implicit tenant sharing, unsupported network
   assumptions, microservice sprawl, config drift, state
   loss on replace, scale-to-zero, MCP breakage, second
   engine/DB path); fix material contradictions in-draft;
   record rejected alternatives + rationale.
8. **Deliver.** Change log, source/evidence list, residual
   risks, and one verdict (READY / GATED / NOT READY for
   the amendment's adoption into the frozen baseline).

## Validation Plan

- §11 checklist: all 12 update areas touched or explicitly
  N/A with reason; decision section present under its exact
  name; no competing document created.
- §15 nine-point DoD walked item by item against the draft.
- Every reuse claim spot-checked to its cited path; every
  Fly claim carries a verification date + URL.
- `git status` shows only the two permitted plan files
  modified; no code, migrations, infra, commits, or pushes.
- S0–S6 sequencing re-read end to end for coherence after
  the amendment.

## Risks / Open Questions

- Risk: current Fly docs contradict older plan assumptions
  (connector catalog, agent packages) → containment: dated
  findings + explicit supersession notes, never silent edits.
- Risk: Sprite→Machine private path unsupported →
  containment: HTTPS baseline stands; private networking
  becomes a TODO with a verification procedure.
- Open questions: None. No owner clarification needed; the
  addendum specifies deliverables, boundaries, and DoD, and
  all remaining unknowns resolve through inspection.
