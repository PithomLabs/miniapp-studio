package testdb

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pgProbeImage is the PG16 negative-control image (digest form;
// the version exception stands — PG16 stays retired from the
// support matrix — but even the probe refuses mutable tags).
const pgProbeImage = "postgres@sha256:5f667e716d3899b935aa34bea216fafc64aab6aa26636dae2db76881b526e614"

// pgProbeRunArgs builds the probe `docker run` argv: pinned
// image + owner labels (lane "pgprobe", common-sweep
// reconcilable). Pure (labels passed in) so tests pin it.
func pgProbeRunArgs(name string, labels []testlifecycle.Label) []string {
	args := []string{"run", "-d", "--name", name}
	for _, l := range labels {
		args = append(args, "--label", l.Key+"="+l.Value)
	}
	return append(args,
		"-e", "POSTGRES_PASSWORD=probe", "-e", "POSTGRES_DB=probe",
		"-p", "127.0.0.1:0:5432", pgProbeImage)
}

// dockerAvailable reports whether Docker can run a container here.
// Live tests skip honestly without it (documented reason, never
// silent) instead of failing the hermetic gate.
func dockerAvailable() bool {
	cmd := exec.Command("docker", "info", "--format", "{{.ServerVersion}}")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// TestVersionGate_RefusesPG16 proves the PG18-only standard against a
// REAL PostgreSQL 16 server: CheckPGMajor must refuse it. The :16
// image is a negative-control artifact only (pulled on demand,
// never used for product tests) — PG16 stays retired from the
// support matrix. Skips loudly without Docker or network.
func TestVersionGate_RefusesPG16(t *testing.T) {
	if !dockerAvailable() {
		t.Skip("needs Docker (version-gate negative control)")
	}
	if out, err := exec.Command("docker", "pull", pgProbeImage).CombinedOutput(); err != nil {
		t.Skipf("needs pg16 probe image: %s", strings.TrimSpace(string(out)))
	}
	name := fmt.Sprintf("studio-versionprobe-%d", time.Now().UnixNano())
	// No pre-remove: nano-unique names cannot collide, and
	// blind pre-rm is the wrong-kill shape the lifecycle
	// contract forbids. Owner labels (lane "pgprobe") make a
	// stranded probe reconcilable by the common sweep.
	var probe testlifecycle.SystemProber
	labels := testlifecycle.OwnerLabels(&probe, os.Getpid(), "pgprobe", false)
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })
	out, err := exec.Command("docker", pgProbeRunArgs(name, labels)...).CombinedOutput()
	if err != nil {
		t.Fatalf("start pg16: %s", strings.TrimSpace(string(out)))
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		if err := exec.Command("docker", "exec", name,
			"pg_isready", "-U", "postgres").Run(); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pg16 never became ready")
		}
		time.Sleep(time.Second)
	}
	portB, err := exec.Command("docker", "port", name, "5432").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	port := strings.TrimSpace(strings.Split(string(portB), ":")[1])
	ctx := context.Background()
	pool, err := dbenv.Pool(ctx,
		fmt.Sprintf("postgres://postgres:probe@127.0.0.1:%s/probe?sslmode=disable", port),
		mustLocalPolicy(t))
	if err != nil {
		t.Fatalf("pool on pg16 (policy must allow the dial; version gate refuses): %v", err)
	}
	defer pool.Close()
	if err := dbenv.CheckPGMajor(ctx, pool); err == nil {
		t.Fatal("CheckPGMajor accepted PG16, want refusal (PG18-only standard)")
	} else if !strings.Contains(err.Error(), "requires PostgreSQL 18") {
		t.Fatalf("wrong refusal: %v", err)
	}
}

func mustLocalPolicy(t *testing.T) dbenv.EndpointPolicy {
	t.Helper()
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	return pol
}

func TestPinnedTLSRefusesPlaintext(t *testing.T) {
	if !dockerAvailable() {
		t.Skip("needs Docker (TLS-enforcement negative control)")
	}
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL unset (TLS-enforcement negative control needs a live cluster)")
	}
	// The gate's cluster carries TLS material; a bare URL
	// (CI service included) does not satisfy the probe's
	// precondition (G3B: local-gate-only, allowlisted).
	if strings.TrimSpace(os.Getenv(LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (TLS probe needs the gate cluster)")
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Hostname() != "127.0.0.1" && parsed.Hostname() != "localhost") {
		t.Skip("TLS probe runs loopback-only")
	}
	// A verifying TLS config against a plaintext server MUST fail
	// the handshake: success would prove TLS is silently optional.
	cfg, err := pgxpool.ParseConfig(base)
	if err != nil {
		t.Fatal(err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		t.Skipf("no system CA pool: %v", err)
	}
	cfg.ConnConfig.TLSConfig = &tls.Config{ServerName: parsed.Hostname(), RootCAs: roots, MinVersion: tls.VersionTLS12}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return // refused before dial: also a pass
	}
	defer pool.Close()
	var one int
	err = pool.QueryRow(ctx, `SELECT 1`).Scan(&one)
	if err == nil {
		t.Fatal("plaintext server accepted a verifying TLS config (TLS silently optional)")
	}
	t.Logf("plaintext correctly refused: %v", err)
}

// TestPGProbeIdentity pins the probe lifecycle shape
// hermetically: pinned (digest) image + owner labels.
func TestPGProbeIdentity(t *testing.T) {
	fixture := []testlifecycle.Label{
		{Key: testlifecycle.LabelManaged, Value: "true"},
		{Key: testlifecycle.LabelLane, Value: "pgprobe"},
	}
	joined := strings.Join(pgProbeRunArgs("studio-versionprobe-1", fixture), " ")
	for _, want := range []string{
		"studio.devtest.managed=true",
		"studio.devtest.lane=pgprobe",
		pgProbeImage,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("probe argv lacks %q: %s", want, joined)
		}
	}
	if strings.Contains(joined, "postgres:16-alpine") {
		t.Fatalf("mutable tag in probe argv: %s", joined)
	}
}
