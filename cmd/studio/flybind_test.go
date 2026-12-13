package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// passwordQueue returns successive seam values per call.
func passwordQueue(vals ...string) func() (string, error) {
	i := 0
	return func() (string, error) {
		v := vals[i]
		i++
		return v, nil
	}
}

func TestDevFlyBindHappy(t *testing.T) {
	dir := t.TempDir()
	tokenOut := filepath.Join(dir, "sub", "fly-token")
	spritesOut := filepath.Join(dir, "sub", "sprites-token")
	identityOut := filepath.Join(dir, "sub", "fly-identity.json")
	oldPw, oldLine := flyReadPassword, flyReadLine
	defer func() { flyReadPassword, flyReadLine = oldPw, oldLine }()
	flyReadLine = func(io.Reader) (string, error) { return "personal\n", nil }
	flyReadPassword = passwordQueue("sekrit-fly-token", "sekrit-sprites-token")
	if err := runDevFlyBind([]string{"--token-out", tokenOut, "--sprites-token-out", spritesOut, "--identity-out", identityOut}); err != nil {
		t.Fatalf("fly-bind: %v", err)
	}
	for path, want := range map[string]string{tokenOut: "sekrit-fly-token", spritesOut: "sekrit-sprites-token"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(raw)) != want {
			t.Fatalf("%s content mismatch (len=%d)", path, len(raw))
		}
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, want 0600", path, st.Mode().Perm())
		}
	}
	idRaw, err := os.ReadFile(identityOut)
	if err != nil {
		t.Fatal(err)
	}
	var id map[string]string
	if err := json.Unmarshal(idRaw, &id); err != nil {
		t.Fatal(err)
	}
	if id["org"] != "personal" || id["bound_at"] == "" || id["sprites_token_file"] != "sprites-token" {
		t.Fatalf("identity = %+v", id)
	}
	if strings.Contains(string(idRaw), "sekrit") {
		t.Fatal("identity file leaks token value")
	}
}

func TestDevFlyBindRefusesOverwriteAndEmpty(t *testing.T) {
	dir := t.TempDir()
	tokenOut := filepath.Join(dir, "fly-token")
	spritesOut := filepath.Join(dir, "sprites-token")
	identityOut := filepath.Join(dir, "fly-identity.json")
	if err := os.WriteFile(spritesOut, []byte("existing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldPw, oldLine := flyReadPassword, flyReadLine
	defer func() { flyReadPassword, flyReadLine = oldPw, oldLine }()
	prompted := false
	flyReadLine = func(io.Reader) (string, error) { prompted = true; return "personal\n", nil }
	flyReadPassword = func() (string, error) { prompted = true; return "x", nil }
	err := runDevFlyBind([]string{"--token-out", tokenOut, "--sprites-token-out", spritesOut, "--identity-out", identityOut})
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("overwrite err = %v", err)
	}
	if prompted {
		t.Fatal("prompted before overwrite refusal")
	}
	// Empty Sprites token refused; Fly token file must NOT remain
	// (no half-bind).
	os.Remove(spritesOut)
	flyReadPassword = passwordQueue("good-fly-token", "  ")
	if err := runDevFlyBind([]string{"--token-out", tokenOut, "--sprites-token-out", spritesOut, "--identity-out", identityOut}); err == nil {
		t.Fatal("empty sprites token accepted")
	}
	if _, err := os.Stat(tokenOut); !os.IsNotExist(err) {
		t.Fatalf("half-bind: fly token file written on refusal: %v", err)
	}
	if _, err := os.Stat(spritesOut); !os.IsNotExist(err) {
		t.Fatalf("sprites token file written on refusal: %v", err)
	}
}
