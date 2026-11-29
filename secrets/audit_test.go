package secrets

import (
	"strings"
	"testing"
)

// Slice 1 audit: the canonical inventory must satisfy the
// classification contract — every secret has a Fly destination and no
// local-only requirement, no secret names the CLI, every entry covers
// its environments, and provider credentials live outside Studio.
func TestStudioRegistryClassification(t *testing.T) {
	reg := StudioRegistry()
	fly := map[string]bool{}
	for _, name := range reg.FlySecrets() {
		fly[name] = true
	}
	for _, name := range reg.Names() {
		v, ok := reg.Lookup(name)
		if !ok {
			t.Fatalf("Names lists unknown %q", name)
		}
		if v.Sensitivity == SensitivitySecret && !fly[name] {
			t.Errorf("secret %s has no Fly destination", name)
		}
		if v.Sensitivity == SensitivitySecret {
			for _, c := range v.Consumers {
				if c == "cli" {
					t.Errorf("secret %s names cli consumer", name)
				}
			}
		}
		if len(v.Environments) == 0 {
			t.Errorf("%s declares no environments", name)
		}
		// No local-only secret path may be required to boot on Fly:
		// every secret resolves from env (which Fly injects at boot),
		// never from a mandatory local file.
		if v.Sensitivity == SensitivitySecret && strings.HasSuffix(name, "_FILE") {
			t.Errorf("secret %s is file-shaped; Fly boots from env", name)
		}
	}
	wantSecrets := map[string]bool{
		"STUDIO_DATABASE_URL":       true,
		"STUDIO_OWNER_DATABASE_URL": true,
		"STUDIO_GATEWAY_ORG_SECRET": true,
		"OPENROUTER_API_KEY":        true,
	}
	if len(fly) != len(wantSecrets) {
		t.Fatalf("FlySecrets = %v, want exactly %v", fly, wantSecrets)
	}
	for name := range wantSecrets {
		if !fly[name] {
			t.Errorf("FlySecrets missing %s", name)
		}
	}
	// Provider credentials (GitHub) live in the Connectors store, never
	// in this registry: assert the registry holds no provider keys.
	for _, name := range reg.Names() {
		upper := strings.ToUpper(name)
		if strings.Contains(upper, "GITHUB") {
			t.Errorf("registry holds provider credential %s; Connectors owns it", name)
		}
	}
	// The delegation credential is a config-class path: the CLI holds a
	// file reference, and the target is mode-audited at use.
	v, ok := reg.Lookup("STUDIO_OPERATOR_TOKEN_FILE")
	if !ok {
		t.Fatal("STUDIO_OPERATOR_TOKEN_FILE not registered")
	}
	if v.Sensitivity != SensitivityConfig {
		t.Errorf("operator token file sensitivity = %q, want config (path, audited target)", v.Sensitivity)
	}
}
