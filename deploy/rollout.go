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
	"sync"
	"time"
)

// CallbackGate fences deployment callbacks by release identity:
// after a traffic switch (or rollback), callbacks naming the old
// release are refused. This is the deployment-level fence; durable
// dispatch fencing remains the Effect authority's (EX-07).
type CallbackGate struct {
	mu      sync.Mutex
	current string
}

// Switch moves the gate to relID (called after traffic switch).
func (g *CallbackGate) Switch(relID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.current = relID
}

// Accept reports whether a callback for relID may proceed.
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
type RolloutOptions struct {
	DrainBound   time.Duration
	PollInterval time.Duration
	Inflight     func() int
	OnStopIntake func(ctx context.Context) error
	Gate         *CallbackGate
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
	if err := drainBounded(ctx, opts); err != nil {
		ev("inflight-fenced")
	} else {
		ev("inflight-drained")
	}
	// Atomic traffic switch (paired artifact+record move together
	// because current points at the whole release directory).
	if err := b.SymlinkSwap(ctx, currentLinkPath(b, next.AppID), path.Join("releases", next.RelID)); err != nil {
		return events, err
	}
	ev("traffic-switched")
	if opts.Gate != nil {
		opts.Gate.Switch(next.RelID)
	}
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
// re-verifies it live. Business effects already applied under the
// rolled-back release STAND (no auto-compensation, V3 §16): this
// only restores the paired artifact/config/policy/migration set.
func Rollback(ctx context.Context, b Releaser, prev DeployRecord, serve ServeSpec, gate *CallbackGate) error {
	dir := releaseDir(b, prev.RelID)
	if _, err := b.ReadFile(ctx, path.Join(dir, releaseFile)); err != nil {
		return &BindError{Component: "target", Detail: fmt.Sprintf("rollback target %s unreadable: %v", prev.RelID, err)}
	}
	if err := b.SymlinkSwap(ctx, currentLinkPath(b, prev.AppID), path.Join("releases", prev.RelID)); err != nil {
		return err
	}
	if gate != nil {
		gate.Switch(prev.RelID)
	}
	if err := b.EnsureService(ctx, ServiceName(prev.AppID), serve.Entry, serve.Port); err != nil {
		return err
	}
	return VerifyRelease(ctx, b, prev.AppID, prev)
}
