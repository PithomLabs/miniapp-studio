# Prompt40 — Narrow independent review: bug4 runner corrections

You are the independent reviewer (not the implementer). Review the
bug4 remediation commits on local branch vision/v02-impl
(9122b68 cwd+cgroup, 221490c echo/VM/ceilings, plus evidence commit
with g6-bug4-remediation-v1.log). NOT pushed; do not push, merge,
tag, release, or dispatch anything. Read-only review: inspect
source, transcripts, and evidence yourself; run only local
fixture/guard commands if needed to verify claims.

Scope (narrow — these five items only):
1. CWD contract: shards.py execs the absolute -race binary with
   cwd=kernel/pgstore; decision1.py with cwd=t1/durable|t1/river.
   Verify: (a) no test-code changes in the diff (zero *_test.go);
   (b) inventory completeness — independently grep kernel/pgstore,
   t1/durable, t1/river for cwd-relative reads (ReadFile/Open with
   relative literals, testdata/, migrations/) and confirm only
   pgstore.go + migrations/*.down.sql are cwd-sensitive, durable
   embed FS is safe, river has none; (c) binary path absolutized
   before cwd change in both runners.
2. Verdict echo: dispatch.sh leg_line explicit conditional;
   confirm no double-expansion remains anywhere in dispatch.sh
   verdict path; underlying AND aggregation unchanged; fixture
   covers 0/0, 1/0, 124, NOT RUN printed lines exactly.
3. cgroup measurement: memory.peak reset/read on same fd around
   each build in both runners; label is cgroup_peak_memory_bytes
   (never RSS); unavailable path prints honestly and build
   proceeds; no getrusage/RUSAGE_CHILDREN remnants; semantics:
   peak includes python parent in same cgroup — is the label/
   evidence wording honest about that on Fly (dedicated machine
   cgroup) vs local shared slice?
4. Ceilings/sizing arithmetic: recompute from v2 transcript
   (neon-03-kernelt2-fly-v2.log): T2 shard walls, D1 leg total,
   guard compile @4x. Verify T2=600s (builds120+1.5x301),
   D1=300s (builds120+1.5x90), outer=1080s (120+600+300+60)
   derivations in code comments; VM default performance-4x/8192
   with env override retained; no dedup-vs-hardware attribution
   claimed anywhere in commits/evidence.
5. Safeguards intact: sequential shards; independent leg
   verdicts; completeness assertion unchanged in strength;
   secret/machine cleanup paths untouched; no lease/test changes;
   evidence log claims match observed gate outputs (spot-check
   transcripts/fixtures named, esp. framework transcript
   localgate-20261212T235025Z-p3483895 and RED/GREEN cwd proof).

Deliverable: verdict per item (PASS / PASS-WITH-FINDINGS /
FAIL) with file:line evidence, any bounded findings with minimal
fix specs, and an overall recommendation on whether the owner
should authorize push + one-invocation rerun. Explicitly state
anything you could not verify read-only (e.g. Fly cgroup exposure
— must come from rerun transcript).
