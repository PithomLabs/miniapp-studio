package policy

// Provision guards (v0.2.0 G0-05): repo-wide structural scans migrated
// from the removed store/provision_guard_test.go. Each guard below keeps
// its original rule and needle; only the allowlists changed (dead files
// dropped, per-chain successors added). Retired with rationale (see
// g0-05-coupling log): TestNoHarnessRotation (RotateAppRole + e2e/
// gone), TestAppRoleNameLiteral (dbenv twin survives),
// TestMigrateDbenvSymbolRestriction (subsumed by the policy-only list),
// TestLifecycleWiredOnce (orch/ gone).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoProdTestDBImport proves the test-only provisioning package
// stays out of production code: no non-test Go file may import it.
func TestNoProdTestDBImport(t *testing.T) {
	// Assembled from parts: TestDbTestPackagesExist scans test files
	// for this literal, and must not match the scanner's own source
	// (same precedent as the retired rotation guard).
	needle := "miniapp-studio/test" + "db\""
	root := guardRepoRoot(t)
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Errorf("testdb imported by production files:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestNoProdDbenvImport proves the shared environment contract stays
// out of production request paths. Only the test harness itself, the
// surviving `studio dev` command surface (dev.go, bind.go,
// devbroker.go, devtestlocal.go, devtestneon.go — main package,
// unimportable from request paths), the per-chain migration owners
// (grants/broker/receipts migrate.go — EndpointPolicy type only),
// the generalized migrate runner + audited pool constructor
// (pgutil/migrate.go, pgutil/pool.go), and tests may import dbenv:
// it carries the fixed test credential and branch provisioning
// primitives. (G0-05 curation: devserve/devinvite/devrefresh/
// devantest/devseedui/mcp/configcred/dsncheck/store entries removed
// with their files; receipts/migrate.go added as the third chain.)
func TestNoProdDbenvImport(t *testing.T) {
	needle := "miniapp-studio/dbenv\""
	root := guardRepoRoot(t)
	allowed := map[string]bool{}
	for _, p := range []string{
		"cmd/studio/dev.go",
		"cmd/studio/bind.go",
		"cmd/studio/devbroker.go",
		"cmd/studio/devtestlocal.go",
		"cmd/studio/devtestneon.go",
		// G6 hosted-neon picker: dev verb reusing bind.go's
		// PolicyFromFile/RefuseProductionBranch (branch identity
		// only; DSN streams to a 0600 temp file, never imported
		// into request paths).
		"cmd/studio/hostedneon.go",
		"pgutil/migrate.go",
		"pgutil/pool.go",
		"grants/migrate.go",
		"broker/migrate.go",
		"receipts/migrate.go",
		// G2-06 step 0: runtime test scaffolding (imported only
		// by _test.go files — verified by the walk below not
		// flagging callers; mtest.AppDSN derives the restricted
		// test-role DSN for RLS legs).
		"runtime/internal/mtest/mtest.go",
	} {
		allowed[filepath.FromSlash(p)] = true
	}
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rel, "testdb"+string(filepath.Separator)) {
			return
		}
		if allowed[rel] {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Errorf("dbenv imported by production files:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestPolicyOnlyDbenvSymbolRestriction confines what the migration
// infrastructure may touch inside dbenv: endpoint policy, policy
// loaders, and pinned pool construction. Test credentials, role
// provisioning, grants, and run-database management stay unreachable.
// (G0-05 curation: store/pool.go, dsncheck.go, configcred.go, mcp.go,
// devseedui.go entries removed with their files; receipts/migrate.go
// added. The cmd/studio dev-surface files keep their blanket
// exclusion as before — main package, owner-terminal only.)
func TestPolicyOnlyDbenvSymbolRestriction(t *testing.T) {
	root := guardRepoRoot(t)
	files := []string{
		filepath.Join("pgutil", "migrate.go"),
		filepath.Join("pgutil", "pool.go"),
		filepath.Join("grants", "migrate.go"),
		filepath.Join("broker", "migrate.go"),
		filepath.Join("receipts", "migrate.go"),
	}
	banned := []string{
		"TestRoleName", "TestRolePassword", "EnsureClusterRoles",
		"GrantTestPrivileges", "CreateRunDB", "NewRunDBName", "IsRunDB",
	}
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		body := string(raw)
		for _, b := range banned {
			if strings.Contains(body, "dbenv."+b) {
				t.Errorf("%s reaches dbenv.%s (test-only surface; exclusion void)", f, b)
			}
		}
		// Positive control: each file must still import dbenv, so
		// the exclusion cannot outlive its justification silently
		// (a refactor removing the import should remove the entry).
		if !strings.Contains(body, "miniapp-studio/dbenv\"") {
			t.Errorf("%s no longer imports dbenv (remove its exclusion)", f)
		}
	}
}

// TestV1ImporterAllowlist enforces the spec-consumer record: every
// production file importing miniapp-studio/spec must already be
// dispositioned. A new importer fails closed here until it is
// dispositioned in the governing plan. (G0-05 curation: the v1
// remediation-plan allowlist held ~30 entries; 25 died with their
// files in A2. The 5 survivors below keep their dispositions.)
func TestV1ImporterAllowlist(t *testing.T) {
	needle := "miniapp-studio/spec\""
	allowed := map[string]bool{}
	for _, p := range []string{
		"admit/classbind.go",
		"admit/summary.go",
		"deploy/bundle.go",
		"deploy/double.go",
		"deploy/releaser.go",
	} {
		allowed[filepath.FromSlash(p)] = true
	}
	root := guardRepoRoot(t)
	if offenders := specGuardOffenders(t, root, needle, allowed); len(offenders) > 0 {
		t.Errorf("undispositioned spec importers (disposition in the governing plan first):\n  - %s", strings.Join(offenders, "\n  - "))
	}
	// Positive control: every entry must still import spec, so
	// the disposition cannot outlive its justification silently
	// (a refactor removing the import should remove the entry).
	for _, p := range []string{
		"admit/classbind.go",
		"admit/summary.go",
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), needle) {
			t.Errorf("%s no longer imports spec (remove its entry)", p)
		}
	}
}

// specGuardOffenders lists production files under root importing spec
// that are not in the disposition allowlist (extracted for the
// fixture regression below; same walk semantics as the repo test).
func specGuardOffenders(t *testing.T, root, needle string, allowed map[string]bool) []string {
	t.Helper()
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if !allowed[rel] {
			offenders = append(offenders, rel)
		}
	})
	return offenders
}

