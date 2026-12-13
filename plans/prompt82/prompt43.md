# Prompt43 — Narrow independent review: Bug6 machines client contracts

You are the independent reviewer (not the implementer). Review
ONLY the Bug6 range (commits atop e55a2f3: drill --name/capture,
machines IP/delete/lifecycle corrections, probe cleanup) plus
evidence g6-bug6-fix-v1.log. Read-only: inspect source/tests/
diffs, run local unit tests/fixtures only. No push/merge/dispatch.

Scope:
1. IP assignments: envelope-or-array decoding fail-closed on
   unknown shapes; classification from documented fields only
   (shared/egress/family; legacy wire "type" honored); pair
   handling explicit (IP empty, PairV4/V6 set, Type egress_pair);
   GET-first no-double-allocate preserved; tests use documented
   shapes (not invented fields).
2. DeleteMachine force: variadic option source-compatible with
   existing callers (machinecontract sweep stop-then-delete,
   zero force call sites outside probe cleanup); live
   ?force=true only when requested; fake 412 precondition +
   force path tested; error text preserves provider code.
3. Lifecycle responses: Start/Stop/Restart/Wait decode the
   documented non-Machine shapes (field names per OpenAPI:
   migrated/new_host/previous_state; ok; event_id/state/version);
   Restart actually sends timeout (and signal semantics as
   documented — verify absence of signal arg is honest);
   HealthCheck = Wait + GetMachine with signature preserved.
4. Probe cleanup: force-delete ONLY probe-created IDs;
   destruction verified via Wait-for-destroyed (not list alone);
   secret absence verified via SecretsList (not delete-response);
   app delete gated on both verifications + absence verified;
   failure withholds proof and retains app; sanitized shape
   recording (no raw IPs/bodies in transcript detail).
5. Drill: --name flag form, delete-by-ID no-stdin-pipe +
   list-verify, fixture argv assertions; no other neon sites
   churned (bind/picker positional forms untouched).
6. Diff hygiene: confirm scope = fly/machines/{client,fake,
   machines}.go, fly/machinecontract.go (sweep stop-first),
   cmd/od5prove/prove.go, scripts/g6/restore-drill{,-fixture}.sh,
   tests, docs. Zero dbenv/kernel/lease/ceiling changes; zero
   weakened assertions (test edits limited to contract-shape
   updates with stated rationale).

Deliverable: verdict per item (PASS / PASS-WITH-FINDINGS / FAIL)
with file:line evidence, bounded findings with minimal fix
specs, recommendation on owner push authorization for the exact
range ahead of targeted reruns (g6:restore-drill, g6:fly-proofs).
State anything unverifiable read-only (live shape nuances beyond
transcripts, e.g. ip_pair inner keys on the wire).
