package execb

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// TestDeclaredCapabilitiesOnlyInAllowlistedFiles is the F11 structural gate,
// repository-wide: the accessor is descriptive and must not appear on any
// execution/decision path anywhere in the tree. Real class coverage comes
// from the bound-declaration harness (agent_consistency_test.go on PG18), not
// from a synthetic map.
func TestDeclaredCapabilitiesOnlyInAllowlistedFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	allowed := map[string]bool{
		filepath.Join("runtime", "execb", "declarations.go"):           true,
		filepath.Join("runtime", "execb", "declarations_test.go"):      true,
		filepath.Join("runtime", "execb", "agent_consistency_test.go"): true,
	}
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(raw), "DeclaredCapabilities(") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !allowed[rel] {
			t.Errorf("%s references DeclaredCapabilities; it is descriptive-only and must not gate execution", rel)
		}
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
}

// TestBindCollisionLeavesNoPartialState is the F03 regression: a rejected
// cross-type bind must leave every observable entry and value unchanged.
// Maps holding func fields are compared by keys/declarations, not bytes.
func TestBindCollisionLeavesNoPartialState(t *testing.T) {
	h := &Host{
		caps:     map[string]boundCapability{"dup": {}},
		readCaps: map[string]readCapability{},
		declOf: map[string]sdk.CapabilityDeclaration{
			"dup": {Name: "dup", Kind: sdk.CapabilityMutatingEffect},
		},
		boundGen: map[string]uint64{"dup": 0},
		conns:    map[string]*fx.Conn{},
	}
	beforeDecl := map[string]sdk.CapabilityDeclaration{}
	for k, v := range h.declOf {
		beforeDecl[k] = v
	}
	beforeCaps, beforeReads, beforeGen := len(h.caps), len(h.readCaps), len(h.boundGen)

	err := BindReadCapability(h, &consistencyRead{id: "dup"}, sdk.CapabilityDeclaration{
		Name: "dup", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
	}, &fx.Conn{})
	if err == nil {
		t.Fatal("cross-type collision accepted")
	}
	if len(h.caps) != beforeCaps || len(h.readCaps) != beforeReads || len(h.boundGen) != beforeGen {
		t.Fatalf("maps changed on rejection: caps=%d reads=%d gen=%d", len(h.caps), len(h.readCaps), len(h.boundGen))
	}
	for k, v := range beforeDecl {
		if got, ok := h.declOf[k]; !ok || got != v {
			t.Fatalf("declOf changed on rejection: %v", h.declOf)
		}
	}
}

// TestCapabilityRebindPolicy pins both sides of the generation seam: a
// conflicting duplicate in one generation is rejected, while a newer
// generation may replace it. Cross-type, Name and Kind changes never pass.
func TestCapabilityRebindPolicy(t *testing.T) {
	h := &Host{
		caps:     map[string]boundCapability{},
		readCaps: map[string]readCapability{},
		declOf:   map[string]sdk.CapabilityDeclaration{},
		boundGen: map[string]uint64{},
		conns:    map[string]*fx.Conn{},
	}
	decl := sdk.CapabilityDeclaration{Name: "cap.a", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}}
	h.declOf["cap.a"] = decl
	h.caps["cap.a"] = boundCapability{}
	h.boundGen["cap.a"] = 0

	conflict := decl
	conflict.Idempotency.Scope = "x"
	if err := h.capabilityRebind("cap.a", conflict, false); err == nil {
		t.Fatal("same-generation conflicting duplicate accepted")
	}
	if err := h.capabilityRebind("cap.a", decl, false); err != nil {
		t.Fatalf("identical redeclaration rejected: %v", err)
	}
	h.beginDeployment()
	if err := h.capabilityRebind("cap.a", conflict, false); err != nil {
		t.Fatalf("new-generation replacement rejected: %v", err)
	}
	h.beginDeployment()
	renamed := conflict
	renamed.Name = "cap.b"
	if err := h.capabilityRebind("cap.a", renamed, false); err == nil {
		t.Fatal("name change accepted")
	}
	readDecl := sdk.CapabilityDeclaration{Name: "cap.a", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}}
	if err := h.capabilityRebind("cap.a", readDecl, true); err == nil {
		t.Fatal("cross-type collision accepted")
	}
}
