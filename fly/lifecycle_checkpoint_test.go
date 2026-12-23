package fly

// GG-24-1 contract tests: checkpoint/restore/fork are gated transitions on
// the existing lifecycle controller; providers that cannot attest isolation
// are refused BEFORE any effect, and a failed post-effect attestation never
// yields a success receipt.

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var checkpointTime = time.Date(2026, time.December, 22, 12, 0, 0, 0, time.UTC)

type checkpointClock struct{ at time.Time }

func (c checkpointClock) Now() time.Time { return c.at }

var checkpointRefSeq int

func checkpointDecision(tr Transition, sprite string) *AuthDecision {
	checkpointRefSeq++
	return &AuthDecision{Approver: "owner", Reference: fmt.Sprintf("apr-cp-%d", checkpointRefSeq),
		Transition: tr, Tenant: "ten-cp", Sprite: sprite, ExpiresAt: checkpointTime.Add(time.Hour)}
}

func checkpointRig(t *testing.T) (*Lifecycle, *MemoryRecorder, *FakeLifecycleProvider) {
	t.Helper()
	p := NewFakeLifecycleProvider()
	rec := &MemoryRecorder{}
	lc := NewLifecycle(p, DecisionAuthorizer{}, rec, checkpointClock{at: checkpointTime})
	if _, err := lc.Provision(context.Background(), "src", "prov-1",
		checkpointDecision(TransitionProvision, "src"), SpriteOptions{}); err != nil {
		t.Fatal(err)
	}
	return lc, rec, p
}

// powerOnly exposes exactly the base provider surface (no checkpoint,
// fork or isolation capabilities).
type powerOnly struct{ LifecycleProvider }

// checkpointOnly adds checkpointing but not isolation attestation.
type checkpointOnly struct {
	LifecycleProvider
	CheckpointProvider
}

func mustRefusal(t *testing.T, err error, reason string) {
	t.Helper()
	var rej *RefusalError
	if !errors.As(err, &rej) {
		t.Fatalf("err = %v (%T), want *RefusalError", err, err)
	}
	if rej.Reason != reason {
		t.Fatalf("reason = %q, want %q (detail %q)", rej.Reason, reason, rej.Detail)
	}
}

func TestCheckpointReplayAndReceipt(t *testing.T) {
	ctx := context.Background()
	lc, rec, p := checkpointRig(t)
	r1, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "before upgrade")
	if err != nil {
		t.Fatal(err)
	}
	if r1.Checkpoint == "" || r1.From != StateAwake || r1.To != StateAwake || r1.Transition != TransitionCheckpoint {
		t.Fatalf("receipt = %+v", r1)
	}
	// Replay: same key, same receipt, no second provider effect.
	r2, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "before upgrade")
	if err != nil {
		t.Fatal(err)
	}
	if r2 != r1 {
		t.Fatalf("replay receipt = %+v, want %+v", r2, r1)
	}
	if got := p.CallCount("CreateCheckpoint"); got != 1 {
		t.Fatalf("CreateCheckpoint calls = %d, want 1 (replay must not re-effect)", got)
	}
	// A fresh key is a fresh intention.
	r3, err := lc.Checkpoint(ctx, "src", "cp-2", checkpointDecision(TransitionCheckpoint, "src"), "second")
	if err != nil || r3.Checkpoint == r1.Checkpoint {
		t.Fatalf("second checkpoint = %+v, %v", r3, err)
	}
	if got := len(rec.All()); got != 3 { // provision + two checkpoints
		t.Fatalf("receipts = %d, want 3", got)
	}
}

func TestCheckpointRequiresAwakeAndAuthorization(t *testing.T) {
	ctx := context.Background()
	lc, _, _ := checkpointRig(t)
	if _, err := lc.Checkpoint(ctx, "src", "cp-a", nil, ""); err == nil {
		t.Fatal("checkpoint without an authorization decision executed")
	}
	if _, err := lc.Sleep(ctx, "src", "sl-1", checkpointDecision(TransitionSleep, "src")); err != nil {
		t.Fatal(err)
	}
	_, err := lc.Checkpoint(ctx, "src", "cp-b", checkpointDecision(TransitionCheckpoint, "src"), "")
	mustRefusal(t, err, ReasonIllegalTransition)
}

