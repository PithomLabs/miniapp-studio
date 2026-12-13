package main

// Local Docker test gate (P7-2): `studio dev test` runs the complete
// ordinary gate against a disposable Docker PostgreSQL 18 cluster
// with zero Neon access. Neon credentials in the parent environment
// are STRIPPED before the test subprocess starts, so the local gate
// cannot touch Neon even by accident. Proof of the run (source
// fingerprint, endpoint identity, counts, exit status) lands in a
// machine-readable record that `dev test-neon` verifies before any
// hosted execution.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/grants"
	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/receipts"
)

const (
	// Canonical test database image: single-sourced from
	// the lifecycle contract (pure digest form; the digest
	// is the identity — resolved 2026-12-08 from
	// postgres:18-alpine; refresh deliberately there + the
	// identical CI service line on security rebuilds).
	localPGImage = testlifecycle.PostgresImage
	// cleanupTimeout bounds the deferred reap on its own
	// context, independent of the test context (contract §3).
	cleanupTimeout   = 90 * time.Second
	localConnectDB   = "postgres"
	localReadyTries  = 60
	localReadyPause  = time.Second
	localStopTimeout = 15 * time.Second
)

// localContainerName is unique per RUN (pid + random suffix):
// two concurrent gates must never share (or rm -f each
// other's) database, and a recycled pid must not collide
// with a live same-pid container (D5).
// STUDIO_DEVTEST_FIXED_NAME is a TEST-ONLY override (live
// collision drills); production runs must never set it.
func localContainerName() (string, error) {
	if fixed := strings.TrimSpace(os.Getenv("STUDIO_DEVTEST_FIXED_NAME")); fixed != "" {
		fmt.Printf("dev test: WARNING: fixed container name %q (test-only override)\n", fixed)
		return fixed, nil
	}
	suffix, err := randomHex(3) // 6 hex chars: 16M names per pid
	if err != nil {
		return "", fmt.Errorf("dev test: container name entropy: %w", err)
	}
	return fmt.Sprintf("studio-devtest-pg18-%d-%s", os.Getpid(), suffix), nil
}

// LocalProof is the machine-readable Docker-first evidence record
// (prompt7 §7). It carries metadata and fingerprints only — never
// DSNs, passwords, or tokens. The Neon gate refuses stale proofs.
type LocalProof struct {
	AtUTC       string            `json:"at_utc"`
	Head        string            `json:"git_head"`
	Dirty       bool              `json:"worktree_dirty"`
	Fingerprint string            `json:"source_fingerprint_sha256"`
	Image       string            `json:"pg_image"`
	ImageID     string            `json:"pg_image_id"`
	Server      dbenv.ServerInfo  `json:"server"`
	Template    string            `json:"template_db"`
	TemplateFP  string            `json:"template_fp"`
	Extensions  []string          `json:"template_extensions"`
	Endpoint    LocalEndpointSeen `json:"endpoint_seen"`
	Tasks       []string          `json:"tasks_executed"`
	Packages    []LocalPkgResult  `json:"packages"`
	Tests       LocalTestCounts   `json:"tests"`
	Skips       []LocalSkip       `json:"skips"`
	Slowest     []LocalSlowTest   `json:"slowest_tests"`
	FirstError  string            `json:"first_error"`
	ExitCode    int               `json:"exit_code"`
	StartedUTC  string            `json:"started_utc"`
	EndedUTC    string            `json:"ended_utc"`
	DurationS   float64           `json:"duration_s"`
}

// LocalEndpointSeen records the endpoint verified live from inside
// the run (never trusted from filenames or variable names).
type LocalEndpointSeen struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Database string `json:"database"`
}

// LocalPkgResult summarizes one go test package.
type LocalPkgResult struct {
	Name      string  `json:"package"`
	Pass      bool    `json:"pass"`
	DurationS float64 `json:"duration_s"`
	Cached    bool    `json:"cached"`
}

// LocalTestCounts aggregates test-level outcomes.
type LocalTestCounts struct {
	Pass int `json:"pass"`
	Fail int `json:"fail"`
	Skip int `json:"skip"`
}

// LocalSkip records one skipped test with its reason.
type LocalSkip struct {
	Package string `json:"package"`
	Test    string `json:"test"`
	Reason  string `json:"reason"`
}

// LocalSlowTest names one slow test for triage.
type LocalSlowTest struct {
	Package   string  `json:"package"`
	Test      string  `json:"test"`
	DurationS float64 `json:"duration_s"`
}

// skipSuspicious matches skip reasons that prove a test did NOT run
// its database proof (missing DSN/policy/branch). Any match under
// the local gate is a gate failure, never a pass. Reasons starting
// with "T2:" are declared-hosted exemptions (tests that genuinely
// need Neon, scheduled in the narrow suite) and never match.
var skipSuspicious = regexp.MustCompile(`(?i)dsn|database_url|policy|neon|unset|pending|no .*binding|not bound|no project|no branch`)

// bindingFileName is the runner-written local binding (0600, deleted
// with the run dir). testdb honors STUDIO_TEST_LOCAL_BINDING first.
const bindingFileName = "local-bind.json"

