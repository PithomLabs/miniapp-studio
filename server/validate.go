package server

// Validation runs for the v2.2 framework surface (plan2 V2P2-05).
// validate.run executes versioned validators against a REGISTERED
// immutable snapshot (matrix: snapshot immutable + registered;
// validators applicable) and persists run + per-check verdicts +
// evidence + versions + audit. validate.details reads machine
// evidence back. Join semantics: one active run per snapshot
// (concurrent requests join); reruns mint new ids.
//
// Placement (O2 matrix — untrusted code NEVER runs in the Studio
// trust zone): execution backends run Miniapp builds/tests in
// disposable restricted sandboxes (local Docker, default) or Fly
// Builder Sprites (behind the deferred credential grant; the
// stub fails closed until then). Static validators (admit
// Verify) analyze bytes without executing them and run
// in-process. Validator sets: "default" (static only),
// "full" (static + sandboxed build/vet/test).
//
// Contract continuity (V2P2-02 follow-through): each run
// compares the snapshot's derived contract against the
// latest ancestor snapshot for the same plan. Same op
// Version + changed op fingerprint = version-reuse bypass =
// FAIL. Bumped versions, new/removed ops, and first
// registrations pass (with notes).

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/jackc/pgx/v5"
)

// CheckOutput is one backend check result.
type CheckOutput struct {
	Name     string
	Version  string
	Verdict  string // pass | fail
	Evidence string
}

// RunBackend executes untrusted Miniapp code outside the
// Studio trust zone. Implementations: dockerSandbox (local
// disposable containers), spriteBackend (Fly Builder Sprites,
// credential-gated stub until V2P3-07).
type RunBackend interface {
	// Name pins the backend identity recorded on every run.
	Name() string
	// Available reports whether runs can execute now.
	Available(ctx context.Context) error
	// Run executes the backend check suite against a
	// materialized tree. Must be bounded by ctx.
	Run(ctx context.Context, treeDir string) ([]CheckOutput, error)
}

// dockerImage pins the sandbox toolchain (recorded on runs;
// changing it is a validator change, not invisible drift).
// Canonical sandbox image: pure digest form (tag recorded
// for humans; the digest is the identity). Resolved
// 2026-12-08 from golang:1.24-bookworm; refresh deliberately
// on toolchain rebuilds.
const dockerImage = "golang@sha256:1a6d4452c65dea36aac2e2d606b01b4a029ec90cc1ae53890540ce6173ea77ac"

// dockerSandbox runs go build/vet/test in an ephemeral,
// network-less container: source read-only, scratch workdir
// writable, bounded output per check.
type dockerSandbox struct {
	image   string
	timeout time.Duration
}

// NewDockerSandbox returns the local disposable backend.
func NewDockerSandbox() RunBackend {
	return &dockerSandbox{image: dockerImage, timeout: 5 * time.Minute}
}

func (b *dockerSandbox) Name() string { return "docker:" + b.image }

// maxCheckOutputBytes bounds stored evidence per check.
const maxCheckOutputBytes = 64 * 1024

func (b *dockerSandbox) Available(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		return fmt.Errorf("server: docker unavailable: %w", err)
	}
	return nil
}

// sandboxArgs assembles the docker invocation. AUDITED EXEC
// SURFACE (noinvoke fence): the ONLY place run arguments are
// assembled — fixed sandbox flags first, the image, then
// caller args as a positional command (never parsed as
// docker flags, even when leading with "-"); never a shell.
// Containment (W6): network-less (no egress: no exfil, no
// metadata-service reach), ro source (builds cannot alter
// the snapshot), disposable scratch, bounded CPU/RAM/PIDs
// (fork bombs and miners starve), GOPROXY=off (any external
// module fetch fails closed inside the run), explicit
// GOSUMDB default, host uid/gid (no root-owned files, no
// host credential mounts). mod selects the module mode
// (W6-followup): "vendor" when the tree vendors
// (offline-vendor model — external deps resolve from
// vendor/, never the network), else "mod" (a successful
// -mod=mod build mechanically proves a dependency-free
// tree). Pure (no engine) so tests pin the flags hermetically.
func sandboxArgs(workdir, treeDir, name, image, mod string, labels []testlifecycle.Label, args ...string) []string {
	full := []string{"run", "--rm", "--name", name}
	for _, l := range labels {
		full = append(full, "--label", l.Key+"="+l.Value)
	}
	full = append(full, "--network=none",
		"--memory=2g", "--cpus=2", "--pids-limit=256",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"-v", treeDir+":/src:ro", "-v", workdir+":/work",
		"-w", "/src",
		"-e", "GOCACHE=/work/cache", "-e", "GOFLAGS=-mod="+mod,
		"-e", "GOPROXY=off", "-e", "GOSUMDB=sum.golang.org",
		image)
	return append(full, args...)
}

