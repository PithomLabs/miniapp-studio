// Command studio contract: derived-contract comparison.
//
//	studio contract check <dir> [--manifest miniapp.json] [--format text|json]
//
// Derives the v3 contract from Go source, compares it against the
// declared contract in miniapp.json, and reports the verdict.
// Exit 0 = match; exit 1 = mismatch or error (details on stdout
// for --format json, stderr otherwise). Read-only: inspects the
// workspace, writes nothing. Agents bootstrap declarations from
// the printed derived form, then re-run to green.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

const contractUsageText = `usage: studio contract <verb> [...]

verbs:
  check <dir> [--manifest miniapp.json] [--format text|json] [--emit-derived]
                  derive the v3 contract from source and compare with declared
  emit [dir] [--out FILE] [--skills DIR] [--format text|json]
                  emit the descriptive agent-ready capability contract
  verify <file> [--digest D] [--against DIR] [--skills DIR]
                  verify an emitted contract's digest (and freshness vs DIR)`

func runContract(args []string) error {
	return runContractTo(args, os.Stdout)
}

func runContractTo(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	switch args[0] {
	case "check":
		return runContractCheckTo(args[1:], out)
	case "emit":
		return runContractEmitTo(args[1:], out)
	case "verify":
		return runContractVerifyTo(args[1:], out)
	default:
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
}

func runContractCheckTo(args []string, out io.Writer) error {
	// Flags accepted in any position (same UX as `studio app`).
	format, manifestPath := "text", "miniapp.json"
	emitDerived := false
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--format" && i+1 < len(args) {
			format = args[i+1]
			i++
		} else if strings.HasPrefix(a, "--format=") {
			format = strings.TrimPrefix(a, "--format=")
		} else if a == "--manifest" && i+1 < len(args) {
			manifestPath = args[i+1]
			i++
		} else if strings.HasPrefix(a, "--manifest=") {
			manifestPath = strings.TrimPrefix(a, "--manifest=")
		} else if a == "--emit-derived" {
			emitDerived = true
		} else if strings.HasPrefix(a, "-") {
			fmt.Fprintln(os.Stderr, contractUsageText)
			return &silentExit{Code: AppExitUsage}
		} else {
			rest = append(rest, a)
		}
	}
	if format != "text" && format != "json" {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	return contractCheckTo(rest[0], manifestPath, format, emitDerived, out)
}

