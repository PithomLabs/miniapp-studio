# G2-03 — grant→Connector runtime checks + type-split decision (note)

**Status:** first slice implemented (descriptor gate + mapping
seam). Full card remains open for G2-08-owned remainder.
**Baseline:** `vision/v02-impl` @ `d6f48c9` (after G2-02).
**Sources:** V3 §12/§19, `adv_review_prompt10.md`,
`g2-02-design.md` §C.4/§H, `prompt4.md:344-350`.

## Ratified grant mapping (G2-03)

`grants.Evaluate(object, operation)` at the credentialed
Effect boundary resolves as:

- object := `CredentialBinding.GrantObject` if set, else the
  canonical `call.Cap.Ref().ID`;
- operation := `CredentialBinding.GrantOperation` if set,
  else `call.Decl.Name`.

Distinct object≠operation rows are now exercised (happy leg
plants operation `charge.execute` ≠ Decl.Name `fx.test`).
SubjectID = trusted `Perm.Subject` else Actor; subject TYPE
resolved by the grants oracle (workload → operator fallback
on subject denial only) — never host-classified. G2-08 owns
trusted workload attestation and may replace resolution;
the mapping inputs above are the seam it consumes.

## Descriptor runtime gate (implemented)

`Driver.BindDescriptors` registers validated
`connector.Descriptor` snapshots keyed by canonical ID
(key==ID, `Validate()` fail-fast). In `mintAndConsume`,
before grant evaluation:

- no descriptor registered → terminal deny (fail-closed);
- descriptor Roles lacking `role-2b` → terminal deny
  (Role 2a / UI-Edge never mint at the 2b Effect boundary);
- non-empty `Targets` not containing the effective binding
  target → terminal deny.

All denials are `errMintDenied`-class (`tryTerminal` +
`noSendMarker`, zero provider contact). Uncredentialed
bindings skip the gate (explicit classification). This is
host registration data, not a catalog/registry (G3-08 owns
the catalog; no discovery, no lookup beyond the bound
capability's own entry).

## Type-split decision (recorded, deferred encoding)

`SpriteGrant`/`MachineGrant` are named in V3 §12 (G2-5) but
**defined nowhere** (verified: only `v3_plan.md:201`).
Semantics from prompt4 evidence: Sprite = Role 2a model
Connector only (Fly-verified surface); Machine = negative by
default → 2b path is grants/broker (today's workload-subject
grant). Decision: **no DB/type split now.** Encoding a
Sprite/Machine split before the G4 role manifest (D-01)
defines the authoritative role source would fabricate the
very signal G2-02/G2-03 are forbidden to invent. Encoded
now, as the subject-kind consequence only: 2a/ui-edge roles
are refused at the credentialed mint boundary (descriptor
gate above). Revisit at G2-08 (authorization boundary) with
D-01 available.

## Explicitly remaining for G2-03/G2-08

- Trusted workload identity attestation + forged-identity
  denials (G2-08).
- Business-authorization hook (G2-08).
- `fx.GrantStore` ↔ `grants.Store` vocabulary merge (both
  must pass today; merge owned by G2-08 reconciliation).
- Descriptor `Grants` free-text → structured scope (needs
  frozen-contract amendment path; CapabilityContractVersion
  is frozen by G1-05 — do not edit field set casually).
- Real `connector.Registry` implementation (later card;
  Fake-only today, honestly unchanged).
