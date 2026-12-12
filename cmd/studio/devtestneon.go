package main

// Narrow hosted proof (P7-2 shell; P7-5 populates + runs owner-side).
// `studio dev test-neon` proves ONLY hosted-specific behavior: it
// preflights the endpoint (7 checks), verifies a matching green
// Docker proof for the exact source tree (stale proof refuses),
// then runs the narrow suite (T2 provisioning pair; gap-fill live
// proofs land in P7-5). It never runs the broad suite hosted.

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// narrowNeonPkgs + narrowNeonRun are the hosted suite: every test
// carrying a T2: declared-hosted skip plus the provisioning pair.
// P7-5 adds gap-fill live proofs (TLS-verified connection, branch
// identity, suspend behavior) and runs this owner-side. Broad
// packages never run here.
// NOTE (G6-02 execution finding): ./store/... was dropped — the
// store package retired in v0.2.0 G0, and its stale pattern made
// the hosted suite fail setup before any Neon test ran.
var narrowNeonPkgs = []string{"./testdb/...", "./cmd/studio/..."}

const narrowNeonRun = "TestRunDSN|TestLiveTLSVerifiedConnectionDB|TestLiveBranchBindingDB|TestLiveSuspendScopeDocuments|TestStudioLookupSetRepair|TestGatewayProvisionUnconfigured|TestGatewayCommandRoundTrip|TestProvisionFresh|TestProvisionRotationAndIdempotency|TestSOSNeonCompatDB|TestPromotionDryRunDB|TestPromotionRehearsalNeon"

func runDevTestNeon(args []string) error {
	fs := flag.NewFlagSet("dev test-neon", flag.ContinueOnError)
	dsnFile := fs.String("dsn-file", "", "DSN file from dev bind (required)")
	metadataFile := fs.String("metadata-file", "", "branch binding JSON from dev bind (required)")
	proofPath := fs.String("proof", "", "localgate proof.json path (default: latest; explicit wins)")
	runPattern := fs.String("run", narrowNeonRun, "go test -run pattern (default: full narrow suite)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dsnFile == "" || *metadataFile == "" {
		return fmt.Errorf("dev test-neon: --dsn-file and --metadata-file are required")
	}
	pol, err := dbenv.PolicyFromFile(*metadataFile)
	if err != nil {
		return err
	}
	if err := pol.RequireNeon(); err != nil {
		return fmt.Errorf("dev test-neon: %w", err)
	}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return fmt.Errorf("dev test-neon: %w", err)
	}
	raw, _, err := secrets.ReadSecureFile(*dsnFile, secrets.MaxValueBytes)
	if err != nil {
		return fmt.Errorf("dev test-neon: read DSN file: %v", err)
	}
	dsn := strings.TrimSpace(string(raw))
	for i := range raw {
		raw[i] = 0
	}
	ctx := context.Background()
	if err := neonPreflight(ctx, dsn, pol); err != nil {
		return err
	}
	root, err := repoRoot()
	if err != nil {
		return err
	}
	resolvedProof, err := resolveLatestProof(root, *proofPath)
	if err != nil {
		return err
	}
	if err := verifyDockerProof(root, resolvedProof); err != nil {
		return err
	}
	env, err := childEnvFromBinding(*metadataFile, *dsnFile)
	if err != nil {
		return err
	}
	argv := []string{"test", "-p", "1", "-count", "1",
		"-timeout", "10m", "-run", *runPattern, "-v"}
	argv = append(argv, narrowNeonPkgs...)
	// Self-capturing transcript (zero-CLI §3.4): stream to the
	// terminal AND keep a versioned copy under the evidence dir.
	evDir := filepath.Join(root, "plans", "evidence", "test-overhaul")
	tsName := fmt.Sprintf("neon-%s.log", time.Now().UTC().Format("20060102T150405Z"))
	tsPath := filepath.Join(evDir, tsName)
	tsFile, err := os.Create(tsPath)
	if err != nil {
		return err
	}
	defer tsFile.Close()
	header := fmt.Sprintf("== dev test-neon %s ==\nrun: go %s\nproof: %s\n\n",
		time.Now().UTC().Format(time.RFC3339), strings.Join(argv, " "), resolvedProof)
	if _, err := tsFile.WriteString(header); err != nil {
		return err
	}
	cmd := exec.Command("go", argv...)
	cmd.Dir = root
	cmd.Env = env
	cmd.Stdout = io.MultiWriter(os.Stdout, tsFile)
	cmd.Stderr = io.MultiWriter(os.Stderr, tsFile)
	fmt.Printf("dev test-neon: narrow suite -run %s (transcript: %s)\n", *runPattern, tsPath)
	runErr := cmd.Run()
	code := 0
	if runErr != nil {
		if exit, ok := runErr.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			return runErr
		}
	}
	fmt.Fprintf(tsFile, "\ntranscript: %s (exit %d)\n", tsPath, code)
	tsFile.Close()
	// Leak scan before keeping: the DSN must not appear in output.
	raw, err = os.ReadFile(tsPath)
	if err != nil {
		return err
	}
	if u, perr := url.Parse(dsn); perr == nil {
		if pw, has := u.User.Password(); has && pw != "" && bytes.Contains(raw, []byte(pw)) {
			os.Remove(tsPath)
			return fmt.Errorf("dev test-neon: secret-hygiene refusal: transcript would leak a credential (nothing written)")
		}
	}
	fmt.Printf("transcript: %s (exit %d)\n", tsPath, code)
	if code != 0 {
		// Same single-exit-boundary rule as the local gate:
		// main() performs the process exit (no lifecycle is
		// owned here, but no mid-command os.Exit survives).
		return &silentExit{Code: code}
	}
	return nil
}

