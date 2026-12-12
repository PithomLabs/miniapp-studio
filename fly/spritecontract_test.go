package fly

// G4-02 Sprite contract tests (fakes): trust-boundary naming,
// cold/warm turn lifecycle, statelessness residue detection with
// cache allowance, replacement fencing, idle sleep/wake, and the
// Exec-based file lister.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func testSpriteRuntime(lister FileLister) (*SpriteRuntime, *Lifecycle) {
	rt, lc, _ := testSpriteRuntimeProv(lister)
	return rt, lc
}

func testSpriteRuntimeProv(lister FileLister) (*SpriteRuntime, *Lifecycle, *FakeLifecycleProvider) {
	prov := NewFakeLifecycleProvider()
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	return NewSpriteRuntime(lc, prov, lister, nil), lc, prov
}

func testTurnAuth() TurnAuth {
	return TurnAuth{Approver: "tester", Reference: "ref-1", ExpiresAt: time.Now().Add(time.Hour)}
}

func TestSpriteSpecValidationAndBoundary(t *testing.T) {
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}
	a := SpriteSpec{App: "demo", Tenant: "a"}
	b := SpriteSpec{App: "demo", Tenant: "b"}
	if a.SpriteName() == b.SpriteName() {
		t.Fatal("distinct tenants collide to one sprite (trust boundary broken)")
	}
	if a.SpriteName() != a.SpriteName() {
		t.Fatal("sprite name unstable")
	}
	bad := []SpriteSpec{
		{Tenant: "t"},
		{App: "x"},
		{App: "x", Tenant: "t", CacheDir: "relative/cache"},
		{App: "x", Tenant: "t", Labels: map[string]string{"api_token": "v"}},
	}
	for i, s := range bad {
		if err := s.Validate(); err == nil {
			t.Fatalf("case %d accepted, want rejection", i)
		}
	}
}

type memLister struct{ files map[string]bool }

func (m *memLister) list(_ context.Context, _ string) ([]string, error) {
	out := make([]string, 0, len(m.files))
	for f := range m.files {
		out = append(out, f)
	}
	return out, nil
}

func TestRunTurnColdWarmStatelessAndCache(t *testing.T) {
	ml := &memLister{files: map[string]bool{"/home/a.txt": true}}
	rt, lc := testSpriteRuntime(ml.list)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	var sawState LifecycleState
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, sprite string, gen uint64) error {
		sawState = lc.State(sprite)
		if gen == 0 {
			t.Error("generation 0 inside turn")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if sawState != StateConnected {
		t.Fatalf("state during turn = %s, want connected", sawState)
	}
	if st := lc.State(spec.SpriteName()); st != StateAwake {
		t.Fatalf("state after turn = %s, want awake (disconnected)", st)
	}
	// Warm turn + cache-dir write is allowed residue.
	err = rt.RunTurn(ctx, spec, auth, func(_ context.Context, sprite string, gen uint64) error {
		ml.files["/tmp/studio-cache/blob"] = true
		return nil
	})
	if err != nil {
		t.Fatalf("cache-dir residue rejected: %v", err)
	}
}

func TestRunTurnResidueFailsAndReplaces(t *testing.T) {
	ml := &memLister{files: map[string]bool{}}
	rt, lc := testSpriteRuntime(ml.list)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	var genBefore uint64
	_ = rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, gen uint64) error {
		genBefore = gen
		return nil
	})
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/home/evil.txt"] = true
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "residue") {
		t.Fatalf("residue turn err = %v, want residue failure", err)
	}
	// Replacement bumped generation and reprovisions awake.
	sprite := spec.SpriteName()
	if st := lc.State(sprite); st != StateAwake {
		t.Fatalf("state after residue replacement = %s, want awake", st)
	}
	var genAfter uint64
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, gen uint64) error {
		genAfter = gen
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if genAfter <= genBefore {
		t.Fatalf("generation not bumped by replacement: before=%d after=%d", genBefore, genAfter)
	}
}

func TestRunTurnFencedByReplace(t *testing.T) {
	rt, _ := testSpriteRuntime(nil)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		return rt.Replace(ctx, spec, auth)
	})
	if err == nil || !strings.Contains(err.Error(), "fenced") {
		t.Fatalf("mid-turn replace err = %v, want stale-generation fence", err)
	}
}

