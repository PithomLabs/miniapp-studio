# API v3 authoring contract (G3-07)

Canonical statement of the coding-agent authoring/admission contract
for the retained API v3 SDK. Generated facts below are verified
against source this milestone; rule IDs are the `admit` finding IDs.

## Discovery and scaffold

- Authoring surface: `github.com/PithomLabs/miniapp-studio/sdk`
  (`sdk/sdk.go` New/Query/Command/Job/Batch/Flow + `sdk/sites.go`
  Site/Effect/Load/Tx/Wait/Sleep/Start + `sdk/refs.go` capability
  refs). Registrations are discovered from the running app value
  (`Operations()`) and mirrored into `miniapp.json`'s declared
  contract by derivation — never hand-copied.
- Scaffolds: `templates/class-a` (Query+Command, compiles against
  the retained SDK — pinned by
  `TestTemplateClassACompilesAgainstSDK`) and `templates/class-b`.
  Their `go.mod` replace placeholder is substituted by scaffold
  tooling with the Studio checkout path.
- Admission derives contract facts from source (`admit/derived.go`)
  and compares them to the declared `miniapp.json` contract;
  mismatch or omission fails closed (`derived/mismatch`,
  `derived/missing`).

## Registration form (provable shapes only)

Extraction (`admit/v3register.go`) is import-aware: only calls under
the real SDK import path (any local qualifier name) count. Denied at
admission (`v3/registration`): non-literal operation names, missing
Spec, computed/cross-file Spec variables, dot-imported SDK
registrations (G3-07), malformed arities. Same-file Spec vars and
same-file LogicalKey funcs are accepted because admission sees the
identical derivation the runtime executes.

## Static vs admission vs runtime responsibilities

Static analysis proves only the implemented AST/import/registration
constraints below. It does **not** prove arbitrary Go safe. Grants,
tenant scope, dynamic references at runtime, Effect semantics,
fencing, and infrastructure controls are enforced at their actual
runtime/admission layers (fx grant gate, broker mediation, dispatch
authority).

| Negative case | Layer | Rule / mechanism | Proof |
|---|---|---|---|
| Private Studio imports | admission static | `imports/denied` + boundary | `fail-authority-imports` fixture |
| DB access in Role 2a | admission | `v3/role-db`, `role-target/2a-database` | `fail-role2a-db` + roletarget tests |
| Direct provider SDK / raw HTTP | admission static | transport rules | `fail-transport-direct`, `fail-transport-dial` |
| Unknown/unsupported Capability ID/version | admission + runtime | `v3/capability-ref`, `v3/version`; fx descriptor gate | `fail-v3-capability`, `fail-v3-version` |
| Declaration without valid grant | **runtime** | fx mint gate + grant evaluation (EX-02/09) | fx credential legs (e.g. `TestConsumeReevaluateDenies`) |
| Dynamic/unresolved references | admission (+runtime backstop) | `v3/site-uses` dynamic-ref denial (G3-07), `v3/registration` Spec-less | `fail-v3-dynamic-site`, dot-import leg |
| Missing/mutated LogicalKey | admission | `v3/logicalkey`, `v3/unkeyed` | `fail-v3-logicalkey-*`, `fail-v3-unkeyed` |
| `miniapp.json` mismatch/omission | admission | `derived/mismatch`, `derived/missing` | `TestDerivedComparison` |
| Malformed registration | admission | `v3/registration` | `fail-v3-registration`, dot-import leg |
| Provider use by Class A | admission | `v3/classa-provider` | `fail-v3-classa` |
| Unsupported target / role matrix | admission | `role-target/*` (G3-03) | roletarget tests |
| Uncertain op bypassing Effect | admission + runtime | `v3/site-uses` (Effect outside Uses), transport rules; fx Effect sole path for bound caps | `fail-v3-site-uses` — residual: indirect Go calls beyond site verbs are bounded by import/transport rules, stated honestly |
| Stale callback | admission + runtime | `v3/signal` expiry; runtime signal expiry | `fail-v3-signal` |
| Altered policy/Skill/catalog binding | admission (snapshot) | closure digest + derived fingerprint mismatch | digest/derived legs; catalog binding from G3-08 |

Diagnostics carry file, line, rule ID, message, and fix on every
finding (`admit.Finding`).
