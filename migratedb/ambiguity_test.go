package migratedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Ambiguity battery (§B.3): real Docker PG18 behind the scriptable
// proxy. Every test asserts exact COMMIT counts (harness
// self-check), the reconciled outcome, server-side truth, and
// driver state. Table per test-database isolation.

func dockerConfig(t *testing.T, addr, dbName string, log *eventLog) Config {
	t.Helper()
	ccfg, err := pgx.ParseConfig("postgres://postgres:postgres@" + addr + "/" + dbName + "?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		ConnConfig:     *ccfg,
		Table:          "schema_migrations",
		OpTimeout:      2 * time.Second,
		LockTimeout:    2 * time.Second,
		CleanupTimeout: 2 * time.Second,
		Sink:           log.sink,
	}
	cfg.withDefaults() // production defaults (incl. ConnectTimeout); Open does this, white-box must too
	return cfg
}

func freshDB(t *testing.T, dockerAddr, stem string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("vb_")
	for _, r := range strings.ToLower(stem) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	name := b.String()
	out, err := exec.Command("docker", "exec", dockerPGContainer, "psql",
		"-h", "127.0.0.1", "-U", "postgres", "-c", fmt.Sprintf(`CREATE DATABASE "%s"`, name)).CombinedOutput()
	if err != nil {
		t.Fatalf("create db: %v (%s)", err, out)
	}
	return name
}

func mustOpen(t *testing.T, addr, dbName string, log *eventLog) *Driver {
	t.Helper()
	return mustOpenCfg(t, addr, dbName, log, nil)
}

func mustOpenCfg(t *testing.T, addr, dbName string, log *eventLog, mutate func(*Config)) *Driver {
	t.Helper()
	cfg := dockerConfig(t, addr, dbName, log)
	if mutate != nil {
		mutate(&cfg)
	}
	drv, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

// readMarkerDirect reads the marker table bypassing the proxy.
func readMarkerDirect(t *testing.T, dbName string) (v int, dirty, empty bool) {
	t.Helper()
	out, err := exec.Command("docker", "exec", dockerPGContainer, "psql",
		"-h", "127.0.0.1", "-U", "postgres", "-d", dbName, "-tAc",
		"SELECT version, dirty FROM public.schema_migrations LIMIT 1").CombinedOutput()
	if err != nil {
		t.Fatalf("direct read: %v (%s)", err, out)
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return 0, false, true
	}
	var dr string
	if _, err := fmt.Sscanf(s, "%d|%s", &v, &dr); err != nil {
		t.Fatalf("parse marker %q: %v", s, err)
	}
	return v, dr == "t", false
}

func countMarkerRows(t *testing.T, dbName string) int {
	t.Helper()
	out, err := exec.Command("docker", "exec", dockerPGContainer, "psql",
		"-h", "127.0.0.1", "-U", "postgres", "-d", dbName, "-tAc",
		"SELECT COUNT(*) FROM public.schema_migrations").CombinedOutput()
	if err != nil {
		t.Fatalf("direct count: %v (%s)", err, out)
	}
	var n int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(out)), "%d", &n); err != nil {
		t.Fatalf("parse count %q: %v", out, err)
	}
	return n
}

func phasesOf(log *eventLog) []string {
	log.mu.Lock()
	defer log.mu.Unlock()
	var out []string
	for _, e := range log.events {
		out = append(out, e.Phase)
	}
	return out
}

func requirePhase(t *testing.T, log *eventLog, phase string) {
	t.Helper()
	for _, p := range phasesOf(log) {
		if p == phase {
			return
		}
	}
	t.Fatalf("missing event phase %q (have %v)", phase, phasesOf(log))
}

func passAfter(n int, first proxyConnSpec) func(int) proxyConnSpec {
	return func(idx int) proxyConnSpec {
		if idx == n {
			return first
		}
		return proxyConnSpec{mode: pxyPass}
	}
}

// passAfterString faults conn n by swallowing a non-COMMIT needle
// (e.g. ROLLBACK hangs); all other conns pass.
func passAfterString(n int, needle string) func(int) proxyConnSpec {
	return func(idx int) proxyConnSpec {
		if idx == n {
			return proxyConnSpec{mode: pxyDropCommit, needle: []byte(needle)}
		}
		return proxyConnSpec{mode: pxyPass}
	}
}

