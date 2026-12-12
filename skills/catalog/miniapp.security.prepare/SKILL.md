# miniapp.security.prepare

Prepare the Miniapp security posture for Studio
validation: capability inventory, permission audit,
secret hygiene, transport review. This skill prepares
evidence; Studio validators render verdicts.

Domain boundary (ADR-0017): report Miniapp security facts.
Never propose Studio-side exceptions, and never record
approvals — agents request, ceremonies grant.

## Procedure

1. Inventory every capability the code touches
   (`Uses`, `Effect`/`Load` sites). Each must be
   declared AND tenant-granted (check `granted_caps`
   in `project_state`). Ungranted use is a finding,
   not a follow-up.
2. Audit permissions: every operation declares the
   least permission it needs; no wildcard, shared, or
   ambient authority. Over-broad permissions refuse
   at validation — narrow them now.
3. Sweep for secrets: credentials, tokens, DSNs, keys
   in source, tests, fixtures, docs, or logs. ANY hit
   stops the line: purge the bytes, rotate the
   credential, record the incident. No exceptions.
4. Review transports: no direct `net/http` clients,
   no raw sockets, no subprocess execution for
   provider calls. Provider traffic flows through
   declared capabilities only.
5. Run `studio contract check` last: the declared
   contract must match the secured source exactly.

## Stop rules

- STOP on any secret in the tree — purge + rotate first.
- STOP if a needed capability is ungranted — request
   the grant through the approval flow, do not route
   around it.
- STOP before weakening any check to reach green.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

- **EX-01** (critical, typed): No ambient credential or environment inheritance: child processes and isolated execution receive only explicitly projected, scoped environment and secret delivery; missing or unapproved entries fail closed.
  Remediation: Declare every environment/secret need explicitly through scoped delivery; inherited ambient variables are refused by construction, never filtered after the fact.
- **EX-02** (critical, typed): Every execution has explicit identity, application/tenant scope, and authorized capabilities; missing identity, scope, or grant is rejected and cross-application or cross-tenant access is denied.
  Remediation: Present the typed execution envelope (principal, tenant, grant) at the invocation boundary; forged or mismatched identity is refused before journal/dispatch.
- **EX-05** (critical, bounded): No unauthorized network egress: egress is constrained by a named, target-specific enforcement point, or disabled; where no enforceable point exists, admission must fail closed.
  Remediation: Bind restricted workloads to Sprite targets (owned NetworkPolicy enforcement) — Machine/local restricted workloads are rejected at admission until a Machine egress binding exists. Never treat flags/docs/fakes as enforcement proof.
- **EX-09** (critical, typed): Credential lifecycle is mediated: connector/broker/secret mediation is the only path by which workloads obtain provider credentials; runtimes hold scoped references only and never production connector credentials.
  Remediation: Mint per-send through the broker under an approved grant; consume exactly once; rotation is CAS-persisted and KEK-rotation capable. Never embed provider credentials in a Miniapp.
<!-- generated:framework-bindings:end -->
