package connector

// Descriptor contract tests (G1-11): validation accepts one
// complete entry and rejects every malformed/unscoped/unverified
// shape; the package stays stdlib-only (Layer 2 contract purity:
// availability/descriptor code must never import grants, fx,
// providers, or any framework implementation).

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func validDescriptor() Descriptor {
	return Descriptor{
		ID:           "example.catalog.probe",
		APIVersion:   1,
		Purpose:      "contract-shape probe (test fixture, not a supported Capability)",
		Input:        "ProbeRequest",
		Output:       "ProbeResult",
		Roles:        []CapRole{CapRole2b},
		Grants:       "scope probe:read, 1h expiry, revocation honored",
		Effect:       EffectReadOnlyExternal,
		Targets:      []string{"machine"},
		Lifecycle:    "5s deadline, cancel-safe, no cleanup",
		Outcomes:     "ok/not-found; never Unknown",
		Policy:       []string{"EX-01"},
		Verification: "descriptor_test.go",
		Owner:        "test",
	}
}

func TestDescriptorValidate(t *testing.T) {
	if err := validDescriptor().Validate(); err != nil {
		t.Fatalf("valid descriptor rejected: %v", err)
	}
	cases := map[string]func(*Descriptor){
		"un namespaced ID":     func(d *Descriptor) { d.ID = "flat" },
		"empty ID":             func(d *Descriptor) { d.ID = "" },
		"zero version":         func(d *Descriptor) { d.APIVersion = 0 },
		"empty purpose":        func(d *Descriptor) { d.Purpose = " " },
		"no roles":             func(d *Descriptor) { d.Roles = nil },
		"unknown role":         func(d *Descriptor) { d.Roles = []CapRole{"role-9"} },
		"no grants":            func(d *Descriptor) { d.Grants = "" },
		"unknown effect class": func(d *Descriptor) { d.Effect = "quantum" },
		"no outcomes":          func(d *Descriptor) { d.Outcomes = "" },
		"no policy binding":    func(d *Descriptor) { d.Policy = nil },
		"no verification":      func(d *Descriptor) { d.Verification = "" },
		"no owner":             func(d *Descriptor) { d.Owner = "" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			d := validDescriptor()
			mut(&d)
			if err := d.Validate(); err == nil {
				t.Fatalf("%s accepted", name)
			}
		})
	}
}

func TestCapabilityContractVersion(t *testing.T) {
	if CapabilityContractVersion != 1 {
		t.Fatalf("contract version = %d (amend deliberately with compat analysis)", CapabilityContractVersion)
	}
}

// TestConnectorStdlibOnly pins Layer 2 contract purity: non-test
// connector/ sources import stdlib only (no dots in import paths
// — every external module path contains one). A grants/fx/
// provider/framework import here would collapse the layer
// separation the contract exists to preserve.
func TestConnectorStdlibOnly(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	dir := filepath.Dir(file)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(p, ".") {
				t.Errorf("%s imports %q (connector/ must stay stdlib-only)", name, p)
			}
		}
	}
}
