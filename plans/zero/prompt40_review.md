**This is a meaningful milestone. Prompt40 closes the DBOS pilot with an evidence-backed ADOPT recommendation.** The earlier fail3 uncertainty is resolved: the version-draining failure was traced to the app-datasource `42501` migration privilege gap, fixed through owner-side `MigrateDataSource`, and the post-fix suite passed 11/11 tests in 1,046.962 seconds.&#x20;

rpa-s2-dbospilot-evidence.md

rpa-s2-dbospilot-evidence.md



I would carry this forward as the architectural decision:

- **DBOS is adopted as W1's Class-D durability substrate.** The eight acceptance conditions passed, including three concurrent waits, restart recovery, redelivery, version draining, tenant isolation, cancellation, step coherence, and cross-process kill recovery.&#x20;

  rpa-s2-dbospilot-evidence.md

  rpa-s2-dbospilot-evidence.md

- **The authorization boundary remains W1-specific.** This adoption covers one Miniapp family using the existing executor path, sandbox-only operation, and no live money. It does not automatically authorize other Class-D workloads or establish a general-purpose production topology.&#x20;

  rpa-s2-dbospilot-evidence.md

- **The operational result is acceptable at pilot scale, with qualified evidence.** RSS is a single sample, and the connection ceiling is code-derived rather than live-measured. The report is appropriately explicit about both limitations.&#x20;

  rpa-s2-dbospilot-evidence.md



The remaining items should stay visible as follow-up work, not be used to reopen the pilot verdict: G-01 keeps external writes disabled; F35-08 routing remains deferred; production bootstrap still needs a CLI wrapper; and the multi-database executor limitation remains documented. One additional residual in the evidence file is the outstanding live probe for whether cancellation is labeled `cancelled` or `error`.&#x20;

rpa-s2-dbospilot-evidence.md



**My recommendation: freeze this decision and move W1 forward on DBOS.** Do not spend more time re-proving the pilot. Spend the next engineering effort on W1 integration: authoritative approval-state rechecks, the external-write gate, and the production bootstrap/deployment procedure. Keep the always-available executor requirement intact; the pilot does not establish that scale-to-zero is safe.

This changes the previous assessment: DBOS is no longer merely a promising W1 pilot. It is now an accepted W1 architectural dependency, with clearly bounded scope and documented residuals.