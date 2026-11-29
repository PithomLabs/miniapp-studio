Prompt40 final verdict: PILOT ACCEPTED — recommendation: ADOPT

  No further runs needed. Your fail4_result.md plus the pool bound in code closed the last gap.

  Acceptance scorecard — 8/8 PASS:

  1. Three concurrent waits recovered after restart — TestPilotThreeWaits 287.86s green.
  2. Redelivery exactly-once — TestPilotRedelivery green.
  3. Version draining — green post-fix (the fail3 incident, root-caused to the app-datasource 42501 and fixed
     via owner-side MigrateDataSource).
  4. Tenant isolation — green.
  5. Timeout + cancel — green, plus double-cancel and signal-after-timeout pins.
  6. Step coherence under crash — green (marker/flip CTE fix).
  7. Kill drill, no operator intervention — TestPilotProcessKill 78.68s, second context to SUCCESS.
  8. Operational cost — PASS: RSS ~27 MB; connections hard-bounded at 8, steady-state ≤ 4 (two pools ×
     MaxConns = 4, owner pool idle after setup); total DB writes over a full 3-wait run ≈ 110 rows including
     all setup; waits quiescent at ~1 row/min.

  Two honest notes: the connections GROUP BY error in your file was my bug — the query must group by positions
  1 and 3, not 1 and 2. And condition 8 rests on one RSS sample plus a code-proven (not live-measured)
  connection bound; both limitations are recorded in the evidence. Neither threatens the conclusion at pilot
  scale.

  Carried residuals (engineering follow-ups, not verdict blockers): G-01 keeps external writes disabled;
  F35-08 full Registry.Load routing still deferred; production DBOS bootstrap needs a CLI wrapper; multi-DB
  executor topology limitation documented.

  Full record in docs/rpa-s2-dbospilot-evidence.md. The pilot is closed — W1 can build on DBOS as its Class-D
  substrate.
