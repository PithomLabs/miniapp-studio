package admit

// Derived-contract comparison (plan2 V2P2-02, frozen v3 §14.2).
// Derives the Miniapp contract FROM SOURCE (registrations,
// keys, uses, versions, sites) into canonical fingerprinted
// form, and compares it against the DECLARED contract in
// miniapp.json. Any divergence is a finding naming the exact
// difference; an absent declaration fails closed (the agent
// bootstraps via `studio contract check`, which prints the
// derived form to declare).
//
// SCOPE (honest): this compares declared-vs-derived for ONE
// source tree. Cross-version compatibility (same numeric
// Version, changed derived contract) needs history: the
// per-version fingerprint registry lands with V2P2-04
// code.register snapshots, which compares the new tree
// against pinned ancestor fingerprints. R8's full closure
// spans both items; neither claims it alone.
// R1 permission→grant binding is stateful and lives in
// code.register too (tenant envelope check at intake).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"sort"
	"strings"
)

// DerivedSite is one verb call site (site name + verb +
// capability/signal bindings where statically known).
type DerivedSite struct {
	Site       string `json:"site,omitempty"`
	Verb       string `json:"verb"`
	Capability string `json:"capability,omitempty"`
	Signal     string `json:"signal,omitempty"`
}

// DerivedOp is one operation's derived contract.
type DerivedOp struct {
	Name       string `json:"name"`
	Class      string `json:"class"`
	Permission string `json:"permission"`
	// RequiredStrength is the declared exact authentication strength
	// (Class A only). Empty is omitted so existing contract fingerprints
	// and manifests are unchanged.
	RequiredStrength string   `json:"required_strength,omitempty"`
	HasLogicalKey    bool     `json:"logical_key"`
	KeyPrint         string   `json:"key_fingerprint,omitempty"`
	Uses             []string `json:"uses"`
	// UsesIDs are the capability IDs resolved from same-file CapabilityRef
	// variables. Mapping input only (json:"-"): never part of the attested
	// fingerprint, so existing declarations stay valid.
	UsesIDs []string `json:"-"`
	Version int64    `json:"version"`
	// InputType/ResultType are the canonical registration
	// type-argument texts (F-04: a same-version type swap
	// flips the fingerprint; same-name field edits are the
	// runtime's catch — reflect shapes at bind — not the
	// AST's, which cannot resolve them soundly).
	InputType  string        `json:"input_type,omitempty"`
	ResultType string        `json:"result_type,omitempty"`
	Sites      []DerivedSite `json:"sites"`
	// SourcePrint fingerprints the Batch source argument
	// expression (Batch ops only; v3 §20.6 row: cursor/source
	// format mutations surface here). Limit, stated plainly:
	// same-name declaration edits behind an unchanged
	// expression do NOT flip this digest (method bodies are
	// not statically resolvable) — those need review, and
	// the runtime record-set digest still guards resume.
	SourcePrint string `json:"source_fingerprint,omitempty"`
}

// DerivedSignal is one Approval/NewSignal declaration's derived
// form. Mode is "once"/"repeat"/"" (Approvals always once);
// AuthPrint fingerprints the Authorize body when statically
// available ("external:<name>" otherwise — see authorizePrint).
type DerivedSignal struct {
	Name      string `json:"name"`
	TypeArgs  int    `json:"type_args"`
	Mode      string `json:"mode,omitempty"`
	Bind      bool   `json:"bind"`
	Auth      bool   `json:"auth"`
	Expiry    bool   `json:"expiry"`
	AuthPrint string `json:"auth_print,omitempty"`
	// Approval marks an Approval[...] declaration (vs a plain NewSignal).
	// Excluded from JSON on purpose: it is mapping input for the agent
	// contract, not part of the attested operations/signals fingerprint,
	// so adding it never invalidates existing declarations.
	Approval bool `json:"-"`
}

