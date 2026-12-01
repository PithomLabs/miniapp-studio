package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigListSecrets(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-live")
	var out bytes.Buffer
	if err := runConfigListSecrets([]string{"--names-only"}, &out); err != nil {
		t.Fatalf("list-secrets: %v", err)
	}
	for _, want := range []string{"OPENROUTER_API_KEY", "STUDIO_DATABASE_URL",
		"STUDIO_OWNER_DATABASE_URL", "STUDIO_GATEWAY_ORG_SECRET"} {
		if !strings.Contains(out.String(), want+"\n") {
			t.Fatalf("output missing %s:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "SECRET-sentinel") {
		t.Fatalf("value leaked:\n%s", out.String())
	}
	var out2 bytes.Buffer
	if err := runConfigListSecrets(nil, &out2); err == nil {
		t.Fatal("missing --names-only accepted")
	}
}

func TestConfigListSecretFiles(t *testing.T) {
	var out bytes.Buffer
	if err := runConfigListSecretFiles(nil, &out); err != nil {
		t.Fatalf("list-secret-files: %v", err)
	}
	if strings.TrimSpace(out.String()) != "STUDIO_SPRITES_TOKEN_FILE=fly-token" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestConfigValidateSecrets(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.env")
	body := "STUDIO_DATABASE_URL=a\nSTUDIO_OWNER_DATABASE_URL=b\n" +
		"STUDIO_GATEWAY_ORG_SECRET=c\nOPENROUTER_API_KEY=d\n"
	if err := os.WriteFile(good, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runConfigValidateSecrets([]string{"--file", good}, &out); err != nil {
		t.Fatalf("good file refused: %v", err)
	}
	partial := filepath.Join(dir, "partial.env")
	if err := os.WriteFile(partial, []byte("OPENROUTER_API_KEY=d\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out2 bytes.Buffer
	if err := runConfigValidateSecrets([]string{"--file", partial}, &out2); err == nil ||
		!strings.Contains(err.Error(), "missing required secrets") {
		t.Fatalf("err = %v, want missing-set refusal", err)
	}
	placeholders := filepath.Join(dir, "placeholders.env")
	if err := os.WriteFile(placeholders, []byte(body+""), 0o600); err != nil {
		t.Fatal(err)
	}
	ph := strings.ReplaceAll(body, "=a\n", "=<set-via-bootstrap>\n")
	if err := os.WriteFile(placeholders, []byte(ph), 0o600); err != nil {
		t.Fatal(err)
	}
	var out3 bytes.Buffer
	if err := runConfigValidateSecrets([]string{"--file", placeholders}, &out3); err == nil {
		t.Fatal("placeholder file accepted, want refusal")
	}
}

func TestConfigValidateSecretsRefusals(t *testing.T) {
	dir := t.TempDir()
	body := "STUDIO_DATABASE_URL=a\nSTUDIO_OWNER_DATABASE_URL=b\n" +
		"STUDIO_GATEWAY_ORG_SECRET=c\nOPENROUTER_API_KEY=d\n"
	loose := filepath.Join(dir, "loose.env")
	if err := os.WriteFile(loose, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := runConfigValidateSecrets([]string{"--file", loose}, &buf); err == nil {
		t.Error("0644 file accepted, want refusal")
	}
	target := filepath.Join(dir, "target.env")
	if err := os.WriteFile(target, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.env")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := runConfigValidateSecrets([]string{"--file", link}, &buf); err == nil {
		t.Error("symlinked file accepted, want refusal")
	}
	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("symlink refusal touched the link target")
	}
}