func TestSweepIdleSleepsAndWakeOnTurn(t *testing.T) {
	rt, lc := testSpriteRuntime(nil)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a", IdleTimeout: time.Nanosecond}
	auth := testTurnAuth()
	ctx := context.Background()
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := rt.SweepIdle(ctx, []SpriteSpec{spec}, auth); err != nil {
		t.Fatal(err)
	}
	if st := lc.State(spec.SpriteName()); st != StateAsleep {
		t.Fatalf("state after idle sweep = %s, want asleep", st)
	}
	var sawState LifecycleState
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, sprite string, _ uint64) error {
		sawState = lc.State(sprite)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if sawState != StateConnected {
		t.Fatalf("wake-on-turn state = %s, want connected", sawState)
	}
}

func TestExecFileListerParsesOutput(t *testing.T) {
	mgr := &FakeSpriteManager{
		Sprites:     map[string]Sprite{"spr-x": {ID: "spr-x"}},
		ExecOutputs: map[string]ExecResult{},
	}
	key := "spr-x\x00ls\x00-1R\x00/home"
	mgr.ExecOutputs[key] = ExecResult{Stdout: "/home:\na.txt\n\n/home/sub:\nb.txt\n"}
	list := ExecFileLister(mgr)
	files, err := list(context.Background(), "spr-x")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0] != "/home/a.txt" || files[1] != "/home/sub/b.txt" {
		t.Fatalf("files = %v, want [/home/a.txt /home/sub/b.txt] (header-parsed full paths)", files)
	}
}

// --- OBS-B regressions (Prompt26): failed/cancelled turns must
// still be inspected; residue fences + replaces; all errors preserved.

var errTurnSentinel = errors.New("turn sentinel failure")

func TestRunTurnResidueOnErrorTurnFencedAndPreserved(t *testing.T) {
	ml := &memLister{files: map[string]bool{"/home/a.txt": true}}
	rt, _ := testSpriteRuntime(ml.list)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	var genBefore uint64
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, gen uint64) error {
		genBefore = gen
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/home/evil.txt"] = true // residue written BEFORE the error
		return errTurnSentinel
	})
	if !errors.Is(err, errTurnSentinel) {
		t.Fatalf("joined err missing turn sentinel: %v", err)
	}
	if !strings.Contains(err.Error(), "residue") {
		t.Fatalf("joined err missing residue: %v", err)
	}
	// Replacement happened: generation bumped for the next turn.
	ml.files = map[string]bool{"/home/a.txt": true} // fresh sprite FS after replacement
	var genAfter uint64
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, gen uint64) error {
		genAfter = gen
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if genAfter <= genBefore {
		t.Fatalf("generation not bumped after failed-turn residue: before=%d after=%d", genBefore, genAfter)
	}
}

func TestRunTurnResidueOnCancelledTurnInspected(t *testing.T) {
	ml := &memLister{files: map[string]bool{}}
	rt, _ := testSpriteRuntime(ml.list)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx, cancel := context.WithCancel(context.Background())
	err := rt.RunTurn(ctx, spec, auth, func(c context.Context, _ string, _ uint64) error {
		ml.files["/home/evil.txt"] = true
		cancel()
		return c.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("joined err missing cancellation: %v", err)
	}
	if !strings.Contains(err.Error(), "residue") {
		t.Fatalf("cancelled turn residue not detected (inspection skipped?): %v", err)
	}
}

func TestRunTurnResidueReplacementFailurePreservesAll(t *testing.T) {
	ml := &memLister{files: map[string]bool{}}
	rt, _, prov := testSpriteRuntimeProv(ml.list)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error { return nil }); err != nil {
		t.Fatal(err)
	}
	prov.Fail["Destroy"] = errors.New("destroy boom")
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/home/evil.txt"] = true
		return errTurnSentinel
	})
	if !errors.Is(err, errTurnSentinel) {
		t.Fatalf("joined err missing turn sentinel: %v", err)
	}
	if !strings.Contains(err.Error(), "residue") || !strings.Contains(err.Error(), "destroy boom") {
		t.Fatalf("joined err missing residue/destroy failure: %v", err)
	}
}

// --- Prompt26 symlink confinement: a symlink inside the permitted
// cache dir pointing OUTSIDE it, written through during the turn,
// must be detected by RESOLUTION (lexical check passes) and
// trigger fencing/replacement. Resolver failure also fails closed.

func TestRunTurnSymlinkEscapeDetected(t *testing.T) {
	ml := &memLister{files: map[string]bool{"/home/a.txt": true}}
	resolver := func(_ context.Context, _ string, p string) (string, error) {
		if p == "/tmp/studio-cache/link" {
			return "/etc/evil-target", nil // symlink target escapes cache
		}
		return p, nil
	}
	prov := NewFakeLifecycleProvider()
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	rt := NewSpriteRuntime(lc, prov, ml.list, resolver)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	err := rt.RunTurn(context.Background(), spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/tmp/studio-cache/link"] = true // lexically inside cache!
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "residue") {
		t.Fatalf("symlink escape not detected: %v", err)
	}
}

