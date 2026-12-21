package policy

// Technology Boundary dependency gate: tests-first (TB3).
// Negative tests below must FAIL until deps.go implements detection;
// TestRealGoModPassesGate passes vacuously on stubs by design (it proves
// no false positives only once the negatives prove detection is real).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureDirtyMod = `module example.com/fixture

go 1.27.3

require (
	github.com/jackc/pgx/v5 v5.13.0
	modernc.org/sqlite v1.62.0
	go.temporal.io/sdk v1.0.0
	github.com/mattn/go-sqlite3 v1.14.22
	github.com/segmentio/kafka-go v0.4.0
)

replace github.com/jackc/pgx/v5 => github.com/fork/pgx v5.13.0
`

const fixtureCleanMod = `module example.com/fixture

go 1.27.3

require (
	github.com/jackc/pgx/v5 v5.13.0
	github.com/dbos-inc/dbos-transact-golang v1.9.0
	github.com/riverqueue/river v0.0.0
)
`

func TestCheckDirect_BannedModuleFails(t *testing.T) {
	mods, err := ParseRequires([]byte(fixtureDirtyMod))
	if err != nil {
		t.Fatalf("ParseRequires: %v", err)
	}
	findings := CheckDirect(mods, DefaultDepConfig())
	joined := joinMessages(findings)
	for _, want := range []string{"modernc.org/sqlite", "go.temporal.io/sdk", "mattn/go-sqlite3", "segmentio/kafka-go"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing finding for %q; got: %s", want, joined)
		}
	}
	if !strings.Contains(joined, "Technology Boundary") {
		t.Errorf("findings must name the invariant; got: %s", joined)
	}
}

func TestCheckDirect_AllowedInfraPasses(t *testing.T) {
	mods, err := ParseRequires([]byte(fixtureCleanMod))
	if err != nil {
		t.Fatalf("ParseRequires: %v", err)
	}
	if findings := CheckDirect(mods, DefaultDepConfig()); len(findings) != 0 {
		t.Errorf("clean fixture must pass, got: %s", joinMessages(findings))
	}
}

func TestCheckDirect_SegmentBoundaryDoesNotFlagInvopop(t *testing.T) {
	// "pop" as a banned ORM segment (gobuffalo/pop) must not match the
	// "invopop" segment of a legitimate transitive dependency.
	mods := []Module{{Path: "github.com/invopop/jsonschema", Version: "v0.14.0"}}
	if findings := CheckDirect(mods, DefaultDepConfig()); len(findings) != 0 {
		t.Errorf("segment-boundary false positive: %s", joinMessages(findings))
	}
	mods = []Module{{Path: "github.com/gobuffalo/pop", Version: "v6.0.0"}}
	if findings := CheckDirect(mods, DefaultDepConfig()); len(findings) == 0 {
		t.Error("gobuffalo/pop must be flagged and was not")
	}
}

func TestCheckDirect_AllowSuppressesAndStaleFails(t *testing.T) {
	mods := []Module{{Path: "github.com/gobuffalo/pop", Version: "v6.0.0"}}
	cfg := DefaultDepConfig()
	cfg.Allow = []AllowEntry{{Module: "github.com/gobuffalo/pop", Reason: "grandfathered test-only"}}
	if findings := CheckDirect(mods, cfg); len(findings) != 0 {
		t.Errorf("matching allow entry must suppress: %s", joinMessages(findings))
	}
	cfg.Allow = []AllowEntry{{Module: "github.com/gone/missing", Reason: "stale"}}
	found := false
	for _, f := range CheckDirect(mods, cfg) {
		if f.Rule == "deps/stale-allow" {
			found = true
		}
	}
	if !found {
		t.Error("stale allow entry must produce deps/stale-allow and did not")
	}
}

func TestCheckReplace_FailsClosed(t *testing.T) {
	// No allow entries: pins fail-closed on unlisted replaces.
	cfg := DepConfig{DenySegments: DefaultDepConfig().DenySegments}
	if findings := CheckReplace([]byte(fixtureDirtyMod), cfg); len(findings) == 0 {
		t.Error("replace directive must fail closed and did not")
	}
	if findings := CheckReplace([]byte(fixtureCleanMod), cfg); len(findings) != 0 {
		t.Errorf("clean module must pass replace check: %s", joinMessages(findings))
	}
}

func TestCheckReplace_AllowlistWithReason(t *testing.T) {
	cfg := DefaultDepConfig()
	cfg.AllowReplace = []AllowEntry{{Module: "github.com/jackc/pgx/v5", Reason: "reviewed fork pin"}}
	if findings := CheckReplace([]byte(fixtureDirtyMod), cfg); len(findings) != 0 {
		t.Errorf("reviewed replace must pass: %s", joinMessages(findings))
	}
	cfg.AllowReplace = []AllowEntry{{Module: "github.com/gone/missing", Reason: "stale"}}
	found := false
	for _, f := range CheckStaleReplace([][]byte{[]byte(fixtureCleanMod)}, cfg) {
		if f.Rule == "deps/stale-replace-allow" {
			found = true
		}
	}
	if !found {
		t.Error("stale replace allow entry must be flagged and was not")
	}
}

func TestCheckTransitive_BannedProdDepFails(t *testing.T) {
	prod := []string{"github.com/jackc/pgx/v5", "github.com/nats-io/nats-server"}
	findings := CheckTransitive(prod, DefaultDepConfig())
	if !strings.Contains(joinMessages(findings), "nats-io") {
		t.Errorf("transitive banned prod dep missed: %s", joinMessages(findings))
	}
}

func TestCheckTransitive_TestOnlyLeakFails(t *testing.T) {
	cfg := DefaultDepConfig()
	cfg.TestOnly = []string{"github.com/stretchr/testify"}
	prod := []string{"github.com/stretchr/testify"}
	if findings := CheckTransitive(prod, cfg); len(findings) == 0 {
		t.Error("test-only module in prod deps must fail and did not")
	}
	prod = []string{"github.com/jackc/pgx/v5"}
	if findings := CheckTransitive(prod, cfg); len(findings) != 0 {
		t.Errorf("clean prod deps must pass: %s", joinMessages(findings))
	}
}

func TestCheckDrift_AddedRemovedReported(t *testing.T) {
	inv := Inventory{Modules: []Module{{Path: "github.com/jackc/pgx/v5", Version: "v5.13.0"}}}
	current := []Module{
		{Path: "github.com/jackc/pgx/v5", Version: "v5.14.0"},
		{Path: "github.com/new/dep", Version: "v1.0.0"},
	}
	findings := CheckDrift(current, inv)
	joined := joinMessages(findings)
	for _, want := range []string{"new/dep", "v5.13.0", "v5.14.0"} {
		if !strings.Contains(joined, want) {
			t.Errorf("drift finding missing %q; got: %s", want, joined)
		}
	}
	if findings := CheckDrift(inv.Modules, inv); len(findings) != 0 {
		t.Errorf("identical inventory must not drift: %s", joinMessages(findings))
	}
}

func TestInventoryMatchesRealGoMod(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	mods, err := ParseRequires(raw)
	if err != nil {
		t.Fatalf("ParseRequires: %v", err)
	}
	inv, err := LoadInventory(filepath.Join("testdata", "inventory-v1.json"))
	if err != nil {
		t.Fatalf("LoadInventory: %v", err)
	}
	if findings := CheckDrift(DirectOnly(mods), inv); len(findings) != 0 {
		t.Errorf("checked-in inventory drifted from go.mod: %s", joinMessages(findings))
	}
}

func TestRealGoModPassesGate(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	mods, err := ParseRequires(raw)
	if err != nil {
		t.Fatalf("ParseRequires: %v", err)
	}
	if findings := CheckDirect(mods, DefaultDepConfig()); len(findings) != 0 {
		t.Errorf("real go.mod must pass direct gate: %s", joinMessages(findings))
	}
	if findings := CheckReplace(raw, DefaultDepConfig()); len(findings) != 0 {
		t.Errorf("real go.mod must pass replace gate: %s", joinMessages(findings))
	}
}

func joinMessages(findings []Finding) string {
	var b strings.Builder
	for _, f := range findings {
		b.WriteString(f.Rule)
		b.WriteString(":")
		b.WriteString(f.Module)
		b.WriteString(":")
		b.WriteString(f.Message)
		b.WriteString("\n")
	}
	return b.String()
}
