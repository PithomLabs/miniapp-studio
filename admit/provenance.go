package admit

// G3-05 provenance contract (V3 §18): build record, artifact
// identity, admission record bound to the immutable snapshot and
// the canonical policy/Capability identities, and the deployment
// provenance contract shape. G3 establishes the admission/
// provenance CONTRACT; provider deployment integration is G4 and
// hosted acceptance is G6 — nothing here claims hosted proof.
// No second verification authority: records are built FROM the
// single Verify authority's Verdict, never beside it.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"

	stpolicy "github.com/PithomLabs/miniapp-studio/policy"
)

var loadCatalogOnce = sync.OnceValues(stpolicy.LoadCatalog)

func policyDigest() string  { return stpolicy.EXRegistryDigest() }
func catalogDigest() string { return stpolicy.CatalogDigest() }

// BuildRecord identifies what built the artifact: source snapshot,
// toolchain, and module dependencies.
type BuildRecord struct {
	SourceIdentity string   `json:"source_identity"`
	Toolchain      string   `json:"toolchain"`
	Dependencies   []string `json:"dependencies"`
}

// ArtifactIdentity is the immutable artifact digest (in this
// system the admitted source snapshot digest; binary artifacts
// arrive with G4 deployment).
type ArtifactIdentity struct {
	Digest string `json:"digest"`
}

// Validate checks the artifact digest format.
func (a ArtifactIdentity) Validate() error {
	if !rxDigest.MatchString(a.Digest) {
		return fmt.Errorf("admit: artifact digest %q is not sha256:hex64", a.Digest)
	}
	return nil
}

// AdmissionRecord binds one Verify verdict to the immutable
// snapshot and the canonical contract identities at decision time.
// Digest is the SHA-256 of the canonical record JSON excluding the
// digest field itself; ValidateAdmissionRecord recomputes it, so
// any mutation (snapshot, digests, verdict, scenarios) is detected.
type AdmissionRecord struct {
	SnapshotDigest        string   `json:"snapshot_digest"`
	FrameworkContract     string   `json:"framework_contract"`
	PolicyRegistryVersion int      `json:"policy_registry_version"`
	PolicyRegistryDigest  string   `json:"policy_registry_digest"`
	CatalogVersion        int      `json:"catalog_version"`
	CatalogDigest         string   `json:"catalog_digest"`
	Verdict               string   `json:"verdict"`
	Validators            []string `json:"validators"`
	Scenarios             []string `json:"scenarios"`
	Digest                string   `json:"digest"`
}

func admissionRecordDigest(r AdmissionRecord) string {
	r.Digest = ""
	raw, _ := json.Marshal(r)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// AdmissionRecordFor builds the provenance record for a completed
// Verify verdict, binding canonical registry/catalog identities.
func AdmissionRecordFor(v Verdict) AdmissionRecord {
	reg, _ := loadEXRegistryOnce()
	cat, _ := loadCatalogOnce()
	rec := AdmissionRecord{
		SnapshotDigest:        v.SnapshotDigest,
		FrameworkContract:     "admit/" + v.AdmitVersion + "+contract/" + v.ContractVersion,
		PolicyRegistryVersion: reg.Version,
		PolicyRegistryDigest:  policyDigest(),
		CatalogVersion:        cat.Version,
		CatalogDigest:         catalogDigest(),
		Verdict:               v.Verdict,
		Scenarios:             append([]string{}, v.Scenarios...),
	}
	for _, vr := range v.Validators {
		rec.Validators = append(rec.Validators, vr.Name+"@"+vr.Version+":"+vr.Verdict)
	}
	sort.Strings(rec.Scenarios)
	sort.Strings(rec.Validators)
	rec.Digest = admissionRecordDigest(rec)
	return rec
}

// ValidateAdmissionRecord recomputes the record digest and binds
// the snapshot: a record minted for different source bytes or
// different contract digests never validates.
func ValidateAdmissionRecord(rec AdmissionRecord, expectedSnapshotDigest string) error {
	if !rxDigest.MatchString(rec.SnapshotDigest) {
		return fmt.Errorf("admit: admission record snapshot %q is not sha256:hex64", rec.SnapshotDigest)
	}
	if expectedSnapshotDigest != "" && rec.SnapshotDigest != expectedSnapshotDigest {
		return fmt.Errorf("admit: admission record bound to snapshot %s, not %s (record is not reusable against different source bytes)", rec.SnapshotDigest, expectedSnapshotDigest)
	}
	if admissionRecordDigest(rec) != rec.Digest {
		return fmt.Errorf("admit: admission record digest mismatch (record mutated or forged)")
	}
	return nil
}

// CurrentBuildRecord captures this binary's build identity.
// Dependencies are module@version from the build info, sorted;
// the main module is excluded (source identity carries it).
func CurrentBuildRecord(sourceIdentity string) BuildRecord {
	rec := BuildRecord{
		SourceIdentity: sourceIdentity,
		Toolchain:      runtime.Version(),
		Dependencies:   []string{},
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			rec.Dependencies = append(rec.Dependencies, dep.Path+"@"+dep.Version)
		}
	}
	sort.Strings(rec.Dependencies)
	return rec
}

// BuildRecordDigest is the canonical digest of a build record.
func BuildRecordDigest(r BuildRecord) string {
	raw, _ := json.Marshal(r)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// DeploymentProvenanceContract is the deployment-side provenance
// shape (artifact, configuration, target, grant identity). G3
// establishes the contract only; G4 wires deployment integration
// and G6 proves hosted acceptance. Validating this struct never
// claims a deployment happened.
type DeploymentProvenanceContract struct {
	ArtifactDigest string `json:"artifact_digest"`
	ConfigVersion  string `json:"config_version"`
	ConfigDigest   string `json:"config_digest"`
	Target         string `json:"target"`
	GrantIdentity  string `json:"grant_identity"`
}

// Validate checks the deployment provenance contract shape.
func (d DeploymentProvenanceContract) Validate() error {
	if err := (ArtifactIdentity{Digest: d.ArtifactDigest}).Validate(); err != nil {
		return fmt.Errorf("admit: deployment provenance: %w", err)
	}
	if !rxDigest.MatchString(d.ConfigDigest) {
		return fmt.Errorf("admit: deployment provenance config digest %q is not sha256:hex64", d.ConfigDigest)
	}
	switch d.Target {
	case TargetSprite, TargetMachine, TargetLocal:
	default:
		return fmt.Errorf("admit: deployment provenance target %q not in sprite|machine|local", d.Target)
	}
	if strings.TrimSpace(d.ConfigVersion) == "" || strings.TrimSpace(d.GrantIdentity) == "" {
		return fmt.Errorf("admit: deployment provenance requires config version and grant identity")
	}
	return nil
}
