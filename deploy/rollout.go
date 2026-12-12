package deploy

// G4-05 rolling update + rollback (V3 §14 LC-6, §16): readiness
// before traffic, stop-intake, compatibility window, bounded
// completion-or-fencing of in-flight work, paired
// {artifact, config/policy, migration-state} rollback (the whole
// DeployRecord+bundle pair switches atomically — business effects
// already applied are never auto-compensated), and old-callback
// fencing at the deployment gate. Proven on SpriteDouble and
// LocalBackend fakes; hosted rollout proof is G6.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
	"time"
)

// CallbackGate fences deployment callbacks by release identity
// AND epoch (Prompt33/P1-d): after a traffic switch (or rollback),
// callbacks naming the old release are refused, and — critically —
// work ADMITTED before the switch cannot COMMIT after it. The
// epoch is monotonically increasing and NEVER restored: rollback
// issues a fresh epoch bound to the previous release, so a stale
// token minted under an earlier epoch of the same release stays
// fenced (no ABA resurrection). This is the deployment-level
// fence; durable dispatch fencing remains the Effect authority's
// (EX-07).
type CallbackGate struct {
	mu          sync.Mutex
	transMu     sync.Mutex // serializes whole gate+swap transitions (P1-d)
	current     string
	epoch       uint64
	nextSeq     uint64
	outstanding map[GateToken]bool
}

// GateToken is one admitted operation's fencing credential,
// issued by Admit and consumed exactly once by Commit.
type GateToken struct {
	RelID string
	Epoch uint64
	Seq   uint64
}

// ErrGateFenced marks a commit refused because the gate moved.
var ErrGateFenced = errors.New("deploy: callback fenced (stale epoch or release)")

// Switch moves the gate to relID and advances the epoch. Every
// outstanding token from earlier epochs is instantly fenced:
// its Commit will fail. Epochs never decrease or repeat.
func (g *CallbackGate) Switch(relID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.current = relID
	g.epoch++
}

// Admit registers one operation for relID under the current
// epoch. It fails if relID is not the gate's current release
// (once the gate has been switched at least once).
func (g *CallbackGate) Admit(relID string) (GateToken, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.current != "" && relID != g.current {
		return GateToken{}, fmt.Errorf("%w: admit for %q while gate is %q", ErrGateFenced, relID, g.current)
	}
	g.nextSeq++
	tok := GateToken{RelID: relID, Epoch: g.epoch, Seq: g.nextSeq}
	if g.outstanding == nil {
		g.outstanding = map[GateToken]bool{}
	}
	g.outstanding[tok] = true
	return tok, nil
}

// Commit is the consequential boundary: it succeeds only if the
// token is still outstanding, its epoch is the gate's current
// epoch, and its release is still current. A token admitted
// before a switch — even for the release later restored by
// rollback — is fenced by epoch mismatch. Tokens are single-use.
func (g *CallbackGate) Commit(tok GateToken) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.outstanding[tok] {
		return fmt.Errorf("%w: token %s@%d already committed or never admitted", ErrGateFenced, tok.RelID, tok.Epoch)
	}
	delete(g.outstanding, tok)
	if tok.Epoch != g.epoch || tok.RelID != g.current {
		return fmt.Errorf("%w: token epoch %d release %q, gate epoch %d release %q", ErrGateFenced, tok.Epoch, tok.RelID, g.epoch, g.current)
	}
	return nil
}

// Outstanding reports admitted-but-uncommitted tokens.
func (g *CallbackGate) Outstanding() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.outstanding)
}

// Epoch returns the current gate epoch (monotonic; every Switch
// advances it, rollback included — epochs are never restored).
func (g *CallbackGate) Epoch() uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.epoch
}

// lockTransition serializes one whole gate+symlink transition:
// the caller holds transMu across epoch validation, Switch, swap,
// verification, and any restoration, so no concurrent transition
// can interleave and leave gate and live symlink inconsistent
// (Prompt33 constraint 1). Returns the epoch observed under lock.
func (g *CallbackGate) lockTransition() (uint64, func()) {
	g.transMu.Lock()
	g.mu.Lock()
	e := g.epoch
	g.mu.Unlock()
	return e, g.transMu.Unlock
}

