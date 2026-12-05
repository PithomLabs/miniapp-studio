package testdb

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestBinding(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "bind.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const localBindingDoc = `{"project_id":"local","branch_id":"t",
"branch_name":"local-test","protected":false,
"endpoint_hosts":["127.0.0.1"],"kind":"local-test"}`

const neonBindingDoc = `{"project_id":"p","branch_id":"b",
"branch_name":"dev","protected":false,
"endpoint_hosts":["ep-x.aws.neon.tech"]}`

func TestPolicyPrefersLocalBinding(t *testing.T) {
	p := writeTestBinding(t, localBindingDoc)
	t.Setenv(LocalBindingEnv, p)
	// Neon env deliberately ABSENT: the local file alone must bind.
	t.Setenv("NEON_PROJECT_ID", "")
	pol := Policy(t)
	if !pol.IsLocalTest() {
		t.Fatal("Policy did not honor the local-test binding file")
	}
}

func TestPolicyFallsThroughToNeon(t *testing.T) {
	t.Setenv(LocalBindingEnv, "")
	t.Setenv("NEON_PROJECT_ID", "p")
	t.Setenv("NEON_BRANCH_ID", "b")
	t.Setenv("NEON_ENDPOINT_HOSTS", "ep-x.aws.neon.tech")
	t.Setenv("NEON_BRANCH_NAME", "dev")
	t.Setenv("NEON_BRANCH_PROTECTED", "false")
	pol := Policy(t)
	if pol.IsLocalTest() {
		t.Fatal("Policy marked a Neon binding local without a local file")
	}
}
