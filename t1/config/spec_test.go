package config

import (
	"strings"
	"testing"
)

func validSpec() Spec {
	return Spec{
		Prefix:  "APP_",
		Version: "1.2.0",
		Fields: []Field{
			{Name: "PORT", Type: TypePort, Default: "8080"},
			{Name: "DATABASE_URL", Required: true, Secret: true, Authority: true},
			{Name: "LOG_LEVEL", Type: TypeEnum, Enum: []string{"debug", "info", "warn"}, Default: "info"},
		},
	}
}

func TestSpec_ValidateOK(t *testing.T) {
	if err := validSpec().Validate(); err != nil {
		t.Fatalf("valid spec rejected: %v", err)
	}
}

func TestSpec_ValidateJoinsAll(t *testing.T) {
	s := Spec{
		Prefix:  "bad-prefix",
		Version: "1.2",
		Fields: []Field{
			{Name: "lower", Secret: true, Default: "x"},
			{Name: "SCHEMA_VERSION"},
			{Name: "PORT", Type: "furlong"},
			{Name: "PORT"},
		},
	}
	err := s.Validate()
	if err == nil {
		t.Fatal("invalid spec accepted")
	}
	msg := err.Error()
	for _, want := range []string{"version", "prefix", "lower", "SCHEMA_VERSION", "furlong", "duplicate", "defaults"} {
		if !strings.Contains(msg, want) {
			t.Errorf("joined error missing %q: %v", want, err)
		}
	}
}

func TestSpec_NestingOK(t *testing.T) {
	s := validSpec()
	s.Fields = append(s.Fields, Field{Name: "CACHE__TTL", Type: TypeDuration, Default: "30s"})
	if err := s.Validate(); err != nil {
		t.Fatalf("__ nesting rejected: %v", err)
	}
	for _, bad := range []string{"A__", "__A", "A___B", "A B"} {
		s.Fields[len(s.Fields)-1].Name = bad
		if err := s.Validate(); err == nil {
			t.Errorf("name %q accepted", bad)
		}
	}
}

func TestSpec_CheckRole(t *testing.T) {
	s := validSpec() // DATABASE_URL is Authority.
	if err := s.CheckRole(RoleAgent); err == nil {
		t.Fatal("2a with authority field accepted")
	} else if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error must name the field: %v", err)
	}
	// R-03: UI/Edge is non-authoritative — it must reject
	// Authority fields exactly like 2a (previously passed).
	if err := s.CheckRole(RoleUIEdge); err == nil {
		t.Fatal("ui-edge with authority field accepted")
	} else if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("ui-edge error must name the field: %v", err)
	}
	for _, role := range []string{"", RoleCore} {
		if err := s.CheckRole(role); err != nil {
			t.Errorf("role %q rejected: %v", role, err)
		}
	}
	if err := s.CheckRole("2c"); err == nil {
		t.Error("unknown role accepted (must fail closed)")
	}
	s.Fields[1].Authority = false
	if err := s.CheckRole(RoleAgent); err != nil {
		t.Errorf("2a without authority fields rejected: %v", err)
	}
	if err := s.CheckRole(RoleUIEdge); err != nil {
		t.Errorf("ui-edge without authority fields rejected: %v", err)
	}
}

func TestCompatible(t *testing.T) {
	cases := []struct {
		schema, config string
		ok             bool
	}{
		{"1.2.0", "1.2.0", true},
		{"1.2.0", "1.1.9", true},  // older config serves
		{"1.2.3", "1.2.0", true},  // patch drift serves
		{"1.2.0", "1.2.9", true},  // newer patch serves
		{"1.2.0", "1.3.0", false}, // newer minor refuses
		{"1.2.0", "2.0.0", false}, // major skew refuses
		{"2.0.0", "1.9.9", false}, // major skew refuses
		{"1.2.0", "nope", false},
		{"nope", "1.2.0", false},
	}
	for _, c := range cases {
		err := Compatible(c.schema, c.config)
		if c.ok && err != nil {
			t.Errorf("Compatible(%s,%s) = %v, want nil", c.schema, c.config, err)
		}
		if !c.ok && err == nil {
			t.Errorf("Compatible(%s,%s) = nil, want refusal", c.schema, c.config)
		}
	}
}

func mapLookup(env map[string]string) Lookup {
	return func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}
}

func mapKeys(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	return keys
}

func TestLoadSpec_OK(t *testing.T) {
	env := map[string]string{
		"APP_PORT":           "9090",
		"APP_DATABASE_URL":   "postgres://secret",
		"APP_SCHEMA_VERSION": "1.2.0",
		"UNRELATED":          "ignored",
	}
	snap, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{Env: "dev", Name: "task dev:test"})
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Get("PORT"); got != "9090" {
		t.Fatalf("PORT = %q", got)
	}
	// Secrets: Get refuses, Ref hands off.
	if got := snap.Get("DATABASE_URL"); got != "" {
		t.Fatalf("Get(secret) = %q, want empty", got)
	}
	ref, ok := snap.Ref("DATABASE_URL")
	if !ok || ref != "postgres://secret" {
		t.Fatalf("Ref(secret) = %q,%v", ref, ok)
	}
	if _, ok := snap.Ref("PORT"); ok {
		t.Fatal("Ref(non-secret) must fail")
	}
	if _, ok := snap.Ref("NOPE"); ok {
		t.Fatal("Ref(unknown) must fail")
	}
	// Provenance binds version + source, digest covers redacted only.
	prov := snap.Provenance()
	if prov.SchemaVersion != "1.2.0" || prov.Env != "dev" || prov.Source != "task dev:test" {
		t.Fatalf("provenance = %+v", prov)
	}
	if len(prov.Digest) != 64 {
		t.Fatalf("digest = %q", prov.Digest)
	}
	if got := snap.Spec().Version; got != "1.2.0" {
		t.Fatalf("Spec().Version = %q", got)
	}
}

