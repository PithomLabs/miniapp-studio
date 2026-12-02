# W0 Exit Report v1

**Version:** v1 (this file: `plans/w0/exit-report.md`; first version, no prior).
**Date:** 2026-12-02. **Basis:** roadmap v2 §§9.2/9.9 (identical in v2.1, which
differs only at the v4 illustration). **Scope of this task:** W0 inventory,
verification, and reporting only — no implementation, provisioning, spend,
credential, GitHub, deployment, commit, or push actions taken.

## 1. Six W0 exit artifacts (§9.2)

| # | Artifact | Path | Evidence | Verdict |
|---|---|---|---|---|
| 1a | Scheduler/Bridge design | `scheduler-bridge.md` | Ownership, tick design, constraints, failure modes verified against §9.2 text | PASS |
| 1b | Scheduler measurements (webhook support, poll default) | — | Webhook: polling-only recorded; poll default: provisional 30 s declared at exit (limits unmeasured; revisit in W2) | PASS (provisional) |
| 2 | Policy/scope-envelope contract | `scope-policy-envelope.md` | 8 bindings, precedence, granularity, I-S6 rules verified present; frozen | PASS |
| 3 | Bundle/grouping/invalidation | `prompt-bundle.md` | Contents, grouping, invalidation table verified; frozen | PASS |
| 4 | W0P deferral record | `w0p-deferral.md` | Decision, revival bar, trigger recorded | PASS |
| 5a | Prompt-transport decision | `prompt-transport.md` | Direction finding re-verified today (`gateway/server.go:27,418`, `server/sender_fetch.go:61`, `server/gateway_callback.go:14`); 5 frozen properties + threat notes | PASS |
| 5b | Transport expiry lifetime | — | 5 minutes declared at exit (provisional; sub-second observed latencies leave wide margin) | PASS (provisional) |
| 6 | Frozen J scenario | `j-scenario.md` | 10 steps + chaos set + pass criteria verified; frozen | PASS |

## 2. Original Phase 0 gate (roadmap8.md Phase 0 + roadmap8_plan W0)

| Requirement | Evidence | Verdict |
|---|---|---|
| Product boundary frozen | `product-boundary.md`; scrub audit re-run clean today | PASS |
| Envelopes frozen (`studio-task/v1`, `studio-plan/v1`, approval/Slack/receipt) | `contracts.md` frozen v1 drafts; reviewed and accepted at exit | PASS |
| Threat-model delta (10 named threats) | `threat-model.md`: 12-row delta covering all 10 + owning units + proving tests; reviewed, no open must-fix | PASS |
| Cost/latency envelope | `cost-latency.md`: method + integer ceilings frozen; all provider values + poll-cost model recorded | PASS |
| Class A–D table, D-defaults | `class-review.md`: reviewed table drafted, no downgrades; approved at exit, no D-upgrades | PASS |
| Probe scripts + self-tests | `scripts/w0/` + `task w0:check` green today (2.6s) | PASS |
| Redacted probe evidence | All four probes received 2026-12-01 (redaction verified on each) | PASS |
| Contract schema tests (executable) | None at W0 (verified); deferred to W1 by owner ruling at exit | ACCEPTED AS DEFERRED |

## 3. Approval amendments (W0/W3 design closure)

- I-S6 exact representation rules: present (`scope-policy-envelope.md:45-58`,
  `cost-latency.md:14-25`) — CLOSED.
- I-D9 canary wording: no canary/honeytoken in `plans/w0/` (grep clean today)
  — CLOSED for W0 (W3 overlay wording is out of W0 scope).
- Task-vs-policy precedence explicit, platform invariants non-overridable,
  ambiguity pauses: present (`scope-policy-envelope.md:29-34`) — CLOSED.

## 4. Owner actions (all resolved at exit 2026-12-01)

1. Probe evidence COMPLETE (all four 2026-12-01). Dashboard checks COMPLETE:
   Box webhooks → polling-only recorded; Slack inventory → events off, no
   Request URL, scopes channels:read+groups:read, signing secret present
   (2026-12-01 paste-backs). Poll default: provisional 30 s. Transport
   expiry: 5 min. Both provisional (limits unmeasured); revisit in W2.
2. Records accepted: six artifacts + contracts + threat model reviewed;
   class table signed off with no D-upgrades.
3. Schema tests: deferred to W1 by owner ruling.
4. W0 EXIT DECLARED 2026-12-01. W1 entry NOT granted — requires a separate GO.

## 5. Overall verdict

W0 EXIT DECLARED 2026-12-01. Design package COMPLETE (6/6 artifacts +
supporting records, all accepted). Probe evidence COMPLETE (all four
providers, redaction verified). Dashboard checks COMPLETE. Poll default (30 s
provisional) and transport expiry (5 min provisional) declared. Schema tests
deferred to W1 by ruling. W1 must not start without a separate GO. No W1 or
RT work was started by this task.
