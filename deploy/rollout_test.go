package deploy

// G4-05 rolling update + rollback tests: happy-path switch with
// ordered events, compat-window refusals, readiness refusal
// before traffic, bounded drain-or-fence, paired rollback, and
// callback fencing across the switch.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func rolloutFixture(t *testing.T, b Releaser, version, specBody string, mig int) (*Bundle, DeployRecord, ServeSpec) {
	t.Helper()
	ws := writeWorkspace(t, map[string]string{"miniappspec.json": specBody})
	bundle, err := Build(ws)
	if err != nil {
		t.Fatal(err)
	}
	rec := DeployRecord{
		RelID: bundle.RelID, AppID: "app-1", Owner: "owner-1",
		Target: "machine", Role: "2b", Version: version,
		BundleDigest: bundle.Digest, SpecDigest: bundle.Manifest.Spec,
		GrantIDs: []string{"grant-1"}, MigState: mig,
	}
	serve := ServeSpec{Service: ServiceName("app-1"), Entry: []string{"studio", "app", "run-release"}, Port: MiniappPort}
	return bundle, rec, serve
}

func TestRolloutHappyPathAndRollback(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	gate := &CallbackGate{}
	gate.Switch(r1.RelID)
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound: time.Second, Gate: gate,
		Inflight: func() int { return 0 },
	})
	if err != nil {
		t.Fatalf("rollout: %v (events=%v)", err, events)
	}
	want := "compat-ok,release-written,verified,ready,stop-intake,inflight-drained,traffic-switched,verified-live"
	if got := strings.Join(events, ","); got != want {
		t.Fatalf("events = %q, want %q", got, want)
	}
	if err := VerifyRelease(ctx, d, "app-1", r2); err != nil {
		t.Fatalf("post-rollout verify: %v", err)
	}
	if gate.Accept(r1.RelID) {
		t.Fatal("old-release callback accepted after switch (fencing broken)")
	}
	if !gate.Accept(r2.RelID) {
		t.Fatal("new-release callback refused after switch")
	}
	// Paired rollback restores v1 wholesale.
	if err := Rollback(ctx, d, r1, serve, gate); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("post-rollback verify: %v", err)
	}
	if !gate.Accept(r1.RelID) || gate.Accept(r2.RelID) {
		t.Fatal("callback gate did not flip back on rollback")
	}
}

func TestRolloutCompatRefusals(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	// Same version, changed bundle.
	b2, r2, _ := rolloutFixture(t, d, "v1", `{"app":{"v":2}}`, 1)
	if _, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}}); err == nil {
		t.Fatal("same-version digest change accepted")
	} else {
		var be *BindError
		if !errors.As(err, &be) || be.Component != "version" {
			t.Fatalf("err = %v, want version BindError", err)
		}
	}
	// Migration-state jump of 2 (window is one step).
	b3, r3, _ := rolloutFixture(t, d, "v2", `{"app":{"v":3}}`, 3)
	if _, err := Rollout(ctx, d, b3, r3, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}}); err == nil {
		t.Fatal("migration jump of 2 accepted")
	} else {
		var be *BindError
		if !errors.As(err, &be) || be.Component != "migration-state" {
			t.Fatalf("err = %v, want migration-state BindError", err)
		}
	}
	// Current untouched by refusals.
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("live release disturbed by refused rollouts: %v", err)
	}
}

func TestRolloutReadinessRefusalBeforeTraffic(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	d.Faults["service"] = true
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}})
	var be *BindError
	if !errors.As(err, &be) || be.Component != "readiness" {
		t.Fatalf("err = %v, want readiness BindError", err)
	}
	// Traffic never switched: v1 still live.
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("live release disturbed by readiness refusal: %v", err)
	}
}

