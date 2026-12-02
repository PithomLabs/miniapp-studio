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
| Box list/read/download p50/p99 | `task w0:probe:box` | discovery 438 ms; root list 817 ms (1 folder); folder list 641/402/484 ms (n=3, 1 folder); pagination keys confirmed (entries/limit/offset/order/total_count); download skipped (no file ID) | 2026-12-01, `evidence/box-20261201T155127Z.json` |
| Box rate limits observed | `task w0:probe:box` | none encountered during probes; limits unmeasured | 2026-12-01, `evidence/box-20261201T155127Z.json` |
| Box webhook availability | manual dashboard check (runbook) | NO on managed-connector path (docs finding; endpoint allowlist not live-tested); Box-native exists but not selected (separate app/scope, HMAC-SHA256, 30s deadline); POLLING-ONLY recorded | 2026-12-01, owner CHECK: box-webhooks paste-back |
| Slack round-trip p50/p99 | `task w0:probe:slack` | auth.test 461 ms, conversations.list 427 ms (n=1 each; 4 public channels) | 2026-12-01, `evidence/slack-20261201T152633Z.json` |
| GitHub API check latency | `task w0:probe:github` | repo 200 (PithomLabs/miniapps, main); scopes gist/read:org/repo/workflow; protection 200: strict checks true, enforce_admins TRUE, dismiss-stale true, approvals 1; hooks API available, 0 hooks; merge-payload skipped (no PR); visibility null in both re-runs (true in first run); no timings emitted | 2026-12-01, `evidence/github-20261201T153709Z.json` (supersedes `...153517Z.json`, `...152843Z.json`) |
| Fly Machines list/describe latency | `task w0:probe:fly` | apps list exit 0 (miniapp-demo, miniapp-prod, miniapps; pending); miniapps: status exit 0 (hostname observed, no image), 0 machines, 0 secrets (names/digests only by design), 0 releases; no timings emitted | 2026-12-01, `evidence/fly-20261201T154259Z.json` (priors `...154106Z.json`, `...153903Z.json`) |
| Poll cost model (req/day at interval X) | derived | provisional 30 s → 2,880 polls/day/folder; unit cost unmeasured ("cost unknown"); detection-latency SLO ≈30 s + poll latency | 2026-12-01, owner exit declaration |

Poll cost model (applied once limits are known):
`polls/day = 86400 / interval_seconds × folders`; cost =
polls × measured unit cost; detection-latency SLO stated
alongside the chosen interval.