// sandboxRunName is unique per validation run (pid + random
// suffix): concurrent validations must never share a name,
// and the name anchors the lifecycle labels below.
func sandboxRunName() string {
	var raw [3]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("studio-validate-%d-%d", os.Getpid(), time.Now().UnixNano())
	}
	return fmt.Sprintf("studio-validate-%d-%x", os.Getpid(), raw)
}

// vendorMode reports whether the tree vendors (Go's own
// rule: vendor/modules.txt present). Decided host-side from
// the materialized tree (a stat, not an execution) so the
// flag is explicit rather than relying on toolchain
// defaulting inside the sandbox.
func vendorMode(treeDir string) bool {
	st, err := os.Stat(filepath.Join(treeDir, "vendor", "modules.txt"))
	return err == nil && !st.IsDir()
}

// sandboxSpec renders the canonical sandbox record bound to
// run evidence (W6): what ran, under what confinement, with
// what image content (observed digest, not the tag). The
// trailing spec_sha256 line digests the body above it so
// reviewers recompute instead of trusting.
func sandboxSpec(image, imageID, mod string) string {
	lines := []string{
		"backend=docker",
		"image=" + image,
		"image_id=" + imageID,
		"network=none",
		"mounts=/src:ro,/work:rw",
		"user=" + fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"env=GOCACHE=/work/cache,GOFLAGS=-mod=" + mod + ",GOPROXY=off,GOSUMDB=sum.golang.org",
		"caps=memory=2g,cpus=2,pids=256",
	}
	body := strings.Join(lines, "\n")
	return body + "\nspec_sha256:" + specDigest(body)
}

// specDigest returns the hex sha256 of a spec body.
func specDigest(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// resolveImageID observes the sandbox image content digest.
// Fails closed: an unresolvable image must surface as a
// backend error, never as evidence claiming a pinned run.
func (b *dockerSandbox) resolveImageID(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", b.image).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("server: sandbox image %s unresolvable: %w (%s)", b.image, err, strings.TrimSpace(string(out)))
	}
	id := strings.TrimSpace(string(out))
	if !strings.HasPrefix(id, "sha256:") || len(id) != len("sha256:")+64 {
		return "", fmt.Errorf("server: sandbox image %s digest malformed: %q", b.image, id)
	}
	return id, nil
}

// dockerRun executes one sandboxed docker invocation via
// sandboxArgs (the only run-argument assembly point). The
// container is named and owner-labeled (lifecycle lane
// "validate") so abnormal owner death is recoverable by the
// common sweep — anonymous containers would strand outside
// every reconciliation story.
func (b *dockerSandbox) dockerRun(ctx context.Context, workdir, treeDir, mod string, args ...string) ([]byte, error) {
	var probe testlifecycle.SystemProber
	labels := testlifecycle.OwnerLabels(&probe, os.Getpid(), "validate", false)
	return exec.CommandContext(ctx, "docker", sandboxArgs(workdir, treeDir, sandboxRunName(), b.image, mod, labels, args...)...).CombinedOutput()
}

