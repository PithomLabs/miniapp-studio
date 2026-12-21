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

## Stop rules

- STOP if an effect cannot be made idempotent — surface
   the design conflict instead of shipping it.
- STOP before calling providers inline — async `Start`
   is the only path.
- STOP if the plan is not approved at the referenced
   version.


Interoperability: the digest-verified contract artifact is the external
surface (`docs/architecture/framework-interoperability-v1.md`); the normative
invariants are in `docs/architecture/agent-ready-durable-miniapp-standard-v1.md`.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

- **EX-04** (high, bounded): No unbounded child-process lifetime or orphaned work: execution is supervised with deadlines, cancellation propagation, process-group termination, and reaping.
  Remediation: Run work under the supervisor/executor with explicit deadlines; cancellation must terminate the whole process group and be reaped.
- **EX-06** (high, detected): Durable work and isolated dispatch use only the approved effect/delivery authority; direct untracked dispatch or unauthorized queue/workflow construction is rejected, and the same logical effect identity deduplicates.
  Remediation: Declare the approved substrate/runner in the manifest and route consequential work through durable Effects; undeclared engines or bypass paths fail admission.
- **EX-07** (high, typed): Execution outcomes are correlated, reconcilable, and recoverable: unknown, duplicate, or stale-callback dispatch is reconciled through the durable dispatch authority without blind retry or silent stall.
  Remediation: Record dispatch outcomes in the durable authority; ambiguity becomes a held UNKNOWN for reconciliation, never a blind redispatch.
<!-- generated:framework-bindings:end -->
