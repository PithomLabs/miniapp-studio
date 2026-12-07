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
