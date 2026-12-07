package admit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveWorkspaceRoot(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "proj")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// Relative input resolves against cwd.
	cwd, _ := os.Getwd()
	rel, err := filepath.Rel(cwd, sub)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ResolveWorkspaceRoot(rel)
	if err != nil {
		t.Fatalf("relative: %v", err)
	}
	want, _ := filepath.EvalSymlinks(sub)
	if got != want {
		t.Fatalf("relative = %q, want %q", got, want)
	}
	// Symlinked root canonicalizes to the target.
	link := filepath.Join(root, "link")
	if err := os.Symlink(sub, link); err != nil {
		t.Fatal(err)
	}
	got, err = ResolveWorkspaceRoot(link)
	if err != nil || got != want {
		t.Fatalf("symlink = %q, %v; want %q", got, err, want)
	}
	// Refusals: empty, missing, file-not-dir.
	if _, err := ResolveWorkspaceRoot(""); err == nil {
		t.Fatal("empty accepted")
	}
	if _, err := ResolveWorkspaceRoot(filepath.Join(root, "absent")); err == nil {
		t.Fatal("missing dir accepted")
	}
	f := filepath.Join(root, "file.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveWorkspaceRoot(f); err == nil {
		t.Fatal("file accepted as workspace")
	}
	// Loop refuses loudly (EvalSymlinks errors, never hangs).
	a := filepath.Join(root, "loopa")
	b := filepath.Join(root, "loopb")
	if err := os.Symlink(b, a); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveWorkspaceRoot(a); err == nil {
		t.Fatal("symlink loop accepted")
	}
}

func TestContainPath(t *testing.T) {
	root := t.TempDir()
	canon, err := ResolveWorkspaceRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(root, "src", "main.go")
	if err := os.MkdirAll(filepath.Dir(inner), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inner, []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Inside paths (absolute and root-relative) resolve.
	for _, p := range []string{inner, "src/main.go", "src"} {
		if _, err := ContainPath(canon, p); err != nil {
			t.Fatalf("inside %q refused: %v", p, err)
		}
	}
	// Nonexistent leaf under a contained dir is expressible.
	if _, err := ContainPath(canon, "src/future.go"); err != nil {
		t.Fatalf("future leaf refused: %v", err)
	}
	// A07: escapes refuse — literal .., absolute outside, and
	// symlink indirection to outside.
	if _, err := ContainPath(canon, "../escape.go"); err == nil {
		t.Fatal(".. escape accepted")
	}
	if _, err := ContainPath(canon, "/etc/hostname"); err == nil {
		t.Fatal("absolute outside accepted")
	}
	outside := t.TempDir()
	link := filepath.Join(root, "sneaky")
	if err := os.Symlink(filepath.Join(outside, "x"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := ContainPath(canon, "sneaky"); err == nil {
		t.Fatal("symlink escape accepted")
	}
	// Same, with an existing outside target.
	if err := os.WriteFile(filepath.Join(outside, "real"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link2 := filepath.Join(root, "sneaky2")
	if err := os.Symlink(filepath.Join(outside, "real"), link2); err != nil {
		t.Fatal(err)
	}
	if _, err := ContainPath(canon, "sneaky2"); err == nil {
		t.Fatal("symlink escape to existing target accepted")
	}
	if _, err := ContainPath(canon, ""); err == nil {
		t.Fatal("empty accepted")
	}
	if !strings.Contains(canon, root) && canon != root {
		t.Fatalf("canon %q unrelated to root %q", canon, root)
	}
}
