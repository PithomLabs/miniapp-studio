package main

import (
	"os"
	"path/filepath"
	"testing"
)

func spriteStatuses(t *testing.T) map[string]FingerprintCheck {
	t.Helper()
	var fp Fingerprint
	collectSpriteChecks(&fp, nil)
	out := map[string]FingerprintCheck{}
	for _, c := range fp.Checks {
		out[c.Name] = c
	}
	return out
}

func writeMode(t *testing.T, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(p, []byte("x"), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSpriteSurface(t *testing.T) {
	t.Setenv("STUDIO_FLY_ORG", "")
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", "")
	got := spriteStatuses(t)
	if got["sprite-org"].Status != "fail" || got["sprite-token"].Status != "fail" {
		t.Fatalf("empty: %+v", got)
	}
	t.Setenv("STUDIO_FLY_ORG", "acme")
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", writeMode(t, 0o600))
	got = spriteStatuses(t)
	if got["sprite-org"].Status != "pass" || got["sprite-token"].Status != "pass" {
		t.Fatalf("configured: %+v", got)
	}
	t.Setenv("STUDIO_SPRITES_TOKEN_FILE", writeMode(t, 0o644))
	if got := spriteStatuses(t); got["sprite-token"].Status != "fail" {
		t.Fatalf("loose token passed: %+v", got["sprite-token"])
	}
}

// TestDoctorBehaviorCorrespondence is the reconstructed p5 invariant:
// doctor reports exactly what consumers resolve — _FILE-only configs
// pass (materialization makes them usable), conflicts fail loudly.

func TestDoctorSurfaceFlag(t *testing.T) {
	if err := runDevDoctor([]string{"--surface", "bogus"}); err == nil {
		t.Fatal("bogus surface accepted")
	}
	// Removed llm surface must now refuse as unknown (v0.2.0 G0).
	if err := runDevDoctor([]string{"--surface", "llm"}); err == nil {
		t.Fatal("removed llm surface accepted")
	}
}
