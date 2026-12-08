package migratedb

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
)

// This file holds the ambiguity-battery harness: real Docker PG18
// behind a scriptable TCP proxy. The proxy sees plaintext pgwire
// (sslmode=disable, loopback-only) and faults single connections by
// matching the COMMIT bytes — deterministic lost-ack / never-sent /
// blackhole / zombie shapes no stub can produce (reconcile reads a
// REAL marker table). COMMIT-substring matching is sound here: no
// other statement on these connections contains it, and every test
// asserts exact forwarded/swallowed counts (a spurious match breaks
// counts loudly — the harness is self-checking).

// proxyMode selects one connection's fault behavior.
type proxyMode int

const (
	// pxyPass forwards everything (counts COMMITs).
	pxyPass proxyMode = iota
	// pxyHoldAcks forwards the COMMIT, then drops all server→client
	// bytes: applied server-side, ack never delivered.
	pxyHoldAcksAfterCommit
	// pxyDropCommit swallows the COMMIT bytes onward and blackholes
	// both directions: the server never executes it.
	pxyDropCommit
	// pxyBlackhole discards everything post-accept (handshake never
	// completes): transport death.
	pxyBlackhole
)

type proxyConnSpec struct {
	mode proxyMode
	// zombie keeps the upstream socket open after client close (the
	// server tx stays alive — still-running reconciliation input).
	zombie bool
	// needle overrides the COMMIT match bytes (e.g. ROLLBACK for
	// rollback-hang faults). Nil selects COMMIT.
	needle []byte
}

type pgProxy struct {
	t        *testing.T
	ln       net.Listener
	upstream string
	specFor  func(connIndex int) proxyConnSpec

	mu     sync.Mutex
	nConns int
	wg     sync.WaitGroup
	conns  map[net.Conn]struct{}

	forwardedMatches atomic.Int64
	swallowedMatches atomic.Int64
	heldBytes        atomic.Int64
}

// forwardedCommits counts needle matches forwarded (COMMIT by
// default — exactly-once-per-attempt assertions).
func (p *pgProxy) forwardedCommits() int64 { return p.forwardedMatches.Load() }

// swallowedCommits counts needle matches swallowed.
func (p *pgProxy) swallowedCommits() int64 { return p.swallowedMatches.Load() }

func newPGProxy(t *testing.T, upstream string, specFor func(int) proxyConnSpec) *pgProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &pgProxy{t: t, ln: ln, upstream: upstream, specFor: specFor, conns: map[net.Conn]struct{}{}}
	p.wg.Add(1)
	go p.serve()
	t.Cleanup(p.close)
	return p
}

func (p *pgProxy) addr() string { return p.ln.Addr().String() }

func (p *pgProxy) track(c net.Conn) {
	p.mu.Lock()
	p.conns[c] = struct{}{}
	p.mu.Unlock()
}

func (p *pgProxy) untrack(c net.Conn) {
	p.mu.Lock()
	delete(p.conns, c)
	p.mu.Unlock()
}

func (p *pgProxy) close() {
	_ = p.ln.Close()
	p.mu.Lock()
	for c := range p.conns {
		_ = c.Close()
	}
	p.mu.Unlock()
	p.wg.Wait()
}

func (p *pgProxy) serve() {
	defer p.wg.Done()
	for {
		down, err := p.ln.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		p.nConns++
		idx := p.nConns
		p.mu.Unlock()
		up, err := net.DialTimeout("tcp", p.upstream, 5*time.Second)
		if err != nil {
			p.t.Errorf("proxy dial upstream: %v", err)
			_ = down.Close()
			continue
		}
		p.track(down)
		p.track(up)
		p.wg.Add(1)
		go p.pump(idx, down, up)
	}
}

var commitNeedle = []byte("COMMIT")