func TestRolloutInflightFencedWithToken(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	gate := &CallbackGate{}
	gate.Switch(r1.RelID)
	// Old-release work admitted through the gate, paused before commit.
	tok, err := gate.Admit(r1.RelID)
	if err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound:   20 * time.Millisecond,
		PollInterval: time.Millisecond,
		Inflight:     func() int { return 1 }, // never drains; token makes fencing provable
		Gate:         gate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(events, ","), "inflight-fenced") {
		t.Fatalf("events = %v, want inflight-fenced", events)
	}
	// The paused old-release operation now tries to commit: fenced.
	if err := gate.Commit(tok); !errors.Is(err, ErrGateFenced) {
		t.Fatalf("stale token commit err = %v, want ErrGateFenced", err)
	}
	if err := VerifyRelease(ctx, d, "app-1", r2); err != nil {
		t.Fatal(err)
	}
}

func TestRolloutInflightUnprovableFailsClosed(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	// Naked inflight count with NO gate tokens: fencing cannot be
	// proven, so rollout must fail closed without switching.
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound:   20 * time.Millisecond,
		PollInterval: time.Millisecond,
		Inflight:     func() int { return 3 },
		Gate:         &CallbackGate{},
	})
	if err == nil {
		t.Fatalf("unprovable fence accepted (events=%v)", events)
	}
	if strings.Contains(strings.Join(events, ","), "inflight-fenced") {
		t.Fatalf("fence claimed without proof: %v", events)
	}
	if verr := VerifyRelease(ctx, d, "app-1", r1); verr != nil {
		t.Fatalf("live release disturbed by refused rollout: %v", verr)
	}
}

// --- P1-b (PR16): current-state read failures must fail closed,
// never masquerade as a first deployment.

type errLinkBackend struct {
	*SpriteDouble
	linkErr error
}

func (b *errLinkBackend) ReadLink(ctx context.Context, link string) (string, error) {
	if b.linkErr != nil {
		return "", b.linkErr
	}
	return b.SpriteDouble.ReadLink(ctx, link)
}

func TestRolloutFailsClosedOnCurrentReadErrors(t *testing.T) {
	ctx := context.Background()
	// (a) Generic ReadLink failure after a valid v1 deployment:
	// rollout must refuse before any write/switch.
	{
		inner := NewSpriteDouble()
		b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		if err := Deploy(ctx, inner, b1, r1, serve, &CallbackGate{}); err != nil {
			t.Fatal(err)
		}
		wrapped := &errLinkBackend{SpriteDouble: inner, linkErr: errors.New("permission denied (injected)")}
		b2, r2, _ := rolloutFixture(t, wrapped, "v2", `{"app":{"v":2}}`, 2)
		_, err := Rollout(ctx, wrapped, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}})
		if err == nil || !strings.Contains(err.Error(), "read current link") {
			t.Fatalf("generic ReadLink failure not surfaced: %v", err)
		}
		if tgt, _ := inner.ReadLink(ctx, currentLinkPath(inner, "app-1")); tgt != "releases/"+r1.RelID {
			t.Fatalf("current link moved after refused rollout: %q", tgt)
		}
	}
	// (b) Dangling link: link exists, record file gone = corrupt.
	{
		inner := NewSpriteDouble()
		b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		if err := Deploy(ctx, inner, b1, r1, serve, &CallbackGate{}); err != nil {
			t.Fatal(err)
		}
		delete(inner.Files, releaseDir(inner, r1.RelID)+"/"+releaseFile)
		b2, r2, _ := rolloutFixture(t, inner, "v2", `{"app":{"v":2}}`, 2)
		if _, err := Rollout(ctx, inner, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}}); err == nil {
			t.Fatal("dangling-link rollout accepted (must fail closed)")
		}
	}
	// (c) Malformed release record.
	{
		inner := NewSpriteDouble()
		b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		if err := Deploy(ctx, inner, b1, r1, serve, &CallbackGate{}); err != nil {
			t.Fatal(err)
		}
		inner.Files[releaseDir(inner, r1.RelID)+"/"+releaseFile] = []byte("not json")
		b2, r2, _ := rolloutFixture(t, inner, "v2", `{"app":{"v":2}}`, 2)
		if _, err := Rollout(ctx, inner, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}}); err == nil {
			t.Fatal("malformed current record accepted")
		}
	}
	// (d) Positively absent current release: first rollout proceeds
	// (no compat gate, no prev) — the ONLY nil-prev path.
	{
		inner := NewSpriteDouble()
		b2, r2, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		events, err := Rollout(ctx, inner, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: &CallbackGate{}})
		if err != nil {
			t.Fatalf("first-deploy rollout failed: %v (events=%v)", err, events)
		}
		if strings.Contains(strings.Join(events, ","), "compat-ok") {
			t.Fatalf("first deploy ran compat gate without prev: %v", events)
		}
	}
}

