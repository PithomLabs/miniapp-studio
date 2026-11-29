package automation

import (
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/attest"
)

func TestValidateNameVersion(t *testing.T) {
	for _, n := range []string{"lead-to-payment", "w1", "a-b_c9"} {
		if err := validateName(n); err != nil {
			t.Errorf("name %q rejected: %v", n, err)
		}
	}
	for _, n := range []string{"", "UPPER", "has space", "-lead", "a/b", strings.Repeat("x", 65)} {
		if err := validateName(n); err == nil {
			t.Errorf("name %q accepted", n)
		}
	}
	for _, v := range []string{"1.0.0", "10.20.30"} {
		if err := validateVersion(v); err != nil {
			t.Errorf("version %q rejected: %v", v, err)
		}
	}
	for _, v := range []string{"", "1.0", "v1.0.0", "1.0.0-beta", "latest"} {
		if err := validateVersion(v); err == nil {
			t.Errorf("version %q accepted", v)
		}
	}
}

func TestValidateDefinition(t *testing.T) {
	good := `{"description":"demo","steps":[
		{"id":"intake","op":"sequence","capability":"party.contact.upsert"},
		{"id":"wait-accept","op":"wait","timeout_seconds":3600},
		{"id":"done","op":"terminal"}]}`
	d, err := validateDefinition([]byte(good))
	if err != nil {
		t.Fatalf("good definition rejected: %v", err)
	}
	if len(d.Steps) != 3 {
		t.Fatalf("steps = %d", len(d.Steps))
	}
	branch := `{"steps":[
		{"id":"a","op":"sequence"},
		{"id":"b","op":"branch","condition_on":"a"},
		{"id":"z","op":"terminal"}]}`
	if _, err := validateDefinition([]byte(branch)); err != nil {
		t.Errorf("branch rejected: %v", err)
	}
	for name, raw := range map[string]string{
		"empty":           ``,
		"not-json":        `{oops`,
		"no-steps":        `{"steps":[]}`,
		"unknown-op":      `{"steps":[{"id":"a","op":"loop"}]}`,
		"dup-id":          `{"steps":[{"id":"a","op":"sequence"},{"id":"a","op":"terminal"}]}`,
		"bad-id":          `{"steps":[{"id":"A!","op":"sequence"}]}`,
		"branch-fwd":      `{"steps":[{"id":"a","op":"branch","condition_on":"b"},{"id":"b","op":"terminal"}]}`,
		"branch-missing":  `{"steps":[{"id":"a","op":"branch"},{"id":"z","op":"terminal"}]}`,
		"wait-no-timeout": `{"steps":[{"id":"a","op":"wait"},{"id":"z","op":"terminal"}]}`,
		"wait-huge":       `{"steps":[{"id":"a","op":"wait","timeout_seconds":999999999},{"id":"z","op":"terminal"}]}`,
		"terminal-mid":    `{"steps":[{"id":"a","op":"terminal"},{"id":"b","op":"sequence"}]}`,
		"bad-agent":       `{"steps":[{"id":"a","op":"sequence","agent_authority":"execute"}]}`,
		"unknown-field":   `{"steps":[{"id":"a","op":"sequence","frobnicate":1}]}`,
		"secret-span":     `{"steps":[{"id":"a","op":"sequence"}],"description":"x sk-test-FAKECANARY0123456789abcdef"}`,
		"dsn":             `{"steps":[{"id":"a","op":"sequence"}],"description":"postgres://u:p@h/db"}`,
	} {
		if _, err := validateDefinition([]byte(raw)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestValidatePins(t *testing.T) {
	used := []string{"a.cap", "b.cap"}
	good := []Pin{
		{Capability: "a.cap", Version: "1.0.0", Provider: "p1", Ref: "r1", Contract: "p1/1.0.0"},
		{Capability: "b.cap", Version: "2.1.0", Provider: "p2", Ref: "r2", Contract: "p2/2.0.0"},
	}
	if err := validatePins(good, used); err != nil {
		t.Fatalf("good pins rejected: %v", err)
	}
	empty := []Pin{}
	if err := validatePins(empty, nil); err != nil {
		t.Errorf("empty pins for capless definition rejected: %v", err)
	}
	for name, pins := range map[string][]Pin{
		"missing-pin":  good[:1],
		"unused-pin":   append(append([]Pin{}, good...), Pin{Capability: "c.cap", Version: "1.0.0", Provider: "p", Ref: "r", Contract: "p/1.0.0"}),
		"dup-pin":      {good[0], good[0]},
		"mutable-ver":  {Pin{Capability: "a.cap", Version: "latest", Provider: "p1", Ref: "r1", Contract: "p1/1.0.0"}, good[1]},
		"no-provider":  {Pin{Capability: "a.cap", Version: "1.0.0", Ref: "r1", Contract: "p1/1.0.0"}, good[1]},
		"nul-provider": {Pin{Capability: "a.cap", Version: "1.0.0", Provider: "p\x00", Ref: "r1", Contract: "p1/1.0.0"}, good[1]},
	} {
		if err := validatePins(pins, used); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestHashStable(t *testing.T) {
	a, b := hashDefinition([]byte(`{"steps":[]}`)), hashDefinition([]byte(`{"steps":[]}`))
	if a != b || len(a) != 64 {
		t.Fatalf("hash unstable or wrong length: %q", a)
	}
	if hashDefinition([]byte(`{"steps":[]}`)) == hashDefinition([]byte(`{"steps":[1]}`)) {
		t.Fatal("hash collision on distinct inputs")
	}
}

func TestServiceRefusesNilPool(t *testing.T) {
	var att attest.Service
	if _, err := New(nil, att); err == nil {
		t.Fatal("nil pool accepted")
	}
}
