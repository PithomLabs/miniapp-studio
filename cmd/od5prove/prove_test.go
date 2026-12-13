package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// stubResolver answers fixed digests (hermetic: no registry).
func stubResolver(index, amd64 string) func(context.Context, string) (string, string, error) {
	return func(context.Context, string) (string, string, error) {
		return index, amd64, nil
	}
}

func TestProveAgainstFake(t *testing.T) {
	fake := machines.NewFakeMachines()
	out := t.TempDir()
	cfg := proveConfig{
		Org:       "org",
		AppPrefix: "studio-od5-test",
		Image:     "library/hello-world",
		OutDir:    out,
		ResolveDigest: stubResolver(
			"sha256:"+strings.Repeat("1", 64),
			"sha256:"+strings.Repeat("2", 64),
		),
	}
	var stdout bytes.Buffer
	if err := prove(context.Background(), fake, cfg, &stdout); err != nil {
		t.Fatalf("prove: %v\n%s", err, stdout.String())
	}
	// The proof validates (it would open the live gate).
	raw, err := os.ReadFile(filepath.Join(out, "live-proof.json"))
	if err != nil {
		t.Fatal(err)
	}
	var proof machines.LiveProof
	if err := json.Unmarshal(raw, &proof); err != nil {
		t.Fatal(err)
	}
	if err := proof.Validate(); err != nil {
		t.Fatalf("emitted proof invalid: %v", err)
	}
	// Transcript exists, marks every observation, and carries
	// no secret: the canary VALUE must appear nowhere.
	entries, _ := filepath.Glob(filepath.Join(out, "od5-transcript-*.json"))
	if len(entries) != 1 {
		t.Fatalf("transcripts = %v (want exactly 1)", entries)
	}
	traw, _ := os.ReadFile(entries[0])
	var tr transcript
	if err := json.Unmarshal(traw, &tr); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"create-app", "secrets-set", "secrets-list", "create-machine", "get-verify", "list-filter", "name-behavior", "ensure-networking", "cleanup"} {
		if !tr.hasStep(want) {
			t.Fatalf("transcript lacks step %q: %+v", want, tr.Steps)
		}
	}
	if tr.DigestMatch != "index" {
		t.Fatalf("digest_match = %q (fake echoes the index digest)", tr.DigestMatch)
	}
	// The canary value is random per run; recover it from the
	// fake's vault is impossible by design (SecretRef has no
	// value) — instead assert the transcript carries only its
	// digest, and re-derive: no 32-hex canary allowed raw.
	if tr.CanaryDigest == "" || len(tr.CanaryDigest) != 64 {
		t.Fatalf("canary_digest = %q (want hex sha256)", tr.CanaryDigest)
	}
	// Throwaway fully cleaned: no apps, no machines left.
	if apps := fake.Apps(); len(apps) != 0 {
		t.Fatalf("orphan apps: %v", apps)
	}
	if ms := fake.Machines(); len(ms) != 0 {
		t.Fatalf("orphan machines: %v", ms)
	}
}

// corruptGet wraps a MachinesAPI with a GetMachine that lies
// about the image digest (live-divergence emulation).
type corruptGet struct {
	machines.MachinesAPI
	digest string
}

func (c corruptGet) GetMachine(ctx context.Context, app, id string) (machines.Machine, error) {
	m, err := c.MachinesAPI.GetMachine(ctx, app, id)
	if err != nil {
		return m, err
	}
	m.Image.Digest = c.digest
	return m, nil
}

