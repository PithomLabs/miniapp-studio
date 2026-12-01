package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func writeSecretFile(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadTokenFileTable(t *testing.T) {
	dir := t.TempDir()
	good := writeSecretFile(t, dir, "token", "tok-abc-123\n", 0o600)
	loose := writeSecretFile(t, dir, "loose", "tok-abc-123\n", 0o644)
	empty := writeSecretFile(t, dir, "empty", "", 0o600)
	big := writeSecretFile(t, dir, "big", strings.Repeat("x", secrets.MaxValueBytes+1), 0o600)
	target := writeSecretFile(t, dir, "target", "tok-abc-123\n", 0o600)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if got, err := loadTokenFile(good); err != nil || got != "tok-abc-123" {
		t.Errorf("valid 0600: got %q, %v", got, err)
	}
	for name, path := range map[string]string{
		"symlink": link, "0644": loose, "missing": filepath.Join(dir, "missing"),
		"empty": empty, "oversize": big,
	} {
		if got, err := loadTokenFile(path); err == nil {
			t.Errorf("%s accepted with %q, want refusal", name, got)
		} else if strings.Contains(err.Error(), "tok-abc-123") || strings.Contains(err.Error(), "xxx") {
			t.Errorf("%s error leaks bytes: %v", name, err)
		}
	}
}

func TestLoadFrameworkPolicyRefusals(t *testing.T) {
	dir := t.TempDir()
	keys := writeSecretFile(t, dir, "keys.json", `{}`, 0o600)
	grants := writeSecretFile(t, dir, "grants.json", `{}`, 0o600)
	if _, err := loadFrameworkPolicy(keys, grants); err != nil {
		t.Errorf("valid empty maps refused: %v", err)
	}
	looseKeys := writeSecretFile(t, dir, "loose-keys.json", `{}`, 0o644)
	if _, err := loadFrameworkPolicy(looseKeys, grants); err == nil {
		t.Error("0644 keys file accepted, want refusal")
	}
	link := filepath.Join(dir, "keys-link.json")
	if err := os.Symlink(keys, link); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFrameworkPolicy(link, grants); err == nil {
		t.Error("symlinked keys file accepted, want refusal")
	}
	looseGrants := writeSecretFile(t, dir, "loose-grants.json", `{}`, 0o644)
	if _, err := loadFrameworkPolicy(keys, looseGrants); err == nil {
		t.Error("0644 grants file accepted, want refusal")
	}
}
