# AGENTS_CONTAINER.md — Local Test-Container Ownership, Cleanup, and Sprawl Prevention

## Purpose and authority

This file defines the mandatory lifecycle contract for Docker containers created by local development, testing, migration, validation, and review workflows in Miniapp Studio.

The objective is not merely to remove leftover containers. It is to ensure that every container created by a repository workflow has a traceable owner, a bounded normal cleanup path, and a safe recovery path after its owner dies—without ever deleting a container whose owner may still be alive.

This file supplements the repository's root `AGENTS.md`; it does not override it. The following sources govern implementation details and contract interpretation:

- `plans/evidence/vision/local-test-lifecycle-contract-v1.md`
- `plans/evidence/vision/local-testing-strategy-v1.md`
- `internal/testlifecycle/testlifecycle.go` and its tests
- The applicable Taskfiles, shell provisioners, CI workflows, and lane-specific test helpers
- The lifecycle adversarial-review reports, including v1 and v2, as historical evidence

Before relying on a path, symbol, lane name, or historical finding in this document, verify that it still exists in the current worktree. Source code and executable tests establish what is currently implemented; the lifecycle contract establishes the intended invariant. If they disagree, do not silently choose one: preserve safety, identify the discrepancy, and correct the implementation or obtain the required approval to amend the contract.

The root `AGENTS.md` should contain a concise mandatory reference to this file. This document is the detailed container-lifecycle policy; it must not become a competing implementation or a second source of truth for lifecycle code.

---

## 1. Non-negotiable invariant: only positively verified dead owners may be reaped

**Safe-mode cleanup may remove a managed container only when the recorded owner is positively verified dead. Live or unverifiable ownership must be preserved.**

The canonical owner-classification implementation is `ClassifyOwner` in `internal/testlifecycle/testlifecycle.go` (verify the current location and behavior before changing it).

### 1.1 Owner classifications

A candidate owner must resolve to exactly one of these outcomes:

- **Alive:** the recorded owner identity matches a live process. Keep the container.
- **Dead:** there is positive evidence that the recorded owner process is gone or that the recorded PID now belongs to a different process. Safe-mode cleanup may reap the container if it is also verified as managed and owned by that recorded identity.
- **Unknown:** ownership cannot be established confidently. Keep the container and report why.

The zero value of the classification must be `Unknown`, never `Dead`.

### 1.2 Positive evidence for death

Acceptable positive evidence includes:

- `kill(pid, 0)` returns `ESRCH`.
- A verified PID start-time mismatch proves PID reuse.
- A verified boot-ID mismatch proves the recorded owner belongs to a different boot domain.
- After a successful signal-zero check, a subsequent start-time read returns `ENOENT`, establishing that the process vanished during verification.

Do **not** classify an owner as dead merely because:

- `kill(pid, 0)` returns `EPERM` or another unexpected error.
- The start time or boot ID is empty, unknown, malformed, or unavailable.
- `CanVerify()` is false.
- A start-time read fails with `EACCES`, a parse error, an I/O error, or another error that does not prove process disappearance.
- A probe tool or container runtime cannot inspect the owner.

If signal-zero succeeds but a later start-time read fails, distinguish `ENOENT` from all other errors. Only `ENOENT` is positive disappearance evidence; other failures are `Unknown` and must be preserved.

`ESRCH` is positive death evidence even when the remaining identity fields cannot be verified, because the kernel has established that the PID does not exist in the probed PID namespace.

### 1.3 PID namespace and boot-domain safety

PID, start-time, and boot-ID comparisons are meaningful only when the creator and sweeper observe the same PID namespace and boot domain.

- The implementation must establish or conservatively guarantee that the owner and sweeper share the same PID namespace and boot domain.
- If the namespace/domain relationship cannot be established, classify the owner as `Unknown` and preserve the container.
- Do not run a host-namespace sweeper against containers whose owner PID was captured in a different PID namespace unless namespace identity is explicitly and safely accounted for.
- Do not infer namespace equivalence from matching PID values.
- Do not add a new owner-label field or change the identity schema without updating the canonical lifecycle contract, creation paths, and parity tests together.