func TestLoadSpec_UnknownKey(t *testing.T) {
	env := map[string]string{
		"APP_PORT":         "9090",
		"APP_DATABASE_URL": "x",
		"APP_TYPO_KEY":     "1",
		"APP_":             "empty-name-ignored",
	}
	_, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{})
	if err == nil || !strings.Contains(err.Error(), "APP_TYPO_KEY") {
		t.Fatalf("err = %v, must name APP_TYPO_KEY", err)
	}
}

func TestLoadSpec_Downgrade(t *testing.T) {
	env := map[string]string{
		"APP_PORT":           "9090",
		"APP_DATABASE_URL":   "x",
		"APP_SCHEMA_VERSION": "1.3.0",
	}
	_, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{})
	if err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("err = %v, must refuse newer-schema config", err)
	}
	// Absent declaration = legacy config, allowed.
	delete(env, "APP_SCHEMA_VERSION")
	if _, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{}); err != nil {
		t.Fatalf("legacy unversioned config rejected: %v", err)
	}
}

func TestLoadSpec_Checks(t *testing.T) {
	s := Spec{
		Prefix:  "APP_",
		Version: "1.0.0",
		Fields:  []Field{{Name: "PRIMARY"}, {Name: "SECONDARY"}},
		Checks: []CheckFunc{
			func(snap Snapshot) error {
				if a, b := snap.Get("PRIMARY"), snap.Get("SECONDARY"); a != "" && a == b {
					return errTestInvariant
				}
				return nil
			},
		},
	}
	env := map[string]string{"APP_PRIMARY": "x", "APP_SECONDARY": "x"}
	_, err := LoadSpec(s, mapLookup(env), mapKeys(env), Source{})
	if err == nil || !strings.Contains(err.Error(), "invariant") {
		t.Fatalf("err = %v, must report invariant failure", err)
	}
	env["APP_SECONDARY"] = "y"
	if _, err := LoadSpec(s, mapLookup(env), mapKeys(env), Source{}); err != nil {
		t.Fatalf("passing invariant rejected: %v", err)
	}
	// Checks run independently of value loading: an empty
	// PRIMARY passes the invariant (the guard skips empties).
	delete(env, "APP_PRIMARY")
	if _, err := LoadSpec(s, mapLookup(env), mapKeys(env), Source{}); err != nil {
		t.Fatalf("empty invariant rejected: %v", err)
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestInvariant = testErr("test: PORT equals LOG_LEVEL")

func TestLoadSpec_BadSpecRefuses(t *testing.T) {
	s := validSpec()
	s.Version = ""
	if _, err := LoadSpec(s, mapLookup(nil), nil, Source{}); err == nil {
		t.Fatal("versionless spec loaded")
	}
}

// TestLoadSpec_NilKeysRefuse pins N-06/O-02: a nil allowed-key
// set must fail closed (it would silently disable unknown-key
// rejection), while an empty-but-non-nil set (genuinely
// key-less environment) loads normally.
func TestLoadSpec_NilKeysRefuse(t *testing.T) {
	env := map[string]string{"APP_DATABASE_URL": "x"}
	if _, err := LoadSpec(validSpec(), mapLookup(env), nil, Source{}); err == nil ||
		!strings.Contains(err.Error(), "keys=nil") {
		t.Fatalf("nil keys must fail closed naming the cause, got: %v", err)
	}
	snap, err := LoadSpec(validSpec(), mapLookup(env), []string{}, Source{})
	if err != nil {
		t.Fatalf("empty non-nil keys rejected: %v", err)
	}
	if got := snap.Get("PORT"); got != "8080" {
		t.Fatalf("PORT default = %q, want 8080", got)
	}
}

func TestProvenance_DigestBindsNonSecretsOnly(t *testing.T) {
	env := map[string]string{"APP_PORT": "9090", "APP_DATABASE_URL": "secret-A"}
	a, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{Env: "dev"})
	if err != nil {
		t.Fatal(err)
	}
	// Same non-secrets, different secret → identical digest
	// (secrets cannot leak into provenance).
	env["APP_DATABASE_URL"] = "secret-B"
	b, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{Env: "dev"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Provenance().Digest != b.Provenance().Digest {
		t.Fatal("digest changed with secret value (must bind redacted only)")
	}
	// Changed non-secret → different digest.
	env["APP_PORT"] = "9091"
	c, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{Env: "dev"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Provenance().Digest == c.Provenance().Digest {
		t.Fatal("digest stable across non-secret change")
	}
}
