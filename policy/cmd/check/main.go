// Command check runs Technology Boundary gates against a repo root.
// Exit 0 when all gates pass, 1 on any finding, 2 on harness failure.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"golang.org/x/mod/modfile"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	policy "github.com/PithomLabs/miniapp-studio/policy"
)

// listPackages reports non-test imports per package via `go list -e`.
// -e keeps reporting parseable imports when dependencies are unresolvable
// (offline-safe); a total exec failure is a harness error (fail closed).
func listPackages(root string) ([]policy.PackageImports, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	out, err := listPackagesIn(abs, abs, "")
	if err != nil {
		return nil, err
	}
	// Nested kernel module: `go list ./...` from the root skips nested
	// modules, which would blind the boundary gate to kernel/ (I7).
	// Explicit (not discovered): fixture modules under testdata/ must
	// never be scanned as product code.
	kernelDir := filepath.Join(abs, "kernel")
	if st, serr := os.Stat(filepath.Join(kernelDir, "go.mod")); serr == nil && !st.IsDir() {
		kpkgs, kerr := listPackagesIn(kernelDir, kernelDir, "kernel/")
		if kerr != nil {
			return nil, kerr
		}
		out = append(out, kpkgs...)
	}
	// Nested t1 module: same blindness rule as kernel/ (v0.1.0
	// T1HOME). Explicit, same fixture-module rationale.
	t1Dir := filepath.Join(abs, "t1")
	if st, serr := os.Stat(filepath.Join(t1Dir, "go.mod")); serr == nil && !st.IsDir() {
		tpkgs, terr := listPackagesIn(t1Dir, t1Dir, "t1/")
		if terr != nil {
			return nil, terr
		}
		out = append(out, tpkgs...)
	}
	return out, nil
}

// listPackagesIn runs one `go list` enumeration in dir, relativizing results
// against base and prefixing them (for nested modules).
func listPackagesIn(dir, base, prefix string) ([]policy.PackageImports, error) {
	cmd := exec.Command("go", "list", "-e", "-f", `{{.Dir}}|{{join .Imports ","}}`, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// go list exits nonzero when packages have errors even under -e;
		// output lines that parse are still usable. Empty output is fatal.
		if stdout.Len() == 0 {
			return nil, fmt.Errorf("go list: %v: %s", err, strings.TrimSpace(stderr.String()))
		}
	}
	var out []policy.PackageImports
	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		if line == "" {
			continue
		}
		d, imps, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		rel, err := filepath.Rel(base, d)
		if err != nil {
			continue
		}
		var imports []string
		if imps != "" {
			imports = strings.Split(imps, ",")
		}
		out = append(out, policy.PackageImports{Dir: prefix + filepath.ToSlash(rel), Imports: imports})
	}
	return out, nil
}

// listProdDepsFunc shells `go list -e -deps` (non-test transitive closure);
// a variable so tests can substitute fixture output.
var listProdDepsFunc = listProdDeps