// runDevTestLocal implements `studio dev test` (local-only gate).
// Named return: the deferred cleanup joins its failure into the
// result (a failed cleanup is never a silent green).
func runDevTestLocal(args []string) (rerr error) {
	fs := flag.NewFlagSet("dev test", flag.ContinueOnError)
	dbOnly := fs.Bool("db-only", false, "run only database-touching packages")
	runPattern := fs.String("run", "", "pass -run to go test")
	count := fs.String("count", "1", "pass -count to go test")
	verbose := fs.Bool("v", false, "pass -v to go test (streaming per-test progress)")
	timeout := fs.String("timeout", "", "pass -timeout to go test (e.g. 10m)")
	pkgsFlag := fs.String("pkgs", "", "comma-separated package patterns (focused runs); default: full gate set")
	laneFlag := fs.String("lane", "normal", "test lane: normal (default), extended, or all")
	raceFlag := fs.Bool("race", false, "run go test with -race (slower; required pre-release check)")
	keep := fs.Bool("keep", false, "leave the container and run dir for debugging (default: reap)")
	prune := fs.Bool("prune", false, "remove dead-owner gate containers and exit (no tests run)")
	force := fs.Bool("force", false, "with --prune: also remove live and legacy containers (explicit authorization)")
	evidenceDir := fs.String("evidence-dir", "", "directory for the proof record (default: plans/evidence/test-overhaul)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *prune {
		return runPrune(context.Background(), *force)
	}
	started := time.Now().UTC()
	root, err := repoRoot()
	if err != nil {
		return err
	}
	// Docker preflight first: actionable failure, never a fallback.
	if err := dockerPreflight(); err != nil {
		return err
	}
	// Orphan sweep before starting ours: SIGKILL-class death
	// bypasses in-process reaping, so every run reaps dead
	// owners first (safe mode only — live containers kept).
	containerName, err := localContainerName()
	if err != nil {
		return err
	}
	sweepCtx, cancelSweep := context.WithTimeout(context.Background(), sweepTimeout)
	_, serr := sweepManagedOrphans(sweepCtx, realDockerRunner,
		&testlifecycle.SystemProber{}, containerName, false,
		func(f string, a ...any) { fmt.Printf("dev test: "+f+"\n", a...) })
	cancelSweep()
	if serr != nil {
		return serr
	}
	imageID, err := dockerImageID(localPGImage)
	if err != nil {
		return err
	}
	// Source fingerprint BEFORE running anything: the proof binds
	// the exact tree under test, tracked and untracked alike.
	head, dirty, fingerprint, err := sourceFingerprint(root)
	if err != nil {
		return err
	}
	// Lifecycle: temp dir + container, reaped on every exit path
	// including Ctrl-C (signal handler below).
	runDir, err := os.MkdirTemp("", "studio-devtest-")
	if err != nil {
		return fmt.Errorf("dev test: run dir: %w", err)
	}
	container := containerName
	// Exactly-once reaping on BOTH paths (deferred normal
	// cleanup + signal backstop via the shutdown watcher):
	// sync.Once, not a bare flag — the two paths race by
	// construction (P7-2 interrupt finding). Cleanup runs on
	// its own bounded context, independent of the (possibly
	// already cancelled) test context; failures are reported
	// and joined into the result (never a silent green).
	var reapOnce sync.Once
	var cleanupErrs []error
	// created gates container removal: the reap must remove
	// ONLY a container this run actually created. In
	// particular, a fail-closed creation refusal (live or
	// unverifiable same-named incumbent) must NOT lead the
	// deferred cleanup to remove the incumbent it refused to
	// touch. The rundir is always ours (MkdirTemp succeeded).
	var created bool
	reap := func() {
		reapOnce.Do(func() {
			if *keep {
				fmt.Printf("dev test: cleanup: kept %s + rundir for debugging (--keep)\n", container)
				return
			}
			cctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
			defer cancel()
			if created {
				if err := sweepRm(cctx, realDockerRunner, container); err != nil {
					cleanupErrs = append(cleanupErrs, err)
				}
			}
			if err := os.RemoveAll(runDir); err != nil {
				cleanupErrs = append(cleanupErrs, fmt.Errorf("rundir %s: %w", runDir, err))
			}
			if len(cleanupErrs) > 0 {
				fmt.Printf("dev test: cleanup FAILED: %v\n", errors.Join(cleanupErrs...))
			} else {
				fmt.Printf("dev test: cleanup: container + rundir removed\n")
			}
		})
	}
	ctx, shutdown := armShutdown(reap)
	// Defer order (LIFO execution): the reap+join below runs
	// BEFORE the watcher shutdown, so a second signal still
	// escapes a stuck reap. errors.Join preserves silentExit
	// for main's errors.As (exit code intact, failure printed
	// above, never swallowed).
	defer shutdown()
	defer func() {
		reap()
		if len(cleanupErrs) > 0 {
			cerr := fmt.Errorf("dev test: cleanup failed: %w", errors.Join(cleanupErrs...))
			if rerr == nil {
				rerr = cerr
			} else {
				rerr = errors.Join(rerr, cerr)
			}
		}
	}()
	password, err := randomHex(16)
	if err != nil {
		return err
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	if err := dockerRunPG(ctx, container, port, password, *keep); err != nil {
		return err
	}
	created = true
	if err := dockerWaitReady(ctx, container); err != nil {
		return err
	}
	bootstrap := fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%d/%s?sslmode=disable",
		password, port, localConnectDB)
	// Endpoint guard, live: version + identity from inside the run.
	seen, server, err := verifyLocalEndpoint(ctx, bootstrap, port)
	if err != nil {
		return err
	}
	bindPath := filepath.Join(runDir, bindingFileName)
	if err := writeLocalBinding(bindPath); err != nil {
		return err
	}
	tpl, err := buildTemplate(ctx, root, bootstrap)
	if err != nil {
		return err
	}
	pkgs := selectPackages(*dbOnly, *pkgsFlag)
	if err := validateLaneRegistry(time.Now()); err != nil {
		return err
	}
	var extra []string
	if skip, err := lanesSkipPattern(*laneFlag, time.Now()); err != nil {
		return err
	} else if skip != "" {
		extra = []string{"-skip", skip}
	}
	argv := devTestArgv(*runPattern, *count, *verbose, effectiveTimeout(*dbOnly, *timeout), pkgs, extra)
	argv = append([]string{"test", "-json"}, argv[1:]...)
	if *raceFlag {
		argv = append([]string{"test", "-race"}, argv[1:]...)
	}
	tasks := []string{"go " + strings.Join(argv, " ")}
	transcriptPath, summary, runErr := runGoTestJSON(ctx, root, runDir, bootstrap, bindPath, tpl.Name, tpl.FP, argv)
	// Post-run drift check (adversarial P7-6 finding): `go test`
	// compiles each package when it starts, so a tree mutated
	// MID-RUN would prove a mixture while the proof names the
	// start state. Recompute and fail loudly on any drift.
	if _, _, endFP, ferr := sourceFingerprint(root); ferr != nil {
		return ferr
	} else if endFP != fingerprint {
		runErr = fmt.Errorf("dev test: source tree changed during the run (fingerprint drift); re-run on a quiet tree")
	}
	proof := LocalProof{
		AtUTC: time.Now().UTC().Format(time.RFC3339), Head: head,
		Dirty: dirty, Fingerprint: fingerprint, Image: localPGImage,
		ImageID: imageID, Server: server, Endpoint: seen,
		Template: tpl.Name, TemplateFP: tpl.FP,
		Extensions: tpl.Extensions, Tasks: tasks,
		Packages: summary.pkgs, Tests: summary.counts, Skips: summary.skips,
		Slowest: summary.slowest, FirstError: summary.firstError,
		StartedUTC: started.Format(time.RFC3339),
		EndedUTC:   time.Now().UTC().Format(time.RFC3339),
		DurationS:  time.Since(started).Seconds(),
	}
	proof.ExitCode = 0
	if runErr != nil {
		proof.ExitCode = 1
		if proof.FirstError == "" {
			proof.FirstError = runErr.Error()
		}
	}
	if bad := unexpectedSkips(summary.skips); len(bad) > 0 {
		proof.ExitCode = 1
		proof.FirstError = fmt.Sprintf("unexpected skips (database proof not established): %s",
			strings.Join(bad, "; "))
	}
	evDir := *evidenceDir
	if evDir == "" {
		evDir = filepath.Join(root, "plans", "evidence", "test-overhaul")
	}
	proofPath, err := writeProof(evDir, &proof, transcriptPath, password)
	if err != nil {
		return err
	}
	fmt.Printf("local gate: pass=%d fail=%d skip=%d pkgs=%d duration=%.0fs\n",
		summary.counts.Pass, summary.counts.Fail, summary.counts.Skip,
		len(summary.pkgs), proof.DurationS)
	kept := filepath.Join(filepath.Dir(proofPath), "go-test.jsonl")
	fmt.Printf("transcript: %s\nproof: %s (exit %d)\n", kept, proofPath, proof.ExitCode)
	if proof.ExitCode != 0 {
		// Return the code through normal control flow (main
		// performs the single process exit): every exit path
		// runs the deferred reap. os.Exit here would skip
		// cleanup and leak the container (F1).
		return &silentExit{Code: proof.ExitCode}
	}
	return nil
}