Non-Linux environments may conservatively degrade to keeping containers when process identity cannot be verified. They must never guess that an owner is dead.

---

## 2. Container owner identity

Every managed container must carry the canonical owner labels at creation time. The current contract uses five labels, with byte-identical Go and shell spellings:

| Meaning | Go source | Docker label |
|---|---|---|
| Managed marker | `OwnerLabels` | `studio.devtest.managed=true` |
| Creator PID | `os.Getpid()` | `studio.devtest.pid=<creator-pid>` |
| Creator start time | `/proc/<pid>/stat`, field 22 | `studio.devtest.startns=<start-time>` |
| Boot identity | Linux boot ID or `unknown` | `studio.devtest.boot=<boot-id-or-unknown>` |
| Lane | canonical lane name | `studio.devtest.lane=<lane>` |

Verify the exact current label keys in the lifecycle implementation before editing provisioners. The table above records the current contract vocabulary; changing it requires a coordinated migration and parity tests.

### 2.1 Creator identity

- Record the PID of the **process that actually creates the container**: `os.Getpid()` in Go or `$$` in the shell provisioner.
- The creator is the process whose death can orphan the container. Do not record a parent shell, a supervisor, or an unrelated wrapper.
- A `go run` wrapper is acceptable only when the labels are generated inside the final Go process image that performs container creation.
- Read `/proc/<pid>/stat` by locating the **last** `)` in the command field before parsing the remaining fields. The command name may contain spaces or parentheses.
- Field 22 of `/proc/<pid>/stat` is the process start time. In a string split after the closing `)`, it is the twentieth remaining field.
- Read the boot ID from the canonical Linux boot-ID source. If either identity value is unavailable, record the literal sentinel `unknown`; never substitute a guessed value.

### 2.2 Label parity

Go and shell provisioners must emit byte-identical labels. Keep a test that compares the canonical labels and shell arguments. A new provisioner must not invent alternate label names, omit identity fields, or use a different interpretation of the lane.

### 2.3 Ownership is not inferred from names

A container name, image, port, creation time, or matching prefix is not proof of ownership. Safe cleanup requires the managed marker and a valid owner identity. Legacy prefix-based cleanup is never part of safe mode.

---

## 3. Container creation requirements

Every workflow that creates a local container must participate in the shared lifecycle contract. This includes Go tests, Taskfile tasks, shell scripts, migration/test helpers, CI-local lanes, manual development probes, and independent review probes.

### 3.1 Unique names

- Use a unique name containing at least the lane, creator PID, and cryptographically random suffix, for example `<lane>-<pid>-<random>`.
- Fixed names are forbidden in active workflows. A fixed-name override may exist only for isolated tests and must not be available as a normal production/test workflow default.
- Parallel test runs must not contend for a shared fixed container name.

### 3.2 No blind pre-removal

Never run `docker rm -f <name>` before creation merely because a name already exists.

On a name collision:

1. Inspect the incumbent container.
2. Verify that it carries the managed marker and a parseable owner identity.
3. Classify the owner using the safe-mode rules in §1.
4. Refuse creation if the incumbent is live, foreign, or unknown.
5. Only a positively verified dead, managed incumbent may be removed automatically.

`--force` does not waive collision verification. It must not turn a foreign or unverifiable name collision into permission to delete.

Deferred cleanup must remove only the container ID created by the current run. A matching name alone is insufficient. Use an explicit `created`/ownership gate rather than deleting by name in a defer or trap.

### 3.3 Labels are mandatory; `--rm` is not enough

- Every managed container must receive all canonical owner labels at the `docker run`/create call.
- `--rm` is useful but insufficient. It removes the container only when the Docker daemon stops it; it does not guarantee cleanup when the creating process is killed while the container continues running.
- A container that survives abrupt owner death must remain discoverable by the next safe reconciliation.
- No workflow may rely on `--rm` as its sole lifecycle guarantee.

The historical implementation used `--rm` in some lanes and deliberately omitted it in others. Verify the current lane inventory before changing that behavior; the required invariant is ownership plus reconciliation, not universal use of one Docker flag.

