package deploy

// G4-04 binding audit + first-boot verify tests: happy path on
// SpriteDouble and LocalBackend, then one tamper per identity
// component (target, app, role, version, grants, spec, digest,
// service, boot-identity) proving named refusal.

import (
	"context"
	"errors"
	"path"
	"strings"
	"testing"
)

func deployFixture(t *testing.T, b Releaser) (*Bundle, DeployRecord) {
	t.Helper()
	ws := writeWorkspace(t, map[string]string{"miniappspec.json": `{"app":{}}`})
	bundle, err := Build(ws)
	if err != nil {
		t.Fatal(err)
	}
	rec := DeployRecord{
		RelID: bundle.RelID, AppID: "app-1", Owner: "owner-1",
		Target: "machine", Role: "2b", Version: "v1",
		BundleDigest: bundle.Digest, SpecDigest: bundle.Manifest.Spec,
		GrantIDs: []string{"grant-1"},
	}
	serve := ServeSpec{Service: ServiceName("app-1"), Entry: []string{"studio", "app", "run-release"}, Port: MiniappPort}
	if err := Deploy(context.Background(), b, bundle, rec, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	return bundle, rec
}

func wantComponent(t *testing.T, err error, comp string) {
	t.Helper()
	var be *BindError
	if !errors.As(err, &be) {
		t.Fatalf("err = %v, want *BindError{%s}", err, comp)
	}
	if be.Component != comp {
		t.Fatalf("component = %q, want %q (err=%v)", be.Component, comp, err)
	}
}

func TestDeployVerifyHappyPaths(t *testing.T) {
	ctx := context.Background()
	// SpriteDouble.
	d := NewSpriteDouble()
	_, rec := deployFixture(t, d)
	if err := VerifyRelease(ctx, d, "app-1", rec); err != nil {
		t.Fatalf("VerifyRelease(double): %v", err)
	}
	if err := FirstBootVerify(ctx, d, "app-1", rec); err != nil {
		t.Fatalf("FirstBootVerify(double): %v", err)
	}
	// LocalBackend (real FS rehearsal).
	lb := NewLocalBackend(t.TempDir())
	_, rec2 := deployFixture(t, lb)
	if err := VerifyRelease(ctx, lb, "app-1", rec2); err != nil {
		t.Fatalf("VerifyRelease(local): %v", err)
	}
	if err := FirstBootVerify(ctx, lb, "app-1", rec2); err != nil {
		t.Fatalf("FirstBootVerify(local): %v", err)
	}
}

func TestVerifyReleasePerComponentRefusals(t *testing.T) {
	ctx := context.Background()
	setup := func() (*SpriteDouble, *Bundle, DeployRecord) {
		d := NewSpriteDouble()
		bundle, rec := deployFixture(t, d)
		return d, bundle, rec
	}
	// target: current link moved.
	{
		d, _, rec := setup()
		_ = d.SymlinkSwap(ctx, currentLinkPath(d, "app-1"), "releases/nope")
		wantComponent(t, VerifyRelease(ctx, d, "app-1", rec), "target")
	}
	// app.
	{
		d, _, rec := setup()
		w := rec
		w.AppID = "app-2"
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "app")
	}
	// role.
	{
		d, _, rec := setup()
		w := rec
		w.Role = "2a"
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "role")
	}
	// version.
	{
		d, _, rec := setup()
		w := rec
		w.Version = "v2"
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "version")
	}
	// grants.
	{
		d, _, rec := setup()
		w := rec
		w.GrantIDs = []string{"grant-2"}
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "grants")
	}
	// spec digest.
	{
		d, _, rec := setup()
		w := rec
		w.SpecDigest = "0000000000000000000000000000000000000000000000000000000000000000"
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "spec")
	}
	// digest: tamper deployed file bytes after deploy.
	{
		d, bundle, rec := setup()
		p := path.Join(releaseDir(d, bundle.RelID), "miniappspec.json")
		d.Files[p] = []byte(`{"app":{"tampered":true}}`)
		wantComponent(t, VerifyRelease(ctx, d, "app-1", rec), "digest")
	}
}

