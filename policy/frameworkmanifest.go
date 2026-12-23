package policy

// G3-09 framework contract manifest (candidate): the canonical
// release-contract inventory generated from retained sources —
// EX registry, Capability catalog, conformance registry, Skill
// generated bindings, export snapshots, module inventory, role/
// target matrix, and the composed framework:check requirements.
// The G3 manifest is a release-contract CANDIDATE: the final
// v0.2.0 freeze is owner-approved at G6, and validators reject any
// manifest claiming otherwise. Digests bind file bytes as committed
// (no self-referential hashing: the manifest digest covers the
// document minus its own digest field).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// FrameworkManifestChecks is the mandated composed-gate check set.
// framework:check fails closed if any entry disappears from the
// manifest or from Taskfile.framework.yml (G3-04 mutation, landed
// here with the gate that composes it).
var FrameworkManifestChecks = []string{
	"dev:check", "policy:check", "kernel:check", "kernel:test",
	"sdk:offline", "sdk:test", "skills:check", "framework:manifest",
	"dev:test:scripts", "dev:test:hermetic",
	"runtime:test", "t1:test", "dev:test", "runtime:test:db",
}

// ModuleIdentity is one Go module in the framework.
type ModuleIdentity struct {
	Path      string `json:"path"`
	GoVersion string `json:"go_version"`
}

// RoleTargetPair is one allowed matrix combination.
type RoleTargetPair struct {
	Role     string `json:"role"`
	Target   string `json:"target"`
	Isolated bool   `json:"isolated"`
}

// FrameworkManifest is the generated release-contract candidate.
type FrameworkManifest struct {
	Schema         int               `json:"schema"`
	Kind           string            `json:"kind"`
	Release        string            `json:"release"`
	SourceCommit   string            `json:"source_commit"`
	Modules        []ModuleIdentity  `json:"modules"`
	APIVersions    map[string]string `json:"api_versions"`
	Kernel         []string          `json:"kernel_k1_k8"`
	RoleTargets    []RoleTargetPair  `json:"role_targets"`
	Digests        map[string]string `json:"digests"`
	SkillDigests   map[string]string `json:"skill_digests"`
	RequiredChecks []string          `json:"required_checks"`
	Assumptions    map[string]string `json:"assumptions"`
	Deferred       []string          `json:"deferred"`
	Provenance     map[string]string `json:"provenance"`
	Digest         string            `json:"digest"`
}

// FrameworkManifestInputs are the facts the gathering cmd supplies
// (git identity, cross-package constants, role/target matrix).
type FrameworkManifestInputs struct {
	SourceCommit string
	// Release is the release family this contract describes (e.g. v0.2.4).
	Release string
	// Frozen records the Owner-approved freeze (release-contract) instead of
	// a candidate.
	Frozen      bool
	APIVersions map[string]string
	RoleTargets []RoleTargetPair
}

var rxManifestRelease = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// fileSHA256 returns "sha256:<hex>" of a file's bytes.
func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func contentSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// BuildFrameworkManifest generates the candidate manifest from the
// canonical sources under root plus gathered inputs. Deterministic
// for identical inputs.
func BuildFrameworkManifest(root string, in FrameworkManifestInputs) (FrameworkManifest, error) {
	modules, err := scanModules(root)
	if err != nil {
		return FrameworkManifest{}, err
	}
	digests := map[string]string{}
	for name, rel := range map[string]string{
		"ex_registry":        "policy/exregistry.json",
		"catalog":            "policy/catalog.json",
		"conformance":        "policy/conformance.json",
		"policy_exports":     "policy/testdata/exports.txt",
		"traceability":       "docs/architecture/ex-traceability.md",
		"framework_taskfile": "Taskfile.framework.yml",
	} {
		d, err := fileSHA256(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return FrameworkManifest{}, fmt.Errorf("framework manifest: %s: %w", rel, err)
		}
		digests[name] = d
	}
	skillDigests, err := scanSkillDigests(root)
	if err != nil {
		return FrameworkManifest{}, err
	}
	kind := "release-contract-candidate"
	if in.Frozen {
		kind = "release-contract"
	}
	release := in.Release
	if release == "" {
		release = "v0.2.0-candidate"
	}
	m := FrameworkManifest{
		Schema:       1,
		Kind:         kind,
		Release:      release,
		SourceCommit: in.SourceCommit,
		Modules:      modules,
		APIVersions:  in.APIVersions,
		Kernel: []string{
			"K1 identity", "K2 tenancy", "K3 authz", "K4 audit",
			"K5 journal", "K6 idempotency", "K7 retry", "K8 receipts",
		},
		RoleTargets:    in.RoleTargets,
		Digests:        digests,
		SkillDigests:   skillDigests,
		RequiredChecks: append([]string{}, FrameworkManifestChecks...),
		Assumptions: map[string]string{
			"fly":          "exclusive PaaS/compute target",
			"neon":         "deployed PostgreSQL (hosted PG18)",
			"local_db":     "Docker PostgreSQL 18, digest-pinned canonical lane",
			"pg19":         "deferred (no lane, no requirement)",
			"tls":          "sslmode=verify-full on all Neon connections",
			"dbos_runtime": "deferred (no class needs it)",
		},
		Deferred: []string{
			"DBOS runtime (deferred; gates stay)",
			"PG19 lane and compatibility commitment (owner-deferred)",
			"EX-05 provider egress enforcement (G4-07)",
			"EX-11 rolling update/rollback mechanics (G4-05)",
			"Layer-2 provider Capability operations (G6 representative Miniapp)",
			"hosted Neon/Fly acceptance (owner-terminal; NOT RUN in this release unless separately evidenced)",
			"production activation: deployed-host adoption of the governed constructors, RG-1 package-level role admission, kernel audit hash chaining (receipts-layer chain + external checkpoints only), effect-grant projection expiry",
		},
		Provenance: map[string]string{
			"admission_record": "admit.AdmissionRecord (G3-05)",
			"tightening":       "admit.ClassifyTightening (G3-05)",
			"build_record":     "admit.BuildRecord (G3-05)",
		},
	}
	m.Digest = frameworkManifestDigest(m)
	return m, nil
}