func selectPackages(dbOnly bool, pkgsFlag string) []string {
	if strings.TrimSpace(pkgsFlag) != "" {
		var out []string
		for _, p := range strings.Split(pkgsFlag, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	if dbOnly {
		return append([]string(nil), dbTestPackages...)
	}
	return []string{"./..."}
}

func dockerPreflight() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("dev test: docker not found in PATH (local gate requires Docker; refusing to fall back to Neon)")
	}
	out, err := exec.Command("docker", "info", "--format", "{{.ServerVersion}}").CombinedOutput()
	if err != nil {
		return fmt.Errorf("dev test: docker daemon unreachable: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func dockerImageID(image string) (string, error) {
	// inspect (not `images` filtering): the list filter cannot
	// match digest references, while inspect resolves tags,
	// digests, and combos identically — presence + ID in one.
	out, err := exec.Command("docker", "image", "inspect", "--format", "{{.Id}}", image).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("dev test: image %s not present locally (pull it, then re-run; refusing to substitute another database)", image)
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return "", fmt.Errorf("dev test: image %s not present locally (pull it, then re-run; refusing to substitute another database)", image)
	}
	return id, nil
}

// verifyPreRemove enforces fail-closed creation (D5): a
// same-named pre-existing container is removed ONLY after
// its owner verdict is dead. Live, unknown, foreign, or
// unverifiable incumbents refuse creation loudly — a process
// must never remove a same-named container by name alone.
func verifyPreRemove(ctx context.Context, run dockerRunner, probe testlifecycle.Prober, container string) error {
	format := fmt.Sprintf("{{.Name}}|{{index .Config.Labels %q}}|{{index .Config.Labels %q}}|{{index .Config.Labels %q}}|{{index .Config.Labels %q}}",
		testlifecycle.LabelManaged, testlifecycle.LabelPID,
		testlifecycle.LabelStart, testlifecycle.LabelBoot)
	out, err := run(ctx, "inspect", "--format", format, container)
	if err != nil {
		if strings.Contains(strings.ToLower(string(out)), "no such object") {
			return nil // absent: free to create
		}
		return fmt.Errorf("dev test: inspect incumbent %s: %w (%s)",
			container, err, strings.TrimSpace(string(out)))
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "|")
	for len(parts) < 5 {
		parts = append(parts, "")
	}
	if parts[1] != "true" {
		return fmt.Errorf("dev test: refusing creation: same-named foreign container %s exists (not Studio-managed)", container)
	}
	switch testlifecycle.ClassifyOwner(probe, parts[2], parts[3], parts[4]) {
	case testlifecycle.OwnerDead:
		if err := sweepRm(ctx, run, container); err != nil {
			return fmt.Errorf("dev test: pre-remove %s: %w", container, err)
		}
		return nil
	case testlifecycle.OwnerLive:
		return fmt.Errorf("dev test: refusing creation: same-named container %s has a LIVE owner", container)
	default:
		return fmt.Errorf("dev test: refusing creation: same-named container %s has an UNVERIFIABLE owner", container)
	}
}

func dockerRunPG(ctx context.Context, container string, port int, password string, keep bool) error {
	var probe testlifecycle.SystemProber
	if err := verifyPreRemove(ctx, realDockerRunner, &probe, container); err != nil {
		return err
	}
	// Owner identity labels come from the one contract
	// helper (fixed schema, explicit degrade, D3 keep).
	args := []string{"run", "-d", "--rm", "--name", container}
	for _, l := range testlifecycle.OwnerLabels(&probe, os.Getpid(), "devtest", keep) {
		args = append(args, "--label", l.Key+"="+l.Value)
	}
	cmd := exec.CommandContext(ctx, "docker", append(args,
		"-e", "POSTGRES_PASSWORD="+password,
		"-e", "POSTGRES_DB="+localConnectDB,
		"-p", fmt.Sprintf("127.0.0.1:%d:5432", port),
		localPGImage)...)
	// Password travels argv-local to a single exec (same trust as
	// any local provisioner); it is never printed or persisted.
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("dev test: start %s: %s: %w", localPGImage, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// pgReadyExec runs the readiness probe (seam for tests, mirroring
// the dockerRunner pattern in devtestreap.go).
var pgReadyExec dockerRunner = realDockerRunner

func dockerWaitReady(ctx context.Context, container string) error {
	deadline := time.Now().Add(time.Duration(localReadyTries) * localReadyPause)
	var last string
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		// BUG5 F1: probe the TCP endpoint the guard actually dials
		// (-h 127.0.0.1 -p 5432 INSIDE the container). A socket-only
		// pg_isready answers during the entrypoint's temporary
		// init server (~115ms before the real TCP listener), and
		// the host-port guard then gets connection-reset by the
		// docker proxy. Bounded loop unchanged; no new sleeps.
		out, err := pgReadyExec(ctx, "exec", container,
			"pg_isready", "-U", "postgres", "-d", localConnectDB, "-h", "127.0.0.1", "-p", "5432")
		if err == nil {
			return nil
		}
		last = strings.TrimSpace(string(out))
		time.Sleep(localReadyPause)
	}
	return fmt.Errorf("dev test: %s never became ready: %s", container, last)
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("dev test: free port: %w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("dev test: random password: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// verifyLocalEndpoint is the endpoint-identity guard: it connects
// and reads host/port/database/version from INSIDE the run, refusing
// anything that is not loopback PG18. Filenames and variable names
// are never trusted (the k16 lesson).
func verifyLocalEndpoint(ctx context.Context, dsn string, port int) (LocalEndpointSeen, dbenv.ServerInfo, error) {
	var seen LocalEndpointSeen
	var info dbenv.ServerInfo
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		return seen, info, err
	}
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return seen, info, fmt.Errorf("dev test: endpoint guard: %w", err)
	}
	defer pool.Close()
	if err := dbenv.CheckPGMajor(ctx, pool); err != nil {
		return seen, info, fmt.Errorf("dev test: endpoint guard: %w", err)
	}
	info, err = dbenv.CollectServerInfo(ctx, pool)
	if err != nil {
		return seen, info, fmt.Errorf("dev test: endpoint guard: %w", err)
	}
	var db, sport string
	if err := pool.QueryRow(ctx, `SELECT current_database(), inet_server_port()`).Scan(&db, &sport); err != nil {
		return seen, info, fmt.Errorf("dev test: endpoint guard: %w", err)
	}
	seen = LocalEndpointSeen{Host: "127.0.0.1",
		Port: fmt.Sprint(port), Database: db}
	return seen, info, nil
}

type templateInfo struct {
	Name       string
	FP         string
	Extensions []string
}

// buildTemplate provisions the migrated template database through
// the REAL migration path (framework baseline + grants/broker/receipts
// chains + cluster roles on a fresh database), then verifies it: PG
// major, every chain version at its file-derived maximum, required
// roles present, extensions recorded. It is a provisioning
// optimization, not a migration substitute — dedicated migration
// tests still run from empty databases (scratchDB path untouched).
func buildTemplate(ctx context.Context, root, bootstrap string) (*templateInfo, error) {
	t0 := time.Now()
	fpGrants, err := dbenv.MigrationFingerprint(filepath.Join(root, "grants", "migrations"))
	if err != nil {
		return nil, err
	}
	fpBroker, err := dbenv.MigrationFingerprint(filepath.Join(root, "broker", "migrations"))
	if err != nil {
		return nil, err
	}
	fpReceipts, err := dbenv.MigrationFingerprint(filepath.Join(root, "receipts", "migrations"))
	if err != nil {
		return nil, err
	}
	// Colon-joined: the FP crosses the process boundary as
	// STUDIO_TEST_TEMPLATE_FP, and env values cannot contain NUL.
	// Unambiguous — all thirds are fixed 64-hex.
	fp := fpGrants + ":" + fpBroker + ":" + fpReceipts
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		return nil, err
	}
	maint, err := dbenv.Pool(ctx, bootstrap, pol)
	if err != nil {
		return nil, fmt.Errorf("dev test: template maint pool: %w", err)
	}
	defer maint.Close()
	name, err := dbenv.NewRunDBName()
	if err != nil {
		return nil, err
	}
	if _, err := maint.Exec(ctx, `CREATE DATABASE `+dbenv.QuoteIdent(name)); err != nil {
		return nil, fmt.Errorf("dev test: create template db: %w", err)
	}
	parsed, err := url.Parse(bootstrap)
	if err != nil {
		return nil, err
	}
	parsed.Path = "/" + name
	tplDSN := parsed.String()
	modDir, err := dbenv.FrameworkModuleDir(ctx, root)
	if err != nil {
		return nil, err
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, tplDSN, modDir, pol); err != nil {
		return nil, fmt.Errorf("dev test: template framework baseline: %w", err)
	}
	// Roles before chain migrate: the migrate gate requires the
	// live role to exist (same order as provisionRunDB+MigrateOnce).
	if err := dbenv.EnsureClusterRoles(ctx, tplDSN, pol); err != nil {
		return nil, fmt.Errorf("dev test: template roles: %w", err)
	}
	// Receipts first: both chains converge it as a prerequisite, and the
	// explicit call documents the template's three-chain shape.
	if err := receipts.Migrate(ctx, tplDSN, pol); err != nil {
		return nil, fmt.Errorf("dev test: template receipts migrate: %w", err)
	}
	if err := grants.Migrate(ctx, tplDSN, pol); err != nil {
		return nil, fmt.Errorf("dev test: template grants migrate: %w", err)
	}
	if err := broker.Migrate(ctx, tplDSN, pol); err != nil {
		return nil, fmt.Errorf("dev test: template broker migrate: %w", err)
	}
	tpl, err := dbenv.Pool(ctx, tplDSN, pol)
	if err != nil {
		return nil, err
	}
	defer tpl.Close()
	if err := dbenv.CheckPGMajor(ctx, tpl); err != nil {
		return nil, err
	}
	wantGrants, err := grants.LatestVersion()
	if err != nil {
		return nil, err
	}
	wantBroker, err := broker.LatestVersion()
	if err != nil {
		return nil, err
	}
	wantFW, err := maxMigrationVersion(filepath.Join(modDir, "migrations"))
	if err != nil {
		return nil, err
	}
	gotFW, dirty, err := pgutil.FrameworkVersion(ctx, tpl)
	if err != nil {
		return nil, fmt.Errorf("dev test: template framework version: %w", err)
	}
	if dirty || gotFW != wantFW {
		return nil, fmt.Errorf("dev test: template framework v%d dirty=%v, want v%d clean", gotFW, dirty, wantFW)
	}
	gotGrants, grantsDirty, err := grants.CurrentVersion(ctx, tpl)
	if err != nil {
		return nil, fmt.Errorf("dev test: template grants version: %w", err)
	}
	if grantsDirty || gotGrants != wantGrants {
		return nil, fmt.Errorf("dev test: template grants v%d dirty=%v, want v%d clean", gotGrants, grantsDirty, wantGrants)
	}
	gotBroker, brokerDirty, err := broker.CurrentVersion(ctx, tpl)
	if err != nil {
		return nil, fmt.Errorf("dev test: template broker version: %w", err)
	}
	if brokerDirty || gotBroker != wantBroker {
		return nil, fmt.Errorf("dev test: template broker v%d dirty=%v, want v%d clean", gotBroker, brokerDirty, wantBroker)
	}
	wantReceipts, err := receipts.LatestVersion()
	if err != nil {
		return nil, err
	}
	gotReceipts, receiptsDirty, err := receipts.CurrentVersion(ctx, tpl)
	if err != nil {
		return nil, fmt.Errorf("dev test: template receipts version: %w", err)
	}
	if receiptsDirty || gotReceipts != wantReceipts {
		return nil, fmt.Errorf("dev test: template receipts v%d dirty=%v, want v%d clean", gotReceipts, receiptsDirty, wantReceipts)
	}
	// "studio_app" mirrors unexported dbenv.liveRoleName (the only
	// other spelling lives in EnsureLiveRole's tests; a rename
	// breaks this probe loudly, which is the point).
	for _, role := range []string{dbenv.TestRoleName, "studio_app"} {
		var exists bool
		if err := tpl.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, role).Scan(&exists); err != nil || !exists {
			return nil, fmt.Errorf("dev test: template missing role %q", role)
		}
	}
	rows, err := tpl.Query(ctx, `SELECT extname FROM pg_extension ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	var exts []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			rows.Close()
			return nil, err
		}
		exts = append(exts, e)
	}
	rows.Close()
	tpl.Close()
	// No sessions may remain: cloning refuses connected templates.
	// Pools above are closed; terminate stragglers defensively.
	_, _ = maint.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, name)
	fmt.Printf("dev test: template %s built+verified in %.1fs (grants v%d, broker v%d, framework v%d, ext %s)\n",
		name, time.Since(t0).Seconds(), gotGrants, gotBroker, gotFW, strings.Join(exts, ","))
	return &templateInfo{Name: name, FP: fp, Extensions: exts}, nil
}

// fingerprintedPath reports whether a repo-relative path can change
// test behavior (and therefore belongs in the proof identity).
// Everything else (docs, plans, trackers, evidence, logs) is
// workflow churn that must never void a green proof.
func fingerprintedPath(p string) bool {
	base := p
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		base = p[i+1:]
	}
	switch {
	case strings.HasSuffix(p, ".go"),
		strings.HasSuffix(p, ".sql"),
		strings.HasSuffix(p, ".sh"),
		strings.Contains(p, "/testdata/"),
		strings.HasPrefix(p, "testdata/"):
		return true
	case strings.HasPrefix(base, "Taskfile") && strings.HasSuffix(base, ".yml"):
		return true
	case base == "go.mod", base == "go.sum", base == "go.work", base == "go.work.sum":
		return true
	}
	return false
}

// maxMigrationVersion derives the expected chain tip from migration
// filenames (leading digit run + '_' — Studio uses 5 digits,
// framework 6). No hardcoded versions anywhere.
func maxMigrationVersion(dir string) (uint, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("dev test: read %s: %w", dir, err)
	}
	var max uint
	found := false
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() {
			continue
		}
		i := 0
		for i < len(n) && n[i] >= '0' && n[i] <= '9' {
			i++
		}
		if i == 0 || i >= len(n) || n[i] != '_' {
			continue
		}
		var v uint
		fmt.Sscanf(n[:i], "%d", &v)
		if !found || v > max {
			max, found = v, true
		}
	}
	if !found {
		return 0, fmt.Errorf("dev test: no migrations in %s", dir)
	}
	return max, nil
}

func writeLocalBinding(path string) error {
	doc := `{"project_id":"local","branch_id":"local-test-run",` +
		`"branch_name":"local-test","protected":false,` +
		`"endpoint_hosts":["127.0.0.1"],"kind":"local-test"}` + "\n"
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		return fmt.Errorf("dev test: write binding: %w", err)
	}
	return nil
}

// sourceFingerprint hashes the exact tree under test: HEAD, dirty
// flag, and sha256 over sorted relative paths + contents of every
// tracked or untracked Go source, migration, Taskfile, module file,
// and the image pin. Evidence/logs and .git are excluded. The Neon
// gate recomputes this and refuses stale proofs.
func sourceFingerprint(root string) (head string, dirty bool, fingerprint string, err error) {
	headB, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").CombinedOutput()
	if err != nil {
		return "", false, "", fmt.Errorf("dev test: git rev-parse: %w", err)
	}
	head = strings.TrimSpace(string(headB))
	statusB, err := exec.Command("git", "-C", root, "status", "--porcelain=v1", "-uall").CombinedOutput()
	if err != nil {
		return "", false, "", fmt.Errorf("dev test: git status: %w", err)
	}
	dirty = len(bytes.TrimSpace(statusB)) > 0
	filesB, err := exec.Command("git", "-C", root, "ls-files", "--cached", "--others",
		"--exclude-standard").CombinedOutput()
	if err != nil {
		return "", false, "", fmt.Errorf("dev test: git ls-files: %w", err)
	}
	// Single matcher for both halves of the identity (P7-5 owner-run
	// finding): fingerprint covers test INPUTS only — Go sources,
	// SQL, shell, Taskfiles, module files, testdata. Docs, plans,
	// trackers, and evidence never invalidate a proof (else filing
	// evidence would void the gate it records — the exact trap the
	// first narrow re-run hit).
	var files []string
	for _, f := range strings.Split(string(filesB), "\n") {
		if f = strings.TrimSpace(strings.Trim(f, `"`)); f != "" && fingerprintedPath(f) {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	h := sha256.New()
	var statusKept []string
	for _, line := range strings.Split(string(statusB), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		p := strings.Trim(fields[len(fields)-1], `"`)
		if fingerprintedPath(p) {
			statusKept = append(statusKept, line)
		}
	}
	sort.Strings(statusKept)
	fmt.Fprintf(h, "status\x00%x\n", sha256.Sum256([]byte(strings.Join(statusKept, "\n"))))
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			if os.IsNotExist(err) {
				// Staged deletion: absence is source state
				// too — hash the tombstone, don't skip it.
				fmt.Fprintf(h, "%s\x00<deleted>\n", f)
				continue
			}
			return "", false, "", fmt.Errorf("dev test: fingerprint read %s: %w", f, err)
		}
		fmt.Fprintf(h, "%s\x00%x\n", f, sha256.Sum256(raw))
	}
	fmt.Fprintf(h, "image\x00%s\n", localPGImage)
	return head, dirty, hex.EncodeToString(h.Sum(nil)), nil
}

