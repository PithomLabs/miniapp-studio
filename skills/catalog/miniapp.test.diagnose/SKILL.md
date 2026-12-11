# miniapp.test.diagnose

Diagnose Miniapp test failures to root cause: reproduce,
isolate, fix the product. The test is the specification;
"fixing" the test to match broken behavior is falsifying
evidence.

## Procedure

1. Reproduce the failure deterministically: run the
   single failing test with `-count=1`, then `-race`,
   then `-count=20` for flakes. No reproduction, no
   diagnosis — do not edit code on a hunch.
2. Isolate: bisect inputs, stub collaborators, read the
   exact assertion and the actual value. State the
   failure mechanism in one sentence before touching
   product code ("X happens because Y").
3. Fix the product at the root cause: wrong logic, wrong
   wiring, wrong assumption about a dependency. The
   smallest change that makes the mechanism impossible,
   not the symptom invisible.
4. Re-run the full package suite plus `go vet`. If the
   fix changed declared behavior (operations, keys,
   permissions, sites), re-run `studio contract check`
   and re-declare deliberately.
5. If the failure exposes a missing scenario, add the
   test (see `miniapp.test.author`) instead of only
   fixing the instance.

## Stop rules

- STOP before editing a test to match broken behavior.
- STOP before "fixing" with sleeps, retries, or
  ordering assumptions — flakes have mechanisms too.
- STOP if the fix requires a contract change — re-declare
  first, then implement.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

- **EX-10** (high, detected): Cleanup is verifiable: residue isolation, bounded drain, and decommission dispose of execution state provably, and failed cleanup prevents reuse.
  Remediation: Decommission in exact order: stop service, tear down workload, sweep orphan machines, remove current, delete release trees, PROVE absence by re-listing, retain the teardown receipt (records only, never secrets). Partial failures resume idempotently.
- **EX-11** (high, detected): Rolling upgrades preserve durable-state compatibility: schema, config, and contract versions are checked for compatibility before rollout, with rollback armed throughout.
  Remediation: Roll out paired {artifact, config/policy, migration-state} sets only: readiness before traffic, stop-intake, one-step migration window, bounded drain-or-fence; rollback restores the prior pair atomically (business effects stand, never auto-compensated).
- **EX-12** (high, detected): Lifecycle provenance and audit are end-to-end: build, admission, deployment, and outcome records are digest-bound and tamper-evident, with secrets never recorded.
  Remediation: Emit schema-side receipts atomically with the facts they record and verify evidence chains before trusting them; tampering must be detected.
<!-- generated:framework-bindings:end -->
