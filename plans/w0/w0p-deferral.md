# Deferred-Decisions Register

## Entry 001 — W0P MiniappSpec planning metadata (finding E)

Date: 2026-12-01. Status: deferred, off W3's critical path.
Source proposal: base plan W0P (optional `Planning` section in
MiniappSpec with content-hash coverage).

Decision: do not change MiniappSpec for MVP planning metadata.
Prompt/plan/task/generator/skill provenance stays in Studio's
durable Postgres records + content-addressed artifacts (linked by
immutable IDs/digests); GitHub commit/PR provenance and deployment
receipts carry the software-delivery trail. This preserves the
separation between the miniapp artifact contract and the
orchestration control plane, and weakens neither spec validation
nor content hashing.

Revival bar (all required, in one design note): a demonstrated
external artifact consumer requiring self-contained planning
references outside Studio (named consumer + use case); hash
implications (coverage, stability goldens, old-spec compat);
validation implications (closed-matrix rules); approval
compatibility (ToolVersion analysis + round-trip proof);
migration strategy for existing specs. No revival on hallway
consensus — the note governs.

Review trigger: if W3 plan generation surfaces a concrete
consumer need, raise it against this entry; otherwise leave
parked through MVP.