func TestCheckpointUnsupported(t *testing.T) {
	ctx := context.Background()
	p := NewFakeLifecycleProvider()
	lc := NewLifecycle(powerOnly{p}, DecisionAuthorizer{}, &MemoryRecorder{}, checkpointClock{at: checkpointTime})
	if _, err := lc.Provision(ctx, "src", "prov-1", checkpointDecision(TransitionProvision, "src"), SpriteOptions{}); err != nil {
		t.Fatal(err)
	}
	_, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	var ue *UnsupportedError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want *UnsupportedError", err, err)
	}
	if p.CallCount("CreateCheckpoint") != 0 {
		t.Fatal("unsupported provider was called")
	}
}

func TestRestoreAttestsIsolation(t *testing.T) {
	ctx := context.Background()
	lc, _, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	if r.Checkpoint != cp.Checkpoint || r.Transition != TransitionRestore {
		t.Fatalf("receipt = %+v", r)
	}
	if p.CallCount("RestoreCheckpoint") != 1 || p.CallCount("VerifyIsolation") != 1 {
		t.Fatalf("restore=%d verify=%d, want 1/1", p.CallCount("RestoreCheckpoint"), p.CallCount("VerifyIsolation"))
	}
	// Replay must not restore or re-verify.
	if _, err := lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint); err != nil {
		t.Fatal(err)
	}
	if p.CallCount("RestoreCheckpoint") != 1 {
		t.Fatal("replayed restore re-ran the effect")
	}
}

func TestRestoreRefusesWithoutIsolationVerifierBeforeEffect(t *testing.T) {
	ctx := context.Background()
	p := NewFakeLifecycleProvider()
	lc := NewLifecycle(checkpointOnly{p, p}, DecisionAuthorizer{}, &MemoryRecorder{}, checkpointClock{at: checkpointTime})
	if _, err := lc.Provision(ctx, "src", "prov-1", checkpointDecision(TransitionProvision, "src"), SpriteOptions{}); err != nil {
		t.Fatal(err)
	}
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint)
	var ue *UnsupportedError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want *UnsupportedError", err, err)
	}
	if p.CallCount("RestoreCheckpoint") != 0 {
		t.Fatal("restore ran without an isolation attestation capability")
	}
}

func TestRestoreIsolationFailureNeverReportsSuccess(t *testing.T) {
	ctx := context.Background()
	lc, rec, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	before := len(rec.All())
	p.Fail["VerifyIsolation"] = errors.New("credential file inherited")
	r, err := lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint)
	if err == nil {
		t.Fatal("restore with a failed attestation reported success")
	}
	mustRefusal(t, err, ReasonIsolationUnverified)
	if r != (LifecycleReceipt{}) {
		t.Fatalf("receipt = %+v, want zero", r)
	}
	if p.CallCount("RestoreCheckpoint") != 1 {
		t.Fatal("restore effect did not run (test premise)")
	}
	if len(rec.All()) != before {
		t.Fatal("a success receipt was recorded for an unattested restore")
	}
}

func TestForkCreatesTargetAndIsReplayable(t *testing.T) {
	ctx := context.Background()
	lc, _, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	if r.Sprite != "dst" || r.Source != "src" || r.Checkpoint != cp.Checkpoint || r.From != StateAbsent || r.To != StateAwake {
		t.Fatalf("receipt = %+v", r)
	}
	if lc.State("dst") != StateAwake || lc.State("src") != StateAwake {
		t.Fatal("fork must create the target and leave the source intact")
	}
	if r2, err := lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint); err != nil || r2 != r {
		t.Fatalf("replay = %+v, %v", r2, err)
	}
	if p.CallCount("ForkSprite") != 1 {
		t.Fatalf("ForkSprite calls = %d, want 1", p.CallCount("ForkSprite"))
	}
	// A second fork onto the now-existing target is an illegal transition.
	_, err = lc.Fork(ctx, "src", "dst", "fk-2", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	mustRefusal(t, err, ReasonIllegalTransition)
}