// --- P1-d gate epoch fencing (deterministic race) ---

func TestCallbackGateEpochFencingAndABA(t *testing.T) {
	g := &CallbackGate{}
	g.Switch("rel-v1")
	tok, err := g.Admit("rel-v1")
	if err != nil {
		t.Fatal(err)
	}
	// Pause the admitted operation, switch the gate, resume:
	// its commit must be fenced by epoch mismatch.
	admitted := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(admitted)
		<-release
		done <- g.Commit(tok)
	}()
	<-admitted
	g.Switch("rel-v2")
	close(release)
	if err := <-done; !errors.Is(err, ErrGateFenced) {
		t.Fatalf("stale-epoch commit err = %v, want ErrGateFenced", err)
	}
	// ABA guard: rolling back to v1 issues a FRESH epoch; the old
	// token (same relID, older epoch) stays fenced forever.
	g.Switch("rel-v1")
	if err := g.Commit(tok); !errors.Is(err, ErrGateFenced) {
		t.Fatalf("ABA resurrection: old token committed after rollback err=%v", err)
	}
	// Fresh token under the rollback epoch commits; double-commit refused.
	tok2, err := g.Admit("rel-v1")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Commit(tok2); err != nil {
		t.Fatalf("fresh token commit: %v", err)
	}
	if err := g.Commit(tok2); !errors.Is(err, ErrGateFenced) {
		t.Fatalf("double commit err = %v, want ErrGateFenced", err)
	}
	// Admit for a non-current release is refused.
	if _, err := g.Admit("rel-v2"); !errors.Is(err, ErrGateFenced) {
		t.Fatalf("admit wrong release err = %v, want ErrGateFenced", err)
	}
	if g.Outstanding() != 0 {
		t.Fatalf("outstanding = %d, want 0", g.Outstanding())
	}
}

func TestRolloutNilGateFailsClosed(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second})
	var be *BindError
	if !errors.As(err, &be) || be.Component != "gate" {
		t.Fatalf("nil-gate rollout err = %v, want gate BindError", err)
	}
	if verr := VerifyRelease(ctx, d, "app-1", r1); verr != nil {
		t.Fatalf("live release disturbed by nil-gate refusal: %v", verr)
	}
}

// failSwapDouble fails the first SymlinkSwap (transient), delegating after.
type failSwapDouble struct {
	*SpriteDouble
	failLeft int
}

func (d *failSwapDouble) SymlinkSwap(ctx context.Context, link, target string) error {
	if d.failLeft > 0 {
		d.failLeft--
		return errors.New("swap unavailable (injected)")
	}
	return d.SpriteDouble.SymlinkSwap(ctx, link, target)
}

// corruptLinkDouble rewrites the link target after every swap.
type corruptLinkDouble struct{ *SpriteDouble }

func (d *corruptLinkDouble) SymlinkSwap(ctx context.Context, link, target string) error {
	if err := d.SpriteDouble.SymlinkSwap(ctx, link, target); err != nil {
		return err
	}
	d.Links[link] = "releases/bogus"
	return nil
}

