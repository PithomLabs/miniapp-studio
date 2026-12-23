package admit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shippedLock(t *testing.T) ModulesLock {
	t.Helper()
	raw := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/kernel","version":"v0.2.1","sum":"h1:kernel","tag":"kernel/v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v0.2.1","sum":"h1:t1","tag":"t1/v0.2.1"}]}`
	l, err := parseModulesLock([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func operatorLock() ModulesLock {
	return ModulesLock{Format: 1, Modules: []FrameworkModule{
		{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"},
	}}
}

func TestParseModulesLockRejectsMalformed(t *testing.T) {
	for name, raw := range map[string]string{
		"bad json":       `{`,
		"bad format":     `{"format":2,"modules":[{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v1","sum":"h1:x"}]}`,
		"empty":          `{"format":1,"modules":[]}`,
		"unknown module": `{"format":1,"modules":[{"path":"github.com/evil/t1","version":"v1","sum":"h1:x"}]}`,
		"missing sum":    `{"format":1,"modules":[{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v1"}]}`,
		"duplicate":      `{"format":1,"modules":[{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v1","sum":"h1:x"},{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v1","sum":"h1:x"}]}`,
	} {
		if _, err := parseModulesLock([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestMergeLocksTrustChain(t *testing.T) {
	shipped := shippedLock(t)
	// The operator lock is the independent anchor: without the root sum, no
	// merged identity exists (avoids a self-referential root checksum).
	if _, err := mergeLocks(shipped, ModulesLock{}); err == nil {
		t.Fatal("missing operator lock accepted")
	}
	rel, err := mergeLocks(shipped, operatorLock())
	if err != nil {
		t.Fatal(err)
	}
	if rel.modules[frameworkModule].Sum != "h1:root" || rel.modules[t1Module].Sum != "h1:t1" {
		t.Fatalf("merged = %+v", rel.modules)
	}
	// The operator may never weaken or contradict the shipped lock.
	for name, op := range map[string]ModulesLock{
		"contradicts sum": {Format: 1, Modules: []FrameworkModule{
			{Path: frameworkModule, Sum: "h1:root"},
			{Path: t1Module, Sum: "h1:evil"}}},
		"contradicts version": {Format: 1, Modules: []FrameworkModule{
			{Path: frameworkModule, Sum: "h1:root"},
			{Path: t1Module, Version: "v9.9.9"}}},
		"pins unknown": {Format: 1, Modules: []FrameworkModule{
			{Path: frameworkModule, Sum: "h1:root"},
			{Path: frameworkModule + "/runtime", Sum: "h1:x"}}},
	} {
		if _, err := mergeLocks(shipped, op); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestLoadReleaseIdentityFromRootModule(t *testing.T) {
	dir := t.TempDir()
	shipped := shippedLock(t)
	// Re-serialize the shipped lock deterministically through the parser's input.
	raw := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/kernel","version":"v0.2.1","sum":"h1:kernel","tag":"kernel/v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v0.2.1","sum":"h1:t1","tag":"t1/v0.2.1"}]}`
	if err := os.WriteFile(filepath.Join(dir, ModulesLockFile), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadReleaseIdentity(dir, operatorLock()); err != nil {
		t.Fatal(err)
	}
	if len(shipped.Modules) != 3 {
		t.Fatal("unreachable")
	}
	if _, err := loadReleaseIdentity("", operatorLock()); err == nil {
		t.Fatal("unresolved root accepted")
	}
	if _, err := loadReleaseIdentity(t.TempDir(), operatorLock()); err == nil {
		t.Fatal("missing shipped lock accepted")
	}
}

func TestFrameworkOwnedRelease(t *testing.T) {
	rel, err := mergeLocks(shippedLock(t), operatorLock())
	if err != nil {
		t.Fatal(err)
	}
	ok := depPackage{ImportPath: t1Module + "/durable", Module: &listModule{
		Path: t1Module, Version: "v0.2.1", Sum: "h1:t1"}}
	if !frameworkOwnedRelease(ok, rel) {
		t.Fatal("locked identity denied")
	}
	for name, p := range map[string]depPackage{
		"wrong sum": {Module: &listModule{Path: t1Module, Version: "v0.2.1", Sum: "h1:evil"}},
		"replaced":  {Module: &listModule{Path: t1Module, Version: "v0.2.1", Sum: "h1:t1", Replace: &listModule{Path: "./evil", Dir: "/evil"}}},
		"unpinned":  {Module: &listModule{Path: frameworkModule + "/runtime", Version: "v0.2.1", Sum: "h1:x"}},
		"no sum":    {Module: &listModule{Path: t1Module, Version: "v0.2.1"}},
	} {
		if frameworkOwnedRelease(p, rel) {
			t.Errorf("%s: accepted", name)
		}
	}
	if frameworkOwnedRelease(ok, releaseIdentity{}) {
		t.Error("empty release accepted")
	}
}

func TestVerifySelfBinding(t *testing.T) {
	rel, err := mergeLocks(shippedLock(t), operatorLock())
	if err != nil {
		t.Fatal(err)
	}
	good := []selfModule{
		{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"},
		{Path: t1Module, Version: "v0.2.1", Sum: "h1:t1"},
	}
	if err := verifySelfBinding(good, rel); err != nil {
		t.Fatal(err)
	}
	for name, deps := range map[string][]selfModule{
		"missing root":     good[1:],
		"replaced t1":      {{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}, {Path: t1Module, Version: "v0.2.1", Sum: "h1:t1", Replace: "/worktree"}},
		"version mismatch": {{Path: frameworkModule, Version: "v0.2.0", Sum: "h1:root"}},
		"unpinned module":  append(good, selfModule{Path: frameworkModule + "/runtime", Version: "v0.2.1", Sum: "h1:x"}),
	} {
		if err := verifySelfBinding(deps, rel); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestProvenanceModesAreExclusive(t *testing.T) {
	pkgs := []depPackage{{Module: &listModule{Path: t1Module}}}
	if _, fs := provenanceFor(pkgs, "", CheckOptions{FrameworkRoot: "/studio", ReleaseLock: operatorLock()}); len(fs) == 0 ||
		!strings.Contains(fs[0].Message, "both") {
		t.Fatalf("ambiguous identity accepted: %v", fs)
	}
	// Dev mode is explicit and needs no lock.
	if prov, fs := provenanceFor(pkgs, "", CheckOptions{FrameworkRoot: "/studio"}); len(fs) != 0 || prov.root != "/studio" {
		t.Fatalf("dev mode: %+v %v", prov, fs)
	}
	// Kernel-only graphs are authenticated too: no bypass (F-2).
	if _, fs := provenanceFor([]depPackage{{Module: &listModule{Path: kernelModule}}}, "", CheckOptions{}); len(fs) == 0 {
		t.Fatal("kernel-only graph skipped identity")
	}
}

// TestReleaseRootAuthenticatedBeforeShippedLock pins F-1: the shipped
// modules.lock is read only from a root module directory that the operator
// anchor authenticated. A locally replaced fake root cannot supply the lock
// that defines nested framework identity.
func TestReleaseRootAuthenticatedBeforeShippedLock(t *testing.T) {
	// Self-binding must not mask the trust-chain hole: pin it to a consistent
	// view so the root-directory authentication is the property under test.
	oldInfo := readBuildInfo
	readBuildInfo = func() []selfModule {
		return []selfModule{
			{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"},
			{Path: t1Module, Version: "v0.2.1", Sum: "h1:ATTACKER-T1"},
		}
	}
	defer func() { readBuildInfo = oldInfo }()
	op := ModulesLock{Format: 1, Modules: []FrameworkModule{
		{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}}

	fakeRoot := t.TempDir()
	forged := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v0.2.1","sum":"h1:ATTACKER-T1"}]}`
	if err := os.WriteFile(filepath.Join(fakeRoot, ModulesLockFile), []byte(forged), 0o644); err != nil {
		t.Fatal(err)
	}
	attackerT1 := depPackage{ImportPath: t1Module + "/durable",
		Module: &listModule{Path: t1Module, Version: "v0.2.1", Sum: "h1:ATTACKER-T1"}}
	fakeRootPkg := depPackage{ImportPath: frameworkModule + "/x",
		Module: &listModule{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:FAKE-ROOT", Dir: fakeRoot}}

	prov, fs := provenanceFor([]depPackage{fakeRootPkg, attackerT1}, "", CheckOptions{ReleaseLock: op})
	if len(fs) == 0 {
		t.Fatal("forged root lock was trusted")
	}
	if frameworkComposition(attackerT1, kernelModule+"/receipts", prov) {
		t.Fatal("attacker T1 gained a composition exemption")
	}

	// A root resolved through a local replacement is rejected too.
	fakeRootPkg.Module.Replace = &listModule{Path: "./fake", Dir: fakeRoot}
	if _, fs := provenanceFor([]depPackage{fakeRootPkg, attackerT1}, "", CheckOptions{ReleaseLock: op}); len(fs) == 0 {
		t.Fatal("replaced root accepted")
	}

	// Positive control: authenticated root + shipped lock passes, and the
	// genuine T1 edge still composes.
	readBuildInfo = func() []selfModule {
		return []selfModule{
			{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"},
			{Path: t1Module, Version: "v0.2.1", Sum: "h1:t1"},
		}
	}
	genuineRoot := t.TempDir()
	shipped := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v0.2.1","sum":"h1:t1"}]}`
	if err := os.WriteFile(filepath.Join(genuineRoot, ModulesLockFile), []byte(shipped), 0o644); err != nil {
		t.Fatal(err)
	}
	genuineT1 := depPackage{ImportPath: t1Module + "/durable",
		Module: &listModule{Path: t1Module, Version: "v0.2.1", Sum: "h1:t1"}}
	genuineRootPkg := depPackage{ImportPath: frameworkModule + "/x",
		Module: &listModule{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: genuineRoot}}
	prov, fs = provenanceFor([]depPackage{genuineRootPkg, genuineT1}, "", CheckOptions{ReleaseLock: op})
	if len(fs) != 0 {
		t.Fatalf("genuine release rejected: %v", fs)
	}
	if !frameworkComposition(genuineT1, kernelModule+"/receipts", prov) {
		t.Fatal("genuine T1 composition denied")
	}
}

// TestReleaseMismatchedNestedModuleDenied pins the complete-graph check: a
// framework module resolved in the graph that is not the locked identity is a
// finding even when no composition edge touches it.
func TestReleaseMismatchedNestedModuleDenied(t *testing.T) {
	oldInfo := readBuildInfo
	readBuildInfo = func() []selfModule {
		return []selfModule{{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}
	}
	defer func() { readBuildInfo = oldInfo }()
	root := t.TempDir()
	shipped := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/t1","version":"v0.2.1","sum":"h1:t1"}]}`
	if err := os.WriteFile(filepath.Join(root, ModulesLockFile), []byte(shipped), 0o644); err != nil {
		t.Fatal(err)
	}
	op := ModulesLock{Format: 1, Modules: []FrameworkModule{
		{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}}
	pkgs := []depPackage{
		{ImportPath: frameworkModule + "/x", Module: &listModule{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: root}},
		{ImportPath: t1Module + "/x", Module: &listModule{Path: t1Module, Version: "v0.2.1", Sum: "h1:EVIL"}},
	}
	if _, fs := provenanceFor(pkgs, "", CheckOptions{ReleaseLock: op}); len(fs) == 0 {
		t.Fatal("mismatched nested module accepted")
	}
}

// TestReleaseRootFromModuleGraph pins the compliant-Miniapp shape: the Studio
// root is a required module but provides no compiled package (a Miniapp may
// import only sdk/kernel under the handoff boundary, AGENTS_FRAMEWORK §11.5).
// Release provenance must authenticate the root from the module graph without
// weakening any existing check.
func TestReleaseRootFromModuleGraph(t *testing.T) {
	oldInfo := readBuildInfo
	readBuildInfo = func() []selfModule {
		return []selfModule{{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}
	}
	defer func() { readBuildInfo = oldInfo }()
	root := t.TempDir()
	shipped := `{"format":1,"release":"v0.2.1","modules":[
		{"path":"github.com/PithomLabs/miniapp-studio","version":"v0.2.1"},
		{"path":"github.com/PithomLabs/miniapp-studio/kernel","version":"v0.2.1","sum":"h1:kernel"}]}`
	if err := os.WriteFile(filepath.Join(root, ModulesLockFile), []byte(shipped), 0o644); err != nil {
		t.Fatal(err)
	}
	op := ModulesLock{Format: 1, Modules: []FrameworkModule{
		{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}}
	pkgs := []depPackage{{ImportPath: kernelModule + "/x",
		Module: &listModule{Path: kernelModule, Version: "v0.2.1", Sum: "h1:kernel"}}}

	oldGraph := listModuleGraph
	defer func() { listModuleGraph = oldGraph }()
	graphRoot := listModule{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: root}
	listModuleGraph = func(dir string) ([]listModule, error) {
		if dir != "/app" {
			t.Fatalf("module graph queried for %q, want the Miniapp dir", dir)
		}
		return []listModule{graphRoot}, nil
	}
	prov, fs := provenanceFor(pkgs, "/app", CheckOptions{ReleaseLock: op})
	if len(fs) != 0 {
		t.Fatalf("compliant root-in-module-graph Miniapp rejected: %v", fs)
	}
	if prov.release.modules[frameworkModule].Sum != "h1:root" {
		t.Fatalf("root anchor not authenticated: %+v", prov.release.modules)
	}

	// Negatives: replacement, missing checksum, wrong version, wrong sum,
	// absent root and an unreadable graph all fail closed. The shipped lock is
	// never read from an unauthenticated directory.
	for name, tc := range map[string]struct {
		mods []listModule
		err  error
	}{
		"replaced":      {mods: []listModule{{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: root, Replace: &listModule{Path: "./fake", Dir: root}}}},
		"no checksum":   {mods: []listModule{{Path: frameworkModule, Version: "v0.2.1", Dir: root}}},
		"wrong version": {mods: []listModule{{Path: frameworkModule, Version: "v0.2.0", Sum: "h1:root", Dir: root}}},
		"wrong sum":     {mods: []listModule{{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:evil", Dir: root}}},
		"absent":        {mods: []listModule{{Path: kernelModule, Version: "v0.2.1", Sum: "h1:kernel"}}},
		"empty dir":     {mods: []listModule{{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root"}}},
		// Same path twice: the last (unreplaced) entry must not silently
		// discard the replaced first entry.
		"duplicate identity": {mods: []listModule{
			{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: root, Replace: &listModule{Path: "./fake", Dir: root}},
			{Path: frameworkModule, Version: "v0.2.1", Sum: "h1:root", Dir: root}}},
		"graph error": {err: errors.New("go list failed")},
	} {
		listModuleGraph = func(string) ([]listModule, error) { return tc.mods, tc.err }
		_, fs := provenanceFor(pkgs, "/app", CheckOptions{ReleaseLock: op})
		if len(fs) == 0 {
			t.Fatalf("%s: accepted", name)
		}
		if name == "graph error" && !strings.Contains(fs[0].Message, "module graph unreadable") {
			t.Fatalf("graph error finding = %q", fs[0].Message)
		}
	}
}
