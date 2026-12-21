package admit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	sdkpolicy "github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// TestRepoRuntimePolicyProfileIsFinite makes the runtime policy gate
// mandatory in the ordinary admit suite: the repository's own deployment
// profile must satisfy the same five rules a live executor enforces.
func TestRepoRuntimePolicyProfileIsFinite(t *testing.T) {
	if fs := CheckRuntimePolicy(nil); len(fs) != 1 || fs[0].Rule != "v3/tx-policy" {
		t.Fatalf("empty profile must fail closed with v3/tx-policy, got %v", fs)
	}
	raw, err := os.ReadFile("../sdk/policy/profile.json")
	if err != nil {
		t.Fatalf("read repo policy profile: %v", err)
	}
	if fs := CheckRuntimePolicy(raw); len(fs) != 0 {
		t.Fatalf("repo runtime policy profile is not finite: %v", fs)
	}
}

func TestCheckExEnforcesPresentRuntimeProfile(t *testing.T) {
	manifest, err := os.ReadFile("testdata/pass-v3/miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	// Present but empty: fail closed.
	fs, err := CheckEx(manifest, "testdata/pass-v3", CheckOptions{RuntimeProfile: []byte{}})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, f := range fs {
		if f.Rule == "v3/tx-policy" {
			found = true
		}
	}
	if !found {
		t.Fatalf("empty runtime profile did not produce v3/tx-policy: %v", fs)
	}
	// Nil: skipped, matching existing callers.
	fs, err = CheckEx(manifest, "testdata/pass-v3", CheckOptions{})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, f := range fs {
		if f.Rule == "v3/tx-policy" {
			t.Fatalf("nil profile must skip the policy check: %v", f)
		}
	}
}

func TestResolveRuntimeProfile(t *testing.T) {
	dir := t.TempDir()
	def := []byte(`{"version":1}`)
	if raw, src, err := ResolveRuntimeProfile(dir, def); err != nil || src != "deployment-default" || string(raw) != string(def) {
		t.Fatalf("default: %q %q %v", raw, src, err)
	}
	if _, src, err := ResolveRuntimeProfile(dir, nil); err != nil || src != "none" {
		t.Fatalf("none: %q %v", src, err)
	}
	ws := []byte(`{"version":2}`)
	if err := os.MkdirAll(filepath.Join(dir, "sdk", "policy"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sdk", "policy", "profile.json"), ws, 0o644); err != nil {
		t.Fatal(err)
	}
	if raw, src, err := ResolveRuntimeProfile(dir, def); err != nil || src != "sdk/policy/profile.json" || string(raw) != string(ws) {
		t.Fatalf("workspace must win: %q %q %v", raw, src, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "policy"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "policy", "profile.json"), []byte(`{"version":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ResolveRuntimeProfile(dir, nil); err == nil {
		t.Fatal("ambiguous workspace profiles accepted")
	}
}

// TestRuntimeProfileSchemaMatchesSDK is the F08 drift guard: the admission
// reader and the SDK profile must describe exactly the same JSON schema,
// so a new bounded policy dimension can never be silently ignored.
func TestRuntimeProfileSchemaMatchesSDK(t *testing.T) {
	ta := reflect.TypeOf(runtimeProfile{})
	tb := reflect.TypeOf(sdkpolicy.Profile{})
	if ta.NumField() != tb.NumField() {
		t.Fatalf("field count: admission %d, sdk %d", ta.NumField(), tb.NumField())
	}
	for i := 0; i < ta.NumField(); i++ {
		fa := ta.Field(i)
		fb, ok := tb.FieldByName(fa.Name)
		if !ok {
			t.Fatalf("admission profile field %s missing from sdk/policy.Profile", fa.Name)
		}
		if fa.Tag.Get("json") != fb.Tag.Get("json") {
			t.Errorf("%s json tag: %q != %q", fa.Name, fa.Tag.Get("json"), fb.Tag.Get("json"))
		}
		if fa.Type != fb.Type {
			t.Errorf("%s type: %v != %v", fa.Name, fa.Type, fb.Type)
		}
	}
}

func TestCheckRuntimePolicyRejectsUnknownField(t *testing.T) {
	raw, err := os.ReadFile("../sdk/policy/profile.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["future_permissive_dimension"] = 0
	mutated, _ := json.Marshal(doc)
	if fs := CheckRuntimePolicy(mutated); len(fs) != 1 {
		t.Fatalf("unknown policy field accepted: %v", fs)
	}
}
