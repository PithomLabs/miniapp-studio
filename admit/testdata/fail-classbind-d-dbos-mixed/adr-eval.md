A. Business requirement: waits up to 31 days for human signals.
B. Execution characteristics: single Recv plus one transaction step; deterministic.
C. Failure analysis: crash replays to Recv; duplicates attach via stable RunID.
D. Existing alternatives: plain PG tx cannot wait days; a job loop would reimplement Recv.
E. DBOS benefits used: Recv-with-timeout, workflow identity, transactional step.
F. Accidental complexity: dbos dependency plus system schema; pilot-scoped.
G. Decision: PILOT with measurable wait/resume/recovery criteria.
