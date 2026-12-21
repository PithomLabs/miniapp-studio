package admit

// Verify authority (plan2 V2P2-03, ADR-0013 D7). The single
// acceptance entry: VerifyRequest → Verdict + evidence,
// bound to the attested immutable source digest, API v3
// contract version, execution class, validator versions,
// and applicable acceptance scenarios.
//
// Trust model (explicit): Verify BINDS the digest it is
// given (format-enforced sha256:hex64); snapshot REGISTRY
// lookup ("is this digest a registered immutable snapshot")
// belongs to code.register / validate.run (V2P2-04/05),
// which are Verify's only production callers. Calling
// Verify with an unregistered digest yields a verdict bound
// to that digest — meaningful only once registration
// attests it. This split respects plan2's mandatory order
// (authority before intake) without pretending the registry
// exists early.
//
// Validator set V1 (static; no code execution):
//   - v3-admission: the §3.3 rails (checkV3Suite rules).
//   - derived-match: declared-vs-derived comparison.
// Execution-based validators (conformance on real PG,
// sandboxed runs) arrive as runner backends in V2P2-05;
// the Verdict shape already carries per-validator entries
// so backends slot in without re-cutting the authority.
//
// Disposition (ADR-0013): FAIL blocks, always; WARN never
// blocks alone but appears in evidence with emitter +
// version; gate green iff zero FAILs. V1 emits no WARNs
// (no advisory rules yet); the disposition path is tested
// with a synthetic WARN emitter.

import (
	"fmt"
	"regexp"
)

// AdmitVersion pins the authority implementation behind
// Rule/contract changes bump it: 1.1.0 adds type-aware capability
// extraction, the shared declaration validator, agent admission rules and
// the capability digest. Any rule change bumps it (the version
// is part of what acceptance means).
const AdmitVersion = "1.1.0"

var rxDigest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// VerifyRequest is one acceptance evaluation.
type VerifyRequest struct {
	// SnapshotDigest is the caller-attested immutable source
	// digest (sha256:hex64). Verify binds it; registration
	// attests it (see package note).
	SnapshotDigest string
	// Class is the claimed execution class (A/B/C/D).
	Class string
	// ContractVersion is the API contract line ("v3").
	ContractVersion string
	// Manifest is the miniapp.json bytes under review.
	Manifest []byte
	// SrcDir is the workspace under review.
	SrcDir string
	// Scenarios names the applicable acceptance scenarios
	// (recorded on the verdict for traceability).
	Scenarios []string
	// RuntimeProfile is the effective deployment policy profile
	// (sdk/policy.Profile document). Class A work requires it:
	// absent/empty fails closed (v3/tx-policy).
	RuntimeProfile []byte
	// RuntimeProfileSource names where the profile came from
	// (workspace path or deployment-default), recorded on the verdict.
	RuntimeProfileSource string
	// Tags is the deployment's build tag set. In-scope files excluded by
	// the active build context are rejected by the capability loader
	// (v3/capability-unresolved), so an empty Tags is fail-closed rather
	// than silently incomplete.
	Tags string
}

// ValidatorResult is one versioned gate outcome.
type ValidatorResult struct {
	Name    string    `json:"name"`
	Version string    `json:"version"`
	Verdict string    `json:"verdict"` // pass | fail | warn
	Details []Finding `json:"details,omitempty"`
}

// Verdict is the authoritative acceptance outcome.
type Verdict struct {
	Verdict         string            `json:"verdict"` // pass | fail
	SnapshotDigest  string            `json:"snapshot_digest"`
	Class           string            `json:"class"`
	ContractVersion string            `json:"contract_version"`
	AdmitVersion    string            `json:"admit_version"`
	Validators      []ValidatorResult `json:"validators"`
	Scenarios       []string          `json:"scenarios"`
	// Admission is the G3-05 provenance record bound to this
	// verdict (snapshot + registry/catalog identities). Nil on
	// early input-gate failures that never reach evaluation.
	Admission *AdmissionRecord `json:"admission_record,omitempty"`
	// Runtime profile provenance (R-9): recorded so a verdict can
	// never be explained by an unknown policy source.
	RuntimeProfileSource string `json:"runtime_profile_source,omitempty"`
	RuntimeProfileDigest string `json:"runtime_profile_digest,omitempty"`
}