type jsonSummary struct {
	pkgs       []LocalPkgResult
	counts     LocalTestCounts
	skips      []LocalSkip
	slowest    []LocalSlowTest
	firstError string
	out        map[string]string
}

func (s *jsonSummary) testOutput(pkg, test string) string {
	if s.out == nil {
		return ""
	}
	return s.out[pkg+"\x00"+test]
}

type testEvent struct {
	Time    time.Time
	Action  string
	Package string
	Test    string
	Elapsed float64
	Output  string
}

// runGoTestJSON executes the suite with -json, streaming raw events
// to a transcript while summarizing. The child env strips every
// NEON_* variable and sets the Docker DSN + local binding, so the
// local gate cannot reach Neon even with creds in the parent env.
func runGoTestJSON(ctx context.Context, root, runDir, bootstrap, bindPath, tplName, tplFP string, argv []string) (string, *jsonSummary, error) {
	transcript := filepath.Join(runDir, "go-test.jsonl")
	f, err := os.Create(transcript)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "go", argv...)
	cmd.Dir = root
	env := []string{
		"TEST_DATABASE_URL=" + bootstrap,
		"STUDIO_TEST_LOCAL_BINDING=" + bindPath,
		"STUDIO_TEST_TEMPLATE=" + tplName,
		"STUDIO_TEST_TEMPLATE_FP=" + tplFP,
	}
	for _, kv := range os.Environ() {
		k := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			k = kv[:i]
		}
		// The runner owns every database coordinate: stale parent
		// values (including a previous run's template pointer)
		// must never leak into the child.
		switch k {
		case "TEST_DATABASE_URL", "STUDIO_TEST_LOCAL_BINDING",
			"STUDIO_TEST_TEMPLATE", "STUDIO_TEST_TEMPLATE_FP":
			continue
		}
		if strings.HasPrefix(k, "NEON_") {
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = env
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return transcript, nil, err
	}
	cmd.Stderr = f
	summary := &jsonSummary{}
	if err := cmd.Start(); err != nil {
		return transcript, summary, err
	}
	tee := io.TeeReader(stdout, f)
	scan := bufio.NewScanner(tee)
	scan.Buffer(make([]byte, 1<<20), 1<<20)
	for scan.Scan() {
		var ev testEvent
		if err := json.Unmarshal(scan.Bytes(), &ev); err != nil {
			continue
		}
		ingestEvent(summary, &ev)
	}
	runErr := cmd.Wait()
	finalizeSummary(summary)
	return transcript, summary, runErr
}

