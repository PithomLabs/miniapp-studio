package secrets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testRegistry(t *testing.T) *Registry {
	t.Helper()
	r, err := NewRegistry([]Variable{
		{Name: "T_SECRET", Scope: ScopeDeployment, Sensitivity: SensitivitySecret, Rotation: "rotating", Consumers: []string{"server"}, Environments: []string{"dev"}},
		{Name: "T_CONFIG", Scope: ScopeDeployment, Sensitivity: SensitivityConfig, Rotation: "static", Default: "dflt", Environments: []string{"dev"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRegistryRejectsSecretsWithDefaults(t *testing.T) {
	if _, err := NewRegistry([]Variable{{Name: "S", Scope: ScopeDeployment, Sensitivity: SensitivitySecret, Rotation: "static", Default: "x", Environments: []string{"dev"}}}); err == nil {
		t.Fatal("secret with default accepted")
	}
}

func TestRegistryRejectsSecretsNamingCLI(t *testing.T) {
	bad := Variable{Name: "S", Scope: ScopeDeployment, Sensitivity: SensitivitySecret, Rotation: "rotating", Consumers: []string{"server", "cli"}, Environments: []string{"dev"}}
	if _, err := NewRegistry([]Variable{bad}); err == nil {
		t.Fatal("secret with cli consumer accepted")
	}
}

func TestRegistryRequiresEnvironments(t *testing.T) {
	bad := Variable{Name: "S", Scope: ScopeDeployment, Sensitivity: SensitivityConfig, Rotation: "static"}
	if _, err := NewRegistry([]Variable{bad}); err == nil {
		t.Fatal("variable without environments accepted")
	}
}

func TestRegistryRejectsDuplicatesAndBadNames(t *testing.T) {
	base := Variable{Name: "S", Scope: ScopeDeployment, Sensitivity: SensitivityConfig, Rotation: "static", Environments: []string{"dev"}}
	if _, err := NewRegistry([]Variable{base, base}); err == nil {
		t.Fatal("duplicate name accepted")
	}
	for _, name := range []string{"", "lower", "HAS-DASH", "HAS SPACE"} {
		bad := base
		bad.Name = name
		if _, err := NewRegistry([]Variable{bad}); err == nil {
			t.Fatalf("invalid name %q accepted", name)
		}
	}
}

func TestParseDotEnvStrictSubset(t *testing.T) {
	reg := testRegistry(t)
	got, err := ParseDotEnv([]byte("# comment\n\nT_SECRET = s3cret value \nT_CONFIG=cfg\n"), reg)
	if err != nil {
		t.Fatalf("valid dotenv rejected: %v", err)
	}
	if got["T_SECRET"] != " s3cret value" || got["T_CONFIG"] != "cfg" {
		t.Fatalf("values = %q", got)
	}
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"export", "export T_CONFIG=x\n", "export"},
		{"no-equals", "T_CONFIG\n", "KEY=VALUE"},
		{"bad-key", "oops=x\n", "invalid key"},
		{"dup", "T_CONFIG=a\nT_CONFIG=b\n", "duplicate key"},
		{"empty", "T_CONFIG=   \n", "empty value"},
		{"unknown", "T_CONFIG=a\nNOPE=b\n", "unknown key"},
	} {
		if _, err := ParseDotEnv([]byte(tc.body), reg); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want substring %q", tc.name, err, tc.want)
		}
	}
	if _, err := ParseDotEnv(make([]byte, MaxDotEnvBytes+1), reg); err == nil {
		t.Error("oversize file accepted")
	}
}

func writeSecretFile(t *testing.T, mode os.FileMode, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadPrecedenceAndConflict(t *testing.T) {
	reg := testRegistry(t)
	t.Setenv("T_SECRET", "from-env")
	t.Setenv("T_SECRET_FILE", "")
	if got, err := reg.Load("T_SECRET", LoadOpts{}); err != nil || got != "from-env" {
		t.Fatalf("env load = %q, %v", got, err)
	}
	f := writeSecretFile(t, 0o600, "from-file\n")
	t.Setenv("T_SECRET_FILE", f)
	if _, err := reg.Load("T_SECRET", LoadOpts{}); err == nil || !strings.Contains(err.Error(), "multiple sources") {
		t.Fatalf("env+file conflict err = %v", err)
	}
	t.Setenv("T_SECRET", "")
	if got, err := reg.Load("T_SECRET", LoadOpts{}); err != nil || got != "from-file" {
		t.Fatalf("file load = %q, %v", got, err)
	}
	t.Setenv("T_SECRET_FILE", "")
	if got, err := reg.Load("T_SECRET", LoadOpts{DotEnv: map[string]string{"T_SECRET": "from-dotenv"}}); err != nil || got != "from-dotenv" {
		t.Fatalf("dotenv load = %q, %v", got, err)
	}
	if got, err := reg.Load("T_CONFIG", LoadOpts{}); err != nil || got != "dflt" {
		t.Fatalf("default load = %q, %v", got, err)
	}
}

func TestLoadConfigFlagButNeverSecretFlag(t *testing.T) {
	reg := testRegistry(t)
	if got, err := reg.Load("T_CONFIG", LoadOpts{FlagValue: "fv", FlagSet: true}); err != nil || got != "fv" {
		t.Fatalf("config flag = %q, %v", got, err)
	}
	if _, err := reg.Load("T_SECRET", LoadOpts{FlagValue: "fv", FlagSet: true}); err == nil || !strings.Contains(err.Error(), "never arrive via a CLI flag") {
		t.Fatalf("secret flag err = %v", err)
	}
	if _, err := reg.Load("UNKNOWN_VAR", LoadOpts{}); err == nil {
		t.Fatal("unknown variable accepted")
	}
}

func TestLoadRefusesWorldReadableFile(t *testing.T) {
	reg := testRegistry(t)
	f := writeSecretFile(t, 0o644, "shh")
	t.Setenv("T_SECRET", "")
	t.Setenv("T_SECRET_FILE", f)
	if _, err := reg.Load("T_SECRET", LoadOpts{}); err == nil || !strings.Contains(err.Error(), "owner-only") {
		t.Fatalf("0644 file err = %v", err)
	}
	if err := CheckFileMode(f); err == nil {
		t.Fatal("CheckFileMode accepted 0644")
	}
	strict := writeSecretFile(t, 0o600, "shh")
	if err := CheckFileMode(strict); err != nil {
		t.Fatalf("0600 rejected: %v", err)
	}
	readonly := writeSecretFile(t, 0o400, "shh")
	if err := CheckFileMode(readonly); err != nil {
		t.Fatalf("0400 rejected: %v", err)
	}
}

func TestStudioRegistryLoads(t *testing.T) {
	reg := StudioRegistry()
	if _, ok := reg.Lookup("STUDIO_DATABASE_URL"); !ok {
		t.Fatal("STUDIO_DATABASE_URL missing")
	}
	if n := len(reg.Names()); n != 14 {
		t.Fatalf("registry size = %d, want 14", n)
	}
	// Completeness: every secret has a Fly destination, no config does.
	got := map[string]bool{}
	for _, name := range reg.FlySecrets() {
		got[name] = true
	}
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		want := v.Sensitivity == SensitivitySecret
		if got[name] != want {
			t.Fatalf("FlySecrets[%s] = %v, want %v", name, got[name], want)
		}
	}
	want := []string{"OPENROUTER_API_KEY", "STUDIO_DATABASE_URL", "STUDIO_GATEWAY_ORG_SECRET", "STUDIO_OWNER_DATABASE_URL"}
	if fmt.Sprint(reg.FlySecrets()) != fmt.Sprint(want) {
		t.Fatalf("FlySecrets = %v, want %v", reg.FlySecrets(), want)
	}
}

// TestProvenanceMatchesLoad proves diagnostics cannot diverge from
// behavior: every source Load honors, Provenance names identically.
func TestProvenanceMatchesLoad(t *testing.T) {
	reg := StudioRegistry()
	file := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(file, []byte("file-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		env, ef    string
		dotenv     map[string]string
		wantSource string
		wantErr    bool
	}{
		{"env", "v", "", nil, "environment", false},
		{"file", "", file, nil, "OPENROUTER_API_KEY_FILE", false},
		{"dotenv", "", "", map[string]string{"OPENROUTER_API_KEY": "v"}, "dotenv", false},
		{"none", "", "", nil, "", false},
		{"conflict", "v", file, nil, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("OPENROUTER_API_KEY", c.env)
			t.Setenv("OPENROUTER_API_KEY_FILE", c.ef)
			src, err := reg.Provenance("OPENROUTER_API_KEY", LoadOpts{DotEnv: c.dotenv})
			if c.wantErr != (err != nil) || (!c.wantErr && src != c.wantSource) {
				t.Fatalf("provenance = %q, %v", src, err)
			}
			_, lerr := reg.Load("OPENROUTER_API_KEY", LoadOpts{DotEnv: c.dotenv})
			if (lerr != nil) != (err != nil) {
				t.Fatalf("Load/Provenance diverge: %v vs %v", lerr, err)
			}
		})
	}
	if _, err := reg.Provenance("NOPE", LoadOpts{}); err == nil {
		t.Fatal("unknown variable accepted")
	}
}

func TestLoadDotEnvFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "e")
	if err := os.WriteFile(p, []byte("OPENROUTER_API_KEY=k\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := LoadDotEnvFile(p, StudioRegistry())
	if err != nil || m["OPENROUTER_API_KEY"] != "k" {
		t.Fatalf("map = %v, %v", m, err)
	}
	loose := filepath.Join(t.TempDir(), "l")
	if err := os.WriteFile(loose, []byte("OPENROUTER_API_KEY=k\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDotEnvFile(loose, StudioRegistry()); err == nil {
		t.Fatal("world-readable dotenv accepted")
	}
	if _, err := LoadDotEnvFile(filepath.Join(t.TempDir(), "missing"), StudioRegistry()); err == nil {
		t.Fatal("missing dotenv accepted")
	}
}

func TestMaterializeForChildren(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	if err := MaterializeForChildren(StudioRegistry(), nil, "OPENROUTER_API_KEY"); err == nil {
		t.Fatal("unconfigured key materialized")
	}
	file := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(file, []byte("file-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENROUTER_API_KEY_FILE", file)
	if err := MaterializeForChildren(StudioRegistry(), nil, "OPENROUTER_API_KEY"); err != nil {
		t.Fatalf("materialize: %v", err)
	}
	if got := os.Getenv("OPENROUTER_API_KEY"); got != "file-key" {
		t.Fatalf("child env = %q", got)
	}
}

func TestLoadRefusesTenantScope(t *testing.T) {
	r, err := NewRegistry([]Variable{
		{Name: "T_TENANT", Scope: ScopeTenant, Sensitivity: SensitivitySecret, Rotation: "rotating", Consumers: []string{"server"}, Environments: []string{"dev"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("T_TENANT", "s3krit")
	if _, err := r.Load("T_TENANT", LoadOpts{}); err == nil || !strings.Contains(err.Error(), "credential broker") {
		t.Errorf("tenant Load err = %v, want broker refusal", err)
	}
	// Provenance stays available: it reports sources, never values.
	if p, err := r.Provenance("T_TENANT", LoadOpts{}); err != nil || p != "environment" {
		t.Errorf("tenant Provenance = %q, %v; want environment source label", p, err)
	}
}