func (p *pgProxy) pump(idx int, down, up net.Conn) {
	defer p.wg.Done()
	defer p.untrack(down)
	defer p.untrack(up)
	spec := p.specFor(idx)
	done := make(chan struct{})
	var doneOnce sync.Once
	finish := func() { doneOnce.Do(func() { close(done) }) }
	if spec.mode == pxyBlackhole {
		// Sink every byte, answer nothing: the client hangs until
		// ITS context fires (then pgx closes and we exit), or test
		// cleanup closes the socket. Upstream untouched.
		defer func() { _ = down.Close(); _ = up.Close() }()
		_ = up.Close()
		sink := make([]byte, 32<<10)
		for {
			_ = down.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
			if _, err := down.Read(sink); err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}
				return
			}
		}
	}
	// Server→client: forward unless hold armed.
	var hold atomic.Bool
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer finish()
		buf := make([]byte, 32<<10)
		for {
			_ = up.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
			n, err := up.Read(buf)
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					select {
					case <-done:
						return
					default:
					}
					continue
				}
				return
			}
			if hold.Load() {
				p.heldBytes.Add(int64(n))
				continue
			}
			_ = down.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := down.Write(buf[:n]); err != nil {
				return
			}
		}
	}()
	// Client→server with COMMIT matching (overlap-safe).
	defer finish()
	defer func() {
		_ = down.Close()
		if !spec.zombie {
			_ = up.Close()
		}
		// zombie: upstream stays open (server tx alive); proxy
		// close reaps it at test end.
	}()
	buf := make([]byte, 32<<10)
	carry := []byte{}
	matched := false
	needle := spec.needle
	if needle == nil {
		needle = commitNeedle
	}
	for {
		// Short idle deadline while a tail is held: pgwire is
		// request/response, so held bytes stall the server. A >10ms
		// mid-message gap could split a match — loopback never does,
		// and every test asserts exact counts (a miss fails loudly).
		idle := 200 * time.Millisecond
		if len(carry) > 0 {
			idle = 10 * time.Millisecond
		}
		_ = down.SetReadDeadline(time.Now().Add(idle))
		n, err := down.Read(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				select {
				case <-done:
					return
				default:
				}
				if len(carry) > 0 {
					writeAll(up, carry)
					carry = nil
				}
				continue
			}
			return
		}
		data := append(carry, buf[:n]...)
		upperNeedle := bytes.ToUpper(needle)
		if spec.mode == pxyPass {
			// Pass mode counts EVERY occurrence (fault arming is
			// first-match; counting is total — shared conns carry
			// many attempts). Overlap-safe: carry holds fewer bytes
			// than a full needle, so no match counts twice.
			rest := bytes.ToUpper(data)
			for {
				i := bytes.Index(rest, upperNeedle)
				if i < 0 {
					break
				}
				p.forwardedMatches.Add(1)
				rest = rest[i+len(needle):]
			}
		} else if !matched {
			// Case-insensitive: pgx stdlib emits lowercase begin /
			// commit on the wire. Positions are byte-identical
			// under ASCII upper-casing, so forward `data`.
			if i := bytes.Index(bytes.ToUpper(data), upperNeedle); i >= 0 {
				matched = true
				switch spec.mode {
				case pxyHoldAcksAfterCommit:
					p.forwardedMatches.Add(1)
					hold.Store(true)
					writeAll(up, data) // needle forwarded; acks held after
					carry = nil
					continue
				case pxyDropCommit:
					p.swallowedMatches.Add(1)
					writeAll(up, data[:i]) // prefix only; needle never sent
					// Blackhole both directions from here.
					hold.Store(true)
					carry = nil
					// Fall through to discard mode below.
					spec = proxyConnSpec{mode: pxyDropCommit, zombie: spec.zombie}
					// Mark fully-armed: subsequent reads discarded.
					// Idle timeouts are NOT fatal (both sides hang
					// by design); only socket death ends the loop.
					matched = true
					for {
						_ = down.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
						if _, err := down.Read(buf); err != nil {
							if ne, ok := err.(net.Error); ok && ne.Timeout() {
								continue
							}
							return
						}
						// discarded (server waits for the rest of
						// its partial message; client for its ack)
					}
				default: // pxyPass: count and forward
					p.forwardedMatches.Add(1)
				}
			}
		}
		// Forward all but a needle-overlap tail (a split match must
		// still be seen whole on the next read).
		if len(data) > len(needle)-1 && !matched {
			safe := len(data) - (len(needle) - 1)
			writeAll(up, data[:safe])
			carry = append([]byte{}, data[safe:]...)
		} else {
			writeAll(up, data)
			carry = nil
		}
	}
}

func writeAll(c net.Conn, b []byte) {
	_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	for len(b) > 0 {
		n, err := c.Write(b)
		if err != nil {
			return
		}
		b = b[n:]
	}
}

// --- Docker PG18 provisioning (lazy, package-shared) ---

var dockerPG struct {
	once sync.Once
	addr string
	err  error
}

// dockerPGContainer is unique per test-binary process (pid +
// random suffix): the old fixed name forced a blind pre-rm
// that could remove another run's live database. Unique
// names need no pre-remove at all, and owner labels (lane
// "migratedb") make abandoned runs reconcilable by the
// common sweep. (A pre-contract `vb-ambiguity` corpse, if
// any survives on an old daemon, needs one manual removal;
// this code never creates that name.)
var dockerPGContainer = dockerPGName()

