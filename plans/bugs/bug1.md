Edited plans/prompt74_progress.md (+7 −0)
  61    servers (t3-agent-check-v3.log); T3 run + clean still pending.
  62 +- 2026-12-03: T3 W1 claim failed deterministically (v1+v3)                                        
  63 +  `studio: unavailable`. Root cause via temp SQLSTATE probe (reverted):                           
  64 +  claim SELECT used bare FOR UPDATE over a LEFT JOIN — PG forbids                                 
  65 +  locking the nullable side (0A000). Fixed to FOR UPDATE OF b +                                   
  66 +  rationale comment (tools/agent.go); all other FOR UPDATE sites                                  
  67 +  audited single-table. tools+mcp -race green; probe left zero                                    
  68 +  leases. Owner re-runs setup + run; W1 itself proves the fix.                                    

◆ Root cause found and fixed — this one was genuinely hidden.

  The bug: agent_claim_next's candidate SELECT ends with
  ... LEFT JOIN studio.orch_leases ... FOR UPDATE SKIP LOCKED. A bare FOR UPDATE tries to lock both
  sides of the join, and PostgreSQL forbids locking the nullable side of an outer join — hard error
  0A000, which the error mapper honestly renders as studio: unavailable. Deterministic on every claim,
  invisible to everything else (reads never lock; T2 never ran against a real DB, which is exactly why
  prompt74 demanded it).

  How I pinned it: after exhausting static elimination (connectivity, migrations, RLS, grants,
  constraints, lease collisions, framework layers — all clean), I added temporary SQLSTATE-only logging,
  probed one claim with a /tmp binary, and captured step=claim-select sqlstate=0A000. Instrumentation
  fully reverted (zero remnants, verified).

  The fix (tools/agent.go:221): FOR UPDATE OF b SKIP LOCKED — lock only the builds row, with a comment
  recording why. Single-winner semantics preserved (builds-row lock excludes racers; lease races were
  already serialized by the conditional upsert + epoch fencing). All other FOR UPDATE sites audited —
  every one is single-table. tools/ + mcp/ suites green under -race. My probe left zero leases behind
  (verified []), so your T3 state is untouched.

  Re-run (setup rebuilds with the fix; W1 itself is the proof), one at a time:

    MCP_T3_TENANT=dev task mcp:t3-agent:setup

    task mcp:t3-agent:check

    MCP_T3_TENANT=dev MCP_T3_MODEL=opencode/deepseek-v4.1-flash-free task mcp:t3-agent:run

◆ Worked for 17m 23s · 10:47 PM · 3/Dec

◆ Recap: Finish T3 agent validation and confirm W1 claim succeeds. Rerun setup then check then run to
         prove W1 passes.



Fixed properly this time. Two underlying problems, both addressed at the root:

  1. Nothing to claim. v4's assigned:false was correct behavior — I verified tenant dev has zero
  conversations/builds, and the T3 design never seeds B1 (W1 needs a pre-existing assigned build). Fix:
  new O0 seed step — the owner model creates a conversation + build first, so the worker only ever
  claims Studio-created work. Each worker step then adopts the build it actually claimed (equals the
  fresh seed on a clean DB; heals over orphans from failed runs instead of misbinding).

  2. Regex scraping of JSON transcripts. The old extractor grepped raw text for "build_id" patterns,
  which silently breaks on backslash-escaped tool outputs — exactly the class of bug that burned the
  last hour. Replaced with agent_json_in, which splits step sections as plain text and walks decoded
  JSON (tool_use → completed tool → parsed output → field), failing loudly unless a completed call
  carries the field. No regex, no escaping games possible.

  Verified: bash -n, all four script gates green, plus a functional test on real transcript bytes —
  positive extraction (CURSOR=29), missing-field loud failure, and cross-section isolation all pass.

  Re-run (no setup/check needed — scratch is intact, only the run script changed), one at a time:

    MCP_T3_TENANT=dev MCP_T3_MODEL=opencode/deepseek-v4.1-flash-free task mcp:t3-agent:run
