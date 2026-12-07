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