func TestRunTurnSymlinkInsideCacheAllowedAndResolverFailureClosed(t *testing.T) {
	ml := &memLister{files: map[string]bool{}}
	prov := NewFakeLifecycleProvider()
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	resolver := func(_ context.Context, _ string, p string) (string, error) {
		if strings.Contains(p, "broken") {
			return "", errors.New("readlink failed")
		}
		return "/tmp/studio-cache/real", nil // resolved inside cache
	}
	rt := NewSpriteRuntime(lc, prov, ml.list, resolver)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	auth := testTurnAuth()
	ctx := context.Background()
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/tmp/studio-cache/link"] = true
		return nil
	}); err != nil {
		t.Fatalf("inside-cache symlink rejected: %v", err)
	}
	// Unresolvable new path fails closed as residue.
	err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error {
		ml.files["/tmp/studio-cache/broken"] = true
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "residue") {
		t.Fatalf("unresolvable new path not failed-closed: %v", err)
	}
}

func TestExecLinkResolverParses(t *testing.T) {
	mgr := &FakeSpriteManager{
		Sprites:     map[string]Sprite{"spr-x": {ID: "spr-x"}},
		ExecOutputs: map[string]ExecResult{},
	}
	key := "spr-x\x00readlink\x00-f\x00/tmp/studio-cache/link"
	mgr.ExecOutputs[key] = ExecResult{Stdout: "/resolved/target\n"}
	resolve := ExecLinkResolver(mgr)
	out, err := resolve(context.Background(), "spr-x", "/tmp/studio-cache/link")
	if err != nil || out != "/resolved/target" {
		t.Fatalf("resolve = %q err=%v", out, err)
	}
	if _, err := resolve(context.Background(), "spr-x", "/tmp/studio-cache/missing"); err == nil {
		t.Fatal("empty readlink output accepted (must fail closed)")
	}
}

// --- Prompt27 hardening: resolver output contract. Relative,
// empty, or unclean resolver results are invalid output and must
// fail closed as residue — never normalized into the cache.

func TestValidResolvedPathContract(t *testing.T) {
	good := []string{"/tmp/studio-cache/z", "/etc/passwd", "/a"}
	for _, p := range good {
		if !validResolvedPath(p) {
			t.Fatalf("validResolvedPath(%q) = false, want true", p)
		}
	}
	bad := []string{"", "relative/path", "../../tmp/studio-cache/z", "/tmp/studio-cache/./z", "/tmp//x", "tmp/studio-cache/z"}
	for _, p := range bad {
		if validResolvedPath(p) {
			t.Fatalf("validResolvedPath(%q) = true, want false", p)
		}
	}
}

func TestRunTurnRelativeResolverOutputRejected(t *testing.T) {
	cases := []struct {
		name     string
		resolved string
	}{
		{"relative escaping then folding", "../../tmp/studio-cache/z"},
		{"relative plain", "tmp/studio-cache/z"},
		{"empty", ""},
		{"unclean dot segment", "/tmp/studio-cache/./z"},
		{"unclean double slash", "/tmp//studio-cache/z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ml := &memLister{files: map[string]bool{}}
			prov := NewFakeLifecycleProvider()
			lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
			resolver := func(_ context.Context, _ string, _ string) (string, error) {
				return tc.resolved, nil
			}
			rt := NewSpriteRuntime(lc, prov, ml.list, resolver)
			spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
			err := rt.RunTurn(context.Background(), spec, testTurnAuth(), func(_ context.Context, _ string, _ uint64) error {
				ml.files["/tmp/studio-cache/link"] = true
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), "residue") {
				t.Fatalf("resolved %q accepted (err=%v), want residue rejection", tc.resolved, err)
			}
		})
	}
}

func TestRunTurnSymlinkChainEscape(t *testing.T) {
	// link -> hop -> /etc/final: resolver returns the FINAL target
	// (readlink -f semantics); chain must not launder the escape.
	ml := &memLister{files: map[string]bool{}}
	prov := NewFakeLifecycleProvider()
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	resolver := func(_ context.Context, _ string, p string) (string, error) {
		if p == "/tmp/studio-cache/link" {
			return "/etc/final", nil
		}
		return p, nil
	}
	rt := NewSpriteRuntime(lc, prov, ml.list, resolver)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a"}
	err := rt.RunTurn(context.Background(), spec, testTurnAuth(), func(_ context.Context, _ string, _ uint64) error {
		ml.files["/tmp/studio-cache/link"] = true
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "residue") {
		t.Fatalf("symlink chain escape not detected: %v", err)
	}
}
