package policy

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// TestEvidenceFreeOfSecrets (M-10): hand-written versioned
// evidence and vision plans must never contain
// credential-shaped spans (DSNs with passwords, tokens,
// private keys). Evidence is the long-lived audit trail — a
// leaked credential there lives in history. Machine-generated
// *.jsonl/*.json dumps are excluded (they embed runtime
// output the runtime already redacts); the [REDACTED] marker
// is the sanctioned spelling (skipped). Hermetic (runs in CI
// via root go test).
func TestEvidenceFreeOfSecrets(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Dir(filepath.Dir(thisFile))
	dirs := []string{"plans/evidence", "plans/vision", "plans/api", "plans/prompt76", "plans/prompt77", "plans/prompt78"}
	var hits []string
	scanned := 0
	for _, d := range dirs {
		base := filepath.Join(root, d)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		err := filepath.WalkDir(base, func(path string, e os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				return nil
			}
			if strings.HasSuffix(e.Name(), ".jsonl") || strings.HasSuffix(e.Name(), ".json") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scanned++
			// Line-granular: pinpoint the leak. Skipped
			// (documented, provably fake): the sanctioned
			// [REDACTED] marker; localhost/loopback DSNs
			// (local-disposable
			// surface -- reachable only with machine access;
			// remote credentials still trip).
			for i, line := range strings.Split(string(raw), "\n") {
				if strings.Contains(line, "[REDACTED") ||
					strings.Contains(line, "AKIAIOSFODNN7EXAMPLE") ||
					strings.Contains(line, "localhost") ||
					strings.Contains(line, "127.0.0.1") {
					continue
				}
				if secretspan.MatchSecretSpan(line) {
					rel, _ := filepath.Rel(root, path)
					hits = append(hits, rel+":"+strconv.Itoa(i+1))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned == 0 {
		t.Fatal("evidence gate scanned zero files (vacuous)")
	}
	if len(hits) != 0 {
		t.Fatalf("credential-shaped spans in evidence: %v", hits)
	}
}