// validateStrength is the ONE validation of a declared RequiredStrength,
// shared by both derivation entry points: a non-literal cannot be attested,
// async kinds carry no assurance, and the token must match the SDK's shape.
func validateStrength(r *V3Registration) []Finding {
	if r.RequiredStrengthRaw {
		return []Finding{{File: r.File, Rule: "v3/required-strength",
			Message: "RequiredStrength must be a string literal (the contract cannot attest a computed value)",
			Fix:     "use a literal token such as oidc"}}
	}
	if r.RequiredStrength == "" {
		return nil
	}
	var out []Finding
	if r.Kind.V3Class() != "A" {
		out = append(out, Finding{File: r.File, Rule: "v3/required-strength",
			Message: "RequiredStrength is Class A only (async contexts carry no assurance)",
			Fix:     "remove RequiredStrength from Job/Batch/Flow declarations"})
	}
	if len(r.RequiredStrength) > 256 || strings.ContainsAny(r.RequiredStrength, " \t\n\r") ||
		strings.ContainsRune(r.RequiredStrength, 0) {
		out = append(out, Finding{File: r.File, Rule: "v3/required-strength",
			Message: "malformed RequiredStrength token",
			Fix:     "use an opaque whitespace-free token such as oidc"})
	}
	return out
}

// DerivedContract is the canonical derived form.
type DerivedContract struct {
	Operations []DerivedOp     `json:"operations"`
	Signals    []DerivedSignal `json:"signals"`
	// Capabilities are statically extracted provider declarations
	// (PH1-02). Deliberately NOT part of Fingerprint(): the fingerprint
	// stays operations+signals byte-for-byte so existing declarations
	// remain valid; capability comparison is additive and tolerant of
	// absence.
	Capabilities []DerivedCapability `json:"capabilities,omitempty"`
	// Serialization pins the wire scheme every shapeprint
	// assumes (F-04: a scheme change fails comparisons
	// loudly — never silently reinterprets across schemes).
	Serialization string `json:"serialization"`
}

// SerializationVersion is the one wire scheme (matches the
// runtime wireschema version byte for byte).
const SerializationVersion = "json/v1"

// DeclaredContract mirrors the miniapp.json "contract" section.
type DeclaredContract struct {
	Operations       []DerivedOp         `json:"operations"`
	Signals          []DerivedSignal     `json:"signals"`
	Capabilities     []DerivedCapability `json:"capabilities,omitempty"`
	CapabilityDigest string              `json:"capability_digest,omitempty"`
	Fingerprint      string              `json:"fingerprint"`
	Serialization    string              `json:"serialization,omitempty"`
}

// CapabilityDigestV1 names the capability-attestation scheme. A change
// to the capability record shape bumps it (never silently reinterprets).
const CapabilityDigestV1 = "cap/v1"