func sqlOpen(t *testing.T, dockerAddr, dbName string) *sql.DB {
	t.Helper()
	ccfg, err := pgx.ParseConfig("postgres://postgres:postgres@" + dockerAddr + "/" + dbName + "?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	return sql.OpenDB(stdlib.GetConnector(*ccfg))
}

func execSQL(t *testing.T, dbName, stmt string) string {
	t.Helper()
	out, err := exec.Command("docker", "exec", dockerPGContainer, "psql",
		"-h", "127.0.0.1", "-U", "postgres", "-t", "-A", "-d", dbName, "-c", stmt).CombinedOutput()
	if err != nil {
		t.Fatalf("exec %q: %v (%s)", stmt, err, out)
	}
	return strings.TrimSpace(string(out))
}

// Applied-then-ack-lost: server committed, client never saw it.
// Reconcile must report the TRUE outcome (nil), not UNKNOWN.
func TestAmbiguousCommitAppliedReportsCommitted(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "applied")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfter(1, proxyConnSpec{mode: pxyHoldAcksAfterCommit}))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	pidBefore := drv.pid
	if pidBefore == 0 {
		t.Fatal("no backend pid captured at Open")
	}
	if err := drv.SetVersion(7, false); err != nil {
		t.Fatalf("SetVersion: %v", err)
	}
	if got := proxy.forwardedCommits(); got != 1 {
		t.Fatalf("forwarded COMMITs = %d, want 1 (exactly-once attempt)", got)
	}
	if got := proxy.swallowedCommits(); got != 0 {
		t.Fatalf("swallowed COMMITs = %d, want 0", got)
	}
	if got := proxy.heldBytes.Load(); got == 0 {
		t.Fatal("harness vacuous: no ack bytes held")
	}
	if drv.pid == pidBefore {
		t.Fatal("same backend after reconcile: fresh conn unproven")
	}
	if v, dr, empty := readMarkerDirect(t, dbName); empty || v != 7 || dr {
		t.Fatalf("server marker = (%d,%v,%v), want (7,false,present)", v, dr, empty)
	}
	requirePhase(t, &log, "set_version_ambiguous")
	requirePhase(t, &log, "set_version_reconnect")
	if v, dr, err := drv.Version(); err != nil || v != 7 || dr {
		t.Fatalf("post-reconcile Version = (%d,%v,%v)", v, dr, err)
	}
}

// Never-sent: COMMIT swallowed, tx open server-side. Our close aborts
// it; the gate proves death; the re-read proves absence; ONE retry
// lands it. Independent-connection proof via pid change.
func TestAmbiguousCommitNeverSentRetriesOnce(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "neversent")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfter(1, proxyConnSpec{mode: pxyDropCommit}))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	pidBefore := drv.pid
	if err := drv.SetVersion(7, false); err != nil {
		t.Fatalf("SetVersion: %v", err)
	}
	if got := proxy.swallowedCommits(); got != 1 {
		t.Fatalf("swallowed COMMITs = %d, want 1", got)
	}
	if got := proxy.forwardedCommits(); got != 1 {
		t.Fatalf("forwarded COMMITs = %d, want 1 (the single retry)", got)
	}
	if drv.pid == pidBefore {
		t.Fatal("same backend after reconcile: fresh conn unproven")
	}
	if v, dr, empty := readMarkerDirect(t, dbName); empty || v != 7 || dr {
		t.Fatalf("server marker = (%d,%v,%v), want (7,false,present)", v, dr, empty)
	}
	requirePhase(t, &log, "set_version_retry")
	requirePhase(t, &log, "set_version_gate")
}

// Unreadable reconcile: ack lost AND fresh conn dead. UNKNOWN (typed,
// findable), poisoned, no retry, and the applied marker on the server
// proves we never claim rollback.
func TestReconcileUnreadableUnknown(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "unreadable")
	var log eventLog
	proxy := newPGProxy(t, docker, func(idx int) proxyConnSpec {
		if idx == 1 {
			return proxyConnSpec{mode: pxyHoldAcksAfterCommit}
		}
		return proxyConnSpec{mode: pxyBlackhole}
	})
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	err := drv.SetVersion(7, false)
	var unknown *VersionUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("SetVersion err = %v, want VersionUnknownError", err)
	}
	if got := proxy.forwardedCommits(); got != 1 {
		t.Fatalf("forwarded COMMITs = %d, want 1 (no retry on UNKNOWN)", got)
	}
	if _, _, verr := drv.Version(); verr == nil {
		t.Fatal("Version succeeded on a poisoned driver")
	}
	if drv.conn != nil {
		t.Fatal("poisoned conn retained (must be abandoned)")
	}
	if v, dr, empty := readMarkerDirect(t, dbName); empty || v != 7 || dr {
		t.Fatalf("server marker = (%d,%v,%v), want applied (7,false)", v, dr, empty)
	}
}

