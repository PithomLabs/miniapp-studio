package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentenv"
)

// maxStderrTail bounds the retained stderr per run. Diagnostic tails aid
// launch-failure reports; the rest is discarded as it streams.
const maxStderrTail = 32 * 1024

// Proc is one supervised child process, real or scripted. The
// supervisor's *Process satisfies this; scripted doubles drive
// supervisor tests.
// (v0.2.0 G0: relocated verbatim from the removed adapter.go — the
// supervision contract stays with the supervisor. Agent-specific
// wording is historical; G1-06 reshapes this file role-aware.)
type Proc interface {
	// Stdout streams the child's standard output; EOF arrives on
	// child exit. The supervisor NEVER closes it (an eager close
	// destroys buffered output for readers starting after exit);
	// the caller MUST Close when done (HTTP-body pattern).
	Stdout() io.ReadCloser
	Stderr() io.Reader
	Wait() (exitCode int, err error)
	Signal(sig os.Signal) error
	Kill() error
	Pid() int
}

// Runner starts supervised processes. *Supervisor is the production
// implementation; scripted doubles feed canned transcripts in tests.
// Contract: a Start error means no child exists (the supervisor's
// cmd.Start guarantee; doubles return no proc on error), so the caller
// may treat Start failure as dispatch-never-began. Anything failing
// after a successful Start is ambiguous by definition.
// (v0.2.0 G0: relocated verbatim from the removed adapter.go.)
type Runner interface {
	Start(ctx context.Context, id, dir, name string, args []string, env []string) (Proc, error)
}

// Role selects which credential profile supervises a child (G1-06
// role-aware extension). The mechanism (identity drop, env
// projection, group kill, reap) is role-agnostic; the profile
// (uid/gid/groups/inbox) is per-role. RoleAgent preserves the
// original agent-child behavior exactly.
type Role string

const (
	// RoleAgent supervises agent child processes (default profile).
	RoleAgent Role = "agent"
	// Role2a supervises Role 2a runtime helpers (proposal-side,
	// no business authority, no production credentials).
	Role2a Role = "role-2a"
	// Role2b supervises Role 2b worker processes (deterministic
	// authority; production data only via scoped grants).
	Role2b Role = "role-2b"
	// RoleOperator supervises owner-terminal tooling children.
	RoleOperator Role = "operator"
)

// AgentCredential is the OS identity the child runs as. Every spawn drops
// to it via SysProcAttr.Credential — there is no code path that launches
// the child as the supervisor user. The zero value is invalid: spawning
// without explicit identity refuses. IOGID is the inbox group; when
// nonzero it must be among the child's memberships or the spawn refuses
// (a child that cannot use the inbox is a misconfiguration, not a
// runtime surprise). Zero IOGID means the role uses no inbox — the
// membership check is skipped (G1-06: non-agent roles must not
// fabricate inbox membership to satisfy an agent-shaped check).
//
// Same-uid spawns are forbidden unless AllowSameUID is set (tests and
// single-user development only): a production supervisor spawning its
// own uid would silently recreate the B1 vulnerability. Same-uid spawns
// keep the caller's groups (setgroups is meaningless without a user
// change and EPERMs unprivileged); every different-uid spawn pins
// explicit non-empty groups so the child can never inherit the
// supervisor's memberships.
type AgentCredential struct {
	UID          uint32
	GID          uint32
	Groups       []uint32
	IOGID        uint32
	Set          bool
	AllowSameUID bool
}

// Supervisor spawns and reaps agent child processes. It never restarts
// anything automatically: a dead agent is an event for Studio, not a
// reboot. Safe for concurrent use.
var (
	_ Runner = (*Supervisor)(nil)
	_ Proc   = (*Process)(nil)
)

type Supervisor struct {
	mu    sync.Mutex
	procs map[string]*Process
	// Agent is the mandatory drop identity; Start refuses when unset.
	Agent AgentCredential
	// Roles holds per-role credential profiles for StartAs. Absent
	// role refuses (no silent fallback to Agent — a role's identity
	// must be configured deliberately).
	Roles map[Role]AgentCredential
	// BaseEnv is the mandatory explicit child-environment base; Start
	// refuses when PATH or HOME is absent. Children never inherit the
	// supervisor's environment (agentenv policy: no secret can cross).
	BaseEnv agentenv.Vars
}

// Process is one supervised child. Stdout streams the child's stdout for
// event translation; Wait reaps it exactly once.
type Process struct {
	ID     string
	Role   Role
	cmd    *exec.Cmd
	replay *replayBuffer
	copied chan struct{}
	ring   *tailBuffer
	drain  chan struct{}
	done   chan struct{}
	once   sync.Once
	code   int
	err    error
}

// replayBuffer retains everything written so readers arriving at any
// time — live during the run or after exit — observe the full stream
// plus EOF. The child pipe supports exactly one timely reader and is
// destroyed by exec on Wait; the buffer decouples reader timing from
// child lifetime. Memory is proportional to retained-run output,
// consistent with the process registry keeping runs by design (a
// future registry eviction bounds both together).
type replayBuffer struct {
	mu     sync.Mutex
	cond   *sync.Cond
	buf    []byte
	closed bool
}

