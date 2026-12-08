// Package testlifecycle is the shared ownership contract for
// Studio-managed local test resources (Docker containers).
//
// One contract, every lane: each managed container carries
// machine-readable owner identity in its labels, and every
// reconciliation point (preflight sweep, explicit prune)
// applies the same verdict rule. In-process cleanup (defer,
// traps, TestMain) provably misses SIGKILL-class death, so
// out-of-band reconciliation is the guarantee — stated
// precisely as cleanup-at-next-reconciliation, never immediate.
//
// The fail-safe rule (D2): only a POSITIVELY VERIFIED dead
// owner is reaped in safe mode. Anything unverifiable —
// malformed, empty, EPERM, unknown platform, missing boot
// identity — is kept. Explicit --force remains the escape.
package testlifecycle

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// Label schema (stable contract — shell lanes and every Go
// lane must emit these exact keys; the `devtest` prefix is
// historical and kept for continuity with labeled containers
// already in the wild).
const (
	// LabelManaged marks a Studio-owned reconcilable resource.
	LabelManaged = "studio.devtest.managed"
	// LabelPID is the owner process id at creation.
	LabelPID = "studio.devtest.pid"
	// LabelStart is the owner /proc starttime (field 22 ticks).
	LabelStart = "studio.devtest.startns"
	// LabelBoot is the host boot id at creation (reboot safety).
	LabelBoot = "studio.devtest.boot"
	// LabelKeep marks a debug-retained resource ("true"):
	// safe-mode reconciliation always exempts it (D3).
	LabelKeep = "studio.devtest.keep"
	// LabelLane names the creating lane (devtest, sandbox,
	// migratedb, pgprobe, runtime-sh, sos-bootstrap, hostexec).
	LabelLane = "studio.devtest.lane"
)

// PostgresImage is the canonical disposable-test database
// image (pure digest form; the digest is the identity).
// Every Go lane provisions THIS image — one constant, no
// drift. Resolved 2026-12-08 from postgres:18-alpine;
// refresh deliberately (this line + CI service + shell
// literals, pinned equal by test).
const PostgresImage = "postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"

// Label is one owner-identity label for container creation.
type Label struct{ Key, Value string }

// OwnerLabels captures the full identity triple for one
// container creation (managed + pid + start + boot + lane,
// plus keep when debug-retained). Fixed order, so argv is
// deterministic. Unreadable facts degrade explicitly to
// "unknown" (keep-in-safe-mode, never reap).
func OwnerLabels(p Prober, pid int, lane string, keep bool) []Label {
	start, err := p.StartTicks(pid)
	if err != nil || start == "" {
		start = "unknown"
	}
	boot, err := p.BootID()
	if err != nil || boot == "" {
		boot = "unknown"
	}
	out := []Label{
		{LabelManaged, "true"},
		{LabelPID, strconv.Itoa(pid)},
		{LabelStart, start},
		{LabelBoot, boot},
		{LabelLane, lane},
	}
	if keep {
		out = append(out, Label{LabelKeep, "true"})
	}
	return out
}

// Verdict is the owner-identity classification. The zero
// value is Unknown (fail-safe by construction).
type Verdict int

const (
	// OwnerUnknown: identity unverifiable — ALWAYS keep in
	// safe mode (malformed, EPERM, unknown platform, missing
	// boot identity, unreadable current facts).
	OwnerUnknown Verdict = iota
	// OwnerLive: positively verified live (pid + starttime +
	// boot all match the running process).
	OwnerLive
	// OwnerDead: positively verified dead (pid absent, or pid
	// present but starttime/boot mismatch — PID reuse/reboot).
	OwnerDead
)

// String renders the verdict for logs and reports.
func (v Verdict) String() string {
	switch v {
	case OwnerLive:
		return "live"
	case OwnerDead:
		return "dead"
	default:
		return "unknown"
	}
}

// Prober supplies OS identity facts. The production prober
// uses syscalls; tests inject fakes for deterministic error
// injection (no timing luck, no /proc fixtures).
type Prober interface {
	// Signal0 is kill(pid, 0): nil (exists), ESRCH (absent),
	// EPERM (exists, foreign user), or another error.
	Signal0(pid int) error
	// StartTicks reads process starttime (Linux /proc field 22).
	StartTicks(pid int) (string, error)
	// BootID reads the host boot identity.
	BootID() (string, error)
	// CanVerify reports whether this platform can positively
	// verify starttime+boot (false => every verdict Unknown).
	CanVerify() bool
}