// Still-running original: the zombie server tx is alive (and lock
// holding) when reconcile begins. Active termination ends it, the
// gate confirms death, the read proves absence, one retry lands it —
// the TRUE outcome, never a guess, never a hang.
func TestAmbiguousStillRunningResolves(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "zombie")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfter(1, proxyConnSpec{mode: pxyDropCommit, zombie: true}))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	start := time.Now()
	if err := drv.SetVersion(7, false); err != nil {
		t.Fatalf("SetVersion: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Fatalf("unbounded reconcile: %s", elapsed)
	}
	if got := proxy.swallowedCommits(); got != 1 {
		t.Fatalf("swallowed COMMITs = %d, want 1", got)
	}
	if got := proxy.forwardedCommits(); got != 1 {
		t.Fatalf("forwarded COMMITs = %d, want 1 (the single retry)", got)
	}
	if v, dr, empty := readMarkerDirect(t, dbName); empty || v != 7 || dr {
		t.Fatalf("server marker = (%d,%v,%v), want (7,false,present)", v, dr, empty)
	}
	// The zombie backend is dead (terminated, not passively waited
	// out): no idle-in-transaction backend may remain in this DB.
	if n := execSQL(t, dbName, "SELECT COUNT(*) FROM pg_stat_activity WHERE datname = '"+dbName+"' AND state LIKE 'idle in transaction%'"); n != "0" {
		t.Fatalf("zombie backends remain: %s", n)
	}
	requirePhase(t, &log, "set_version_terminate")
}

// Double fault: the retry's commit is swallowed too. The retry's own
// ambiguity reconciles (terminate + death + absent) and, the single
// retry exhausted, reports UNKNOWN — never a third attempt.
func TestAmbiguousRetryExhaustedUnknown(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "retryex")
	var log eventLog
	// Drop on EVERY conn: pgx CancelRequests consume proxy conn
	// indexes unpredictably, so index-scoped faults are fragile.
	// Non-COMMIT traffic (reconcile reads, gate, terminate) is
	// unaffected — only COMMIT bytes trigger the drop.
	dropAll := func(int) proxyConnSpec { return proxyConnSpec{mode: pxyDropCommit} }
	proxy := newPGProxy(t, docker, dropAll)
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	err := drv.SetVersion(7, false)
	var unknown *VersionUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("SetVersion err = %v, want VersionUnknownError", err)
	}
	if !strings.Contains(unknown.Reason, "retry-ambiguous") {
		t.Fatalf("reason = %q, want retry-ambiguous", unknown.Reason)
	}
	if got := proxy.swallowedCommits(); got != 2 {
		t.Fatalf("swallowed COMMITs = %d, want 2 (attempt + single retry)", got)
	}
	if got := proxy.forwardedCommits(); got != 0 {
		t.Fatalf("forwarded COMMITs = %d, want 0", got)
	}
	if !drv.poisoned.Load() {
		t.Fatal("driver not poisoned after exhausted UNKNOWN")
	}
}

