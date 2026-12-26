package policy

import (
	"fmt"
	"strings"
)

// PackageImports is one repo package with its non-test imports.
//
// NOTE (residual, TB4): test-file imports are out of scope for v1. A core
// package's _test.go importing a banned segment is not flagged here; module
// presence is still governed by the TB3 dependency gate. Extending this scan
// to TestImports is future work, not a silent pass — this comment is the record.
type PackageImports struct {
	Dir     string
	Imports []string
}

// BoundaryConfig tunes the package-boundary gate.
type BoundaryConfig struct {
	// CorePrefixes are repo-relative dirs constituting framework core.
	CorePrefixes []string
	// AdapterDirs may hold direct engine imports (centralized adapters).
	AdapterDirs []string
	// SDKPrefixes are provider-SDK module prefixes banned from core.
	SDKPrefixes []string
	// DriverSegments reuses dep deny segments for non-pgx drivers in core.
	DriverSegments []string
}

// DefaultBoundaryConfig carries the v1 core registry. Sprites/MCP transport
// SDKs are deliberately absent from SDKPrefixes: transport is not a provider
// integration.
func DefaultBoundaryConfig() BoundaryConfig {
	return BoundaryConfig{
		// Directories outside CorePrefixes are application code or
		// independently maintained extension libraries; they may use
		// provider SDKs. Core framework packages may not.
		CorePrefixes: []string{
			"kernel", "admit",
			"dbenv", "secrets", "broker",
			// v0.1.0 T1HOME: reusable app mechanics are framework
			// core (SDK/driver bans apply). Covers t1/river +
			// t1/durable (relocated by WU-RIVER-MOVE).
			"t1",
		},
		// DBOS: DEFERRED (G1-08 ratification). The w1pilot
		// grandfathered adapter was removed with the pilot (A2);
		// NO DBOS adapter exists — dbos-inc imports fail in every
		// directory (the gate stays, empty). Re-adding one needs
		// the revisit trigger + evaluation ADR + Owner approval.
		// t1/river is the approved River adapter (decision1.md RT
		// track, relocated by WU-RIVER-MOVE): engine imports
		// allowed here and only here. t1/durable is core but NOT
		// an adapter (decision1.md WU-RTD): the one-way ruling
		// (river imports durable, never the reverse) is enforced
		// by rule (b) below.
		AdapterDirs: []string{"t1/river"},
		SDKPrefixes: []string{
			"github.com/slack-go/",
			"github.com/google/go-github/",
			"github.com/stripe/stripe-go",
			"github.com/twilio/twilio-go/",
			"github.com/sendgrid/sendgrid-go/",
			"github.com/resend/resend-go/",
			"github.com/box/box-go-sdk",
			"github.com/intercom/intercom-go/",
			"github.com/hubspot/hubspot-api-go/",
			// ADR-0024: agent framework + model provider integrations
			// stay out of core. The eino prefix also matches
			// eino-ext/* provider paths; eino-contrib lives under
			// its own org and needs its own entry (F-003).
			"github.com/cloudwego/eino",
			"github.com/eino-contrib",
			"github.com/meguminnnnnnnnn/go-openai",
			"github.com/anthropics/",
			"google.golang.org/genai",
			"github.com/deepgram/deepgram-go-sdk",
			"github.com/elevenlabs/elevenlabs-go",
		},
		DriverSegments: []string{
			"sqlite", "sqlite3", "mysql", "mariadb", "pq", "mssql",
			"godror", "clickhouse", "mongo-driver",
		},
	}
}

func underDir(dir string, prefixes []string) bool {
	for _, p := range prefixes {
		if dir == p || strings.HasPrefix(dir, p+"/") {
			return true
		}
	}
	return false
}

