package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly"
)

func TestSmokeRunHappy(t *testing.T) {
	f := fly.NewFakeSpriteManager()
	const name = "smoke-test-12345678"
	want := "hello-world-12345678"
	f.ExecOutputs[name+"\x00echo\x00"+want] = fly.ExecResult{Stdout: want + "\n"}
	var out bytes.Buffer
	if err := smokeRun(context.Background(), f, name, "", &out); err != nil {
		t.Fatalf("smokeRun: %v\n%s", err, out.String())
	}
	got := out.String()
	for _, frag := range []string{"provisioning " + name, "echo matched", "receipt", "echo_ok=true", "destroyed=true"} {
		if !strings.Contains(got, frag) {
			t.Fatalf("receipt missing %q:\n%s", frag, got)
		}
	}
	if _, ok := f.Sprites[name]; ok {
		t.Fatal("sprite not destroyed")
	}
	found := false
	for _, argv := range f.Execs {
		if len(argv) == 3 && argv[1] == "echo" && argv[2] == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("echo argv missing: %v", f.Execs)
	}
}

func TestSmokeRunDestroysOnFailure(t *testing.T) {
	t.Run("exec error", func(t *testing.T) {
		f := fly.NewFakeSpriteManager()
		f.Fail["Exec"] = errors.New("boom")
		var out bytes.Buffer
		if err := smokeRun(context.Background(), f, "smoke-x-12345678", "", &out); err == nil {
			t.Fatal("exec failure accepted")
		}
		if _, ok := f.Sprites["smoke-x-12345678"]; ok {
			t.Fatal("sprite orphaned after exec failure")
		}
	})
	t.Run("output mismatch", func(t *testing.T) {
		f := fly.NewFakeSpriteManager()
		const name = "smoke-y-12345678"
		f.ExecOutputs[name+"\x00echo\x00hello-world-12345678"] = fly.ExecResult{Stdout: "wrong\n"}
		var out bytes.Buffer
		if err := smokeRun(context.Background(), f, name, "", &out); err == nil {
			t.Fatal("mismatch accepted")
		}
		if _, ok := f.Sprites[name]; ok {
			t.Fatal("sprite orphaned after mismatch")
		}
	})
}

func TestSmokeNameUnique(t *testing.T) {
	a, b := smokeName("smoke-"), smokeName("smoke-")
	if a == b {
		t.Fatalf("duplicate names %q", a)
	}
	for _, n := range []string{a, b} {
		for _, r := range n {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				t.Fatalf("name %q has bad char %q", n, r)
			}
		}
	}
}

func TestConfirmLiveProvision(t *testing.T) {
	var out bytes.Buffer
	if err := confirmLiveProvision(&out, strings.NewReader("provision live sprite s-1\n"), "s-1"); err != nil {
		t.Fatalf("exact phrase refused: %v", err)
	}
	for name, in := range map[string]string{
		"wrong": "yes\n", "prefix": "provision live sprite\n",
		"other": "provision live sprite s-2\n", "empty": "",
	} {
		var b bytes.Buffer
		if err := confirmLiveProvision(&b, strings.NewReader(in), "s-1"); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
}

// TestSpriteSmokeGateOrder proves the P2-8/P1-4 chain: terminal gate
// first, then acknowledgment, then the P1-4 hard refusal — with no
// live call at any step.
func TestSpriteSmokeGateOrder(t *testing.T) {
	tok := filepath.Join(t.TempDir(), "t")
	if err := os.WriteFile(tok, []byte("sekrit"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldT, oldS := smokeTerminal, smokeStdin
	defer func() { smokeTerminal, smokeStdin = oldT, oldS }()

	// 1. No terminal: gate refuses before prompting.
	smokeTerminal = func() bool { return false }
	var b1 bytes.Buffer
	err := runDevSpriteSmoke([]string{"--token-file", tok}, &b1)
	if err == nil || !strings.Contains(err.Error(), "interactive terminal") {
		t.Fatalf("non-terminal err = %v", err)
	}
	// 2. Terminal + wrong phrase: acknowledgment refuses.
	smokeTerminal = func() bool { return true }
	smokeStdin = func() io.Reader { return strings.NewReader("nope\n") }
	var b2 bytes.Buffer
	err = runDevSpriteSmoke([]string{"--token-file", tok}, &b2)
	if err == nil || !strings.Contains(err.Error(), "acknowledgment mismatch") {
		t.Fatalf("wrong-phrase err = %v", err)
	}
	// 3. Terminal + exact phrase: P1-4 refuses (no live call made).
	oldN := smokeNamer
	smokeNamer = func(prefix string) string { return prefix + "fixed-01" }
	defer func() { smokeNamer = oldN }()
	smokeStdin = func() io.Reader { return strings.NewReader("provision live sprite smoke-fixed-01\n") }
	var b3 bytes.Buffer
	err = runDevSpriteSmoke([]string{"--token-file", tok, "--prefix", "smoke-"}, &b3)
	if err == nil || !strings.Contains(err.Error(), "P1-4") {
		t.Fatalf("post-ack err = %v", err)
	}
	if !strings.Contains(b3.String(), "About to provision live Sprite smoke-fixed-01") {
		t.Fatalf("prompt missing:\n%s", b3.String())
	}
}

func TestSpriteSmokeNeedsToken(t *testing.T) {
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", "")
	var out bytes.Buffer
	if err := runDevSpriteSmoke([]string{}, &out); err == nil ||
		!strings.Contains(err.Error(), "token-file") {
		t.Fatalf("err = %v", err)
	}
}
