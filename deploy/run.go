package deploy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// runsDir holds execution records on the backend.
const runsDir = "runs"

// RunRecord is the durable evidence of one release execution: which
// release ran, with what inputs, to what outcome. Outputs store
// top-level keys only (full values stay in the run's log record).
type RunRecord struct {
	RunID      string   `json:"runId"`
	RelID      string   `json:"relId"`
	SpecDigest string   `json:"specDigest"`
	Workflow   string   `json:"workflow"`
	Fixture    string   `json:"fixture"`
	At         string   `json:"at"`
	Completed  bool     `json:"completed"`
	Outputs    []string `json:"outputs"`
	Messages   []string `json:"messages"`
}

// RunRelease executes one workflow of a deployed release for one app:
// it verifies the full release identity (release, bundle, spec, app,
// tenant), admits the spec against the caller-supplied tenant, refuses
// stopped apps, and runs fixture-backed through the interpreter. Run
// records land in the app's namespace. POC scope is fixture execution
// (the deployed-bits-execute proof); live connector reads need the
// server Execute path and stay a residual.
// VerifyRelease proves a release belongs to the app/tenant and its
// spec bytes hash to the released identity, then admits it. No
// service check, no execution, no record: the service entrypoint's
// boot verification.
func VerifyRelease(ctx context.Context, backend Releaser, appID, owner, relID string) (runner.ValidatedSpec, string, error) {
	base := backend.Base()
	rel := base + "/releases/" + relID
	idRaw, err := backend.ReadFile(ctx, rel+"/"+releaseFile)
	if err != nil {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release %q not present: %w", relID, err)
	}
	var id ReleaseID
	if err := json.Unmarshal(idRaw, &id); err != nil {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release identity corrupt: %w", err)
	}
	if id.RelID != relID || id.AppID != appID || id.Owner != owner {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release %q does not belong to %s/%s", relID, appID, owner)
	}
	specRaw, err := backend.ReadFile(ctx, rel+"/miniappspec.json")
	if err != nil {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec unreadable: %w", err)
	}
	// Identity proof: the executed bytes must hash to the released digest.
	var decoded spec.MiniappSpec
	if err := json.Unmarshal(specRaw, &decoded); err != nil {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec corrupt: %w", err)
	}
	// Version gate: only v1 application specs execute. v4 conversation
	// records (or anything else) must never reach execution, even if a
	// future digest ever matched — fail closed at dispatch, not at hash.
	if decoded.Metadata.SchemaVersion != spec.SchemaVersion {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec is not a v1 application spec")
	}
	digest, err := spec.ContentHash(&decoded)
	if err != nil || digest != id.Spec {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec does not match released identity")
	}
	if decoded.App.ID != appID || decoded.App.Owner != owner {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec belongs to %s/%s, not %s/%s",
			decoded.App.ID, decoded.App.Owner, appID, owner)
	}
	// Admission binds the caller-supplied tenant explicitly — never the
	// spec's self-declared owner (a tampered spec cannot widen its own
	// tenant). Production binds the server-derived tenant instead.
	admitted, err := runner.Admit(specRaw, owner)
	if err != nil {
		return runner.ValidatedSpec{}, "", fmt.Errorf("deploy: release spec rejected: %w", err)
	}
	return admitted, digest, nil
}

func RunRelease(ctx context.Context, backend Releaser, appID, owner, relID, fixture, workflow string) (*RunRecord, error) {
	base := backend.Base()
	admitted, digest, err := VerifyRelease(ctx, backend, appID, owner, relID)
	if err != nil {
		return nil, err
	}
	if st, err := backend.ServiceStatus(ctx, ServiceName(appID)); err != nil {
		return nil, fmt.Errorf("deploy: service state: %w", err)
	} else if st != "running" {
		return nil, fmt.Errorf("deploy: app %q is %s, not running (stopped apps do not execute)", appID, st)
	}
	res, err := runner.DryRun(admitted, fixture, workflow)
	if err != nil {
		return nil, fmt.Errorf("deploy: run failed: %w", err)
	}
	var keys []string
	for k := range res.Outputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rec := &RunRecord{
		RunID: newRunID(), RelID: relID, SpecDigest: digest,
		Workflow: workflow, Fixture: fixture,
		At: time.Now().UTC().Format(time.RFC3339), Completed: res.Completed,
		Outputs: keys, Messages: append(append([]string{}, res.Messages...), res.Notifications...),
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("deploy: encode run: %w", err)
	}
	ns := base + "/" + runsDir + "/" + appID
	if err := backend.MkdirAll(ctx, ns); err != nil {
		return nil, err
	}
	name := runFileName(rec.At, rec.RunID)
	if err := backend.WriteFile(ctx, ns+"/"+name, append(raw, '\n')); err != nil {
		return nil, err
	}
	return rec, nil
}

// ListRuns returns an app's run records, oldest first. Namespaces keep
// one tenant's runs invisible to every other app on the backend.
func ListRuns(ctx context.Context, backend Releaser, appID string) ([]RunRecord, error) {
	names, err := backend.ListDir(ctx, backend.Base()+"/"+runsDir+"/"+appID)
	if err != nil {
		return nil, nil // no runs yet is empty, not an error
	}
	sort.Strings(names)
	var out []RunRecord
	for _, name := range names {
		raw, err := backend.ReadFile(ctx, backend.Base()+"/"+runsDir+"/"+appID+"/"+name)
		if err != nil {
			continue // skip unreadable entries, never fail the listing
		}
		var rec RunRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		out = append(out, rec)
	}
	return out, nil
}

// ReadRun fetches one run record by id prefix (unique match required).
func ReadRun(ctx context.Context, backend Releaser, appID, prefix string) (*RunRecord, error) {
	all, err := ListRuns(ctx, backend, appID)
	if err != nil {
		return nil, err
	}
	var match *RunRecord
	for i := range all {
		if len(all[i].RunID) >= len(prefix) && all[i].RunID[:len(prefix)] == prefix {
			if match != nil {
				return nil, fmt.Errorf("deploy: run prefix %q is ambiguous", prefix)
			}
			match = &all[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("deploy: no run %q", prefix)
	}
	return match, nil
}

func runFileName(at, runID string) string {
	stamp := ""
	for _, r := range at {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') {
			stamp += string(r)
		}
	}
	return stamp + "-" + runID + ".json"
}

func newRunID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "norand000000"
	}
	return hex.EncodeToString(b[:])
}
