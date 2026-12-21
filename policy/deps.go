// Package policy implements Technology Boundary enforcement gates (TB3+).
//
// Dependency gate: direct-module denylist over exact path segments (never bare
// substrings, so "pop" flags gobuffalo/pop without flagging invopop/jsonschema),
// replace-directive fail-closed, transitive production-reachability checks,
// test-only leak detection, and checked-in inventory drift.
package policy

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"golang.org/x/mod/modfile"
)

// Module is one go.mod require entry.
type Module struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Indirect bool   `json:"indirect,omitempty"`
}

// Finding is one gate violation. Message names the invariant + approved path.
type Finding struct {
	Rule    string
	Module  string
	Message string
}

// DepConfig tunes the dependency gate.
type DepConfig struct {
	// DenySegments are banned as exact lowercased path segments.
	DenySegments []string
	// Allow lists explicit exceptions; entries matching nothing are stale findings.
	Allow []AllowEntry
	// TestOnly lists module paths permitted only outside production deps.
	TestOnly []string
	// AllowReplace lists reviewed replace directives (module path +
	// reason); unlisted replaces fail, stale entries are flagged.
	AllowReplace []AllowEntry
}

// AllowEntry is an explicit exception with a recorded reason.
type AllowEntry struct {
	Module string
	Reason string
}

// Inventory is the checked-in direct-dependency record.
type Inventory struct {
	Modules []Module `json:"modules"`
}

const policyDoc = "docs/architecture/technology-boundary-policy-v2.md"

// DefaultDepConfig carries the v1 banned-segment set: alternative database
// engines/stores, unapproved queues, workflow engines, and ORM frameworks.
// Matching is exact-segment (lowercased) to avoid substring false positives.
func DefaultDepConfig() DepConfig {
	return DepConfig{
		DenySegments: []string{
			// Alternative database engines / primary stores (real module
			// path segments; see TestCheckDirect_BannedModuleFails).
			"sqlite", "sqlite3", "go-sqlite3", "mysql", "mariadb",
			"mongodb", "mongo-driver", "cockroachdb", "clickhouse",
			"clickhouse-go", "cassandra", "gocql", "scylladb",
			"dynamodb", "firestore", "couchdb", "rethinkdb",
			"rethinkdb-go", "kivik",
			"redis", "go-redis", "redigo", "rueidis", "ledisdb",
			// Unapproved queues / brokers as job substrates.
			"nats-server", "nats.go", "kafka", "kafka-go", "sarama",
			"franz-go", "confluent-kafka-go",
			"amqp", "amqp091-go", "rabbitmq", "pulsar", "pulsar-client-go",
			"nsq", "go-nsq", "beanstalkd", "asynq", "machinery",
			// Unapproved workflow engines.
			"temporalio", "go.temporal.io", "cadence", "conductor",
			"conductor-go", "zeebe", "inngest", "hatchet", "triggerdotdev",
			// ORM frameworks (persistence must stay explicit pgx).
			"gorm", "pop", "ent", "bun", "sqlboiler", "upper.io", "gorp",
		},
		AllowReplace: []AllowEntry{
			// Reviewed RT2/R24: same-repo kernel module, deliberately
			// replaced to the checkout (G7 kept the replace; dropping
			// it for versioned releases is out-of-scope follow-up,
			// not this gate). Stale detection guards removal.
			{Module: "github.com/PithomLabs/miniapp-studio/kernel", Reason: "RT2 reviewed: same-repo pre-publish kernel; see rt2-v1.log"},
			// R-7 Owner-approved 2026-12-20: the SDK is a lower-level
			// same-repository module; runtime and admission share its
			// declaration validator.
			{Module: "github.com/PithomLabs/miniapp-studio/sdk", Reason: "R-7 approved: same-repo authoring module (no cycle)"},
		},
	}
}

// ParseRequires returns every require entry in go.mod bytes.
func ParseRequires(goMod []byte) ([]Module, error) {
	f, err := modfile.Parse("go.mod", goMod, nil)
	if err != nil {
		return nil, fmt.Errorf("policy: parse go.mod: %w", err)
	}
	var out []Module
	for _, r := range f.Require {
		out = append(out, Module{Path: r.Mod.Path, Version: r.Mod.Version, Indirect: r.Indirect})
	}
	return out, nil
}

// DirectOnly keeps direct requires (drift is tracked on direct modules only;
// indirect drift is upstream noise, still scanned transitively by callers).
func DirectOnly(mods []Module) []Module {
	var out []Module
	for _, m := range mods {
		if !m.Indirect {
			out = append(out, m)
		}
	}
	return out
}

// allowedByException reports whether path matches an Allow entry.
func allowedByException(path string, cfg DepConfig) bool {
	for _, a := range cfg.Allow {
		if a.Module == path {
			return true
		}
	}
	return false
}

// deniedSegment returns the banned segment matched by path, or "".
func deniedSegment(path string, cfg DepConfig) string {
	segs := strings.Split(strings.ToLower(path), "/")
	for _, seg := range segs {
		for _, d := range cfg.DenySegments {
			if seg == d {
				return d
			}
		}
	}
	return ""
}

// CheckDirect flags banned direct requires, honoring explicit exceptions and
// reporting stale exceptions.
func CheckDirect(mods []Module, cfg DepConfig) []Finding {
	var out []Finding
	seen := map[string]bool{}
	for _, m := range mods {
		if allowedByException(m.Path, cfg) {
			seen[m.Path] = true
			continue
		}
		if hit := deniedSegment(m.Path, cfg); hit != "" {
			out = append(out, Finding{
				Rule:   "deps/denied",
				Module: m.Path,
				Message: fmt.Sprintf("Technology Boundary violation: module %q matches banned segment %q; "+
					"approved database is Neon PostgreSQL via pgx; approved queues/workflows are River/DBOS "+
					"(see %s)", m.Path, hit, policyDoc),
			})
		}
	}
	for _, a := range cfg.Allow {
		if !seen[a.Module] {
			out = append(out, Finding{
				Rule:   "deps/stale-allow",
				Module: a.Module,
				Message: fmt.Sprintf("Technology Boundary violation: allow entry %q matches no required module; "+
					"remove stale exceptions (see %s)", a.Module, policyDoc),
			})
		}
	}
	return out
}

