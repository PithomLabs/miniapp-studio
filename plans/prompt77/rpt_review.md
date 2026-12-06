# **My recommendation: move the test execution to the database, not the database to the test execution**

The report identifies a genuine infrastructure bottleneck, not evidence that the new Kernel code is defective. But I would go one step further than the proposed four-way sharding.

**Adopt sharding as an immediate reliability measure, but make geographical co-location of the hosted test runner the permanent architectural solution.**

The underlying issue is that a database-intensive integration suite is being executed from a machine geographically distant from its database. Hundreds of sequential database round trips amplify that network distance into minutes of execution time. Variable Neon performance then pushes an already-expensive suite beyond its execution budget.

## **1. What the evidence actually establishes**

Three distinctions matter.

**First, the new code has not failed this hosted run.** All 12 tests that executed passed. The fixed suites were never reached, so they are UNRUN, not FAIL. The ordinary cursor read that was active at termination is not evidence of a defect.&#x20;

rpt.md



**Second, the execution architecture is expensive.** The report measured approximately 900–1,100× differences between Docker and Neon for particularly chatty suites. It estimates that sequential round trips from the Philippines to US East account for much of this difference.&#x20;

rpt.md



**Third, infrastructure variance is real but its source is not established.** The same endpoint ran 1.3–2.7× slower across tests, including untouched code paths. That points toward a shared infrastructure or execution-path issue, but it does not establish that Neon compute is undersized.&#x20;

rpt.md



I would not change Kernel correctness code in response to these observations.

## **2. The permanent fix: an ephemeral same-region test runner**

My strongest recommendation

Run hosted Neon integration tests from a short-lived machine geographically close to the Neon project.

Given the reported US East database region, my first choice would be:

**Owner terminal**

Philippines

Orchestrates the existing Taskfile command and receives the final transcript.

**Ephemeral Fly Machine**

Recommended

# **iad**

Ashburn, Virginia — region-local test execution

Checks out the exact candidate commit, verifies its source fingerprint, and runs the existing four sequential test shards.

**Neon PostgreSQL**

Existing authorized test branch and endpoint in AWS US East 1.

The owner still initiates the operation. Only the execution location changes. The runner must be destroyed after collecting its exit status and evidence.

This is practical because Fly Machines support explicit regional placement, and Fly documents `iad` as Ashburn, Virginia.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1

&#x20;Neon recommends placing application compute close to its database to reduce latency.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub



I would implement this without changing the public command:

`task kernel:test:db:neon`

The task should remain the single owner-facing entry point, but dispatch the workload to the appropriately placed runner.

Important implementation requirements:

- Use a disposable machine with a pinned image and source commit.
- Obtain credentials from the existing authorized secret mechanism. Never expose DSNs in command arguments or logs.
- Preserve `sslmode=verify-full`, endpoint identity verification and existing branch restrictions.
- Execute shards sequentially against the shared database branch.
- Return the actual process exit code and preserve the complete transcript.
- Prove the runner executed the exact candidate source.
- Destroy the machine after evidence collection, including on failure or cancellation.

Do not parallelize the shards merely to reduce wall-clock time. The existing shared Neon branch and sequential-execution rule remain important.

**Why move the runner instead of moving Neon?**

Neon projects have a fixed region after creation. Moving a project requires creating another project and migrating the data; branches inherit their project's region.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub



Moving the database to Singapore simply to accommodate the owner's terminal would be the wrong default. It could worsen latency for the actual application and introduce unnecessary migration risk.

Move the test workload to the database first.

## **3. Investigate compute sizing, but do not blindly upgrade it**

The report correctly identifies compute sizing as unresolved.

I would inspect the exact Neon monitoring window corresponding to the v5 run: **December 5, 2026, approximately 09:11–09:21 UTC**.

Look at the selected branch and compute for:

| Metric                         | What it tells us                                             |
| ------------------------------ | ------------------------------------------------------------ |
| Allocated CU and CPU usage     | Whether compute is reaching its CPU limit                    |
| Allocated and used RAM         | Whether memory pressure is affecting performance             |
| Active and idle connections    | Whether connection capacity is constrained                   |
| Pooler waiting connections     | Whether queries are waiting for available server connections |
| Cache hit rate and working set | Whether repeated reads are missing cache                     |
| Query performance              | Whether actual query execution time increased                |

