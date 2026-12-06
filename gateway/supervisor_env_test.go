package gateway

import (
	"context"
	"strings"
	"testing"
)

// TestSupervisorChildEnvIsAllowlisted pins the agentenv invariant on the
// production spawn path: the child observes exactly the explicit base,
// never parent secrets — even when the parent environment is loaded
// with sentinel credentials.
func TestSupervisorChildEnvIsAllowlisted(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-key")
	t.Setenv("STUDIO_DATABASE_URL", "SECRET-sentinel-dsn")
	t.Setenv("SOME_TOKEN", "SECRET-sentinel-token")
	s := testSupervisor(t)
	p, err := s.Start(context.Background(), "env-dump", t.TempDir(), "env", nil, nil)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	out := readAllCloseString(t, p.Stdout())
	if _, err := p.Wait(); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if strings.Contains(out, "SECRET-sentinel") {
		t.Fatalf("parent secrets reached child env:\n%s", out)
	}
	keys := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		k, _, _ := strings.Cut(line, "=")
		keys[k] = true
	}
	// PWD is self-injected by the umask-wrapper shell from its cwd, not
	// inherited from the parent; everything else must be exactly base.
	allowed := map[string]bool{"PATH": true, "HOME": true, "TMPDIR": true, "LANG": true, "PWD": true}
	for k := range keys {
		if !allowed[k] {
			t.Errorf("unexpected var %q in child env:\n%s", k, out)
		}
	}
	for _, want := range []string{"PATH", "HOME", "TMPDIR", "LANG"} {
		if !keys[want] {
			t.Errorf("base var %s missing from child env:\n%s", want, out)
		}
	}
}

// TestSupervisorExtrasRefuseSecrets proves per-call extras go through
// the same policy: a secret extra refuses the spawn outright.
func TestSupervisorExtrasRefuseSecrets(t *testing.T) {
	s := testSupervisor(t)
	if _, err := s.Start(context.Background(), "evil", t.TempDir(), "true", nil,
		[]string{"OPENROUTER_API_KEY=x"}); err == nil {
		t.Fatal("secret extra accepted, want refusal")
	}
}
