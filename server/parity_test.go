package server

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// TestValidateParityStaticSubset proves the local runner and the
// authoritative path agree: admit.Verify called exactly as
// validate-local calls it must produce the same v3-admission +
// derived-match verdicts (and finding rules) as ValidateRun's
// static subset on the same registered snapshot. Covers a
// passing tree and a failing tree; a mismatch is a tooling
// bug (FAIL), never agent fault.
func TestValidateParityStaticSubset(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fixture string
	}{
		{"pass", "../admit/testdata/pass-v3"},
		{"fail", "../admit/testdata/fail-v3-registration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := workspaceTestServer(t)
			ctx := context.Background()
			// Distinct project per subtest: project IDs are
			// tenant-namespaced, and service lookups key by
			// id under RLS (same hygiene as the isolation
			// tests — shared ids across tenants invite
			// cross-reads under RLS-bypassing roles).
			tenant, project := "t-parity-"+tc.name, "p-parity-"+tc.name
			worktree, planID, planVersion := registerWorldClasses(t, s, tenant, project, "A")
			copyTree(t, tc.fixture, worktree)
			manifest, err := os.ReadFile(filepath.Join(worktree, "miniapp.json"))
			if err != nil {
				t.Fatal(err)
			}
			// Register + authoritative static run (default set:
			// static only, no backend needed).
			csub := testCodeSub(project, planID, planVersion)
			csub.IdemKey = testUUID(t)
			csub.Path = "."
			crec, err := s.RegisterCode(ctx, tenant, csub)
			if err != nil {
				t.Fatalf("register: %v", err)
			}
			vsub := testValidateSub(project, crec.Digest)
			vsub.IdemKey = testUUID(t)
			vout, err := s.ValidateRun(ctx, tenant, vsub)
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			det, err := s.ValidateDetails(ctx, tenant, vout.RunID, "")
			if err != nil {
				t.Fatal(err)
			}
			serverGot := map[string]string{}
			serverRules := map[string][]string{}
			for _, c := range det.Checks {
				// Server persists static checks under the
				// "verify/" prefix; strip it to compare with
				// the local verdict names.
				name, ok := strings.CutPrefix(c.Name, "verify/")
				if !ok {
					continue
				}
				serverGot[name] = c.Verdict
				serverRules[name] = append(serverRules[name], c.Evidence)
			}
			// Local side: the exact call validate-local makes.
			out, err := admit.Verify(admit.VerifyRequest{
				SnapshotDigest: crec.Digest, Class: "A",
				ContractVersion: "v3", Manifest: manifest, SrcDir: worktree,
			})
			if err != nil {
				t.Fatalf("local verify errored (not a verdict): %v", err)
			}
			localGot := map[string]string{}
			localRules := map[string][]string{}
			for _, v := range out.Validators {
				if v.Name != "v3-admission" && v.Name != "derived-match" {
					continue
				}
				localGot[v.Name] = v.Verdict
				for _, f := range v.Details {
					localRules[v.Name] = append(localRules[v.Name], f.Rule)
				}
			}
			for _, name := range []string{"v3-admission", "derived-match"} {
				if serverGot[name] != localGot[name] {
					t.Fatalf("%s verdict: server=%q local=%q", name, serverGot[name], localGot[name])
				}
			}
			// Rule-level parity on failures (server renders
			// "file [rule] message" lines; local carries rules).
			if tc.name == "fail" {
				n := len(localRules["v3-admission"]) + len(localRules["derived-match"])
				if n == 0 {
					t.Fatal("fail fixture produced zero findings (vacuous parity)")
				}
			}
			for name, rules := range localRules {
				if localGot[name] == "pass" {
					continue
				}
				joined := ""
				for _, e := range serverRules[name] {
					joined += e
				}
				sort.Strings(rules)
				for _, r := range rules {
					found := false
					for _, e := range serverRules[name] {
						if containsRule(e, r) {
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("%s: local rule %q missing server-side (server: %q)", name, r, joined)
					}
				}
			}
		})
	}
}

func containsRule(evidence, rule string) bool {
	return rule != "" && strings.Contains(evidence, rule)
}
