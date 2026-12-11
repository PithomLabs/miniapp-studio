# G4-03 decision record — one-shot execution: DEFER / DISABLE (v1)

Date: 2026-12-11. Authority: V3 §10 kill-switch, Prompt24 Decision 2
(evidence-first, default DEFER), owner addendum §3.

## Decision

One-shot execution mode is **DEFERRED and DISABLED in v0.2.0**. No
one-shot contract is implemented; no code path enables it; admission
rejects any workflow declaring `one_shot` (rule `oneshot/disabled`).
This satisfies V0-G4-03's "contract OR documented DEFER" alternative.

## Evidence evaluation against V3 §10 kill-switch conditions

Enablement requires ALL of: least-privilege management access;
real egress enforcement; verified cleanup; reliable workload
identity; no broad Fly organization tokens in application code —
plus hosted proof (G6), which G4 fakes cannot substitute.

| Condition | State at decision time | Met? |
|---|---|---|
| Least-privilege management access | No scoped per-operation Fly management surface exists in framework runtime code; tokens live only in operator environment (deploy executor answer, V3 §12). A one-shot executor would need a new custody design, unproven. | NO |
| Real egress enforcement | EX-05 bounded-gap: Machines have no enforceable egress point (G4-07 resolution, fail-closed admission). One-shot tasks needing egress cannot be bounded. | NO |
| Verified cleanup | Teardown destruction proof lands in G4-06 (after this card) on fakes; hosted cleanup verification does not exist. Fresh-per-task + taint-on-unknown-cleanup cannot be proven. | NO |
| Reliable workload identity | Grants/fencing/broker identity exist (G2). | YES (partial — necessary, not sufficient) |
| No broad org tokens in app code | True today by construction (operator-held only), but unenforced for a hypothetical one-shot executor. | NOT DEMONSTRATED for the feature |
| Hosted proof (G6) | Absent by G4 scope (fakes/local only). | NO |

A demonstrated product need, even if one appeared, would not waive
the unmet conditions above (owner addendum §3). No concrete v0.2.0
workload requiring one-shot execution was identified during G4
preflight either (no one-shot symbols/callers existed to retire).

## Consequences

- `one_shot: true` in `miniapp.json` fails admission closed with a
  located remediation (use persistent Sprite/Machine targets).
- Isolated tasks (G3-03 `isolated_task`, Sprite-bound) are NOT
  one-shot Fly execution and are unaffected.
- Revisit trigger: all five conditions evidenced + G6 hosted proof,
  via Framework Growth Gate proposal (new Capability-class change).
  Until then the kill-switch stays tripped by design.

## References

V3 §10 (one-shot paragraph), V3 §30 boundary note ("unsafe optional
features are disabled/deferred, never shipped unproven"), Prompt20
G4-03 card text, EX-05 record (policy/exregistry.json), admit
`checkOneShotDisabled`.
