package admit

// G3-03 role/target matrix tests (EX-08/EX-13): positive and negative
// coverage of the canonical matrix, declaration requirements, and
// authority components, plus the post-admission mutation property
// (role/target bytes are inside the closure digest).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoleTargetMatrix(t *testing.T) {
	cases := []struct {
		role, target string
		isolated     bool
		want         bool
	}{
		{"2a", "sprite", false, true},
		{"2a", "machine", false, false},
		{"2b", "machine", false, true},
		{"2b", "sprite", false, false},
		{"ui-edge", "machine", false, true},
		{"ui-edge", "sprite", false, false},
		{"2b", "sprite", true, true},       // isolated task bound to sprite
		{"2a", "sprite", true, true},       // isolated task bound to sprite
		{"ui-edge", "sprite", true, false}, // isolated never under ui-edge
		{"2a", "local", false, true},       // dev-only target
		{"2b", "local", true, true},        // dev-only target
		{"2c", "sprite", false, false},     // no third numbered role
		{"2b", "cloud", false, false},      // unknown target
		{"", "machine", false, false},
		{"2b", "", false, false},
	}
	for _, c := range cases {
		if got := RoleTargetAllowed(c.role, c.target, c.isolated); got != c.want {
			t.Errorf("RoleTargetAllowed(%q,%q,%v) = %v, want %v", c.role, c.target, c.isolated, got, c.want)
		}
	}
}

func rulesOf(fs []Finding) map[string]bool {
	m := map[string]bool{}
	for _, f := range fs {
		m[f.Rule] = true
	}
	return m
}

func TestCheckRoleTargetFindings(t *testing.T) {
	bad := []struct {
		name string
		w    WorkflowDecl
		rule string
	}{
		{"missing role", WorkflowDecl{ID: "w", Class: "B", Target: "machine", Database: "neon"}, "role-target/missing-role"},
		{"missing target", WorkflowDecl{ID: "w", Class: "B", Role: "2b", Database: "neon"}, "role-target/missing-target"},
		{"unknown role", WorkflowDecl{ID: "w", Class: "B", Role: "2c", Target: "machine", Database: "neon"}, "role-target/unknown-role"},
		{"unknown target", WorkflowDecl{ID: "w", Class: "B", Role: "2b", Target: "cloud", Database: "neon"}, "role-target/unknown-target"},
		{"2a on machine", WorkflowDecl{ID: "w", Class: "B", Role: "2a", Target: "machine"}, "role-target/matrix"},
		{"2b on sprite", WorkflowDecl{ID: "w", Class: "B", Role: "2b", Target: "sprite", Database: "neon"}, "role-target/matrix"},
		{"2a with database", WorkflowDecl{ID: "w", Class: "A", Role: "2a", Target: "sprite", Database: "neon"}, "role-target/2a-database"},
		{"ui-edge with database", WorkflowDecl{ID: "w", Class: "B", Role: "ui-edge", Target: "machine", Database: "neon"}, "role-target/ui-edge-database"},
		{"ui-edge durable", WorkflowDecl{ID: "w", Class: "B", Role: "ui-edge", Target: "machine", Substrate: "dbos"}, "role-target/ui-edge-authority"},
		{"isolated ui-edge", WorkflowDecl{ID: "w", Class: "B", Role: "ui-edge", Target: "sprite", IsolatedTask: true}, "role-target/matrix"},
	}
	for _, c := range bad {
		m := Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{c.w}}
		if !rulesOf(checkRoleTarget(m))[c.rule] {
			t.Errorf("%s: findings %v missing rule %s", c.name, rulesOf(checkRoleTarget(m)), c.rule)
		}
	}
	good := []WorkflowDecl{
		{ID: "core", Class: "B", Role: "2b", Target: "machine", Database: "neon"},
		{ID: "conv", Class: "A", Role: "2a", Target: "sprite"},
		{ID: "edge", Class: "B", Role: "ui-edge", Target: "machine", Substrate: "go"},
		{ID: "iso", Class: "B", Role: "2b", Target: "sprite", IsolatedTask: true, Database: "neon"},
		{ID: "dev", Class: "B", Role: "2b", Target: "local", Database: "neon"},
		{ID: "unclassified", Class: "", Role: "2b", Target: "machine"},
	}
	for _, w := range good {
		m := Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{w}}
		if fs := checkRoleTarget(m); len(fs) != 0 {
			t.Errorf("workflow %q: unexpected findings %v", w.ID, fs)
		}
	}
	// 2a/ui-edge database exemption in substrate: no missing-database
	// finding for authority-free roles (checkRoleTarget separately
	// rejects declaring one).
	m := Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{good[1], good[2]}}
	for _, f := range checkSubstrate(m, ".") {
		if f.Rule == "substrate/database" {
			t.Errorf("substrate/database finding for 2a/ui-edge workflow: %v", f)
		}
	}
}

