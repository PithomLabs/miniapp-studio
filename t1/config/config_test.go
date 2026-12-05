package config

import (
	"strings"
	"testing"
)

func fields() []Field {
	return []Field{
		{Name: "PORT", Default: "8080", Desc: "listen port"},
		{Name: "DATABASE_URL", Required: true, Secret: true, Desc: "postgres DSN"},
		{Name: "LOG_LEVEL", Default: "info", Desc: "verbosity"},
	}
}

func TestConfig_LoadValuesMissingRequired(t *testing.T) {
	_, err := Load("APP_", fields(), func(string) (string, bool) { return "", false })
	if err != nil {
		// DATABASE_URL is required and absent: must fail, naming it.
		if !strings.Contains(err.Error(), "DATABASE_URL") {
			t.Fatalf("err = %v, must name DATABASE_URL", err)
		}
		return
	}
	t.Fatal("missing required field must fail load")
}

func TestConfig_LoadValues(t *testing.T) {
	env := map[string]string{"APP_PORT": "9090", "APP_DATABASE_URL": "postgres://x"}
	snap, err := Load("APP_", fields(), func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Get("PORT"); got != "9090" {
		t.Fatalf("PORT = %q", got)
	}
	if got := snap.Get("LOG_LEVEL"); got != "info" {
		t.Fatalf("default LOG_LEVEL = %q", got)
	}
	if got := snap.Get("NOPE"); got != "" {
		t.Fatalf("unknown field = %q, want empty", got)
	}
}

func TestConfig_MissingRequiredJoinsAll(t *testing.T) {
	fs := []Field{{Name: "A", Required: true}, {Name: "B", Required: true}}
	_, err := Load("X_", fs, func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "A") || !strings.Contains(err.Error(), "B") {
		t.Fatalf("err = %v, must name every missing field", err)
	}
}

func TestConfig_Redacted(t *testing.T) {
	env := map[string]string{"APP_DATABASE_URL": "postgres://secret"}
	snap, err := Load("APP_", fields(), func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	m := snap.Redacted()
	if m["DATABASE_URL"] == "postgres://secret" {
		t.Fatal("secret value exposed in Redacted map")
	}
	if m["DATABASE_URL"] == "" {
		t.Fatal("secret key dropped (must show masked, not vanish)")
	}
	if m["PORT"] != "8080" {
		t.Fatalf("plain value altered: %q", m["PORT"])
	}
	// Immutability: mutating the returned map must not affect the snapshot.
	m["PORT"] = "hacked"
	if got := snap.Get("PORT"); got != "8080" {
		t.Fatalf("snapshot mutated through map: %q", got)
	}
}

func TestConfig_Spec(t *testing.T) {
	snap, err := Load("APP_", fields(), func(k string) (string, bool) {
		if k == "APP_DATABASE_URL" {
			return "x", true
		}
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	spec := snap.Spec()
	if len(spec.Fields) != 3 {
		t.Fatalf("spec has %d fields, want 3", len(spec.Fields))
	}
	if spec.Fields[1].Name != "DATABASE_URL" || !spec.Fields[1].Required || !spec.Fields[1].Secret {
		t.Fatalf("spec[1] = %+v", spec.Fields[1])
	}
	if spec.Prefix != "APP_" {
		t.Fatalf("prefix = %q", spec.Prefix)
	}
}

func TestConfig_LoadEnv(t *testing.T) {
	t.Setenv("APP_T1_PORT", "7070")
	t.Setenv("APP_T1_DATABASE_URL", "postgres://y")
	snap, err := LoadEnv("APP_T1_", fields())
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Get("PORT"); got != "7070" {
		t.Fatalf("PORT = %q", got)
	}
}
