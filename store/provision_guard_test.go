package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoHarnessRotation scans every test file for the explicit rotation
// entry point. RotateAppRole mutates the persistent live credential, so
// exactly one test file may reference it: the Boundary B run
// provisioner, where rotation is the documented administrative
// operation on a serial run. Any other reference fails the suite —
// this is the structural half of U5.12 invariant 2 (the behavioral
// half is the rotation-mechanism test on scratch roles).
//
// The needles are assembled from parts so this scanner never matches
// its own source.
func TestNoHarnessRotation(t *testing.T) {
	needle := "Rotate" + "AppRole("
	allowed := filepath.Join("e2e", "boundary_b", "provision_test.go")
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
		if !isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if rel != allowed {
			offenders = append(offenders, rel)
		}
	})
	if len(offenders) > 0 {
		t.Errorf("rotation entry point referenced by test files (want only %s):\n  - %s",
			allowed, strings.Join(offenders, "\n  - "))
	}
}

// TestNoProdTestDBImport proves the test-only provisioning package
// stays out of production code: no non-test Go file may import it.
func TestNoProdTestDBImport(t *testing.T) {
	needle := "miniapp-studio/testdb\""
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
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

// TestAppRoleNameLiteral pins the production application-role name.
// Twin of TestLiveRoleNameLiteral in dbenv (a direct cross-package
// comparison would cycle the test binary now that store imports dbenv).
func TestAppRoleNameLiteral(t *testing.T) {
	if AppRoleName != "studio_app" {
		t.Errorf("AppRoleName %q drifts from studio_app", AppRoleName)
	}
}

// TestNoProdDbenvImport proves the shared environment contract stays
// out of production request paths. Only the test harness itself, the
// `studio dev` command surface (dev.go, bind.go, devserve.go,
// devbroker.go, devinvite.go, devrefresh.go, devattest.go,
// devseedui.go), the
// migrate boundary-enforcement point (migrate.go), the audited
// pool constructor (pool.go), the CLI boundary/policy commands
// (dsncheck.go, configcred.go, mcp.go — main package, endpoint
// policy surface only, see TestPolicyOnlyDbenvSymbolRestriction),
// and tests may import dbenv: it carries the fixed test credential
// and branch provisioning primitives.
func TestNoProdDbenvImport(t *testing.T) {
	needle := "miniapp-studio/dbenv\""
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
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
		if rel == filepath.Join("cmd", "studio", "dev.go") {
			return
		}
		// bind.go is the same `studio dev` command surface (owner-terminal
		// branch binding); identical justification as dev.go.
		if rel == filepath.Join("cmd", "studio", "bind.go") {
			return
		}
		// devserve.go is the same `studio dev` command surface
		// (owner-terminal serve-init/serve verbs for local UI review);
		// identical justification as dev.go. It is a main-package file,
		// so production request paths cannot import it by construction.
		if rel == filepath.Join("cmd", "studio", "devserve.go") {
			return
		}
		// migrate.go imports dbenv solely to enforce the production
		// guard on a binding it already requires: raw
		// migrate-against-prod must fail here so future promotion
		// machinery stays the only path. Main package, unimportable
		// from request paths, same as above.
		if rel == filepath.Join("cmd", "studio", "migrate.go") {
			return
		}
		// devtestlocal.go/devtestneon.go are the `studio dev` test
		// runner (local Docker gate + narrow hosted proof). Main
		// package, unimportable from request paths, same as above;
		// dbenv use is confined to policy construction, the
		// endpoint guard, and server-identity collection.
		if rel == filepath.Join("cmd", "studio", "devtestlocal.go") {
			return
		}
		if rel == filepath.Join("cmd", "studio", "devtestneon.go") {
			return
		}
		// devbroker.go is the same `studio dev` command surface
		// (owner-terminal broker-init-kek/enroll/revoke/leases);
		// identical justification as devserve.go. It touches only
		// policy, production-guard, and pinned-pool symbols — no
		// test credential, no provisioning.
		if rel == filepath.Join("cmd", "studio", "devbroker.go") {
			return
		}
		// devinvite.go is the same `studio dev` command surface
		// (owner-terminal invite-create/accept/revoke/resend/list);
		// identical justification as devbroker.go.
		if rel == filepath.Join("cmd", "studio", "devinvite.go") {
			return
		}
		// devrefresh.go is the same `studio dev` command surface
		// (owner-terminal capability-refresh); identical
		// justification as devinvite.go.
		if rel == filepath.Join("cmd", "studio", "devrefresh.go") {
			return
		}
		// devattest.go is the same `studio dev` command surface
		// (owner-terminal attest-record/revoke/list); identical
		// justification as devrefresh.go.
		if rel == filepath.Join("cmd", "studio", "devattest.go") {
			return
		}
		// devseedui.go is the same `studio dev` command surface
		// (owner-terminal seed-ui for local UI review); identical
		// justification as devbroker.go. It touches only policy,
		// production-guard, and pinned-pool symbols — no test
		// credential, no provisioning.
		if rel == filepath.Join("cmd", "studio", "devseedui.go") {
			return
		}
		// store/migrate.go: endpoint policy + pinned pools only, enforced
		// by TestMigrateDbenvSymbolRestriction below.
		if rel == filepath.Join("store", "migrate.go") {
			return
		}
		// store/pool.go: the audited base pool constructor (policy
		// registry entry: tenant hook + NewPoolChecked policy path).
		// Endpoint policy + pinned pools only, enforced by
		// TestPolicyOnlyDbenvSymbolRestriction below. Dispositioned
		// R6 (rem-m3-v1.log): the technology-boundary policy
		// blesses what this guard flagged — contradiction resolved
		// in favor of the audited constructor.
		if rel == filepath.Join("store", "pool.go") {
			return
		}
		// cmd/studio/dsncheck.go: CLI boundary DSN validation (TB7).
		// Endpoint policy surface only, enforced by
		// TestPolicyOnlyDbenvSymbolRestriction below; main package,
		// unimportable from request paths. Dispositioned R6.
		if rel == filepath.Join("cmd", "studio", "dsncheck.go") {
			return
		}
		// cmd/studio/configcred.go: credential-check command probing
		// broker-provided DSNs via a pinned pool. Pinned-pool
		// construction only, enforced below; main package.
		// Dispositioned R6.
		if rel == filepath.Join("cmd", "studio", "configcred.go") {
			return
		}
		// cmd/studio/mcp.go: `mcp serve --dev` endpoint validation
		// + production-branch refusal. Endpoint policy surface
		// only, enforced below; main package. Dispositioned R6.
		if rel == filepath.Join("cmd", "studio", "mcp.go") {
			return
		}
		// pgutil/migrate.go + pgutil/pool.go (v0.2.0 G0/A1): the
		// store/migrate.go + store/pool.go successors. Endpoint
		// policy + pinned pools only (PoolConfig, CheckEndpoint),
		// enforced below; same justification as the store/ entries
		// they replace. This guard dies with store/ in A2; G0-05
		// dispositions the rule itself (migrate vs retire).
		if rel == filepath.Join("pgutil", "migrate.go") {
			return
		}
		if rel == filepath.Join("pgutil", "pool.go") {
			return
		}
		// grants/migrate.go + broker/migrate.go (v0.2.0 G0/A1):
		// per-chain migration owners. dbenv.EndpointPolicy type
		// only (policy-typed Migrate signatures); no credential,
		// provisioning, or run-database reach. Same bracket as
		// the pgutil entries above.
		if rel == filepath.Join("grants", "migrate.go") {
			return
		}
		if rel == filepath.Join("broker", "migrate.go") {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Errorf("dbenv imported by production files:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestMigrateDbenvSymbolRestriction confines what the migrate runner
// may touch inside dbenv: endpoint policy, policy loaders, and pinned
// pool construction. Test credentials, role provisioning, grants, and
// run-database management stay unreachable from this file.
func TestMigrateDbenvSymbolRestriction(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "store", "migrate.go"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, banned := range []string{
		"TestRoleName", "TestRolePassword", "EnsureClusterRoles",
		"GrantTestPrivileges", "CreateRunDB", "NewRunDBName", "IsRunDB",
	} {
		if strings.Contains(body, "dbenv."+banned) {
			t.Errorf("store/migrate.go reaches dbenv.%s (test-only surface)", banned)
		}
	}
}

// TestPolicyOnlyDbenvSymbolRestriction extends the migrate-runner
// confinement to the R6-dispositioned policy-only importers: the
// exclusion holds ONLY while these files touch endpoint policy,
// policy loaders, and pinned-pool construction. Any new reach
// into test credentials, provisioning, or run-database
// management fails here (and the exclusion must be revisited,
// not silently widened).
func TestPolicyOnlyDbenvSymbolRestriction(t *testing.T) {
	root := repoRoot(t)
	files := []string{
		filepath.Join("store", "pool.go"),
		filepath.Join("cmd", "studio", "dsncheck.go"),
		filepath.Join("cmd", "studio", "configcred.go"),
		filepath.Join("cmd", "studio", "mcp.go"),
		filepath.Join("cmd", "studio", "devseedui.go"),
		filepath.Join("pgutil", "migrate.go"),
		filepath.Join("pgutil", "pool.go"),
		filepath.Join("grants", "migrate.go"),
		filepath.Join("broker", "migrate.go"),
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
				t.Errorf("%s reaches dbenv.%s (test-only surface; R6 exclusion void)", f, b)
			}
		}
		// Positive control: each file must still import dbenv, so
		// the exclusion cannot outlive its justification silently
		// (a refactor removing the import should remove the entry).
		if !strings.Contains(body, "miniapp-studio/dbenv\"") {
			t.Errorf("%s no longer imports dbenv (remove its R6 exclusion)", f)
		}
	}
}

// TestV1ImporterAllowlist enforces the V4-F1 consumer record: every
// production file importing miniapp-studio/spec must already be
// dispositioned (Implemented/Deferred/Closed) in the acceptance-remediation
// plan §2. A new importer fails closed here until it is dispositioned there.
// R6 dispositions (Deferred, see rem-m3-v1.log §2-table: plan v2 is
// immutable, so the supplement record lives there): admit/classbind.go
// (R6, execution-class binding pending D6), admit/summary.go (R7,
// v1-model review rendering). R1 (specbuild) moved to PithomLabs/miniapps
// (mom_n_pop_specbuild/main.go, P1-later D-P1-09) with its disposition;
// miniapps scripts/ci/spec-guard.sh enforces it there.
func TestV1ImporterAllowlist(t *testing.T) {
	needle := "miniapp-studio/spec\""
	allowed := map[string]bool{}
	for _, p := range []string{
		"admit/classbind.go",
		"admit/summary.go",
		"agentlaunch/agentlaunch.go",
		"approve/approve.go",
		"approve/review.go",
		"artifact/identity.go",
		"cmd/studio/appops.go",
		"cmd/studio/appreview.go",
		"cmd/studio/delegate.go",
		"control/orchestrate.go",
		"deploy/broker.go",
		"deploy/bundle.go",
		"deploy/double.go",
		"deploy/releaser.go",
		"deploy/run.go",
		"genbuild/genbuild.go",
		"generate/generate.go",
		"geninput/jsonschema.go",
		"runner/admission.go",
		"runner/dryrun.go",
		"runner/inputs.go",
		"runner/interpreter.go",
		"server/artifact_decide.go",
		"server/artifact_testrun.go",
		"server/handlers_apps.go",
		"server/intent.go",
		"server/plan.go",
		"testrun/render.go",
		"testrun/testrun.go",
		"tools/appspecs.go",
		"tools/artifact_verify.go",
		"tools/v4snapshot.go",
		"wizard/wizard.go",
	} {
		allowed[filepath.FromSlash(p)] = true
	}
	root := repoRoot(t)
	if offenders := specOffenders(t, root, needle, allowed); len(offenders) > 0 {
		t.Errorf("undispositioned spec importers (disposition in acceptance-remediation plan §2 first):\n  - %s", strings.Join(offenders, "\n  - "))
	}
	// Positive control: every R6 entry must still import spec, so
	// the disposition cannot outlive its justification silently
	// (a refactor removing the import should remove the entry).
	// R1/specbuild excluded: file left the repo (P1-later D-P1-09);
	// its positive control lives in miniapps spec-guard.sh.
	for _, p := range []string{
		"admit/classbind.go",
		"admit/summary.go",
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), needle) {
			t.Errorf("%s no longer imports spec (remove its R6 entry)", p)
		}
	}
}

