package admit

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCheckRuntimePolicyAcceptsShippedProfile proves the R12 reader
// accepts the actual shipped sdk/policy/profile.json bytes — the
// two readers agree on the one authority document.
func TestCheckRuntimePolicyAcceptsShippedProfile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "sdk", "policy", "profile.json"))
	if err != nil {
		t.Skipf("shipped profile unreadable: %v", err)
	}
	if findings := CheckRuntimePolicy(raw); len(findings) != 0 {
		t.Fatalf("shipped profile rejected: %+v", findings)
	}
}

func TestCheckRuntimePolicyMatrix(t *testing.T) {
	good := `{"version":1,"class_a_tx_default":30000000000,"class_a_tx_max":300000000000,` +
		`"class_a_statement_max":10000000000,"class_a_lock_max":5000000000,` +
		`"max_result_bytes":1048576,"tombstone_retain_days":90}`
	if findings := CheckRuntimePolicy([]byte(good)); len(findings) != 0 {
		t.Fatalf("good profile rejected: %+v", findings)
	}
	bads := map[string]string{
		"empty":        ``,
		"malformed":    `{oops`,
		"version":      `{"version":2}`,
		"zero-default": `{"version":1,"class_a_tx_default":0,"class_a_tx_max":1,"class_a_statement_max":1,"class_a_lock_max":1,"max_result_bytes":1,"tombstone_retain_days":1}`,
		"default>max":  `{"version":1,"class_a_tx_default":99,"class_a_tx_max":1,"class_a_statement_max":1,"class_a_lock_max":1,"max_result_bytes":1,"tombstone_retain_days":1}`,
		"stmt>default": `{"version":1,"class_a_tx_default":5,"class_a_tx_max":99,"class_a_statement_max":50,"class_a_lock_max":1,"max_result_bytes":1,"tombstone_retain_days":1}`,
		"zero-retain":  `{"version":1,"class_a_tx_default":5,"class_a_tx_max":99,"class_a_statement_max":1,"class_a_lock_max":1,"max_result_bytes":1,"tombstone_retain_days":0}`,
	}
	for name, doc := range bads {
		findings := CheckRuntimePolicy([]byte(doc))
		if len(findings) == 0 {
			t.Errorf("%s: accepted", name)
			continue
		}
		for _, f := range findings {
			if f.Rule != "v3/tx-policy" || f.Message == "" || f.Fix == "" {
				t.Errorf("%s: malformed finding %+v", name, f)
			}
		}
	}
}
