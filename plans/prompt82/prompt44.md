# Prompt44 — Narrow re-verification: Bug6 F-7/F-4/F-1/F-3/F-5

You are the independent reviewer (not the implementer). READ-ONLY
re-verification of the prompt43 bounded findings fix round only
(commits atop 66833f0). Run local unit tests/fixtures; no push,
merge, dispatch, or live ops.

Verify:
1. F-7: probe cleanup app-absence accepts ONLY typed
   *NotFoundError (errors.As); generic/timeout/decode errors ->
   cleanup FAIL + proof withheld + app retained. Execute the
   generic-error regression test yourself; confirm success-path
   cleanup failure RETAINS a transcript (written before the
   withheld-proof return).
2. F-4: fake force-contract test exists and passes: started
   machine 412 w/o force + remains; force deletes;
   WaitMachine("destroyed") via tombstone; stopped deletes
   w/o force.
3. F-1: allocate shape-vs-request mismatch -> AmbiguousError
   both directions (pair-for-plain, plain-for-pair tests).
4. F-3: decoder skips null/empty non-pair elements.
5. F-5: live 412 maps to ConflictError (wire test incl.
   ?force=true query shape assertions).
6. Dispositions recorded accurately: F-2 wording (known
   compatibility behavior with potential unnecessary-
   reallocation consequence — NOT "harmless"), F-6 deferred to
   rerun transcript, evidence addendum in
   g6-bug6-fix-v1.log matches code behavior.
7. Diff hygiene: scope limited to prove.go cleanup verify,
   client.go allocate/decode + 412 mapping, tests; no other
   behavior changes; zero weakened assertions.

Deliverable: PASS/FAIL per item with command evidence,
recommendation on owner push + targeted rerun authorization
for the exact range, and anything still unverifiable read-only.
