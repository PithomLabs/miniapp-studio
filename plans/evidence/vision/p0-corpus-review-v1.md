# V2P0-08 corpus review record v1

- Corpus: `testdata/golden-intent/corpus-v1.json` (12 intents, 2 golden)
- Structural lint: PASS (`task vision:corpus:lint`;
  `plans/evidence/vision/p0-corpus-v1.log`)
- Semantic review (intent text, expected IR/class/permissions/
  scenarios): PENDING — owner item V2P0-14. Agent assembly alone
  never satisfies "reviewed" (plan2 §16 R6).

## Owner decision (V2P0-14)

- [ ] APPROVED as corpus v1
- [x] CHANGES REQUIRED (list below)

Changes / notes:

2026-12-06 owner review (`plans/vision/phase0_imp.md`):
corpus v1 NOT approved. Required: (1) add Slack-notifier
golden intent, (2) clarify summarizer/extraction provider
processing + budget semantics, (3) gi-007 CRM writes as
effects, (4) distinguish Studio vs business approval in
gi-009, (5) tighten gi-006 recipient scope. Preserve the
12 examples' coverage, A/B boundary, C/D negatives, lint.
Revision delivered as corpus v2; see
`p0-corpus-review-v2.md` for the pending final approval.

