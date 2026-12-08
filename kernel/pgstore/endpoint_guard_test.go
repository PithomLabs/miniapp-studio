package pgstore

// Destructive-test endpoint guard (test-only; no production
// path depends on it). The adapter suite TRUNCATEs tables, so
// testDSN must prove its target is a scratch database BEFORE
// any destructive statement runs — an owner-only convention
// ("paste the right URL") is not enforcement.
//
// Rule (fail closed at every step):
//  1. Unparseable DSN -> refuse.
//  2. Loopback host -> allow (disposable local, PG18-checked).
//  3. *.neon.tech host -> allow ONLY with the pre-stamped
//     scratch marker (see TestStampScratchIdentity) + PG18.
//     A production or shared Neon database lacks the marker
//     and is refused. Branches inherit data, so the marker is
//     the identity — host/dbname strings alone prove nothing.
//  4. Anything else -> refuse (identity unverifiable).
//
// The marker is stamped once per dedicated kernel-test branch
// by the owner (task kernel:neon:stamp); stamping requires
// typing the target host, so a pasted prod URL cannot be
// stamped by accident.

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// scratchMarker is the expected identity row. Fixed string:
// re-stamp (same value) if the k18 branch is re-provisioned.
const scratchMarker = "miniapp-kernel-test/k18"

// scratchMajor is the only accepted server major version.
const scratchMajor = 18

// hostClass is the DSN-host classification. Zero value refuses.
type hostClass int

const (
	hostRefused hostClass = iota
	hostLoopback
	hostNeon
)

// classifyTestHost sorts DSN hosts. Loopback (IPv4/IPv6/localhost)
// is disposable-local; *.neon.tech needs the marker handshake;
// everything else (including bare IPs that are not loopback,
// unknown DNS, and empty hosts) refuses.
func classifyTestHost(host string) hostClass {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return hostRefused
	}
	if h == "localhost" {
		return hostLoopback
	}
	if ip := net.ParseIP(strings.Trim(h, "[]")); ip != nil {
		if ip.IsLoopback() {
			return hostLoopback
		}
		return hostRefused
	}
	if h == "neon.tech" || strings.HasSuffix(h, ".neon.tech") {
		return hostNeon
	}
	return hostRefused
}

// splitDSN parses a URL-form DSN into host + dbname. Keyword-form
// and unparseable DSNs refuse (fail closed, never guessed).
func splitDSN(dsn string) (host, db string, err error) {
	u, err := url.Parse(strings.TrimSpace(dsn))
	if err != nil || u.Host == "" {
		return "", "", fmt.Errorf("unparseable DSN (want postgres:// URL form)")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", "", fmt.Errorf("DSN scheme %q is not postgres", u.Scheme)
	}
	host = u.Hostname()
	db = strings.TrimPrefix(u.Path, "/")
	if host == "" || db == "" {
		return "", "", fmt.Errorf("DSN lacks host or database name")
	}
	return host, db, nil
}

// requireScratchEndpoint enforces the guard: it returns nil
// only for a proven-scratch target, else fails the test with
// an actionable message (never a skip — a set URL that cannot
// be proven scratch is a hard failure, not an absent proof).
func requireScratchEndpoint(t *testing.T, dsn string) {
	t.Helper()
	host, db, err := splitDSN(dsn)
	if err != nil {
		t.Fatalf("kernel:test:db refused: %v", err)
	}
	switch classifyTestHost(host) {
	case hostLoopback:
		requirePGMajor(t, dsn)
		return
	case hostNeon:
		requirePGMajor(t, dsn)
		requireScratchMarker(t, dsn, host, db)
		return
	default:
		t.Fatalf("kernel:test:db refused: host %q is neither loopback nor *.neon.tech (set KERNEL_TEST_DATABASE_URL to the k18 scratch branch)", host)
	}
}

// requirePGMajor proves PG18 from the live server.
func requirePGMajor(t *testing.T, dsn string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("kernel:test:db refused: connect: %v", err)
	}
	defer pool.Close()
	var raw string
	if err := pool.QueryRow(ctx, `SHOW server_version_num`).Scan(&raw); err != nil {
		t.Fatalf("kernel:test:db refused: version unreadable: %v", err)
	}
	num, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		t.Fatalf("kernel:test:db refused: version unparseable %q", raw)
	}
	if num/10000 != scratchMajor {
		t.Fatalf("kernel:test:db refused: PG%d (want PG%d)", num/10000, scratchMajor)
	}
}

