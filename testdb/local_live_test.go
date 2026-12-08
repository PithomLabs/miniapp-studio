package testdb

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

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