// LocalBindingEnvName is testdb.LocalBindingEnv without importing
// testdb from the runner package (import discipline: keep the runner
// depending on dbenv + stdlib only where possible).
func LocalBindingEnvName() string { return "STUDIO_TEST_LOCAL_BINDING" }

func ingestEvent(s *jsonSummary, ev *testEvent) {
	switch ev.Action {
	case "pass", "fail", "skip":
		if ev.Test == "" {
			s.pkgs = append(s.pkgs, LocalPkgResult{Name: ev.Package,
				Pass: ev.Action == "pass", DurationS: ev.Elapsed})
			if ev.Action == "fail" && s.firstError == "" {
				s.firstError = "package " + ev.Package + " failed"
			}
			return
		}
		switch ev.Action {
		case "pass":
			s.counts.Pass++
		case "fail":
			s.counts.Fail++
			if s.firstError == "" {
				s.firstError = ev.Package + " " + ev.Test
			}
		case "skip":
			s.counts.Skip++
			// Skip reasons arrive as separate output events, not
			// on the skip action (empty Output would blind the
			// unexpected-skip gate); use the buffered output.
			s.skips = append(s.skips, LocalSkip{Package: ev.Package,
				Test: ev.Test, Reason: firstSkipLine(s.testOutput(ev.Package, ev.Test))})
		}
		if ev.Elapsed >= 5 {
			s.slowest = append(s.slowest, LocalSlowTest{Package: ev.Package,
				Test: ev.Test, DurationS: ev.Elapsed})
		}
	case "output":
		if s.out == nil {
			s.out = map[string]string{}
		}
		k := ev.Package + "\x00" + ev.Test
		if len(s.out[k]) < 2048 {
			s.out[k] += ev.Output
		}
		if s.firstError == "" && isFailureLine(ev.Output) {
			s.firstError = ev.Package + " " + ev.Test + ": " + strings.TrimSpace(ev.Output)
		}
	}
}

