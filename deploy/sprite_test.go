package deploy

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly"
)

func scriptedSprite(t *testing.T) (*fly.FakeSpriteManager, string) {
	t.Helper()
	f := fly.NewFakeSpriteManager()
	f.Sprites["spr"] = fly.Sprite{Name: "spr"}
	f.ExecOutputs["spr\x00printenv\x00HOME"] = fly.ExecResult{Stdout: "/home/op\n"}
	return f, "spr"
}

func TestSpriteBackendBase(t *testing.T) {
	ctx := context.Background()
	f, name := scriptedSprite(t)
	b, err := NewSpriteBackend(ctx, f, name)
	if err != nil {
		t.Fatal(err)
	}
	if b.Base() != "/home/op/studio" {
		t.Fatalf("base = %q", b.Base())
	}
	for _, home := range []string{"relative/path\n", "/home/op;rm\n", ""} {
		f2, _ := scriptedSprite(t)
		f2.ExecOutputs["spr\x00printenv\x00HOME"] = fly.ExecResult{Stdout: home}
		if _, err := NewSpriteBackend(ctx, f2, "spr"); err == nil {
			t.Fatalf("HOME %q accepted", home)
		}
	}
	f3, _ := scriptedSprite(t)
	f3.ExecOutputs["spr\x00printenv\x00HOME"] = fly.ExecResult{ExitCode: 1, Stderr: "nope"}
	if _, err := NewSpriteBackend(ctx, f3, "spr"); err == nil {
		t.Fatal("failing HOME lookup accepted")
	}
}

