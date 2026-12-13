# Charter Amendment v1 (APPROVED) — PG18-only database standard

| Field | Value |
|---|---|
| Document ID | `charter-v0.2.0-amendment-pg18` |
| Version | **v1 APPROVED** |
| Date | 2026-12-11 (UTC) |
| Status | **APPROVED by Isagani Mendoza/Miniapp Studio on 2026-12-13 — in effect as part of the governing charter set from that date; the unamended charter is read subject to this amendment. Approval recorded in the Approval block below.** |
| Amends | `plans/prompt82/charter-v0.2.0.md` (claimed clauses only; all other charter text unchanged) |
| Prepared by | G5-07 (agent prep; approval authority is the owner's alone) |

## Purpose

Align the charter's PostgreSQL standard with the owner decisions
already in force (Prompt5 §2 PG18-only for v0.2.0; V3 §17 PG19
deferred post-v0.2.0; TB8 kernel adapter on owner-managed Neon
PG18). Today the charter text still mandates dual PG18+PG19
local lanes, contradicting the governing V3 plan and every gate
as built. This amendment is the versioned correction vehicle —
the charter file itself is never edited in place.

## Amended clauses (each: current → amended)

1. **Charter line 37** (scope bullet): "Docker PG18/PG19 local
   compatibility" → "Docker PG18 local compatibility (PG19
   deferred post-v0.2.0; no lane, digest, or claim)".
2. **Line 236** (§4.5 topology): "Local development/test:
     Docker PostgreSQL 18 + Docker PostgreSQL 19 → deployed
     Miniapps: Neon PostgreSQL." → "Local development/test:
     Docker PostgreSQL 18 → deployed Miniapps: Neon PostgreSQL.
     (PG19 deferred post-v0.2.0: no local PG19 lane, digest, or
     claim.)" (Prompt30 R-1: this site spells "PostgreSQL 19",
     missed by the original PG19-only enumeration.)
3. **Line 246** (dual mandatory lanes): both lanes mandatory →
   "Docker PG18 is the sole required local lane. PG19 is
   deferred post-v0.2.0: no v0.2.0 lane, digest, CI job, or
   compatibility claim. A hermetic Go test run does not
   establish DB-backed test success."
4. **Line 248** (downstream alignment gap): framework target was
   PG18/PG19 dual → "The framework target is PG18-only for
   v0.2.0, matching the downstream PG18 Docker harness; no
   downstream PG19 conformance is required or claimed. Any
   future downstream PG19 adoption is a separately
   owner-authorized change (V5-04 scope), never a silent edit."
5. **Line 250** (container contract scope): "All PG18/PG19
   containers" → "All PG18 containers (the only local lane);
   PG19 containers are not provisioned in v0.2.0."
6. **Line 265** (state management row): "Local PG18/PG19" →
   "Local Docker PG18".
7. **Line 286** (Factor IV row): "PG18/PG19 local tests" →
   "PG18 local tests".
8. **Line 292** (Factor X row): "PG18/PG19 local plus Neon" →
   "PG18 local plus Neon deployment contract tests".
9. **Line 331** (typed schema contexts): remove "local Docker
   PG19" from the context list; PG18 local, Neon 2b, Sprite 2a,
   and isolated contexts remain. No-fallback rule unchanged.
10. **Line 337** (credential categories): "local Docker PG18/PG19
   test credentials" → "local Docker PG18 test credentials".
11. **Line 468** (deliverables): "independent local Docker PG18
    and PG19 DB-backed test evidence" → "independent local
    Docker PG18 DB-backed test evidence (PG19 evidence is
    post-v0.2.0 work, not a v0.2.0 deliverable)".
12. **Line 486** (container lifecycle): "PG18 and PG19 must
    share…" → "PG18 (the sole local lane) follows the common
    owner/reconciliation mechanism".
13. **Line 488** (evidence honesty): "Local Docker PG18/PG19
    proof is distinct…" → "Local Docker PG18 proof is distinct
    from owner-authorized Neon/Fly proof".
14. **Line 508** (closing summary): "Local database development
    and conformance run against Docker PG18 and PG19" →
    "…run against Docker PG18 (PG19 deferred post-v0.2.0)".

(Line numbers refer to the charter as of this draft's
preparation; if the charter moved since, the quoted phrases —
not the numbers — identify the clauses. The amended reading
must return zero hits for the BROAD pattern
`grep -inE 'PG19|PostgreSQL 19|postgres:19|19-alpine'
charter-v0.2.0.md` (Prompt30 R-1 correction: the original
PG19-only criterion missed line 236's "PostgreSQL 19"
spelling; 14 sites total by the broad pattern).)

## Capability/freeze insertions (completing G0-09's intended scope)

The pre-existing tracker reference to a G0-09 draft
(`charter-amendment-pg18-capability-DRAFT.md`, tracker line 117)
could not be located in this worktree (searched `plans/` — only
the tracker mention exists; same absence the Prompt17 assessment
recorded). This amendment therefore also carries the
Capability/freeze insertions G0-09 intended, as new clauses
rather than edits to existing text:

1. **Capability System clause** (insert after the substrate
   invariant): "The framework provides a three-layer Capability
   System: Layer 1 framework-managed lifecycle, Layer 2 explicit
   typed versioned Capabilities, Layer 3 the durable Effect
   authority. The canonical inventory is the eight-area catalog
   (`policy/catalog.json`); declarations never become grants;
   a Capability without real implementation, policy binding, and
   executable negative proof is not supported."
2. **Freeze clause** (insert after the precedence section):
   "The v0.2.0 observable contract freezes only on explicit
   owner approval at G6, bound to the generated
   `framework-contract/v0.2.0.json` manifest and the composed
   `task framework:check` gate. Candidate manifests before that
   approval claim no freeze. Post-freeze changes follow the
   change classes and Growth Gate in V3 §26."
3. **Growth Gate clause** (insert beside the expansion rule):
   "Framework expansion (public contract, Capability, dependency,
   provider, target, architecture) requires a Growth Gate
   proposal on the canonical eight-criterion template
   (`docs/architecture/growth-gate-template.md`) and recorded
   owner approval. Agents prepare proposals; they never
   self-approve expansion."

## Explicit non-changes

Everything else in the charter stands untouched: framework-only
posture, exactly two roles, kernel K1–K8, Fly exclusivity, Neon
as sole deployed database, Managed Postgres prohibition,
container lifecycle contract, evidence honesty rules, and all
product/architecture decisions. This amendment expands no
substrate and changes no gate: every gate already enforces
PG18-only.

## Effect on approval

On signature recorded below, this amendment became part of the
governing charter set on 2026-12-13; the G6 charter cut
(G5-07/V3 §19) records charter + amendment + manifest agreement
as one reviewed bundle. Before signature, engineering acts
followed V3/Prompt5 (PG18-only) as the owner decisions already
in force.

## Approval (owner completes — agent must not sign)

- [x] APPROVED (name / date): Isagani Mendoza/Miniapp Studio / 2026-12-13
- [ ] APPROVED WITH AMENDMENTS (record): ______________________
- [ ] REJECTED (charter stands unamended; record consequences): ______________________

Recorded 2026-12-13 by agent transcription of the owner's
decision message (charter amendment APPROVED AS DRAFTED); the
approval itself is the owner's. Original charter file unchanged;
this amendment is the versioned correction vehicle.
