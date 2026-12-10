package policy

// Package-boundary gate tests (TB4). RED-first: core registry + SDK/engine/driver
// rules must fail until boundary.go implements them.

import (
	"strings"
	"testing"
)

func TestCheckBoundary_SDKInCoreFails(t *testing.T) {
	pkgs := []PackageImports{{
		Dir:     "broker",
		Imports: []string{"github.com/slack-go/slack", "fmt"},
	}}
	findings := CheckBoundary(pkgs, DefaultBoundaryConfig())
	if !strings.Contains(joinMessages(findings), "slack-go") {
		t.Errorf("SDK import in core missed: %s", joinMessages(findings))
	}
	if !strings.Contains(joinMessages(findings), "Technology Boundary") {
		t.Errorf("findings must name the invariant; got: %s", joinMessages(findings))
	}
}

func TestCheckBoundary_SDKInAppPasses(t *testing.T) {
	pkgs := []PackageImports{{
		Dir:     "miniapps/demoapp",
		Imports: []string{"github.com/slack-go/slack"},
	}}
	if findings := CheckBoundary(pkgs, DefaultBoundaryConfig()); len(findings) != 0 {
		t.Errorf("SDK in application package must pass: %s", joinMessages(findings))
	}
}

func TestCheckBoundary_EngineDirectImportFailsOutsideAdapters(t *testing.T) {
	cfg := DefaultBoundaryConfig()
	core := []PackageImports{{
		Dir:     "broker",
		Imports: []string{"github.com/dbos-inc/dbos-transact-golang/dbos"},
	}}
	if findings := CheckBoundary(core, cfg); len(findings) == 0 {
		t.Error("direct engine import outside adapters must fail and did not")
	}
	// DBOS DEFER (G1-08): no DBOS adapter exists — the gate stays
	// but empty. A dbos import fails EVERYWHERE including the
	// removed pilot dir (re-adding an adapter needs the revisit
	// trigger + evaluation ADR + Owner approval).
	defunct := []PackageImports{{
		Dir:     "w1pilot",
		Imports: []string{"github.com/dbos-inc/dbos-transact-golang/dbos"},
	}}
	if findings := CheckBoundary(defunct, cfg); len(findings) == 0 {
		t.Error("dbos import in the removed pilot dir must fail (no adapter) and did not")
	}
	riverDir := []PackageImports{{
		Dir:     "t1/river",
		Imports: []string{"github.com/riverqueue/river", "github.com/riverqueue/river/riverdriver/riverpgxv5"},
	}}
	if findings := CheckBoundary(riverDir, cfg); len(findings) != 0 {
		t.Errorf("river adapter engine imports must pass: %s", joinMessages(findings))
	}
	sdkInRiver := []PackageImports{{
		Dir:     "t1/river",
		Imports: []string{"github.com/slack-go/slack"},
	}}
	if findings := CheckBoundary(sdkInRiver, cfg); len(findings) == 0 {
		t.Error("SDK import in river/ core package must fail and did not")
	}
}

func TestCheckBoundary_T1MustNotImportStudio(t *testing.T) {
	cfg := DefaultBoundaryConfig()
	bad := []PackageImports{{
		Dir:     "t1/observe",
		Imports: []string{"github.com/PithomLabs/miniapp-studio/store"},
	}}
	found := false
	for _, f := range CheckBoundary(bad, cfg) {
		if f.Rule == "boundary/t1-imports-studio" {
			found = true
		}
	}
	if !found {
		t.Error("T1→Studio import must fail boundary/t1-imports-studio and did not")
	}
	good := []PackageImports{{
		Dir:     "t1/observe",
		Imports: []string{"go.opentelemetry.io/otel", "github.com/PithomLabs/miniapp-studio/kernel/idempotency"},
	}}
	for _, f := range CheckBoundary(good, cfg) {
		if f.Rule == "boundary/t1-imports-studio" {
			t.Errorf("approved T1 imports flagged: %s", f.Message)
		}
	}
}

func TestCheckBoundary_DurableIsCore(t *testing.T) {
	cfg := DefaultBoundaryConfig()
	// SDK in durable/ must fail (framework userland stays provider-neutral).
	sdk := []PackageImports{{
		Dir:     "t1/durable",
		Imports: []string{"github.com/slack-go/slack"},
	}}
	if findings := CheckBoundary(sdk, cfg); len(findings) == 0 {
		t.Error("SDK import in durable/ core package must fail and did not")
	}
	// Non-pgx driver in durable/ must fail.
	driver := []PackageImports{{
		Dir:     "t1/durable",
		Imports: []string{"github.com/lib/pq"},
	}}
	if findings := CheckBoundary(driver, cfg); len(findings) == 0 {
		t.Error("non-pgx driver in durable/ must fail and did not")
	}
	// Engine SDK in durable/ must fail (one-way ruling: river imports
	// durable, never the reverse — durable stays engine-agnostic).
	engine := []PackageImports{{
		Dir:     "t1/durable",
		Imports: []string{"github.com/riverqueue/river"},
	}}
	if findings := CheckBoundary(engine, cfg); len(findings) == 0 {
		t.Error("engine import in durable/ must fail and did not")
	}
	// pgx + kernel in durable/ must pass (the stores it actually uses).
	good := []PackageImports{{
		Dir: "t1/durable",
		Imports: []string{
			"github.com/jackc/pgx/v5/pgxpool",
			"github.com/PithomLabs/miniapp-studio/kernel/idempotency",
		},
	}}
	if findings := CheckBoundary(good, cfg); len(findings) != 0 {
		t.Errorf("pgx/kernel in durable/ must pass: %s", joinMessages(findings))
	}
}

func TestCheckBoundary_DriverBeyondPgxFailsInCore(t *testing.T) {
	cfg := DefaultBoundaryConfig()
	bad := []PackageImports{{
		Dir:     "broker",
		Imports: []string{"github.com/lib/pq"},
	}}
	if findings := CheckBoundary(bad, cfg); len(findings) == 0 {
		t.Error("non-pgx driver in core must fail and did not")
	}
	good := []PackageImports{{
		Dir:     "broker",
		Imports: []string{"github.com/jackc/pgx/v5/pgxpool"},
	}}
	if findings := CheckBoundary(good, cfg); len(findings) != 0 {
		t.Errorf("pgx in core must pass: %s", joinMessages(findings))
	}
}