// firstSkipLine extracts the reason from "file_test.go:12: reason"
// lines in buffered test output. It splits after the FIRST colon
// following the call site so a leading "T2:" declaration survives
// (the unexpected-skip gate keys on that prefix).
func firstSkipLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		j := strings.Index(line, "_test.go:")
		if j < 0 {
			continue
		}
		rest := line[j+len("_test.go:"):]
		if i := strings.Index(rest, ": "); i >= 0 {
			return strings.TrimSpace(rest[i+2:])
		}
		return line
	}
	return ""
}

func isFailureLine(out string) bool {
	for _, p := range []string{"--- FAIL:", "panic:", "FAIL\t", "DATA RACE"} {
		if strings.Contains(out, p) {
			return true
		}
	}
	return false
}

func finalizeSummary(s *jsonSummary) {
	sort.Slice(s.slowest, func(i, j int) bool { return s.slowest[i].DurationS > s.slowest[j].DurationS })
	if len(s.slowest) > 20 {
		s.slowest = s.slowest[:20]
	}
}

func unexpectedSkips(skips []LocalSkip) []string {
	var bad []string
	for _, sk := range skips {
		reason := strings.TrimSpace(sk.Reason)
		// Declared-hosted tests (T2:) name Neon legitimately;
		// the declaration itself is the exemption. Everything
		// else mentioning DSN/policy/Neon is an unrun proof.
		if strings.HasPrefix(reason, "T2:") {
			continue
		}
		if skipSuspicious.MatchString(reason) {
			bad = append(bad, sk.Package+" "+sk.Test+": "+sk.Reason)
		}
	}
	return bad
}