Neon's monitoring dashboard exposes these metrics and shows them for the selected branch and compute. It specifically recommends considering a larger compute when CPU usage regularly reaches allocated capacity.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub



My decision rule:

- **CPU or RAM saturated:** adjust compute sizing for the test period, then benchmark.
- **Connections or pooler queues saturated:** investigate connection usage and pooling configuration.
- **Poor cache behavior:** investigate working-set size and compute cache.
- **Resources healthy but client round trips slow:** prioritize runner placement and network latency.
- **No conclusive telemetry:** preserve the current compute configuration. Do not spend money based on an unproven hypothesis.

The uniform slowdown makes a common infrastructure problem plausible. It does not prove compute throttling.

## **4. Accept sharding, with one additional correctness requirement**

I agree with the agent's four-way sharding.

The report demonstrates that sharding preserves the assertions and per-shard time budget, and the Docker validation passed all 46 tests. The guard also caught an actual omission during development.&#x20;

rpt.md



But I would strengthen the guard before accepting the implementation:

**Every one of the 46 tests must match exactly one shard.**

The guard should prove both:

1. Exhaustiveness: no test is omitted.
2. Disjointness: no test appears in multiple shards.

Keep the original assertions, race coverage and semantic watchdogs unchanged.

Sharding addresses the execution budget. It does not reduce the cost of an individual sequential database round trip. That is why I would not stop at sharding.

## **5. Adopt the 3× headroom policy, carefully**

I agree with the report's proposed 3× headroom policy, but I would define it more precisely.

Measure a healthy baseline from the co-located runner using repeated runs. Use the resulting p95 duration as the reference.

Set the hosted-leg orchestration budget to at least:

\\[ T\_{\text{hosted}} \geq 3 \times T\_{\text{healthy,p95}} \\]

This is an infrastructure and orchestration allowance, not permission to make correctness tests tolerate three times longer.

Keep the following unchanged:

- Test assertions.
- Semantic watchdogs.
- Fencing deadlines.
- Transaction correctness requirements.
- Per-test cancellation behavior.

Keep a bounded per-shard process timeout as well. If a shard exhausts it, report the timeout and preserve partial evidence.

The objective is resilience to ordinary infrastructure variation, not hiding non-progress.

## **6. My recommended decisions on the report's four questions**

| Decision                       | Recommendation                                                                                                                 |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| D1 — Accept four-way sharding  | **YES.** Necessary immediate fix; require exhaustive, disjoint test coverage.                                                  |
| D2 — 3× hosted headroom        | **YES.** Apply to the hosted orchestration budget, measured from a co-located healthy baseline.                                |
| D3 — Region or compute changes | **Move the runner first.** Keep Neon in its current region. Resize compute only if monitoring establishes resource saturation. |
| D4 — V6 as next step           | **YES.** The sharded run is the correct next validation, with every shard passing and evidence preserved.                      |

The v6 run must remain serialized with MCP T2. Do not run both against the shared Neon infrastructure concurrently.&#x20;

rpt.md



## **7. Execution sequence I would give the agent**

I would add the following requirements to prompt8's execution scope:

1. **Validate the diagnosis.**

   Verify the endpoint's actual region and measure the same warm, reused-connection query from the owner terminal and a candidate `iad` runner. Record comparable connection and query timings.
2. **Inspect Neon metrics.**

   Reconstruct the v5 performance window. Make an evidence-based compute decision rather than assuming undersizing.
3. **Finish the immediate sharding work.**

   Verify the guard is exhaustive and disjoint, confirm all 46 tests are covered, and preserve the existing assertions and budgets.
4. **Run the hosted suite.**

   Prefer the same-region runner. Execute the four shards sequentially, capture the complete transcript and verify the three fixed Kernel suites actually execute.
5. **Prove repeatability.**

   Repeat the hosted run enough times to establish a baseline and identify endpoint variance. Then apply the 3× headroom policy.
6. **Complete MCP T2 afterward.**

   Preserve the existing sequential rule and collect its own independent evidence.

The runner should become reusable infrastructure for all future Neon-specific hosted gates, not a Kernel-only workaround.

## **Final architectural judgment**

The important distinction is between making a test suite finish and making the testing system reliable.