// ClassifyOwner applies the D2 rule to one label triple.
// Only positive death reaps; every doubt keeps.
func ClassifyOwner(p Prober, pidStr, startStr, bootStr string) Verdict {
	pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
	if err != nil || pid <= 0 {
		return OwnerUnknown // unparseable: names nothing verifiable
	}
	if err := p.Signal0(pid); err != nil {
		switch err {
		case syscall.ESRCH:
			return OwnerDead // pid absent: unambiguous death
		case syscall.EPERM:
			return OwnerUnknown // exists, foreign user: never reap
		default:
			return OwnerUnknown // unknown error: fail safe
		}
	}
	// Pid exists. Positive liveness now requires the FULL
	// identity triple; anything short is Unknown (kept).
	if !p.CanVerify() {
		return OwnerUnknown // platform cannot verify: fail safe (F7)
	}
	if start := strings.TrimSpace(startStr); start == "" || start == "unknown" {
		return OwnerUnknown // degraded at creation: pid-only is not proof
	}
	if b := strings.TrimSpace(bootStr); b == "" || b == "unknown" {
		// Safeguard: without boot identity, pid+starttime can
		// collide across reboots — never treat as verified.
		// ("unknown" is the explicit creation-time degrade.)
		return OwnerUnknown
	}
	cur, err := p.StartTicks(pid)
	if err != nil {
		// Platform verifies (self-check passed) yet this pid
		// has no starttime: vanished mid-check => original dead.
		return OwnerDead
	}
	if cur != strings.TrimSpace(startStr) {
		return OwnerDead // PID reuse: same number, other process
	}
	curBoot, err := p.BootID()
	if err != nil {
		return OwnerUnknown // cannot confirm same boot: fail safe
	}
	if strings.TrimSpace(curBoot) != strings.TrimSpace(bootStr) {
		return OwnerDead // reboot: same pid+tick, other boot
	}
	return OwnerLive
}

// SweepResult is the complete reconciliation account: every
// candidate lands in exactly one list. Cleanup reports MUST
// carry all three (G3: failures never silently swallowed).
type SweepResult struct {
	Removed []string
	Kept    []string
	Failed  []SweepFailure
}

// SweepFailure names one resource whose removal was attempted
// and failed (G3 continues past it; the result stays nonzero).
type SweepFailure struct {
	Name string
	Err  error
}

// SystemProber is the production Prober (Linux /proc based).
// CanVerify self-checks once: own starttime AND boot id must
// both read, else the platform cannot positively verify.
type SystemProber struct {
	once sync.Once
	ok   bool
}

// Signal0 implements Prober via kill(pid, 0).
func (*SystemProber) Signal0(pid int) error { return syscall.Kill(pid, 0) }

// StartTicks implements Prober via /proc/<pid>/stat field 22.
func (*SystemProber) StartTicks(pid int) (string, error) {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "", err
	}
	// comm (field 2) may contain spaces/parens: anchor on
	// the LAST ')' then count forward (starttime = #22).
	s := string(raw)
	i := strings.LastIndex(s, ")")
	if i < 0 {
		return "", errUnparseable
	}
	fields := strings.Fields(s[i+2:])
	if len(fields) < 20 { // fields[19] == #22 overall
		return "", errShort
	}
	return fields[19], nil
}

// BootID implements Prober via the kernel boot identity.
func (*SystemProber) BootID() (string, error) {
	raw, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "", err
	}
	if id := strings.TrimSpace(string(raw)); id != "" {
		return id, nil
	}
	return "", errUnparseable
}

// CanVerify implements Prober (cached self-check).
func (s *SystemProber) CanVerify() bool {
	s.once.Do(func() {
		start, err := s.StartTicks(os.Getpid())
		if err != nil || strings.TrimSpace(start) == "" {
			return
		}
		boot, err := s.BootID()
		if err != nil || strings.TrimSpace(boot) == "" {
			return
		}
		s.ok = true
	})
	return s.ok
}

var (
	errUnparseable = errString("unparseable identity fact")
	errShort       = errString("short identity fact")
)

type errString string

func (e errString) Error() string { return string(e) }
