**Choose Option B: the transaction-capable K3 extension (**`TxPolicy`**).**

It is the better architectural decision for Miniapp Studio because it solves the atomicity problem without changing who owns authorization.

### **Why Option B is better**

The key architectural decision already exists in your codebase: K3 authorization policy is implemented in Miniapp userland. The Kernel provides the authorization contract; it does not own the application's grant store.

Option A would move grants into a new Kernel-owned PostgreSQL table. That creates a second authorization authority and changes the existing ownership model. It might make the SQL transaction easier, but it solves the problem by changing the architecture you intended to preserve.

Option B keeps the existing ownership model:

| Consideration                  | Option A: Kernel-owned grants | Option B: TxPolicy                                 |
| ------------------------------ | ----------------------------- | -------------------------------------------------- |
| K3 authority                   | Moves into Kernel storage     | Remains in userland                                |
| New grant database             | Yes                           | No new Kernel-owned grant store                    |
| Public Kernel change           | Yes                           | Yes                                                |
| Preserves current architecture | Poorly                        | Better                                             |
| Long-term flexibility          | More coupled to Kernel        | Supports different userland policy implementations |

The uploaded investigation specifically identifies the ownership conflict in Option A and recommends Option B as the alternative.&#x20;

k3-tx-gap.md



### **One important condition**

Option B is not automatically safe just because it introduces a new interface.

The ADR must require:

1. The cancellation authorization check and tick/cursor lifecycle transition to participate in the **same database transaction**.
2. The PostgreSQL implementation to evaluate authorization using that transaction—not open another connection or perform a preliminary check.
3. Revocation and cancellation to follow a compatible locking protocol, so a concurrent revocation cannot slip between authorization and cancellation.
4. Memory and PostgreSQL implementations to demonstrate equivalent behavior.
5. Cancellation to fail closed when the supplied policy cannot provide transactional authorization. Never silently fall back to ordinary `Policy`.

The ADR should also address how the implementation handles missing grant rows and concurrent revocation; a simple `SELECT FOR UPDATE` on an absent row does not, by itself, establish the required locking guarantee.

### **What I would authorize**

I would make this a narrow, explicit architectural decision:

Recommended decision

**Ratify Option B — Transaction-capable K3**

Preserve userland ownership of K3 grants. Introduce a narrowly scoped transactional authorization extension for operations whose authorization and lifecycle mutation must be atomic.

Limit its initial application to:

- `minirun.RequestTickCancel`
- `minirun.CancelBatch`

Keep existing non-transactional K3 checks and the frozen K1–K8 primitives unchanged.

Then proceed in this order:

1. **ADR:** Specify and ratify the TxPolicy contract, transaction boundary, locking, revocation semantics and conformance requirements.
2. **Implementation:** Implement TxPolicy and its Memory/PostgreSQL conformance tests.
3. **WU-BC:** Resume the blocked tick and batch cancellation work, then rerun all affected Class B/C tests.
4. **Acceptance:** Recalculate M5 only after every applicable §10.5 row passes.

Do not let the agent invent this architectural extension while implementing WU-BC. The investigation correctly stopped because the existing authorization boundary did not permit it.

**My reasoning:** Option A makes the immediate problem easier by changing ownership. Option B makes the underlying contract stronger while preserving the architecture. For a platform intended to generate independently executable applications with their own authorization and data boundaries, that distinction matters.