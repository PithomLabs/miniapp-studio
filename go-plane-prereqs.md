# Go-plane prerequisites

Placed by WU-0 (`plans/prompt68.2_plan.md` §13). Source: project memory
`personal_project:miniapp-studio/go-plane-prereqs.md`, copied verbatim
below. Record only — implementation of any item below requires its own
Owner authorization.

---

# Go-plane prerequisite: N3 HasGoFiles error propagation

Source: `plans/adv_review_prompt64_clearance.md` (N3 [LOW]); recorded per
`plans/prompt67.md` boundaries. NOT implemented in the N1/M4/N2 clearance
pass — this note is the record.

Reviewer wording: "N3 [LOW] `HasGoFiles` false-on-error masks the
no-manifest tripwire (non-blocking residual — no executable consequence
today, spec-only path ships spec bytes only; must fix before any Go plane)."
Probe note: "`HasGoFiles` loop-masking (N3 noted)."

Meaning: `admit.HasGoFiles` (`admit/closure.go`) returns false when the
workspace walk errors (e.g. symlink loop surfacing as a read error),
which masks the H1 no-manifest tripwire (Go code present but unreadable
looks like no Go code). Before enabling any Go execution plane,
`HasGoFiles` must propagate walk errors instead of returning false, with
a regression test (symlink-loop workspace must error loudly, not read
as Go-free).

Do not treat N3 as closed until that fix + test land and the admit suite
is green on them.