func (b *dockerSandbox) Run(ctx context.Context, treeDir string) ([]CheckOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	workdir, err := os.MkdirTemp("", "studio-validate-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(workdir)
	imageID, err := b.resolveImageID(ctx)
	if err != nil {
		return nil, err
	}
	mod := "mod"
	if vendorMode(treeDir) {
		mod = "vendor"
	}
	run := func(name string, args ...string) CheckOutput {
		out := CheckOutput{Name: name, Version: b.image}
		raw, err := b.dockerRun(ctx, workdir, treeDir, mod, args...)
		out.Evidence = truncateEvidence(string(raw))
		if err != nil {
			out.Verdict = "fail"
			out.Evidence += "\n[exit: " + err.Error() + "]"
			return out
		}
		out.Verdict = "pass"
		return out
	}
	// sandbox.spec is descriptive evidence (which confinement
	// produced these verdicts), never a gate: it always
	// carries Verdict pass so a passing run cannot be
	// mistaken for an unconfined one, and a failing run
	// still shows what confined it.
	spec := CheckOutput{Name: "sandbox.spec", Version: b.image, Verdict: "pass", Evidence: sandboxSpec(b.image, imageID, mod)}
	return append([]CheckOutput{spec},
		run("go-version", "go", "version"),
		run("go-vet", "go", "vet", "./..."),
		run("go-test", "go", "test", "-count=1", "-timeout", "3m", "./...")), nil
}

func truncateEvidence(s string) string {
	if len(s) > maxCheckOutputBytes {
		return s[:maxCheckOutputBytes] + "\n[truncated]"
	}
	return s
}

// spriteBackend is the Fly Builder Sprites execution backend.
// Credential-gated stub until V2P3-07: fails closed with a
// clear reason (same precedent as lifecycle-without-token).
// It MUST NOT execute, simulate, or fake runs.
// Checkpoint-restore/policy-survives-restore: UNPROVEN (W6)
// — no restore mechanism exists, so no such claim is made.
type spriteBackend struct{}

// NewSpriteBackend returns the (currently unconfigured) Sprites backend.
func NewSpriteBackend() RunBackend { return spriteBackend{} }

func (spriteBackend) Name() string { return "sprites:unconfigured" }

func (spriteBackend) Available(ctx context.Context) error {
	return fmt.Errorf("server: sprites backend needs the V2P3-07 credential grant")
}

func (spriteBackend) Run(ctx context.Context, treeDir string) ([]CheckOutput, error) {
	return nil, fmt.Errorf("server: sprites backend needs the V2P3-07 credential grant")
}

// ValidateRun executes (or joins) a validation run for one
// registered snapshot. Join/converge paths return the
// existing run without re-executing.
func (s *Server) ValidateRun(ctx context.Context, tenant string, sub mcp.ValidateSubmission) (mcp.ValidateReceipt, error) {
	var out mcp.ValidateReceipt
	if tenant == "" || sub.ProjectID == "" || sub.SnapshotID == "" {
		return out, fmt.Errorf("server: validate requires tenant, project, and snapshot")
	}
	if sub.IdemKey == "" {
		return out, fmt.Errorf("server: validate requires an idempotency key")
	}
	if sub.Agent == "" || sub.AuthorityKind == "" || sub.AuthorityID == "" {
		return out, fmt.Errorf("server: validate requires audit attribution")
	}
	set := sub.ValidatorSet
	if set == "" {
		set = "default"
	}
	if set != "default" && set != "full" {
		return out, fmt.Errorf("server: validator_set must be default|full")
	}
	if set == "full" {
		if s.validateBackend == nil {
			return out, fmt.Errorf("server: no execution backend configured")
		}
		if err := s.validateBackend.Available(ctx); err != nil {
			return out, err
		}
	}
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	var runID string
	var joined bool
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var snapProject string
		if err := tx.QueryRow(ctx, `SELECT project_id FROM studio.source_snapshots
			WHERE tenant_id = $1 AND digest = $2`, tenant, sub.SnapshotID).Scan(&snapProject); err != nil {
			return fmt.Errorf("server: unknown snapshot (register it first)")
		}
		if snapProject != sub.ProjectID {
			return fmt.Errorf("server: snapshot belongs to another project")
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
			"validate-run", sub.SnapshotID); err != nil {
			return err
		}
		// Redelivery converges.
		var dupID, dupState string
		err := tx.QueryRow(ctx, `SELECT id, state FROM studio.validation_runs
			WHERE tenant_id = $1 AND idempotency_key = $2`, tenant, sub.IdemKey).Scan(&dupID, &dupState)
		if err == nil {
			runID, joined = dupID, true
			ev = validateAuditEvent(tenant, sub, dupID, "run-duplicate")
			return svc.InsertTx(ctx, tx, ev)
		}
		// Active run joins (never forks).
		err = tx.QueryRow(ctx, `SELECT id FROM studio.validation_runs
			WHERE tenant_id = $1 AND snapshot_digest = $2 AND state IN ('queued', 'running')`,
			tenant, sub.SnapshotID).Scan(&dupID)
		if err == nil {
			runID, joined = dupID, true
			ev = validateAuditEvent(tenant, sub, dupID, "run-joined")
			return svc.InsertTx(ctx, tx, ev)
		}
		var rawID [16]byte
		if _, err := rand.Read(rawID[:]); err != nil {
			return fmt.Errorf("server: random: %w", err)
		}
		rawID[6] = (rawID[6] & 0x0f) | 0x40
		rawID[8] = (rawID[8] & 0x3f) | 0x80
		h := hex.EncodeToString(rawID[:])
		runID = h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
		if _, err := tx.Exec(ctx, `INSERT INTO studio.validation_runs
			(tenant_id, id, project_id, snapshot_digest, validator_set, state, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, 'running', $6)`,
			tenant, runID, sub.ProjectID, sub.SnapshotID, set, sub.IdemKey); err != nil {
			return err
		}
		ev = validateAuditEvent(tenant, sub, runID, "run-started")
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return mcp.ValidateReceipt{}, err
	}
	svc.Log(ev)
	if joined {
		return s.readReceipt(ctx, tenant, runID, true)
	}
	// Execute outside the transaction (bounded; joins observe
	// the running row meanwhile).
	checks, execErr := s.executeRun(ctx, tenant, sub.ProjectID, sub.SnapshotID, set)
	finalState := "passed"
	if execErr != nil {
		finalState = "failed"
		checks = append(checks, CheckOutput{Name: "run/error", Version: admit.AdmitVersion, Verdict: "fail", Evidence: execErr.Error()})
	}
	for _, c := range checks {
		if c.Verdict != "pass" {
			finalState = "failed"
		}
	}
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE studio.validation_runs
			SET state = $3, finished_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, runID, finalState); err != nil {
			return err
		}
		for _, c := range checks {
			evJSON, _ := json.Marshal(map[string]any{"output": c.Evidence})
			if _, err := tx.Exec(ctx, `INSERT INTO studio.validation_checks
				(tenant_id, run_id, name, version, verdict, evidence)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				tenant, runID, c.Name, c.Version, c.Verdict, string(evJSON)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return mcp.ValidateReceipt{}, err
	}
	return s.readReceipt(ctx, tenant, runID, false)
}

// executeRun materializes snapshot bytes to a scratch dir and
// runs static validators + continuity + (full only) backend.
func (s *Server) executeRun(ctx context.Context, tenant, projectID, snapshot string, set string) ([]CheckOutput, error) {
	var checks []CheckOutput
	dir, err := os.MkdirTemp("", "studio-snap-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT path, bytes FROM studio.snapshot_files
			WHERE tenant_id = $1 AND snapshot_digest = $2`, tenant, snapshot)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rel string
			var raw []byte
			if err := rows.Scan(&rel, &raw); err != nil {
				return err
			}
			// Belt-and-braces: stored paths are link-relative
			// and clean, but never trust a path join blindly.
			if !admit.SafeRelPath(rel) {
				return fmt.Errorf("server: unsafe stored path %q", rel)
			}
			p := filepath.Join(dir, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(p, raw, 0o644); err != nil {
				return err
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	// Static validators via the Verify authority.
	manifestRaw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		return []CheckOutput{{Name: "v3-admission", Version: admit.AdmitVersion,
			Verdict:  "fail",
			Evidence: "snapshot has no miniapp.json: cannot admit without a manifest"}}, nil
	}
	class, classes := manifestClasses(manifestRaw)
	profile, profileSource, err := admit.ResolveRuntimeProfile(dir, nil)
	if err != nil {
		return []CheckOutput{{Name: "v3-admission", Version: admit.AdmitVersion,
			Verdict: "fail", Evidence: err.Error()}}, nil
	}
	verdict, err := admit.Verify(admit.VerifyRequest{
		SnapshotDigest: snapshot, Class: class, ContractVersion: "v3",
		Manifest: manifestRaw, SrcDir: dir,
		Scenarios:            []string{"manifest-classes:" + strings.Join(classes, ",")},
		RuntimeProfile:       profile,
		RuntimeProfileSource: profileSource,
	})
	if err != nil {
		return []CheckOutput{{Name: "verify", Version: admit.AdmitVersion,
			Verdict: "fail", Evidence: err.Error()}}, nil
	}
	for _, v := range verdict.Validators {
		var buf bytes.Buffer
		for _, f := range v.Details {
			fmt.Fprintf(&buf, "%s [%s] %s\n", f.File, f.Rule, f.Message)
		}
		checks = append(checks, CheckOutput{Name: "verify/" + v.Name, Version: v.Version,
			Verdict: v.Verdict, Evidence: buf.String()})
	}
	// Contract continuity vs the ancestor snapshot.
	cont, err := s.continuityCheck(ctx, tenant, projectID, snapshot)
	if err != nil {
		return checks, err
	}
	checks = append(checks, cont)
	// Plan/class coherence (A11): every derived op class must sit
	// inside the approved plan's declared classes. A Class B op
	// in a Class-A-only plan fails HERE, not downstream.
	coh, err := s.classCoherenceCheck(ctx, tenant, snapshot)
	if err != nil {
		return checks, err
	}
	checks = append(checks, coh)
	// Backend execution (full set only).
	if set == "full" {
		outs, err := s.validateBackend.Run(ctx, dir)
		if err != nil {
			return checks, err
		}
		checks = append(checks, outs...)
	}
	return checks, nil
}

// continuityCheck compares the snapshot's derived contract
// against the latest ancestor for the same plan. Same op
// Version + changed op fingerprint = version-reuse bypass = FAIL.
func (s *Server) continuityCheck(ctx context.Context, tenant, projectID, snapshot string) (CheckOutput, error) {
	out := CheckOutput{Name: "contract-continuity", Version: admit.AdmitVersion, Verdict: "pass"}
	var curPlan, curForm string
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT plan_id, derived_contract::text FROM studio.source_snapshots
			WHERE tenant_id = $1 AND digest = $2`, tenant, snapshot).Scan(&curPlan, &curForm); err != nil {
			return err
		}
		var ancForm, ancDigest string
		err := tx.QueryRow(ctx, `SELECT digest, derived_contract::text FROM studio.source_snapshots
			WHERE tenant_id = $1 AND project_id = $2 AND plan_id = $3 AND digest <> $4
			ORDER BY created_at DESC LIMIT 1`,
			tenant, projectID, curPlan, snapshot).Scan(&ancDigest, &ancForm)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				out.Evidence = "no ancestor snapshot for this plan: first registration"
				return nil
			}
			return err
		}
		var curC, ancC struct {
			Operations []admit.DerivedOp `json:"operations"`
		}
		if err := json.Unmarshal([]byte(curForm), &curC); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(ancForm), &ancC); err != nil {
			return err
		}
		ancOps := map[string]admit.DerivedOp{}
		for _, op := range ancC.Operations {
			ancOps[op.Name] = op
		}
		var notes []string
		failed := false
		for _, op := range curC.Operations {
			anc, ok := ancOps[op.Name]
			if !ok {
				notes = append(notes, "new op "+op.Name)
				continue
			}
			// Version-reuse applies to VERSIONED (async) ops
			// only: Class A ops carry no version, so their
			// changes note without failing.
			if op.Version > 0 && op.Version == anc.Version &&
				admit.OpFingerprint(op) != admit.OpFingerprint(anc) {
				failed = true
				notes = append(notes, "VERSION-REUSE: op "+op.Name+" v"+itoa(op.Version)+" changed contract without a version bump")
			} else if op.Version == 0 || anc.Version == 0 {
				if admit.OpFingerprint(op) != admit.OpFingerprint(anc) {
					notes = append(notes, "unversioned op "+op.Name+" changed (noted, not failed)")
				}
			}
		}
		for _, op := range ancC.Operations {
			found := false
			for _, c := range curC.Operations {
				if c.Name == op.Name {
					found = true
					break
				}
			}
			if !found {
				notes = append(notes, "removed op "+op.Name)
			}
		}
		out.Evidence = "ancestor " + ancDigest + "\n" + strings.Join(notes, "\n")
		if failed {
			out.Verdict = "fail"
		}
		return nil
	})
	if err != nil {
		return CheckOutput{}, err
	}
	return out, nil
}

func itoa(n int64) string { return fmt.Sprintf("%d", n) }

// classCoherenceCheck enforces plan-vs-code class discipline:
// derived op classes ⊆ approved plan classes.
func (s *Server) classCoherenceCheck(ctx context.Context, tenant, snapshot string) (CheckOutput, error) {
	out := CheckOutput{Name: "plan-class-coherence", Version: admit.AdmitVersion, Verdict: "pass"}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var planID string
		if err := tx.QueryRow(ctx, `SELECT plan_id FROM studio.source_snapshots
			WHERE tenant_id = $1 AND digest = $2`, tenant, snapshot).Scan(&planID); err != nil {
			return err
		}
		var classes []string
		if err := tx.QueryRow(ctx, `SELECT classes FROM studio.plans
			WHERE tenant_id = $1 AND id = $2`, tenant, planID).Scan(&classes); err != nil {
			return err
		}
		allowed := map[string]bool{}
		for _, c := range classes {
			allowed[c] = true
		}
		var form string
		if err := tx.QueryRow(ctx, `SELECT derived_contract::text FROM studio.source_snapshots
			WHERE tenant_id = $1 AND digest = $2`, tenant, snapshot).Scan(&form); err != nil {
			return err
		}
		var dc struct {
			Operations []admit.DerivedOp `json:"operations"`
		}
		if err := json.Unmarshal([]byte(form), &dc); err != nil {
			return err
		}
		for _, op := range dc.Operations {
			if !allowed[op.Class] {
				out.Verdict = "fail"
				out.Evidence += "op " + op.Name + " is class " + op.Class +
					" outside plan classes " + strings.Join(classes, ",") + "\n"
			}
		}
		if out.Verdict == "pass" {
			out.Evidence = "all derived classes inside plan classes"
		}
		return nil
	})
	if err != nil {
		return CheckOutput{}, err
	}
	return out, nil
}

// readReceipt assembles the run receipt (checks included when finished).
func (s *Server) readReceipt(ctx context.Context, tenant, runID string, joined bool) (mcp.ValidateReceipt, error) {
	var out mcp.ValidateReceipt
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id, state FROM studio.validation_runs
			WHERE tenant_id = $1 AND id = $2`, tenant, runID).Scan(&out.RunID, &out.State); err != nil {
			return err
		}
		out.Joined = joined
		rows, err := tx.Query(ctx, `SELECT name, version, verdict FROM studio.validation_checks
			WHERE tenant_id = $1 AND run_id = $2 ORDER BY name`, tenant, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c mcp.CheckVerdict
			if err := rows.Scan(&c.Name, &c.Version, &c.Verdict); err != nil {
				return err
			}
			out.Checks = append(out.Checks, c)
		}
		return rows.Err()
	})
	if err != nil {
		return mcp.ValidateReceipt{}, err
	}
	return out, nil
}