func TestSpriteBackendArgv(t *testing.T) {
	ctx := context.Background()
	f, name := scriptedSprite(t)
	b, err := NewSpriteBackend(ctx, f, name)
	if err != nil {
		t.Fatal(err)
	}
	hex64 := strings.Repeat("a", 64)
	f.ExecOutputs["spr\x00sha256sum\x00/home/op/studio/releases/r/f"] = fly.ExecResult{
		Stdout: hex64 + "  /home/op/studio/releases/r/f\n"}
	f.ExecOutputs["spr\x00cat\x00/home/op/studio/current/release.json"] = fly.ExecResult{Stdout: "{}"}
	f.ExecOutputs["spr\x00readlink\x00/home/op/studio/current"] = fly.ExecResult{Stdout: "releases/r\n"}
	if err := b.MkdirAll(ctx, "/home/op/studio/releases/r"); err != nil {
		t.Fatal(err)
	}
	if err := b.WriteFile(ctx, "/home/op/studio/releases/r/f", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if got, err := b.DigestFile(ctx, "/home/op/studio/releases/r/f"); err != nil || got != hex64 {
		t.Fatalf("digest = %q, %v", got, err)
	}
	if _, err := b.ReadFile(ctx, "/home/op/studio/current/release.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ReadLink(ctx, "/home/op/studio/current"); err != nil {
		t.Fatal(err)
	}
	if err := b.SymlinkSwap(ctx, "/home/op/studio/current", "releases/r2"); err != nil {
		t.Fatal(err)
	}
	if err := b.Remove(ctx, "/home/op/studio/stopped.json"); err != nil {
		t.Fatal(err)
	}
	// Every remote command is a fixed argv vector — no shell, ever.
	// (Fake entries prepend the sprite name.)
	for _, argv := range f.Execs {
		for _, a := range argv {
			if strings.ContainsAny(a, ";|&$`\"'\\") {
				t.Fatalf("argv carries metacharacters: %q", argv)
			}
		}
		switch argv[1] {
		case "printenv", "mkdir", "cat", "sha256sum", "readlink", "ln", "rm", "ls":
		default:
			t.Fatalf("unexpected remote command %q", argv[1:])
		}
	}
	if got := f.Files["spr:/home/op/studio/releases/r/f"]; string(got) != "x" {
		t.Fatalf("written = %q", got)
	}
}

// TestSpriteDigestIgnoresRemotePath proves remote output never becomes
// a path: sha256sum's filename field is parsed for the digest only and
// discarded, however malicious.
func TestSpriteDigestIgnoresRemotePath(t *testing.T) {
	ctx := context.Background()
	f, name := scriptedSprite(t)
	b, err := NewSpriteBackend(ctx, f, name)
	if err != nil {
		t.Fatal(err)
	}
	hex64 := strings.Repeat("b", 64)
	f.ExecOutputs["spr\x00sha256sum\x00/home/op/studio/f"] = fly.ExecResult{
		Stdout: hex64 + "  /etc/passwd\n"}
	got, err := b.DigestFile(ctx, "/home/op/studio/f")
	if err != nil || got != hex64 {
		t.Fatalf("digest = %q, %v", got, err)
	}
	for _, argv := range f.Execs {
		for _, a := range argv[1:] {
			if strings.Contains(a, "etc/passwd") {
				t.Fatalf("remote path reached argv: %q", argv)
			}
		}
	}
}

func TestSpriteBackendRefusals(t *testing.T) {
	ctx := context.Background()
	f, name := scriptedSprite(t)
	b, err := NewSpriteBackend(ctx, f, name)
	if err != nil {
		t.Fatal(err)
	}
	n := len(f.Execs)
	for _, bad := range []string{"relative/path", "/x;rm", "/x y", "/x$HOME"} {
		if err := b.MkdirAll(ctx, bad); err == nil {
			t.Fatalf("path %q accepted", bad)
		}
	}
	if err := b.SymlinkSwap(ctx, "/home/op/studio/current", "../evil"); err == nil {
		t.Fatal("evil link target accepted")
	}
	f.ExecOutputs["spr\x00sha256sum\x00/home/op/studio/f"] = fly.ExecResult{Stdout: "garbage\n"}
	if _, err := b.DigestFile(ctx, "/home/op/studio/f"); err == nil {
		t.Fatal("garbage digest accepted")
	}
	// Only the one scripted digest call reached the sprite.
	if len(f.Execs) != n+1 {
		t.Fatalf("execs = %d, want %d", len(f.Execs), n+1)
	}
}

func TestSpriteBackendServices(t *testing.T) {
	ctx := context.Background()
	f, name := scriptedSprite(t)
	b, err := NewSpriteBackend(ctx, f, name)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.EnsureService(ctx, "miniapp-x", []string{"studio", "x"}, 8081); err != nil {
		t.Fatal(err)
	}
	req := f.ServiceReqs["spr/miniapp-x"]
	if req.Cmd != "studio" || len(req.Args) != 1 || req.HTTPPort == nil || *req.HTTPPort != 8081 {
		t.Fatalf("service request = %+v", req)
	}
	f.Services["spr/miniapp-x"] = fly.ServiceState{Name: "miniapp-x", Status: "running"}
	if st, err := b.ServiceStatus(ctx, "miniapp-x"); err != nil || st != "running" {
		t.Fatalf("status = %q, %v", st, err)
	}
	if err := b.RemoveService(ctx, "miniapp-x"); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Services["spr/miniapp-x"]; ok {
		t.Fatal("service not removed")
	}
}

func TestRemoteNotFoundClassifier(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{errors.New("remote [ls -1 /x] exited 1: ls: cannot access '/x': No such file or directory"), true},
		{errors.New("remote [readlink /y] exited 1: readlink: /y: No such file or directory"), true},
		{errors.New("remote [ls -1 /x] exited 1: ls: cannot open directory '/x': Permission denied"), false},
		{errors.New("connection reset by peer (transient)"), false},
		{errors.New("remote [cat /z] exited 1: permission denied"), false},
		{nil, false},
	}
	for _, c := range cases {
		if got := remoteNotFound(c.err); got != c.want {
			t.Fatalf("remoteNotFound(%v) = %v, want %v", c.err, got, c.want)
		}
		wrapped := wrapRemoteNotFound("/some/path", c.err)
		if c.want && !errors.Is(wrapped, fs.ErrNotExist) {
			t.Fatalf("wrapped %v does not match fs.ErrNotExist", wrapped)
		}
		if !c.want && c.err != nil && wrapped != c.err {
			t.Fatalf("non-matching error mutated: %v -> %v", c.err, wrapped)
		}
	}
}
