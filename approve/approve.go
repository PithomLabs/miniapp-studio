// Package approve implements the D3 owner-controlled approval ceremony
// (S5): a typed confirmation bound to the exact spec digest, target,
// permissions, and operation. Scripted input cannot pass: the ceremony
// refuses unless stdin is an interactive terminal, and the confirmation
// must repeat a fingerprint the operator reads from the display.
//
// Approval records are workspace-local files the S7 broker verifies
// before any mutation. Any material change (spec bytes, target,
// permissions, operation) invalidates the record: verification
// recomputes the binding from live inputs and compares full
// fingerprints, never trusting the stored copy.
package approve

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// ToolVersion pins the ceremony implementation. Records carry it so a
// future ceremony change cannot silently validate old confirmations.
// v2 binds the executable bundle digest alongside the spec digest (S7).
const ToolVersion = "studio-approve/v2"

// Binding is the exact authorized tuple. BundleDigest is the digest of
// the transfer bundle for operations that ship code (deploy); it is
// empty for operations that mutate remote state without transfer
// (stop), where the release identity travels in SpecDigest from the
// deployment receipt instead.
type Binding struct {
	AppID           string `json:"appId"`
	SpecDigest      string `json:"specDigest"`
	Target          string `json:"target"`
	Operation       string `json:"operation"`
	Permissions     string `json:"permissions"`
	BundleDigest    string `json:"bundleDigest,omitempty"`
	AdmissionDigest string `json:"admissionDigest,omitempty"`
	TestDigest      string `json:"testDigest,omitempty"`
}

// LiveBinding assembles the binding from live inputs for Verify.
func LiveBinding(s *spec.MiniappSpec, target, operation, bundle string) (Binding, error) {
	return LiveBindingGo(s, target, operation, bundle, "", "")
}

// LiveBindingGo assembles the binding for Go Miniapps: the approval
// binds the admitted build + test closure digests alongside the spec
// digest (H1 owner decision — approval against the EXACT source
// snapshot). Empty digests mean spec-only (no Go admission).
func LiveBindingGo(s *spec.MiniappSpec, target, operation, bundle, admission, test string) (Binding, error) {
	digest, err := spec.ContentHash(s)
	if err != nil {
		return Binding{}, fmt.Errorf("approve: hash: %w", err)
	}
	return Binding{
		AppID: s.App.ID, SpecDigest: digest,
		Target: target, Operation: operation,
		Permissions: PermissionsOf(s), BundleDigest: bundle,
		AdmissionDigest: admission, TestDigest: test,
	}, nil
}