func TestForkValidations(t *testing.T) {
	ctx := context.Background()
	lc, _, _ := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	// Decision scoped to the source does not authorize creating the target.
	_, err = lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "src"), cp.Checkpoint)
	mustRefusal(t, err, ReasonAuthSpriteMismatch)
	// Same sprite twice is not a fork.
	_, err = lc.Fork(ctx, "src", "src", "fk-2", checkpointDecision(TransitionFork, "src"), cp.Checkpoint)
	mustRefusal(t, err, ReasonSpriteMissing)
	// Missing checkpoint id.
	_, err = lc.Fork(ctx, "src", "dst", "fk-3", checkpointDecision(TransitionFork, "dst"), "")
	mustRefusal(t, err, ReasonKeyMissing)
}

func TestForkUnsupported(t *testing.T) {
	ctx := context.Background()
	p := NewFakeLifecycleProvider()
	lc := NewLifecycle(powerOnly{p}, DecisionAuthorizer{}, &MemoryRecorder{}, checkpointClock{at: checkpointTime})
	if _, err := lc.Provision(ctx, "src", "prov-1", checkpointDecision(TransitionProvision, "src"), SpriteOptions{}); err != nil {
		t.Fatal(err)
	}
	_, err := lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), "chk")
	var ue *UnsupportedError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want *UnsupportedError", err, err)
	}
}

// TestForkAttestationFailurePinsIntention covers the review finding that a
// post-effect attestation failure used to leave no replay record, so a retry
// re-ran a non-idempotent fork.
func TestForkAttestationFailurePinsIntention(t *testing.T) {
	ctx := context.Background()
	lc, _, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	p.Fail["VerifyIsolation"] = errors.New("stale credential")
	_, err = lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	mustRefusal(t, err, ReasonIsolationUnverified)
	if lc.State("dst") != StateAwake {
		t.Fatal("unattested fork did not adopt the target (destroy would be impossible)")
	}
	delete(p.Fail, "VerifyIsolation")
	_, err = lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	mustRefusal(t, err, ReasonEffectUnattested)
	if got := p.CallCount("ForkSprite"); got != 1 {
		t.Fatalf("ForkSprite calls = %d, want 1 (a retry must never re-run the effect)", got)
	}
	// Reconcile repairs the cache but never clears the pin: the intention
	// may have changed the provider, so a fresh key is required.
	if _, err := lc.Reconcile(ctx, "dst"); err != nil {
		t.Fatal(err)
	}
	_, err = lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	mustRefusal(t, err, ReasonEffectUnattested)
}

// TestRestoreAttestationFailurePinsIntention is the restore counterpart.
func TestRestoreAttestationFailurePinsIntention(t *testing.T) {
	ctx := context.Background()
	lc, _, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	p.Fail["VerifyIsolation"] = errors.New("stale credential")
	if _, err := lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint); err == nil {
		t.Fatal("unattested restore reported success")
	}
	delete(p.Fail, "VerifyIsolation")
	_, err = lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp.Checkpoint)
	mustRefusal(t, err, ReasonEffectUnattested)
	if got := p.CallCount("RestoreCheckpoint"); got != 1 {
		t.Fatalf("RestoreCheckpoint calls = %d, want 1", got)
	}
}