func TestRolloutSwapFailureRestoresGateAndLink(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	d := &failSwapDouble{SpriteDouble: inner, failLeft: 1}
	gate := &CallbackGate{}
	gate.Switch(r1.RelID)
	tok, err := gate.Admit(r1.RelID)
	if err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err = Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: gate})
	if err == nil {
		t.Fatal("swap failure accepted")
	}
	if errors.Is(err, errDeploymentUnhealthy) {
		t.Fatalf("restorable swap failure mislabeled unhealthy: %v", err)
	}
	if gate.Current() != r1.RelID {
		t.Fatalf("gate not restored: %q", gate.Current())
	}
	if verr := VerifyRelease(ctx, inner, "app-1", r1); verr != nil {
		t.Fatalf("previous release not live after restore: %v", verr)
	}
	// Epoch moved twice (switch + restore): pre-rollout token fenced.
	if err := gate.Commit(tok); !errors.Is(err, ErrGateFenced) {
		t.Fatalf("pre-rollout token commit err = %v, want fenced", err)
	}
}

func TestRolloutUnhealthyWhenRestoreUnverifiable(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, b1, r1, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	d := &corruptLinkDouble{SpriteDouble: inner}
	gate := &CallbackGate{}
	gate.Switch(r1.RelID)
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: gate})
	if !errors.Is(err, errDeploymentUnhealthy) {
		t.Fatalf("err = %v, want errDeploymentUnhealthy (never a false clean rollback)", err)
	}
}

// --- P1-d production-path fencing (Prompt33 final constraints) ---

// parkWriteDouble blocks the first WriteFile under targetRel until
// released, giving a deterministic interleave point BEFORE the
// gated switch.
type parkWriteDouble struct {
	*SpriteDouble
	targetRel string
	parked    chan struct{}
	release   chan struct{}
	once      bool
}

func (d *parkWriteDouble) WriteFile(ctx context.Context, p string, data []byte) error {
	if !d.once && strings.Contains(p, d.targetRel) {
		d.once = true
		close(d.parked)
		<-d.release
	}
	return d.SpriteDouble.WriteFile(ctx, p, data)
}

// TestRolloutConcurrentStaleFencedAtSwitch: R1 parks mid-write
// (epoch captured = e1-era), R2 completes (epoch advances), R1
// resumes and must be FENCED at its switch attempt — never
// overwriting R2's live release.
func TestRolloutConcurrentStaleFencedAtSwitch(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	gate := &CallbackGate{}
	b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, b1, r1, serve, gate); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, inner, "v2", `{"app":{"v":2}}`, 2)
	b3, r3, _ := rolloutFixture(t, inner, "v3", `{"app":{"v":3}}`, 2)
	parked := &parkWriteDouble{SpriteDouble: inner, targetRel: r2.RelID, parked: make(chan struct{}), release: make(chan struct{})}
	r1Done := make(chan error, 1)
	go func() {
		_, err := Rollout(ctx, parked, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: gate})
		r1Done <- err
	}()
	<-parked.parked // R1 captured epoch, parked before its switch
	// R2 (v3) completes fully while R1 is parked.
	if _, err := Rollout(ctx, inner, b3, r3, serve, RolloutOptions{DrainBound: time.Second, Gate: gate}); err != nil {
		t.Fatalf("R2 rollout: %v", err)
	}
	close(parked.release)
	err := <-r1Done
	if !errors.Is(err, ErrGateFenced) {
		t.Fatalf("stale R1 err = %v, want ErrGateFenced at switch", err)
	}
	if verr := VerifyRelease(ctx, inner, "app-1", r3); verr != nil {
		t.Fatalf("live release disturbed by fenced R1: %v", verr)
	}
	if gate.Current() != r3.RelID {
		t.Fatalf("gate current = %q, want R2 release %q", gate.Current(), r3.RelID)
	}
}

// parkSwapDouble blocks the first SymlinkSwap (inside the gate
// transition critical section) until released.
type parkSwapDouble struct {
	*SpriteDouble
	entered chan struct{}
	release chan struct{}
	once    bool
}

