# miniapp.test.author

Author behavior tests mapped to acceptance scenarios:
happy paths, refusal paths, and recovery paths. Every
scenario in the plan earns at least one test; untested
scenarios are the highest-risk code in the tree.

Domain boundary (ADR-0017): tests assert Miniapp business
behavior. They never assert Studio internals.

## Procedure

1. Read the plan's acceptance scenarios (`plan_summary`).
   If scenarios are missing or unfalsifiable, STOP and
   send the plan back — untestable acceptance is a plan
   defect, not a testing challenge.
2. For each scenario, write the smallest test that fails
   when the behavior breaks: arrange Miniapp inputs,
   invoke the operation surface, assert observable
   outcomes (returned values, stored rows, emitted
   effects).
3. Write refusal tests with equal weight: invalid input,
   missing permission, exhausted budget, duplicate
   delivery, stale version. A suite with only happy
   paths is incomplete by construction.
4. Write recovery tests where the class requires them:
   crash mid-transaction, retry after timeout, restart
   mid-batch. Prove exactly-once effects, not at-most
   assertions.
5. Record the scenario→test mapping at the top of the
   test file. Run the suite green before handing off.

## Stop rules

- STOP if acceptance scenarios are missing — do not
  invent the verdict criteria.
- STOP before testing Studio framework behavior from a
  Miniapp suite — test the Miniapp.
- STOP before weakening an assertion to green — red is
  information.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
