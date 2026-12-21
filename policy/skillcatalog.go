package policy

// Skill-catalog metadata reader (PH5-03).
//
// Re-homed from the retired MCP adapter so the framework contract can expose
// the installed skills without an MCP dependency or duplicating metadata by
// hand. The catalog is an allowlist: each immediate subdirectory named by
// validSkillName holding skill.json + SKILL.md is one skill; anything else is
// ignored and traversal shapes can never match. Standard library only.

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
)

// maxSkillFileBytes bounds catalog reads. Skills are short instruction
// artifacts; anything larger is refused, not truncated.
const maxSkillFileBytes = 256 << 10

// SkillMeta is the strict skill manifest (skill.json).
type SkillMeta struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Description  string   `json:"description"`
	Inputs       []string `json:"inputs"`
	Outputs      []string `json:"outputs"`
	Permissions  []string `json:"permissions"`
	Acceptance   []string `json:"acceptance"`
	Risk         string   `json:"risk"`
	Trust        string   `json:"trust"`
	Placement    string   `json:"placement"`
	TaskType     string   `json:"task_type"`
	FrameworkMin string   `json:"framework_min"`
	APIV3        string   `json:"api_v3"`
	Classes      []string `json:"classes"`
	Capabilities []string `json:"capabilities"`
	Validators   []string `json:"validators"`
	BudgetMinor  int64    `json:"budget_minor"`
	TimeLimitS   int64    `json:"time_limit_s"`
	Stops        []string `json:"stops"`
	// Generated is the skillsgen provenance block written by
	// `task skills:gen`; it is descriptive and validated for shape only.
	Generated struct {
		CatalogDigest  string   `json:"catalog_digest"`
		ContentSHA256  string   `json:"content_sha256"`
		PolicyIDs      []string `json:"policy_ids"`
		RegistryDigest string   `json:"registry_digest"`
	} `json:"generated"`
}

// CatalogSkill is one catalog entry: manifest metadata plus content digest.
type CatalogSkill struct {
	Meta    SkillMeta
	Digest  string
	Content string `json:"-"`
}

// SkillCatalog is a read-only catalog rooted at one directory.
type SkillCatalog struct {
	root string
}

// NewSkillCatalog opens the catalog at root. An empty root or a missing
// directory means no approved skills are registered (empty list, no error).
func NewSkillCatalog(root string) *SkillCatalog { return &SkillCatalog{root: root} }

var rxSkillName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// validSkillName gates catalog membership: shape plus the 64-byte cap.
func validSkillName(name string) bool { return len(name) <= 64 && rxSkillName.MatchString(name) }

var (
	rxSkillSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	// rxLegacyFrameworkMin accepts the installed descriptive line. The MCP
	// framework it named is retired; the field stays metadata, never authority.
	rxLegacyFrameworkMin = regexp.MustCompile(`^mcp-framework/1(\..*)?$`)
)

// List returns all registered skills' metadata, sorted by name.
func (c *SkillCatalog) List() ([]CatalogSkill, error) {
	if c.root == "" {
		return []CatalogSkill{}, nil
	}
	entries, err := os.ReadDir(c.root)
	if err != nil {
		if os.IsNotExist(err) {
			return []CatalogSkill{}, nil
		}
		return nil, fmt.Errorf("policy: skills: %v", err)
	}
	var out []CatalogSkill
	for _, e := range entries {
		if !e.IsDir() || !validSkillName(e.Name()) {
			continue
		}
		s, err := c.load(e.Name())
		if err != nil {
			return nil, err
		}
		if s.Meta.Name != e.Name() {
			return nil, fmt.Errorf("policy: skills: manifest name %q does not match directory %q", s.Meta.Name, e.Name())
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Meta.Name < out[j].Meta.Name })
	return out, nil
}

// Get returns one skill by exact name.
func (c *SkillCatalog) Get(name string) (*CatalogSkill, error) {
	if !validSkillName(name) {
		return nil, fmt.Errorf("policy: skill not found")
	}
	s, err := c.load(name)
	if err != nil || s.Meta.Name != name {
		return nil, fmt.Errorf("policy: skill not found")
	}
	return s, nil
}

func (c *SkillCatalog) load(name string) (*CatalogSkill, error) {
	dir := filepath.Join(c.root, name)
	metaRaw, err := readSkillFile(filepath.Join(dir, "skill.json"))
	if err != nil {
		return nil, err
	}
	var meta SkillMeta
	dec := json.NewDecoder(bytes.NewReader(metaRaw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return nil, fmt.Errorf("policy: skills: invalid manifest")
	}
	if meta.Name == "" || meta.Version == "" || meta.Description == "" {
		return nil, fmt.Errorf("policy: skills: invalid manifest")
	}
	if !rxSkillSemver.MatchString(meta.Version) {
		return nil, fmt.Errorf("policy: skills: version not semver")
	}
	if meta.FrameworkMin != "" && !rxLegacyFrameworkMin.MatchString(meta.FrameworkMin) {
		return nil, fmt.Errorf("policy: skills: framework_min %q is not the legacy descriptive line", meta.FrameworkMin)
	}
	if meta.APIV3 != "" && meta.APIV3 != "v3" {
		return nil, fmt.Errorf("policy: skills: api_v3 %q is not the v3 line", meta.APIV3)
	}
	for _, class := range meta.Classes {
		switch class {
		case "A", "B", "C", "D":
		default:
			return nil, fmt.Errorf("policy: skills: unknown class %q", class)
		}
	}
	for _, list := range []struct {
		what string
		vals []string
	}{{"capability", meta.Capabilities}, {"validator", meta.Validators}} {
		seen := map[string]bool{}
		for _, v := range list.vals {
			if v == "" || seen[v] {
				return nil, fmt.Errorf("policy: skills: %s entry %q is empty or duplicated", list.what, v)
			}
			seen[v] = true
		}
	}
	if meta.BudgetMinor < 0 || meta.TimeLimitS < 0 {
		return nil, fmt.Errorf("policy: skills: negative budget or time limit")
	}
	for _, field := range []struct{ what, val string }{
		{"placement", meta.Placement}, {"trust", meta.Trust}, {"risk", meta.Risk}, {"task_type", meta.TaskType},
	} {
		if strings.ContainsAny(field.val, " \t\n") {
			return nil, fmt.Errorf("policy: skills: malformed %s", field.what)
		}
	}
	body, err := readSkillFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(meta.Name + "\x00" + meta.Version + "\x00" + string(metaRaw) + "\x00" + string(body)))
	return &CatalogSkill{Meta: meta, Digest: "sha256:" + hex.EncodeToString(sum[:]), Content: string(body)}, nil
}

func readSkillFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("policy: skills: unreadable")
	}
	if len(raw) > maxSkillFileBytes {
		return nil, fmt.Errorf("policy: skills: oversize")
	}
	return raw, nil
}
