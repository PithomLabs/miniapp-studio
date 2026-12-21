package admit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func verifyFixture(t *testing.T, name, digest string) Verdict {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := os.ReadFile(filepath.Join("..", "sdk", "policy", "profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Verify(VerifyRequest{
		SnapshotDigest: digest, Class: "A", ContractVersion: "v3",
		Manifest: raw, SrcDir: filepath.Join("testdata", name),
		Scenarios:            []string{"acceptance/smoke"},
		RuntimeProfile:       profile,
		RuntimeProfileSource: "test",
	})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

const verifyDigest = "sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestVerifyPass(t *testing.T) {
	v := verifyFixture(t, "pass-v3", verifyDigest)
	if v.Verdict != "pass" {
		t.Fatalf("verdict = %+v", v)
	}
	if v.SnapshotDigest != verifyDigest || v.Class != "A" || v.ContractVersion != "v3" {
		t.Fatalf("binding = %+v", v)
	}
	if v.AdmitVersion != AdmitVersion || v.AdmitVersion == "" {
		t.Fatalf("admit version = %q", v.AdmitVersion)
	}
	if len(v.Validators) != 2 {
		t.Fatalf("validators = %+v", v.Validators)
	}
	for _, vr := range v.Validators {
		if vr.Verdict != "pass" || vr.Version != AdmitVersion {
			t.Fatalf("validator = %+v", vr)
		}
	}
	if len(v.Scenarios) != 1 || v.Scenarios[0] != "acceptance/smoke" {
		t.Fatalf("scenarios = %v", v.Scenarios)
	}
}

func TestVerifyAttribution(t *testing.T) {
	// Rule break → v3-admission FAILS, derived-match passes
	// (its contract matches its broken source — comparison
	// judges consistency, not rules).
	v := verifyFixture(t, "fail-v3-permission", verifyDigest)
	if v.Verdict != "fail" {
		t.Fatalf("verdict = %+v", v)
	}
	var adm, der *ValidatorResult
	for i := range v.Validators {
		switch v.Validators[i].Name {
		case "v3-admission":
			adm = &v.Validators[i]
		case "derived-match":
			der = &v.Validators[i]
		}
	}
	if adm == nil || adm.Verdict != "fail" {
		t.Fatalf("admission = %+v", adm)
	}
	if len(adm.Details) != 1 || adm.Details[0].Rule != "v3/permission" {
		t.Fatalf("admission details = %+v", adm.Details)
	}
	if der == nil || der.Verdict != "pass" {
		t.Fatalf("derived = %+v (broken rules must not misattribute here)", der)
	}
	// Declared/derived divergence → derived-match FAILS,
	// admission passes (source is rule-clean).
	v = verifyFixture(t, "fail-derived-mismatch", verifyDigest)
	if v.Verdict != "fail" {
		t.Fatalf("verdict = %+v", v)
	}
	for i := range v.Validators {
		switch v.Validators[i].Name {
		case "v3-admission":
			adm = &v.Validators[i]
		case "derived-match":
			der = &v.Validators[i]
		}
	}
	if adm.Verdict != "pass" {
		t.Fatalf("admission = %+v (divergence must not misattribute here)", adm)
	}
	if der.Verdict != "fail" || len(der.Details) != 1 || der.Details[0].Rule != "derived/mismatch" {
		t.Fatalf("derived = %+v", der)
	}
}

func TestVerifyInputGates(t *testing.T) {
	raw, err := os.ReadFile("testdata/pass-v3/miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	base := VerifyRequest{SnapshotDigest: verifyDigest, Class: "A", ContractVersion: "v3",
		Manifest: raw, SrcDir: "testdata/pass-v3"}
	profile, err := os.ReadFile(filepath.Join("..", "sdk", "policy", "profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	base.RuntimeProfile, base.RuntimeProfileSource = profile, "test"
	for name, mut := range map[string]func(*VerifyRequest){
		"bad digest":   func(r *VerifyRequest) { r.SnapshotDigest = "nope" },
		"empty digest": func(r *VerifyRequest) { r.SnapshotDigest = "" },
		"bad class":    func(r *VerifyRequest) { r.Class = "Z" },
		"bad contract": func(r *VerifyRequest) { r.ContractVersion = "v2" },
		"no manifest":  func(r *VerifyRequest) { r.Manifest = nil },
		"no srcdir":    func(r *VerifyRequest) { r.SrcDir = "" },
		"no profile":   func(r *VerifyRequest) { r.RuntimeProfile = nil },
	} {
		r := base
		mut(&r)
		v, err := Verify(r)
		if err == nil {
			t.Fatalf("%s: accepted (%+v)", name, v)
		}
		if v.Verdict != "fail" {
			t.Fatalf("%s: verdict = %q, want fail", name, v.Verdict)
		}
	}
}

func TestVerifyWarnDisposition(t *testing.T) {
	// Synthetic WARN registration proves the disposition path:
	// warnings appear with emitter+version and never block.
	warnRules["v3/permission"] = true
	defer delete(warnRules, "v3/permission")
	v := verifyFixture(t, "fail-v3-permission", verifyDigest)
	if v.Verdict != "pass" {
		t.Fatalf("verdict = %q, want pass (warn must not block)", v.Verdict)
	}
	var adm *ValidatorResult
	for i := range v.Validators {
		if v.Validators[i].Name == "v3-admission" {
			adm = &v.Validators[i]
		}
	}
	if adm.Verdict != "warn" || len(adm.Details) != 1 {
		t.Fatalf("admission = %+v", adm)
	}
	if adm.Version != AdmitVersion {
		t.Fatalf("warn emitter version = %q", adm.Version)
	}
	if !strings.Contains(adm.Details[0].Message, "Permission") {
		t.Fatalf("warn detail = %+v", adm.Details[0])
	}
}

func TestVerifyDigestBinding(t *testing.T) {
	// The verdict echoes the exact attested digest — no
	// substitution, no normalization surprises.
	other := "sha256:" + strings.Repeat("f", 64)
	v := verifyFixture(t, "pass-v3", other)
	if v.SnapshotDigest != other {
		t.Fatalf("digest = %q, want %q", v.SnapshotDigest, other)
	}
}

// TestVerifyRequiresProfileForClassA is the F02 negative: a Class A
// deployment without a runtime profile must fail, not skip.
func TestVerifyRequiresProfileForClassA(t *testing.T) {
	raw, err := os.ReadFile("testdata/pass-v3/miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	good, err := os.ReadFile(filepath.Join("..", "sdk", "policy", "profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	base := VerifyRequest{SnapshotDigest: verifyDigest, Class: "A", ContractVersion: "v3",
		Manifest: raw, SrcDir: "testdata/pass-v3"}
	if v, err := Verify(base); err == nil || v.Verdict != "fail" {
		t.Fatalf("Class A without a profile accepted: %+v %v", v, err)
	}
	bad := base
	bad.RuntimeProfile, bad.RuntimeProfileSource = []byte(`{}`), "test"
	if v, err := Verify(bad); err == nil || v.Verdict != "fail" {
		t.Fatalf("invalid profile accepted: %+v %v", v, err)
	}
	ok := base
	ok.RuntimeProfile, ok.RuntimeProfileSource = good, "test"
	v, err := Verify(ok)
	if err != nil || v.Verdict != "pass" {
		t.Fatalf("valid profile rejected: %+v %v", v, err)
	}
	if v.RuntimeProfileDigest == "" || v.RuntimeProfileSource != "test" {
		t.Fatalf("profile provenance not recorded: %+v", v)
	}
}
