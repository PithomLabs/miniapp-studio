package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeMint installs a recording flyMintExec seam. Behavior by
// subcommand: list -> one stale same-name token; revoke -> ok;
// create org -> orgOut; create sprites -> sprOut, or sprErr (with
// stderr sprErrText) for the FIRST sprites attempt when
// sprFailFirst is set, then succeeds with sprOut2.
func fakeMint(orgOut, sprOut, sprOut2, sprErrText string, sprFailFirst bool) *[][]string {
	calls := &[][]string{}
	sprAttempts := 0
	flyMintExec = func(args ...string) ([]byte, string, error) {
		cp := append([]string(nil), args...)
		*calls = append(*calls, cp)
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "tokens list"):
			return []byte(`[{"id":"tok-old","name":"miniapp-studio-g6"}]`), "", nil
		case strings.Contains(joined, "tokens revoke"):
			return []byte("{}"), "", nil
		case strings.Contains(joined, "create org"):
			return []byte(orgOut), "", nil
		case strings.Contains(joined, "create sprites"):
			sprAttempts++
			if sprFailFirst && sprAttempts == 1 {
				return nil, sprErrText, fmt.Errorf("exit status 1")
			}
			return []byte(sprOut2), "", nil
		}
		return nil, "unexpected: " + joined, fmt.Errorf("unexpected mint args")
	}
	return calls
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out), runErr
}

func bindArgs(dir string) []string {
	return []string{
		"--token-out", filepath.Join(dir, "fly-token"),
		"--sprites-token-out", filepath.Join(dir, "sprites-token"),
		"--identity-out", filepath.Join(dir, "fly-identity.json"),
		"--org", "personal",
	}
}

func TestDevFlyBindMintsBothTokens(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	calls := fakeMint("FlyV1 fm2_ORGSECRET\n", "", "fm2_SPRITESSECRET\n", "", false)
	dir := t.TempDir()
	out, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err != nil {
		t.Fatalf("fly-bind: %v", err)
	}
	if strings.Contains(out, "ORGSECRET") || strings.Contains(out, "SPRITESSECRET") {
		t.Fatalf("token leaked to stdout:\n%s", out)
	}
	// Order: list -> revoke stale -> create org -> create sprites.
	if len(*calls) != 4 {
		t.Fatalf("exec calls = %d, want 4 (list, revoke, org, sprites): %v", len(*calls), *calls)
	}
	if !strings.Contains(strings.Join((*calls)[1], " "), "revoke tok-old") {
		t.Fatalf("stale revoke missing: %v", (*calls)[1])
	}
	orgArgs := strings.Join((*calls)[2], " ")
	for _, want := range []string{"tokens create org", "--org=personal", "--name=miniapp-studio-g6", "--expiry=720h"} {
		if !strings.Contains(orgArgs, want) {
			t.Fatalf("org mint args missing %q: %s", want, orgArgs)
		}
	}
	sprArgs := strings.Join((*calls)[3], " ")
	for _, want := range []string{"tokens create sprites", "--org=personal", "--expiry=720h"} {
		if !strings.Contains(sprArgs, want) {
			t.Fatalf("sprites mint args missing %q: %s", want, sprArgs)
		}
	}
	if strings.Contains(sprArgs, "--name-prefix") || strings.Contains(sprArgs, "--max-sprites") {
		t.Fatalf("sprites mint must not narrow (Sprites 1 orgs reject it): %s", sprArgs)
	}
	flyRaw, _ := os.ReadFile(filepath.Join(dir, "fly-token"))
	if strings.TrimSpace(string(flyRaw)) != "FlyV1 fm2_ORGSECRET" {
		t.Fatalf("fly token file = %q (prefix must be preserved)", flyRaw)
	}
	sprRaw, _ := os.ReadFile(filepath.Join(dir, "sprites-token"))
	if strings.TrimSpace(string(sprRaw)) != "fm2_SPRITESSECRET" {
		t.Fatalf("sprites token file = %q", sprRaw)
	}
	for _, p := range []string{"fly-token", "sprites-token"} {
		st, err := os.Stat(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, want 0600", p, st.Mode().Perm())
		}
	}
	idRaw, _ := os.ReadFile(filepath.Join(dir, "fly-identity.json"))
	var id map[string]string
	if err := json.Unmarshal(idRaw, &id); err != nil {
		t.Fatal(err)
	}
	if id["org"] != "personal" || id["sprites_token_file"] != "sprites-token" || strings.Contains(string(idRaw), "SECRET") {
		t.Fatalf("identity = %+v raw=%s", id, idRaw)
	}
}