// dockerPGName builds the per-process disposable-PG name.
func dockerPGName() string {
	var raw [2]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("vb-pg-%d-%d", os.Getpid(), time.Now().UnixNano())
	}
	return fmt.Sprintf("vb-pg-%d-%s", os.Getpid(), hex.EncodeToString(raw[:]))
}

// dockerPGRunArgs builds the disposable-PG `docker run`
// argv: canonical digest-pinned image + owner labels. Pure
// (labels passed in) so tests pin it hermetically.
func dockerPGRunArgs(name string, labels []testlifecycle.Label) []string {
	args := []string{"run", "-d", "--name", name}
	for _, l := range labels {
		args = append(args, "--label", l.Key+"="+l.Value)
	}
	return append(args,
		"-e", "POSTGRES_PASSWORD=postgres", "-p", "127.0.0.1::5432",
		testlifecycle.PostgresImage)
}

// dockerPGAddr provisions (once) a disposable Docker PG18 and returns
// its 127.0.0.1:port. Tests SKIP (clean reason, no DSN wording) only
// where Docker itself is absent.
func dockerPGAddr(t *testing.T) string {
	t.Helper()
	dockerPG.once.Do(func() {
		dockerPG.addr, dockerPG.err = provisionDockerPG()
	})
	if dockerPG.err != nil {
		t.Skipf("requires a local Docker daemon (%v)", dockerPG.err)
	}
	return dockerPG.addr
}

func provisionDockerPG() (string, error) {
	run := func(args ...string) (string, error) {
		out, err := exec.Command("docker", args...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	if _, err := run("info"); err != nil {
		return "", fmt.Errorf("docker unavailable")
	}
	// No pre-remove: the name is unique per process (nothing
	// to collide with), and blind pre-rm is exactly the
	// wrong-kill shape the lifecycle contract forbids. The
	// rms below only ever remove OUR just-created container.
	var probe testlifecycle.SystemProber
	labels := testlifecycle.OwnerLabels(&probe, os.Getpid(), "migratedb", false)
	out, err := run(dockerPGRunArgs(dockerPGContainer, labels)...)
	if err != nil {
		return "", fmt.Errorf("docker run: %v (%s)", err, out)
	}
	out, err = run("port", dockerPGContainer, "5432")
	if err != nil {
		_, _ = run("rm", "-f", dockerPGContainer)
		return "", fmt.Errorf("docker port: %v", err)
	}
	addr := out // 127.0.0.1:PORT
	// Readiness via the server itself (a TCP dial succeeds through
	// Docker's proxy before postgres accepts backends).
	deadline := time.Now().Add(60 * time.Second)
	for {
		out, err = run("exec", dockerPGContainer, "psql", "-h", "127.0.0.1", "-U", "postgres",
			"-tAc", "SHOW server_version")
		if err == nil && strings.HasPrefix(out, "18.") {
			return addr, nil
		}
		if time.Now().After(deadline) {
			_, _ = run("rm", "-f", dockerPGContainer)
			return "", fmt.Errorf("pg18 never ready (last: %q)", out)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	if dockerPG.addr != "" {
		_ = exec.Command("docker", "rm", "-f", dockerPGContainer).Run()
	}
	os.Exit(code)
}

// TestDockerPGIdentity pins the disposable-PG lifecycle
// shape hermetically: per-process unique name, canonical
// digest image, owner labels (common-sweep reconcilable).
func TestDockerPGIdentity(t *testing.T) {
	a, b := dockerPGName(), dockerPGName()
	if a == b {
		t.Fatalf("names not unique per call: %q", a)
	}
	wantPrefix := fmt.Sprintf("vb-pg-%d-", os.Getpid())
	if !strings.HasPrefix(a, wantPrefix) {
		t.Fatalf("name %q lacks prefix %q", a, wantPrefix)
	}
	fixture := []testlifecycle.Label{
		{Key: testlifecycle.LabelManaged, Value: "true"},
		{Key: testlifecycle.LabelLane, Value: "migratedb"},
	}
	joined := strings.Join(dockerPGRunArgs("vb-pg-1-abcd", fixture), " ")
	for _, want := range []string{
		"--name", "vb-pg-1-abcd",
		"studio.devtest.managed=true",
		"studio.devtest.lane=migratedb",
		testlifecycle.PostgresImage,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("run argv lacks %q: %s", want, joined)
		}
	}
	if strings.Contains(joined, "postgres:18-alpine") {
		t.Fatalf("mutable tag in run argv: %s", joined)
	}
}
