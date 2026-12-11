package policy

// Direct-pool-construction lint tests (TB7). RED-first: unvalidated pool
// construction outside audited files must fail until endpoint.go implements it.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const evilPoolSrc = `package server

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openIt(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, dsn)
}
`

const cleanSrc = `package server

import "context"

func pure(ctx context.Context) error { return nil }
`

func TestFindPoolSites_FlagsDirectConstruction(t *testing.T) {
	sites := FindPoolSites("server/evil.go", []byte(evilPoolSrc))
	if len(sites) != 1 {
		t.Fatalf("expected 1 site, got %d (%v)", len(sites), sites)
	}
	if sites[0].Line <= 0 || !strings.Contains(sites[0].Call, "pgxpool.New") {
		t.Errorf("bad site record: %+v", sites[0])
	}
	if len(FindPoolSites("server/ok.go", []byte(cleanSrc))) != 0 {
		t.Error("clean source must yield zero sites")
	}
}

func TestCheckSites_AllowlistWithJustification(t *testing.T) {
	cfg := EndpointConfig{
		Audited: map[string]string{"dbenv/neon.go": "blessed contract-path constructor"},
	}
	sites := []PoolSite{
		{File: "dbenv/neon.go", Line: 210, Call: "pgxpool.NewWithConfig"},
		{File: "server/sneaky.go", Line: 3, Call: "pgxpool.New"},
	}
	findings := CheckSites(sites, cfg)
	if len(findings) != 1 || !strings.Contains(joinMessages(findings), "server/sneaky.go") {
		t.Errorf("expected exactly the unaudited finding; got: %s", joinMessages(findings))
	}
	if !strings.Contains(joinMessages(findings), "Technology Boundary") {
		t.Errorf("findings must name the invariant; got: %s", joinMessages(findings))
	}
}

func TestFindPoolSites_AliasEvasionCaught(t *testing.T) {
	src := "package s\n\nimport pp \"github.com/jackc/pgx/v5/pgxpool\"\n\nfunc f(ctx context.Context, dsn string) { _, _ = pp.New(ctx, dsn) }\n"
	sites := FindPoolSites("s/a.go", []byte(src))
	if len(sites) != 1 {
		t.Fatalf("aliased pool construction must be caught; got %+v", sites)
	}
}

func TestFindPoolSites_SameNameDifferentPathClean(t *testing.T) {
	src := "package s\n\nimport \"example.com/myapp/sql\"\n\nfunc f(dsn string) { _, _ = sql.Open(dsn) }\n"
	if sites := FindPoolSites("s/a.go", []byte(src)); len(sites) != 0 {
		t.Errorf("same-name different-path must not flag; got %+v", sites)
	}
}

func TestFindPoolSites_DotImportCaught(t *testing.T) {
	src := "package s\n\nimport (\n\t\"context\"\n\t. \"github.com/jackc/pgx/v5/pgxpool\"\n)\n\nfunc f(ctx context.Context, dsn string) { _, _ = New(ctx, dsn) }\n"
	sites := FindPoolSites("s/a.go", []byte(src))
	if len(sites) != 1 {
		t.Fatalf("dot-imported pool construction must be caught; got %+v", sites)
	}
}

func TestScanDir_SkipsTestsAndDotDirs(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("server/evil.go", evilPoolSrc)
	mustWrite("server/evil_test.go", evilPoolSrc)
	mustWrite(".hidden/evil.go", evilPoolSrc)
	mustWrite("plans/evidence/x.go", evilPoolSrc)
	sites, err := ScanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 1 || sites[0].File != "server/evil.go" {
		t.Errorf("expected only server/evil.go; got %+v", sites)
	}
}

// TestFindPoolSites_FlagsPgstoreOpen pins R-TB7-1 lint
// coverage: direct kernel pgstore.Open (unvalidated DSN
// constructor) is a flagged pool site; OpenWithPool is not.
func TestFindPoolSites_FlagsPgstoreOpen(t *testing.T) {
	src := "package s\n\nimport kpgstore \"github.com/PithomLabs/miniapp-studio/kernel/pgstore\"\n\nfunc f(ctx context.Context, dsn string) { _, _ = kpgstore.Open(ctx, dsn) }\n"
	sites := FindPoolSites("s/a.go", []byte(src))
	if len(sites) != 1 || !strings.Contains(sites[0].Call, "pgstore.Open") {
		t.Fatalf("pgstore.Open must be flagged; got %+v", sites)
	}
	ok := "package s\n\nimport kpgstore \"github.com/PithomLabs/miniapp-studio/kernel/pgstore\"\n\nfunc f(ctx context.Context, p any) { _, _ = kpgstore.OpenWithPool(ctx, p) }\n"
	if sites := FindPoolSites("s/b.go", []byte(ok)); len(sites) != 0 {
		t.Fatalf("OpenWithPool must not be flagged; got %+v", sites)
	}
}