func TestDevFlyBindSpritesFallbackOnNarrowingRejection(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	narrowErr := "Error: organization x issues Sprites 1 tokens, which can't be narrowed"
	calls := fakeMint("FlyV1 fm2_ORGSECRET\n", "", "fm2_FALLBACKSECRET\n", narrowErr, true)
	dir := t.TempDir()
	out, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err != nil {
		t.Fatalf("fly-bind fallback: %v", err)
	}
	if !strings.Contains(out, "org-only fallback") {
		t.Fatalf("fallback form not announced:\n%s", out)
	}
	if strings.Contains(out, "FALLBACKSECRET") || strings.Contains(out, "ORGSECRET") {
		t.Fatalf("token leaked to stdout:\n%s", out)
	}
	// Calls: list, revoke, org, sprites(named+expiry, rejected), sprites(org-only).
	if len(*calls) != 5 {
		t.Fatalf("exec calls = %d, want 5: %v", len(*calls), *calls)
	}
	last := strings.Join((*calls)[4], " ")
	if last != "tokens create sprites --org=personal" {
		t.Fatalf("fallback args = %q, want org-only form", last)
	}
	sprRaw, _ := os.ReadFile(filepath.Join(dir, "sprites-token"))
	if strings.TrimSpace(string(sprRaw)) != "fm2_FALLBACKSECRET" {
		t.Fatalf("sprites token file = %q", sprRaw)
	}
}

func TestDevFlyBindRefusesBeforeMintAndForceRotates(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fly-token"), []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := fakeMint("FlyV1 fm2_NEWORG\n", "", "fm2_NEWSPR\n", "", false)
	_, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("overwrite err = %v", err)
	}
	if len(*calls) != 0 {
		t.Fatalf("exec called before refusal (%d calls)", len(*calls))
	}
	// Force rotates.
	_, err = captureStdout(t, func() error {
		return runDevFlyBind(append(bindArgs(dir), "--force"))
	})
	if err != nil {
		t.Fatalf("force bind: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "fly-token"))
	if strings.TrimSpace(string(raw)) != "FlyV1 fm2_NEWORG" {
		t.Fatalf("rotated token = %q", raw)
	}
}

func TestDevFlyBindSecondMintFailureWritesNothing(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	_ = fakeMint("FlyV1 fm2_ORGSECRET\n", "", "", "boom fm2_LEAKME in stderr", true)
	dir := t.TempDir()
	out, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err == nil {
		t.Fatal("expected mint failure")
	}
	if strings.Contains(err.Error(), "LEAKME") || strings.Contains(out, "LEAKME") {
		t.Fatalf("token-shaped stderr leaked: err=%v out=%s", err, out)
	}
	for _, p := range []string{"fly-token", "sprites-token", "fly-identity.json"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Fatalf("%s exists after failed second mint (err=%v)", p, err)
		}
	}
}

// TestDevFlyBindRefusesFlagLikeOrg is the flag-shift regression
// (empty Taskfile FLY_ORG once expanded to "--org --force", and
// flyctl consumed --force as the slug -> 404): a leading-dash org
// must be refused before ANY mint call.
func TestDevFlyBindRefusesFlagLikeOrg(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	calls := fakeMint("FlyV1 fm2_X\n", "", "fm2_Y\n", "", false)
	dir := t.TempDir()
	args := []string{"--token-out", filepath.Join(dir, "fly-token"),
		"--sprites-token-out", filepath.Join(dir, "sprites-token"),
		"--identity-out", filepath.Join(dir, "fly-identity.json"),
		"--org", "--force"}
	_, err := captureStdout(t, func() error { return runDevFlyBind(args) })
	if err == nil || !strings.Contains(err.Error(), "looks like a flag") {
		t.Fatalf("flag-like org err = %v", err)
	}
	if len(*calls) != 0 {
		t.Fatalf("minted %d times on refused org", len(*calls))
	}
	for _, p := range []string{"fly-token", "sprites-token"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Fatalf("%s written on refusal", p)
		}
	}
}