### 3.4 Digest-pinned service images

- Pin the local PostgreSQL test image by immutable digest, not a mutable tag alone.
- Maintain one canonical digest source in Go and verify that CI and shell provisioners carry byte-identical digest literals through a consistency test.
- Do not introduce another PostgreSQL major or a second untracked probe server. PostgreSQL 18 is the approved local test lane unless an owner-approved contract change says otherwise.
- A digest change requires an explicit reviewable change to the canonical pin and all parity tests.

### 3.5 Docker unavailable

Fail closed when Docker is unavailable or cannot be verified:

- Docker-dependent/live test legs must skip or fail with an explicit, attributable reason according to the pinned gate contract.
- A live database test must never silently fall back to an unrelated developer database or hosted endpoint.
- The hermetic gate must deliberately make database-backed tests unable to reach a real database, so a skipped Docker lane cannot accidentally become a false green.
- Report `SKIP`, `NOT RUN`, or `BLOCKED` accurately; do not describe a skipped container-backed test as passed.

### 3.6 Ad-hoc and adversarial-review probes

Independent reviewers and temporary probes are subject to the same ownership rules as ordinary tests.

- Prefer the canonical lifecycle helper or lane over hand-written `docker run` commands.
- If a temporary disposable container is necessary, use the canonical owner labels, unique name, digest-pinned image, and a recorded container ID.
- Arrange bounded cleanup on normal and failed exit, and verify the result afterward.
- If the probe process is killed or cleanup cannot be verified, leave the labeled resource for safe reconciliation; do not delete it by name or use force as a shortcut.
- Put temporary probe files outside the repository when appropriate, but remember that `/tmp` placement does not itself manage Docker resources.
- Review reports must distinguish containers created and removed during the review from containers merely discovered or retained.

---

## 4. Cleanup and reconciliation

Every container-creating workflow must provide both an in-process cleanup path and a common reconciliation path.

### 4.1 Normal exit and test failure

- Register cleanup immediately after successful creation (`defer`, `t.Cleanup`, or a shell `trap`).
- Cleanup must run on both green and red exits.
- Use a bounded cleanup context independent of the test context, because the test context may already be cancelled.
- The current lifecycle contract uses a bounded hierarchy (historically 90 seconds for the parent cleanup, 60 seconds for a sweep, and 30 seconds per removal). Verify current constants before changing them. Any timeout change must update the contract, implementation, and tests together.
- Continue reconciling after an individual removal failure; one failed candidate must not hide the rest of the inventory.
- Join cleanup errors with the original test result. Cleanup failure must never turn a failing or incomplete test into a misleading green.
- Do not call `os.Exit` from a lifecycle-owning path before deferred cleanup runs. The single process exit should occur in the outer `main` after cleanup returns. Use typed exit results/codes to preserve the original failure.

### 4.2 Signal handling

- On the first termination signal, cancel the active test child, terminate it according to the established bounded policy, run cleanup, and report the outcome.
- A second signal may invoke the documented emergency escape path, but only after the cleanup backstop has been given its bounded opportunity to run. Do not promise immediate cleanup if the implementation deliberately waits for the backstop.
- Verify the end-to-end command behavior, not only the signal-watcher unit seam.
- Any emergency exit code must preserve the original signal semantics and must not silently return success.

### 4.3 SIGKILL and abrupt owner death

In-process cleanup is impossible after `SIGKILL`, power loss, or abrupt process death. The guarantee is **cleanup at the next reconciliation**, not immediate cleanup.

- The container remains labeled and attributable to its creator.
- Every canonical preflight gate performs a safe-mode reconciliation before creating new containers.
- The next manual safe prune may also reconcile it.
- There is no independent supervisor unless one is explicitly implemented and verified; never claim a container is removed immediately after owner death.
- A future process must classify the old owner as dead using §1 before removing anything.

### 4.4 Removal accounting

Every sweep must account for every candidate in exactly one category:

- `removed` — verified dead, managed, and successfully removed;
- `kept` — live, unknown, foreign, protected, or otherwise intentionally retained;
- `failed` — eligible for removal but removal/inspection failed.

