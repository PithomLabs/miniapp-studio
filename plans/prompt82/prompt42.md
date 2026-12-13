# Prompt42 — Narrow independent review: machines digest-set fix

You are the independent reviewer (not the implementer). Review
ONLY the machines digest acceptance-set change and drill capture
fix (commits on local vision/v02-impl atop e55a2f3; see evidence
g6-closure-findings-v1.log). Read-only: inspect source/tests/
diffs, run only local unit tests/fixtures. No push/merge/dispatch.

Scope:
1. Reconciler acceptance-set: verify (a) nil-resolver behavior is
   byte-for-byte strict legacy (existing fake tests unchanged +
   passing); (b) resolver set is computed once per Create and
   used on ALL checkTriple paths (fast-path adopt, create echo,
   ambiguous reconcile, retry); (c) foreign digests still
   conflict (negative test present); (d) intent extraction
   (metadata image-digest falling back to ImageURI @digest)
   unchanged; (e) resolver contract (must include intent) is
   enforced by acceptableDigests (intent always first/present).
2. Production resolver (fly/machines/resolve.go): registry auth +
   manifest-by-digest fetch; docker.io library/ implicit rules;
   ANY failure returns {intent} only (never widens on error);
   no credentials other than registry-anonymous token handling;
   endpoint seams for tests are test-only (no prod backdoors).
3. Wiring: fly/machinecontract.go runtime uses ResolveDigestSet;
   od5prove uses its pre-resolved index->amd64 mapping; confirm
   probe get-verify + metadata echo expectations remain coherent
   with normalized-or-not intents (metadata still carries INDEX
   digest as sent — verify probe assertions consistent).
4. Drill capture: create stdout+stderr appended to main drill
   transcript; final value-scan covers both DSN values; trap
   delete unchanged; fixture asserts create-phase lines present.
5. Diff hygiene: confirm scope = fly/machines/{reconcile,resolve}.go,
   fly/machinecontract.go one-line wiring, cmd/od5prove/prove.go
   wiring, + tests + drill script/fixture + docs. Zero changes to
   dbenv, kernel, leases, ceilings, or test assertions elsewhere.
   Spot-check evidence claims vs retained logs where cheap.

Deliverable: verdict per item (PASS / PASS-WITH-FINDINGS / FAIL)
with file:line evidence, bounded findings with minimal fix specs,
and overall recommendation on owner push authorization for the
exact reviewed range (including carried bug5/mint commits) ahead
of the closure rerun. State anything unverifiable read-only
(e.g. registry resolver against live Fly image refs — rerun
transcript-diagnosed via the probe's own resolve step).
