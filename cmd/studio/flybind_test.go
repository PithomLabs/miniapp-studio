package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevFlyBindHappy(t *testing.T) {
	dir := t.TempDir()
	tokenOut := filepath.Join(dir, "sub", "fly-token")
	identityOut := filepath.Join(dir, "sub", "fly-identity.json")
	oldPw, oldLine := flyReadPassword, flyReadLine
	defer func() { flyReadPassword, flyReadLine = oldPw, oldLine }()
	flyReadLine = func(io.Reader) (string, error) { return "personal\n", nil }
	flyReadPassword = func() (string, error) { return "sekrit-token-value", nil }
	if err := runDevFlyBind([]string{"--token-out", tokenOut, "--identity-out", identityOut}); err != nil {
		t.Fatalf("fly-bind: %v", err)
	}
	raw, err := os.ReadFile(tokenOut)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(raw)) != "sekrit-token-value" {
		t.Fatalf("token file content mismatch (len=%d)", len(raw))
	}
	st, err := os.Stat(tokenOut)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("token mode = %v, want 0600", st.Mode().Perm())
	}
	idRaw, err := os.ReadFile(identityOut)
	if err != nil {
		t.Fatal(err)
	}
	var id map[string]string
	if err := json.Unmarshal(idRaw, &id); err != nil {
		t.Fatal(err)
	}
	if id["org"] != "personal" || id["bound_at"] == "" {
		t.Fatalf("identity = %+v", id)
	}
	if strings.Contains(string(idRaw), "sekrit") {
		t.Fatal("identity file leaks token value")
	}
}

func TestDevFlyBindRefusesOverwriteAndEmpty(t *testing.T) {
	dir := t.TempDir()
	tokenOut := filepath.Join(dir, "fly-token")
	identityOut := filepath.Join(dir, "fly-identity.json")
	if err := os.WriteFile(tokenOut, []byte("existing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldPw, oldLine := flyReadPassword, flyReadLine
	defer func() { flyReadPassword, flyReadLine = oldPw, oldLine }()
	prompted := false
	flyReadLine = func(io.Reader) (string, error) {
		prompted = true
		return "personal\n", nil
	}
	flyReadPassword = func() (string, error) { prompted = true; return "x", nil }
	err := runDevFlyBind([]string{"--token-out", tokenOut, "--identity-out", identityOut})
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("overwrite err = %v", err)
	}
	if prompted {
		t.Fatal("prompted before overwrite refusal")
	}
	// Empty token refused, nothing written.
	os.Remove(tokenOut)
	flyReadPassword = func() (string, error) { return "  ", nil }
	if err := runDevFlyBind([]string{"--token-out", tokenOut, "--identity-out", identityOut}); err == nil {
		t.Fatal("empty token accepted")
	}
	if _, err := os.Stat(tokenOut); !os.IsNotExist(err) {
		t.Fatalf("token file written on refusal: %v", err)
	}
}
