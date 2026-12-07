package testdb

import (
	"errors"
	"strings"
	"testing"
)

// TestBindingSkipMessage pins G2 routing: no binding of any
// kind names the missing binding (Docker would satisfy —
// never misattributes to a Neon-only proof); a partial
// Neon attempt keeps the hosted-pending message (existing
// T2 semantics preserved).
func TestBindingSkipMessage(t *testing.T) {
	clear := func(t *testing.T) {
		t.Helper()
		t.Setenv(LocalBindingEnv, "")
		for _, k := range []string{
			"NEON_PROJECT_ID", "NEON_BRANCH_ID", "NEON_PARENT_BRANCH",
			"NEON_PROJECT_NAME", "NEON_BRANCH_NAME", "NEON_BRANCH_PROTECTED",
			"NEON_ENDPOINT_HOSTS",
		} {
			t.Setenv(k, "")
		}
	}
	t.Run("nothing configured", func(t *testing.T) {
		clear(t)
		got := bindingSkipMessage(errors.New("dbenv: Neon branch metadata unset"))
		want := "no database binding (need local Docker gate or Neon binding)"
		if got != want {
			t.Fatalf("message = %q (want %q)", got, want)
		}
	})
	t.Run("partial neon attempt", func(t *testing.T) {
		clear(t)
		t.Setenv("NEON_PROJECT_ID", "p")
		got := bindingSkipMessage(errors.New("dbenv: Neon branch metadata unset: NEON_BRANCH_ID"))
		if !strings.HasPrefix(got, "live Neon proof pending: ") {
			t.Fatalf("message = %q (want live-Neon-pending preserved)", got)
		}
	})
	t.Run("local binding set", func(t *testing.T) {
		clear(t)
		t.Setenv(LocalBindingEnv, "/tmp/x.json")
		got := bindingSkipMessage(errors.New("boom"))
		if !strings.HasPrefix(got, "live Neon proof pending: ") {
			t.Fatalf("message = %q (want hosted-pending fallback, never the no-binding text)", got)
		}
	})
}
