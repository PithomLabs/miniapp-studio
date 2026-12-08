# V2P0 prompt3 domain-boundary audit v1

Scope: existing repository + v2.2 Phase 0 work on branch
`vision-v2.2`. Method: table/column inspection, framework
source search for domain vocabulary (`invoice`, `payroll`,
`employee`, `appointment`, `crm`, `lead`, `customer`,
`pricing`, `estimate`, `tier`), skill/template/MCP/validator
review. Every cell below was inspected, not inferred.

## Findings

| # | Area | Result | Class |
|---|---|---|---|
| 1 | SOS core `000055` (projects, intents, plans, skill_versions) | Generic governance tables; zero domain columns | clean |
| 2 | Framework code (`mcp/`, `tools/`, `server/`, `admit/`) | No domain concepts; only "mislead" in two comments | clean |
| 3 | Skills (`studio-agent-worker`, `skills-author`) | Assignment execution + meta-authoring; both generic | clean |
| 4 | Slack receiver/sender (`server/slack_events.go`, `server/sender.go`) | HMAC verify, actor resolve, dedup, enqueue — provider-ingress mechanism with no business rules | GENERIC_INTEGRATION |
| 5 | Validators (`admit/`, `spec/`) | Framework rails (globs, import boundary, determinism, spec structure); no business rules | clean |
| 6 | Estimator logic | Lives ONLY in `miniapps/mom_n_pop/`; no copy in Studio core ("plan tier" hits are Neon infrastructure) | clean (correct placement) |
| 7 | Golden-intent corpus v1/v2 | Domain-flavored examples used solely as intent-interpretation fixtures; teach generic enforcement | ACCEPTABLE_FIXTURE |
| 8 | `miniapps/mom_n_pop_2/` (empty dir) | Observed, untouched; presumed owner staging | observation (no action) |

## Verdict

**Zero VIOLATIONs. Zero OPPORTUNITYs requiring action.**
No remediation performed and none needed: no
business-specific responsibility has entered Studio's
generic core, and the one provider integration follows
the generic capability/authorization pattern. The
principle work in this pass is therefore purely
preventive (ADR-0017 + AGENTS.md + discovery + skills),
which matches the audit's purpose: make future
violations difficult, not clean up existing ones.