func newReplayBuffer() *replayBuffer {
	b := &replayBuffer{}
	b.cond = sync.NewCond(&b.mu)
	return b
}

func (b *replayBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return 0, errors.New("gateway: write to closed replay buffer")
	}
	b.buf = append(b.buf, p...)
	b.cond.Broadcast()
	return len(p), nil
}

func (b *replayBuffer) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	b.cond.Broadcast()
	return nil
}

func (b *replayBuffer) newReader() *replayReader {
	return &replayReader{b: b}
}

type replayReader struct {
	b   *replayBuffer
	off int
}

func (r *replayReader) Read(p []byte) (int, error) {
	b := r.b
	b.mu.Lock()
	defer b.mu.Unlock()
	for r.off >= len(b.buf) && !b.closed {
		b.cond.Wait()
	}
	if r.off < len(b.buf) {
		n := copy(p, b.buf[r.off:])
		r.off += n
		return n, nil
	}
	return 0, io.EOF
}

func (r *replayReader) Close() error { return nil }

// NewSupervisor returns an empty supervisor. Identity must be assigned
// before Start or every spawn refuses.
func NewSupervisor() *Supervisor {
	return &Supervisor{procs: map[string]*Process{}}
}

// tailBuffer keeps the last N bytes written, for bounded stderr tails.
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if len(b.buf) > b.max {
		b.buf = append([]byte(nil), b.buf[len(b.buf)-b.max:]...)
	}
	return len(p), nil
}

func (b *tailBuffer) Snapshot() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.buf...)
}

// Start launches name with args in dir, capturing both output streams.
// The child environment is built fresh from BaseEnv plus validated env
// extras (agentenv policy) — never inherited. Duplicate ids are refused.
//
// The child runs through a umask-pinning wrapper (agent-created files
// land group-writable for the inbox group), in its own process group, as
// the configured agent identity. The caller's context gates admission
// only: cancelling it after spawn never kills the agent (M3) — only the
// explicit Cancel path stops a run. A missing binary fails fast via
// PATH lookup before any process starts.
func (s *Supervisor) Start(ctx context.Context, id, dir, name string, args []string, env []string) (Proc, error) {
	return s.startWith(ctx, s.Agent, RoleAgent, id, dir, name, args, env)
}

// StartAs launches under a role profile (G1-06). Absent or unset
// role refuses — no fallback to the default identity.
func (s *Supervisor) StartAs(ctx context.Context, role Role, id, dir, name string, args []string, env []string) (Proc, error) {
	s.mu.Lock()
	cred, ok := s.Roles[role]
	s.mu.Unlock()
	if !ok || !cred.Set {
		return nil, fmt.Errorf("gateway: role %q has no configured identity (refusing unprofiled spawn)", role)
	}
	return s.startWith(ctx, cred, role, id, dir, name, args, env)
}

