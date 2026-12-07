# V2P0-08 corpus review record v2 (candidate)

- Corpus: `testdata/golden-intent/corpus-v2.json` (13 intents,
  golden gi-001 + gi-013 per vision2.2 §14.2)
- Supersedes: corpus v1 (CHANGES REQUIRED per
  `plans/vision/phase0_imp.md` review; v1 file preserved
  byte-identical for audit)
- Revisions vs v1: NEW gi-013 Slack-notifier golden;
  gi-002 demoted to non-golden; gi-001/gi-004 provider
  capability + $5.00 illustrative budget +
  provider-mediated determinism; gi-006 tightened
  recipient scope; gi-007 CRM writes moved to effects;
  gi-009 rewritten to Studio-approval fabrication with
  business-approval distinction; envelope `conventions`
  pin budget (USD cents, 0 = hard zero), writes-vs-
  effects, provisional capability names, golden set,
  and bounded-retry rules.
- Structural lint: PASS (`task vision:corpus:lint`;
  `plans/evidence/vision/p0-corpus-v2.log`)
- Semantic review: PENDING — owner item V2P0-14.

## Owner decision (V2P0-14)

- [x] APPROVED as corpus v2
- [ ] CHANGES REQUIRED (list below)

Changes / notes:

2026-12-06: owner semantic APPROVAL granted (prompt3 GO
message). Corpus v2 is the approved golden-intent set.
Do not reopen without a new owner decision.

