---
type: reference
description: RV-F2a condition-classification rule
---

# RV-F2a execution clarification (owner-ordered, 2026-12-02)

Source: Senior Director verdict approving `plans/miniappspec-v4-acceptance-remediation-plan-v2.md`.

RV-F2a (pre-implementation F2 review) MUST explicitly classify every condition as a
code-start blocker or non-blocking. Conditional approval (APPROVED WITH CONDITIONS)
must NOT be interpreted as unconditional authorization: WU-3 code starts only when
no code-start-blocking condition remains open. Same rule carries to RV-F2b for merge.