func contractCheckTo(dir, manifestRel, format string, emitDerived bool, out io.Writer) error {
	raw, err := os.ReadFile(absJoin(dir, manifestRel))
	if err != nil {
		return renderContractResult(out, format, false, "", nil, fmt.Sprintf("read manifest: %v", err))
	}
	derived, findings, err := admit.DeriveContractFiles(dir)
	if err != nil {
		return renderContractResult(out, format, false, "", nil, err.Error())
	}
	if emitDerived {
		caps := derived.Capabilities
		if caps == nil {
			caps = []admit.DerivedCapability{}
		}
		doc := map[string]any{"operations": derived.Operations, "signals": derived.Signals,
			"capabilities":      caps,
			"capability_digest": derived.CapabilityDigest(),
			"fingerprint":       derived.Fingerprint()}
		raw, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Fprintln(out, string(raw))
		return nil
	}
	if len(findings) > 0 {
		msgs := make([]string, len(findings))
		for i, f := range findings {
			msgs[i] = f.File + " [" + f.Rule + "] " + f.Message
		}
		return renderContractResult(out, format, false, derived.Fingerprint(), msgs, "extraction findings block comparison")
	}
	var m struct {
		Contract *admit.DeclaredContract `json:"contract"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return renderContractResult(out, format, false, derived.Fingerprint(), nil, fmt.Sprintf("parse manifest: %v", err))
	}
	mismatches := admit.CompareContract(m.Contract, derived)
	if len(mismatches) > 0 {
		msgs := make([]string, len(mismatches))
		for i, f := range mismatches {
			msgs[i] = "[" + f.Rule + "] " + f.Message
		}
		return renderContractResult(out, format, false, derived.Fingerprint(), msgs, "derived/declared mismatch")
	}
	return renderContractResult(out, format, true, derived.Fingerprint(), nil, "")
}

func renderContractResult(out io.Writer, format string, match bool, fingerprint string, findings []string, detail string) error {
	if format == "json" {
		raw, _ := json.Marshal(map[string]any{
			"verdict":     map[bool]string{true: "match", false: "mismatch"}[match],
			"fingerprint": fingerprint,
			"findings":    findings,
		})
		fmt.Fprintln(out, string(raw))
	} else if match {
		fmt.Fprintf(out, "contract: MATCH %s\n", fingerprint)
	} else {
		fmt.Fprintf(out, "contract: MISMATCH %s\n", fingerprint)
		for _, f := range findings {
			fmt.Fprintf(out, "  - %s\n", f)
		}
		if detail != "" {
			fmt.Fprintf(out, "detail: %s\n", detail)
		}
	}
	if !match {
		return fmt.Errorf("contract check: %s", detail)
	}
	return nil
}

func absJoin(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}

const agentContractUsageText = `usage: studio contract emit [dir] [--out FILE] [--skills DIR] [--format text|json]

The contract is DESCRIPTIVE: it is generated from existing declarations and
is never consulted for authorization. [dir] adds a Miniapp's derived v3
operations and provider capabilities; --skills adds catalog metadata.`

// runContractEmitTo emits the agent-ready capability contract. It
// composes existing authorities only: the frozen MCP tool registry,
// the Miniapp's AST-derived v3 contract, capability declaration
// literals, the skills catalog and the validator catalogue.
func runContractEmitTo(args []string, out io.Writer) error {
	format := "text"
	outPath, skillsDir, dir := "", "skills/catalog", ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--out" && i+1 < len(args):
			outPath = args[i+1]
			i++
		case strings.HasPrefix(a, "--out="):
			outPath = strings.TrimPrefix(a, "--out=")
		case a == "--skills" && i+1 < len(args):
			skillsDir = args[i+1]
			i++
		case strings.HasPrefix(a, "--skills="):
			skillsDir = strings.TrimPrefix(a, "--skills=")
		case a == "--format" && i+1 < len(args):
			format = args[i+1]
			i++
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintln(os.Stderr, agentContractUsageText)
			return &silentExit{Code: AppExitUsage}
		default:
			if dir != "" {
				fmt.Fprintln(os.Stderr, agentContractUsageText)
				return &silentExit{Code: AppExitUsage}
			}
			dir = a
		}
	}
	if format != "text" && format != "json" {
		fmt.Fprintln(os.Stderr, agentContractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	c, err := buildAgentContract(dir, skillsDir)
	if err != nil {
		return err
	}
	raw, err := c.MarshalCanonical()
	if err != nil {
		return err
	}
	if outPath != "" {
		if err := os.WriteFile(outPath, raw, 0o644); err != nil {
			return fmt.Errorf("write contract: %w", err)
		}
		// Sidecar digest: a standalone artifact carries its identity
		// without embedding a self-referential field.
		if err := os.WriteFile(outPath+".sha256", []byte(c.Digest()+"\n"), 0o644); err != nil {
			return fmt.Errorf("write contract digest: %w", err)
		}
	}
	if format == "json" {
		fmt.Fprint(out, string(raw))
		fmt.Fprintf(os.Stderr, "contract: %s\n", c.Digest())
		return nil
	}
	fmt.Fprintf(out, "contract: %s\ncapabilities: %d\nskills: %d\nvalidators: %d\n",
		c.Digest(), len(c.Capabilities), len(c.Skills), len(c.Validators))
	return nil
}

// buildAgentContract assembles the descriptive contract. Every field is
// read from an existing authority; nothing is invented here.
func buildAgentContract(dir, skillsDir string) (admit.AgentContract, error) {
	var caps []admit.AgentCapability
	names := make([]string, 0, len(mcp.ToolKinds))
	for name := range mcp.ToolKinds {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		caps = append(caps, frameworkToolCapability(name, mcp.ToolKinds[name]))
	}
	if dir != "" {
		derived, findings, err := admit.DeriveContractFiles(dir)
		if err != nil {
			return admit.AgentContract{}, fmt.Errorf("contract emit: %w", err)
		}
		if len(findings) > 0 {
			return admit.AgentContract{}, fmt.Errorf("contract emit: %s", findings[0])
		}
		for _, op := range derived.Operations {
			caps = append(caps, miniappOperationCapability(op, approvalSignals(derived.Signals)))
		}
		for _, d := range derived.Capabilities {
			caps = append(caps, providerCapability(d))
		}
		applyCapabilitySharing(caps, derived.Operations)
	}
	var skills []admit.AgentSkill
	if skillsDir != "" {
		if _, err := os.Stat(skillsDir); err == nil {
			list, err := mcp.NewCatalog(skillsDir).List()
			if err != nil {
				return admit.AgentContract{}, fmt.Errorf("contract emit: %w", err)
			}
			for _, s := range list {
				skills = append(skills, admit.AgentSkill{
					Name: s.Meta.Name, Version: s.Meta.Version, APIV3: s.Meta.APIV3 == "v3",
					Classes: s.Meta.Classes, Capabilities: s.Meta.Capabilities,
					Validators: s.Meta.Validators, Placement: s.Meta.Placement, Trust: s.Meta.Trust,
				})
			}
		}
	}
	var validators []admit.AgentValidator
	for _, name := range validatorCatalogue {
		validators = append(validators, admit.AgentValidator{Name: name, Version: admit.AdmitVersion})
	}
	return admit.BuildAgentContract(caps, skills, validators)
}

// frameworkToolCapability maps the frozen MCP tool registry to contract
// metadata. Kind is the only declared axis; the mapping is conservative.
func frameworkToolCapability(name string, kind mcp.ToolKind) admit.AgentCapability {
	c := admit.AgentCapability{
		ID: "mcp." + name, Kind: admit.CapKindFrameworkTool, Version: "1", APIVersion: "v3",
		Class: admit.AgentClassA, Effect: admit.EffectRead, Approval: admit.ApprovalNone,
		Idempotency: admit.IdempotencyNone, Revision: admit.RevisionNone, Readback: admit.ReadbackNone,
		Source: "mcp/contract.go",
	}
	switch kind {
	case mcp.KindCommand:
		c.Effect = admit.EffectWrite
		c.Idempotency = admit.IdempotencyKeyed
		c.Revision = admit.RevisionExpected
		c.Readback = admit.ReadbackRecorded
	case mcp.KindProtected:
		c.Effect = admit.EffectConsequential
		c.Approval = admit.ApprovalRequired
		c.Idempotency = admit.IdempotencyKeyed
		c.Revision = admit.RevisionExpected
		c.Readback = admit.ReadbackRecorded
	}
	return c
}

// approvalSignals names declared Approval[...] signals. Arbitrary signals do
// not establish approval semantics.
func approvalSignals(sigs []admit.DerivedSignal) map[string]bool {
	out := map[string]bool{}
	for _, s := range sigs {
		if s.Approval {
			out[s.Name] = true
		}
	}
	return out
}

// miniappOperationCapability maps one AST-derived v3 operation using
// registration-kind/class semantics. It advertises only guarantees the
// framework demonstrates: Class B has fencing but no proven readback;
// C has batch cursor fencing and completed replay; D has the durable fence,
// recorded prior results, and approval metadata only when an
// Approval[...] declaration is actually waited on.
func miniappOperationCapability(op admit.DerivedOp, approvals map[string]bool) admit.AgentCapability {
	c := admit.AgentCapability{
		ID: "miniapp." + op.Name, Kind: admit.CapKindMiniappOperation,
		Version: fmt.Sprintf("%d", op.Version), APIVersion: "v3",
		Class: op.Class, Effect: admit.EffectRead, Approval: admit.ApprovalNone,
		AuthScope: op.Permission, Idempotency: admit.IdempotencyNone,
		Revision: admit.RevisionNone, Readback: admit.ReadbackNone,
		Source: "admit.DeriveContract",
	}
	hasApproval := false
	for _, s := range op.Sites {
		if approvals[s.Signal] {
			hasApproval = true
		}
	}
	switch op.Class {
	case admit.AgentClassA:
		// A keyed Class A operation is a Command (R2 requires the key);
		// an unkeyed or keyless Query stays a read.
		if op.HasLogicalKey {
			c.Effect = admit.EffectWrite
			c.Idempotency = admit.IdempotencyLogicalKey
			c.Revision = admit.RevisionExpected
			c.Readback = admit.ReadbackRecorded
			if hasApproval {
				c.Approval = admit.ApprovalRequired
			}
		}
	case admit.AgentClassB:
		c.Effect = admit.EffectWrite
		c.Idempotency = admit.IdempotencyLogicalKey
		c.Revision = admit.RevisionExpected
		if hasApproval {
			c.Approval = admit.ApprovalRequired
		}
	case admit.AgentClassC:
		c.Effect = admit.EffectWrite
		c.Idempotency = admit.IdempotencyLogicalKey
		c.Revision = admit.RevisionExpected
		c.Readback = admit.ReadbackRecorded
		if hasApproval {
			c.Approval = admit.ApprovalRequired
		}
	case admit.AgentClassD:
		c.Effect = admit.EffectWrite
		c.Idempotency = admit.IdempotencyLogicalKey
		c.Revision = admit.RevisionFenced
		c.Readback = admit.ReadbackRecorded
		if hasApproval {
			c.Approval = admit.ApprovalFlow
		}
	}
	return c
}

// providerCapability maps one statically extracted capability declaration.
// Only grounded fields are emitted: no unconditional revision/readback, no
// class without an authoritative operation context, and budget only when
// the declaration actually bounds calls.
func providerCapability(d admit.DerivedCapability) admit.AgentCapability {
	effect := admit.EffectRead
	switch d.Kind {
	case "mutating_effect":
		effect = admit.EffectWrite
	case "unspecified":
		// An unspecified kind is admission-invalid; keep the
		// conservative write classification so the contract never
		// understates a provider call.
		effect = admit.EffectWrite
	}
	idem := admit.IdempotencyNone
	if d.IdemMode == "effect_id" {
		idem = admit.IdempotencyKeyed
	}
	budget := ""
	if d.LimitsScope != "" || (d.MaxConcState != "" && d.MaxConcState != "unspecified") ||
		(d.RateState != "" && d.RateState != "unspecified") {
		budget = fmt.Sprintf("scope=%s;concurrency=%s/%d;rate=%s/%d/%dns",
			d.LimitsScope, d.MaxConcState, d.MaxConcurrency, d.RateState, d.RateRequests, d.RatePerNanos)
	}
	return admit.AgentCapability{
		ID: "provider." + d.Name, Kind: admit.CapKindProviderCapability, Version: "1", APIVersion: "v3",
		Effect: effect, Approval: admit.ApprovalNone, Idempotency: idem,
		Revision: admit.RevisionNone, Readback: admit.ReadbackNone, Budget: budget,
		Projection: append([]string{}, d.Projection...),
		Source:     "capability declaration in " + d.File,
	}
}

// runContractVerifyTo verifies an emitted contract against its digest
// (flag or .sha256 sidecar) and, with --against, against the declarations
// currently in the tree (freshness: a stale artifact fails).
func runContractVerifyTo(args []string, out io.Writer) error {
	digest, against, skillsDir := "", "", "skills/catalog"
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--digest" && i+1 < len(args):
			digest = args[i+1]
			i++
		case strings.HasPrefix(a, "--digest="):
			digest = strings.TrimPrefix(a, "--digest=")
		case a == "--against" && i+1 < len(args):
			against = args[i+1]
			i++
		case strings.HasPrefix(a, "--against="):
			against = strings.TrimPrefix(a, "--against=")
		case a == "--skills" && i+1 < len(args):
			skillsDir = args[i+1]
			i++
		case strings.HasPrefix(a, "--skills="):
			skillsDir = strings.TrimPrefix(a, "--skills=")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintln(os.Stderr, agentContractUsageText)
			return &silentExit{Code: AppExitUsage}
		default:
			rest = append(rest, a)
		}
	}
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, agentContractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	path := rest[0]
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var c admit.AgentContract
	if err := json.Unmarshal(raw, &c); err != nil {
		return fmt.Errorf("contract verify: %w", err)
	}
	got := c.Digest()
	if digest == "" {
		if side, err := os.ReadFile(path + ".sha256"); err == nil {
			digest = strings.TrimSpace(string(side))
		}
	}
	if digest == "" {
		return fmt.Errorf("contract verify: no digest supplied and no %s.sha256 sidecar", path)
	}
	if digest != got {
		return fmt.Errorf("contract verify: MISMATCH (artifact %s, recorded %s)", got, digest)
	}
	if against != "" {
		want, err := buildAgentContract(against, skillsDir)
		if err != nil {
			return err
		}
		if want.Digest() != got {
			return fmt.Errorf("contract verify: STALE (artifact %s, current declarations %s)", got, want.Digest())
		}
	}
	fmt.Fprintf(out, "contract: VERIFIED %s\n", got)
	return nil
}

// applyCapabilitySharing records which operations may receive each provider
// capability's data. The authority is the operation's declared Uses, which
// fx already enforces at call time; this makes the allowed destinations
// explicit in the agent contract instead of implicit.
func applyCapabilitySharing(caps []admit.AgentCapability, ops []admit.DerivedOp) {
	byCap := map[string]map[string]bool{}
	for _, op := range ops {
		for _, u := range op.UsesIDs {
			if byCap[u] == nil {
				byCap[u] = map[string]bool{}
			}
			byCap[u]["miniapp."+op.Name] = true
		}
	}
	for i := range caps {
		if !strings.HasPrefix(caps[i].ID, "provider.") {
			continue
		}
		name := strings.TrimPrefix(caps[i].ID, "provider.")
		for dst := range byCap[name] {
			caps[i].Sharing = append(caps[i].Sharing, dst)
		}
	}
}