// requireScratchMarker proves the k18 scratch identity row.
func requireScratchMarker(t *testing.T, dsn, host, db string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("kernel:test:db refused: connect: %v", err)
	}
	defer pool.Close()
	var got string
	err = pool.QueryRow(ctx, `SELECT marker FROM kernel_test_scratch_identity`).Scan(&got)
	if err != nil {
		t.Fatalf("kernel:test:db refused: %s/%s lacks the k18 scratch marker (%v) — stamp the dedicated branch once via task kernel:neon:stamp; production/shared databases must never be stamped", host, db, err)
	}
	if got != scratchMarker {
		t.Fatalf("kernel:test:db refused: scratch marker %q (want %q)", got, scratchMarker)
	}
}

// TestStampScratchIdentity is the one-time owner step that
// marks a dedicated kernel-test branch as scratch (task
// kernel:neon:stamp). It is NOT part of the suite: without
// KERNEL_SCRATCH_STAMP it skips. Stamping requires typing the
// target host (KERNEL_SCRATCH_STAMP=<host>) so a misplaced
// prod URL cannot be stamped without noticing it.
func TestStampScratchIdentity(t *testing.T) {
	dsn := os.Getenv("KERNEL_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("KERNEL_TEST_DATABASE_URL unset: nothing to stamp")
	}
	host, _, err := splitDSN(dsn)
	if err != nil {
		t.Fatalf("stamp refused: %v", err)
	}
	want := strings.TrimSpace(os.Getenv("KERNEL_SCRATCH_STAMP"))
	if want == "" {
		t.Skip("KERNEL_SCRATCH_STAMP unset: stamping is an explicit owner step (task kernel:neon:stamp)")
	}
	if !strings.EqualFold(want, host) {
		t.Fatalf("stamp refused: KERNEL_SCRATCH_STAMP=%q does not match DSN host %q (type the branch host deliberately)", want, host)
	}
	if classifyTestHost(host) == hostRefused {
		t.Fatalf("stamp refused: host %q is not loopback or *.neon.tech", host)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("stamp: connect: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS kernel_test_scratch_identity (marker text PRIMARY KEY)`); err != nil {
		t.Fatalf("stamp: create: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO kernel_test_scratch_identity (marker) VALUES ($1) ON CONFLICT (marker) DO NOTHING`, scratchMarker); err != nil {
		t.Fatalf("stamp: insert: %v", err)
	}
	t.Logf("stamped %s as k18 scratch", host)
}

// TestClassifyTestHost pins the host rule hermetically (no DB).
func TestClassifyTestHost(t *testing.T) {
	cases := []struct {
		host string
		want hostClass
	}{
		{"127.0.0.1", hostLoopback},
		{"localhost", hostLoopback},
		{"::1", hostLoopback},
		{"[::1]", hostLoopback},
		{"LOCALHOST", hostLoopback},
		{"ep-abc-123.us-east-2.aws.neon.tech", hostNeon},
		{"ep-abc-123-pooler.us-east-2.aws.neon.tech", hostNeon},
		{"neon.tech", hostNeon},
		{"", hostRefused},
		{"10.0.0.5", hostRefused},
		{"192.168.1.2", hostRefused},
		{"db.internal", hostRefused},
		{"evil-neon.tech.example.com", hostRefused},
		{"neon.tech.evil.com", hostRefused},
		{"postgres.example.com", hostRefused},
	}
	for _, tc := range cases {
		if got := classifyTestHost(tc.host); got != tc.want {
			t.Fatalf("classify(%q) = %d (want %d)", tc.host, got, tc.want)
		}
	}
}

// TestSplitDSNRefuses pins fail-closed parsing (no DB).
func TestSplitDSNRefuses(t *testing.T) {
	for _, dsn := range []string{
		"",
		"not-a-url",
		"host=db user=x", // keyword form: refused, never guessed
		"postgres://",    // no host
		"postgres://h/",  // no dbname
		"mysql://h/db",   // wrong scheme
		"http://h/db",
	} {
		if host, db, err := splitDSN(dsn); err == nil {
			t.Fatalf("splitDSN(%q) = %q/%q (want refusal)", dsn, host, db)
		}
	}
	if host, db, err := splitDSN("postgres://u:p@h:5432/mydb?sslmode=require"); err != nil || host != "h" || db != "mydb" {
		t.Fatalf("valid DSN rejected: %q/%q %v", host, db, err)
	}
}
