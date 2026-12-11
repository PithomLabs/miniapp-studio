# plan.draft

Propose the smallest sufficient design for an approved
intent — class, capability set, budget ask, implementation
plan — and submit it with `plan.submit`. Smallest wins:
every unneeded capability or class is a defect.

Domain boundary (ADR-0017): business logic belongs in the
Miniapp. Business-domain approvals live in the Miniapp;
Studio governance approvals stay Studio/T0. If the design
seems to need a Studio-side domain concept, STOP.

## Procedure

1. Call `project_state` with the project_id. Require the
   intent in `approved` state; otherwise STOP (submit or
   approve the intent first — never plan against a draft).
2. Read `granted_caps` from state. Every capability in the
   design MUST appear there with a covering operation. An
   ungranted capability is a stop, not a negotiation.
3. Choose classes from MVP A/B only. Class C/D selections
   refuse — say so plainly and stop.
4. State an explicit budget ask in minor units (USD cents),
   or omit it only when the plan spends nothing.
5. Call `plan.submit` with intent_id, intent_version
   (exact match to the approved version), plan_markdown,
   classes, capabilities, budget_ask, and a fresh UUID
   idempotency_key.
6. Call `plan_summary` with the returned plan id. Verify
   the Studio rendering matches the submitted facts. On
   mismatch, STOP and report — never paper over a
   Studio/agent divergence.

## Stop rules

- STOP if any claimed capability is outside granted_caps.
- STOP if the intent is not approved at the referenced
  version.
- STOP if the Studio summary disagrees with the
  submission — divergence is evidence, not noise.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