func (s *Supervisor) startWith(ctx context.Context, cred AgentCredential, role Role, id, dir, name string, args []string, env []string) (Proc, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.procs[id]; dup {
		return nil, fmt.Errorf("gateway: process %q already supervised", id)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !cred.Set {
		return nil, fmt.Errorf("gateway: child identity unconfigured (refusing same-user spawn)")
	}
	if cred.IOGID != 0 && !memberOf(cred.IOGID, cred.GID, cred.Groups) {
		return nil, fmt.Errorf("gateway: child identity lacks inbox-group membership")
	}
	if cred.UID == uint32(os.Geteuid()) && !cred.AllowSameUID {
		return nil, fmt.Errorf("gateway: same-user child spawn forbidden (no fallback)")
	}
	if cred.UID != uint32(os.Geteuid()) && len(cred.Groups) == 0 {
		return nil, fmt.Errorf("gateway: different-user spawn needs explicit groups")
	}
	if _, err := exec.LookPath(name); err != nil {
		return nil, fmt.Errorf("gateway: resolve %s: %w", name, err)
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), "/bin/sh", "-c",
		"umask 007; exec \"$@\"", "studio-agent-sh", name)
	cmd.Args = append(cmd.Args, args...)
	cmd.Dir = dir
	if s.BaseEnv["PATH"] == "" || s.BaseEnv["HOME"] == "" {
		return nil, fmt.Errorf("gateway: child base environment requires PATH and HOME (refusing inheritance)")
	}
	childEnv, err := agentenv.Build(s.BaseEnv, env)
	if err != nil {
		return nil, fmt.Errorf("gateway: child environment refused: %w", err)
	}
	cmd.Env = childEnv
	if err := applyChildIdentity(cmd, cred); err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("gateway: stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = stdout.Close()
		return nil, fmt.Errorf("gateway: stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdout.Close()
		_ = stderr.Close()
		return nil, fmt.Errorf("gateway: start %s: %w", name, err)
	}
	p := &Process{
		ID: id, Role: role, cmd: cmd,
		replay: newReplayBuffer(), copied: make(chan struct{}),
		ring: &tailBuffer{max: maxStderrTail}, drain: make(chan struct{}),
		done: make(chan struct{}), code: -1,
	}
	s.procs[id] = p
	go func() {
		_, _ = io.Copy(p.ring, stderr)
		_ = stderr.Close()
		close(p.drain)
	}()
	// The stdout copier owns the pipe end-to-end (symmetric with the
	// stderr drain): it consumes every byte from spawn, so reader
	// timing can never lose output to exec's Wait-time pipe close.
	go func() {
		defer close(p.copied)
		defer func() { _ = p.replay.Close() }()
		_, _ = io.Copy(p.replay, stdout)
		_ = stdout.Close()
	}()
	go p.reap()
	return p, nil
}

func memberOf(gid, primary uint32, groups []uint32) bool {
	if gid == primary {
		return true
	}
	for _, g := range groups {
		if g == gid {
			return true
		}
	}
	return false
}

// Lookup returns a supervised process by id.
func (s *Supervisor) Lookup(id string) (Proc, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.procs[id]
	return p, ok
}

// Stdout returns a reader over the child's full standard output from
// position zero: live readers block for new bytes (streaming), and
// readers starting after exit still get everything plus EOF. Each
// call gets an independent reader. Close when done (no-op today;
// the supervisor owns the pipe). Never "file already closed".
func (p *Process) Stdout() io.ReadCloser {
	return p.replay.newReader()
}

// Stderr replays the bounded retained tail of the child's standard
// error. The supervisor drains the live pipe continuously (an undrained
// pipe would wedge the agent past 64KB); diagnostics read the snapshot.
func (p *Process) Stderr() io.Reader {
	return bytes.NewReader(p.ring.Snapshot())
}

// Pid reports the child PID, or -1 when unknown.
func (p *Process) Pid() int {
	if p.cmd.Process == nil {
		return -1
	}
	return p.cmd.Process.Pid
}

// Signal delivers one signal to the child's whole process group (for
// graceful cancellation reaching grandchildren too).
func (p *Process) Signal(sig os.Signal) error {
	if p.cmd.Process == nil {
		return fmt.Errorf("gateway: process %s has no pid", p.ID)
	}
	return killProcessGroup(p.cmd.Process.Pid, sig)
}

// Kill force-terminates the child's whole process group.
func (p *Process) Kill() error {
	if p.cmd.Process == nil {
		return fmt.Errorf("gateway: process %s has no pid", p.ID)
	}
	return killProcessGroup(p.cmd.Process.Pid, os.Kill)
}

// Wait blocks until the child exits and returns its exit code. A
// signal-killed child reports code -1 with the wait error. Repeated calls
// return the same result. It also waits out the stderr drain so Stderr
// snapshots are complete.
func (p *Process) Wait() (int, error) {
	<-p.done
	return p.code, p.err
}

// ErrTimeout reports a bounded wait that expired: the tree was
// force-terminated (kill-tree) and reaped. Callers distinguish
// timeout from natural exit/failure via errors.Is.
var ErrTimeout = errors.New("gateway: process wait timed out (tree killed)")

// WaitTimeout bounds one supervised lifetime (EX-04): it waits up
// to d for natural exit; on expiry it force-terminates the whole
// process group (grandchildren included — same kill-tree as Kill)
// and reaps, returning the exit code with ErrTimeout wrapped.
// Non-positive d waits unbounded (documented escape for
// operator-driven lifetimes — bounded callers pass positive).
func (p *Process) WaitTimeout(d time.Duration) (int, error) {
	if d <= 0 {
		return p.Wait()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-p.done:
		return p.code, p.err
	case <-timer.C:
		_ = p.Kill()
		<-p.done
		return p.code, fmt.Errorf("%w: %s", ErrTimeout, p.ID)
	}
}

// Drain cancels gracefully with escalation (EX-04 worker drain
// rule): SIGTERM the group, wait up to d, then SIGKILL on expiry.
// It returns the exit result (codes from natural/SIGTERM exit pass
// through; escalation wraps ErrTimeout). Idempotent: draining an
// exited process returns its recorded result.
func (p *Process) Drain(d time.Duration) (int, error) {
	select {
	case <-p.done:
		return p.code, p.err
	default:
	}
	_ = p.Signal(syscall.SIGTERM)
	return p.WaitTimeout(d)
}

func (p *Process) reap() {
	defer close(p.done)
	// Copier first: its EOF proves every byte was consumed (pipe EOF
	// delivers all prior bytes), so exec's Wait-time pipe close below
	// cannot destroy readability. Same blocking profile as Wait alone
	// (both unblock on child exit; Kill unblocks both).
	<-p.copied
	err := p.cmd.Wait()
	<-p.drain
	if err == nil {
		p.code = 0
		return
	}
	p.err = err
	if exit, ok := err.(*exec.ExitError); ok {
		p.code = exit.ExitCode()
	}
}