// writeProof stores proof.json + transcript under the evidence dir in
// a timestamped run directory (never overwrite). Secrets (the
// run-scoped DB password and any caller-supplied values) are
// scanned for in BOTH artifacts before anything is kept: a leak
// deletes the directory and fails loudly (adversarial P7-5
// finding — test output must never launder credentials into
// evidence, even disposable ones).
func writeProof(evDir string, proof *LocalProof, transcript string, secrets ...string) (string, error) {
	dir := filepath.Join(evDir, fmt.Sprintf("localgate-%s-p%d",
		time.Now().UTC().Format("20060102T150405Z"), os.Getpid()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(proof, "", "  ")
	if err != nil {
		return "", err
	}
	proofPath := filepath.Join(dir, "proof.json")
	if err := os.WriteFile(proofPath, raw, 0o644); err != nil {
		return "", err
	}
	data, err := os.ReadFile(transcript)
	if err != nil {
		return "", err
	}
	for _, s := range secrets {
		if s == "" {
			continue
		}
		if bytes.Contains(raw, []byte(s)) || bytes.Contains(data, []byte(s)) {
			os.RemoveAll(dir)
			return "", fmt.Errorf("dev test: secret-hygiene refusal: transcript would leak a credential (nothing written)")
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "go-test.jsonl"), data, 0o644); err != nil {
		return "", err
	}
	// Stable pointer to the latest proof (the proof dirs themselves
	// are never overwritten). Lets `dev test-neon` resolve its
	// --proof default without the owner hunting timestamps.
	if err := os.WriteFile(filepath.Join(evDir, "localgate-latest.txt"),
		[]byte(proofPath+"\n"), 0o644); err != nil {
		return "", err
	}
	return proofPath, nil
}

// resolveLatestProof finds the newest localgate proof via the
// pointer file. An explicit --proof path always wins.
func resolveLatestProof(root, proofFlag string) (string, error) {
	if strings.TrimSpace(proofFlag) != "" {
		return proofFlag, nil
	}
	raw, err := os.ReadFile(filepath.Join(root, "plans", "evidence", "test-overhaul", "localgate-latest.txt"))
	if err != nil {
		return "", fmt.Errorf("dev test-neon: no --proof given and no local gate proof on record (run task dev:test first): %w", err)
	}
	p := strings.TrimSpace(string(raw))
	if p == "" {
		return "", fmt.Errorf("dev test-neon: empty proof pointer (run task dev:test first)")
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return p, nil
}
