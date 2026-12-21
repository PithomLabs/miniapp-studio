# miniapp.implement.query

Implement synchronous Query behavior: read-only logic over
the provided reader. Queries observe; they never change
anything, anywhere.

Domain boundary (ADR-0017): business read logic belongs in
the Miniapp. If the query needs data Studio does not
expose generically, STOP — that is a capability gap, not a
license to reach into Studio internals.

## Procedure

1. Read the approved plan (`plan_summary`) and confirm the
   query's permission, inputs, and acceptance. Never
   implement against a draft plan.
2. Write the handler against the `Reader` context only:
   pure derivation from inputs plus reads the context
   provides. No `Effect`, no `Load`, no writes, no
   network, no clock reads that affect output.
3. Mark `Unkeyed()` when the query has no identity needs;
   otherwise declare a sound `LogicalKey` derived from
   input alone.
4. Run the package tests plus `go vet`. Fix failures in
   the implementation, never by weakening tests.
5. Re-run `studio contract check` on the workspace. A
   mismatch means the implementation drifted from the
   declaration — reconcile deliberately.

## Stop rules

- STOP if the query needs provider data — that is async
  work (escalate, do not smuggle `Effect` into a Query).
- STOP if the query needs writes — wrong class, re-plan.
- STOP before caching across requests — Query has no
  durable state by construction.


Interoperability: the digest-verified contract artifact is the external
surface (`docs/architecture/framework-interoperability-v1.md`); the normative
invariants are in `docs/architecture/agent-ready-durable-miniapp-standard-v1.md`.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
