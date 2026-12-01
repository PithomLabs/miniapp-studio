package agentlaunch

import (
	"fmt"
	"os"
	"path/filepath"
)

// Spool layout for systemd dispatch (see deploy/systemd/
// studio-agent-job@.service and the bootstrap spool setup):
//
//	spool/                  miniapp-studio:studio-agent 2730
//	spool/<job-id>/         miniapp-studio:studio-agent 2770
//	spool/<job-id>/job.json    0640 (service-written, agent-read)
//	spool/<job-id>/result.json 0644 (agent-written, service-read)
//
// The job id is the full instance suffix (job-<16 hex>, minted by
// newJobID): the same string names the systemd instance, the spool
// dir, and the polkit-authorized unit. One id, three uses, all
// charset-pinned.
//
// The spool root grants the agent traverse-only (no list): it reaches
// exactly the job dir named by its systemd instance id. Setgid on both
// levels keeps group ownership stable without any chown at runtime
// (the service cannot chown as non-root). Job ids are charset-pinned,
// so every derived path is traversal-proof by construction.

// DefaultSpoolDir is the production spool root. Overridable by flag
// for tests and prefixed installs.
const DefaultSpoolDir = "/var/lib/miniapp-studio/spool"

// MaxResultBytes caps the agent-written result file (spec bound +
// JSON framing headroom).
const MaxResultBytes = MaxArtifactBytes + 4096

const (
	jobFileName    = "job.json"
	resultFileName = "result.json"
)

// ValidJobID reports whether id is safe for path derivation.
func ValidJobID(id string) bool { return rxJobID.MatchString(id) }

// JobDirFor derives the per-job spool directory. It refuses invalid
// ids instead of joining them (fail closed on traversal shapes).
func JobDirFor(spool, jobID string) (string, error) {
	if spool == "" || !filepath.IsAbs(spool) {
		return "", fmt.Errorf("agentlaunch: spool dir must be absolute")
	}
	if !ValidJobID(jobID) {
		return "", fmt.Errorf("agentlaunch: bad job id %q", jobID)
	}
	return filepath.Join(spool, jobID), nil
}

// JobFileFor derives the job description path.
func JobFileFor(spool, jobID string) (string, error) {
	dir, err := JobDirFor(spool, jobID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, jobFileName), nil
}

// ResultFileFor derives the result path.
func ResultFileFor(spool, jobID string) (string, error) {
	dir, err := JobDirFor(spool, jobID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, resultFileName), nil
}

// WriteJobFile creates the job dir (2770, group-inheriting via the
// spool root setgid bit) and installs job.json with O_EXCL: a
// colliding id — replay or duplicate dispatch — fails instead of
// overwriting.
func WriteJobFile(spool, jobID string, raw []byte) error {
	if len(raw) == 0 || len(raw) > MaxJobBytes {
		return fmt.Errorf("agentlaunch: job size out of bound")
	}
	dir, err := JobDirFor(spool, jobID)
	if err != nil {
		return err
	}
	// os.ModeSetgid, not the 0o2000 literal: Go's FileMode is not a
	// raw unix mode. (The kernel ignores explicitly-requested setgid
	// on mkdir anyway — the bit arrives via inheritance from the 2730
	// spool root. The stat assert below is what proves it landed.)
	const jobDirMode = os.ModeSetgid | 0o770
	if err := os.Mkdir(dir, jobDirMode); err != nil {
		return fmt.Errorf("agentlaunch: create job dir: %w", err)
	}
	// NO chmod here by design: the service is not a member of the
	// agent group, so a chmod requesting setgid would be SILENTLY
	// STRIPPED by the kernel (CAP_FSETID rule) while returning
	// success — staging an unreadable job. The unit's UMask=0007
	// carries the contract instead, and this stat assert fails
	// closed on any deviation (wrong umask, odd filesystem).
	fi, err := os.Stat(dir)
	if err != nil {
		_ = os.Remove(dir)
		return fmt.Errorf("agentlaunch: stat job dir: %w", err)
	}
	if fi.Mode().Perm() != 0o770 || fi.Mode()&os.ModeSetgid == 0 {
		_ = os.Remove(dir)
		return fmt.Errorf("agentlaunch: job dir mode %04o (setgid=%v), want 2770 — refusing to stage",
			fi.Mode().Perm(), fi.Mode()&os.ModeSetgid != 0)
	}
	f, err := os.OpenFile(filepath.Join(dir, jobFileName),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return fmt.Errorf("agentlaunch: create job file: %w", err)
	}
	defer f.Close()
	if _, err := f.Write(raw); err != nil {
		return fmt.Errorf("agentlaunch: write job file: %w", err)
	}
	return nil
}

// ReadResultFile reads the agent-written result with a size cap. A
// missing file is not an error here (the caller polls); an oversized
// file is a hard failure.
func ReadResultFile(spool, jobID string) ([]byte, bool, error) {
	path, err := ResultFileFor(spool, jobID)
	if err != nil {
		return nil, false, err
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("agentlaunch: read result: %w", err)
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil {
		return nil, false, fmt.Errorf("agentlaunch: stat result: %w", err)
	} else if st.Size() > MaxResultBytes {
		return nil, false, fmt.Errorf("agentlaunch: result exceeds size bound")
	}
	var raw []byte
	buf := make([]byte, 32768)
	for {
		n, rerr := f.Read(buf)
		raw = append(raw, buf[:n]...)
		if rerr != nil {
			break
		}
		if len(raw) > MaxResultBytes {
			return nil, false, fmt.Errorf("agentlaunch: result exceeds size bound")
		}
	}
	return raw, true, nil
}
