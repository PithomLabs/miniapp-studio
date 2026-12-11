package config

import (
	"strings"
	"testing"
	"time"
)

func typedSpec() Spec {
	return Spec{
		Prefix:  "T_",
		Version: "1.0.0",
		Fields: []Field{
			{Name: "COUNT", Type: TypeInt, HasBounds: true, Min: 1, Max: 10},
			{Name: "FLAG", Type: TypeBool},
			{Name: "WAIT", Type: TypeDuration, HasBounds: true, Min: int64(time.Second), Max: int64(time.Minute)},
			{Name: "HOOK", Type: TypeURL},
			{Name: "PORT", Type: TypePort},
			{Name: "MODE", Type: TypeEnum, Enum: []string{"a", "b"}},
			{Name: "CODE", Format: `^[A-Z]{3}$`},
		},
	}
}

func typedEnv() map[string]string {
	return map[string]string{
		"T_COUNT": "5",
		"T_FLAG":  "true",
		"T_WAIT":  "30s",
		"T_HOOK":  "https://example.test/hook",
		"T_PORT":  "8080",
		"T_MODE":  "a",
		"T_CODE":  "ABC",
	}
}

func mustLoadTyped(t *testing.T, env map[string]string) Snapshot {
	t.Helper()
	snap, err := LoadSpec(typedSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return snap
}

func TestTyped_Getters(t *testing.T) {
	snap := mustLoadTyped(t, typedEnv())
	if n, err := snap.GetInt("COUNT"); err != nil || n != 5 {
		t.Errorf("GetInt = %d,%v", n, err)
	}
	if b, err := snap.GetBool("FLAG"); err != nil || !b {
		t.Errorf("GetBool = %v,%v", b, err)
	}
	if d, err := snap.GetDuration("WAIT"); err != nil || d != 30*time.Second {
		t.Errorf("GetDuration = %v,%v", d, err)
	}
	if u, err := snap.GetURL("HOOK"); err != nil || u.Host != "example.test" {
		t.Errorf("GetURL = %v,%v", u, err)
	}
	if p, err := snap.GetPort("PORT"); err != nil || p != 8080 {
		t.Errorf("GetPort = %d,%v", p, err)
	}
	// Getters enforce declared types.
	if _, err := snap.GetInt("FLAG"); err == nil {
		t.Error("GetInt on bool field accepted")
	}
	if _, err := snap.GetPort("COUNT"); err == nil {
		t.Error("GetPort on int field accepted")
	}
	if _, err := snap.GetInt("NOPE"); err == nil {
		t.Error("GetInt on unknown field accepted")
	}
}

func TestTyped_MalformedRefuses(t *testing.T) {
	cases := map[string]string{
		"T_COUNT": "five",
		"T_FLAG":  "perhaps",
		"T_WAIT":  "soon",
		"T_HOOK":  "not a url at all",
		"T_PORT":  "http",
		"T_MODE":  "c",
		"T_CODE":  "abcd",
	}
	for key, bad := range cases {
		env := typedEnv()
		env[key] = bad
		_, err := LoadSpec(typedSpec(), mapLookup(env), mapKeys(env), Source{})
		if err == nil {
			t.Errorf("%s=%q accepted", key, bad)
		}
	}
}

func TestTyped_OutOfRangeRefuses(t *testing.T) {
	pairs := [][2]string{
		{"T_COUNT", "0"}, {"T_COUNT", "11"},
		{"T_WAIT", "500ms"}, {"T_WAIT", "2h"},
		{"T_PORT", "0"}, {"T_PORT", "65536"},
	}
	for _, p := range pairs {
		env := typedEnv()
		env[p[0]] = p[1]
		_, err := LoadSpec(typedSpec(), mapLookup(env), mapKeys(env), Source{})
		if err == nil {
			t.Errorf("%s=%q accepted", p[0], p[1])
		}
	}
}

func TestTyped_RelativeURLRefuses(t *testing.T) {
	env := typedEnv()
	env["T_HOOK"] = "/just/a/path"
	_, err := LoadSpec(typedSpec(), mapLookup(env), mapKeys(env), Source{})
	if err == nil {
		t.Error("relative URL accepted (must be absolute with host)")
	}
}

func TestTyped_DefaultsValidated(t *testing.T) {
	s := typedSpec()
	s.Fields[0].Default = "not-an-int" // COUNT
	env := typedEnv()
	delete(env, "T_COUNT")
	_, err := LoadSpec(s, mapLookup(env), mapKeys(env), Source{})
	if err == nil || !strings.Contains(err.Error(), "COUNT") {
		t.Fatalf("err = %v, must reject the bad default", err)
	}
}

func TestTyped_EmptyOptionalSkips(t *testing.T) {
	env := map[string]string{} // everything absent, nothing required
	snap, err := LoadSpec(typedSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatalf("empty optionals rejected: %v", err)
	}
	if _, err := snap.GetInt("COUNT"); err == nil {
		t.Error("GetInt on unset field accepted")
	}
}

func TestTyped_SecretGettersRefuse(t *testing.T) {
	env := map[string]string{"APP_DATABASE_URL": "x"}
	snap, err := LoadSpec(validSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	// DATABASE_URL is untyped (string) and secret: even the
	// string getter refuses; typed getters refuse too.
	if got := snap.Get("DATABASE_URL"); got != "" {
		t.Fatalf("Get(secret) = %q", got)
	}
	s := validSpec()
	s.Fields = append(s.Fields, Field{Name: "PIN", Type: TypeInt, Secret: true})
	env["APP_PIN"] = "1234"
	snap, err = LoadSpec(s, mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := snap.GetInt("PIN"); err == nil {
		t.Fatal("GetInt on secret field accepted (must use Ref at the broker boundary)")
	}
}