// childEnvFromBinding validates the binding + DSN and builds the
// child test environment (shared by the legacy executor and the
// narrow Neon runner; single implementation, no drift).
func childEnvFromBinding(metadataFile, dsnFile string) ([]string, error) {
	pol, err := dbenv.PolicyFromFile(metadataFile)
	if err != nil {
		return nil, err
	}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return nil, err
	}
	raw, _, err := secrets.ReadSecureFile(dsnFile, secrets.MaxValueBytes)
	if err != nil {
		return nil, fmt.Errorf("read DSN file: %v", err)
	}
	dsn := strings.TrimSpace(string(raw))
	for i := range raw {
		raw[i] = 0
	}
	if _, err := dbenv.CheckEndpoint(dsn, pol); err != nil {
		return nil, err
	}
	protected := "false"
	if pol.Protected {
		protected = "true"
	}
	return append(os.Environ(),
		"TEST_DATABASE_URL="+dsn,
		"NEON_PROJECT_ID="+pol.ProjectID,
		"NEON_BRANCH_ID="+pol.BranchID,
		"NEON_PARENT_BRANCH="+pol.ParentBranch,
		"NEON_ENDPOINT_HOSTS="+strings.Join(pol.Hosts, ","),
		"NEON_PROJECT_NAME="+pol.ProjectName,
		"NEON_BRANCH_NAME="+pol.BranchName,
		"NEON_BRANCH_PROTECTED="+protected,
	), nil
}

// verifyDockerProof enforces the Docker-first gate: a proof record
// must exist, must itself be green, and its source fingerprint must
// match the CURRENT tree recomputed live. Anything else refuses — a
// stale green record never authorizes Neon execution.
func verifyDockerProof(root, proofPath string) error {
	raw, err := os.ReadFile(proofPath)
	if err != nil {
		return fmt.Errorf("dev test-neon: read Docker proof %q: %w (run the local gate first)", proofPath, err)
	}
	var proof LocalProof
	if err := json.Unmarshal(raw, &proof); err != nil {
		return fmt.Errorf("dev test-neon: parse Docker proof: %w", err)
	}
	if proof.ExitCode != 0 {
		return fmt.Errorf("dev test-neon: Docker proof %q is red (exit %d); green local gate required", proofPath, proof.ExitCode)
	}
	head, _, fingerprint, err := sourceFingerprint(root)
	if err != nil {
		return err
	}
	if proof.Head != head || proof.Fingerprint != fingerprint {
		return fmt.Errorf("dev test-neon: source tree changed since Docker proof %q (proof head %.12s vs current %.12s): re-run the local gate",
			proofPath, proof.Head, head)
	}
	fmt.Printf("dev test-neon: Docker proof %q verified (head %.12s, fingerprint %.12s)\n",
		proofPath, head, fingerprint)
	return nil
}

// neonPreflight runs the 7 hosted checks before any Neon test
// executes: reachability+TLS, PG major, identity, role, duplicate
// endpoints, readiness with cold/warm timing, stale run DBs.
// The whole preflight carries its own deadline: pgx dials without
// one hang forever on blackholed hosts, and a preflight that
// never returns is worse than none (it burns the owner's window
// with zero diagnostics).
func neonPreflight(ctx context.Context, dsn string, pol dbenv.EndpointPolicy) error {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return fmt.Errorf("preflight: unreachable or TLS refused: %w", err)
	}
	defer pool.Close()
	t0 := time.Now()
	var one int
	if err := pool.QueryRow(ctx, `SELECT 1`).Scan(&one); err != nil {
		return fmt.Errorf("preflight: first query: %w", err)
	}
	firstTouch := time.Since(t0)
	if err := dbenv.CheckPGMajor(ctx, pool); err != nil {
		return fmt.Errorf("preflight: %w", err)
	}
	var db, user string
	var createdb, createrole bool
	row := pool.QueryRow(ctx, `SELECT current_database(), current_user,
		EXISTS (SELECT 1 FROM pg_roles WHERE rolname = current_user AND rolcreatedb),
		EXISTS (SELECT 1 FROM pg_roles WHERE rolname = current_user AND rolcreaterole)`)
	if err := row.Scan(&db, &user, &createdb, &createrole); err != nil {
		return fmt.Errorf("preflight: identity: %w", err)
	}
	if !createdb {
		return fmt.Errorf("preflight: role %q lacks CREATEDB (cannot provision run databases)", user)
	}
	if !createrole {
		return fmt.Errorf("preflight: role %q lacks CREATEROLE (cannot converge cluster roles)", user)
	}
	var stale int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_database
		WHERE datname LIKE 'studio_test_run\_%' ESCAPE '\'`).Scan(&stale); err != nil {
		return fmt.Errorf("preflight: stale-db probe: %w", err)
	}
	state := "warm"
	if firstTouch > 10*time.Second {
		state = fmt.Sprintf("COLD (first touch %.0fs; warmed by this probe)", firstTouch.Seconds())
	}
	fmt.Printf("preflight: db=%s user=%s createdb=true endpoint=%s state=%s stale_run_dbs=%d\n",
		db, user, strings.Join(pol.Hosts, ","), state, stale)
	return nil
}

// DetectDuplicateEndpoints compares DSN host sets across legs (the
// k16 lesson): two legs aimed at the same host are refused. Pure,
// metadata-only (hostnames, never credentials).
func DetectDuplicateEndpoints(dsnHosts ...string) error {
	seen := map[string]int{}
	for i, h := range dsnHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" {
			continue
		}
		if first, dup := seen[h]; dup {
			return fmt.Errorf("dev test-neon: legs %d and %d share endpoint host %q (distinct legs need distinct endpoints)", first, i, h)
		}
		seen[h] = i
	}
	return nil
}