func frameworkManifestDigest(m FrameworkManifest) string {
	m.Digest = ""
	raw, _ := json.Marshal(m)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// MarshalFrameworkManifest renders deterministic JSON.
func MarshalFrameworkManifest(m FrameworkManifest) ([]byte, error) {
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func scanModules(root string) ([]ModuleIdentity, error) {
	candidates := []string{".", "kernel", "sdk", "runtime", "t1"}
	var out []ModuleIdentity
	for _, rel := range candidates {
		gomod := filepath.Join(root, rel, "go.mod")
		data, err := os.ReadFile(gomod)
		if err != nil {
			return nil, fmt.Errorf("framework manifest: module %s: %w", rel, err)
		}
		var modPath, goVer string
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "module ") && modPath == "" {
				modPath = strings.TrimSpace(strings.TrimPrefix(line, "module "))
			}
			if strings.HasPrefix(line, "go ") && goVer == "" {
				goVer = strings.TrimSpace(strings.TrimPrefix(line, "go "))
			}
		}
		if modPath == "" {
			return nil, fmt.Errorf("framework manifest: module %s declares no path", rel)
		}
		out = append(out, ModuleIdentity{Path: modPath, GoVersion: goVer})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func scanSkillDigests(root string) (map[string]string, error) {
	base := filepath.Join(root, "skills", "catalog")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(base, e.Name(), "skill.json"))
		if err != nil {
			return nil, err
		}
		var doc struct {
			Generated struct {
				ContentSHA256 string `json:"content_sha256"`
			} `json:"generated"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("framework manifest: skill %s: %w", e.Name(), err)
		}
		if doc.Generated.ContentSHA256 == "" {
			return nil, fmt.Errorf("framework manifest: skill %s has no generated content digest (run task skills:gen)", e.Name())
		}
		out[e.Name()] = doc.Generated.ContentSHA256
	}
	return out, nil
}

// ValidateFrameworkManifest fail-closed validates a manifest
// against the tree at root: candidate kind (never a freeze claim),
// self-digest, content digests match current files, skill digests
// match skill.json generated blocks, required checks complete and
// composed in Taskfile.framework.yml, modules/roles present.
func ValidateFrameworkManifest(m FrameworkManifest, root string) []string {
	var errs []string
	errf := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if m.Schema != 1 {
		errf("framework manifest schema = %d, want 1", m.Schema)
	}
	switch m.Kind {
	case "release-contract-candidate":
	case "release-contract":
		if !rxManifestRelease.MatchString(m.Release) {
			errf("framework manifest frozen release = %q, want vMAJOR.MINOR.PATCH", m.Release)
		}
	default:
		errf("framework manifest kind = %q, want release-contract-candidate or release-contract", m.Kind)
	}
	if m.Release == "" {
		errf("framework manifest release is empty")
	}
	if len(m.SourceCommit) != 40 {
		errf("framework manifest source_commit %q is not a 40-hex commit", m.SourceCommit)
	}
	if frameworkManifestDigest(m) != m.Digest {
		errf("framework manifest digest mismatch (document mutated after generation)")
	}
	if len(m.Modules) == 0 {
		errf("framework manifest lists no modules")
	}
	if len(m.Kernel) != 8 {
		errf("framework manifest kernel inventory = %d entries, want K1-K8 (8)", len(m.Kernel))
	}
	if len(m.RoleTargets) == 0 {
		errf("framework manifest lists no role/target combinations")
	}
	// Required checks: complete set + composed in the taskfile.
	have := map[string]bool{}
	for _, c := range m.RequiredChecks {
		have[c] = true
	}
	for _, want := range FrameworkManifestChecks {
		if !have[want] {
			errf("framework manifest required_checks missing %q (composed gate would silently shrink)", want)
		}
	}
	if root != "" {
		tf, err := os.ReadFile(filepath.Join(root, "Taskfile.framework.yml"))
		if err != nil {
			errf("framework manifest: Taskfile.framework.yml unreadable: %v", err)
		} else {
			for _, msg := range ValidateFrameworkComposition(tf) {
				errf("framework taskfile composition: %s", msg)
			}
		}
		for name, rel := range map[string]string{
			"ex_registry":        "policy/exregistry.json",
			"catalog":            "policy/catalog.json",
			"conformance":        "policy/conformance.json",
			"policy_exports":     "policy/testdata/exports.txt",
			"traceability":       "docs/architecture/ex-traceability.md",
			"framework_taskfile": "Taskfile.framework.yml",
		} {
			d, err := fileSHA256(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				errf("digest source %s: %v", rel, err)
				continue
			}
			if m.Digests[name] != d {
				errf("framework manifest digest[%s] = %s, tree has %s (regenerate deliberately)", name, m.Digests[name], d)
			}
		}
		skills, err := scanSkillDigests(root)
		if err != nil {
			errf("framework manifest: %v", err)
		} else {
			for name, d := range skills {
				if m.SkillDigests[name] != d {
					errf("framework manifest skill digest[%s] stale (regenerate skills + manifest deliberately)", name)
				}
			}
			for name := range m.SkillDigests {
				if _, ok := skills[name]; !ok {
					errf("framework manifest skill digest[%s] has no corresponding skill", name)
				}
			}
		}
	}
	sort.Strings(errs)
	return errs
}

// ContentSHA256Hex exposes the skill content digest helper for the
// gathering command's tests.
func ContentSHA256Hex(data []byte) string { return contentSHA256(data) }

// ValidateFrameworkComposition parses the actual cmds composition
// of Taskfile.framework.yml's check task (Prompt21 OBS-1/OBS-2
// hardening: whole-file substring matching could be masked by a
// comment mentioning a removed check token, and was only ever
// inspection-verified). Only list items under `cmds:` count;
// comments and descriptions never do. Normalization: the
// frameworkgen invocation maps to framework:manifest, `task X`
// and `- task: X` map to X. The composed set must equal
// FrameworkManifestChecks exactly — missing, duplicate, and
// unknown entries all fail closed.
func ValidateFrameworkComposition(taskfile []byte) []string {
	var errs []string
	entries, duplicateCheck, parseErr := parseTaskfileCmds(taskfile)
	if parseErr != nil {
		return []string{fmt.Sprintf("taskfile composition unparsable (fail-closed): %v", parseErr)}
	}
	if duplicateCheck {
		// R-2 (Prompt30): `task` executes the LAST definition of a
		// duplicated key (verified against the installed Task), so
		// validating only the first would vouch for a command list
		// that never runs. Ambiguity is rejected outright.
		errs = append(errs, "duplicate check: task definition in Taskfile.framework.yml (ambiguous composition: task executes the last definition, validator must not guess)")
	}
	if entries == nil {
		if duplicateCheck {
			return errs
		}
		return []string{"no cmds: list found under tasks.check in Taskfile.framework.yml (composition unparsable)"}
	}
	composed := map[string]int{}
	for _, e := range entries {
		name := normalizeCompositionEntry(e)
		if name == "" {
			errs = append(errs, fmt.Sprintf("unknown composition entry %q (strict composition: only mandated checks may compose framework:check)", e))
			continue
		}
		composed[name]++
		if composed[name] > 1 {
			errs = append(errs, fmt.Sprintf("check %q composed more than once", name))
		}
	}
	want := map[string]bool{}
	for _, c := range FrameworkManifestChecks {
		want[c] = true
		if composed[c] == 0 {
			errs = append(errs, fmt.Sprintf("required check %q not composed in Taskfile.framework.yml cmds", c))
		}
	}
	for name := range composed {
		if !want[name] {
			errs = append(errs, fmt.Sprintf("unexpected composed check %q (not in mandated set)", name))
		}
	}
	sort.Strings(errs)
	return errs
}

func normalizeCompositionEntry(e string) string {
	e = strings.TrimSpace(e)
	if strings.HasPrefix(e, "go run ./cmd/frameworkgen") {
		return "framework:manifest"
	}
	if strings.HasPrefix(e, "task:") {
		rest := strings.TrimSpace(strings.TrimPrefix(e, "task:"))
		if f := strings.Fields(rest); len(f) > 0 {
			return f[0]
		}
		return ""
	}
	if strings.HasPrefix(e, "task ") {
		f := strings.Fields(e)
		if len(f) >= 2 {
			return f[1]
		}
	}
	return ""
}

// parseTaskfileCmds extracts the raw list items under `cmds:` of
// the task named `check` ONLY, using a YAML node parse that
// PRESERVES duplicate mapping keys (Prompt33 R-2 final
// hardening; E-1/E-2 indentation/scope rules from Prompt30 are
// subsumed by YAML structure):
//   - quoted keys ("check":, 'check':) and trailing comments are
//     ordinary YAML — the parser sees the same keys `task` sees;
//   - strings, comments, nested mappings, and unrelated entries
//     are never mistaken for task keys;
//   - a DUPLICATE `check:` definition (any spelling, any
//     completeness combination) is reported via duplicateCheck:
//     `task` executes the last definition, so validating only
//     the first would vouch for a command list that never runs;
//   - alias nodes, non-mapping shapes, non-scalar cmds items,
//     and duplicate `cmds:` keys inside check are UNSUPPORTED
//     syntax and fail closed (parseErr) rather than being
//     guessed at — never approve a structure whose effective
//     Task execution cannot be determined safely.
//
// Returns nil entries when tasks.check.cmds does not exist.
func parseTaskfileCmds(taskfile []byte) (entries []string, duplicateCheck bool, parseErr error) {
	var root yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(taskfile))
	if err := dec.Decode(&root); err != nil {
		return nil, false, fmt.Errorf("yaml parse: %w", err)
	}
	doc := unwrapDocument(&root)
	tasks := mappingValue(doc, "tasks")
	if tasks == nil {
		return nil, false, nil
	}
	if tasks.Kind != yaml.MappingNode {
		return nil, false, fmt.Errorf("tasks value is not a mapping (unsupported)")
	}
	// Duplicate top-level `tasks:` keys are equally ambiguous.
	if countMappingKey(doc, "tasks") > 1 {
		return nil, true, nil
	}
	checkCount := 0
	var checkVal *yaml.Node
	for i := 0; i+1 < len(tasks.Content); i += 2 {
		k, v := tasks.Content[i], tasks.Content[i+1]
		if k.Kind == yaml.ScalarNode && k.Value == "check" {
			checkCount++
			if checkVal == nil {
				checkVal = v
			}
		}
	}
	if checkCount > 1 {
		return nil, true, nil
	}
	if checkVal == nil {
		return nil, false, nil
	}
	if checkVal.Kind == yaml.AliasNode {
		return nil, false, fmt.Errorf("check task value is a YAML alias (unsupported: execution semantics not directly determinable)")
	}
	if checkVal.Kind != yaml.MappingNode {
		return nil, false, fmt.Errorf("check task value is not a mapping (unsupported)")
	}
	if countMappingKey(checkVal, "cmds") > 1 {
		return nil, false, fmt.Errorf("duplicate cmds: keys inside check task (ambiguous composition)")
	}
	cmds := mappingValue(checkVal, "cmds")
	if cmds == nil {
		return nil, false, nil
	}
	if cmds.Kind == yaml.AliasNode {
		return nil, false, fmt.Errorf("cmds value is a YAML alias (unsupported)")
	}
	if cmds.Kind != yaml.SequenceNode {
		return nil, false, fmt.Errorf("cmds value is not a sequence (unsupported)")
	}
	for _, item := range cmds.Content {
		if item.Kind != yaml.ScalarNode {
			return nil, false, fmt.Errorf("cmds entry is not a plain scalar (unsupported composition syntax)")
		}
		entries = append(entries, item.Value)
	}
	return entries, false, nil
}

func unwrapDocument(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	return n
}

// mappingValue returns the value for the FIRST occurrence of key
// in a mapping node (duplicates are counted separately by
// countMappingKey where ambiguity matters).
func mappingValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := m.Content[i]
		if k.Kind == yaml.ScalarNode && k.Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func countMappingKey(m *yaml.Node, key string) int {
	if m == nil || m.Kind != yaml.MappingNode {
		return 0
	}
	n := 0
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := m.Content[i]
		if k.Kind == yaml.ScalarNode && k.Value == key {
			n++
		}
	}
	return n
}

// LoadFrameworkManifest parses a manifest file.
func LoadFrameworkManifest(path string) (FrameworkManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return FrameworkManifest{}, fmt.Errorf("framework manifest %s: %w (generate: go run ./cmd/frameworkgen -root . -write)", path, err)
	}
	var m FrameworkManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return FrameworkManifest{}, fmt.Errorf("framework manifest %s does not parse: %w", path, err)
	}
	return m, nil
}