// CapabilityDigest attests the FULL capability content (sorted, resolved
// values including the semantic print). Operations/signals keep their
// existing Fingerprint; together the two digests cover the whole
// serialized contract.
func (d DerivedContract) CapabilityDigest() string {
	caps := append([]DerivedCapability{}, d.Capabilities...)
	sort.Slice(caps, func(i, j int) bool { return caps[i].Name < caps[j].Name })
	raw, _ := json.Marshal(struct {
		Scheme string              `json:"scheme"`
		Caps   []DerivedCapability `json:"capabilities"`
	}{CapabilityDigestV1, caps})
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Fingerprint renders canonical bytes (operations sorted by
// name; sites sorted by verb+capability) and digests them.
func (d DerivedContract) Fingerprint() string {
	ops := append([]DerivedOp{}, d.Operations...)
	sort.Slice(ops, func(i, j int) bool { return ops[i].Name < ops[j].Name })
	for i := range ops {
		uses := append([]string{}, ops[i].Uses...)
		sort.Strings(uses)
		ops[i].Uses = uses
		sites := append([]DerivedSite{}, ops[i].Sites...)
		sort.Slice(sites, func(a, b int) bool {
			if sites[a].Site != sites[b].Site {
				return sites[a].Site < sites[b].Site
			}
			if sites[a].Verb != sites[b].Verb {
				return sites[a].Verb < sites[b].Verb
			}
			if sites[a].Capability != sites[b].Capability {
				return sites[a].Capability < sites[b].Capability
			}
			return sites[a].Signal < sites[b].Signal
		})
		ops[i].Sites = sites
	}
	sigs := append([]DerivedSignal{}, d.Signals...)
	sort.Slice(sigs, func(i, j int) bool { return sigs[i].Name < sigs[j].Name })
	raw, _ := json.Marshal(struct {
		Operations []DerivedOp     `json:"operations"`
		Signals    []DerivedSignal `json:"signals"`
	}{ops, sigs})
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// keyFingerprint hashes the canonical source text of a
// LogicalKey func literal (gofmt-normalized, so formatting
// drift never flips the digest but semantic edits do).
func keyFingerprint(body *ast.BlockStmt) string {
	if body == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, token.NewFileSet(), body); err != nil {
		return "unprintable"
	}
	sum := sha256.Sum256(buf.Bytes())
	return "sha256:" + hex.EncodeToString(sum[:])
}

// sourceFingerprint hashes the canonical Batch source-argument
// text (empty in → empty out: non-Batch ops carry no print).
func sourceFingerprint(expr string) string {
	if expr == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(expr))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// DeriveContract extracts + derives the contract for files
// (workspace-relative .go paths). Extraction findings fail
// the derivation (no contract from unparseable registrations).
func DeriveContract(srcDir string, files []string) (DerivedContract, []Finding, error) {
	out := DerivedContract{Operations: []DerivedOp{}, Signals: []DerivedSignal{}}
	parsed, _, findings := parseV3Files(srcDir, files, "")
	if len(findings) > 0 {
		return out, findings, nil
	}
	for _, p := range parsed {
		qual, _ := sdkQualifier(p.file)
		for _, vs := range collectV3Signals(p.file, qual) {
			out.Signals = append(out.Signals, DerivedSignal{
				Name: vs.Name, TypeArgs: vs.TypeArgs, Mode: vs.Mode,
				Bind: vs.HasBind, Auth: vs.HasAuth, Expiry: vs.HasExp,
				AuthPrint: authorizePrint(p.file, vs), Approval: vs.IsApproval,
			})
		}
	}
	for _, p := range parsed {
		for i := range p.regs {
			r := &p.regs[i]
			findings = append(findings, validateStrength(r)...)
			op := DerivedOp{
				Name: r.OpName, Class: r.Kind.V3Class(), Permission: r.Permission,
				RequiredStrength: r.RequiredStrength,
				HasLogicalKey:    r.HasLogicalKey, KeyPrint: keyFingerprint(r.LogicalKeyBody),
				Uses: append([]string{}, r.Uses...), UsesIDs: append([]string{}, r.UsesIDs...),
				Version: r.Version, Sites: []DerivedSite{},
				SourcePrint: sourceFingerprint(r.BatchSourceExpr),
			}
			applyTypePrints(&op, r)
			for _, sc := range scanV3Sites(r.HandlerBody, r.Qualifier) {
				op.Sites = append(op.Sites, DerivedSite{Site: sc.Site, Verb: sc.Verb, Capability: sc.CapRef, Signal: sc.Signal})
			}
			out.Operations = append(out.Operations, op)
		}
	}
	for _, p := range parsed {
		out.Capabilities = append(out.Capabilities, p.caps...)
	}
	var capFindings []Finding
	out.Capabilities, capFindings = normalizeCapabilities(out.Capabilities)
	findings = append(findings, capFindings...)
	if len(findings) > 0 {
		return out, findings, nil
	}
	out.Serialization = SerializationVersion
	return out, nil, nil
}

// applyTypePrints copies registration type-argument identity
// ([input] or [input, result]) into the derived op.
func applyTypePrints(op *DerivedOp, r *V3Registration) {
	if len(r.TypePrints) > 0 {
		op.InputType = r.TypePrints[0]
	}
	if len(r.TypePrints) > 1 {
		op.ResultType = r.TypePrints[1]
	}
}

// CompareContract diffs derived against declared, returning
// one finding per divergence (empty = match). Fingerprint
// mismatch without a located field difference is itself a
// finding (never silently passed).
func CompareContract(declared *DeclaredContract, derived DerivedContract) []Finding {
	var out []Finding
	emit := func(msg, fix string) {
		out = append(out, Finding{File: "miniapp.json", Rule: "derived/mismatch", Message: msg, Fix: fix})
	}
	if declared == nil {
		return []Finding{{File: "miniapp.json", Rule: "derived/missing",
			Message: "no declared contract: run `studio contract check` and record the derived form",
			Fix:     "declare the contract; admission compares it on every run"}}
	}
	byName := map[string]DerivedOp{}
	for _, op := range declared.Operations {
		byName[op.Name] = op
	}
	seen := map[string]bool{}
	for _, d := range derived.Operations {
		seen[d.Name] = true
		want, ok := byName[d.Name]
		if !ok {
			emit(fmt.Sprintf("operation %q derived from source but not declared", d.Name),
				"declare it or remove the registration")
			continue
		}
		if want.Class != d.Class {
			emit(fmt.Sprintf("operation %q class declared %q, derived %q", d.Name, want.Class, d.Class),
				"align the declaration with the registration kind")
		}
		if want.Permission != d.Permission {
			emit(fmt.Sprintf("operation %q permission declared %q, derived %q", d.Name, want.Permission, d.Permission),
				"align the declaration with Spec.Permission")
		}
		if want.RequiredStrength != d.RequiredStrength {
			emit(fmt.Sprintf("operation %q required strength declared %q, derived %q",
				d.Name, want.RequiredStrength, d.RequiredStrength),
				"align the declaration with Spec.RequiredStrength (empty means none)")
		}
		if want.HasLogicalKey != d.HasLogicalKey {
			emit(fmt.Sprintf("operation %q logical-key presence declared %v, derived %v", d.Name, want.HasLogicalKey, d.HasLogicalKey),
				"align the declaration with Spec.LogicalKey")
		}
		if want.KeyPrint != "" && d.KeyPrint != "" && want.KeyPrint != d.KeyPrint {
			emit(fmt.Sprintf("operation %q key derivation changed (fingerprint mismatch)", d.Name),
				"key edits are contract changes: re-declare deliberately")
		}
		if want.SourcePrint != "" && d.SourcePrint != "" && want.SourcePrint != d.SourcePrint {
			emit(fmt.Sprintf("operation %q source changed (fingerprint mismatch)", d.Name),
				"source/cursor edits are contract changes: re-declare deliberately")
		}
		if !equalStringSets(want.Uses, d.Uses) {
			emit(fmt.Sprintf("operation %q uses declared %v, derived %v", d.Name, want.Uses, d.Uses),
				"align the declaration with Spec.Uses")
		}
		if want.Version != d.Version {
			emit(fmt.Sprintf("operation %q version declared %d, derived %d", d.Name, want.Version, d.Version),
				"align the declaration with Spec.Version")
		}
		// Type-identity prints tolerate absence (old manifests
		// predate them); mismatches are contract changes.
		if want.InputType != "" && d.InputType != "" && want.InputType != d.InputType {
			emit(fmt.Sprintf("operation %q input type declared %q, derived %q", d.Name, want.InputType, d.InputType),
				"type swaps are contract changes: re-declare deliberately (runtime holds skewed in-flight work)")
		}
		if want.ResultType != "" && d.ResultType != "" && want.ResultType != d.ResultType {
			emit(fmt.Sprintf("operation %q result type declared %q, derived %q", d.Name, want.ResultType, d.ResultType),
				"type swaps are contract changes: re-declare deliberately (runtime holds skewed in-flight work)")
		}
		if !equalSites(want.Sites, d.Sites) {
			emit(fmt.Sprintf("operation %q sites declared %v, derived %v", d.Name, want.Sites, d.Sites),
				"site changes are contract changes: re-declare deliberately")
		}
	}
	for _, want := range declared.Operations {
		if !seen[want.Name] {
			emit(fmt.Sprintf("operation %q declared but absent from source", want.Name),
				"remove the stale declaration or restore the registration")
		}
	}
	gotSigs := map[string]DerivedSignal{}
	for _, gs := range derived.Signals {
		gotSigs[gs.Name] = gs
	}
	seenSig := map[string]bool{}
	for _, ws := range declared.Signals {
		seenSig[ws.Name] = true
		gs, ok := gotSigs[ws.Name]
		if !ok {
			emit(fmt.Sprintf("signal %q declared but absent from source", ws.Name),
				"remove the stale declaration or restore the Approval")
			continue
		}
		if ws.TypeArgs != gs.TypeArgs || ws.Bind != gs.Bind || ws.Auth != gs.Auth || ws.Expiry != gs.Expiry {
			emit(fmt.Sprintf("signal %q declaration drifted: declared %+v, derived %+v", ws.Name, ws, gs),
				"signal changes are contract changes: re-declare deliberately")
		}
		// New fields tolerate absence (old manifests predate
		// them — the top fingerprint still forces a deliberate
		// re-record, same as key/source prints).
		if ws.Mode != "" && gs.Mode != "" && ws.Mode != gs.Mode {
			emit(fmt.Sprintf("signal %q mode declared %q, derived %q", ws.Name, ws.Mode, gs.Mode),
				"mode changes are contract changes: re-declare deliberately")
		}
		if ws.AuthPrint != "" && gs.AuthPrint != "" && ws.AuthPrint != gs.AuthPrint {
			emit(fmt.Sprintf("signal %q policy changed (fingerprint mismatch)", ws.Name),
				"Authorize edits are contract changes: re-declare deliberately")
		}
	}
	for _, gs := range derived.Signals {
		if !seenSig[gs.Name] {
			emit(fmt.Sprintf("signal %q derived from source but not declared", gs.Name),
				"declare it or remove the Approval")
		}
	}
	if declared.Serialization != "" && derived.Serialization != "" &&
		declared.Serialization != derived.Serialization {
		emit(fmt.Sprintf("serialization declared %q, derived %q", declared.Serialization, derived.Serialization),
			"scheme changes are contract changes: re-declare deliberately")
	}
	out = append(out, compareCapabilityDecls(declared, derived)...)
	// Capability attestation (R-8): the capability content has its own
	// versioned digest. A declaration that carries capabilities without a
	// digest is rejected with an actionable migration message, never
	// silently trusted on the strength of the old fingerprint.
	if len(derived.Capabilities) > 0 || len(declared.Capabilities) > 0 {
		if declared.CapabilityDigest == "" {
			emit("capability declarations are not attested (missing capability_digest)",
				"re-record with `studio contract check <dir> --emit-derived`")
		} else if declared.CapabilityDigest != derived.CapabilityDigest() {
			emit("capability digest mismatch (capability content changed)",
				"capability changes are contract changes: re-declare deliberately")
		}
	}
	if derived.Fingerprint() != declared.Fingerprint && len(out) == 0 {
		emit("fingerprint mismatch with no located difference (internal error; refusing)",
			"report this as an admission bug")
	}
	return out
}

func equalStringSets(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ca := append([]string{}, a...)
	cb := append([]string{}, b...)
	sort.Strings(ca)
	sort.Strings(cb)
	for i := range ca {
		if ca[i] != cb[i] {
			return false
		}
	}
	return true
}

func equalSites(a, b []DerivedSite) bool {
	if len(a) != len(b) {
		return false
	}
	key := func(s DerivedSite) string {
		return s.Site + "\x00" + s.Verb + "\x00" + s.Capability + "\x00" + s.Signal
	}
	ka := make([]string, len(a))
	kb := make([]string, len(b))
	for i := range a {
		ka[i] = key(a[i])
		kb[i] = key(b[i])
	}
	sort.Strings(ka)
	sort.Strings(kb)
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}

// compareDerivedParsed compares the manifest section against
// already-parsed registrations (shared-parse entry).
func compareDerivedParsed(m Manifest, parsed []v3ParsedFile) []Finding {
	var derived DerivedContract
	var findings []Finding
	for _, p := range parsed {
		for i := range p.regs {
			r := &p.regs[i]
			findings = append(findings, validateStrength(r)...)
			op := DerivedOp{
				Name: r.OpName, Class: r.Kind.V3Class(), Permission: r.Permission,
				RequiredStrength: r.RequiredStrength,
				HasLogicalKey:    r.HasLogicalKey, KeyPrint: keyFingerprint(r.LogicalKeyBody),
				Uses: append([]string{}, r.Uses...), UsesIDs: append([]string{}, r.UsesIDs...),
				Version: r.Version, Sites: []DerivedSite{},
				SourcePrint: sourceFingerprint(r.BatchSourceExpr),
			}
			applyTypePrints(&op, r)
			for _, sc := range scanV3Sites(r.HandlerBody, r.Qualifier) {
				op.Sites = append(op.Sites, DerivedSite{Site: sc.Site, Verb: sc.Verb, Capability: sc.CapRef, Signal: sc.Signal})
			}
			derived.Operations = append(derived.Operations, op)
		}
		qual, _ := sdkQualifier(p.file)
		for _, vs := range collectV3Signals(p.file, qual) {
			derived.Signals = append(derived.Signals, DerivedSignal{
				Name: vs.Name, TypeArgs: vs.TypeArgs, Mode: vs.Mode,
				Bind: vs.HasBind, Auth: vs.HasAuth, Expiry: vs.HasExp,
				AuthPrint: authorizePrint(p.file, vs), Approval: vs.IsApproval,
			})
		}
	}
	var rawCaps []DerivedCapability
	for _, p := range parsed {
		rawCaps = append(rawCaps, p.caps...)
	}
	var capFindings []Finding
	derived.Capabilities, capFindings = normalizeCapabilities(rawCaps)
	// No v3 registrations or signals anywhere: nothing to
	// compare (v3 is opt-in per Miniapp; non-v3 code admits
	// through the other rails until V2P2-06 templates make v3
	// universal).
	if len(derived.Operations) == 0 && len(derived.Signals) == 0 {
		return append(findings, capFindings...)
	}
	derived.Serialization = SerializationVersion
	return append(append(findings, capFindings...), CompareContract(m.Contract, derived)...)
}

// DeriveContractFiles derives over all workspace Go files (the
// same set admission covers). CLI entry point.
func DeriveContractFiles(srcDir string) (DerivedContract, []Finding, error) {
	var out DerivedContract
	files, err := goFiles(srcDir)
	if err != nil {
		return out, nil, err
	}
	return DeriveContract(srcDir, files)
}

// OpFingerprint digests one derived operation canonically (for
// cross-version comparison: same op name + same fingerprint =
// unchanged contract for that operation).
func OpFingerprint(op DerivedOp) string {
	uses := append([]string{}, op.Uses...)
	sort.Strings(uses)
	op.Uses = uses
	sites := append([]DerivedSite{}, op.Sites...)
	sort.Slice(sites, func(a, b int) bool {
		if sites[a].Site != sites[b].Site {
			return sites[a].Site < sites[b].Site
		}
		if sites[a].Verb != sites[b].Verb {
			return sites[a].Verb < sites[b].Verb
		}
		if sites[a].Capability != sites[b].Capability {
			return sites[a].Capability < sites[b].Capability
		}
		return sites[a].Signal < sites[b].Signal
	})
	op.Sites = sites
	raw, _ := json.Marshal(op)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}