// CheckTransitive flags banned segments and test-only leaks in a production
// import list (e.g. `go list -deps` over non-test packages). The caller owns
// list construction; this function owns the verdict.
func CheckTransitive(prodDeps []string, cfg DepConfig) []Finding {
	var out []Finding
	for _, p := range prodDeps {
		if allowedByException(p, cfg) {
			continue
		}
		if hit := deniedSegment(p, cfg); hit != "" {
			out = append(out, Finding{
				Rule:   "deps/denied-transitive",
				Module: p,
				Message: fmt.Sprintf("Technology Boundary violation: production import path %q matches banned segment %q "+
					"(see %s)", p, hit, policyDoc),
			})
		}
	}
	for _, t := range cfg.TestOnly {
		for _, p := range prodDeps {
			if p == t || strings.HasPrefix(p, t+"/") {
				out = append(out, Finding{
					Rule:   "deps/test-only-leak",
					Module: p,
					Message: fmt.Sprintf("Technology Boundary violation: test-only module %q reachable from production "+
						"code (see %s)", t, policyDoc),
				})
				break
			}
		}
	}
	return out
}

// CheckReplace fails closed on any replace directive: forks and pins demand
// human review, never silent passage. Reviewed exceptions live in
// cfg.AllowReplace with a recorded reason; stale entries are flagged.
func CheckReplace(goMod []byte, cfg DepConfig) []Finding {
	f, err := modfile.Parse("go.mod", goMod, nil)
	if err != nil {
		return []Finding{{Rule: "deps/unparseable",
			Message: fmt.Sprintf("Technology Boundary violation: cannot parse go.mod: %v", err)}}
	}
	allowed := map[string]bool{}
	for _, a := range cfg.AllowReplace {
		allowed[a.Module] = false
	}
	var out []Finding
	for _, r := range f.Replace {
		if _, ok := allowed[r.Old.Path]; ok {
			allowed[r.Old.Path] = true
			continue
		}
		out = append(out, Finding{
			Rule:   "deps/replace",
			Module: r.Old.Path,
			Message: fmt.Sprintf("Technology Boundary violation: replace directive %s => %s requires recorded "+
				"review (see %s)", r.Old.Path, r.New.Path, policyDoc),
		})
	}
	for _, a := range cfg.AllowReplace {
		if !allowed[a.Module] {
			out = append(out, Finding{
				Rule:   "deps/stale-replace-allow",
				Module: a.Module,
				Message: fmt.Sprintf("Technology Boundary violation: replace allow entry %q matches no replace "+
					"directive; remove stale exceptions (see %s)", a.Module, policyDoc),
			})
		}
	}
	return out
}

// LoadInventory reads the checked-in direct-dependency record.
func LoadInventory(path string) (Inventory, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Inventory{}, fmt.Errorf("policy: load inventory: %w", err)
	}
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return Inventory{}, fmt.Errorf("policy: parse inventory: %w", err)
	}
	return inv, nil
}

// CheckDrift reports added, removed, and version-changed modules against the
// checked-in inventory.
func CheckDrift(current []Module, inv Inventory) []Finding {
	want := map[string]string{}
	for _, m := range inv.Modules {
		want[m.Path] = m.Version
	}
	var out []Finding
	for _, m := range current {
		v, ok := want[m.Path]
		if !ok {
			out = append(out, Finding{Rule: "deps/drift-added", Module: m.Path,
				Message: fmt.Sprintf("Technology Boundary notice: module %q version %s not in inventory; "+
					"record or reject (see %s)", m.Path, m.Version, policyDoc)})
			continue
		}
		if v != m.Version {
			out = append(out, Finding{Rule: "deps/drift-version", Module: m.Path,
				Message: fmt.Sprintf("Technology Boundary notice: module %q moved %s -> %s; record or reject "+
					"(see %s)", m.Path, v, m.Version, policyDoc)})
		}
	}
	have := map[string]bool{}
	for _, m := range current {
		have[m.Path] = true
	}
	for _, m := range inv.Modules {
		if !have[m.Path] {
			out = append(out, Finding{Rule: "deps/drift-removed", Module: m.Path,
				Message: fmt.Sprintf("Technology Boundary notice: inventoried module %q absent; update inventory "+
					"(see %s)", m.Path, policyDoc)})
		}
	}
	return out
}

// CheckStaleReplace flags AllowReplace entries that match no replace
// directive in the supplied go.mod files (stale exceptions weaken the gate
// silently until reviewed).
func CheckStaleReplace(goMods [][]byte, cfg DepConfig) []Finding {
	used := map[string]bool{}
	for _, raw := range goMods {
		f, err := modfile.Parse("go.mod", raw, nil)
		if err != nil {
			continue
		}
		for _, r := range f.Replace {
			used[r.Old.Path] = true
		}
	}
	var out []Finding
	for _, a := range cfg.AllowReplace {
		if !used[a.Module] {
			out = append(out, Finding{
				Rule:   "deps/stale-replace-allow",
				Module: a.Module,
				Message: fmt.Sprintf("Technology Boundary violation: replace allow entry %q matches no replace "+
					"directive; remove stale exceptions (see %s)", a.Module, policyDoc),
			})
		}
	}
	return out
}
