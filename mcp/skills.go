package mcp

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

// Skill frontmatter lives beside SKILL.md as strict JSON (no YAML
// dependency, no hand-rolled subset parser). WU-SKL owns the format
// spec and may extend this file; the loader stays strict either way.
type skillMeta struct {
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
}

// Skill is one catalog entry: metadata plus content digest. The body
// ships on get only; list carries metadata.
type Skill struct {
	Meta    skillMeta
	Digest  string
	Content string `json:"-"`
}

// rxSkillName admits v2.2 §7.4 dotted names (intent.extract)
// alongside dashed names. Dots separate alnum-led segments,
// so "..", leading/trailing dots, and traversal shapes can
// never match; the 64-byte cap is enforced in load().
var rxSkillName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// validSkillName gates catalog membership: shape plus the
// 64-byte cap (the regex alone is unbounded).
func validSkillName(name string) bool {
	return len(name) <= 64 && rxSkillName.MatchString(name)
}

var rxSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// rxFrameworkMin accepts only the frozen mcp-framework/1 line. Skills
// demanding a newer framework are refused at load, matching lint.
var rxFrameworkMin = regexp.MustCompile(`^mcp-framework/1(\..*)?$`)

// maxSkillFileBytes bounds catalog reads. Skills are short instruction
// artifacts; anything larger is refused, not truncated.
const maxSkillFileBytes = 256 << 10

// Catalog is a read-only, allowlisted skill registry rooted at one
// directory. Each immediate subdirectory named by rxSkillName holding
// skill.json + SKILL.md is one skill; anything else is ignored.
// Unknown names and traversal attempts produce identical not-found
// errors: the catalog is an allowlist, not a filesystem browser.
type Catalog struct {
	root string
}

// NewCatalog opens the catalog at root. An empty root or a missing
// directory means no approved skills are registered: list is empty
// and every get is not-found (fail closed, still servable).
func NewCatalog(root string) *Catalog {
	return &Catalog{root: root}
}

// List returns all registered skills' metadata, sorted by name.
func (c *Catalog) List() ([]Skill, error) {
	if c.root == "" {
		return []Skill{}, nil
	}
	entries, err := os.ReadDir(c.root)
	if err != nil {
		if os.IsNotExist(err) {
			return []Skill{}, nil
		}
		return nil, fmt.Errorf("mcp: skills: %v", err)
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() || !validSkillName(e.Name()) {
			continue
		}
		s, err := c.load(e.Name())
		if err != nil {
			return nil, err
		}
		if s.Meta.Name != e.Name() {
			return nil, fmt.Errorf("mcp: skills: manifest name %q does not match directory %q", s.Meta.Name, e.Name())
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Meta.Name < out[j].Meta.Name })
	return out, nil
}

// Get returns one skill by exact name, content included.
func (c *Catalog) Get(name string) (*Skill, error) {
	if !validSkillName(name) {
		return nil, fmt.Errorf("mcp: skill not found")
	}
	s, err := c.load(name)
	if err != nil {
		return nil, fmt.Errorf("mcp: skill not found")
	}
	if s.Meta.Name != name {
		return nil, fmt.Errorf("mcp: skill not found")
	}
	return s, nil
}

func (c *Catalog) load(name string) (*Skill, error) {
	dir := filepath.Join(c.root, name)
	metaRaw, err := readBounded(filepath.Join(dir, "skill.json"))
	if err != nil {
		return nil, err
	}
	var meta skillMeta
	dec := json.NewDecoder(bytes.NewReader(metaRaw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return nil, fmt.Errorf("mcp: skills: invalid manifest")
	}
	if meta.Name == "" || meta.Version == "" || meta.Description == "" {
		return nil, fmt.Errorf("mcp: skills: invalid manifest")
	}
	if !rxSemver.MatchString(meta.Version) {
		return nil, fmt.Errorf("mcp: skills: version not semver")
	}
	if meta.FrameworkMin != "" && !rxFrameworkMin.MatchString(meta.FrameworkMin) {
		return nil, fmt.Errorf("mcp: skills: framework_min incompatible with %s", FrameworkContractVersion)
	}
	// v3 contract metadata is optional, but when present it must be
	// truthful: an agent reads these fields to choose capabilities.
	if meta.APIV3 != "" && meta.APIV3 != "v3" {
		return nil, fmt.Errorf("mcp: skills: api_v3 %q is not the v3 line", meta.APIV3)
	}
	for _, c := range meta.Classes {
		switch c {
		case "A", "B", "C", "D":
		default:
			return nil, fmt.Errorf("mcp: skills: unknown class %q", c)
		}
	}
	for _, list := range []struct {
		what string
		vals []string
	}{{"capability", meta.Capabilities}, {"validator", meta.Validators}} {
		seen := map[string]bool{}
		for _, v := range list.vals {
			if v == "" || seen[v] {
				return nil, fmt.Errorf("mcp: skills: %s entry %q is empty or duplicated", list.what, v)
			}
			seen[v] = true
		}
	}
	if meta.BudgetMinor < 0 || meta.TimeLimitS < 0 {
		return nil, fmt.Errorf("mcp: skills: negative budget or time limit")
	}
	if meta.Placement != "" && strings.ContainsAny(meta.Placement, " \t\n") {
		return nil, fmt.Errorf("mcp: skills: malformed placement")
	}
	if meta.Trust != "" && strings.ContainsAny(meta.Trust, " \t\n") {
		return nil, fmt.Errorf("mcp: skills: malformed trust")
	}
	body, err := readBounded(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(meta.Name + "\x00" + meta.Version + "\x00" + string(metaRaw) + "\x00" + string(body)))
	return &Skill{Meta: meta, Digest: "sha256:" + hex.EncodeToString(sum[:]), Content: string(body)}, nil
}

func readBounded(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("mcp: skills: unreadable")
	}
	if len(raw) > maxSkillFileBytes {
		return nil, fmt.Errorf("mcp: skills: oversize")
	}
	return raw, nil
}
