# Studio lifecycle acceptance matrix — v1
date-utc: 2026-12-04
scope: E5 WU-STUDIO-CREEP + WU-STUDIO-GAPS (v0.1.0)

## Runtime-creep audit: CLEAN
Studio stages orchestrate; they never execute business logic.
- Zero production imports of minirun/durable/river in
  generate, geninput, genbuild, admit, approve, artifact,
  deploy, intake, control, server (admit/testdata fixtures
  excepted — the checker must recognize minirun usage).
- Zero DoEffect/Tick/RunBatch/NewRuntime/NewRunner calls in
  the same homes (tests + testdata excepted).

## Acceptance matrix
| stage | home | criterion | proven by |
|---|---|---|---|
| requirements | intake/ | Box+Slack poll, page caps, folder allow-lists | intake suite green |
| requirements | intake/ | bundle assembly, parked-skip, ambiguity flag | intake suite green |
| generation | generate/ | intent→artifact, agent-failure surfacing | generate suite green |
| generation | generate/ | intent-secret redaction, spec + identity validation | generate suite green |
| validation | geninput/ | input contract incl. negatives + conditional rules | geninput suite green |
| validation | genbuild/ | deterministic build, no-repair, every-field-owned | genbuild suite green |
| admission | admit/ | import/determinism/transport/crash/coverage rails | admit suite green (E5 fix) |
| admission | admit/ | class binding + closure digests + crash proof | admit suite green (E5 fix) |
| approval | approve/ | ceremony, fingerprint binding, admission digests | approve suite green |
| build | deploy/ | snapshot bundle, drift refusal, reserved names | deploy suite green (E5 fix) |
| deployment | deploy/ + control/ | broker deploy/stop, control-socket auth + scopes | deploy + control green |
| handoff | — | independence battery | E4 golden2-v1.log (carried) |

## E5 gap closures (this unit)
- admit/checkModules scoped to the build closure (was: `go list
  -m all` module graph, forcing test-only modules into
  allow_modules). Shared single -deps probe with
  checkTransitive. 4/7 baseline reds fixed by this; 3 more by
  fixture completion (go.sum, river require, tidwall allow).
- admit boundary fixture now really imports its stub modules
  (unimported requires are correctly invisible now).
- deploy H1 default manifest declares substrate+database
  (drifted behind the substrate rule).
- No test weakened: 2 expectation updates track the
  single-probe refactor (unverified-once, denied-via-closure).
