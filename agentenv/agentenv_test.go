package agentenv

import (
	"strings"
	"testing"
)

func TestBuildBaseOnly(t *testing.T) {
	env, err := Build(Base("/bin:/usr/bin", "/home/agent", "/tmp"), nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := map[string]string{}
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		got[k] = v
	}
	if len(got) != 4 || got["PATH"] != "/bin:/usr/bin" || got["HOME"] != "/home/agent" {
		t.Fatalf("env = %v", got)
	}
}

func TestBuildMergesExtras(t *testing.T) {
	env, err := Build(Base("/bin", "/h", "/t"), []string{"JOB_ID=7", "TERM=dumb"})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "JOB_ID=7") || !strings.Contains(joined, "TERM=dumb") {
		t.Fatalf("env = %v", env)
	}
	// Deterministic order.
	if !strings.HasPrefix(joined, "HOME=") {
		t.Fatalf("not sorted: %v", env)
	}
}

func TestBuildRefusesSecrets(t *testing.T) {
	bad := []string{
		"OPENROUTER_API_KEY=x",       // exact registry secret
		"STUDIO_DATABASE_URL=x",      // exact registry secret
		"OPENROUTER_API_KEY_FILE=/p", // secret _FILE sibling
		"MY_TOKEN=abc",               // credential segment
		"PROXY_AUTH=t",               // credential segment
		"DB_DSN=x",                   // credential segment
		"DEPLOY_PRIVATE_KEY=x",       // credential segment
		"no-equals-here",             // malformed
		"HAS-DASH=x",                 // bad charset
		"BIG=" + strings.Repeat("x", MaxExtraBytes+1), // oversized
	}
	for _, e := range bad {
		if _, err := Build(Base("/b", "/h", "/t"), []string{e}); err == nil {
			t.Errorf("extra %q accepted, want refusal", e[:min(32, len(e))])
		}
	}
	// Base entries are policed too.
	if _, err := Build(Vars{"OPENROUTER_API_KEY": "x"}, nil); err == nil {
		t.Error("secret in base accepted, want refusal")
	}
}

func TestCredentialSegmentsDontCollide(t *testing.T) {
	// Ordinary agent config names must keep working.
	ok := []string{"MONKEY=yes", "AUTHOR=x", "OAUTH_PROVIDER=n", "TOKENIZER=v2", "KEYBOARD=us"}
	if _, err := Build(Base("/b", "/h", "/t"), ok); err != nil {
		t.Fatalf("legit names refused: %v", err)
	}
}
