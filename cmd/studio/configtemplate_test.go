package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigTemplateWritesReference(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-live-value")
	dest := filepath.Join(t.TempDir(), ".env")
	var out bytes.Buffer
	if err := runConfigTemplate([]string{"--out", dest}, &out); err != nil {
		t.Fatalf("template: %v", err)
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	content := string(raw)
	if strings.Contains(content, "SECRET-sentinel-live-value") {
		t.Fatalf("live value leaked into template:\n%s", content)
	}
	for _, want := range []string{"OPENROUTER_API_KEY=<set-via-bootstrap>",
		"STUDIO_DEFAULT_MODEL=openrouter/free", "REFERENCE ONLY"} {
		if !strings.Contains(content, want) {
			t.Fatalf("template missing %q:\n%s", want, content)
		}
	}
	fi, _ := os.Stat(dest)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", fi.Mode().Perm())
	}
}

func TestConfigTemplateNoClobber(t *testing.T) {
	dest := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(dest, []byte("owner content\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runConfigTemplate([]string{"--out", dest}, &out); err == nil {
		t.Fatal("overwrite without --force accepted")
	}
	raw, _ := os.ReadFile(dest)
	if string(raw) != "owner content\n" {
		t.Fatalf("existing file modified: %q", raw)
	}
	var out2 bytes.Buffer
	if err := runConfigTemplate([]string{"--out", dest, "--force"}, &out2); err != nil {
		t.Fatalf("forced regenerate: %v", err)
	}
	raw, _ = os.ReadFile(dest)
	if !strings.Contains(string(raw), "REFERENCE ONLY") {
		t.Fatalf("forced file = %q", raw)
	}
}
