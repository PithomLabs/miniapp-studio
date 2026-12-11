package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// R-01 / R-06 regression suite: secret values must never appear
// in validation errors (load or Reload), formatted output, or
// JSON representations. Sentinel values are chosen to fail each
// field type's validation so the error path is exercised.

const sentinelSecret = "SENTINEL-SHOULD-NEVER-LEAK-7f3a9c"

func secretTypedSpec() Spec {
	return Spec{
		Prefix:  "S_",
		Version: "1.0.0",
		Fields: []Field{
			{Name: "PIN", Type: TypeInt, Secret: true, Reloadable: true},
			{Name: "FLAG", Type: TypeBool, Secret: true},
			{Name: "WAIT", Type: TypeDuration, Secret: true},
			{Name: "HOOK", Type: TypeURL, Secret: true},
			{Name: "PORT", Type: TypePort, Secret: true},
			{Name: "MODE", Type: TypeEnum, Enum: []string{"a", "b"}, Secret: true},
			{Name: "CODE", Format: `^[A-Z]{3}$`, Secret: true},
			{Name: "BOUNDED", Type: TypeInt, HasBounds: true, Min: 1, Max: 10, Secret: true},
		},
	}
}

func TestSecretValidationErrorsNeverEchoValue(t *testing.T) {
	cases := map[string]string{
		"S_PIN":     sentinelSecret, // not an int
		"S_FLAG":    sentinelSecret, // not a bool
		"S_WAIT":    sentinelSecret, // not a duration
		"S_HOOK":    sentinelSecret, // not an absolute URL
		"S_PORT":    sentinelSecret, // not a port
		"S_MODE":    sentinelSecret, // not in enum
		"S_CODE":    sentinelSecret, // format mismatch
		"S_BOUNDED": "424242",       // parsed int out of bounds: numeric echo must also be withheld
	}
	for key, bad := range cases {
		env := map[string]string{key: bad}
		_, err := LoadSpec(secretTypedSpec(), mapLookup(env), mapKeys(env), Source{})
		if err == nil {
			t.Errorf("%s accepted invalid secret value", key)
			continue
		}
		if strings.Contains(err.Error(), bad) {
			t.Errorf("%s: secret value echoed in load error: %v", key, err)
		}
		if strings.Contains(err.Error(), sentinelSecret) {
			t.Errorf("%s: sentinel leaked into load error: %v", key, err)
		}
	}
	// Port range failure (parsed value) must not echo either.
	env := map[string]string{"S_PORT": "98765"}
	_, err := LoadSpec(secretTypedSpec(), mapLookup(env), mapKeys(env), Source{})
	if err == nil {
		t.Fatal("out-of-range secret port accepted")
	}
	if strings.Contains(err.Error(), "98765") {
		t.Fatalf("parsed secret port echoed in error: %v", err)
	}
	// Non-secret diagnostics keep their values (useful errors are
	// preserved for ordinary fields; only secrets are withheld).
	env = map[string]string{"T_COUNT": "five"}
	_, err = LoadSpec(typedSpec(), mapLookup(envWithTypedDefaults(env)), mapKeys(envWithTypedDefaults(env)), Source{})
	if err == nil || !strings.Contains(err.Error(), "five") {
		t.Fatalf("non-secret error lost its diagnostic value: %v", err)
	}
}

func envWithTypedDefaults(env map[string]string) map[string]string {
	for k, v := range typedEnv() {
		if _, ok := env[k]; !ok {
			env[k] = v
		}
	}
	return env
}

func TestSecretReloadErrorNeverEchoesValue(t *testing.T) {
	spec := Spec{
		Prefix:  "S_",
		Version: "1.0.0",
		Fields: []Field{
			{Name: "PIN", Type: TypeInt, Secret: true, Reloadable: true},
		},
	}
	snap, err := LoadSpec(spec, mapLookup(map[string]string{"S_PIN": "1234"}), mapKeys(map[string]string{"S_PIN": "1234"}), Source{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = snap.Reload(mapLookup(map[string]string{"S_PIN": sentinelSecret}))
	if err == nil {
		t.Fatal("invalid secret reload accepted")
	}
	if strings.Contains(err.Error(), sentinelSecret) {
		t.Fatalf("secret value echoed in reload error: %v", err)
	}
}

func TestSnapshotFormattingNeverExposesSecrets(t *testing.T) {
	spec := validSpec()
	env := map[string]string{
		"APP_PORT":         "9090",
		"APP_DATABASE_URL": sentinelSecret,
	}
	snap, err := LoadSpec(spec, mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	renderings := map[string]string{
		"%v":     fmt.Sprintf("%v", snap),
		"%+v":    fmt.Sprintf("%+v", snap),
		"%#v":    fmt.Sprintf("%#v", snap),
		"%s":     fmt.Sprintf("%s", snap),
		"String": snap.String(),
	}
	raw, jerr := json.Marshal(snap)
	if jerr != nil {
		t.Fatalf("json.Marshal(snapshot): %v", jerr)
	}
	renderings["json"] = string(raw)
	for name, got := range renderings {
		if strings.Contains(got, sentinelSecret) {
			t.Errorf("%s rendering exposes secret: %s", name, got)
		}
	}
	// The masked stand-in and non-secret values stay visible.
	if !strings.Contains(snap.String(), MaskedValue) {
		t.Fatalf("String() must show the masked secret stand-in: %s", snap.String())
	}
	if !strings.Contains(snap.String(), "9090") {
		t.Fatalf("String() must keep non-secret values visible: %s", snap.String())
	}
	// encoding/json HTML-escapes < >; accept the escaped stand-in.
	if !strings.Contains(string(raw), "redacted") {
		t.Fatalf("JSON must carry the masked stand-in: %s", raw)
	}
	// Redacted() itself remains masked (pre-existing contract).
	if got := snap.Redacted()["DATABASE_URL"]; got != MaskedValue {
		t.Fatalf("Redacted()[DATABASE_URL] = %q", got)
	}
}
