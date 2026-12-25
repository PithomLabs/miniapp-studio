package admit

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func checkFixture(t *testing.T, name string) []Finding {
	t.Helper()
	fs, err := checkFixtureEx(t, name, CheckOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func rules(fs []Finding) map[string]int {
	m := map[string]int{}
	for _, f := range fs {
		m[f.Rule]++
	}
	return m
}

// TestAdmitPassBasic pins the clean fixture: zero findings.
func TestAdmitPassBasic(t *testing.T) {
	if fs := checkFixture(t, "pass-basic"); len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitImports pins denied imports + the escape hatch: the bare
// store import flags; the justified orch import passes.
func TestAdmitImports(t *testing.T) {
	fs := checkFixture(t, "fail-imports")
	if len(fs) != 1 || fs[0].Rule != "imports/denied" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "miniapp-studio/store") {
		t.Fatalf("wrong finding: %v", fs[0])
	}
	if fs[0].Line <= 0 || fs[0].Fix == "" {
		t.Fatalf("finding lacks location/fix: %v", fs[0])
	}
}

// TestAdmitDeterminism pins Class D purity at both layers: the
// time + math/rand imports flag (determinism/import) AND the calls
// flag (determinism) as defense in depth.
func TestAdmitDeterminism(t *testing.T) {
	fs := checkFixture(t, "fail-determinism")
	if len(fs) != 4 {
		t.Fatalf("findings: %v", fs)
	}
	got := rules(fs)
	if got["determinism/import"] != 2 || got["determinism"] != 2 {
		t.Fatalf("rules: %v", got)
	}
	var joined string
	for _, f := range fs {
		joined += f.Message + "|"
	}
	if !strings.Contains(joined, "time.Now") || !strings.Contains(joined, "rand.Intn") {
		t.Fatalf("missing expected findings: %v", fs)
	}
}

// TestAdmitCryptorandUnconditional pins the B4 temporary rule:
// crypto/rand use in Class D fails EVEN WITH a justification comment
// (no escape exists until the Phase 4 boundary).
func TestAdmitCryptorandUnconditional(t *testing.T) {
	fs := checkFixture(t, "fail-cryptorand")
	if len(fs) != 1 || fs[0].Rule != "determinism/cryptorand" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "crand.Read") {
		t.Fatalf("wrong finding: %v", fs[0])
	}
}

// TestAdmitRandMethod pins the method-call evasion close: r.Intn on a
// rand.New value flags (plus the import itself).
func TestAdmitRandMethod(t *testing.T) {
	fs := checkFixture(t, "fail-rand-method")
	got := rules(fs)
	if got["determinism/import"] != 1 || got["determinism"] != 1 || len(fs) != 2 {
		t.Fatalf("findings: %v", fs)
	}
	joined := fs[0].Message + "|" + fs[1].Message
	if !strings.Contains(joined, "r.Intn") {
		t.Fatalf("method call not flagged: %v", fs)
	}
}

// TestAdmitDotImport pins the dot-import evasion close: bare Intn
// through `import . "math/rand"` flags (plus the import itself).
func TestAdmitDotImport(t *testing.T) {
	fs := checkFixture(t, "fail-dotimport")
	got := rules(fs)
	if got["determinism/import"] != 1 || got["determinism"] != 1 || len(fs) != 2 {
		t.Fatalf("findings: %v", fs)
	}
	joined := fs[0].Message + "|" + fs[1].Message
	if !strings.Contains(joined, "dot-imported Intn") {
		t.Fatalf("bare call not flagged: %v", fs)
	}
}

// TestAdmitClassAClean pins D-scoping: identical randomness use in
// Class A stays clean.
func TestAdmitClassAClean(t *testing.T) {
	if fs := checkFixture(t, "pass-classa-rand"); len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestEX04UnsupervisedSpawnDenied pins EX-04's detected leg (G1-06):
// os/exec in Miniapp handler files is refused (transport/denied-
// import), so unsupervised child-process spawn has no Miniapp-side
// path — supervised execution goes through the gateway Supervisor
// (bounded lifetime + group kill + reap). This test names the
// EX-04 binding explicitly so a future transport-rationale edit
// cannot silently drop the supervision enforcement.
func TestEX04UnsupervisedSpawnDenied(t *testing.T) {
	fs := checkFixture(t, "fail-transport-exec")
	found := false
	for _, f := range fs {
		if f.Rule == "transport/denied-import" {
			found = true
		}
	}
	if !found {
		t.Fatalf("os/exec handler import not denied (EX-04 detected leg broken): %v", fs)
	}
}

// TestAdmitTransportMatrix pins the closure-2 transport boundary:
// direct http.Post, net.Dial, exec'd curl, and a third-party HTTP
// client import are all rejected with the rule named.
func TestAdmitTransportMatrix(t *testing.T) {
	for name, want := range map[string]map[string]int{
		"fail-transport-direct": {"transport/denied-import": 1, "transport/direct-construct": 1},
		"fail-transport-dial":   {"transport/denied-import": 1},
		"fail-transport-exec":   {"transport/denied-import": 1},
		"fail-transport-resty":  {"transport/denied-import": 1},
	} {
		fs := checkFixture(t, name)
		got := rules(fs)
		for rule, n := range want {
			if got[rule] != n {
				t.Fatalf("%s: rules %v, want %v (all: %v)", name, got, want, fs)
			}
		}
		total := 0
		for _, n := range want {
			total += n
		}
		if len(fs) != total {
			t.Fatalf("%s: %d findings, want %d: %v", name, len(fs), total, fs)
		}
		for _, f := range fs {
			if !strings.HasPrefix(f.Rule, "transport/") {
				t.Fatalf("%s: non-transport rule leaked: %v", name, f)
			}
		}
	}
}

// TestAdmitTransportJustified pins the benign-use escape: a justified
// net/url import (pure parsing, no I/O) passes.
func TestAdmitTransportJustified(t *testing.T) {
	if fs := checkFixture(t, "pass-transport-justified"); len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestCuratedSDKsEmpty pins the v0 starting state: no SDK is curated
// (curation is a deliberate per-SDK act, never implied).
func TestCuratedSDKsEmpty(t *testing.T) {
	if len(curatedSDKs) != 0 {
		t.Fatalf("production curation non-empty: %v", curatedSDKs)
	}
}

// TestAdmitSDKCurationShape pins the curation mechanism with a
// test-only stub entry: default construction flags, the injected
// form passes. The entry is test-local; production stays empty.
func TestAdmitSDKCurationShape(t *testing.T) {
	old := curatedSDKs
	curatedSDKs = map[string]sdkCuration{
		"fixture.local/stubsdk": {
			ImportPath:   "fixture.local/stubsdk",
			Injector:     "NewClientWithTransport",
			DefaultCtors: []string{"NewClient"},
		},
	}
	t.Cleanup(func() { curatedSDKs = old })
	fs := checkFixture(t, "fail-sdk-default")
	if len(fs) != 1 || fs[0].Rule != "transport/sdk-default" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "NewClientWithTransport") {
		t.Fatalf("finding names no injector: %v", fs[0])
	}
	if fs := checkFixture(t, "pass-sdk-injected"); len(fs) != 0 {
		t.Fatalf("injected form flagged: %v", fs)
	}
}

// TestAdmitCrashTests pins the Class D crash-test gate.
func TestAdmitCrashTests(t *testing.T) {
	fs := checkFixture(t, "fail-crash")
	if len(fs) != 1 || fs[0].Rule != "crash-tests/missing" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitClass pins class-enum enforcement.
func TestAdmitClass(t *testing.T) {
	fs := checkFixture(t, "fail-class")
	if len(fs) != 1 || fs[0].Rule != "manifest/class" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitModulesDenied pins the module allowlist with a fake go
// binary (deterministic, offline): an unlisted module providing a
// closure package is denied. The fake answers -deps -json with the
// evil package (clean imports, so the transitive check stays quiet
// and the denial stands alone).
func TestAdmitModulesDenied(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"echo '{\"ImportPath\":\"github.com/evil/dep\",\"Module\":{\"Path\":\"github.com/evil/dep\"},\"Imports\":[]}'\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := Check(raw, filepath.Join("testdata", "pass-basic"))
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/denied" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "github.com/evil/dep") {
		t.Fatalf("wrong finding: %v", fs[0])
	}
}

// TestAdmitModulesUnverifiable pins fail-closed: a broken toolchain
// blocks admission instead of skipping the check. The single shared
// -deps probe reports unverified exactly once.
func TestAdmitModulesUnverifiable(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho kaput >&2\nexit 3\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := Check(raw, filepath.Join("testdata", "pass-basic"))
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/unverified" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitModuleBoundary pins segment-boundary allow-matching:
// fixture.local/mod covers itself and fixture.local/mod/sub, but
// never fixture.local/mod-evil (pre-fix prefix matching admitted
// the evil twin).
func TestAdmitModuleBoundary(t *testing.T) {
	fs := checkFixture(t, "fail-module-boundary")
	if len(fs) != 1 || fs[0].Rule != "modules/denied" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "fixture.local/mod-evil") {
		t.Fatalf("wrong finding: %v", fs[0])
	}
}

// TestAdmitTransitive pins the allow-listed-module hole close: the
// helper is allow-listed, but its manifest-denied import is flagged
// via the -deps edge (the helper lives outside the workspace scan,
// so only the transitive rule can see it).
func TestAdmitTransitive(t *testing.T) {
	fs := checkFixture(t, "fail-transitive")
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "fixture.local/helper") ||
		!strings.Contains(fs[0].Message, "fixture.local/evilstore") {
		t.Fatalf("finding names no edge: %v", fs[0])
	}
}

// TestT1KernelCompositionAllowed pins A-10: a T1 framework package
// composing with the Kernel (t1/durable imports kernel/receipts) is
// authorized framework wiring, exactly like the existing
// Kernel→Kernel exemption. The fixture encodes the edge in a real
// go list graph, not a mocked path helper.
func TestT1KernelCompositionAllowed(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-t1-kernel-composition", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "pass-t1-kernel-composition", ".stubs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestFakeT1ProvenanceDenied pins F-1: a module that merely CLAIMS the T1
// module path through a local replace must not receive the framework
// composition exemption. The pinned framework root is .trusted; the fake T1
// module resolves under .stubs.
func TestFakeT1ProvenanceDenied(t *testing.T) {
	fs, err := checkFixtureEx(t, "fail-fake-t1-provenance", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "fail-fake-t1-provenance", ".trusted"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("impersonated T1 admitted: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "t1/raw") || !strings.Contains(fs[0].Message, "kernel/pgstore") {
		t.Fatalf("finding names no edge: %v", fs[0])
	}
}

// TestCompositionRequiresFrameworkRoot pins fail-closed: without a pinned
// framework root, no composition exemption is granted even for a genuine T1
// shape.
func TestCompositionRequiresFrameworkRoot(t *testing.T) {
	// Bypass the fixture helper's .stubs default: this test is exactly about
	// an admission call with no identity configured.
	dir := filepath.Join("testdata", "pass-t1-kernel-composition")
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, dir, CheckOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) == 0 {
		t.Fatal("empty FrameworkRoot granted the composition exemption")
	}
}

// TestManifestDenyOverridesComposition pins F-4: an explicit DenyImports entry
// wins over the framework composition exemption.
func TestManifestDenyOverridesComposition(t *testing.T) {
	fs, err := checkFixtureEx(t, "fail-manifest-deny-t1-composition", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "fail-manifest-deny-t1-composition", ".stubs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("manifest deny was overridden by composition: %v", fs)
	}
}

// TestThirdPartyKernelEdgeStillDenied is the negative control for
// A-10: the composition exemption covers framework modules only.
func TestThirdPartyKernelEdgeStillDenied(t *testing.T) {
	fs := checkFixture(t, "fail-thirdparty-kernel-edge")
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "fixture.local/evilmod") ||
		!strings.Contains(fs[0].Message, "kernel/receipts") {
		t.Fatalf("finding names no edge: %v", fs[0])
	}
}

// TestInsideRootT1ImpersonationDenied pins F-1R: a fake T1 module placed
// INSIDE the pinned root but not at the canonical <root>/t1 directory must not
// receive framework privileges. Ancestor membership is not ownership.
func TestInsideRootT1ImpersonationDenied(t *testing.T) {
	fs, err := checkFixtureEx(t, "fail-inside-root-t1-provenance", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "fail-inside-root-t1-provenance", "trusted"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("inside-root impersonator admitted: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "t1/durable") || !strings.Contains(fs[0].Message, "kernel/receipts") {
		t.Fatalf("finding names no edge: %v", fs[0])
	}
}

// TestWorkspaceDivergenceDenied pins F-GW: admission must resolve the same
// workspace configuration the build uses. A go.work that redirects T1 to a
// fake module (while go.mod points at the genuine one) is rejected.
func TestWorkspaceDivergenceDenied(t *testing.T) {
	fs, err := checkFixtureEx(t, "fail-workspace-divergence", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "fail-workspace-divergence", "trusted"),
	})
	if err != nil {
		t.Fatal(err)
	}
	denied := false
	for _, f := range fs {
		if f.Rule == "modules/transitive" && strings.Contains(f.Message, "kernel/pgstore") {
			denied = true
		}
	}
	if !denied {
		t.Fatalf("workspace divergence admitted: %v", fs)
	}
}

// TestTransitiveCompositionMatrix pins both sides of the classifier:
// genuinely framework-owned modules may use their pinned Kernel edges;
// impersonators (path claims, replaces, symlinks, lookalikes), out-of-matrix
// edges, third-party edges and denied non-Kernel imports stay forbidden.
func TestTransitiveCompositionMatrix(t *testing.T) {
	const mainMod = "fixture.local/main"
	root := t.TempDir()
	inside := filepath.Join(root, "t1")
	kernelDir := filepath.Join(root, "kernel")
	runtimeDir := filepath.Join(root, "runtime")
	nestedT1 := filepath.Join(root, "writable", "fake-t1")
	nestedKernel := filepath.Join(root, "writable", "fake-kernel")
	outside := t.TempDir()
	for _, d := range []string{inside, kernelDir, runtimeDir, nestedT1, nestedKernel} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link-t1")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	m := Manifest{DenyImports: []string{"evil.example/store"}}
	mod := func(path, dir string) *listModule { return &listModule{Path: path, Dir: dir} }
	cases := []struct {
		name string
		pkg  depPackage
		want int
	}{
		{"kernel to kernel", depPackage{ImportPath: kernelModule + "/minirun",
			Module: mod(kernelModule, kernelDir), Imports: []string{kernelModule + "/journal"}}, 0},
		{"runtime to root helper", depPackage{ImportPath: frameworkModule + "/runtime/execa",
			Module: mod(frameworkModule+"/runtime", runtimeDir), Imports: []string{frameworkModule + "/pgutil"}}, 0},
		{"root internal composition", depPackage{ImportPath: frameworkModule + "/dbenv",
			Module: mod(frameworkModule, root), Imports: []string{frameworkModule + "/migratedb"}}, 0},
		{"root module path outside root", depPackage{ImportPath: frameworkModule + "/dbenv",
			Module: mod(frameworkModule, nestedT1), Imports: []string{frameworkModule + "/migratedb"}}, 1},
		{"genuine t1 to kernel", depPackage{ImportPath: t1Module + "/durable",
			Module: mod(t1Module, inside), Imports: []string{kernelModule + "/receipts"}}, 0},
		{"river to idempotency", depPackage{ImportPath: t1Module + "/river",
			Module: mod(t1Module, inside), Imports: []string{kernelModule + "/idempotency"}}, 0},
		{"t1 module path outside root", depPackage{ImportPath: t1Module + "/raw",
			Module: mod(t1Module, outside), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"t1 nested inside root non-canonical", depPackage{ImportPath: t1Module + "/raw",
			Module: mod(t1Module, nestedT1), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"kernel nested inside root non-canonical", depPackage{ImportPath: kernelModule + "/raw",
			Module: mod(kernelModule, nestedKernel), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"t1 replace outside root", depPackage{ImportPath: t1Module + "/raw",
			Module:  &listModule{Path: t1Module, Dir: inside, Replace: &listModule{Path: t1Module, Dir: outside}},
			Imports: []string{kernelModule + "/receipts"}}, 1},
		{"t1 symlink escapes root", depPackage{ImportPath: t1Module + "/raw",
			Module: mod(t1Module, link), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"lookalike t1evil", depPackage{ImportPath: t1Module + "evil/raw",
			Module: mod(t1Module+"evil", inside), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"t1 to pgstore outside matrix", depPackage{ImportPath: t1Module + "/durable",
			Module: mod(t1Module, inside), Imports: []string{kernelModule + "/pgstore"}}, 1},
		{"third party to kernel", depPackage{ImportPath: "third.party/lib",
			Module: mod("third.party", filepath.Join(root, "third")), Imports: []string{kernelModule + "/receipts"}}, 1},
		{"t1 to denied third party", depPackage{ImportPath: t1Module + "/x",
			Module: mod(t1Module, inside), Imports: []string{"evil.example/store"}}, 1},
		{"kernel to denied third party", depPackage{ImportPath: kernelModule + "/x",
			Module: mod(kernelModule, kernelDir), Imports: []string{"evil.example/store"}}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := checkTransitive(m, mainMod, provenance{root: root}, []depPackage{c.pkg})
			if len(fs) != c.want {
				t.Fatalf("findings = %v, want %d", fs, c.want)
			}
		})
	}
}

// symlinkWorkspace builds a temp workspace with manifest + module
// for link-policy tests (links are created at runtime — no committed
// symlinks in testdata).
func symlinkWorkspace(t *testing.T, manifest string) string {
	t.Helper()
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/links\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestAdmitSymlinkHiddenImport pins resolution: a denied import
// reachable ONLY through a symlinked dir is still flagged (pre-fix
// walk never descended into it).
func TestAdmitSymlinkHiddenImport(t *testing.T) {
	dir := symlinkWorkspace(t, `{"id":"links","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["linkdir/*.go"]}]}`)
	real := filepath.Join(dir, "realdir")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "evil.go"),
		[]byte("package realdir\n\nimport _ \"github.com/PithomLabs/miniapp-studio/store\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	fs, err := Check(raw, dir)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	// Both names scan (direct + linked); the linked one proves the
	// symlinked subtree is reached.
	if len(fs) != 2 {
		t.Fatalf("findings: %v", fs)
	}
	for _, f := range fs {
		if f.Rule != "imports/denied" {
			t.Fatalf("wrong rule: %v", f)
		}
	}
	if fs[0].File != "linkdir/evil.go" && fs[1].File != "linkdir/evil.go" {
		t.Fatalf("linked name not scanned: %v", fs)
	}
}

// TestAdmitSymlinkLoop pins loud rejection: a link cycle blocks the
// check with the loop named (never a hang, never silent).
func TestAdmitSymlinkLoop(t *testing.T) {
	dir := symlinkWorkspace(t, `{"id":"links","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Directory cycle: x/sub links back to x.
	x := filepath.Join(dir, "x")
	if err := os.Mkdir(x, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(x, filepath.Join(x, "sub")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if _, err := Check(raw, dir); err == nil || !strings.Contains(err.Error(), "symlink loop") {
		t.Fatalf("err = %v", err)
	}
}

// mkdepth builds an n-link chain under dir: entry -> .c/n00, and
// .c/n(i)/l -> .c/n(i+1). Descending entry/l/l/... costs one hop
// per link (the entry link itself is hop 1). The chain hides in a
// dot-dir so the walk cannot shortcut it by direct descent.
func mkdepth(t *testing.T, dir string, hops int) {
	t.Helper()
	base := filepath.Join(dir, ".c")
	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	name := func(i int) string {
		return "n" + string(rune('0'+i/10)) + string(rune('0'+i%10))
	}
	for i := 0; i < hops-1; i++ {
		cur := filepath.Join(base, name(i))
		next := filepath.Join(base, name(i+1))
		if err := os.Mkdir(cur, 0o755); err != nil {
			t.Fatal(err)
		}
		if i == hops-2 {
			if err := os.Mkdir(next, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(next, filepath.Join(cur, "l")); err != nil {
			t.Fatal(err)
		}
	}
	if hops == 1 {
		if err := os.Mkdir(filepath.Join(base, name(0)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(base, name(0)), filepath.Join(dir, "entry")); err != nil {
		t.Fatal(err)
	}
}

// TestAdmitSymlinkDepth pins the resolution bound: 8 hops pass, the
// 9th refuses loudly.
func TestAdmitSymlinkDepth(t *testing.T) {
	t.Run("eight-passes", func(t *testing.T) {
		// 8 hops тихrough nested links: allowed.
		dir := symlinkWorkspace(t, `{"id":"links","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`)
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		mkdepth(t, dir, 8)
		raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
		if _, err := Check(raw, dir); err != nil {
			t.Fatalf("8-hop chain refused: %v", err)
		}
	})
	t.Run("nine-refuses", func(t *testing.T) {
		dir := symlinkWorkspace(t, `{"id":"links","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`)
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		mkdepth(t, dir, 9)
		raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
		if _, err := Check(raw, dir); err == nil || !strings.Contains(err.Error(), "symlink depth") {
			t.Fatalf("err = %v", err)
		}
	})
}

// TestAdmitSymlinkEscape pins the workspace jail: a link resolving
// outside the workspace blocks loudly (outside content must never
// scan under an inside name).
func TestAdmitSymlinkEscape(t *testing.T) {
	dir := symlinkWorkspace(t, `{"id":"links","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x.go"), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if _, err := Check(raw, dir); err == nil || !strings.Contains(err.Error(), "escapes the workspace") {
		t.Fatalf("err = %v", err)
	}
}

// TestStudioImportAllowed pins the M13 boundary predicate: the
// contract pair admits, everything else under the module denies
// (including lookalike prefixes and the module root), and
// non-Studio paths are not its job.
func TestStudioImportAllowed(t *testing.T) {
	for path, want := range map[string]bool{
		"github.com/PithomLabs/miniapp-studio/spec":          true,
		"github.com/PithomLabs/miniapp-studio":               false,
		"github.com/PithomLabs/miniapp-studio/spec/sub":      false,
		"github.com/PithomLabs/miniapp-studio/spec-evil":     false,
		"github.com/PithomLabs/miniapp-studio/store":         false,
		"github.com/PithomLabs/miniapp-studio/deploy":        false,
		"github.com/PithomLabs/miniapp-studio/deploy/polkit": false,
		"net/http":              true,
		"github.com/other/pkg":  true,
		"fixture.local/stubsdk": true,
	} {
		if got := studioImportAllowed(path); got != want {
			t.Errorf("studioImportAllowed(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestImportBoundaryCarveOut pins the G7 boundary split: kernel
// and t1 subtrees live under miniapp-studio/ but are NOT judged
// by the studio-boundary rule (kernel rules and manifest +
// classbind + transitive rules own those families). Manifest
// denies still apply to every path, and every other
// non-contract Studio path stays default-denied.
func TestImportBoundaryCarveOut(t *testing.T) {
	kernel := "github.com/PithomLabs/miniapp-studio/kernel/identity"
	t1 := "github.com/PithomLabs/miniapp-studio/t1/durable"
	if importDeniedByBoundary(kernel, nil) {
		t.Errorf("kernel path denied by boundary (kernel rules own it)")
	}
	if importDeniedByBoundary(t1, nil) {
		t.Errorf("t1 path denied by boundary (manifest/classbind own it)")
	}
	for _, p := range []string{
		"github.com/PithomLabs/miniapp-studio",
		"github.com/PithomLabs/miniapp-studio/store",
		"github.com/PithomLabs/miniapp-studio/deploy",
		"github.com/PithomLabs/miniapp-studio/kernel-evil",
		"github.com/PithomLabs/miniapp-studio/t1evil",
	} {
		if !importDeniedByBoundary(p, nil) {
			t.Errorf("non-contract studio path %q not denied", p)
		}
	}
	if importDeniedByBoundary("github.com/PithomLabs/miniapp-studio/spec", nil) {
		t.Errorf("contract path denied")
	}
	if !importDeniedByBoundary(kernel, []string{"miniapp-studio/kernel"}) {
		t.Errorf("manifest-denied kernel path not denied")
	}
	if !importDeniedByBoundary(t1, []string{"miniapp-studio/t1"}) {
		t.Errorf("manifest-denied t1 path not denied")
	}
}

// TestAdmitAuthorityImports pins the per-authority boundary: every
// named authority package flags imports/denied (11 imports, 11
// findings, nothing else) — including root + nested internal/
// trees (G1-05 internal map enforcement).
func TestAdmitAuthorityImports(t *testing.T) {
	fs := checkFixture(t, "fail-authority-imports")
	if len(fs) != 11 {
		t.Fatalf("findings: %v", fs)
	}
	for _, f := range fs {
		if f.Rule != "imports/denied" {
			t.Fatalf("wrong rule: %v", f)
		}
	}
}

// TestM13Completeness pins default-deny for new packages: every
// root-module package must classify — contract-pinned (exact) or
// denied-by-segment. A new top-level area, or a new spec/sdk
// subpackage, fails this suite until explicitly classified.
// (Nested modules kernel/ and t1/ are invisible to root `go list`
// and gated separately: kernel by its own suite, t1 by the
// policy boundary gate + classbind marker strings.)
func TestM13Completeness(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list ./...: %v (toolchain required for the completeness gate)", err)
	}
	// Known-denied top-level areas (everything except the contract
	// pair: spec, sdk — genbuild removed in v0.2.0 G0). A package here
	// must be denied;
	// anything unlisted fails. (river/ and durable/ left the root
	// module with WU-RIVER-MOVE; they now live under t1/.)
	// v0.2.0 G0/A2: 33 control-plane/agent-product areas removed with
	// their packages (server, store, gateway agent paths, mcp/tools,
	// generate/*, intake, wizard, agentlaunch, control, orch, models,
	// invite, automation, r0, availability, runner, preflight, capability,
	// envelope, artifact, clicontract, pr, testrun(ner), apps, e2e,
	// approve, attest, proxy). What remains denied is framework-
	// internal surface Miniapps must never import. gateway/ keeps its
	// supervisor proc/Runner remnant (denied: Studio-internal).
	deniedTop := map[string]bool{
		"admit": true, "agentenv": true, "broker": true,
		"cmd": true, "connector": true, "dapr": true,
		"dbenv": true, "deploy": true, "fly": true,
		// v0.2.10: runnable examples (main packages) are not Miniapp-
		// importable API surface.
		"examples":      true,
		"flowtranslate": true, "gateway": true, "grants": true,
		"internal": true, "migratedb": true, "pgutil": true,
		"receipts": true, "scripts": true, "secrets": true,
		"secretspan": true, "testdb": true, "policy": true,
		"wireschema": true,
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		if p == studioModule {
			if studioImportAllowed(p) {
				t.Fatalf("module root %q allowed", p)
			}
			continue
		}
		if !strings.HasPrefix(p, studioModule+"/") {
			continue // external test dependency, not ours
		}
		rel := strings.TrimPrefix(p, studioModule+"/")
		top := rel
		if i := strings.IndexByte(rel, '/'); i >= 0 {
			top = rel[:i]
		}
		seen[top] = true
		switch top {
		case "spec", "sdk":
			if !studioContractPkgs[p] {
				t.Fatalf("unpinned %s subpackage %q (classify explicitly)", top, p)
			}
		default:
			if !deniedTop[top] {
				t.Fatalf("unclassified package area %q (new top-level area fails closed)", p)
			}
			if studioImportAllowed(p) {
				t.Fatalf("denied-area package %q allowed", p)
			}
		}
	}
	for top := range deniedTop {
		if !seen[top] {
			t.Fatalf("denied area %q vanished from go list (stale pin?)", top)
		}
	}
}

// TestAdmitKernelSeal pins the B3 admission seal: raw Retry/Resolve
// (journal import), receipt mutation (receipts import), and pool/tx
// access (pgstore import) all fail admission in handler files — one
// imports/denied finding each, nothing else.
func TestAdmitKernelSeal(t *testing.T) {
	for _, name := range []string{"fail-raw-retry", "fail-receipt-mutate", "fail-pool-access"} {
		fs := checkFixture(t, name)
		if len(fs) != 1 || fs[0].Rule != "imports/denied" {
			t.Fatalf("%s: findings: %v", name, fs)
		}
	}
}

// TestAdmitRawStores pins the constructor seal: minirun.MemoryStores
// in handler files fails (handlers receive Bundle-backed contexts).
func TestAdmitRawStores(t *testing.T) {
	// The fixture composes the real Kernel module, so pin this repository
	// as the framework root for provenance.
	fs, err := checkFixtureEx(t, "fail-raw-stores", CheckOptions{FrameworkRoot: ".."})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "seal/raw-stores" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitMinirunUse pins the allowed path: the minirun import
// itself (Bundle use + re-exported consts) passes clean.
func TestAdmitMinirunUse(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	// The fixture composes the real Kernel module, so pin this repository
	// as the framework root for provenance.
	fs, err := checkFixtureEx(t, "pass-minirun-use", CheckOptions{FrameworkRoot: ".."})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitEmptyJustification pins that a bare admit:allow with no
// reason does NOT suppress a finding.
func TestAdmitEmptyJustification(t *testing.T) {
	dir := t.TempDir()
	main := "package main\n\nimport (\n\t\"github.com/PithomLabs/miniapp-studio/store\" // admit:allow\n)\n\nfunc main() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/emptyjust\n\ngo 1.24\n"), 0644); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"x","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`
	fs, err := Check([]byte(manifest), dir)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if len(fs) != 1 || fs[0].Rule != "imports/denied" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestMatchGlob pins the recursive glob engine: `**` crosses
// directories, `*` stays on one level, `?`/classes work per
// segment, invalid patterns never match.
func TestMatchGlob(t *testing.T) {
	for _, tc := range []struct {
		pattern, rel string
		want         bool
	}{
		{"*.go", "main.go", true},
		{"*.go", "sub/main.go", false},
		{"flow/**/*.go", "flow/sub/flow.go", true},
		{"flow/**/*.go", "flow/flow.go", true},
		{"flow/**/*.go", "flow/a/b/c.go", true},
		{"flow/**/*.go", "other/flow.go", false},
		{"**/*.go", "main.go", true},
		{"**/*.go", "a/b/main.go", true},
		{"flow/**", "flow/sub/flow.go", true},
		{"flow/*", "flow/sub/flow.go", false},
		{"flow/*", "flow/flow.go", true},
		{"f?.go", "fx.go", true},
		{"[a-z].go", "q.go", true},
		{"[a-z].go", "Q.go", false},
		{"[", "x.go", false}, // invalid pattern: fail closed
		{"nomatch/*.go", "main.go", false},
	} {
		if got := matchGlob(tc.pattern, tc.rel); got != tc.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", tc.pattern, tc.rel, got, tc.want)
		}
	}
}

// TestAdmitGlobUnmatched pins the Files-glob parity rule: a glob
// matching no .go files is a finding, not an empty workflow.
func TestAdmitGlobUnmatched(t *testing.T) {
	fs := checkFixture(t, "fail-glob-unmatched")
	if len(fs) != 1 || fs[0].Rule != "globs/unmatched" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestAdmitGlobstarNested pins recursive coverage: the nested-only
// Class D file is reached through `flow/**/*.go` (pre-fix engine:
// no finding — the violation hid in the unscanned subtree). Both
// determinism layers fire on the reached file.
func TestAdmitGlobstarNested(t *testing.T) {
	fs := checkFixture(t, "fail-globstar-nested")
	got := rules(fs)
	if got["determinism/import"] != 1 || got["determinism"] != 1 || len(fs) != 2 {
		t.Fatalf("findings: %v", fs)
	}
	joined := fs[0].Message + "|" + fs[1].Message
	if !strings.Contains(joined, "time.Now") {
		t.Fatalf("wrong findings: %v", fs)
	}
}

// TestAdmitBadManifest pins strict manifest handling.
func TestAdmitBadManifest(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"id":"x"}`,
		`{"id":"x","owner":"t","bogus":1}`,
		`not json`,
	} {
		if _, err := Check([]byte(raw), "testdata/pass-basic"); err == nil {
			t.Fatalf("manifest accepted: %s", raw)
		}
	}
	if _, err := Check([]byte(`{"id":"x","owner":"t"}`), "testdata/does-not-exist"); err == nil {
		t.Fatal("missing dir accepted")
	}
}

// specRawWithOp returns the valid invoice fixture with its second
// operation (purchasing.order.match) renamed/reclassed. The mutated
// spec still validates (id shape and class enum hold).
func specRawWithOp(t *testing.T, id, class string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	// Rename across the whole document (operations, entities,
	// steps, business uses all reference the id).
	raw = bytes.ReplaceAll(raw, []byte("purchasing.order.match"), []byte(id))
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	ops := doc["capabilities"].(map[string]any)["operations"].([]any)
	m := ops[1].(map[string]any)
	m["executionClass"] = class
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func checkFixtureEx(t *testing.T, name string, o CheckOptions) ([]Finding, error) {
	t.Helper()
	dir := filepath.Join("testdata", name)
	if o.FrameworkRoot == "" {
		// Fixtures simulate framework modules under their own .stubs tree;
		// that directory is the fixture's trusted root unless a test pins
		// something else explicitly.
		if stubs := filepath.Join(dir, ".stubs"); dirExists(stubs) {
			o.FrameworkRoot = stubs
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, dir, o)
	if err != nil {
		return nil, err
	}
	return fs, nil
}

// dirExists reports a readable directory.
func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// TestClassBindPass pins the Row 25 cross-check's accept path: spec
// op (class B) ↔ manifest workflow (class B) ↔ Go source using the
// Class B runner — zero findings (red at baseline for the fixture-sums
// env cause, like the other baseline-7 reds).
func TestClassBindPass(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-classbind-b",
		CheckOptions{FrameworkRoot: "..", SpecRaw: specRawWithOp(t, "purchasing.order.match", "B")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindBNoRunner pins the manifest ↔ runtime leg: a class-B
// workflow whose files never touch the Class B runner fails.
func TestClassBindBNoRunner(t *testing.T) {
	// RT4: B+river without Tick and without river markers fails twice —
	// once per missing requirement. Uses CheckEx directly (no filter)
	// to prove the full chain end to end.
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-classbind-b-no-runner", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, filepath.Join("testdata", "fail-classbind-b-no-runner"),
		CheckOptions{FrameworkRoot: "..", SpecRaw: specRawWithOp(t, "purchasing.order.match", "B")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 2 {
		t.Fatalf("findings: %v", fs)
	}
	joined := ""
	for _, f := range fs {
		if f.Rule != "class/runtime-mismatch" {
			t.Fatalf("unexpected rule %q: %v", f.Rule, fs)
		}
		joined += f.Message
	}
	if !strings.Contains(joined, "minirun Tick") || !strings.Contains(joined, "river-delivery markers") {
		t.Errorf("must name both missing requirements: %v", fs)
	}
}

// TestClassBindDPass pins the D+pgnative accept path end to end:
// manifest D+pgnative + spec D + durable markers → zero findings,
// exactly (the marker import resolves via the testdata/stubs replace,
// so module verification is hermetic — no tolerance filter).
func TestClassBindDPass(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-classbind-d",
		CheckOptions{SpecRaw: specRawWithOp(t, "billing.invoice.remind", "D")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("D+pgnative with markers must be clean: %v", fs)
	}
}

// TestClassBindDNoDurable pins the marker requirement end to end:
// D+pgnative code without the durable import fails exactly once.
// (Zero-import fixture → no modules noise → exact assertion.)
func TestClassBindDNoDurable(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-classbind-d-no-durable", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, filepath.Join("testdata", "fail-classbind-d-no-durable"),
		CheckOptions{SpecRaw: specRawWithOp(t, "billing.invoice.remind", "D")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "durable") {
		t.Errorf("finding must name durable markers: %v", fs[0])
	}
}

// TestClassBindDNoDurablePreemptsCrashProof pins the clean-verdict
// gating interaction: the marker mismatch preempts the crashproof
// stage (no crash findings join it — precise rules first).
func TestClassBindDNoDurablePreemptsCrashProof(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-classbind-d-no-durable", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, filepath.Join("testdata", "fail-classbind-d-no-durable"),
		CheckOptions{SpecRaw: specRawWithOp(t, "billing.invoice.remind", "D"), RequireCrash: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindDualDBOSDurable pins competing runtimes end to end:
// DBOS + durable markers in one workflow's files fail dual.
func TestClassBindDualDBOSDurable(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-classbind-d-dbos-mixed", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, filepath.Join("testdata", "fail-classbind-d-dbos-mixed"),
		CheckOptions{FrameworkRoot: filepath.Join("testdata", "fail-classbind-d-dbos-mixed", ".stubs"),
			SpecRaw: specRawWithOp(t, "billing.invoice.remind", "D")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "substrate/dual" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindBWithDurable pins the misclassified-D arm end to end:
// B+river code importing durable fails mismatch naming durable.
func TestClassBindBWithDurable(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-classbind-b-with-durable", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, filepath.Join("testdata", "fail-classbind-b-with-durable"),
		CheckOptions{FrameworkRoot: "..", SpecRaw: specRawWithOp(t, "purchasing.order.match", "B")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "durable") {
		t.Errorf("finding must name durable markers: %v", fs[0])
	}
}

// TestClassBindAWithRunner pins the other direction: a class-A
// workflow using the Class B/C runner fails (the declaration lies).
func TestClassBindAWithRunner(t *testing.T) {
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	fs, err := checkFixtureEx(t, "fail-classbind-a-with-runner", CheckOptions{FrameworkRoot: "..", SpecRaw: raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindSpecMismatch pins the spec ↔ manifest leg: the Go
// source correctly uses the B runner, but the spec declares class C
// for the same operation id — the legs disagree.
func TestClassBindSpecMismatch(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-classbind-b",
		CheckOptions{FrameworkRoot: "..", SpecRaw: specRawWithOp(t, "purchasing.order.match", "C")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/spec-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindSpecUnregistered pins missing runtime registration: a
// class-B spec operation with no manifest workflow fails closed.
func TestClassBindSpecUnregistered(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-basic",
		CheckOptions{SpecRaw: specRawWithOp(t, "ghost.op", "B")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "class/spec-mismatch" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindSkippedWithoutSpec pins the rollout shape: without SpecRaw
// the spec↔manifest leg does not run (the manifest↔source leg in
// checkRunnerUsage always runs since TB6/R18).
func TestClassBindSkippedWithoutSpec(t *testing.T) {
	// The fixture composes the real Kernel module, so pin this repository
	// as the framework root for provenance.
	fs, err := checkFixtureEx(t, "pass-classbind-b", CheckOptions{FrameworkRoot: ".."})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestClassBindBadSpec pins fail-closed wiring: an unparseable spec
// blocks the check (error, not silent skip).
func TestClassBindBadSpec(t *testing.T) {
	if _, err := checkFixtureEx(t, "pass-basic", CheckOptions{SpecRaw: []byte("{bad")}); err == nil {
		t.Fatal("bad spec silently accepted")
	}
}

// identityFixture writes one Miniapp source file to a temp dir for
// the rule unit tests (checkIdentity takes explicit file lists —
// no manifest/contract/module machinery involved).
func identityFixture(t *testing.T, src string) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, []string{"main.go"}
}

func identityRules(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		if f.Rule == "identity/site-literal" {
			out = append(out, f.File)
		}
	}
	return out
}

// TestIdentitySiteLiteral pins rule 1 both directions: literal
// fixed parts pass (any import alias), computed ones fail,
// dynamic SiteFor KEYS pass by design, and admit:allow escapes.
func TestIdentitySiteLiteral(t *testing.T) {
	pkg := "github.com/PithomLabs/miniapp-studio/sdk"
	cases := map[string]struct {
		src  string
		want int
	}{
		"literal-site": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Site(\"step\")\n",
			0,
		},
		"literal-prefix-dynamic-key": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.SiteFor(\"line\", recordID)\n",
			0,
		},
		"computed-site": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Site(\"step-\" + suffix)\n",
			1,
		},
		"computed-prefix": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.SiteFor(prefixVar, \"k\")\n",
			1,
		},
		"dot-import-computed": {
			"package main\n\nimport . \"" + pkg + "\"\n\nvar _ = Site(nameVar)\n",
			1,
		},
		"dot-import-literal": {
			"package main\n\nimport . \"" + pkg + "\"\n\nvar _ = SiteFor(\"p\", k)\n",
			0,
		},
		"aliased-ctor": {
			"package main\n\nvar _ = other.Site(dynamicSite)\n",
			0, // unattributable (no sdk import) — not our call
		},
		"escape": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Site(siteConst) // admit:allow const-declared stable site\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := identityFixture(t, tc.src)
			if got := identityRules(checkIdentity(dir, files)); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d", len(got), tc.want)
			}
		})
	}
}

// TestIdentityAliasingClose pins the evasion close: a bare
// sdk.Site/SiteFor reference outside call position fails (it
// would dodge the arg check); direct literal calls stay quiet.
func TestIdentityAliasingClose(t *testing.T) {
	pkg := "github.com/PithomLabs/miniapp-studio/sdk"
	src := "package main\n\nimport miniapp \"" + pkg + "\"\n\nvar ctor = miniapp.Site\n\nvar _ = ctor\n"
	dir, files := identityFixture(t, src)
	if got := identityRules(checkIdentity(dir, files)); len(got) != 1 {
		t.Fatalf("findings = %d, want 1", len(got))
	}
}

// TestIdentityWiredIntoCheck proves the rule fires through the
// full admission path (other findings tolerated — filtered).
func TestIdentityWiredIntoCheck(t *testing.T) {
	pkg := "github.com/PithomLabs/miniapp-studio/sdk"
	dir := t.TempDir()
	manifest := `{"id":"identity-wire","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}],"allow_modules":["` + pkg + `"]}`
	if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nimport miniapp \"" + pkg + "\"\n\nfunc main() { _ = miniapp.Site(\"s-\" + dyn) }\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/identity-wire\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := Check(raw, dir)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	found := false
	for _, f := range fs {
		if f.Rule == "identity/site-literal" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no identity finding through Check (got %v)", fs)
	}
}

// TestIdentityVerbSites pins F5: sdk verb site args (every verb,
// every alias form, generic or plain) must be string literals or
// Site()/SiteFor() calls; computed raw strings fail (they would
// silently fork the effect's EffectID).
func TestIdentityVerbSites(t *testing.T) {
	pkg := "github.com/PithomLabs/miniapp-studio/sdk"
	cases := map[string]struct {
		src  string
		want int
	}{
		"start-literal": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start(w, \"s1\", ref, in)\n",
			0,
		},
		"start-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start(w, \"s-\"+suffix, ref, in)\n",
			1,
		},
		"start-site-call": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start(w, miniapp.Site(\"s1\"), ref, in)\n",
			0,
		},
		"start-sitefor-call": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start(w, miniapp.SiteFor(\"ord\", key), ref, in)\n",
			0,
		},
		"start-nested-computed-site": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start(w, miniapp.Site(prefix), ref, in)\n",
			1, // inner Site flagged; outer passes (it IS a Site call)
		},
		"start-generic-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Start[In](w, siteVar, ref, in)\n",
			1,
		},
		"deliver-literal": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Deliver(w, exec, \"s1\", sig, v)\n",
			0,
		},
		"deliver-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Deliver(w, exec, siteVar, sig, v)\n",
			1,
		},
		"deliverevent-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.DeliverEvent(w, exec, siteVar, sig, eid, v)\n",
			1,
		},
		"effect-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Effect(ctx, siteVar, ref, in)\n",
			1,
		},
		"load-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Load(ctx, siteVar, fn)\n",
			1,
		},
		"tx-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Tx(ctx, siteVar, fn)\n",
			1,
		},
		"wait-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Wait(ctx, siteVar, sig)\n",
			1,
		},
		"sleep-computed": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _ = miniapp.Sleep(ctx, siteVar, d)\n",
			1,
		},
		"dot-import-computed": {
			"package main\n\nimport . \"" + pkg + "\"\n\nvar _, _ = Effect(ctx, siteVar, ref, in)\n",
			1,
		},
		"dot-import-literal": {
			"package main\n\nimport . \"" + pkg + "\"\n\nvar _, _ = Effect(ctx, \"s1\", ref, in)\n",
			0,
		},
		"unrelated-method": {
			"package main\n\nvar _, _ = store.Effect(siteVar, ref, in)\n",
			0, // not sdk-attributed — not our call
		},
		"escape": {
			"package main\n\nimport miniapp \"" + pkg + "\"\n\nvar _, _ = miniapp.Effect(ctx, siteConst, ref, in) // admit:allow const-declared stable site\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := identityFixture(t, tc.src)
			if got := identityRules(checkIdentity(dir, files)); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d", len(got), tc.want)
			}
		})
	}
}

// TestFakeKernelOnlyGraphDenied pins F-2: a Kernel-only graph gets no free
// pass. A fake module claiming the canonical Kernel path is denied the
// Kernel→Kernel exemption.
func TestFakeKernelOnlyGraphDenied(t *testing.T) {
	fs, err := checkFixtureEx(t, "fail-fake-kernel-only", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "fail-fake-kernel-only", "trusted"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "modules/transitive" {
		t.Fatalf("fake kernel-only graph admitted: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "kernel/minirun") || !strings.Contains(fs[0].Message, "kernel/receipts") {
		t.Fatalf("finding names no edge: %v", fs[0])
	}
}
