# miniapp.scaffold

Produce a v3-conformant Miniapp skeleton from a Studio
template. Copy, bind, declare, verify — in that order.

Domain boundary (ADR-0017): scaffolding copies generic
structure. Business entities, rules, and workflows belong
in the Miniapp you then write — never propose Studio-side
domain concepts. Business-domain approvals live in the
Miniapp; Studio governance approvals stay Studio/T0.

## Procedure

1. Confirm the template name (today: `class-a`) and the
   registered workspace path. Never scaffold outside a
   declared, bound worktree.
2. Copy the template tree verbatim into the target
   directory. Do not "improve" it during the copy.
3. Bind the SDK: point the `replace` line in `go.mod` at
   the local Studio checkout's `sdk/` directory. Verify
   the path exists before writing.
4. Run `go build ./...` in the skeleton. It must pass
   unmodified — a template that does not build is a
   Studio defect, not your problem to fix by editing.
5. Run `studio contract check <dir>`. It must report
   MATCH. If it reports mismatch on a pristine copy,
   STOP and report — do not hand-edit the contract into
   agreement.
6. Hand off to `miniapp.implement.query` /
   `miniapp.implement.command` for behavior. Scaffolding
   ends at a green skeleton.

## Stop rules

- STOP if the template is unknown — never invent project
  structure.
- STOP if the SDK replace cannot resolve — the skeleton
  must compile against the real SDK.
- STOP if contract check mismatches on a pristine copy.
