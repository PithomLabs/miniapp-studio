package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func llmStatuses(t *testing.T) map[string]FingerprintCheck {
	t.Helper()
	var fp Fingerprint
	collectLLMChecks(&fp, nil)
	out := map[string]FingerprintCheck{}
	for _, c := range fp.Checks {
		out[c.Name] = c
	}
	return out
}

func spriteStatuses(t *testing.T) map[string]FingerprintCheck {
	t.Helper()
	var fp Fingerprint
	collectSpriteChecks(&fp, nil)
	out := map[string]FingerprintCheck{}
	for _, c := range fp.Checks {
		out[c.Name] = c
	}
	return out
}

func writeMode(t *testing.T, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(p, []byte("x"), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLLMSurface(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	got := llmStatuses(t)
	if got["llm-model"].Status != "pass" || !strings.Contains(got["llm-model"].Detail, "openrouter/free") {
		t.Fatalf("model: %+v", got["llm-model"])
	}
	if got["llm-credentials"].Status != "pass" {
		t.Fatalf("creds: %+v", got["llm-credentials"])
	}
	if strings.Contains(got["llm-credentials"].Detail, "test-key") {
		t.Fatalf("credential leaked: %q", got["llm-credentials"].Detail)
	}
}

func TestLLMSurfaceMissingKey(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	got := llmStatuses(t)
	if got["llm-model"].Status != "pass" {
		t.Fatalf("model should pass without credentials: %+v", got["llm-model"])
	}
	if got["llm-credentials"].Status != "fail" {
		t.Fatalf("creds: %+v", got["llm-credentials"])
	}
}

func TestLLMSurfaceFileKey(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", writeMode(t, 0o600))
	if got := llmStatuses(t); got["llm-credentials"].Status != "pass" {
		t.Fatalf("creds: %+v", got["llm-credentials"])
	}
	t.Setenv("OPENROUTER_API_KEY_FILE", writeMode(t, 0o644))
	if got := llmStatuses(t); got["llm-credentials"].Status != "fail" {
		t.Fatalf("loose file passed: %+v", got["llm-credentials"])
	}
}

func TestLLMSurfaceBadModel(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "bogus")
	t.Setenv("OPENROUTER_API_KEY", "k")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	if got := llmStatuses(t); got["llm-model"].Status != "fail" {
		t.Fatalf("model: %+v", got["llm-model"])
	}
}

func TestSpriteSurface(t *testing.T) {
	t.Setenv("STUDIO_FLY_ORG", "")
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", "")
	got := spriteStatuses(t)
	if got["sprite-org"].Status != "fail" || got["sprite-token"].Status != "fail" {
		t.Fatalf("empty: %+v", got)
	}
	t.Setenv("STUDIO_FLY_ORG", "acme")
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", writeMode(t, 0o600))
	got = spriteStatuses(t)
	if got["sprite-org"].Status != "pass" || got["sprite-token"].Status != "pass" {
		t.Fatalf("configured: %+v", got)
	}
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", writeMode(t, 0o644))
	if got := spriteStatuses(t); got["sprite-token"].Status != "fail" {
		t.Fatalf("loose token passed: %+v", got["sprite-token"])
	}
}

// TestDoctorBehaviorCorrespondence is the reconstructed p5 invariant:
// doctor reports exactly what consumers resolve — _FILE-only configs
// pass (materialization makes them usable), conflicts fail loudly.
func TestDoctorBehaviorCorrespondence(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	keyFile := writeMode(t, 0o600)
	t.Setenv("OPENROUTER_API_KEY_FILE", keyFile)
	var fp Fingerprint
	collectLLMChecks(&fp, nil)
	for _, c := range fp.Checks {
		if c.Name == "llm-credentials" && c.Status != "pass" {
			t.Fatalf("_FILE-only key failed doctor: %+v", c)
		}
	}
	// And the consumer path resolves the same file.
	reg := secrets.StudioRegistry()
	if _, err := reg.Load("OPENROUTER_API_KEY", secrets.LoadOpts{}); err != nil {
		t.Fatalf("consumer cannot load doctor-green key: %v", err)
	}
	// Conflict: both set → doctor fails exactly like Load.
	t.Setenv("OPENROUTER_API_KEY", "env-key")
	var fp2 Fingerprint
	collectLLMChecks(&fp2, nil)
	for _, c := range fp2.Checks {
		if c.Name == "llm-credentials" && c.Status != "fail" {
			t.Fatalf("conflict passed doctor: %+v", c)
		}
	}
	// Dotenv participates through the same loader.
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	dot := filepath.Join(t.TempDir(), "e")
	if err := os.WriteFile(dot, []byte("OPENROUTER_API_KEY=dk\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dotenv, err := secrets.LoadDotEnvFile(dot, secrets.StudioRegistry())
	if err != nil {
		t.Fatal(err)
	}
	var fp3 Fingerprint
	collectLLMChecks(&fp3, dotenv)
	for _, c := range fp3.Checks {
		if c.Name == "llm-credentials" && c.Status != "pass" {
			t.Fatalf("dotenv key failed doctor: %+v", c)
		}
	}
}

func TestDoctorSurfaceFlag(t *testing.T) {
	if err := runDevDoctor([]string{"--surface", "bogus"}); err == nil {
		t.Fatal("bogus surface accepted")
	}
	// llm surface runs without any Neon binding (no db checks leak in).
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	if err := runDevDoctor([]string{"--surface", "llm"}); err == nil {
		t.Fatal("keyless llm surface passed")
	}
	t.Setenv("OPENROUTER_API_KEY", "k")
	if err := runDevDoctor([]string{"--surface", "llm"}); err != nil {
		t.Fatalf("keyed llm surface: %v", err)
	}
}
