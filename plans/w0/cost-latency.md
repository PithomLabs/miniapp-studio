# W0 Cost/Latency Envelope (method frozen; values pending probes)

Date: 2026-12-01. Status: method + ceilings frozen; numeric
values land from owner probe evidence. No model spend in W0.

## Method (frozen)

Measure, don't assume. Every operating value below is filled
from W0 probe output (command + observed numbers quoted) or
marked UNKNOWN with the probe that will resolve it. Poll
interval, cursor batch sizes, and retry budgets derive from
measured limits — never from the "~30s" probe default.

## Ceilings (I-S6: integers, canonical units)

| Budget | Unit | Applies to |
|---|---|---|
| Payload bytes | bytes | Poll responses, bundles, plans, artifacts |
| Model tokens | tokens | Generator turns (no W0 spend; ceiling shape only) |
| Wall time | milliseconds | Per-operation deadlines; poll tick budget |
| Counts | integer | Retries, watches, poll jobs/day, artifacts/run |

Dollar amounts are forbidden without cited pricing metadata.
Where pricing is unknown, budgets are byte/token ceilings
labeled "cost unknown" — never invented dollars.

## Values (pending owner probes — fill table, don't guess)

| Measurement | Probe | Value | Date/evidence |
|---|---|---|---|
| Box list/read/download p50/p99 | `task w0:probe:box` | TBD | |
| Box rate limits observed | `task w0:probe:box` | TBD | |
| Box webhook availability | manual dashboard check (runbook) | TBD (yes/no + model) | |
| Slack round-trip p50/p99 | `task w0:probe:slack` | TBD | |
| GitHub API check latency | `task w0:probe:github` | TBD | |
| Fly Machines list/describe latency | `task w0:probe:fly` | TBD | |
| Poll cost model (req/day at interval X) | derived | TBD after Box limits | |

Poll cost model (applied once limits are known):
`polls/day = 86400 / interval_seconds × folders`; cost =
polls × measured unit cost; detection-latency SLO stated
alongside the chosen interval.
