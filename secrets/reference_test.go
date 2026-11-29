package secrets

import (
	"strings"
	"testing"
)

func TestRenderReferenceComplete(t *testing.T) {
	out := StudioRegistry().RenderReference()
	for _, name := range StudioRegistry().Names() {
		if !strings.Contains(out, "\n"+name+"=") {
			t.Errorf("reference omits %s", name)
		}
	}
	if !strings.Contains(out, "OPENROUTER_API_KEY="+PlaceholderSecret) {
		t.Error("secret placeholder missing")
	}
	if !strings.Contains(out, "STUDIO_DEFAULT_MODEL=openrouter/free") {
		t.Error("real config default missing")
	}
	if !strings.Contains(out, "REFERENCE ONLY") {
		t.Error("reference header missing")
	}
}

func TestRenderReferenceDeterministic(t *testing.T) {
	if a, b := StudioRegistry().RenderReference(), StudioRegistry().RenderReference(); a != b {
		t.Fatal("reference output not deterministic")
	}
}

func TestRenderReferenceNeverReadsValues(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-should-never-appear")
	t.Setenv("STUDIO_FLY_ORG", "SECRET-sentinel-org")
	if out := StudioRegistry().RenderReference(); strings.Contains(out, "SECRET-sentinel") {
		t.Fatalf("environment value leaked into reference:\n%s", out)
	}
}

func TestPlaceholdersFailClosed(t *testing.T) {
	reg := StudioRegistry()
	for _, body := range []string{
		"OPENROUTER_API_KEY=<set-via-bootstrap>\n",
		"STUDIO_FLY_ORG=<see-runbook>\n",
		"STUDIO_FLY_ORG= <spaced> \n",
	} {
		if _, err := ParseDotEnv([]byte(body), reg); err == nil ||
			!strings.Contains(err.Error(), "reference placeholder") {
			t.Errorf("body %q: err = %v, want placeholder refusal", body, err)
		}
	}
	// The full rendered reference refuses as a unit.
	if _, err := ParseDotEnv([]byte(reg.RenderReference()), reg); err == nil {
		t.Fatal("rendered reference parsed cleanly, want refusal")
	}
	// Ordinary values (even odd-looking ones) still parse.
	ok := "STUDIO_FLY_ORG=acme-1\nSTUDIO_LISTEN=127.0.0.1:8080\n"
	if _, err := ParseDotEnv([]byte(ok), reg); err != nil {
		t.Fatalf("ordinary values refused: %v", err)
	}
}
