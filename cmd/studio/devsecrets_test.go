package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnvFile(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDevSecretsValidateRefusals(t *testing.T) {
	dir := t.TempDir()
	good := writeEnvFile(t, dir, "good.env", "STUDIO_LISTEN=127.0.0.1:9999\n", 0o600)
	var buf bytes.Buffer
	if err := runDevSecretsValidate([]string{"--env-file", good}, &buf); err != nil {
		t.Errorf("valid 0600 dotenv refused: %v", err)
	}
	loose := writeEnvFile(t, dir, "loose.env", "STUDIO_LISTEN=127.0.0.1:9999\n", 0o644)
	if err := runDevSecretsValidate([]string{"--env-file", loose}, &buf); err == nil {
		t.Error("0644 dotenv accepted, want refusal")
	}
	target := writeEnvFile(t, dir, "target.env", "STUDIO_LISTEN=127.0.0.1:9999\n", 0o600)
	link := filepath.Join(dir, "link.env")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := runDevSecretsValidate([]string{"--env-file", link}, &buf); err == nil {
		t.Error("symlinked dotenv accepted, want refusal")
	}
	if out := buf.String(); strings.Contains(out, "9999") {
		t.Errorf("output leaks dotenv values: %.200s", out)
	}
}

func TestDevSecretsPlanRefusals(t *testing.T) {
	dir := t.TempDir()
	good := writeEnvFile(t, dir, "good.env", "STUDIO_LISTEN=127.0.0.1:9999\n", 0o600)
	var buf bytes.Buffer
	if err := runDevSecretsPlan([]string{"--env-file", good, "--env", "dev"}, &buf); err != nil {
		t.Errorf("valid 0600 dotenv refused: %v", err)
	}
	loose := writeEnvFile(t, dir, "loose.env", "STUDIO_LISTEN=127.0.0.1:9999\n", 0o644)
	if err := runDevSecretsPlan([]string{"--env-file", loose, "--env", "dev"}, &buf); err == nil {
		t.Error("0644 dotenv accepted, want refusal")
	}
}

// TestSecretsAppEnvChannel pins the APP env-delivery contract
// (Bug5-adjacent shell-boundary fix): --app flag wins, else
// STUDIO_SECRETS_APP env, else existing refusal — metacharacter
// values are refused by rxAppName before any file/Fly access.
func TestSecretsAppEnvChannel(t *testing.T) {
	// Sync: env app passes validation (fails later on missing
	// env-file, NOT on app name).
	t.Setenv("STUDIO_SECRETS_APP", "envapp1")
	err := runDevSecretsSync([]string{"--env-file", "/nonexistent-dotenv-xyz", "--env", "dev"}, io.Discard)
	if err == nil || strings.Contains(err.Error(), "invalid app name") {
		t.Fatalf("env app rejected at validation (err=%v)", err)
	}
	// Sync: flag wins over metachar env (never reaches validation).
	err = runDevSecretsSync([]string{"--env-file", "/nonexistent-dotenv-xyz", "--env", "dev", "--app", "flagapp"}, io.Discard)
	if err != nil && strings.Contains(err.Error(), "invalid app name") {
		t.Fatalf("flag app should win over env, got %v", err)
	}
	// Sync: metachar env refused at validation.
	for _, bad := range []string{"x;rm -rf", "x$(id)", "x`id`", `x"y`, "x'y", "x*y", "x\ny", "-lead", ""} {
		t.Setenv("STUDIO_SECRETS_APP", bad)
		err := runDevSecretsSync([]string{"--env-file", "/nonexistent-dotenv-xyz", "--env", "dev"}, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "invalid app name") {
			t.Fatalf("sync metachar %q err = %v, want invalid app name", bad, err)
		}
	}
	// Activate: env app passes app validation (fails next on
	// missing receipt), metachar env refused at app validation.
	t.Setenv("STUDIO_SECRETS_APP", "envapp1")
	err = runDevSecretsActivate([]string{}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "receipt") {
		t.Fatalf("activate env app err = %v, want receipt usage", err)
	}
	t.Setenv("STUDIO_SECRETS_APP", "x;rm")
	err = runDevSecretsActivate([]string{}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "usage: studio dev secrets-activate") {
		t.Fatalf("activate metachar err = %v, want usage refusal", err)
	}
}
