package policy

import (
	"fmt"
	"strings"
)

// Machines adapter import fence (W15/R2). The Fly Machines
// adapter has two surfaces with different trust: the full
// provision/deploy surface (fly/machines) and the
// secrets-only surface (fly/machines/secrets). Both are
// default-deny: a production package importing either must
// be on the recorded allowlist. W7 credential code uses the
// secrets surface ONLY; W10 deploy code uses the full
// surface; the OD-5 probe uses the full surface. Extending
// an allowlist is a reviewed code change naming the work
// unit that justifies it.
const (
	MachinesAdapterImport = "github.com/PithomLabs/miniapp-studio/fly/machines"
	MachinesSecretsImport = MachinesAdapterImport + "/secrets"
)

// MachinesFenceConfig tunes the machines import fence.
type MachinesFenceConfig struct {
	// AdapterImporters are repo-relative dirs allowed to
	// import fly/machines (W10 deploy paths + OD-5 probe).
	AdapterImporters []string
	// SecretsImporters are repo-relative dirs allowed to
	// import fly/machines/secrets (W7 credential paths).
	SecretsImporters []string
}

// DefaultMachinesFenceConfig carries the current allowlists.
// Adapter: the secrets wrapper (narrowing design) +
// cmd/od5prove (the OD-5 live probe — the sole unproven-
// client holder; W15). Secrets: deploy/creds (the Tier-2
// injector; W7). W10 dirs extend these lists with reason
// when they land (never preemptively).
//
// G4 extensions (2026-12-11, Prompt24): "fly" (G4-01
// MachineRuntime contract composition over MachinesAPI —
// injected API, LiveProof-gated live client unchanged) and
// "deploy" (G4-04/G4-05/G4-06 release orchestration + orphan
// sweep — the W10 deploy paths this fence anticipated). No
// credential custody change: tokens stay operator-injected.
func DefaultMachinesFenceConfig() MachinesFenceConfig {
	return MachinesFenceConfig{
		AdapterImporters: []string{"fly/machines/secrets", "cmd/od5prove", "fly", "deploy"},
		SecretsImporters: []string{"deploy/creds"},
	}
}

// CheckMachinesFence flags production imports of the
// machines surfaces from non-allowlisted dirs. Matches are
// exact import paths (never substrings); dir matching is
// exact-or-under (an allowlisted dir covers its subtree).
func CheckMachinesFence(pkgs []PackageImports, cfg MachinesFenceConfig) []Finding {
	var out []Finding
	for _, p := range pkgs {
		for _, imp := range p.Imports {
			switch imp {
			case MachinesSecretsImport:
				// The adapter package itself never imports
				// its secrets child (one-way: child wraps
				// parent). No self-exemption needed.
				if !underDir(p.Dir, cfg.SecretsImporters) {
					out = append(out, Finding{
						Rule:    "machines-fence",
						Module:  p.Dir,
						Message: fmt.Sprintf("dir %q imports %s but is not on SecretsImporters (W7 credential paths only; extend the allowlist with the justifying work unit)", p.Dir, imp),
					})
				}
			case MachinesAdapterImport:
				if !underDir(p.Dir, cfg.AdapterImporters) {
					out = append(out, Finding{
						Rule:    "machines-fence",
						Module:  p.Dir,
						Message: fmt.Sprintf("dir %q imports %s but is not on AdapterImporters (W10 deploy paths + OD-5 probe only; extend the allowlist with the justifying work unit)", p.Dir, imp),
					})
				}
			default:
				if strings.HasPrefix(imp, MachinesAdapterImport+"/") && imp != MachinesSecretsImport {
					out = append(out, Finding{
						Rule:    "machines-fence",
						Module:  p.Dir,
						Message: fmt.Sprintf("dir %q imports unknown machines subpackage %s (only /secrets exists; new surfaces need a fence rule first)", p.Dir, imp),
					})
				}
			}
		}
	}
	return out
}
