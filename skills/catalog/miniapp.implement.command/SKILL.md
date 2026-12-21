# miniapp.implement.command

Implement Command behavior: one atomic transaction,
idempotent on `LogicalKey`. The same input twice must be
indistinguishable from once.

Domain boundary (ADR-0017): business write logic belongs
in the Miniapp. Business-domain approvals live in the
Miniapp; Studio governance approvals stay Studio/T0.

## Procedure

1. Read the approved plan (`plan_summary`) and confirm
   the command's permission, key derivation, and
   acceptance. Never implement against a draft plan.
2. Derive `LogicalKey` from business sameness (natural
   idempotency key), never from timestamps, random
   values, or attempt counts.
3. Write the handler against the `Writer` context: all
   writes in the single transaction, no provider calls
   inline. Provider work becomes an async `Start` of a
   Job/Flow — model it, do not inline it.
4. Prove idempotency with a test: run the same input
   twice (including a simulated crash between), assert
   one logical effect.
5. Run package tests plus `go vet`, then `studio
   contract check`. Reconcile drift deliberately.

## Agent-ready contract

- `studio contract emit <dir>` prints the descriptive
  capability contract (digest + counts). It is metadata:
  never authorization, never a substitute for grants.
- Mutating capability declarations must set `Limits`
  (scope, `MaxConcurrency`, `Rate`); admission rejects a
  mutating declaration without limits
  (`v3/declared-budget`).
- Run `task dev:admit:check` before submitting: it
  validates the runtime policy profile and proves the
  contract is deterministic.

## Stop rules

- STOP if an effect cannot be made idempotent — surface
   the design conflict instead of shipping it.
- STOP before calling providers inline — async `Start`
   is the only path.
- STOP if the plan is not approved at the referenced
   version.
