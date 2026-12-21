package main

// Gate command tests (TB3): run() over fixture trees. RED-first like the rest.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	policy "github.com/PithomLabs/miniapp-studio/policy"
)

const gateDirtyMod = `module example.com/gate

go 1.27.3

require github.com/nats-io/nats-server v1.0.0
`

const gateCleanMod = `module example.com/gate

go 1.27.3

require github.com/jackc/pgx/v5 v5.13.0

replace github.com/PithomLabs/miniapp-studio/kernel => ./kernel

replace github.com/PithomLabs/miniapp-studio/sdk => ./sdk
`

const gateInventory = `{"modules":[{"path":"github.com/jackc/pgx/v5","version":"v5.13.0"}]}`

func writeGateTree(t *testing.T, goMod string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	invDir := filepath.Join(dir, "policy", "testdata")
	if err := os.MkdirAll(invDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(invDir, "inventory-v1.json"), []byte(gateInventory), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRun_DirtyTreeFails(t *testing.T) {
	var buf bytes.Buffer
	if code := run(writeGateTree(t, gateDirtyMod), &buf); code == 0 {
		t.Fatal("dirty tree must exit nonzero")
	}
	if !strings.Contains(buf.String(), "Technology Boundary") {
		t.Errorf("output must name the invariant; got:\n%s", buf.String())
	}
}

func TestRun_CleanTreePasses(t *testing.T) {
	var buf bytes.Buffer
	if code := run(writeGateTree(t, gateCleanMod), &buf); code != 0 {
		t.Errorf("clean tree must exit 0; got output:\n%s", buf.String())
	}
}

func TestRun_EndpointViolationFails(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	pkgDir := filepath.Join(dir, "sneaky")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	evil := "package sneaky\n\nimport (\n\t\"context\"\n\n\t\"github.com/jackc/pgx/v5/pgxpool\"\n)\n\nfunc openIt(ctx context.Context, dsn string) (*pgxpool.Pool, error) {\n\treturn pgxpool.New(ctx, dsn)\n}\n"
	if err := os.WriteFile(filepath.Join(pkgDir, "evil.go"), []byte(evil), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("unvalidated pool construction must exit nonzero")
	}
	if !strings.Contains(buf.String(), "endpoint/unvalidated-pool") {
		t.Errorf("output must name endpoint/unvalidated-pool; got:\n%s", buf.String())
	}
}

func TestRun_KernelNestedModuleScanned(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	if err := os.MkdirAll(filepath.Join(dir, "kernel", "evil"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kernel", "go.mod"), []byte("module example.com/gate/kernel\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	evil := "package evil\n\nimport _ \"github.com/slack-go/slack\"\n\nvar X = 1\n"
	if err := os.WriteFile(filepath.Join(dir, "kernel", "evil", "evil.go"), []byte(evil), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("nested kernel module must be scanned")
	}
	if !strings.Contains(buf.String(), "boundary/sdk-in-core") || !strings.Contains(buf.String(), "kernel/evil") {
		t.Errorf("output must flag kernel/evil SDK use; got:\n%s", buf.String())
	}
}

func TestRun_KernelGoModScanned(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	if err := os.MkdirAll(filepath.Join(dir, "kernel"), 0o755); err != nil {
		t.Fatal(err)
	}
	kmod := "module example.com/gate/kernel\n\ngo 1.27.3\n\nrequire modernc.org/sqlite v1.62.0\n"
	if err := os.WriteFile(filepath.Join(dir, "kernel", "go.mod"), []byte(kmod), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("banned kernel dep must fail the gate")
	}
	if !strings.Contains(buf.String(), "kernel/go.mod") {
		t.Errorf("output must attribute the finding to kernel/go.mod; got:\n%s", buf.String())
	}
}

func TestRun_T1NestedModuleScanned(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	if err := os.MkdirAll(filepath.Join(dir, "t1", "evil"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "t1", "go.mod"), []byte("module example.com/gate/t1\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	evil := "package evil\n\nimport _ \"github.com/slack-go/slack\"\n\nvar X = 1\n"
	if err := os.WriteFile(filepath.Join(dir, "t1", "evil", "evil.go"), []byte(evil), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("nested t1 module must be scanned")
	}
	if !strings.Contains(buf.String(), "boundary/sdk-in-core") || !strings.Contains(buf.String(), "t1/evil") {
		t.Errorf("output must flag t1/evil SDK use; got:\n%s", buf.String())
	}
}

func TestRun_T1GoModScanned(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	if err := os.MkdirAll(filepath.Join(dir, "t1"), 0o755); err != nil {
		t.Fatal(err)
	}
	tmod := "module example.com/gate/t1\n\ngo 1.27.3\n\nrequire modernc.org/sqlite v1.62.0\n"
	if err := os.WriteFile(filepath.Join(dir, "t1", "go.mod"), []byte(tmod), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("banned t1 dep must fail the gate")
	}
	if !strings.Contains(buf.String(), "t1/go.mod") {
		t.Errorf("output must attribute the finding to t1/go.mod; got:\n%s", buf.String())
	}
}

func TestRun_T1ReplaceAllowed(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	if err := os.MkdirAll(filepath.Join(dir, "t1"), 0o755); err != nil {
		t.Fatal(err)
	}
	tmod := "module example.com/gate/t1\n\ngo 1.27.3\n\nrequire github.com/jackc/pgx/v5 v5.13.0\n\nreplace github.com/PithomLabs/miniapp-studio/kernel => ../kernel\n\nreplace github.com/PithomLabs/miniapp-studio/sdk => ../sdk\n"
	if err := os.WriteFile(filepath.Join(dir, "t1", "go.mod"), []byte(tmod), 0o644); err != nil {
		t.Fatal(err)
	}
	okpkg := "package okpkg\n\nvar X = 1\n"
	if err := os.WriteFile(filepath.Join(dir, "t1", "okpkg.go"), []byte(okpkg), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code != 0 {
		t.Fatalf("allowed t1 replace must pass; got:\n%s", buf.String())
	}
}

func TestRun_TransitiveWiringUsesLister(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	old := listProdDepsFunc
	listProdDepsFunc = func(root string) ([]string, error) {
		return []string{"github.com/jackc/pgx/v5", "github.com/nats-io/nats-server"}, nil
	}
	defer func() { listProdDepsFunc = old }()
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("lister-reported banned dep must fail the gate")
	}
	if !strings.Contains(buf.String(), "deps/denied-transitive") {
		t.Errorf("output must name deps/denied-transitive; got:\n%s", buf.String())
	}
}

func TestListProdDeps_RealTreeClean(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	deps, err := listProdDeps(root)
	if err != nil {
		t.Fatalf("listProdDeps on real tree: %v", err)
	}
	if len(deps) == 0 {
		t.Fatal("expected non-empty prod deps on real tree")
	}
	cfg := policy.DefaultDepConfig()
	if findings := policy.CheckTransitive(deps, cfg); len(findings) != 0 {
		t.Errorf("real tree must have zero transitive findings: %v", findings)
	}
}

func TestRun_BoundaryViolationFails(t *testing.T) {
	dir := writeGateTree(t, gateCleanMod)
	coreDir := filepath.Join(dir, "broker")
	if err := os.MkdirAll(coreDir, 0o755); err != nil {
		t.Fatal(err)
	}
	evil := "package broker\n\nimport _ \"github.com/slack-go/slack\"\n\nvar X = 1\n"
	if err := os.WriteFile(filepath.Join(coreDir, "evil.go"), []byte(evil), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if code := run(dir, &buf); code == 0 {
		t.Fatal("SDK import in core package must exit nonzero")
	}
	if !strings.Contains(buf.String(), "boundary/sdk-in-core") {
		t.Errorf("output must name boundary/sdk-in-core; got:\n%s", buf.String())
	}
}
