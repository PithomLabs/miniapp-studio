package policy

import (
	"testing"
)

func TestCheckMachinesFence(t *testing.T) {
	cfg := DefaultMachinesFenceConfig()
	// The secrets wrapper importing the parent: allowed.
	ok := CheckMachinesFence([]PackageImports{
		{Dir: "fly/machines/secrets", Imports: []string{MachinesAdapterImport}},
		{Dir: "server", Imports: []string{"fmt"}},
	}, cfg)
	if len(ok) != 0 {
		t.Fatalf("allowed imports flagged: %+v", ok)
	}
	// Random server code importing the adapter: denied.
	bad := CheckMachinesFence([]PackageImports{
		{Dir: "server", Imports: []string{MachinesAdapterImport}},
	}, cfg)
	if len(bad) != 1 || bad[0].Rule != "machines-fence" {
		t.Fatalf("adapter import from server not flagged: %+v", bad)
	}
	// Deploy code importing the secrets surface: denied until
	// W7 allowlists its dirs (default-deny, no preemption).
	bad2 := CheckMachinesFence([]PackageImports{
		{Dir: "cmd/studio", Imports: []string{MachinesSecretsImport}},
	}, cfg)
	if len(bad2) != 1 {
		t.Fatalf("secrets import from cmd/studio not flagged: %+v", bad2)
	}
	// Unknown future subpackage: denied with guidance.
	bad3 := CheckMachinesFence([]PackageImports{
		{Dir: "cmd/studio", Imports: []string{MachinesAdapterImport + "/future"}},
	}, cfg)
	if len(bad3) != 1 {
		t.Fatalf("unknown subpackage not flagged: %+v", bad3)
	}
	// Allowlist extension works (subtree covered).
	cfg2 := cfg
	cfg2.SecretsImporters = []string{"deploy/creds"}
	ok2 := CheckMachinesFence([]PackageImports{
		{Dir: "deploy/creds", Imports: []string{MachinesSecretsImport}},
		{Dir: "deploy/creds/sub", Imports: []string{MachinesSecretsImport}},
	}, cfg2)
	if len(ok2) != 0 {
		t.Fatalf("allowlisted imports flagged: %+v", ok2)
	}
}