Four-way sharding makes the current suite finishable. A co-located runner removes the structural source of unnecessary network latency. Monitoring and headroom policy protect against the remaining infrastructure variance.

I would **not** move the database, increase all timeouts, weaken Kernel assertions, or rewrite database operations merely to compensate for a remote test runner.

The enduring architecture should be:

**Docker PG18 for comprehensive local correctness; a short-lived, region-local runner for the narrowly defined real-Neon acceptance tests; owner-terminal orchestration and evidence collection for both.**

That fits the existing Docker-first P7 philosophy and preserves Neon as the actual hosted database proof environment. It also addresses the problem before the same latency issue spreads to SetVersion, MCP T2 and future release gates.

One more important point: v6 passing would close the immediate Kernel hosted-test blocker. It would not prove that the hosted-test execution architecture is now reliable under the project's future maintenance and CI workloads. I would therefore treat the region-local runner as part of release infrastructure closure, not optional future polish.


## In layman's language

The problem is that our database is in the US, but the tests are being run from the Philippines. Every time a test talks to the database, the request has to travel a long distance and wait for a response. Hundreds of these interactions add up to many minutes. Sometimes the database infrastructure also runs slower, causing the tests to exceed their time limit—even when the code is working correctly.

**Our strategy is to bring the tests closer to the database, rather than move the database.**

Here's how:

1. **Run tests near the database.** Rent a small, temporary computer on Fly.io in the same US region as Neon. It runs the tests, then shuts itself down.
2. **Break the test suite into four groups.** Run them one after another so each group has enough time. No tests are removed and no assertions are weakened.
3. **Keep costs controlled.** Use the smallest suitable machine, only when needed, with spending limits.
4. **Protect credentials.** Give the temporary machine secure access to the database without exposing passwords in logs or configuration.
5. **Verify everything.** Save the test results as evidence. Only declare success when all four groups pass.
6. **Run MCP T2 afterward.** Do not run both tests simultaneously because they share the same database environment.

We will still use Docker on our local machine for everyday testing. Fly.io is only for tests that must prove the application works against the real hosted Neon database.

**The bigger idea:** Instead of weakening our tests because the internet connection is slow, we move the testing computer closer to the database. We preserve the strength of our tests while making their execution faster and more reliable.

I would stick with a Fly Machine for this particular test runner. A Fly Sprite could execute the tests, but I don't see a demonstrated performance advantage—and there is one important limitation.
The decisive difference is regional placement
Both Fly Machines and Sprites use the same underlying Firecracker microVM technology. They have the same hardware-isolation boundary. A Sprite is not inherently a faster computer. 

Learn+1

However:
- Fly Machine: You can explicitly select iad (Ashburn, Virginia), close to the Neon US East database. Fly documents this as supported regional placement. 
  
  Fly Docs
- Fly Sprite: Fly support stated in September 2026 that Sprites are automatically placed near their creator, and users cannot choose or move their region. 
  
  Fly.io
That matters because the Sprite might be placed closer to its creator in the Philippines rather than near Neon.

There is a small documentation ambiguity: the Go SDK exposes a Region field in SpriteConfig, but the current public Sprite creation API does not document that field as a supported placement option. I would require an actual placement test before relying on it. 

Go Packages+1

Which is better for this workload?
Consideration	Fly Machine	Fly Sprite
Explicit US East placement	Supported	Unverified
Test execution	Excellent	Suitable
Disposable execution	Native fit	Possible
Persistent filesystem	Optional volume	Built in
Checkpoint/restore	Not its primary model	Built in
Agent sandboxing	Hardware isolated	Hardware isolated, egress controls
Main advantage here	Predictable geography	Reusable agent workspace

Sources: 

Fly Docs+2

My recommendation
Choose Fly Machine for H-track
Use the explicitly regional iad Machine, run all four shards sequentially, collect the evidence and destroy the Machine.

Reserve Sprites for Miniapp Studio's coding-agent environments, where persistent workspaces, filesystem checkpoints and sandboxing are genuinely valuable.

One possible future improvement: Run a small Sprite placement experiment. If Fly provides verified US East placement, benchmark it against the Machine using identical source, database branch and query workload. Only consider switching if it demonstrates equivalent or better latency and reliability.

The principle is simple: for this release gate, predictable proximity to Neon matters more than sandbox convenience.