// Accept reports whether a NEW callback for relID may proceed
// (arrival check only — Commit is the fencing boundary).
func (g *CallbackGate) Accept(relID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.current == "" || g.current == relID
}

// Current returns the gated release identity.
func (g *CallbackGate) Current() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.current
}

// RolloutOptions bounds and observes the switch. Inflight may be
// nil (treated as zero). OnStopIntake, when set, runs the
// intake-stop hook (e.g. lifecycle claim close) before draining.
// Gate is REQUIRED: without a callback fence the timeout path
// cannot prove in-flight work is fenced, so rollout fails closed
// before any write (P1-d). Work that must be fenceable admits
// through Gate.Admit and commits through Gate.Commit.
type RolloutOptions struct {
	DrainBound   time.Duration
	PollInterval time.Duration
	Inflight     func() int
	OnStopIntake func(ctx context.Context) error
	Gate         *CallbackGate
}

// errDeploymentUnhealthy marks a gate/link state that could not be
// positively restored after a failed transition: the deployment
// is left explicitly fenced/unhealthy, never reported rolled-back.
var errDeploymentUnhealthy = errors.New("deployment UNHEALTHY (fenced): gate/link state not positively restored")

// switchWithGate performs the atomic-ish traffic transition
// (P1-d): fence first (gate Switch bumps the epoch, instantly
// fencing every outstanding token), then symlink swap, then link
// verification. On any failure it attempts gate+link restoration
// to prev (fresh epoch — never the old one) and verifies; if
// restoration cannot be proven it returns an
// errDeploymentUnhealthy-wrapped error and leaves the gate
// fenced rather than claiming a clean rollback.
func switchWithGate(ctx context.Context, b Releaser, appID string, next, prev *DeployRecord, gate *CallbackGate, expectedEpoch uint64) error {
	// Serialized transition (P1-d): epoch validation, gate switch,
	// symlink swap, verification, and restoration all happen under
	// transMu, so a concurrent rollout cannot interleave between
	// check and switch or leave gate/link describing different
	// releases. A stale expected epoch (another transition won
	// since capture) is fenced BEFORE any switch or swap.
	_, unlock := gate.lockTransition()
	defer unlock()
	if gate.Epoch() != expectedEpoch {
		return fmt.Errorf("%w: gate epoch moved %d -> %d before switch (stale rollout fenced; refusing to overwrite the newer live release)", ErrGateFenced, expectedEpoch, gate.Epoch())
	}
	gate.Switch(next.RelID)
	restore := func(cause error) error {
		if prev == nil {
			return fmt.Errorf("%w: %v (no previous release to restore; gate left fenced at %s)", errDeploymentUnhealthy, cause, gate.Current())
		}
		gate.Switch(prev.RelID) // fresh epoch; old tokens stay fenced (no ABA)
		tgt, verr := b.ReadLink(ctx, currentLinkPath(b, appID))
		want := path.Join("releases", prev.RelID)
		if verr != nil || (tgt != want && !strings.HasSuffix(tgt, "/releases/"+prev.RelID)) {
			return fmt.Errorf("%w: %v (restore unverified: link=%q err=%v, gate at %s)", errDeploymentUnhealthy, cause, tgt, verr, gate.Current())
		}
		return fmt.Errorf("gate/link restored to previous release %s after cause: %w", prev.RelID, cause)
	}
	if err := b.SymlinkSwap(ctx, currentLinkPath(b, appID), path.Join("releases", next.RelID)); err != nil {
		return restore(fmt.Errorf("symlink swap: %w", err))
	}
	tgt, verr := b.ReadLink(ctx, currentLinkPath(b, appID))
	want := path.Join("releases", next.RelID)
	if verr != nil || (tgt != want && !strings.HasSuffix(tgt, "/releases/"+next.RelID)) {
		return restore(fmt.Errorf("post-swap link verify: target=%q err=%v", tgt, verr))
	}
	return nil
}

