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
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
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
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	// Same version, changed bundle.
	b2, r2, _ := rolloutFixture(t, d, "v1", `{"app":{"v":2}}`, 1)
	if _, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second}); err == nil {
		t.Fatal("same-version digest change accepted")
	} else {
		var be *BindError
		if !errors.As(err, &be) || be.Component != "version" {
			t.Fatalf("err = %v, want version BindError", err)
		}
	}
	// Migration-state jump of 2 (window is one step).
	b3, r3, _ := rolloutFixture(t, d, "v2", `{"app":{"v":3}}`, 3)
	if _, err := Rollout(ctx, d, b3, r3, serve, RolloutOptions{DrainBound: time.Second}); err == nil {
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
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	d.Faults["service"] = true
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second})
	var be *BindError
	if !errors.As(err, &be) || be.Component != "readiness" {
		t.Fatalf("err = %v, want readiness BindError", err)
	}
	// Traffic never switched: v1 still live.
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("live release disturbed by readiness refusal: %v", err)
	}
}

func TestRolloutInflightFence(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound:   20 * time.Millisecond,
		PollInterval: time.Millisecond,
		Inflight:     func() int { return 3 }, // never drains
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(events, ",")
	if !strings.Contains(joined, "inflight-fenced") {
		t.Fatalf("events = %q, want inflight-fenced after bound", joined)
	}
	if err := VerifyRelease(ctx, d, "app-1", r2); err != nil {
		t.Fatal(err)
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
		if err := Deploy(ctx, inner, b1, r1, serve); err != nil {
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
		if err := Deploy(ctx, inner, b1, r1, serve); err != nil {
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
		if err := Deploy(ctx, inner, b1, r1, serve); err != nil {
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