// Gate-timeout branch, white-box: a held-open idle-in-transaction
// backend (no table locks) keeps the gate polling to its bound.
func TestBackendGateTimeoutUnknown(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "gate")
	ctx := context.Background()
	heldDB := sqlOpen(t, docker, dbName)
	defer func() { _ = heldDB.Close() }()
	held, err := heldDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Close() }()
	if _, err := held.ExecContext(ctx, "BEGIN"); err != nil {
		t.Fatal(err)
	}
	var pid int32
	var started time.Time
	if err := held.QueryRowContext(ctx, `SELECT pg_backend_pid(), backend_start FROM pg_stat_activity WHERE pid = pg_backend_pid()`).Scan(&pid, &started); err != nil {
		t.Fatal(err)
	}
	d := &Driver{cfg: Config{OpTimeout: 500 * time.Millisecond, Sink: func(Event) {}}, pid: pid, backendStart: started}
	gateDB := sqlOpen(t, docker, dbName)
	defer func() { _ = gateDB.Close() }()
	gateConn, err := gateDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gateConn.Close() }()
	start := time.Now()
	err = d.waitBackendGone(gateConn, 1)
	if elapsed := time.Since(start); elapsed < 500*time.Millisecond || elapsed > 30*time.Second {
		t.Fatalf("gate bound violated: %s", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("gate err = %v, want DeadlineExceeded", err)
	}
	if _, err := held.ExecContext(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
}

// Concurrent marker writers on one driver: serialized, all succeed,
// single-row table, each attempt commits exactly once.
func TestSetVersionConcurrentSameDriver(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "conc")
	var log eventLog
	proxy := newPGProxy(t, docker, func(int) proxyConnSpec { return proxyConnSpec{mode: pxyPass} })
	// Simple protocol: the prepared-statement cache would hide
	// repeat COMMITs from the proxy (first prepare carries the text,
	// later executions reference the stmt name). The exactly-once
	// property is protocol-independent; simple mode only makes it
	// observable on every attempt.
	drv := mustOpenCfg(t, proxy.addr(), dbName, &log, func(c *Config) {
		c.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	})
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = drv.SetVersion(100+i, i%2 == 0)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("writer %d: %v", i, err)
		}
	}
	if got := proxy.forwardedCommits(); got != n {
		t.Fatalf("forwarded COMMITs = %d, want %d (exactly-once each)", got, n)
	}
	if got := countMarkerRows(t, dbName); got != 1 {
		t.Fatalf("marker rows = %d, want 1 (TRUNCATE interleaved?)", got)
	}
	v, dr, empty := readMarkerDirect(t, dbName)
	if empty || v < 100 || v >= 100+n || dr != ((v-100)%2 == 0) {
		t.Fatalf("final marker incoherent: (%d,%v)", v, dr)
	}
	if cv := drv.version.Load(); cv != int64(v) {
		t.Fatalf("cache %d != marker %d", cv, v)
	}
}

// Concurrent writers through one ambiguity: both succeed, no
// interleave, no cross-read reconciliation.
func TestAmbiguousConcurrentNoInterleave(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "concamb")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfter(1, proxyConnSpec{mode: pxyHoldAcksAfterCommit}))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = drv.SetVersion(21+i, false)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("writer %d: %v", i, err)
		}
	}
	if got := proxy.forwardedCommits(); got != 2 {
		t.Fatalf("forwarded COMMITs = %d, want 2", got)
	}
	if got := countMarkerRows(t, dbName); got != 1 {
		t.Fatalf("marker rows = %d, want 1", got)
	}
	v, _, empty := readMarkerDirect(t, dbName)
	if empty || (v != 21 && v != 22) {
		t.Fatalf("final marker = %d, want 21 or 22", v)
	}
}

// Normal path on real PG (unchanged behavior) + crash-equivalence:
// a fresh driver always reads a consistent marker.
func TestSetVersionNormalDocker(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "normal")
	var log eventLog
	drv := mustOpen(t, docker, dbName, &log) // direct, no proxy
	if v, dr, err := drv.Version(); err != nil || v != database.NilVersion || dr {
		t.Fatalf("fresh Version = (%d,%v,%v)", v, dr, err)
	}
	if err := drv.SetVersion(3, false); err != nil {
		t.Fatalf("SetVersion: %v", err)
	}
	if v, dr, err := drv.Version(); err != nil || v != 3 || dr {
		t.Fatalf("Version = (%d,%v,%v)", v, dr, err)
	}
	if err := drv.SetVersion(4, true); err != nil {
		t.Fatalf("SetVersion dirty: %v", err)
	}
	var log2 eventLog
	fresh := mustOpen(t, docker, dbName, &log2) // crash-equivalent reader
	if v, dr, err := fresh.Version(); err != nil || v != 4 || !dr {
		t.Fatalf("fresh-reader Version = (%d,%v,%v)", v, dr, err)
	}
}

// TRUNCATE-only attempt (NilVersion,clean) under lost ack: committed
// and never-ran are state-identical, so reconcile succeeds vacuously
// instead of reporting UNKNOWN.
func TestSetVersionTruncateOnlyVacuous(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "trunconly")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfter(1, proxyConnSpec{mode: pxyHoldAcksAfterCommit}))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	if err := drv.SetVersion(database.NilVersion, false); err != nil {
		t.Fatalf("SetVersion: %v", err)
	}
	if _, _, empty := readMarkerDirect(t, dbName); !empty {
		t.Fatal("marker present after TRUNCATE-only commit")
	}
}