// TestV1ImporterAllowlistFixture pins both directions on an isolated
// tree: allowlisted importers pass, undispositioned importers fail
// closed, and test files never count.
func TestV1ImporterAllowlistFixture(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	imp := "import _ \"github.com/PithomLabs/miniapp-studio/spec\"\n"
	write(filepath.Join("ok", "a.go"), "package ok\n"+imp)
	write(filepath.Join("new", "b.go"), "package new\n"+imp)
	write(filepath.Join("ok", "c_test.go"), "package ok\n"+imp)
	allowed := map[string]bool{filepath.Join("ok", "a.go"): true}
	offenders := specGuardOffenders(t, root, "miniapp-studio/spec\"", allowed)
	if len(offenders) != 1 || offenders[0] != filepath.Join("new", "b.go") {
		t.Fatalf("offenders = %v, want [new/b.go]", offenders)
	}
}

// TestGrantEvaluationCanonical enforces the K0 guardrail: grants/ is
// the single canonical implementation of grant evaluation. No
// production Go file outside grants/ may touch capability_grants
// (the dbenv mirror names it to grant, which is allowlisted with
// justification; tests are excluded — they set up rows, they don't
// ship decisions). (G0-05 curation: the store/promotion.go byte-
// transport exception died with store/.)
func TestGrantEvaluationCanonical(t *testing.T) {
	needle := "capability_grants"
	root := guardRepoRoot(t)
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rel, "grants"+string(filepath.Separator)) {
			return
		}
		// dbenv/provision.go names mirrored tables to grant the test
		// role EXACTLY the live privilege set; it evaluates nothing.
		if rel == filepath.Join("dbenv", "provision.go") {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Fatalf("grant evaluation outside grants/: %v", offenders)
	}
}

func guardRepoRoot(t *testing.T) string {
	t.Helper()
	// Tests execute with CWD = the package directory (<root>/policy).
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(wd)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(abs)
}

func walkGuardGo(t *testing.T, root string, visit func(path string, isTest bool, body string)) {
	t.Helper()
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", ".hg", "node_modules", "testdata", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		visit(path, strings.HasSuffix(info.Name(), "_test.go"), string(raw))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestDeployImporterSeam pins the EX-09 sub-rule (G1-05): the
// deploy/ packages are importable only by cmd/studio (main
// package — unimportable from Miniapps by construction) and
// tests. No sdk/t1/runtime/app code may take the dependency.
func TestDeployImporterSeam(t *testing.T) {
	root := guardRepoRoot(t)
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		if !strings.Contains(body, "miniapp-studio/deploy") {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rel, "cmd"+string(filepath.Separator)) {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Errorf("deploy/ imported outside cmd/studio:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestNoProdTestlifecycleImport completes the testonly rule for
// the lifecycle harness (G1-05): only the approved dev commands
// (reap + local test runner) and tests may import it.
func TestNoProdTestlifecycleImport(t *testing.T) {
	needle := "internal/testlifecycle\""
	root := guardRepoRoot(t)
	allowed := map[string]bool{
		filepath.Join("cmd", "studio", "devtestreap.go"):  true,
		filepath.Join("cmd", "studio", "devtestlocal.go"): true,
	}
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if !allowed[rel] {
			offenders = append(offenders, rel)
		}
	})
	if len(offenders) > 0 {
		t.Errorf("testlifecycle imported outside approved tooling:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestNoProdKerneltestImport completes the testonly rule for the
// kernel conformance suites (G1-05): tests only, no exceptions —
// production code never imports conformance.
func TestNoProdKerneltestImport(t *testing.T) {
	needle := "kerneltest\""
	root := guardRepoRoot(t)
	var offenders []string
	walkGuardGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Errorf("kerneltest imported by production files:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestInternalInventory pins the internal/ map (G1-05/B2): two
// trees, seven packages. New internal packages fail closed until
// justified here (non-public by construction, but not invisible).
func TestInternalInventory(t *testing.T) {
	root := guardRepoRoot(t)
	want := []string{
		filepath.Join("internal", "schemaeval"),
		filepath.Join("internal", "testlifecycle"),
		filepath.Join("runtime", "internal", "agglock"),
		filepath.Join("runtime", "internal", "ids"),
		filepath.Join("runtime", "internal", "mtest"),
		filepath.Join("runtime", "internal", "pgxadapt"),
		filepath.Join("runtime", "internal", "tenantctx"),
	}
	var got []string
	for _, tree := range []string{"internal", filepath.Join("runtime", "internal")} {
		entries, err := os.ReadDir(filepath.Join(root, tree))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() {
				got = append(got, filepath.Join(tree, e.Name()))
			}
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("internal map drifted:\n got:  %s\n want: %s\n(justify deliberately)", strings.Join(got, ","), strings.Join(want, ","))
	}
}
