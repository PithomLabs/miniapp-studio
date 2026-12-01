package main

import (
	"bytes"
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