// TestReplayScopeIncludesCheckpoint covers the review finding that reusing a
// key for a different checkpoint silently returned the old receipt.
func TestReplayScopeIncludesCheckpoint(t *testing.T) {
	ctx := context.Background()
	lc, _, _ := checkpointRig(t)
	cp1, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	cp2, err := lc.Checkpoint(ctx, "src", "cp-2", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp1.Checkpoint); err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp2.Checkpoint); err == nil {
		t.Fatal("same key with a different checkpoint returned the old receipt")
	}
	if _, err := lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp1.Checkpoint); err != nil {
		t.Fatal(err)
	}
	_, err = lc.Restore(ctx, "src", "rs-1", checkpointDecision(TransitionRestore, "src"), cp2.Checkpoint)
	mustRefusal(t, err, ReasonReplayConflict)
}

// TestForkChecksProviderExistence covers the review finding that the target
// check was process-local only.
func TestForkChecksProviderExistence(t *testing.T) {
	ctx := context.Background()
	lc, _, p := checkpointRig(t)
	cp, err := lc.Checkpoint(ctx, "src", "cp-1", checkpointDecision(TransitionCheckpoint, "src"), "")
	if err != nil {
		t.Fatal(err)
	}
	// The provider holds the target; the controller cache has never seen it.
	p.sprites()["dst"] = &fakeLifecycleSprite{awake: true}
	_, err = lc.Fork(ctx, "src", "dst", "fk-1", checkpointDecision(TransitionFork, "dst"), cp.Checkpoint)
	mustRefusal(t, err, ReasonIllegalTransition)
	if got := p.CallCount("ForkSprite"); got != 0 {
		t.Fatalf("ForkSprite calls = %d, want 0", got)
	}
}

// TestLifecycleConstructorRefusesTypedNil pins that a typed-nil provider
// cannot pass NewLifecycle's guard and panic later.
func TestLifecycleConstructorRefusesTypedNil(t *testing.T) {
	var p *FakeLifecycleProvider
	defer func() {
		if recover() == nil {
			t.Fatal("NewLifecycle accepted a typed-nil provider")
		}
	}()
	NewLifecycle(p, DecisionAuthorizer{}, &MemoryRecorder{}, nil)
}

// TestDecisionTenantRequired pins AR-04: an approval with no tenant cannot
// authorize a lifecycle action.
func TestDecisionTenantRequired(t *testing.T) {
	ctx := context.Background()
	lc, _, _ := checkpointRig(t)
	d := checkpointDecision(TransitionCheckpoint, "src")
	d.Tenant = ""
	_, err := lc.Checkpoint(ctx, "src", "cp-1", d, "")
	mustRefusal(t, err, ReasonAuthTenantMissing)
}

// TestCheckpointApprovalIsOneShot pins AR-04: one approval covers one
// checkpoint intention, never two.
func TestCheckpointApprovalIsOneShot(t *testing.T) {
	ctx := context.Background()
	lc, _, _ := checkpointRig(t)
	d := checkpointDecision(TransitionCheckpoint, "src")
	if _, err := lc.Checkpoint(ctx, "src", "cp-1", d, ""); err != nil {
		t.Fatal(err)
	}
	_, err := lc.Checkpoint(ctx, "src", "cp-2", d, "")
	mustRefusal(t, err, ReasonAuthAlreadyUsed)
}

// TestGovernedLifecycleRefusesShapeAuthorizer pins AR-04: the dev/test shape
// validator cannot be the production authorization gate.
func TestGovernedLifecycleRefusesShapeAuthorizer(t *testing.T) {
	p := NewFakeLifecycleProvider()
	if _, err := NewGovernedLifecycle(p, DecisionAuthorizer{}, &MemoryRecorder{}, nil); err == nil {
		t.Fatal("governed lifecycle accepted the shape-only DecisionAuthorizer")
	}
	if _, err := NewGovernedLifecycle(p, recordingAuthorizer{}, &MemoryRecorder{}, nil); err != nil {
		t.Fatalf("governed lifecycle with a real authorizer: %v", err)
	}
}

type recordingAuthorizer struct{}

func (recordingAuthorizer) Authorize(context.Context, AuthRequest) error { return nil }
