// M14 crash-test runner + evidence store (RU-A5). The Studio
// runner's own report writer is the ONLY producer of qualifying
// crash evidence: it runs the manifest's Class D crash tests via the
// canonical command, binds the live closure digests + config, and
// persists the report in the Studio-controlled evidence dir OUTSIDE
// any Miniapp workspace (0600, advisory-locked, fsync'd).
//
// Trust boundary, stated plainly: path separation is hygiene, NOT
// authorization — on a local single-account workflow a hostile
// process CAN plant files in the evidence dir. Report trust comes
// from the evidence GRADE (admit-side gate) + digest/command
// recomputation, never from the path. v0 local runs are always
// local-dev grade (no trusted runner exists); the H1 gate consumes
// security-grade evidence only.
package testrun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// CrashTestTimeout bounds one crash-test run: a hanging suite fails
// the evidence instead of hanging the CLI.
const CrashTestTimeout = 10 * time.Minute

// maxCrashDetail bounds recorded test output (evidence stays small;
// full logs belong to the terminal, not the report).
const maxCrashDetail = 2000

// RunCrashTests executes the workspace's Class D crash tests and
// builds the evidence report. It fails when the workspace declares
// no crash tests, when the canonical command cannot run, or when the
// live closure cannot bind — every failure mode refuses evidence
// rather than qualifying a partial run. A failing SUITE is not a
// Go error: the report records verdict failed (the gate refuses it).
func RunCrashTests(workspace string) (Report, error) {
	raw, present, err := admit.ReadManifestFile(workspace)
	if err != nil {
		return Report{}, err
	}
	if !present {
		return Report{}, fmt.Errorf("testrun: no miniapp.json (crash tests need a manifest)")
	}
	m, err := admit.DecodeManifest(raw)
	if err != nil {
		return Report{}, err
	}
	var dWorkflows []string
	for _, w := range m.Workflows {
		if w.Class == "D" && len(w.CrashTests) > 0 {
			dWorkflows = append(dWorkflows, w.ID)
		}
	}
	if len(dWorkflows) == 0 {
		return Report{}, fmt.Errorf("testrun: no Class D crash_tests declared")
	}
	argv, files, err := admit.CanonicalCrashCommand(workspace, m)
	if err != nil {
		return Report{}, fmt.Errorf("testrun: %w", err)
	}
	closure, err := admit.Digest(workspace, "")
	if err != nil {
		return Report{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), CrashTestTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = workspace
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined
	runErr := cmd.Run()
	rep := Report{
		AppID:       m.ID,
		At:          time.Now().UTC().Format(time.RFC3339),
		BuildDigest: closure.BuildDigest,
		TestDigest:  closure.TestDigest,
		Toolchain:   closure.Config.Toolchain,
		Goflags:     closure.Config.GOFLAGS,
		Tags:        closure.Config.Tags,
		TestCommand: argv,
		Grade:       admit.GradeLocalDev,
		CrashFiles:  files,
	}
	status := StatusPass
	detail := "crash suite green"
	if runErr != nil {
		status = StatusFail
		detail = "crash suite failed: " + tailString(combined.String(), maxCrashDetail)
		if ctx.Err() == context.DeadlineExceeded {
			detail = "crash suite timed out"
		}
	}
	for _, wid := range dWorkflows {
		rep.Checks = append(rep.Checks, Check{
			Name: "crash " + wid, Level: LevelCrash, Status: status,
			Detail: detail, Workflow: wid, Class: "D",
		})
	}
	return rep, nil
}

func tailString(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}

// evidencePath resolves the crash report location: OUTSIDE any
// Miniapp workspace, under the Studio-controlled evidence dir.
// appID is path-jailed (no separators, no dot-dot, non-empty).
func evidencePath(root, appID string) (string, error) {
	if appID == "" || appID == "." || appID == ".." ||
		strings.ContainsRune(appID, '/') || strings.ContainsRune(appID, '\\') ||
		strings.Contains(appID, "..") {
		return "", fmt.Errorf("testrun: unsafe app id %q for evidence path", appID)
	}
	return filepath.Join(root, ".studio-evidence", appID, "crash-report.json"), nil
}

// WriteCrashReport persists the runner's crash evidence: 0600, under
// an exclusive advisory lock, fsync'd before release. Only the
// Studio runner writes here; admission reads here and trusts the
// grade + recomputation, never the path.
func WriteCrashReport(root, appID string, rep Report) error {
	path, err := evidencePath(root, appID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("testrun: evidence dir: %w", err)
	}
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("testrun: encode: %w", err)
	}
	raw = append(raw, '\n')
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("testrun: evidence open: %w", err)
	}
	defer f.Close()
	unlock, err := lockEvidence(f, true)
	if err != nil {
		return err
	}
	defer unlock()
	if err := f.Truncate(0); err != nil {
		return fmt.Errorf("testrun: evidence truncate: %w", err)
	}
	if _, err := f.WriteAt(raw, 0); err != nil {
		return fmt.Errorf("testrun: evidence write: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("testrun: evidence fsync: %w", err)
	}
	return nil
}

// ReadCrashReport loads crash evidence under a shared advisory lock.
// A missing report is os.IsNotExist (callers map it to absent
// evidence); a corrupt report is an error (fail closed).
func ReadCrashReport(root, appID string) (*Report, error) {
	path, err := evidencePath(root, appID)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	unlock, err := lockEvidence(f, false)
	if err != nil {
		return nil, err
	}
	defer unlock()
	var rep Report
	if err := json.NewDecoder(f).Decode(&rep); err != nil {
		return nil, fmt.Errorf("testrun: evidence decode: %w", err)
	}
	return &rep, nil
}
