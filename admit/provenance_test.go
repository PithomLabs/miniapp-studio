package admit

// G3-05 provenance + tightening tests: admission records bind
// snapshot and contract identities (non-reusable across source
// bytes), and the five tightening classes classify registry diffs
// exactly as documented, with silent grandfathering rejected.

import (
	"os"
	"strings"
	"testing"
	"time"

	stpolicy "github.com/PithomLabs/miniapp-studio/policy"
)

func TestAdmissionRecordBinding(t *testing.T) {
	td, err := DigestTree("testdata/pass-v3")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := manifestBytesForTest("pass-v3")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := os.ReadFile("../sdk/policy/profile.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := Verify(VerifyRequest{
		SnapshotDigest:  td.Digest,
		Class:           "A",
		ContractVersion: "v3",
		Manifest:        raw,
		SrcDir:          "testdata/pass-v3",
		Scenarios:       []string{"g3-05"},
		RuntimeProfile:  profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	if v.Admission == nil {
		t.Fatal("verdict carries no admission record")
	}
	rec := *v.Admission
	if rec.SnapshotDigest != td.Digest {
		t.Fatalf("record snapshot = %s, want %s", rec.SnapshotDigest, td.Digest)
	}
	if rec.PolicyRegistryDigest != stpolicy.EXRegistryDigest() {
		t.Fatal("record registry digest mismatch")
	}
	if rec.CatalogDigest != stpolicy.CatalogDigest() {
		t.Fatal("record catalog digest mismatch")
	}
	if err := ValidateAdmissionRecord(rec, td.Digest); err != nil {
		t.Fatalf("valid record rejected: %v", err)
	}
	// Different source bytes: record must not validate.
	other, err := DigestTree("testdata/pass-basic")
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateAdmissionRecord(rec, other.Digest); err == nil {
		t.Fatal("record validated against a different snapshot (reusable across source bytes)")
	}
	// Tampered verdict field breaks the digest.
	rec.Verdict = "pass"
	if rec.Verdict == v.Verdict {
		rec.Verdict = "tampered"
	}
	if err := ValidateAdmissionRecord(rec, td.Digest); err == nil {
		t.Fatal("tampered record validated")
	}
	// Build record shape.
	br := CurrentBuildRecord(td.Digest)
	if len(br.Dependencies) == 0 || br.Toolchain == "" {
		t.Fatalf("build record incomplete: %+v", br)
	}
	if d := BuildRecordDigest(br); !strings.HasPrefix(d, "sha256:") {
		t.Fatalf("build record digest = %q", d)
	}
	// Deployment contract validation (shape only).
	good := DeploymentProvenanceContract{
		ArtifactDigest: td.Digest, ConfigVersion: "cfg/1", ConfigDigest: td.Digest,
		Target: "machine", GrantIdentity: "grant/g1",
	}
	if err := good.Validate(); err != nil {
		t.Fatalf("valid deployment contract rejected: %v", err)
	}
	good.Target = "cloud"
	if err := good.Validate(); err == nil {
		t.Fatal("unknown target accepted in deployment contract")
	}
}

func manifestBytesForTest(fixture string) ([]byte, error) {
	return os.ReadFile("testdata/" + fixture + "/miniapp.json")
}

func regWith(policies ...stpolicy.EXRecord) stpolicy.EXRegistry {
	return stpolicy.EXRegistry{Version: 1, Policies: policies}
}

func TestTighteningClasses(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	base := stpolicy.EXRecord{ID: "EX-01", Version: 1, Severity: "high", Guarantee: "detected",
		Enforced: true, NegativeTests: []string{"a.go#TestA"}, Rollout: "block-new"}
	classOf := func(ds []TighteningDecision, id string) TighteningClass {
		for _, d := range ds {
			if d.PolicyID == id {
				return d.Class
			}
		}
		return ""
	}
	run := func(oldRecs, newRecs []stpolicy.EXRecord, gf []GrandfatherEntry) ([]TighteningDecision, []string) {
		return ClassifyTightening(regWith(oldRecs...), regWith(newRecs...), gf, now)
	}

	// Removed policy -> revoke-stop.
	ds, errs := run([]stpolicy.EXRecord{base}, nil, nil)
	if classOf(ds, "EX-01") != TightenRevokeStop || len(errs) != 0 {
		t.Fatalf("removed: %v errs=%v", ds, errs)
	}
	// Added advisory -> warn; added enforced -> block-new.
	adv := base
	adv.Rollout = "warn"
	if ds, _ := run(nil, []stpolicy.EXRecord{adv}, nil); classOf(ds, "EX-01") != TightenWarn {
		t.Fatalf("added warn: %v", ds)
	}
	if ds, _ := run(nil, []stpolicy.EXRecord{base}, nil); classOf(ds, "EX-01") != TightenBlockNew {
		t.Fatalf("added enforced: %v", ds)
	}
	// Critical enforced-flip -> revoke-stop, grandfather cannot waive.
	critOld := base
	critOld.Severity = "critical"
	critOld.Enforced = false
	critOld.Guarantee = "bounded"
	critNew := base
	critNew.Severity = "critical"
	gf := []GrandfatherEntry{{PolicyID: "EX-01", Expires: now.Add(24 * time.Hour)}}
	if ds, _ := run([]stpolicy.EXRecord{critOld}, []stpolicy.EXRecord{critNew}, gf); classOf(ds, "EX-01") != TightenRevokeStop {
		t.Fatalf("critical flip with grandfather: %v", ds)
	}
	// Non-critical tightening + unexpired grandfather -> bounded.
	highNew := base
	highNew.Severity = "critical"
	highNew.Enforcement.Mechanism = "b.go" // binding change would be rebuild, grandfather wins for non-revoke
	if ds, errs := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{highNew}, gf); classOf(ds, "EX-01") != TightenBoundedGrandfather || len(errs) != 0 {
		t.Fatalf("grandfathered: %v errs=%v", ds, errs)
	}
	// Binding change without grandfather -> rebuild-required.
	if ds, _ := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{highNew}, nil); classOf(ds, "EX-01") != TightenRebuildRequired {
		t.Fatalf("binding change: %v", ds)
	}
	// Severity increase only -> block-new.
	sevNew := base
	sevNew.Severity = "critical"
	if ds, _ := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{sevNew}, nil); classOf(ds, "EX-01") != TightenBlockNew {
		t.Fatalf("severity increase: %v", ds)
	}
	// Expired grandfather -> error + block-new.
	expired := []GrandfatherEntry{{PolicyID: "EX-01", Expires: now.Add(-time.Hour)}}
	if ds, errs := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{sevNew}, expired); classOf(ds, "EX-01") != TightenBlockNew || len(errs) == 0 {
		t.Fatalf("expired grandfather: %v errs=%v", ds, errs)
	}
	// Zero-expiry grandfather -> silent grandfathering rejected.
	silent := []GrandfatherEntry{{PolicyID: "EX-01"}}
	if _, errs := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{sevNew}, silent); len(errs) == 0 {
		t.Fatalf("zero-expiry grandfather accepted")
	}
	// Unchanged -> no decision.
	if ds, errs := run([]stpolicy.EXRecord{base}, []stpolicy.EXRecord{base}, nil); len(ds) != 0 || len(errs) != 0 {
		t.Fatalf("unchanged produced %v %v", ds, errs)
	}
}
