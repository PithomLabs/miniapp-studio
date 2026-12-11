package config

import (
	"strings"
	"testing"
)

// TestNegativeFamily is the Factor III item-14 battery: one
// fixture per refusal case. Deeper coverage lives in the
// dedicated tests named per case; this table proves the family
// is complete and each refuses with a naming error.
func TestNegativeFamily(t *testing.T) {
	base := func() (Spec, map[string]string) {
		return validSpec(), map[string]string{
			"APP_PORT":         "9090",
			"APP_DATABASE_URL": "postgres://x",
		}
	}
	cases := []struct {
		name string
		deep string // dedicated test with deeper coverage
		mut  func(Spec, map[string]string) (Spec, map[string]string)
		want string
	}{
		{"missing", "TestConfig_LoadValuesMissingRequired", func(s Spec, env map[string]string) (Spec, map[string]string) {
			delete(env, "APP_DATABASE_URL")
			return s, env
		}, "DATABASE_URL"},
		{"malformed", "TestTyped_MalformedRefuses", func(s Spec, env map[string]string) (Spec, map[string]string) {
			env["APP_PORT"] = "not-a-port"
			return s, env
		}, "PORT"},
		{"out-of-range", "TestTyped_OutOfRangeRefuses", func(s Spec, env map[string]string) (Spec, map[string]string) {
			env["APP_PORT"] = "99999"
			return s, env
		}, "PORT"},
		{"unknown", "TestLoadSpec_UnknownKey", func(s Spec, env map[string]string) (Spec, map[string]string) {
			env["APP_TYPO"] = "1"
			return s, env
		}, "APP_TYPO"},
		{"secret-bearing", "TestSpec_ValidateJoinsAll", func(s Spec, env map[string]string) (Spec, map[string]string) {
			s.Fields[1].Default = "postgres://default" // DATABASE_URL secret default
			return s, env
		}, "defaults"},
		{"stale", "TestLoadSpec_Downgrade", func(s Spec, env map[string]string) (Spec, map[string]string) {
			env["APP_SCHEMA_VERSION"] = "1.9.9"
			return s, env
		}, "newer"},
		{"target-incompatible", "TestSpec_CheckRole", func(s Spec, env map[string]string) (Spec, map[string]string) {
			// Proven via CheckRole (role 2a + authority field);
			// the load itself succeeds — incompatibility is a
			// role verdict, asserted separately below.
			return s, env
		}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, env := base()
			s, env = c.mut(s, env)
			if c.name == "target-incompatible" {
				if err := s.CheckRole(RoleAgent); err == nil {
					t.Fatal("2a role verdict passed with authority field")
				} else if !strings.Contains(err.Error(), "DATABASE_URL") {
					t.Fatalf("verdict = %v, must name the field", err)
				}
				return
			}
			_, err := LoadSpec(s, mapLookup(env), mapKeys(env), Source{})
			if err == nil {
				t.Fatalf("%s fixture loaded (deep: %s)", c.name, c.deep)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("%s err = %v, must name %q", c.name, err, c.want)
			}
		})
	}
	// "conflicting" (file-vs-env on the same key) belongs to the
	// tooling-side secrets registry, which fails multi-source
	// loads — proven by secrets.TestLoadPrecedenceAndConflict
	// (cited, not duplicated: t1/config only ever reads the
	// process env the launcher projected).
}
