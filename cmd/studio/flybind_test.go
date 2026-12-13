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

// fakeMint installs a recording flyMintExec seam. orgOut/sprOut are
// raw stdouts per subcommand; sprErr makes the sprites mint fail
// with stderr containing a token-shaped string (must be scrubbed).
func fakeMint(orgOut, sprOut string, sprErr string) *[][]string {
	calls := &[][]string{}
	old := flyMintExec
	// restored by caller via defer in each test using t.Cleanup
	_ = old
	var fn func(args ...string) ([]byte, string, error)
	fn = func(args ...string) ([]byte, string, error) {
		cp := append([]string(nil), args...)
		*calls = append(*calls, cp)
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "create org") {
			return []byte(orgOut), "", nil
		}
		if strings.Contains(joined, "create sprites") {
			if sprErr != "" {
				return nil, sprErr, fmt.Errorf("exit status 1")
			}
			return []byte(sprOut), "", nil
		}
		return nil, "unexpected mint args", fmt.Errorf("unexpected")
	}
	flyMintExec = fn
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
	calls := fakeMint("FlyV1 fm2_ORGSECRET\n", "fm2_SPRITESSECRET\n", "")
	dir := t.TempDir()
	out, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err != nil {
		t.Fatalf("fly-bind: %v", err)
	}
	if strings.Contains(out, "ORGSECRET") || strings.Contains(out, "SPRITESSECRET") {
		t.Fatalf("token leaked to stdout:\n%s", out)
	}
	if len(*calls) != 2 {
		t.Fatalf("mint calls = %d, want 2", len(*calls))
	}
	orgArgs := strings.Join((*calls)[0], " ")
	for _, want := range []string{"tokens create org", "--org personal", "--name miniapp-studio-g6", "--expiry 720h"} {
		if !strings.Contains(orgArgs, want) {
			t.Fatalf("org mint args missing %q: %s", want, orgArgs)
		}
	}
	sprArgs := strings.Join((*calls)[1], " ")
	for _, want := range []string{"tokens create sprites", "--name-prefix smoke-", "--max-sprites 5", "--expiry 720h"} {
		if !strings.Contains(sprArgs, want) {
			t.Fatalf("sprites mint args missing %q: %s", want, sprArgs)
		}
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

func TestDevFlyBindRefusesBeforeMintAndForceRotates(t *testing.T) {
	oldMint := flyMintExec
	defer func() { flyMintExec = oldMint }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fly-token"), []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := fakeMint("FlyV1 fm2_NEWORG\n", "fm2_NEWSPR\n", "")
	_, err := captureStdout(t, func() error { return runDevFlyBind(bindArgs(dir)) })
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("overwrite err = %v", err)
	}
	if len(*calls) != 0 {
		t.Fatalf("minted before refusal (%d calls)", len(*calls))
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
	_ = fakeMint("FlyV1 fm2_ORGSECRET\n", "", "boom fm2_LEAKME in stderr")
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
