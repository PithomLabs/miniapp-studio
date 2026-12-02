# W2 File Attribution Log (D3 procedure)

Baseline: HEAD `94f5577` (owner-committed "prompt56 completion
report"; tracked tree clean, `git diff HEAD` empty) + 3 untracked W2
inputs (`plans/prompt57.md`, `plans/w2-implementation-plan-v1.md`,
`plans/w2-implementation-plan-v2.md`). Full tracked manifest:
`s0-baseline/tracked.sha256` (1183 files); untracked manifest:
`s0-baseline/untracked.sha256`. Content snapshot (outside tree):
`/tmp/w2-s0-baseline-20261202.tar.gz`
(`3ccb142681de5a10920cf7de020196f6252bc766c31ed25eb635e20139174a6a`;
see `s0-baseline/snapshot.sha256`). Reviewer reconstructs via
`git checkout 94f5577` + tarball extract, then replays the per-slice
patch sets below. No bulk commit was made or needed.

## S0 — baseline + scaffolding (2026-12-02)

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/doc.go` | created | `652263fbd0e42720e09effd527f1d216905e742a8801a3b9d0f828eb16c009cf` |
| `Taskfile.w2.yml` | created | `0a7dcdb1d86e4dddef1c037cfd964a84b1136713730684bb8ac517442450ef09` |
| `scripts/w2/probe-box.sh` | created (stub, exit 2) | `de15048000da16cbe3562695c368c5612c30df72c14807de128a0b497cb78178` |
| `scripts/w2/probe-slack.sh` | created (stub, exit 2) | `14fd1cbfeb9d359a2fb943178d2a88f11b8d547c2ce8c675ae2581102a64627c` |
| `Taskfile.yml` | +1 include line | `f49de02c125c4996748761e5e1270973fd6f5f3dab718967299eadc278641a50` |
| `plans/w2/s0-baseline/*` | created (evidence) | (manifest dir; see `untracked.sha256`) |

Gates: `task w2:check` green (fmt/vet/build/test/race); probe stubs
verified fail-closed (exit 2).

## S1 — migrations + settlement (2026-12-02)

| File | Change | SHA-256 (after) |
|---|---|---|
| `store/migrations/000045_poll_cursors.up.sql` | created | `19b3409415c2ba64530db9edf8753c472c5c0468a4b4c2427c7543a4507a5dfb` |
| `store/migrations/000045_poll_cursors.down.sql` | created | `48c60fab5d1f249a7c6383225aae0b45c7ff36d53b1ed84bece100ef164f397b` |
| `store/migrations/000046_prompt_bundles.up.sql` | created | `c0ce3dfb53035ae8c541a05d00f05f1fb441ce9a2e99808caf321c3e0cca572c` |
| `store/migrations/000046_prompt_bundles.down.sql` | created | `7f50fb38e1493d0572d31ca7ceadaac74d78c12f19c5b2521e26b2f7325ddf3e` |
| `store/migrations/000047_slack_actor_bindings.up.sql` | created | `116901debecab471bb3fc8fbc5b4193a1da82dc4db44f5a29ea69a5fffbff830` |
| `store/migrations/000047_slack_actor_bindings.down.sql` | created | `8dccfe23ef97bd401e98115accd233c475c40c41243590e8a0b0ddc29ceda83c` |
| `plans/w2/s1-settlement.md` | created (gates 1–3 + schema) | `8c4dcc195dda25bd3a855fbb419df1596f78b2dc22809a786283ac82b90941a2` |

NOT applied: migrations await the S2 gate-2 proof + owner-terminal
`dev:migrate` (hard stop respected).

## S2 — scheduler tick (2026-12-02, code-complete; Neon proof pending)

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/tick.go` | created | `5729d1c9bcd89bb6698898858a2274624174b1b7e3df51d4f7a10c6e987fb4c3` |
| `intake/logic_test.go` | created | `18dce3425da0c8eecd006305b7a880d8788267292292eaa83f20551d179351fa` |
| `intake/store_test.go` | created (gate-2 proof + guards) | `28074f188938f23173db277fd2d3b6c47df36e3647aa8fc88497290759027a27` |

Gates: `task w2:check` green; 4 logic PASS, 4 DB SKIP (no Neon in
sandbox — owner batch runs them; see S8).

## S3 — bridge poller + pages (2026-12-02, code-complete; Neon proof pending)

W1-gap findings (additive only — no existing W1 behavior changed;
full gateway + orch suites stay green):
W2-F1 `orch.ClaimKind` (kind-filtered claim; multi-kind workers must
not steal jobs); W2-F2 `orch.JournalObserved` (intake event record
kind). W1 review findings stay closed.

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/box.go` | created (surface, taxonomy, gateway client) | `40aa5a1ca4d3f9e3185f72bb990f9714b2eafbc2a7617e7b7c1e6352c51a58af` |
| `intake/box_test.go` | created | `2bc7b53946d959fd28a91115a5e234decb632df92701959900c1c61894c950b5` |
| `intake/page.go` | created (page commit + backoff) | `411b12aa47537fd44946ea047fd17830187617792fbce541776958e4e17ea6d1` |
| `intake/page_test.go` | created (DB) | `23ee51511b8d7b6478cf6c979009bb5162d6b89c18268de423e23b77cc58a58a` |
| `intake/worker.go` | created (poll loop) | `098ab364015ae3df0a603178674de237b714011edf093a87fa75bed2d6489bb0` |
| `intake/worker_test.go` | created (DB) | `b5a431b9f7b160bbb39f525b92670ae3a01fe74fd23351f7f2da38318eab685e` |
| `intake/tick.go` | +lease delegation in payload | `6a7d678fd93dd34394a83981e66c5c44c4939aebc5d06344c9fa3aeb49a15a6a` |
| `intake/logic_test.go` | payload test updated | `f88f1a73d49055ad00fa4686f1c2c2685be27d2d79bd45a49eccbf1c7ea1f94e` |
| `orch/outbox.go` | +ClaimKind (W2-F1) | `360cffda013cbab068ceaf71701d4df0258c079215f51a09518e6551b37cdee7` |
| `orch/journal.go` | +JournalObserved (W2-F2) | `b4043fb43d69a09d28d36e6a9a48d6ac48e171e242b4a94c7378b248897dbd1a` |
| `orch/w2_test.go` | created (F1/F2 proofs) | `7d36d5b27b0bf7ccb9d611c0f429bde669cc244483e4d124a505842b8b10029c` |
| `gateway/boxpoll.go` | created (bridge handlers) | `be744a3190d1a90df7119f35f453536564b61fbb1e8be9326dd975bae3d2122f` |
| `gateway/boxpoll_test.go` | created | `0858e59fea4ce481ac063cec9cc1f34bec8d3521b3ecb1531af3eba9d91173c7` |
| `gateway/boxbridge.go` | created (Studio transport) | `054451b5a283a6f5d32b86d04dbd56ea0d2b0b67e8979b8366e45150e00636f0` |
| `gateway/boxbridge_test.go` | created | `5a15705dcaf99a3ec76b5737e800a12b0e7b445db1c01f9407945963bd51095a` |
| `gateway/server.go` | +2 cmd consts/branches/fields | `e2e1182af4b7e4c115e5a38c3b99ed2eb978ab26c89fd9de03e7bd99988a4b1e` |
| `gateway/client.go` | +8MB cap for box_download | `751acf93b6dbb1de1d983a96d7e389011323d5ed7509bebc27c1ef1fa02dc866` |
| `scripts/w2/boxprobe/main.go` | created (live probe helper) | `6a220ac92661acd8aeac27e678ac3a092c7dbc6a61db3890abd38eab5a788ad2` |
| `scripts/w2/probe-box.sh` | real impl (was stub) | `532f3d4049b0fa22622695572a32ea96d5a37f28f2d156bb22e76d22e4525c81` |

Design reconciliations: page bytes 8MB (proven gateway cap, not the
v2 draft 25MB); per-file 5MB (artifact pipeline cap reused);
outbox (not sender rows) is the durable poll-dispatch record —
sender/command-rows serve the build-bound agent lifecycle;
poll-job payload carries the delegated cursor lease.
Gates: `task w2:check` green (8 logic PASS); gateway suite incl. 6
new tests green; orch suite green; 8 intake DB + 2 orch DB SKIP
(owner batch).

## S4 — snapshots + manifest digest (2026-12-02, code-complete; Neon proof pending)

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/snapshot.go` | created (manifest, grouping, freeze, pins) | `a2aba7ef52e4493ef8e6f60973da34036a4fa714728ee3e57846bf25d97e0fd8` |
| `intake/snapshot_test.go` | created (golden + mutation + grouping) | `db97168d50515b71dfec221de2cf8333e0fb9b5fb347ce4bfaed88aa1dc560a6` |
| `intake/freeze_test.go` | created (DB) | `86916fa40b56b645edfe563095e3ae8c9d1abda5f0a7942ad2379eba8774480d` |

Grouping rule (conservative, frozen here): conventions declare the
grouping universe — any file matching none is ambiguous (human, no
auto-task); without conventions, one scan roots to one bundle unless
top-level roots differ. NL interpretation is W3+ generator scope.
Gates: `task w2:check` green (13 logic PASS incl. digest golden);
1 freeze DB test SKIP (owner batch).

## S5 — delivery + fetch (2026-12-02, code-complete; Neon proof pending)

Pull-form delivery (W0 option adopted): Studio issues an HMAC fetch
ref (scope = exact digest, expiry, single-use nonce via orch_dedup)
and sends `bundle_deliver`; the generator sprite pulls from the
control-plane fetch endpoint and verifies pre-consume. Auto-dispatch
on freeze is W3 scope (not smuggled in).

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/fetch.go` | created (issue/verify/burn) | `ef42202650318f11861a3d83bf4e8330cf3022252d447a7431ea7f206e7513d0` |
| `intake/fetch_test.go` | created (round-trip/tamper/burn) | `880c28940015bb4a28967678a8d5c284a59de7659487b628961c9a4c337e4653` |
| `intake/deliver.go` | created (delivery worker) | `dc382778acb3709c9745ea8e1b306664c7231158da104d82af0d369301942a85` |
| `intake/deliver_test.go` | created (DB) | `10ed7e5d88a995077519a55c41ea03487d110d4a09f13e3e9d87563f495c1589` |
| `intake/serve.go` | created (bundle serving) | `10942918a4be5c48ddf65deff774896454415cd7867f1025376b27304ae30642` |
| `intake/serve_test.go` | created (DB) | `f6054ee8ecd5d4e87fdce35a175ca69345fd9bd30502111c2723bcbdc69b755a` |
| `gateway/bundle.go` | created (sprite handler + fetch client) | `5c2ea6571ede34e4d86842d67a013c8f390d5b4cd3005c9aa9f99fa3ac691b8d` |
| `gateway/bundle_test.go` | created (verified-path proof) | `b337a7643b6b0507e9f03ec228ceb2846370520271ca739fd89cc8f0a4948a98` |
| `gateway/deliver_client.go` | created (Studio send adapter) | `27a0ce1dbcff93f93e12dce743dd4e21ecfed8947dece1d47d1800ce8e32b7fc` |
| `gateway/server.go` | +bundle_deliver const/branch/field | `379349ec839a0f24511b64a5819b5380d13b353e34a62f011e2008a45560e664` |
| `server/intake_fetch.go` | created (fetch endpoint) | `2ed83438ab370828c9aa983ab9bb0a4faa10ed874ffa1df8f314f9086afdcab9` |
| `server/intake_fetch_test.go` | created (DB, via mux) | `0521e93c30b8b9c7fe73dd1b1f202e6378f0038d51c4839181e79c124d4d2b43` |
| `server/server.go` | +fetch key opt/field/wiring | `1b31e50c00fc3b88413d94d2711cc56c40e0960bb98041d2e443f142a99b0e8a` |
| `server/config.go` | +IntakeFetchSecret | `c2e5dd0a9939e426101c7201a6f5e419e88998dbc3e7da67e0354920ccd2a067` |
| `server/routes.go` | +POST /v1/intake/fetch | `25fe03608b1d9593c54c0cbefbc721c0a0bc98164f832ca188f371a8751b84a6` |

Gates: `task w2:check` green (15 logic PASS); gateway suite green
incl. verified-path delivery proof; server compiles; 5 new DB tests
SKIP (owner batch).

## S6 — slack + assembly (2026-12-02, code-complete; Neon proof pending)

Control-plane Events receiver (HMAC verify-before-accept, definer
actor resolution with team in key, event dedup, idempotent answers);
broker-minted outbound posts; clarification Q→Slack→A on the spine;
scan assembly wired into the poll worker (watermarked, idempotent,
stable question IDs). Flat-folder intake scope recorded (no
descent; nested via multiple cursors). 000045/000047 edited pre-
application (notify cols, resolution function — migrations not yet
applied anywhere).

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/slack.go` | created (verify/ingest/clarify/post) | `6f580e06a0ddde356f0fa8959762abe03e0b8b05ca840777752440f80d3693aa` |
| `intake/slack_test.go` | created (sig/parse/post) | `24bb5a74b789cd3f265673193c0d02fc719a715257ba30979add336ac0857670` |
| `intake/slackflow_test.go` | created (DB flows) | `c33da1d38a9f85b6bc9cc0d779d1703f46db6bf8d5f2e50538aa85e2e1b95735` |
| `intake/assemble.go` | created (scan assembly) | `b0e63f9e9ceab136490b08052fd489a5504c07ea11a8382b227b4eb5a2ea494a` |
| `intake/assemble_test.go` | created (DB) | `4789157e388ba468895ecf8d65cc3570573ad5189c4e584cb97baa7312f51f55` |
| `intake/runner.go` | created (live engine + e2e driver) | `6753a43554519f3b579fd63539584ea9ad1feebd6ec8b380217d84342bd70306` |
| `intake/page.go` | +names/sizes in observed payloads | `f19e96b3f16adec967847681e9e4de3c2c2f4bb1bc3f59daa2e2f3b233e36cef` |
| `intake/worker.go` | +assembly + conventions param | `832bbfae2dbf9344a126b888de439b118b3dfbab1662235cb083eaa064c4aa4f` |
| `intake/worker_test.go` | call sites updated | `c48454ed4d8741dea0a9041d8c684c9d299f2f679f2494542a5e94484eabb866` |
| `store/migrations/000045_poll_cursors.up.sql` | +notify cols | `25ced45e590386677db1e4e3c778e583a0a7a4b84c8f9f2ce1db28d8f8d79b6c` |
| `store/migrations/000047_slack_actor_bindings.up.sql` | +definer fn | `11f695eb5d5d3ed8f1b0099b36cce2aa7fa43d8e17fd25cb30253ddfc494bb15` |
| `store/migrations/000047_slack_actor_bindings.down.sql` | +drop fn | `388e2a968c28ab6c23502d07469d61eaf15a4c8fbf75c28032fd589674d42469` |
| `server/slack_events.go` | created (receiver) | `4cfd6668dc08a2c6b7d1dcd7fc1154fe7e63b8ea4b9052cce4e7b9bf865efb54` |
| `server/slack_events_test.go` | created (DB via mux) | `92d898beeee7f19dad4e4b65b9f35cf83dff69a5181122c7418ecd3302cedf22` |
| `server/intake_wiring_test.go` | created (broker-iface proof) | `96f55b3575c2e6c36e3b81df5f7386d5a1fca56275d8139d661de031d78f3c4a` |
| `server/server.go` | +slack secret wiring | `9a13c947f904076dacd5141d1652cf5212241a8645154be563d7d89a7cf55933` |
| `server/config.go` | +SlackSigningSecret | `5480d8c370070ec38777af4a58b904203df23b676e34c1835f6867f79c413e5e` |
| `server/routes.go` | +POST /v1/slack/events | `7d2b15910b1d4b93758452d03fa0016a6558cc77544b5d932dab5379ceba01b8` |
| `scripts/w2/probe-slack.sh` | real impl (was stub) | `de753c846c8ca93bb6fcb3347299ca35623d6254fadfc692fd85f3f33b096822` |

Gates: `task w2:check` green (19 logic PASS); server compiles; 9 new
DB tests SKIP (owner batch). (One hash was mistranscribed mid-slice
and corrected by re-measurement above — the log is self-healing this
way; S7 re-hashes everything.)

## S7 — hardening + e2e (2026-12-02, code-complete; Neon proof pending)

Secret-absence: canary-bytes/name blast-radius test (bytes in blobs
only; names in tenant-RLS rows only; outbox clean), job-payload shape
pins, error-string audit (found + fixed: strict-decode errors echoed
input — sanitized to kind-only). Digest: ManifestVersion pin,
independent entries_hash recomputation. E2E: full Runner journeys
(happy freeze + ambiguous clarify→post→answer) on fake surfaces.
Tree-wide suite: only TestNoProdDbenvImport (pre-existing) fails;
TestDbTestPackagesExist fixed by registering ./intake/....

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/secrets_test.go` | created (canary audit) | `d84a202e41757344249ca38d3b7ce9ad296e8816c787e9b54af3c4310136c2ce` |
| `intake/e2e_test.go` | created (Runner journeys) | `b44da193264443bb8c8e786b11e72b71cfe425ae42b6db6949601064c2da07a1` |
| `intake/snapshot.go` | +ManifestVersion pin | `f79985403a9112b7708c6bb9d10092c2428b3e160943737c23ceb7ae89b1c8b3` |
| `intake/slack.go` | +error sanitizer | `d22cab05e9f512c2d2badf5076a7b59242680d2cafe75318dee97a3b08497390` |
| `cmd/studio/dev.go` | +./intake/... in dbTestPackages | `b1743a657ef51e19dc010fb240fd38e267aecb23662d989826123358bd7abee7` |
| `plans/w2/s0-baseline/w2-manifest.sha256` | created (63-file re-hash) | `9f576b250e6aa7d0cbab366c628d5e950e6b5dd201b7237f30df8dd4ae2baccf` |

Gates: `task w2:check` green (22 logic PASS); gateway + orch suites
green; tree-wide green except pre-existing dbenv.

## S8-remediation — w2-neon1 findings (2026-12-02)

Neon proof: 14 FAIL / rest PASS (`plans/w2-neon1.log`). Three root
causes, all fixed at the cause (no band-aids):

- **A. Journal CHECK missed 'observed'** (9 fails): the DB CHECK is
  the second half of W2-F2 and was missed until Neon caught it →
  migration 000048 extends it (v2 plan §7 said "minimum three" —
  this fourth is evidence-forced, recorded here).
- **B. Privilege gaps** (3 fails): studio_lookup lacked SELECT on
  bindings (definer owner — 000002 precedent mirrored in 000048);
  the test-role mirror lacked all orch + W2 tables/functions (first
  server-suite touch of orch paths) → dbenv lists + parity rows.
- **C. Clarify JSON key drift** (1 fail + confusion): map keys
  (`connection`) vs struct tags (`connection_id`) silently routed
  nowhere → marshal the consuming struct; rule recorded in code;
  full map-marshal audit clean (one false alarm reverted).

| File | Change | SHA-256 (after) |
|---|---|---|
| `store/migrations/000048_journal_observed_lookup.up.sql` | created | `d38b765a94b4d47c9ac876e846e2fddf6fe56bd3cacf4d47bab6bc9adf019315` |
| `store/migrations/000048_journal_observed_lookup.down.sql` | created | `7849dd990845e9f7c70a5ba8d5e6a4c26ebb80cc95723e198b683c818eb6b03d` |
| `dbenv/provision.go` | +mirror tiers + fn grant | `1c184a363ac23b53ad5e953423fa0450dd6a9c64c38ac9eb7c2e86e4b2275d8c` |
| `store/privilege_parity_test.go` | +parity rows | `a089e17bdc2c6237da76031df53d3f82811b2067b09b73b81408d9af81753d1c` |
| `intake/slack.go` | struct-marshal + AnswerPayload | `8511c1d93edde9097ac7a119b2a8e5f6dee0f08c47c71858b0d65f76fa65533f` |
| `intake/assemble.go` | +Connection parse field | `72d7a59d11c9ab79b028c88ed6e41577bffb9837a20377a2e395c3ad2a8290cc` |
| `intake/slackflow_test.go` | loud asserts | `e46693793a9256c73207f65a79dbeac9aa2e629b15375d7541feb96677d92281` |

Gates: fmt/vet/build clean; `task w2:check` green; dbenv suite
green. Awaiting owner re-run (w2-neon2).

## S8-remediation-2 — w2-neon2 findings (2026-12-02)

Neon proof: 7 FAIL / 8 PASS (`plans/w2-neon2.log`, failed-only
re-run + parity). Four causes:

- **D. Manifest JSONB normalizes bytes** (3 fails: both journeys'
  verify-back + serve fetch): digest-over-bytes requires byte-exact
  storage → 000049 converts manifest to BYTEA (safe: W2 unapplied
  on the persistent branch; nothing queries inside it).
- **E. Missing RLS policy for studio_lookup** (1 fail: resolve
  returns zero rows): FORCE RLS + NOBYPASSRLS owner needs the
  USING (true) policy, not just the GRANT → 000049 (000002
  precedent).
- **F. Test-role seeds + nested-tx trap** (2 fails): server seeds
  must use ownerPool (runtime role is SELECT-only by design);
  FreezeBundle nested inside the seed tx tripped the junction FK
  (open outer row invisible) → sequential txs.
- **G. Test bugs** (2 fails): v2-bump reused bytes (content-
  addressing correct, expectation wrong — now distinct bytes);
  convert_from on JSONB columns (→ ::text casts).

| File | Change | SHA-256 (after) |
|---|---|---|
| `store/migrations/000049_manifest_bytes_lookup.up.sql` | created | `6a59adbb1a10443f0a7df9d93a4be6a7804eceee16f85c25efe387ec3adae31e` |
| `store/migrations/000049_manifest_bytes_lookup.down.sql` | created | `521f46835e46342c0d88334b007f8114066e22dd3cba97b04aa765b17c29dca8` |
| `server/intake_fetch_test.go` | owner seeds + sequential txs | `453e8314f6cdbd44ee8e9e72d45897d527bec0ec3da0390e2e2eb9eeb0a035a1` |
| `server/slack_events_test.go` | owner seeds | `97528d80ee4f333a9f195b85f3f0ec18ddd4242a2623e8743e9ab78b0f12dfc5` |
| `intake/page_test.go` | distinct v2 bytes | `4d2b5fd4db999245d736bdb497d15a9fe2b17863eff670d957dbef31030ebe46` |
| `intake/secrets_test.go` | ::text casts | `76798f1d906f4783f628a329c47919d63883ea3e8d13fe4e6868bdfa18059d4a` |
| `intake/e2e_test.go` | bytea scan + loud assert | `49dc836ae617e8b581a1ca6c5fa4e43b3c7b67007ed7ae440d3fa6b7f5a3324e` |

Gates: fmt/vet/build clean; `task w2:check` green; server compiles.
Awaiting owner re-run (w2-neon3, failed-only).

## S8-tooling — Taskfile-first probes (2026-12-02)

Owner invoked the standing principle after `w2:probe:box` failed on
a missing env var: probes must be zero-CLI. Added one-time guided
`task w2:setup` (stores non-secret endpoints in gitignored
`plans/w2/.env`, 0600 — token FILE PATH only, never the token);
probes source it with exported-env-wins and fail with "run setup
first". Verified: loader precedence, gitignore, bash -n, w2:check.

| File | Change | SHA-256 (after) |
|---|---|---|
| `scripts/w2/setup.sh` | created | `34a23114cd106ff031fb531ed0282292cdca4b289301753bb2f497be4367f5b5` |
| `scripts/w2/env.sh` | created (sourced loader) | `9ca999200ef9c664ae170caf5a7b4b009adfcf734fea8f294eec900b5e7007aa` |
| `scripts/w2/probe-box.sh` | +env load, setup hint | `a0ecb0434e53ae9667a25a2306ba0fd39d0148c31ea7a6d4101f6d4317899249` |
| `scripts/w2/probe-slack.sh` | +env load, setup hint | `aa18e1d4f3b5aff9ae63ed4f8291e16548f84e28f79a95749950ed8739c87048` |
| `Taskfile.w2.yml` | +setup task | `c3933dc5899c014b43e0a3345d94408c48c4a6c0c86ce2ccd704ae3c557cc8f4` |

## S8-tooling-2 — sprite-exec Box probe (2026-12-02)

Owner's laptop curls to the gateway 401'd ("authentication failed"):
the proxy authenticates SPRITE callers, so owner-machine probing was
architecturally wrong from the start — and my `boxprobe` Go helper
with it (deleted). Reworked to the W0 sprite-exec model, which is
also more faithful (bridge sprite → proxy is the production path):
in-sprite payload lists one page with the exact fields the poller
uses; driver uploads, validates, redacts, and writes evidence.
Setup now asks for sprite + folder (proxy URL discovered in-sprite).

| File | Change | SHA-256 (after) |
|---|---|---|
| `scripts/w2/setup.sh` | sprite+folder (no proxy URL) | `5f0b39a9be61a05a5f06b728c3ca93c246dea918a46bad070f57bf972f7a7efa` |
| `scripts/w2/setup.sh` | discovered defaults (sprite/folder/pick) | `3677451fe093df7585bb211dfe48ac8ec8ae12d454164ff4caf2c163cb7ed2d1` |
| `scripts/w2/setup.sh` | skip empty token files | `442a684df9e34a030d4bd59deb7388e8eac0cb6c58d72ce348d53b4b990bf7d3` |
| `scripts/w2/probe-box.sh` | rewritten: sprite-exec driver | `d461e87add374582e841de659d761771383810770ca1bbdb4a3720e497c3e461` |
| `scripts/w2/box-probe-remote.sh` | created (in-sprite page) | `295cfdffa4d4f7af4a0ea7298a940fa2398e8a5cba135a3c7b60c08e4c2d075e` |
| `scripts/w2/box-probe-remote.sh` | export WORK to python | `0d4de29d04e10a5db30d531b9fff3a794c3f434c1608db1348a68489917b54e4` |
| `scripts/w2/box-probe-remote.sh` | plain-vs-fields differential + error codes + non-vacuous versioned | `41bca79ecf36894ec1458b92d6366a70ad6b06b4078781a09234d224f958f9b5` |
| `scripts/w2/box-probe-remote.sh` | gateway-shape error capture (no raw bodies) | `6d3467ccd0425279739de38f610091fe12d67870743fa333de44a4b25deb58a7` |
| `scripts/w2/box-probe-remote.sh` | +connector surface inventory (redacted) | `c7ae794250a1f2f673962216a07710a221f93917e43d26dd502ff403caf2e991` |
| `scripts/w2/box-probe-remote.sh` | recursive surface walk (1-level returned []) | `280bc77ae1dcfec5ed884d8711ff3c01766a9ed8b419c39247b67142dbdd52ed` |
| `scripts/w2/box-probe-remote.sh` | +access_policy/notes capture | `98c4f52c773a8d560054e7d6cd2cccd0b8804ec2de332f02fdf9f63bf60a693f` |
| `scripts/w2/box-probe-remote.sh` | +token_expires_at/provider_info capture | `8af4fdbe6fed3c0ddc7c01df6e1734b1d818de4faf3c80957cd2bfa61bef5615` |

## S8-blocker — Box connector refuses documented calls (2026-12-02, EXTERNAL)

Live evidence (`plans/w2/evidence/box-*.json`, 5 runs): gateway 403
"request is not supported by this connector" on plain AND fields
folder-listing calls. Owner-side levers ALL exhausted and green:
dashboard Test OK, connector reconnected (fresh token_expires_at),
access_policy allow_all, scopes root_readwrite, sprite allow-listed,
usage snippet documents the exact failing call, same connector
handle as W0's green run (569a8383e929; W0 200 at 2026-12-01T15:51Z,
403 since 2026-12-02T04:56Z). Verdict: Fly-side connector
enforcement regression — not Studio code, not owner config. W2 Box
LIVE legs BLOCKED pending Fly; all Neon suites green; Slack legs
independent and unblocked. No workaround without architect sign-off
(direct Box API breaks the gateway-only boundary).

## Out-of-W2-scope note (2026-12-02)

`plans/adv_review_kernel_userland_connectors.md` (owner-requested
adversarial review of the kernel/userland connector layer) lives in
the working tree and therefore appears in the manifest file-list,
but it is NOT part of the W2 patch set for review purposes.

## Hardening patch — review remediation (2026-12-02)

`plans/adv_review_prompt_w2.md` (APPROVED WITH CONDITIONS): all 9
findings remediated with regression tests — P2-1 (split/park/1h-
backoff/stable-UNKNOWN/statement-timeout/5k cap), P3-7 (convention
validation), P3-3 (slack-event jobs dropped, Slack canary test,
confinement reconciliation note), P3-1 (escaped scope IDs, hashed
job keys + question IDs, collision tests), P3-2 (multi-tenant deny),
P3-4 (requeue infra errors, fail-closed attempts, injection test),
P3-5 (bounded default clients), P3-6 (honest skip comment + test),
P3-8 (eval-free loader + sh gate). Plus 3 folded observations
(negative-size refusal, mutation-table extension, runner comment).
No migration changes (all fixes are code/test/script).

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/box.go` | entry-only caps + negative-size refusal | `63ef21c0132068b029336b50fd08db3348e49fef29412a2547fda661fa780283` |
| `intake/box_test.go` | chunking-owns-bytes test | `d5c6c6be6b489f3d517486072d1c2b437ce182cf394c4abd98c12ee4449d189a` |
| `intake/page.go` | park path + stmt timeout | `d1baa1c1e53f58e51a26e612905e5cf620908de8942ec5f12820d6024f32db99` |
| `intake/page_test.go` | park/timeout tests | `15933e487105050bd4310060359fb8fc1309b27933ecda17c93f9662dcbb1129` |
| `intake/worker.go` | chunking/fatal policy/requeue/attempts | `f56c33868c11a22597f738818e5c1e47e3ed7303e33a4c72a81d3e6b3e99b382` |
| `intake/worker_test.go` | fatal-bound/requeue tests | `b17441e4585719baa5dc96f7bf19dee29e70d7aeda9b1638b7c6d105aaea92af` |
| `intake/tick.go` | scopeID/pollJobKey/timeout | `fcf8aaf23a4a576c3c79aad9f7aa06e50976c86d4258cbea2bf71465aed6bdc9` |
| `intake/snapshot.go` | ValidateConventions | `125b153d00ebc8424d4f860737643aa3279c11059899ced71ea746fcb2ab1a9c` |
| `intake/snapshot_test.go` | validation + mutation tests | `da85621e1759d689f89ed3a2da1b06758a050bd13d7227460d0aaab5127313aa` |
| `intake/assemble.go` | 5k cap + parked skip | `3e0e56e4a4ae6f0315984b3dd32bb4eac65bbe66c0d8f246a7c1a12f3aa500f6` |
| `intake/assemble_test.go` | +parked-exclusion test (audit gap) | `5237cf087f31a17103c88c5fea93f714ff3d860810e22300163eda94c8cb9d55` |
| `intake/slack.go` | drop event jobs/ambiguity deny/requeue/timeouts | `a96b36c0b2ad22e02c5d4d93e6d30e09a4176599ab1f0dbefcd816cea9355808` |
| `intake/slack_test.go` | bounded-client test | `eca65d6010442fbfb685c88ac8462462d2ce2881d5ab73a9080564f42b468020` |
| `intake/slackflow_test.go` | no-enqueue assert | `328f45a96eb42ec454b5e3aa8a27094749dad7c96d787b7bf688ece925102535` |
| `intake/logic_test.go` | chunk/attempts/collision tests | `56a35fbac43e81d8454b97818f61bb096131e030e82fc96ce65e6ec65ae71a8e` |
| `intake/tx.go` | created (stmt timeout) | `b2c6c82159ef2696195c07d631647310ed02abfbea189401955c1c0144c296ad` |
| `intake/runner.go` | comment fix | `cb1809398346f506c1b2b89350ad1c1a69e4351ca5914a2bf625d41bbc98b998` |
| `intake/deliver.go` | attempts err handle | `5b55f9cd046e32eb0c64a80acd6018f793686499cd2d31bea4dad611d946854a` |
| `gateway/bundle.go` | bounded fetch client | `f1ccb189e78c1c670b43d9c3d05b45abf503a9e4fbb2897fd8995b62b53405fa` |
| `gateway/bundle_test.go` | bounded-client test | `0f750679070e2d2f05d12179605978d9365f2d41bfa03b4f686647a9717ee527` |
| `server/slack_events.go` | multi-tenant deny | `b4619eada8173641339975eea00ecdce86af718097c598c330e73e44bcbc494b` |
| `server/slack_events_test.go` | ambiguity test | `317c1083ef61dbdf2c524167fe05a02e648981b4ce178002b168702621599773` |
| `scripts/w2/env.sh` | eval-free loader | `eb2f900ad7547c130991636d50eb2eefb1ba9ecdee1985dada17e1467f132211` |
| `Taskfile.w2.yml` | +sh gate | `51cc8bc52ab374a7ed0b8625b2157dfc93a3e5360a1ee825bc14691bd57f023d` |

Gates: fmt/vet/build clean; `task w2:check` green (28 logic PASS);
gateway suite green; tree-wide green except pre-existing dbenv.
Awaiting owner Neon re-run of affected tests (w2-neon4).

## S8-evidence — Slack auth green (2026-12-02)

`plans/w2/evidence/slack-20261202T050849Z.json`: auth.test ok=true,
user miniapps, team Pithom Labs (T0CMVDPLKPZ). Slack S8c leg closed;
round-trip + D1/D2/bindings remain owner-scheduled.
| `scripts/w2/boxprobe/main.go` | DELETED (unworkable owner-side) | — |

Gates: bash -n clean; build + w2:check green.

## S8-tooling-3 — gateway /2.0 paths (2026-12-02)

Owner-shared gateway base shape
(`.../v1/gateway/box/<handle>`) exposed a client bug: Box paths
need the `/2.0` segment the W0 remote uses, which GatewayBoxClient
omitted (would 404 live). Fixed + pinned with a path-prefix
assertion (the old contains-match test was blind to it).

| File | Change | SHA-256 (after) |
|---|---|---|
| `intake/box.go` | +/2.0 paths, base trim | `89ce931b867d831628a321d4e554517ff7f86eee7e5e00740748ad2ac2d951bb` |
| `intake/box_test.go` | +path-prefix assertion | `59a5250edca5fc86452c7bae3268e0502a32e912204b160d60679193b2493eea` |

Gates: w2:check green.