// Verify evaluates one request. A non-nil error means the
// evaluation itself could not run (blocking, like any FAIL).
func Verify(req VerifyRequest) (Verdict, error) {
	out := Verdict{
		Verdict:              "pass",
		SnapshotDigest:       req.SnapshotDigest,
		Class:                req.Class,
		ContractVersion:      req.ContractVersion,
		AdmitVersion:         AdmitVersion,
		Scenarios:            append([]string{}, req.Scenarios...),
		RuntimeProfileSource: req.RuntimeProfileSource,
		RuntimeProfileDigest: RuntimeProfileDigest(req.RuntimeProfile),
	}
	fail := func(format string, args ...any) (Verdict, error) {
		out.Verdict = "fail"
		return out, fmt.Errorf(format, args...)
	}
	if !rxDigest.MatchString(req.SnapshotDigest) {
		return fail("admit: verify: snapshot digest %q is not sha256:hex64", req.SnapshotDigest)
	}
	switch req.Class {
	case "A", "B", "C", "D":
	default:
		return fail("admit: verify: class %q not in A|B|C|D", req.Class)
	}
	if req.ContractVersion != "v3" {
		return fail("admit: verify: contract %q is not the v3 line", req.ContractVersion)
	}
	if len(req.Manifest) == 0 || req.SrcDir == "" {
		return fail("admit: verify: manifest and source dir required")
	}
	m, err := DecodeManifest(req.Manifest)
	if err != nil {
		return fail("admit: verify: manifest: %v", err)
	}
	// R12 runtime policy (R-9): Class A work requires a finite, valid
	// profile from an explicit source. A presented profile is always
	// validated; absence is fatal only where Class A requires it.
	classA := req.Class == "A"
	for _, w := range m.Workflows {
		if w.Class == "A" {
			classA = true
		}
	}
	if classA && len(req.RuntimeProfile) == 0 {
		return fail("admit: verify: Class A deployment requires a finite runtime policy profile (no Miniapp profile and no configured deployment default)")
	}
	if len(req.RuntimeProfile) > 0 {
		if fs := CheckRuntimePolicy(req.RuntimeProfile); len(fs) > 0 {
			return fail("admit: verify: runtime policy: %s", fs[0].Message)
		}
	}
	files, err := goFiles(req.SrcDir)
	if err != nil {
		return fail("admit: verify: source: %v", err)
	}
	// Single shared parse; outputs split by gate so each
	// validator attributes exactly its own findings.
	parsed, declared, parseFindings := parseV3Files(req.SrcDir, files, req.Tags)
	// Validator 1: v3 admission rails.
	var admitRules []Finding
	admitRules = append(admitRules, parseFindings...)
	for _, p := range parsed {
		for i := range p.regs {
			admitRules = append(admitRules, checkV3Registration(m, &p.regs[i], declared)...)
		}
		admitRules = append(admitRules, checkV3Approvals(p.rel, p.file)...)
	}
	admission := ValidatorResult{Name: "v3-admission", Version: AdmitVersion, Verdict: "pass"}
	for _, f := range admitRules {
		if isWarnRule(f.Rule) {
			admission.Verdict = "warn"
			admission.Details = append(admission.Details, f)
		} else {
			admission.Verdict = "fail"
			admission.Details = append(admission.Details, f)
		}
	}
	out.Validators = append(out.Validators, admission)
	// Validator 2: derived comparison.
	derived := ValidatorResult{Name: "derived-match", Version: AdmitVersion, Verdict: "pass"}
	if len(parseFindings) > 0 {
		derived.Verdict = "fail"
		derived.Details = append(derived.Details, Finding{File: "miniapp.json", Rule: "derived/blocked",
			Message: "derivation blocked by extraction findings (see v3-admission)",
			Fix:     "fix the registration shapes first"})
	} else {
		for _, f := range compareDerivedParsed(m, parsed) {
			derived.Verdict = "fail"
			derived.Details = append(derived.Details, f)
		}
	}
	out.Validators = append(out.Validators, derived)
	for _, v := range out.Validators {
		if v.Verdict == "fail" {
			out.Verdict = "fail"
			break
		}
	}
	// G3-05: bind the completed evaluation to its provenance record.
	rec := AdmissionRecordFor(out)
	out.Admission = &rec
	return out, nil
}

// isWarnRule reports advisory (non-blocking) rules. V1 has
// none; the hook exists so the disposition path is real and
// tested (see the synthetic WARN test).
func isWarnRule(rule string) bool {
	return warnRules[rule]
}

// warnRules is the advisory set, consulted by Verify. Tests
// may register synthetic entries; production code adds none
// without an ADR-level reason.
var warnRules = map[string]bool{}
