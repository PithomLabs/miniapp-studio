# Adversarial review prompt — Miniapp Studio v0.2.4 (Phase 1–2)

You are an independent hostile reviewer. You did not write this code. Your job is to find a real defect or an overstated guarantee, not to summarize. Inspect source, call paths, tests and evidence directly; never trust a plan or commit message as proof.

## Scope (review every item)

- `runtime/execb/execb.go` `NewGovernedHost` and `runtime/execb/budget_bind_test.go`
- `runtime/execa/execa.go` `NewGoverned` and `runtime/execa/governed_test.go`
- `runtime/fx/credential.go` `BindBrokerCredentials` and its test
- `broker/budget.go` `ListReservations`; `runtime/operator/budget.go` (`BudgetReconcile/Settle/Release`); `runtime/cmd/studio-op/main.go` budget verbs; `Taskfile.op.yml` budget tasks
- `grants/grant.go` `Actor`/`ActorVerifier`/`RequestAs`; `receipts/receipts.go` `AuthorityAuthenticated`
- `runtime/agentchannel/*` (token mint/verify, keyring, replay, resolver, K6 replay)
- `fly/lifecycle_checkpoint.go`, `fly/lifecycle.go` (`doLockedExtra`), `fly/lifecycle_fake.go`, `fly/lifecycle_checkpoint_test.go`
- `plans/v0.2.4/gg-24-1-sprite-lifecycle.md`, `plans/v0.2.4/grant-expiry-assessment.md`, `plans/v0.2.4/role2a-transport.md`
- Evidence under `plans/evidence/v0-2-4/`

## Ground rules

- Cite `file:line` for every claim. No claim without a path.
- A test that skips is not evidence of behavior. A fake-backed test is not live proof.
- Distinguish: observed fact / inference / unknown.
- Check the negative paths, not only the happy path.
- Do not propose new architecture; find violations of the stated ones.

## Attack checklist (each needs a verdict with evidence)

1. **Budget activation:** Can a provider-calling host still be constructed without `fx.Budgets` through an exported path (`NewHost`, direct `fx.Driver`, struct literal, `BindBudgets(nil)`)? Does `NewGovernedHost` actually arm `BudgetAuthority`, and does a nil/typed-nil pool defeat it? Is `TestGovernedHostCannotForgetBudgets` able to fail for the right reason (mutation check)?
2. **Class A approval:** Does `NewGoverned` validate a *usable* policy, or only non-nil? Can a caller pass a typed-nil interface or a no-op policy and claim activation? Is the approval consumed inside the command transaction and revalidated (read `runtime/execa/approval.go`)?
3. **Broker credentials:** Does `BindBrokerCredentials` accept any input that lets raw token material bypass custody? What happens with a typed-nil broker or evaluator? Is the minter's grant evaluation before mint (read `runtime/fx/credential.go`)?
4. **Reservation reconciliation:** Can `BudgetSettle` settle a reservation whose effect is not CONFIRMED (race between correlate and settle, aggregate state, stale attempt)? Can `BudgetRelease` release an UNKNOWN or cross-tenant reservation? Is the audit written on every mutation and refusal? Is the reservation ID parse injective (namespace/key ambiguity)?
5. **Authenticated actor:** Can `RequestAs` record `authenticated` without the verifier (typed-nil verifier, concurrency on `SetActorVerifier`, verifier error swallowed)? Does the receipt authority kind match the persisted truth? Is the verifier consulted before any SQL?
6. **Turn transport:** Can a token be forged, replayed across tenants, accepted after expiry, or accepted with a different audience? Is the replay claim before downstream execution and after all validation? Is the K6 claim TTL >= max token lifetime? Does the resolver read identity from the body/query? Can the Sprite obtain the signing key through any exported API?
7. **Sprite lifecycle:** Does restore/fork verify isolation BEFORE the effect? Can a failed attestation still produce a success receipt or advance state? Can a replay re-run the provider effect? Is the fork target existence check race-free under the controller mutex? Does `doLockedExtra` preserve destroy's pass-through pre-state?
8. **Export freeze:** Was the golden regenerated with only intended hunks? Is any added API able to widen authority unintentionally?
9. **Claims vs evidence:** Does any document claim a guarantee the code does not enforce (e.g. "production host binds budgets", "live Sprite proof")?

## Output format

For each finding: ID, severity (Critical/High/Medium/Low), `file:line`, observed behavior, expected invariant, and a reproducing test or exact steps. Then:

**Verdict:** APPROVE / NEEDS-REWORK / REJECT

An APPROVE requires every checklist item to have evidence. List residual risks separately and do not label a skip as a pass.