// ValidateDetails returns full machine evidence for a run
// (all checks, or one named check).
func (s *Server) ValidateDetails(ctx context.Context, tenant, runID, check string) (mcp.ValidateDetails, error) {
	var out mcp.ValidateDetails
	if tenant == "" || runID == "" {
		return out, fmt.Errorf("server: details requires tenant and run")
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id, state FROM studio.validation_runs
			WHERE tenant_id = $1 AND id = $2`, tenant, runID).Scan(&out.RunID, &out.State); err != nil {
			return fmt.Errorf("server: unknown run")
		}
		q := `SELECT name, version, verdict, evidence::text FROM studio.validation_checks
			WHERE tenant_id = $1 AND run_id = $2`
		args := []any{tenant, runID}
		if check != "" {
			q += ` AND name = $3`
			args = append(args, check)
		}
		q += ` ORDER BY name`
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c mcp.CheckEvidence
			if err := rows.Scan(&c.Name, &c.Version, &c.Verdict, &c.Evidence); err != nil {
				return err
			}
			out.Checks = append(out.Checks, c)
		}
		return rows.Err()
	})
	if err != nil {
		return mcp.ValidateDetails{}, err
	}
	if check != "" && len(out.Checks) == 0 {
		return mcp.ValidateDetails{}, fmt.Errorf("server: unknown check")
	}
	return out, nil
}

func validateAuditEvent(tenant string, sub mcp.ValidateSubmission, runID, outcome string) audit.Event {
	return audit.Event{
		TenantID: tenant, AgentID: sub.Agent,
		AuthorityKind: sub.AuthorityKind, AuthorityID: sub.AuthorityID,
		MiniappID: "studio", Version: "v2.2",
		Tool: "validate.run", InvocationID: sub.IdemKey,
		Action: "invoke", Outcome: outcome,
		Details: []byte(`{"run_id":"` + runID + `"}`),
	}
}

// manifestClasses derives Verify's class claim from the manifest
// instead of hardcoding A. Verify V1 carries one class; when a
// snapshot declares several, the most demanding one is claimed and
// the full set is recorded in Scenarios for traceability. No class
// yields "" (Verify fails closed on it).
func manifestClasses(raw []byte) (string, []string) {
	var m struct {
		Workflows []struct {
			Class string `json:"class"`
		} `json:"workflows"`
	}
	_ = json.Unmarshal(raw, &m)
	seen := map[string]bool{}
	var classes []string
	for _, w := range m.Workflows {
		if w.Class != "" && !seen[w.Class] {
			seen[w.Class] = true
			classes = append(classes, w.Class)
		}
	}
	sort.Strings(classes)
	rank := map[string]int{"A": 1, "B": 2, "C": 3, "D": 4}
	best := ""
	for _, c := range classes {
		if rank[c] > rank[best] {
			best = c
		}
	}
	return best, classes
}