The sweep must always print or persist the complete accounting, including reasons for kept/failed candidates. Abort-fast cleanup that hides remaining residue is forbidden.

### 4.5 Preflight and concurrent creation

- Every canonical gate runs safe-mode reconciliation before creating its own containers.
- A container created after the preflight inventory is collected is not a reason to kill or interfere with a live concurrent run. It is reconciled by a later sweep if its owner dies.
- Treat the list/create interval as a known TOCTOU window. Safety is achieved by collision verification and owner classification, not by assuming no concurrent creator exists.

---

## 5. Keep, prune, and legacy resources

### 5.1 Explicit keep

- `--keep` is an explicit debug-retention request, not a default.
- In safe mode, the keep exemption is evaluated before owner-death removal so a kept, running container survives automatic safe reconciliation.
- Document the `--rm` interaction: a stopped kept container may still be removed by Docker because of daemon-level `--rm`; keep persistence is guaranteed only while the container remains running unless the implementation uses a different verified mechanism.
- A kept container must remain visible in accounting and must have an explicit cleanup owner/action.

### 5.2 Safe prune

- The default prune command (historically `task dev:test:prune`) runs in safe mode and removes only positively verified dead, managed containers.
- Safe prune preserves live, unknown, foreign, and kept containers.
- Prune output must include removed/kept/failed accounting and reasons.
- Verify the current Taskfile command and flags before documenting or invoking them.

### 5.3 Force prune

- Force mode is exceptional and must require an explicit human/operator decision. It is not a default gate behavior and must never be added implicitly to CI or ordinary test commands.
- The historical force path additionally removed live managed containers and legacy `studio-devtest-pg18-*` prefix resources. Such behavior is destructive and must remain clearly isolated from safe mode.
- Even in force mode, never remove the currently executing tool's own container (`ownName`) or a foreign/unverifiable collision unless an explicit, separately authorized recovery procedure proves ownership.
- Force must be honored only by the explicit prune branch, never by creation collision handling.
- Do not revive legacy prefix cleanup for active test workflows. Legacy unlabelled resources are invisible to safe mode by design and require an explicit manual/operator cleanup decision.

### 5.4 No automatic legacy guessing

An unlabelled container is not automatically Studio-owned, even if its name resembles an old prefix. Never infer ownership from a legacy name and delete it during safe reconciliation.

---

## 6. Registering or changing a container-creating lane

Before introducing a new lane—or modifying an existing lane's container behavior—the implementation must satisfy every item below:

1. **Inventory:** identify why the lane needs a container and confirm that an existing canonical lane cannot be reused.
2. **Ownership:** emit all canonical owner labels at creation time; add a Go/shell argument parity test where applicable.
3. **Identity:** use a unique lane/PID/random name; never use a fixed name in normal workflows.
4. **Collision:** use verified pre-remove semantics; never blindly delete by name.
5. **Cleanup:** register in-process cleanup immediately and confirm common-sweep discoverability.
6. **Abrupt death:** demonstrate that a still-running container is discovered and safely reaped after the owner is positively verified dead.
7. **Image:** use the canonical digest-pinned image or an explicitly approved immutable digest; extend image-consistency tests where required.
8. **Coverage:** add the lane to the sweep-coverage test (the current `TestSweepReapsEveryLane` pattern or its successor).
9. **Failure paths:** cover ordinary red exit, cleanup failure, signal termination, and unknown/live-owner preservation as appropriate.
10. **Documentation:** document prerequisites, owner identity, cleanup behavior, Docker-unavailable behavior, keep/prune semantics, and evidence.
11. **Taskfile integration:** expose the lane through the existing Taskfile-first interface; do not create an independent command-orchestration system without approval.
12. **Evidence:** record actual commands, exit codes, container IDs where useful, and the final inventory/accounting.

Retired lanes stay retired. Do not reintroduce a removed probe lane, old PostgreSQL major, or legacy creation path merely to preserve historical documentation.

---

## 7. Forbidden patterns

