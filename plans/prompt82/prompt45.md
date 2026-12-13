# Prompt45 — Narrow re-verification: secrets APP boundary

You are the independent reviewer (not the implementer). READ-ONLY
re-verification of the secrets-sync/secrets-activate APP boundary
fix only (top commits on fix/fly-bind-contract atop df49f0b).
Run local tests/dry-runs only; no live Fly ops, no push/merge.

Verify:
1. Taskfile.dev.yml secrets-sync + secrets-activate: APP reaches
   the verb ONLY via env (STUDIO_SECRETS_APP from '{{.APP}}'
   env block); command texts contain no {{.APP}} interpolation;
   precondition tests "$STUDIO_SECRETS_APP" quoted (no raw
   template inside shell quotes). Confirm empty-APP behavior:
   precondition fails pre-command with guidance; valid APP
   expands (dry-run) with no --app text in command line.
2. Verb channel: resolveSecretsApp precedence flag > env >
   refusal via existing rxAppName (unchanged regex); both verbs
   wired identically; help texts name both channels. Execute
   TestSecretsAppEnvChannel yourself.
3. Injection proof: through the ACTUAL Taskfile path, payloads
   `x;touch <sentinel> #`, `$(touch <sentinel>)`, backtick form
   (sync and/or activate) execute NO shell effect (sentinels
   absent) and are refused by verb validation. Re-run at least
   the semicolon and $() payloads yourself.
4. Scope/diff hygiene: changes limited to Taskfile.dev.yml
   (two tasks), cmd/studio/devsecrets.go (helper + 2 call sites
   + help text), devsecrets_test.go (additions only — zero
   weakened assertions), evidence. No other Taskfiles/verbs
   touched; residual ENV_FILE/ENV interpolations in the same
   commands correctly documented as out-of-scope follow-ups.
5. Regression safety: full cmd/studio suite passes; framework
   retained log (g6-secretsapp-frameworkcheck-v1.log) claims
   match its body (exit 0, counts, transcript path exists).

Deliverable: PASS/FAIL per item with command evidence,
bounded findings if any, and recommendation on owner push
authorization for the exact range ahead of targeted reruns
(g6:restore-drill carry-forward unchanged by this diff;
g6:fly-proofs for od5 proof on final SHA).