// specOffenders lists production files under root importing spec
// that are not in the disposition allowlist (extracted for the
// fixture regression below; same walk semantics as the repo test).
func specOffenders(t *testing.T, root, needle string, allowed map[string]bool) []string {
	t.Helper()
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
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
	offenders := specOffenders(t, root, "miniapp-studio/spec\"", allowed)
	if len(offenders) != 1 || offenders[0] != filepath.Join("new", "b.go") {
		t.Fatalf("offenders = %v, want [new/b.go]", offenders)
	}
}

// TestGrantEvaluationCanonical enforces the K0 guardrail: grants/ is
// the single canonical implementation of grant evaluation. No
// production Go file outside grants/ may touch capability_grants
// (the dbenv mirror names it to grant, which is allowlisted with
// justification; tests are excluded by the same precedent as the
// dbenv guard — they set up rows, they don't ship decisions).
func TestGrantEvaluationCanonical(t *testing.T) {
	needle := "capability_grants"
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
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
		// store/promotion.go names the table to COPY rows
		// (byte transport + checksums + conflict rules); it
		// evaluates no grant decision (W9 — same precedent).
		if rel == filepath.Join("store", "promotion.go") {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Fatalf("grant evaluation outside grants/: %v", offenders)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	// Tests execute with CWD = the package directory (<root>/store).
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

func walkGo(t *testing.T, root string, visit func(path string, isTest bool, body string)) {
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

// TestLifecycleWiredOnce proves G13 structurally: exactly one production
// construction site for the lifecycle controller exists in non-test code.
// (The definition itself carries no package qualifier, so only call sites
// match the needle.)
func TestLifecycleWiredOnce(t *testing.T) {
	needle := "orch.ProductionLifecycle("
	root := repoRoot(t)
	var sites []string
	walkGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, needle) {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		sites = append(sites, rel)
	})
	if len(sites) != 1 {
		t.Fatalf("production lifecycle constructions = %d (%v), want exactly 1", len(sites), sites)
	}
}

// TestNoGeneratorDBImport proves the G16 gateway invariant at direct-import
// scope: no pgx, store, testdb, or dbenv imports in generate/, genbuild/,
// or geninput/ production code. Transitive calls (a generator reaching the
// database through another package's API) are out of scope for this textual
// guard; graduating to a symbol-level check is recorded future work.
func TestNoGeneratorDBImport(t *testing.T) {
	needles := []string{"github.com/jackc/pgx", "miniapp-studio/store\"", "miniapp-studio/testdb\"", "miniapp-studio/dbenv\""}
	roots := []string{"generate", "genbuild", "geninput"}
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		inScope := false
		for _, r := range roots {
			if rel == r || strings.HasPrefix(rel, r+string(filepath.Separator)) {
				inScope = true
				break
			}
		}
		if !inScope {
			return
		}
		for _, n := range needles {
			if strings.Contains(body, n) {
				offenders = append(offenders, rel+" ("+n+")")
			}
		}
	})
	if len(offenders) > 0 {
		t.Errorf("generator packages import database surfaces:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

// TestLocalPolicyReferenceConfinement pins the third enforcement
// layer of the test-local endpoint policy (P7-2): the local
// constructor and handoff variable may appear ONLY in dbenv
// (authority), testdb (consumer), the `studio dev` test runner,
// and test files. Any production reference is a fail-closed
// violation caught here, before any runtime gate is needed.
func TestLocalPolicyReferenceConfinement(t *testing.T) {
	needles := []string{"LocalTestPolicy(", "STUDIO_TEST_LOCAL_BINDING"}
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		hit := false
		for _, n := range needles {
			if strings.Contains(body, n) {
				hit = true
				break
			}
		}
		if !hit {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		sep := string(filepath.Separator)
		if strings.HasPrefix(rel, "dbenv"+sep) {
			return
		}
		if strings.HasPrefix(rel, "testdb"+sep) {
			return
		}
		// The local test runner lives in the `studio dev` command
		// surface (owner-terminal tooling, never imported by
		// production request paths — same justification as the
		// dbenv allowlist entries it mirrors).
		if rel == filepath.Join("cmd", "studio", "dev.go") {
			return
		}
		if rel == filepath.Join("cmd", "studio", "devtestlocal.go") {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Fatalf("test-local policy referenced outside confinement:\n%s",
			strings.Join(offenders, "\n"))
	}
}

// TestMigrationTestsStayFresh pins the P7-3 fresh-path invariant:
// dedicated migration tests stage explicit versions on bare
// scratch databases and must never silently switch to cloned
// template databases (templates optimize ordinary provisioning;
// they must not replace migration verification).
func TestMigrationTestsStayFresh(t *testing.T) {
	root := repoRoot(t)
	for _, f := range []string{"migrate_down_test.go", "migrate_cycle_test.go"} {
		raw, err := os.ReadFile(filepath.Join(root, "store", f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "scratchDB(t,") {
			t.Errorf("%s no longer stages scratch databases; migration tests must stay on the fresh path", f)
		}
		if strings.Contains(string(raw), "STUDIO_TEST_TEMPLATE") {
			t.Errorf("%s references the template fast path; migration tests must stay on the fresh path", f)
		}
	}
}

// TestMigrateOnceTestOnly pins the P7-2 caller split: MigrateOnce
// (policy-agnostic, shared with the local-test template flow) may
// be referenced only from its own implementation and from test
// files. Production/owner-terminal code migrates through Migrate,
// whose callers enforce RequireNeon at the CLI boundary.
func TestMigrateOnceTestOnly(t *testing.T) {
	root := repoRoot(t)
	var offenders []string
	walkGo(t, root, func(path string, isTest bool, body string) {
		if isTest || !strings.Contains(body, "MigrateOnce(") {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if rel == filepath.Join("store", "migrate.go") {
			return
		}
		offenders = append(offenders, rel)
	})
	if len(offenders) > 0 {
		t.Fatalf("MigrateOnce referenced outside tests:\n%s",
			strings.Join(offenders, "\n"))
	}
}