| Forbidden pattern | Required reason / safe alternative |
|---|---|
| `os.Exit` before lifecycle cleanup | It skips defers and can strand containers. Return typed results to the outer `main`. |
| Blind `docker rm -f` by name | It can kill another run's live resource. Verify the managed owner first. |
| Fixed container names in active workflows | They create cross-run collisions and wrong-kill risk. Use unique names. |
| Unlabeled managed containers | They cannot be safely discovered and reconciled. Apply canonical labels at creation. |
| Treating `--rm` as complete lifecycle management | It does not clean a still-running orphan after owner death. Use the common sweep. |
| Reaping `Unknown` owners | It converts missing evidence into destructive action. Preserve and report. |
| Cross-PID-namespace owner comparison without proof | It can classify a live owner as dead. Require a verified shared namespace/domain or keep. |
| Mutable service-image tags | They make test environments drift. Use immutable digests and pin tests. |
| Silent Docker fallback to another database | It can turn an unavailable local test into an unintended external test. Fail closed and label the skip. |
| Force prune in normal gates | It may kill live concurrent work. Keep force behind an explicit prune-only operator action. |
| Probe containers outside the lifecycle contract | They create invisible residue. Use canonical labels and cleanup. |
| Cleanup that stops after the first error | It hides remaining residue. Continue and account for all candidates. |
| Treating transcripts alone as proof | Preserve machine-readable or otherwise inspectable artifacts and classify evidence honestly. |
| Weakening a test count, skip allowlist, or lifecycle assertion to get green | Update pins mechanically and explain deliberate changes; never loosen gates to conceal missing coverage. |

---

## 8. Required verification

Verification must be run, not asserted. Use the current repository's pinned Taskfile commands and lifecycle tests; verify command names before executing them.

### 8.1 Focused lifecycle tests

Run the current equivalents of:

- `cmd/studio` lifecycle tests, including normal red exit, keep, collision, concurrent creation, signal, and prune behavior (historically `devtestreap_test.go` and related tests).
- `internal/testlifecycle` owner-classification matrix tests.
- Go/shell owner-label parity tests.
- Canonical image digest consistency tests.
- Lane sweep-coverage tests.

### 8.2 Required gates

Run, where applicable:

- `task dev:test` — local Docker/PG18 lane and lifecycle cleanup.
- `scripts/ci/hermetic-gate.sh` — exact skip allowlist and no accidental external database access.
- Relevant per-module `countcheck` tasks — exact pass, skip, and package-skip expectations.
- Any lane-specific Taskfile gate added for a new container creator.

Do not weaken the skip allowlist or count expectations to make a test pass. When test inventory changes intentionally, update the pin and its evidence in the same reviewable change.

### 8.3 Container inventory assertions

For each relevant gate:

- Record the containers created by the gate or lane.
- Verify normal success removes resources not explicitly kept.
- Verify red/failure exits still run cleanup.
- Verify an abruptly orphaned, labeled container is removed only after a later safe sweep proves its owner dead.
- Verify live and unknown owners remain.
- Verify foreign/unlabelled containers remain untouched.
- Verify each candidate is accounted for as removed, kept, or failed.
- Verify the final inventory does not contain newly orphaned managed containers from the run.

A clean final inventory does not prove safe ownership logic by itself; negative tests must show that live, unknown, and foreign candidates are preserved.

### 8.4 Evidence labels

Every result must be classified as one of:

- **PASS:** freshly executed and passed.
- **FAIL:** freshly executed and failed.
- **SKIP:** the test runner intentionally skipped it, with cause.
- **NOT RUN:** not executed.
- **CARRIED:** supported only by prior evidence and not rerun now.
- **BLOCKED:** could not run because a named prerequisite or environment was unavailable.

A partial run is not a green gate. A transcript is not sufficient if the claimed machine-readable or test artifact is missing. Preserve command, exit status, relevant counts, and artifact path.

---

## 9. Known limitations and carry-forward review items

The earlier lifecycle adversarial review recorded several residuals. They are historical findings, not proof of the current worktree's status. Before claiming this section is current, inspect the implementation, tests, and tracker and update each item to `OPEN`, `FIXED`, `ACCEPTED`, or `NOT APPLICABLE` with evidence.