// checkCompat enforces the paired-set compatibility window between
// the live record and the next record.
func checkCompat(prev, next DeployRecord) error {
	if next.BundleDigest != prev.BundleDigest && next.Version == prev.Version {
		return &BindError{Component: "version", Detail: fmt.Sprintf("bundle changed (%s -> %s) without version bump (both %q)", prev.BundleDigest[:12], next.BundleDigest[:12], next.Version)}
	}
	if next.MigState < prev.MigState {
		return &BindError{Component: "migration-state", Detail: fmt.Sprintf("migration state regresses %d -> %d (rollout is forward-only; rollback restores pairs)", prev.MigState, next.MigState)}
	}
	if next.MigState > prev.MigState+1 {
		return &BindError{Component: "migration-state", Detail: fmt.Sprintf("migration state jumps %d -> %d (compatibility window is one step)", prev.MigState, next.MigState)}
	}
	return nil
}

// readCurrentRecord reads the live release.json through the
// current link (nil, nil when nothing deployed yet).
// readCurrentRecord distinguishes POSITIVELY ESTABLISHED absence
// (typed fs.ErrNotExist from the backend — first deploy) from
// every other failure (P1-b): a missing link is absence only when
// the backend says not-found; once the link exists, an unreadable
// or malformed record is corrupt state and fails closed, never a
// silent "first deploy" that would bypass compat/rollback checks.
func readCurrentRecord(ctx context.Context, b Releaser, appID string) (*DeployRecord, error) {
	link := currentLinkPath(b, appID)
	if _, err := b.ReadLink(ctx, link); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil // positively no current release: first deploy
		}
		return nil, fmt.Errorf("rollout: read current link: %w", err)
	}
	raw, err := b.ReadFile(ctx, path.Join(link, releaseFile))
	if err != nil {
		return nil, fmt.Errorf("rollout: read current release record (link exists; unreadable record is corrupt state, not first deploy): %w", err)
	}
	var rec DeployRecord
	if err := decodeRecord(raw, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func decodeRecord(raw []byte, rec *DeployRecord) error {
	if err := json.Unmarshal(raw, rec); err != nil {
		return &BindError{Component: "release-record", Detail: err.Error()}
	}
	return nil
}

// Rollout executes one rolling switch prev -> next and returns the
// ordered event trace. Any failure before the switch leaves the
// live release untouched; any failure after the switch triggers
// paired rollback to prev (when prev exists) and returns both
// errors wrapped.
func Rollout(ctx context.Context, b Releaser, bundle *Bundle, next DeployRecord, serve ServeSpec, opts RolloutOptions) ([]string, error) {
	var events []string
	ev := func(s string) { events = append(events, s) }
	if opts.Gate == nil {
		return events, &BindError{Component: "gate", Detail: "callback gate is required (fencing must be enforceable; nil gate fails closed before any write)"}
	}
	startEpoch := opts.Gate.Epoch()
	prev, err := readCurrentRecord(ctx, b, next.AppID)
	if err != nil {
		return events, err
	}
	if prev != nil {
		if err := checkCompat(*prev, next); err != nil {
			return events, err
		}
		ev("compat-ok")
	}
	// Write the new tree without switching traffic.
	if err := writeReleaseTree(ctx, b, bundle, next, serve); err != nil {
		return events, err
	}
	ev("release-written")
	// Audit the new tree before any traffic moves.
	if err := verifyRecordAt(ctx, b, next.AppID, next, releaseDir(b, next.RelID)); err != nil {
		return events, err
	}
	ev("verified")
	// Readiness before traffic: service must report running.
	if err := b.EnsureService(ctx, ServiceName(next.AppID), serve.Entry, serve.Port); err != nil {
		return events, err
	}
	st, err := b.ServiceStatus(ctx, ServiceName(next.AppID))
	if err != nil {
		return events, err
	}
	if st != "running" {
		return events, &BindError{Component: "readiness", Detail: fmt.Sprintf("service status %q before traffic switch, want running", st)}
	}
	ev("ready")
	// Stop intake, then bounded completion-or-fence of in-flight.
	if opts.OnStopIntake != nil {
		if err := opts.OnStopIntake(ctx); err != nil {
			return events, err
		}
	}
	ev("stop-intake")
	fenced := false
	if err := drainBounded(ctx, opts); err != nil {
		// Timeout path: fencing is REAL only for gate-admitted work
		// (epoch switch below invalidates outstanding tokens). If
		// in-flight work exists but nothing was admitted through
		// the gate, fencing is unprovable -> fail closed, no switch.
		if opts.Gate.Outstanding() == 0 {
			return events, fmt.Errorf("rollout: in-flight work did not drain within bound and no gate tokens are outstanding to fence (fencing unprovable; failing closed, no switch): %w", err)
		}
		fenced = true
	} else {
		ev("inflight-drained")
	}
	// Fence-first traffic switch: gate epoch advances (fencing all
	// outstanding old-release tokens), then the paired release
	// directory swaps atomically behind the link.
	if err := switchWithGate(ctx, b, next.AppID, &next, prev, opts.Gate, startEpoch); err != nil {
		return events, err
	}
	if fenced {
		ev("inflight-fenced")
	}
	ev("traffic-switched")
	// Post-switch audit; failure rolls the pair back.
	if err := VerifyRelease(ctx, b, next.AppID, next); err != nil {
		if prev != nil {
			if rerr := Rollback(ctx, b, *prev, serve, opts.Gate); rerr != nil {
				return events, fmt.Errorf("rollout post-switch verify failed (%v) AND rollback failed: %w", err, rerr)
			}
			ev("rolled-back")
		}
		return events, err
	}
	ev("verified-live")
	return events, nil
}

func drainBounded(ctx context.Context, opts RolloutOptions) error {
	if opts.Inflight == nil || opts.Inflight() == 0 {
		return nil
	}
	bound := opts.DrainBound
	if bound <= 0 {
		bound = 5 * time.Second
	}
	interval := opts.PollInterval
	if interval <= 0 {
		interval = time.Millisecond
	}
	deadline := time.Now().Add(bound)
	for {
		if opts.Inflight() == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("in-flight work did not drain within %v (fence instead of unbounded wait)", bound)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// Rollback atomically repoints current at prev's release pair and
// re-verifies it live. The gate is REQUIRED and the transition
// runs through switchWithGate: fence-first epoch advance (fresh
// epoch for prev — never a restored old epoch, so tokens minted
// under prev's earlier epoch stay fenced: no ABA resurrection),
// swap, verify. If restoration cannot be proven the error wraps
// errDeploymentUnhealthy and the deployment stays fenced.
// Business effects already applied under the rolled-back release
// STAND (no auto-compensation, V3 §16): this only restores the
// paired artifact/config/policy/migration set.
func Rollback(ctx context.Context, b Releaser, prev DeployRecord, serve ServeSpec, gate *CallbackGate) error {
	if gate == nil {
		return &BindError{Component: "gate", Detail: "callback gate is required for rollback (fencing must be enforceable)"}
	}
	startEpoch := gate.Epoch()
	dir := releaseDir(b, prev.RelID)
	if _, err := b.ReadFile(ctx, path.Join(dir, releaseFile)); err != nil {
		return &BindError{Component: "target", Detail: fmt.Sprintf("rollback target %s unreadable: %v", prev.RelID, err)}
	}
	cur, err := readCurrentRecord(ctx, b, prev.AppID)
	if err != nil {
		return err
	}
	if err := switchWithGate(ctx, b, prev.AppID, &prev, cur, gate, startEpoch); err != nil {
		return err
	}
	if err := b.EnsureService(ctx, ServiceName(prev.AppID), serve.Entry, serve.Port); err != nil {
		return err
	}
	return VerifyRelease(ctx, b, prev.AppID, prev)
}
