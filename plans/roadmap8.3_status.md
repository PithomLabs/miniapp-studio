## 2026-12-02 21:00

# **Official Miniapp Studio roadmap status — December 2, 2026**

FINAL ARCHITECTURE FREEZE

# **Roadmap8.3**

**Implementation status: IN PROGRESS — NOT YET COMPLETE**

The product definition, architecture, Kernel v0, security boundaries and Phase 0–6 sequence are frozen. Implementation and operational acceptance remain subject to their respective gates.

## **1. Official roadmap hierarchy**

| Roadmap                              | Official status                                                                                |
| ------------------------------------ | ---------------------------------------------------------------------------------------------- |
| Roadmap A — Engineering Studio B0–B5 | Superseded as a separate product/UI completion program. Relevant capabilities carried forward. |
| Roadmap B — Operations Studio R0–R8  | Design-only; implementation not authorized.                                                    |
| **Roadmap8.3 — Miniapp Studio**      | **Canonical and frozen implementation roadmap.**                                               |

The first-party UI is not part of the target product. Historical source preservation is separate from actual repository retirement.

## **2. Roadmap8.3 implementation progress**

| Phase | Scope                              | Current status                                                        |
| ----- | ---------------------------------- | --------------------------------------------------------------------- |
| 0     | Architecture and integration proof | Architecture frozen; integration evidence and A1 remain open          |
| 1     | Durable orchestrator               | W0 and W1 completed; remaining acceptance evidence must be reconciled |
| 2     | Box and Slack intake               | W2 implementation underway; Box live integration remains a blocker    |
| 3     | Kernel, planning and approval      | Kernel v0 frozen; K1 completed; K2 awaiting independent re-review     |
| 4     | Coding, testing and GitHub PR      | Full workflow not yet demonstrated                                    |
| 5     | Fly deployment and handoff         | Full end-to-end delivery not yet demonstrated                         |
| 6     | Production hardening               | Not complete                                                          |

W0 and W1 completion are meaningful implementation milestones, but they do not establish completion of every subsequent phase gate.&#x20;

## **3. Immediate outstanding priorities**

1. Complete the bounded K2 independent re-review and obtain Owner approval.
2. Continue Kernel v0 implementation and validation, without starting K3 prematurely.
3. Close W2 and the outstanding Box integration evidence.
4. Complete the full plan → approval → implementation → PR → human merge → deployment → handoff workflow.
5. Close the companion-plan conditions A1–A8 before their corresponding release gates.

## **4. Deferred initiatives**

MCP is deferred until the Kernel and canonical Studio APIs are stable.

The UI is retired as a product direction; its actual repository cleanup must be verified separately.

**The official project position is: architecture frozen, foundation substantially implemented, integration and Kernel work still in progress, and the complete software factory not yet production-complete.**

From this point forward, we should measure progress against Roadmap8.3 Phase 0–6—not against the old B0–B5 UI roadmap.