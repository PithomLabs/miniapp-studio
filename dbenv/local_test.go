package dbenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalTestPolicy_RejectsNonLoopback(t *testing.T) {
	for _, host := range []string{"10.0.0.5", "192.168.1.1", "db.internal", "ep-foo.aws.neon.tech", "", "localhost.evil.com"} {
		if _, err := LocalTestPolicy(host); err == nil {
			t.Errorf("LocalTestPolicy(%q) accepted, want refusal", host)
		}
	}
	if _, err := LocalTestPolicy(); err == nil {
		t.Error("LocalTestPolicy() with no hosts accepted, want refusal")
	}
}

func TestLocalTestPolicy_AcceptsLoopback(t *testing.T) {
	pol, err := LocalTestPolicy("127.0.0.1", "localhost")
	if err != nil {
		t.Fatalf("LocalTestPolicy(loopback): %v", err)
	}
	if !pol.IsLocalTest() {
		t.Error("local policy does not report IsLocalTest")
	}
}

func TestCheckEndpoint_LocalAcceptsPinnedDisable(t *testing.T) {
	pol, err := LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ep, err := CheckEndpoint("postgres://tester@127.0.0.1:5548/sb?sslmode=disable", pol)
	if err != nil {
		t.Fatalf("CheckEndpoint local pinned: %v", err)
	}
	if ep.Host != "127.0.0.1" || ep.Port != "5548" {
		t.Fatalf("endpoint = %+v, want host+port preserved", ep)
	}
}

func TestCheckEndpoint_LocalRejects(t *testing.T) {
	pol, err := LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"unpinned host":   "postgres://t@127.0.0.2:5432/x?sslmode=disable",
		"verify-full":     "postgres://t@127.0.0.1:5432/x?sslmode=verify-full",
		"missing sslmode": "postgres://t@127.0.0.1:5432/x",
		"non-loopback":    "postgres://t@10.9.9.9:5432/x?sslmode=disable",
		"remote host":     "postgres://t@ep-x.aws.neon.tech:5432/x?sslmode=disable",
		"bad scheme":      "mysql://t@127.0.0.1:5432/x?sslmode=disable",
	}
	for name, dsn := range cases {
		if _, err := CheckEndpoint(dsn, pol); err == nil {
			t.Errorf("local policy accepted %s (%s), want refusal", name, dsn)
		}
	}
}

func TestCheckEndpoint_NeonStillRejectsLoopback(t *testing.T) {
	pol := EndpointPolicy{ProjectID: "p", BranchID: "b", BranchName: "dev",
		Hosts: []string{"127.0.0.1"}, Protected: false}
	if _, err := CheckEndpoint("postgres://t@127.0.0.1:5432/x?sslmode=verify-full", pol); err == nil {
		t.Error("Neon policy accepted loopback despite pinned host, want refusal")
	}
}

func TestPoolConfig_TLSBranch(t *testing.T) {
	local, err := LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	lc, err := PoolConfig("postgres://t@127.0.0.1:5548/x?sslmode=disable", local)
	if err != nil {
		t.Fatalf("local PoolConfig: %v", err)
	}
	if lc.ConnConfig.TLSConfig != nil {
		t.Error("local pool got a TLS config, want plain (Docker has no certs)")
	}
	neon := EndpointPolicy{ProjectID: "p", BranchID: "b", BranchName: "dev",
		Hosts: []string{"ep-x.aws.neon.tech"}, Protected: false}
	nc, err := PoolConfig("postgres://t@ep-x.aws.neon.tech:5432/x?sslmode=verify-full", neon)
	if err != nil {
		t.Fatalf("Neon PoolConfig: %v", err)
	}
	if nc.ConnConfig.TLSConfig == nil || nc.ConnConfig.TLSConfig.ServerName != "ep-x.aws.neon.tech" {
		t.Error("Neon pool lost its pinned verifying TLS config")
	}
}

func TestRequireNeon(t *testing.T) {
	local, err := LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if err := local.RequireNeon(); err == nil {
		t.Error("RequireNeon passed a local policy, want refusal")
	}
	neon := EndpointPolicy{ProjectID: "p", BranchID: "b", BranchName: "dev",
		Hosts: []string{"ep-x.aws.neon.tech"}, Protected: false}
	if err := neon.RequireNeon(); err != nil {
		t.Errorf("RequireNeon refused a Neon policy: %v", err)
	}
}

func writeLocalBinding(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "bind.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPolicyFromFile_LocalKind(t *testing.T) {
	p := writeLocalBinding(t, `{"project_id":"local","branch_id":"t",
"branch_name":"local-test","protected":false,
"endpoint_hosts":["127.0.0.1"],"kind":"local-test"}`)
	pol, err := PolicyFromFile(p)
	if err != nil {
		t.Fatalf("local-kind binding: %v", err)
	}
	if !pol.IsLocalTest() {
		t.Error("kind=local-test binding produced an unmarked policy")
	}
	if _, err := CheckEndpoint("postgres://t@127.0.0.1:5548/x?sslmode=disable", pol); err != nil {
		t.Errorf("file-loaded local policy rejected its endpoint: %v", err)
	}
}

func TestPolicyFromFile_OldFileStaysNeon(t *testing.T) {
	p := writeLocalBinding(t, `{"project_id":"p","branch_id":"b",
"branch_name":"dev","protected":false,
"endpoint_hosts":["ep-x.aws.neon.tech"]}`)
	pol, err := PolicyFromFile(p)
	if err != nil {
		t.Fatalf("legacy binding: %v", err)
	}
	if pol.IsLocalTest() {
		t.Error("legacy binding without kind produced a marked policy")
	}
}

func TestPolicyFromFile_BadKind(t *testing.T) {
	p := writeLocalBinding(t, `{"project_id":"p","branch_id":"b",
"branch_name":"dev","protected":false,
"endpoint_hosts":["ep-x.aws.neon.tech"],"kind":"superprod"}`)
	if _, err := PolicyFromFile(p); err == nil {
		t.Error("unknown kind accepted, want refusal")
	}
	q := writeLocalBinding(t, `{"project_id":"p","branch_id":"b",
"branch_name":"dev","protected":false,
"endpoint_hosts":["ep-x.aws.neon.tech"],"kind":"local-test"}`)
	if _, err := PolicyFromFile(q); err == nil {
		t.Error("local-test kind with a remote host accepted, want refusal")
	}
}

func TestPolicyFromEnv_NeverLocal(t *testing.T) {
	t.Setenv("NEON_PROJECT_ID", "p")
	t.Setenv("NEON_BRANCH_ID", "b")
	t.Setenv("NEON_ENDPOINT_HOSTS", "ep-x.aws.neon.tech")
	t.Setenv("NEON_BRANCH_NAME", "dev")
	t.Setenv("NEON_BRANCH_PROTECTED", "false")
	pol, err := PolicyFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if pol.IsLocalTest() {
		t.Error("env-loaded policy is marked local; env must never produce local policies")
	}
	if !strings.Contains(pol.Hosts[0], "neon.tech") {
		t.Errorf("unexpected hosts %v", pol.Hosts)
	}
}
