package models

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func TestResolve(t *testing.T) {
	t.Setenv(EnvVar, "")
	if got, err := Resolve("", nil); err != nil || got != FallbackModel {
		t.Fatalf("empty = %q, %v", got, err)
	}
	if got, err := Resolve("openrouter/m", nil); err != nil || got != "openrouter/m" {
		t.Fatalf("explicit = %q, %v", got, err)
	}
	for _, bad := range []string{"noslash", "a/", "/b", "a//b"} {
		if _, err := Resolve(bad, nil); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
	t.Setenv(EnvVar, "custom/m")
	if got, err := Resolve("", nil); err != nil || got != "custom/m" {
		t.Fatalf("env = %q, %v", got, err)
	}
	if got, err := Resolve("openrouter/x", nil); err != nil || got != "openrouter/x" {
		t.Fatalf("explicit-over-env = %q, %v", got, err)
	}
	t.Setenv(EnvVar, "bogus")
	if _, err := Resolve("", nil); err == nil {
		t.Fatal("bogus env accepted")
	}
}

func TestResolveUnifiedPrecedence(t *testing.T) {
	// P4 probe invariants, permanently: _FILE resolves through Load,
	// conflicts fail closed, dotenv participates.
	t.Setenv(EnvVar, "")
	t.Setenv(EnvVar+"_FILE", "")
	file := filepath.Join(t.TempDir(), "model")
	if err := os.WriteFile(file, []byte("anthropic/m"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvVar+"_FILE", file)
	if got, err := Resolve("", nil); err != nil || got != "anthropic/m" {
		t.Fatalf("_FILE = %q, %v", got, err)
	}
	t.Setenv(EnvVar, "openai/gpt")
	if _, err := Resolve("", nil); err == nil {
		t.Fatal("env+file conflict accepted")
	}
	t.Setenv(EnvVar, "")
	t.Setenv(EnvVar+"_FILE", "")
	if got, err := Resolve("", map[string]string{EnvVar: "dotenv/m"}); err != nil || got != "dotenv/m" {
		t.Fatalf("dotenv = %q, %v", got, err)
	}
	if got, err := Resolve("flag/m", map[string]string{EnvVar: "dotenv/m"}); err != nil || got != "flag/m" {
		t.Fatalf("flag override = %q, %v", got, err)
	}
}

// TestFallbackMatchesRegistry locks the compiled default to the
// registry default: two sources of truth would drift silently.
func TestFallbackMatchesRegistry(t *testing.T) {
	v, ok := secrets.StudioRegistry().Lookup(EnvVar)
	if !ok {
		t.Fatalf("%s not registered", EnvVar)
	}
	if v.Default != FallbackModel {
		t.Fatalf("registry default %q != fallback %q", v.Default, FallbackModel)
	}
}