func TestFirstBootVerifyRefusals(t *testing.T) {
	ctx := context.Background()
	// service not running (double fault).
	{
		d := NewSpriteDouble()
		d.Faults["service"] = true
		_, rec := deployFixture(t, d)
		wantComponent(t, FirstBootVerify(ctx, d, "app-1", rec), "service")
	}
	// boot identity unreadable through current link (health fault)
	// while direct release audit still passes.
	{
		d := NewSpriteDouble()
		_, rec := deployFixture(t, d)
		d.Faults["health"] = true
		if err := VerifyRelease(ctx, d, "app-1", rec); err != nil {
			t.Fatalf("direct audit should pass under health fault: %v", err)
		}
		wantComponent(t, FirstBootVerify(ctx, d, "app-1", rec), "boot-identity")
	}
}

func TestDeployRejectsMismatchedRecordUpfront(t *testing.T) {
	d := NewSpriteDouble()
	ws := writeWorkspace(t, map[string]string{"miniappspec.json": `{"app":{}}`})
	bundle, err := Build(ws)
	if err != nil {
		t.Fatal(err)
	}
	rec := DeployRecord{RelID: "bogus", AppID: "app-1", BundleDigest: bundle.Digest}
	err = Deploy(context.Background(), d, bundle, rec, ServeSpec{Service: ServiceName("app-1")}, &CallbackGate{})
	wantComponent(t, err, "target")
}

// P1-a (PR16): target tamper alone must refuse even when every
// other identity field matches.
func TestVerifyReleaseTargetTamperRefused(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	_, rec := deployFixture(t, d)
	w := rec
	w.Target = "sprite" // deployed record says "machine"
	wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "target")
	// And the reverse direction: record on disk tampered.
	d2 := NewSpriteDouble()
	bundle, rec2 := deployFixture(t, d2)
	raw := d2.Files[releaseDir(d2, bundle.RelID)+"/"+releaseFile]
	tampered := strings.Replace(string(raw), `"target":"machine"`, `"target":"sprite"`, 1)
	if tampered == string(raw) {
		t.Fatal("target tamper did not apply")
	}
	d2.Files[releaseDir(d2, bundle.RelID)+"/"+releaseFile] = []byte(tampered)
	wantComponent(t, VerifyRelease(ctx, d2, "app-1", rec2), "target")
}

// P1-a (Prompt33): empty/whitespace/unknown targets are refused
// on EITHER side — including the both-empty degenerate case the
// Prompt34 review found. No normalization into validity.
func TestVerifyReleaseTargetVocabularyRefusals(t *testing.T) {
	ctx := context.Background()
	setupTampered := func(target string) (*SpriteDouble, *Bundle, DeployRecord) {
		d := NewSpriteDouble()
		bundle, rec := deployFixture(t, d)
		p := releaseDir(d, bundle.RelID) + "/" + releaseFile
		raw := strings.Replace(string(d.Files[p]), `"target":"machine"`, `"target":"`+target+`"`, 1)
		d.Files[p] = []byte(raw)
		return d, bundle, rec
	}
	// Both-empty: stored "" and want "" must refuse (was accepted).
	{
		d, _, rec := setupTampered("")
		w := rec
		w.Target = ""
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "target")
	}
	// Want-empty only.
	{
		d, _, rec := setupTampered("machine")
		w := rec
		w.Target = ""
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "target")
	}
	// Stored whitespace-only.
	{
		d, _, rec := setupTampered("  ")
		wantComponent(t, VerifyRelease(ctx, d, "app-1", rec), "target")
	}
	// Unknown vocabulary on stored side.
	{
		d, _, rec := setupTampered("kubernetes")
		wantComponent(t, VerifyRelease(ctx, d, "app-1", rec), "target")
	}
	// Unknown vocabulary on want side (stored valid).
	{
		d, _, rec := setupTampered("machine")
		w := rec
		w.Target = "Machine" // noncanonical casing is not normalized
		wantComponent(t, VerifyRelease(ctx, d, "app-1", w), "target")
	}
	// Deploy itself refuses an invalid record target up front.
	{
		d := NewSpriteDouble()
		ws := writeWorkspace(t, map[string]string{"miniappspec.json": `{"app":{}}`})
		bundle, err := Build(ws)
		if err != nil {
			t.Fatal(err)
		}
		rec := DeployRecord{RelID: bundle.RelID, AppID: "app-1", Target: "", BundleDigest: bundle.Digest}
		err = Deploy(ctx, d, bundle, rec, ServeSpec{Service: ServiceName("app-1")}, &CallbackGate{})
		wantComponent(t, err, "target")
	}
}
