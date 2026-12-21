package admit

// Gate 1 F01 consistency harness, static half.
//
// Parses the SAME runtime fixture file that
// runtime/execb/agent_consistency_test.go binds through the real Host, and
// compares. When AGENT_CONSISTENCY_DUMP is absent the AST half still runs
// (so the fixture is always exercised); the comparison is skipped.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func TestAgentConsistencyAgainstRuntimeDump(t *testing.T) {
	dir, err := filepath.Abs("../runtime/execb")
	if err != nil {
		t.Fatal(err)
	}
	files := []string{"agent_consistency_test.go", "agent_consistency_dot_test.go"}
	caps, findings := loadCapabilityDeclsOpts(dir, "", files, true)
	byName := map[string]DerivedCapability{}
	for _, c := range caps {
		byName[c.Name] = c
	}
	for _, want := range []string{"cap.lit", "cap.zero", "cap.dot"} {
		if _, ok := byName[want]; !ok {
			t.Fatalf("AST extraction omitted %q (runtime binds it): findings=%v caps=%v", want, findings, byName)
		}
	}
	helperRejected := false
	for _, f := range findings {
		if f.Rule == "v3/capability-unresolved" {
			helperRejected = true
		}
	}
	if !helperRejected {
		t.Fatalf("helper-built declaration was not rejected with v3/capability-unresolved: %v", findings)
	}

	dumpPath := os.Getenv("AGENT_CONSISTENCY_DUMP")
	if dumpPath == "" {
		t.Skip("AGENT_CONSISTENCY_DUMP not set: AST half verified; runtime comparison requires the Docker PG18 lane (scripts/admit/consistency.sh)")
	}
	raw, err := os.ReadFile(dumpPath)
	if err != nil {
		t.Fatal(err)
	}
	var runtimeDecls map[string]sdk.CapabilityDeclaration
	if err := json.Unmarshal(raw, &runtimeDecls); err != nil {
		t.Fatalf("dump: %v", err)
	}
	// Only the declarations bound by the consistency fixture are compared
	// (the B1 world binds its own test.mailer).
	for _, name := range []string{"cap.lit", "cap.zero", "cap.dot"} {
		rd, ok := runtimeDecls[name]
		if !ok {
			t.Errorf("runtime dump missing %q", name)
			continue
		}
		c, ok := byName[name]
		if !ok {
			t.Errorf("runtime bound %q but the AST omitted it", name)
			continue
		}
		if got := c.resolvedToSDK(); !reflect.DeepEqual(got, rd) {
			t.Errorf("%s: AST %+v != runtime %+v", name, got, rd)
		}
	}
	if _, ok := runtimeDecls["cap.helper"]; !ok {
		t.Error("runtime dump missing the helper-built declaration (fixture did not run?)")
	}
}