// isStudioProperImport reports whether an import path is a Studio
// control-plane package: under miniapp-studio/ but outside the
// kernel and t1 subtrees (kernel is t1's pinned leaf dependency;
// t1's own subtree is self-imports). Segment-exact. The subtree
// list duplicates the admit carve-out by design (policy must not
// import admit — layering); keep them in sync.
func isStudioProperImport(p string) bool {
	if !strings.HasPrefix(p, "github.com/PithomLabs/miniapp-studio/") {
		return false
	}
	for _, m := range []string{
		"github.com/PithomLabs/miniapp-studio/kernel",
		"github.com/PithomLabs/miniapp-studio/t1",
	} {
		if p == m || strings.HasPrefix(p, m+"/") {
			return false
		}
	}
	return true
}

func hasPathPrefix(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func hasSegment(path string, segments []string) string {
	for _, seg := range strings.Split(strings.ToLower(path), "/") {
		for _, s := range segments {
			if seg == s {
				return s
			}
		}
	}
	return ""
}

// CheckBoundary enforces: (a) no provider SDKs in core packages; (b) direct
// engine imports (dbos-inc, riverqueue) only in adapter dirs, repo-wide;
// (c) no non-pgx drivers in core. Application packages may use SDKs freely.
func CheckBoundary(pkgs []PackageImports, cfg BoundaryConfig) []Finding {
	var out []Finding
	for _, p := range pkgs {
		core := underDir(p.Dir, cfg.CorePrefixes)
		adapter := underDir(p.Dir, cfg.AdapterDirs)
		for _, imp := range p.Imports {
			if core && hasPathPrefix(imp, cfg.SDKPrefixes) {
				out = append(out, Finding{
					Rule:   "boundary/sdk-in-core",
					Module: p.Dir + ":" + imp,
					Message: fmt.Sprintf("Technology Boundary violation: provider SDK %q imported by core package %q; "+
						"provider integrations belong in application or extension libraries (see %s)", imp, p.Dir, policyDoc),
				})
			}
			if !adapter && isDirectEngineImport(imp) {
				out = append(out, Finding{
					Rule:   "boundary/engine-direct",
					Module: p.Dir + ":" + imp,
					Message: fmt.Sprintf("Technology Boundary violation: direct engine import %q outside centralized "+
						"adapters; depend on framework contracts, not engine SDKs (see %s)", imp, policyDoc),
				})
			}
			if core && !adapter {
				if hit := hasSegment(imp, cfg.DriverSegments); hit != "" {
					out = append(out, Finding{
						Rule:   "boundary/driver",
						Module: p.Dir + ":" + imp,
						Message: fmt.Sprintf("Technology Boundary violation: non-pgx driver %q in core package %q "+
							"(see %s)", imp, p.Dir, policyDoc),
					})
				}
			}
			// v0.1.0 WU-RIVER-MOVE: reusable app mechanics must not
			// depend on the Studio control plane. PackageImports
			// carries non-test imports only, so this fires on
			// production code; test-only Studio-harness imports
			// (live conformance) stay permitted and documented.
			// G7 carve-out: kernel and t1 live under
			// miniapp-studio/ but are NOT the control plane
			// (kernel is t1's pinned leaf dependency; t1's own
			// subtree is self-imports), so they are excluded
			// here — same carve-out as the admit handoff
			// boundary. Segment-exact: lookalikes do not match.
			if underDir(p.Dir, []string{"t1"}) && isStudioProperImport(imp) {
				out = append(out, Finding{
					Rule:   "boundary/t1-imports-studio",
					Module: p.Dir + ":" + imp,
					Message: fmt.Sprintf("Technology Boundary violation: T1 package %q imports Studio package %q; "+
						"T1 depends on kernel/stdlib/approved deps only (see %s)", p.Dir, imp, policyDoc),
				})
			}
		}
	}
	return out
}

// isDirectEngineImport matches engine SDK paths. Framework contract paths
// (PithomLabs/miniapp/...) are the blessed route and never match here.
func isDirectEngineImport(imp string) bool {
	return strings.HasPrefix(imp, "github.com/dbos-inc/") ||
		strings.HasPrefix(imp, "github.com/riverqueue/")
}
