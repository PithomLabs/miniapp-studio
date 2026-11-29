package w1pilot

import (
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/registry"
)

func TestInputValidation(t *testing.T) {
	good := Input{Tenant: "t1", Entity: "lead-9", Wait: WaitApproval, TimeoutSecs: 3600, IdemKey: "k1"}
	if err := good.validate(); err != nil {
		t.Fatalf("good input rejected: %v", err)
	}
	bad := []Input{
		{Tenant: "", Entity: "e", Wait: WaitApproval, TimeoutSecs: 1, IdemKey: "k"},
		{Tenant: "t\x00", Entity: "e", Wait: WaitApproval, TimeoutSecs: 1, IdemKey: "k"},
		{Tenant: "t", Entity: "bad entity!", Wait: WaitApproval, TimeoutSecs: 1, IdemKey: "k"},
		{Tenant: "t", Entity: "e", Wait: "naptime", TimeoutSecs: 1, IdemKey: "k"},
		{Tenant: "t", Entity: "e", Wait: WaitApproval, TimeoutSecs: 0, IdemKey: "k"},
		{Tenant: "t", Entity: "e", Wait: WaitApproval, TimeoutSecs: MaxTimeoutSecs + 1, IdemKey: "k"},
		{Tenant: "t", Entity: "e", Wait: WaitApproval, TimeoutSecs: 1, IdemKey: ""},
	}
	for i, in := range bad {
		if err := in.validate(); err == nil {
			t.Errorf("case %d accepted", i)
		}
	}
}

func TestRunIDDeterministic(t *testing.T) {
	base := Input{Tenant: "t1", Entity: "lead-9", Wait: WaitApproval, TimeoutSecs: 3600, IdemKey: "k1"}
	a, b := RunIDFor(base), RunIDFor(base)
	if a != b || !strings.HasPrefix(a, "w1-") || len(a) != 35 {
		t.Fatalf("runID = %q", a)
	}
	muts := []Input{
		{Tenant: "t2", Entity: "lead-9", Wait: WaitApproval, TimeoutSecs: 3600, IdemKey: "k1"},
		{Tenant: "t1", Entity: "lead-8", Wait: WaitApproval, TimeoutSecs: 3600, IdemKey: "k1"},
		{Tenant: "t1", Entity: "lead-9", Wait: WaitPayment, TimeoutSecs: 3600, IdemKey: "k1"},
		{Tenant: "t1", Entity: "lead-9", Wait: WaitApproval, TimeoutSecs: 3600, IdemKey: "k2"},
	}
	for _, m := range muts {
		if RunIDFor(m) == a {
			t.Errorf("runID insensitive to %+v", m)
		}
	}
	// Timeout is deliberately excluded: same logical wait, one ID.
	same := base
	same.TimeoutSecs = 7200
	if RunIDFor(same) != a {
		t.Error("runID varies with timeout")
	}
}

func TestValidatePayload(t *testing.T) {
	if err := validatePayload(`{"decision":"approved"}`); err != nil {
		t.Fatalf("good payload rejected: %v", err)
	}
	for name, p := range map[string]string{
		"empty":   "",
		"huge":    `"` + strings.Repeat("x", MaxPayloadBytes) + `"`,
		"notjson": `approved!`,
		"secret":  `{"k":"sk-test-FAKECANARY0123456789abcdef"}`,
		"dsn":     `{"k":"POSTGRES://u:p@h/db"}`,
	} {
		if err := validatePayload(p); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestManifestRegisters(t *testing.T) {
	mf := Manifest()
	impl := Implementation()
	if err := mf.Validate(); err != nil {
		t.Fatalf("manifest invalid: %v", err)
	}
	digest, err := contract.ProfileDigest(mf)
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New()
	env := contract.ReleaseEnvelope{Manifest: digest, Implementation: impl.Build, Build: impl.Build}
	if err := reg.Register(mf, impl, env); err != nil {
		t.Fatalf("register: %v", err)
	}
	gotMF, gotImpl, err := reg.Resolve(FamilyID, CompatVersion)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(gotMF.Tools) != 3 || len(gotImpl.Workflows) != 3 {
		t.Fatalf("tools=%d workflows=%d", len(gotMF.Tools), len(gotImpl.Workflows))
	}
}

// TestAdvisoryKeyIsStableAndSeparated pins the lock-key contract
// that the live 22021 violated: derivation is deterministic,
// distinct waits separate, and no separator bytes can reach
// PostgreSQL (the result is an int64, not a composite string).
func TestAdvisoryKeyIsStableAndSeparated(t *testing.T) {
	a := advisoryKey("tenant-w1-1", "lead-1", "approval")
	if a != advisoryKey("tenant-w1-1", "lead-1", "approval") {
		t.Fatal("advisory key unstable")
	}
	seen := map[int64]string{a: "base"}
	for name, tc := range map[string][3]string{
		"tenant": {"tenant-w1-2", "lead-1", "approval"},
		"entity": {"tenant-w1-1", "lead-2", "approval"},
		"wait":   {"tenant-w1-1", "lead-1", "acceptance"},
	} {
		k := advisoryKey(tc[0], tc[1], tc[2])
		if prev, dup := seen[k]; dup {
			t.Fatalf("key collision: %s collides with %s", name, prev)
		}
		seen[k] = name
	}
	// Ambiguity guard: length-prefixing separates field tuples
	// that separator-joining would conflate — ("a", "b\x00c") and
	// ("a\x00b", "c") must differ even though a NUL-joined byte
	// stream would be identical. The derivation must not depend
	// on upstream validation excluding NUL.
	if advisoryKey("a", "b\x00c", "d") == advisoryKey("a\x00b", "c", "d") {
		t.Fatal("ambiguous field tuples collide")
	}
}

func TestServiceRefusesNilPool(t *testing.T) {
	if _, err := New(nil, nil); err == nil {
		t.Error("nil pool accepted")
	}
}