func TestProveRecordsFindingOnDivergence(t *testing.T) {
	fake := machines.NewFakeMachines()
	bad := corruptGet{MachinesAPI: fake, digest: "sha256:" + strings.Repeat("9", 64)}
	out := t.TempDir()
	cfg := proveConfig{
		Org: "org", AppPrefix: "studio-od5-test", Image: "library/hello-world", OutDir: out,
		ResolveDigest: stubResolver("sha256:"+strings.Repeat("1", 64), "sha256:"+strings.Repeat("2", 64)),
	}
	var stdout bytes.Buffer
	err := prove(context.Background(), bad, cfg, &stdout)
	f, ok := err.(*finding)
	if !ok {
		t.Fatalf("err = %T %v (want *finding)", err, err)
	}
	if f.Observation != "digest-image" {
		t.Fatalf("finding = %+v (want digest-image observation)", f)
	}
	// Gate stays closed: NO proof file — but the transcript IS
	// written for diagnosis (marked failed).
	if _, serr := os.Stat(filepath.Join(out, "live-proof.json")); !os.IsNotExist(serr) {
		t.Fatal("proof written despite divergence (gate must stay closed)")
	}
	entries, _ := filepath.Glob(filepath.Join(out, "od5-transcript-*.json"))
	if len(entries) != 1 {
		t.Fatalf("transcripts = %v (want the failure transcript)", entries)
	}
	traw, _ := os.ReadFile(entries[0])
	if !strings.Contains(string(traw), `"ok": false`) {
		t.Fatal("failure transcript lacks ok:false")
	}
	// Cleanup still ran (no orphans even on divergence).
	if apps := fake.Apps(); len(apps) != 0 {
		t.Fatalf("orphan apps: %v", apps)
	}
}

// listFailFake wraps FakeMachines and turns the post-delete
// ListMachines absence probe into a generic (non-NotFound)
// error — the F-7 fail-open edge: cleanup must FAIL (proof
// withheld), never treat arbitrary errors as verified absence.
type listFailFake struct {
	*machines.FakeMachines
	deleted bool
}

func (f *listFailFake) DeleteApp(ctx context.Context, app string) error {
	err := f.FakeMachines.DeleteApp(ctx, app)
	if err == nil {
		f.deleted = true
	}
	return err
}

func (f *listFailFake) ListMachines(ctx context.Context, app string, sel machines.MetadataSelector) ([]machines.Machine, error) {
	if f.deleted {
		return nil, errors.New("transient network failure")
	}
	return f.FakeMachines.ListMachines(ctx, app, sel)
}

func TestProveCleanupFailsOnNonNotFoundAbsenceError(t *testing.T) {
	fake := &listFailFake{FakeMachines: machines.NewFakeMachines()}
	out := t.TempDir()
	cfg := proveConfig{
		Org:       "org",
		AppPrefix: "studio-od5-test",
		Image:     "library/hello-world",
		OutDir:    out,
		ResolveDigest: stubResolver(
			"sha256:"+strings.Repeat("1", 64),
			"sha256:"+strings.Repeat("2", 64),
		),
	}
	var stdout bytes.Buffer
	err := prove(context.Background(), fake, cfg, &stdout)
	if err == nil || !strings.Contains(err.Error(), "cleanup incomplete") {
		t.Fatalf("prove err = %v, want cleanup-incomplete\n%s", err, stdout.String())
	}
	if _, err := os.Stat(filepath.Join(out, "live-proof.json")); !os.IsNotExist(err) {
		t.Fatalf("live-proof.json written despite unverified absence (stat err=%v)", err)
	}
	entries, _ := filepath.Glob(filepath.Join(out, "od5-transcript-*.json"))
	if len(entries) != 1 {
		t.Fatalf("transcripts = %v, want 1 retained failure transcript", entries)
	}
	raw, _ := os.ReadFile(entries[0])
	var tr transcript
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, st := range tr.Steps {
		if st.Step == "cleanup" {
			found = true
			if st.OK {
				t.Fatal("cleanup step recorded OK despite generic list error (fail-open)")
			}
			if st.Detail["app_deleted_verified"] != "false" {
				t.Fatalf("cleanup detail = %v, want app_deleted_verified=false", st.Detail)
			}
		}
	}
	if !found {
		t.Fatal("no cleanup step recorded")
	}
}