// TestRoleTargetPostAdmissionMutationDigest pins that role/target
// declarations live inside the admitted snapshot bytes: mutating
// them after admission changes the closure ManifestSHA, so Verify
// against the original digest fails closed.
func TestRoleTargetPostAdmissionMutationDigest(t *testing.T) {
	base := map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	}
	mk := func(role string) string {
		files := map[string]string{}
		for k, v := range base {
			files[k] = v
		}
		files["miniapp.json"] = `{"id":"rt","owner":"t","workflows":[{"id":"w","class":"B","substrate":"go","database":"neon","role":"` + role + `","target":"machine","files":["*.go"]}]}`
		return closureFixture(t, files)
	}
	d1, err := Digest(mk("2b"), "")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := Digest(mk("2a"), "")
	if err != nil {
		t.Fatal(err)
	}
	if d1.ManifestSHA == d2.ManifestSHA {
		t.Fatal("role mutation did not change ManifestSHA (post-admission change would go undetected)")
	}
	if len(d1.ManifestSHA) != 64 {
		t.Fatalf("ManifestSHA = %q, want 64-hex digest", d1.ManifestSHA)
	}
	// Sanity: the mutated manifest file really differs on disk.
	b1, _ := os.ReadFile(filepath.Join(mk("2b"), "miniapp.json"))
	if !strings.Contains(string(b1), `"2b"`) {
		t.Fatal("fixture drift")
	}
}

// TestCheckEgressFailClosed pins G4-07: egress-restricted Machine
// (and local) workloads are rejected at admission because no
// enforceable egress point exists there; Sprite binding is the
// owned NetworkPolicy layer.
func TestCheckEgressFailClosed(t *testing.T) {
	mk := func(target string) Manifest {
		return Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{
			{ID: "w", Class: "B", Role: "2b", Target: target, EgressRestricted: true, Database: "neon"},
		}}
	}
	for _, tc := range []struct {
		target string
		denied bool
	}{
		{"machine", true},
		{"local", true},
		{"sprite", false},
	} {
		fs := checkEgress(mk(tc.target))
		denied := rulesOf(fs)["egress/machine-unresolved"]
		if denied != tc.denied {
			t.Errorf("target %s: denied=%v want %v (findings=%v)", tc.target, denied, tc.denied, fs)
		}
	}
	// Unrestricted workloads unaffected on any target.
	m := Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "B", Role: "2b", Target: "machine", Database: "neon"},
	}}
	if fs := checkEgress(m); len(fs) != 0 {
		t.Fatalf("unrestricted machine workflow flagged: %v", fs)
	}
}

// TestOneShotDisabled pins the G4-03 kill-switch DEFER: declaring
// one-shot execution fails admission closed; absence is unaffected.
func TestOneShotDisabled(t *testing.T) {
	m := Manifest{ID: "x", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "B", Role: "2b", Target: "machine", OneShot: true, Database: "neon"},
	}}
	fs := checkOneShotDisabled(m)
	if len(fs) != 1 || fs[0].Rule != "oneshot/disabled" {
		t.Fatalf("one-shot findings = %v, want one oneshot/disabled", fs)
	}
	m.Workflows[0].OneShot = false
	if fs := checkOneShotDisabled(m); len(fs) != 0 {
		t.Fatalf("non-one-shot workflow flagged: %v", fs)
	}
}