func (d *parkSwapDouble) SymlinkSwap(ctx context.Context, link, target string) error {
	if !d.once {
		d.once = true
		close(d.entered)
		<-d.release
	}
	return d.SpriteDouble.SymlinkSwap(ctx, link, target)
}

// signalWriteDouble signals when a path containing marker is written.
type signalWriteDouble struct {
	*SpriteDouble
	marker string
	wrote  chan struct{}
	once   bool
}

func (d *signalWriteDouble) WriteFile(ctx context.Context, p string, data []byte) error {
	if !d.once && strings.Contains(p, d.marker) {
		d.once = true
		close(d.wrote)
	}
	return d.SpriteDouble.WriteFile(ctx, p, data)
}

// TestRolloutSerializedTransitionNoInterleave: R1 parks INSIDE its
// swap (holding the transition lock, gate already switched).
// R2 must serialize behind it — never interleave — and then
// verify+switch cleanly on top. Final state: exactly one live
// release (R2's), gate and link agreeing.
func TestRolloutSerializedTransitionNoInterleave(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	gate := &CallbackGate{}
	b1, r1, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, b1, r1, serve, gate); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, inner, "v2", `{"app":{"v":2}}`, 2)
	b3, r3, _ := rolloutFixture(t, inner, "v3", `{"app":{"v":3}}`, 2)
	parkedSwap := &parkSwapDouble{SpriteDouble: inner, entered: make(chan struct{}), release: make(chan struct{})}
	r1Done := make(chan error, 1)
	go func() {
		_, err := Rollout(ctx, parkedSwap, b2, r2, serve, RolloutOptions{DrainBound: time.Second, Gate: gate})
		r1Done <- err
	}()
	<-parkedSwap.entered // R1 holds transition lock, parked in swap
	// R2 starts now: writes its tree (signal) then blocks on the
	// transition lock — it must NOT switch concurrently.
	sig := &signalWriteDouble{SpriteDouble: inner, marker: r3.RelID, wrote: make(chan struct{})}
	r2Done := make(chan error, 1)
	go func() {
		_, err := Rollout(ctx, sig, b3, r3, serve, RolloutOptions{DrainBound: time.Second, Gate: gate})
		r2Done <- err
	}()
	<-sig.wrote // R2 progressed to writing its tree; switch still serialized behind R1
	close(parkedSwap.release)
	if err := <-r1Done; err != nil {
		t.Fatalf("R1 rollout: %v", err)
	}
	if err := <-r2Done; err != nil {
		t.Fatalf("R2 rollout: %v", err)
	}
	if gate.Current() != r3.RelID {
		t.Fatalf("gate current = %q, want R2 release", gate.Current())
	}
	if verr := VerifyRelease(ctx, inner, "app-1", r3); verr != nil {
		t.Fatalf("final live release not R2: %v", verr)
	}
}

func TestDeployNilGateRefusedBeforeActivation(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	ws := writeWorkspace(t, map[string]string{"miniappspec.json": `{"app":{}}`})
	bundle, err := Build(ws)
	if err != nil {
		t.Fatal(err)
	}
	rec := DeployRecord{RelID: bundle.RelID, AppID: "app-1", Target: "machine", BundleDigest: bundle.Digest, SpecDigest: bundle.Manifest.Spec}
	err = Deploy(ctx, d, bundle, rec, ServeSpec{Service: ServiceName("app-1")}, nil)
	var be *BindError
	if !errors.As(err, &be) || be.Component != "gate" {
		t.Fatalf("nil-gate deploy err = %v, want gate BindError", err)
	}
	if _, err := d.ReadLink(ctx, currentLinkPath(d, "app-1")); err == nil {
		t.Fatal("nil-gate deploy activated a live symlink")
	}
	// Rollback likewise refuses nil gate.
	if err := Rollback(ctx, d, rec, ServeSpec{}, nil); !errors.As(err, &be) || be.Component != "gate" {
		t.Fatalf("nil-gate rollback err = %v, want gate BindError", err)
	}
}
