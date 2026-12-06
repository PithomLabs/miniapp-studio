package testdb

import (
	"context"
	"crypto/tls"
	"database/sql"
	"net/url"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// requireNeonEnv returns the Neon branch policy or skips declared-
// hosted. Every test in this file proves a hosted-only property
// (P7-1 R1 gap-fill); under the local gate they skip T2:, and the
// narrow Neon suite runs them. The skip precedes any helper that
// could skip with a non-declared reason.
func requireNeonEnv(t *testing.T) dbenv.EndpointPolicy {
	t.Helper()
	pol, err := dbenv.PolicyFromEnv()
	if err != nil {
		t.Skipf("T2: live hosted proof needs a bound Neon branch: %v", err)
	}
	if pol.IsLocalTest() {
		t.Skip("T2: live hosted proof needs a Neon (not local-test) policy")
	}
	return pol
}

// TestLiveTLSVerifiedConnectionDB proves the pinned TLS contract
// against the REAL endpoint. PRIMARY assertion is client-side:
// our dbenv-pinned config must negotiate verified TLS 1.2+ with
// a peer chain (this is the leg our TLSConfig governs).
// Server-side pg_stat_ssl is recorded as diagnostics only: pooled
// or proxied endpoints terminate client TLS before Postgres, so
// the server view can legitimately show ssl=false while the
// client leg is verified (P7-5 owner-run finding — the original
// server-side assertion was the wrong oracle through a proxy).
// Docker (no TLS material) cannot prove any of this.
func TestLiveTLSVerifiedConnectionDB(t *testing.T) {
	pol := requireNeonEnv(t)
	dsn := RunDSN(t)
	ctx := context.Background()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	raw := conn.Conn().PgConn().Conn()
	tlsConn, ok := raw.(*tls.Conn)
	if !ok {
		t.Fatalf("client connection is %T, not TLS (pinning bypassed?)", raw)
	}
	st := tlsConn.ConnectionState()
	if !st.HandshakeComplete {
		t.Fatal("TLS handshake incomplete")
	}
	if st.Version < tls.VersionTLS12 {
		t.Fatalf("TLS version = %x, want >= 1.2", st.Version)
	}
	if len(st.PeerCertificates) == 0 {
		t.Fatal("no peer certificates (chain unverified)")
	}
	if len(st.VerifiedChains) == 0 {
		t.Fatal("no verified chains (hostname/chain verification did not run)")
	}
	t.Logf("client TLS verified: version=%x cipher=%x peer=%s",
		st.Version, st.CipherSuite, st.PeerCertificates[0].Subject)
	var usedTLS bool
	var version, cipher sql.NullString
	err = conn.QueryRow(ctx, `SELECT ssl, version, cipher FROM pg_stat_ssl
		WHERE pid = pg_backend_pid()`).Scan(&usedTLS, &version, &cipher)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("server-side view (diagnostic only behind proxies): ssl=%v version=%q cipher=%q",
		usedTLS, version.String, cipher.String)
}

// TestLiveBranchBindingDB proves end-to-end that the provisioned
// run database sits on the policy-bound branch endpoint (host
// membership re-asserted on the live connection, not trusted from
// filenames), at the required major version.
func TestLiveBranchBindingDB(t *testing.T) {
	pol := requireNeonEnv(t)
	dsn := RunDSN(t)
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	host := strings.ToLower(parsed.Hostname())
	bound := false
	for _, h := range pol.Hosts {
		if host == h {
			bound = true
			break
		}
	}
	if !bound {
		t.Fatalf("run DSN host %q not in policy hosts %v", host, pol.Hosts)
	}
	pool, err := dbenv.Pool(context.Background(), dsn, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := dbenv.CheckPGMajor(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	var db string
	if err := pool.QueryRow(context.Background(), `SELECT current_database()`).Scan(&db); err != nil {
		t.Fatal(err)
	}
	MustTestDB(t, db)
}

// TestLiveSuspendScopeDocuments the accepted residual: Neon compute
// suspension drops session-scoped state (advisory locks, temp
// tables), which no gate can deterministically induce (suspend
// needs minutes of provider-side idle). Instead of faking that
// proof, this test proves the mechanism that makes suspension
// safe: Studio's advisory locks are xact-scoped, so a second
// session observes held-during-transaction and released-after-
// rollback. A suspend mid-transaction therefore surfaces as a
// connection error the caller must already handle — ownership
// can never strand across sessions.
func TestLiveSuspendScopeDocuments(t *testing.T) {
	pol := requireNeonEnv(t)
	dsn := RunDSN(t)
	ctx := context.Background()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tryLock := func() bool {
		t.Helper()
		var held bool
		if err := pool.QueryRow(ctx,
			`SELECT pg_try_advisory_xact_lock(424242)`).Scan(&held); err != nil {
			t.Fatal(err)
		}
		return held
	}
	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_xact_lock(424242)`); err != nil {
		t.Fatal(err)
	}
	if tryLock() {
		t.Fatal("second session acquired a held xact lock")
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if !tryLock() {
		t.Fatal("xact lock not released after rollback (suspend could strand it)")
	}
}
