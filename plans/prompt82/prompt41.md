# Prompt41 — Narrow re-review: bug4 Item-3 fix + E-1 correction

You are the independent reviewer (not the implementer). This is a
BOUNDED re-review of the prompt40 Item-3 FAIL fix and Item-5 E-1
citation correction only. Items 1/2/4 of prompt40 stand PASS and
are NOT re-litigated unless this diff touches them. Read-only:
inspect diff 1600ef7..HEAD, run only local fixture/guard commands
to verify claims. No push/merge/dispatch.

Commits in scope:
- 42a5ff3 fix(runners): _measure_peak never suppresses builds
  (scripts/kernel/shards.py, scripts/live/decision1.py helpers;
  scripts/hosted-runner/cgroup-fixture.py; Taskfile.kernel.yml
  tally wiring only)
- 928c9db docs(g6): E-1 citation correction (evidence log edits +
  retained g6-bug4-frameworkcheck-v1.log)
- this commission commit (prompt41 + tracker line)

Verify:
1. Helper guarantee (both files): fn() executes exactly once on
   every path (missing/unwritable/reset-fail/read-fail/enabled);
   measurement excepts never wrap fn(); build exceptions
   propagate UNWRAPPED (type+message preserved) in both modes;
   descriptor closed via finally on all paths incl. build
   exception; stale peak never reported when reset fails.
   Re-run scripts/hosted-runner/cgroup-fixture.py yourself and
   confirm all cases incl. propagation + real-env measured.
2. Diff hygiene: confirm the ONLY code changes vs 1600ef7 are the
   two _measure_peak helpers + fixture + tally wiring; no cwd/
   exec/echo/ceiling/test changes snuck in; zero *_test.go diff.
3. E-1 accuracy: g6-bug4-frameworkcheck-v1.log header (command/
   exit/head) consistent with its body (countcheck lines kernel
   212/54/7 sdk 29/0/0 runtime 63/262/6 t1 217/22/0; local gate
   257/0/3; transcript path localgate-20261213T001951Z-p3522857
   exists); g6-bug4-remediation-v1.log citation now matches the
   retained artifacts exactly and no longer cites 235025Z as
   bug4 proof; retained log secret-scan clean (check yourself).
4. Regression safety: tally-test + decision1 dry-run guards still
   pass with measured cgroup lines (spot-run acceptable).

Deliverable: verdict per item (1-3 PASS/FAIL with file:line or
command evidence), overall recommendation on owner push+rerun
authorization for the exact range 1600ef7..HEAD (+9122b68+221490c
carried), and explicit statement of anything still unverifiable
read-only (Fly cgroup exposure remains rerun-transcript-diagnosed).