// listProdDeps reports the non-test transitive closure (`go list -e -deps`
// excludes test-only dependencies; verified empirically). -e keeps reporting
// parseable paths when modules are unresolvable (offline-safe).
func listProdDeps(root string) ([]string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "list", "-e", "-deps", "./...")
	cmd.Dir = abs
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil && stdout.Len() == 0 {
		return nil, fmt.Errorf("go list -deps: %w", err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

func run(root string, out io.Writer) int {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		fmt.Fprintf(out, "policy: cannot read go.mod: %v\n", err)
		return 2
	}
	mods, err := policy.ParseRequires(raw)
	if err != nil {
		fmt.Fprintf(out, "policy: %v\n", err)
		return 2
	}
	cfg := policy.DefaultDepConfig()
	findings := policy.CheckDirect(mods, cfg)
	findings = append(findings, policy.CheckReplace(raw, cfg)...)
	// Stale review entries are a repository-wide property: the root go.mod is
	// the canonical replace record, so an entry missing there is stale even if
	// another module never uses it.
	findings = append(findings, policy.CheckStaleReplace([][]byte{raw}, cfg)...)
	// Nested kernel module (I7): same denylist, attributed findings.
	if kraw, kerr := os.ReadFile(filepath.Join(root, "kernel", "go.mod")); kerr == nil {
		kmods, kerr := policy.ParseRequires(kraw)
		if kerr != nil {
			fmt.Fprintf(out, "policy: kernel/go.mod: %v\n", kerr)
			return 2
		}
		for _, f := range policy.CheckDirect(kmods, cfg) {
			f.Module = "kernel/go.mod:" + f.Module
			findings = append(findings, f)
		}
	}
	// Nested t1 module (v0.1.0 T1HOME): same denylist + replace
	// rules as root, attributed findings. t1's kernel replace is
	// covered by the existing kernel allow entry.
	if traw, terr := os.ReadFile(filepath.Join(root, "t1", "go.mod")); terr == nil {
		tmods, terr := policy.ParseRequires(traw)
		if terr != nil {
			fmt.Fprintf(out, "policy: t1/go.mod: %v\n", terr)
			return 2
		}
		for _, f := range policy.CheckDirect(tmods, cfg) {
			f.Module = "t1/go.mod:" + f.Module
			findings = append(findings, f)
		}
		// AllowReplace is the ROOT module's reviewed exception record.
		// Hand a nested module only the entries for replaces it actually
		// declares: its absent ones are not stale there (the root is the
		// canonical record, validated by CheckStaleReplace below).
		nestedCfg := cfg
		nestedCfg.AllowReplace = nil
		if tf, terr := modfile.Parse("t1/go.mod", traw, nil); terr == nil {
			present := map[string]bool{}
			for _, r := range tf.Replace {
				present[r.Old.Path] = true
			}
			for _, a := range cfg.AllowReplace {
				if present[a.Module] {
					nestedCfg.AllowReplace = append(nestedCfg.AllowReplace, a)
				}
			}
		}
		for _, f := range policy.CheckReplace(traw, nestedCfg) {
			f.Module = "t1/go.mod:" + f.Module
			findings = append(findings, f)
		}
	}
	prodDeps, err := listProdDepsFunc(root)
	if err != nil {
		fmt.Fprintf(out, "policy: prod deps list failed (fail closed): %v\n", err)
		return 2
	}
	findings = append(findings, policy.CheckTransitive(prodDeps, cfg)...)
	inv, err := policy.LoadInventory(filepath.Join(root, "policy", "testdata", "inventory-v1.json"))
	if err != nil {
		fmt.Fprintf(out, "policy: %v\n", err)
		return 2
	}
	findings = append(findings, policy.CheckDrift(policy.DirectOnly(mods), inv)...)
	pkgs, err := listPackages(root)
	if err != nil {
		fmt.Fprintf(out, "policy: package list failed (fail closed): %v\n", err)
		return 2
	}
	findings = append(findings, policy.CheckBoundary(pkgs, policy.DefaultBoundaryConfig())...)
	findings = append(findings, policy.CheckMachinesFence(pkgs, policy.DefaultMachinesFenceConfig())...)
	sites, err := policy.ScanDir(root)
	if err != nil {
		fmt.Fprintf(out, "policy: source scan failed (fail closed): %v\n", err)
		return 2
	}
	findings = append(findings, policy.CheckSites(sites, policy.DefaultEndpointConfig())...)
	// G3-01: canonical EX registry must validate against the tree
	// (bindings, negative tests, Skill refs all resolve). Trees
	// without the canonical file (synthetic test roots) get
	// schema-only validation; filesystem resolution requires the
	// real tree by definition.
	exreg, err := policy.LoadEXRegistry()
	if err != nil {
		fmt.Fprintf(out, "policy: %v\n", err)
		return 2
	}
	exRoot := ""
	if _, serr := os.Stat(filepath.Join(root, "policy", "exregistry.json")); serr == nil {
		exRoot = root
	}
	for _, msg := range policy.ValidateEXRegistry(exreg, exRoot) {
		findings = append(findings, policy.Finding{Rule: "policy/ex-registry", Module: "EX", Message: msg})
	}
	for _, f := range findings {
		fmt.Fprintf(out, "%s %s: %s\n", f.Rule, f.Module, f.Message)
	}
	if len(findings) != 0 {
		return 1
	}
	fmt.Fprintln(out, "policy: deps+boundary+endpoint gates passed")
	return 0
}

func main() {
	root := flag.String("root", ".", "repository root to gate")
	flag.Parse()
	os.Exit(run(*root, os.Stdout))
}