// Blackholed Begin: the BEGIN bytes never reach the server, so no
// transaction ever starts — a definite timeout failure (commit never
// attempted ⟹ no ambiguity, no reconcile, no UNKNOWN) + poison.
// (DB name must avoid the needle: startup packets carry it.)
func TestSetVersionBlackholedBeginDefinite(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "blkstart")
	var log eventLog
	proxy := newPGProxy(t, docker, passAfterString(1, "BEGIN"))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	err := drv.SetVersion(7, false)
	var unknown *VersionUnknownError
	if errors.As(err, &unknown) {
		t.Fatalf("definite begin-timeout reported UNKNOWN: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "transaction start failed") {
		t.Fatalf("err = %v, want transaction-start failure", err)
	}
	if !drv.poisoned.Load() {
		t.Fatal("driver not poisoned after transport timeout")
	}
}

// Rollback that never answers: the ORIGINAL Exec error stands
// (aborting never applies — no ambiguity), the conn is abandoned.
func TestSetVersionRollbackTimeoutAbandons(t *testing.T) {
	docker := dockerPGAddr(t)
	// NOTE: DB name must not contain the needle (startup packets
	// carry the DB name through the matching proxy).
	dbName := freshDB(t, docker, "rbto")
	var log eventLog
	// Pass everything until ROLLBACK appears, then swallow it: the
	// Exec failure is real (table dropped), the rollback hangs.
	proxy := newPGProxy(t, docker, passAfterString(1, "ROLLBACK"))
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	// Break the table out-of-band so INSERT fails deterministically.
	execSQL(t, dbName, "DROP TABLE public.schema_migrations")
	start := time.Now()
	err := drv.SetVersion(7, false)
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Fatalf("unbounded rollback wait: %s", elapsed)
	}
	var unknown *VersionUnknownError
	if errors.As(err, &unknown) {
		t.Fatalf("definite exec-failure reported UNKNOWN: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "42P01") {
		t.Fatalf("err = %v, want the original 42P01 failure", err)
	}
	if !drv.poisoned.Load() || drv.conn != nil {
		t.Fatal("wedged-rollback conn not abandoned")
	}
}

// Goroutine hygiene across repeated ambiguity cycles (proxy FINs let
// every close-drain complete — full cleanup is provable here).
func TestSetVersionAmbiguousNoLeak(t *testing.T) {
	docker := dockerPGAddr(t)
	holdAll := func(int) proxyConnSpec { return proxyConnSpec{mode: pxyHoldAcksAfterCommit} }
	cycle := func(tag string) {
		dbName := freshDB(t, docker, tag)
		var log eventLog
		proxy := newPGProxy(t, docker, holdAll)
		drv := mustOpen(t, proxy.addr(), dbName, &log)
		_ = drv.SetVersion(7, false)
		_ = drv.Close()
		// Release held sockets NOW (not at test-end cleanup) so
		// wedged-commit goroutines exit before accounting.
		proxy.close()
	}
	cycle("leakwarm") // warm caches, pools, first-time inits
	baseline := runtime.NumGoroutine()
	for i := 0; i < 3; i++ {
		cycle(fmt.Sprintf("leak%d", i))
	}
	deadline := time.Now().Add(10 * time.Second)
	for runtime.NumGoroutine() > baseline && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > baseline {
		t.Errorf("goroutines grew %d -> %d across ambiguous cycles", baseline, got)
	}
}

// Crash-equivalence after UNKNOWN: a fresh driver reads the last
// consistent state (never torn, never an error).
func TestAmbiguousCrashEquivalence(t *testing.T) {
	docker := dockerPGAddr(t)
	dbName := freshDB(t, docker, "crash")
	var log eventLog
	holdAll := func(int) proxyConnSpec { return proxyConnSpec{mode: pxyHoldAcksAfterCommit} }
	proxy := newPGProxy(t, docker, holdAll)
	drv := mustOpen(t, proxy.addr(), dbName, &log)
	// Every attempt goes ambiguous-but-applied (acks held); each
	// reconciles to committed on its adopted connection.
	if err := drv.SetVersion(5, false); err != nil {
		t.Fatalf("setup SetVersion: %v", err)
	}
	if err := drv.SetVersion(6, true); err != nil {
		t.Fatalf("ambiguous SetVersion: %v", err)
	}
	var log2 eventLog
	fresh := mustOpen(t, docker, dbName, &log2)
	v, dr, err := fresh.Version()
	if err != nil || v != 6 || !dr {
		t.Fatalf("fresh-reader Version = (%d,%v,%v), want (6,true,nil)", v, dr, err)
	}
}