// Fingerprint returns the hex SHA-256 over the canonical binding. The
// short form (first 12 chars) is what the operator types.
func (b Binding) Fingerprint() string {
	raw, _ := json.Marshal(b) // struct order is fixed; cannot fail
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Short returns the 12-hex confirmation token.
func (b Binding) Short() string { return b.Fingerprint()[:12] }

// permEntry is one operation's canonical permission shape.
type permEntry struct {
	Connection string   `json:"connection"`
	Paths      []string `json:"paths"`
	Effect     string   `json:"effect"`
	Risk       string   `json:"risk"`
	Trust      string   `json:"trust"`
	Class      string   `json:"class"`
	Placement  string   `json:"placement"`
}

// PermissionsOf derives the canonical permission summary bound into
// approvals: every operation's connection, paths, effect, and
// effective risk/trust/class/placement, sorted by operation id. Any
// permission change — including a class or placement change — alters
// the string and invalidates prior approvals. Effective (defaulted)
// axis values bind, so an omitted field and its explicit default
// produce the identical string (no phantom invalidation).
func PermissionsOf(s *spec.MiniappSpec) string {
	ids := make([]string, 0, len(s.Capabilities.Operations))
	byID := map[string]spec.CapabilityOp{}
	for _, op := range s.Capabilities.Operations {
		ids = append(ids, op.ID)
		byID[op.ID] = op
	}
	sort.Strings(ids)
	entries := make([]permEntry, 0, len(ids))
	for _, id := range ids {
		op := byID[id]
		ax := op.EffectiveAxes()
		paths := append([]string(nil), op.Paths...)
		sort.Strings(paths)
		entries = append(entries, permEntry{
			Connection: op.Connection, Paths: paths,
			Effect: op.Effect, Risk: ax.EffectRisk, Trust: ax.TrustMode,
			Class: ax.ExecutionClass, Placement: ax.Placement,
		})
	}
	raw, _ := json.Marshal(entries)
	return string(raw)
}

// Record is one completed ceremony.
type Record struct {
	Binding     Binding `json:"binding"`
	Fingerprint string  `json:"fingerprint"`
	ApprovedAt  string  `json:"approvedAt"`
	Tool        string  `json:"tool"`
}

// Ceremony runs the interactive approval. isTerminal must report
// whether stdin is a real terminal (term.Is); tests pass explicit
// values. Anything but an exact `approve <12hex>` line refuses.
func Ceremony(w io.Writer, r io.Reader, isTerminal bool, b Binding) (*Record, error) {
	if !isTerminal {
		return nil, fmt.Errorf("approve: requires an interactive terminal (scripted input cannot authorize)")
	}
	fp := b.Fingerprint()
	fmt.Fprintln(w, "You are authorizing a consequential operation.")
	fmt.Fprintf(w, "  app:        %s\n", spec.SanitizeLine(b.AppID))
	fmt.Fprintf(w, "  operation:  %s\n", spec.SanitizeLine(b.Operation))
	fmt.Fprintf(w, "  target:     %s\n", spec.SanitizeLine(b.Target))
	fmt.Fprintf(w, "  spec:       %.12s\n", spec.SanitizeLine(b.SpecDigest))
	if b.BundleDigest != "" {
		fmt.Fprintf(w, "  bundle:     %.12s\n", spec.SanitizeLine(b.BundleDigest))
	}
	if b.AdmissionDigest != "" {
		fmt.Fprintf(w, "  admission:  PASS %.12s\n", spec.SanitizeLine(b.AdmissionDigest))
		fmt.Fprintf(w, "  testclosure: %.12s\n", spec.SanitizeLine(b.TestDigest))
	}
	fmt.Fprintf(w, "  fingerprint: %s\n", fp[:12])
	fmt.Fprintln(w, "Any change to the spec, target, permissions, or operation voids this approval.")
	fmt.Fprintf(w, "Type 'approve %s' to authorize: ", fp[:12])
	rd := bufio.NewReader(r)
	line, err := rd.ReadString('\n')
	if err != nil && len(line) == 0 {
		return nil, fmt.Errorf("approve: input ended; refusing")
	}
	if strings.TrimRight(line, "\r\n") != "approve "+fp[:12] {
		return nil, fmt.Errorf("approve: confirmation mismatch; refusing")
	}
	return &Record{
		Binding: b, Fingerprint: fp,
		ApprovedAt: time.Now().UTC().Format(time.RFC3339), Tool: ToolVersion,
	}, nil
}

// WriteFile persists the record under <workspace>/.studio/approvals/,
// mode 0600. The filename carries operation + fingerprint prefix; full
// verification never trusts the filename.
func WriteFile(workspace string, rec *Record) (string, error) {
	dir := filepath.Join(workspace, ".studio", "approvals")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("approve: state dir: %w", err)
	}
	path := filepath.Join(dir, rec.Binding.Operation+"-"+rec.Fingerprint[:12]+".json")
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return "", fmt.Errorf("approve: encode: %w", err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("approve: write: %w", err)
	}
	return path, nil
}

// ReadFile loads a record by path. Loading proves nothing; Verify decides.
func ReadFile(path string) (*Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("approve: read: %w", err)
	}
	var rec Record
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("approve: decode: %w", err)
	}
	return &rec, nil
}

// Verify compares a live-assembled binding against the record. Any
// drift — app, spec bytes, bundle, target, permissions, operation,
// tool version — refuses with the cause named. Callers assemble live
// via LiveBinding (workspace specs) or from deployment receipts
// (stop/rollback bind the deployed release, robust to workspace drift).
func Verify(rec *Record, live Binding) error {
	if rec.Tool != ToolVersion {
		return fmt.Errorf("approve: record tool %q, want %q", rec.Tool, ToolVersion)
	}
	if live.AppID != rec.Binding.AppID {
		return fmt.Errorf("approve: app changed since approval")
	}
	if live.SpecDigest != rec.Binding.SpecDigest {
		return fmt.Errorf("approve: spec changed since approval")
	}
	if live.BundleDigest != rec.Binding.BundleDigest {
		return fmt.Errorf("approve: bundle changed since approval")
	}
	if live.AdmissionDigest != rec.Binding.AdmissionDigest {
		return fmt.Errorf("approve: admitted source changed since approval")
	}
	if live.TestDigest != rec.Binding.TestDigest {
		return fmt.Errorf("approve: admitted test sources changed since approval")
	}
	if live.Target != rec.Binding.Target {
		return fmt.Errorf("approve: target changed since approval")
	}
	if live.Operation != rec.Binding.Operation {
		return fmt.Errorf("approve: operation changed since approval")
	}
	if live.Permissions != rec.Binding.Permissions {
		return fmt.Errorf("approve: permissions changed since approval")
	}
	if fp := live.Fingerprint(); fp != rec.Fingerprint {
		return fmt.Errorf("approve: fingerprint mismatch")
	}
	return nil
}