| Historical item | Required current disposition |
|---|---|
| Start-time read error after successful signal-zero check was over-classified as dead | Correct the classifier so only positive disappearance evidence such as `ENOENT` is `Dead`; unexpected errors are `Unknown`. If already fixed, cite the regression test. |
| Sweeper/owner PID namespace and boot-domain equivalence was an assumption | Verify and enforce a shared identity domain; otherwise classify as `Unknown`. Do not run cross-namespace reaping. |
| Second-signal emergency escape/backstop had only seam-level proof | Verify the full command path and bounded cleanup backstop; report any remaining limitation honestly. |
| SIGKILL orphan-to-next-sweep demonstrations were incomplete | Provide end-to-end evidence for each active lane or clearly list the unverified lanes. |
| First watched live runs for some lanes were outstanding | Verify the lane inventory and execute the required lifecycle demonstration where feasible. |
| Some transcript-only claims lacked machine artifacts | Add inspectable artifacts or downgrade the evidence claim. |
| `kernel:test:db` shard-pattern curation affected a Neon lane's fail-closed behavior | Track under the appropriate database/test-gate workstream; do not misclassify it as proven container cleanup. |
| Non-Linux process verification degrades to keep-everything | Accept only as a documented conservative limitation; never add speculative reaping. |
| Peer-blocked shared-worktree hermetic gate | Treat as a separate coordination dependency, not as evidence that ownership classification is safe or unsafe. |

Do not carry historical findings forward indefinitely without checking whether they remain applicable. Conversely, do not silently mark them closed because a newer document omitted them.

---

## 10. Repository-wide container-sprawl audit

The agent must maintain an inventory of all active container-creation paths. Search the current repository rather than relying on a stale list.

At minimum, inspect:

- Go code invoking Docker or container runtimes.
- Taskfiles and included Taskfiles.
- Shell scripts and CI workflow files.
- PostgreSQL migration, integration, and test helpers.
- Test harnesses such as `testdb` and `internal/testlifecycle`.
- Developer validation and sandbox-runner commands.
- Adversarial-review and temporary probe instructions.
- Any command that starts a service indirectly through Compose or another wrapper.

For each active path, record:

| Field | Required information |
|---|---|
| Lane | Stable lane identifier |
| Creator | Exact process that creates the container |
| Creation path | File/function/task/script and command |
| Image | Immutable digest and purpose |
| Labels | Confirmation of all canonical owner labels |
| Cleanup | In-process cleanup mechanism |
| Reconciliation | Common safe-sweep discoverability |
| Failure behavior | Red exit, signal, and abrupt-death behavior |
| Verification | Tests and evidence path |

Any active creation path without an owner and reconciliation mechanism is a defect. Do not solve it by adding a second lifecycle manager. Extend the canonical mechanism or obtain approval for a genuine architectural change.

---

## 11. Change control

Changes to this contract, owner-label schema, owner-classification semantics, cleanup guarantees, force-prune behavior, canonical service-image digest, or lane-registration requirements are security- and safety-relevant.

A change must include:

1. A stated reason and affected lanes.
2. The current implementation and contract impact.
3. Positive and negative tests.
4. Failure and concurrency coverage where relevant.
5. Updated Go/shell/CI parity assertions.
6. Updated evidence and lane inventory.
7. A focused independent adversarial review when the change affects owner classification, destructive cleanup, namespace identity, or the common reconciliation mechanism.

Ordinary lane integration that follows the existing contract does not require a broad architecture review. A new or changed reaping authority does.

Do not edit frozen or owner-controlled documents without the authorization required by `AGENTS.md`. This file must remain consistent with the root instructions and the canonical lifecycle contract.

---

## 12. Operating rule

The default behavior is:

**Create with a verifiable owner → clean up on ordinary exit → reconcile safely after abrupt death → preserve anything live or unknown → account for every candidate.**

Never trade ownership safety for a superficially clean Docker list. Never trade test honesty for a green gate. Container sprawl is a defect to prevent and reconcile, but wrongfully killing another run's live resource is a more serious defect.
