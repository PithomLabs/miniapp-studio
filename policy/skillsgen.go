package policy

// G3-02 Skill generation: skills/catalog content is hand-authored
// intent (procedure prose, inputs/outputs/stops), but the framework
// bindings every skill cites — canonical EX policy IDs from the
// registry, registry/catalog digests, and the SKILL.md content
// digest — are GENERATED from canonical sources
// (policy/exregistry.json, policy/catalog.json). Hand-maintained
// copies of those bindings would be a second source of truth;
// generation + drift check (task skills:check) make divergence a
// CI failure. Skills remain guidance only — never an authorization
// boundary (the bindings they cite are enforced in admit/runtime,
// not by the Skill text).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	skillsBlockStart = "<!-- generated:framework-bindings:start -->"
	skillsBlockEnd   = "<!-- generated:framework-bindings:end -->"
)

// PoliciesForSkill returns registry records (in ID order) whose
// skill_refs include skill.
func PoliciesForSkill(reg EXRegistry, skill string) []EXRecord {
	var out []EXRecord
	for _, p := range reg.Policies {
		for _, s := range p.SkillRefs {
			if s == skill {
				out = append(out, p)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// RenderBindingsBlock renders the generated SKILL.md block for one
// skill: its canonical EX bindings with severity/guarantee and
// remediation pointers.
func RenderBindingsBlock(reg EXRegistry, skill string) string {
	var b strings.Builder
	b.WriteString(skillsBlockStart + "\n")
	b.WriteString("## Generated framework bindings (do not edit — regenerate with `task skills:gen`)\n\n")
	pols := PoliciesForSkill(reg, skill)
	if len(pols) == 0 {
		b.WriteString("No canonical EX policies cite this skill.\n")
	} else {
		for _, p := range pols {
			fmt.Fprintf(&b, "- **%s** (%s, %s): %s\n", p.ID, p.Severity, p.Guarantee, p.Invariant)
			fmt.Fprintf(&b, "  Remediation: %s\n", p.Remediation)
		}
	}
	b.WriteString(skillsBlockEnd + "\n")
	return b.String()
}

// skillJSONGenerated computes the generated skill.json fields.
func skillJSONGenerated(reg EXRegistry, cat CapabilityCatalog, skill string, skillMD []byte) map[string]any {
	var ids []string
	for _, p := range PoliciesForSkill(reg, skill) {
		ids = append(ids, p.ID)
	}
	if ids == nil {
		ids = []string{}
	}
	sum := sha256.Sum256(skillMD)
	return map[string]any{
		"registry_digest": EXRegistryDigest(),
		"catalog_digest":  CatalogDigest(),
		"policy_ids":      ids,
		"content_sha256":  hex.EncodeToString(sum[:]),
	}
}

// applySkillJSON merges the generated fields into one skill.json
// document deterministically (keys sorted by encoding/json).
func applySkillJSON(raw []byte, generated map[string]any) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	doc["generated"] = generated
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// applySkillBlock inserts or replaces the generated bindings block
// in SKILL.md content.
func applySkillBlock(md []byte, block string) []byte {
	s := string(md)
	if i := strings.Index(s, skillsBlockStart); i >= 0 {
		if j := strings.Index(s[i:], skillsBlockEnd); j >= 0 {
			end := i + j + len(skillsBlockEnd) + 1 // include trailing newline if present
			if end > len(s) {
				end = len(s)
			}
			return []byte(s[:i] + block + s[end:])
		}
	}
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return []byte(s + "\n" + block)
}

// ApplySkillGeneration regenerates every skill under
// <root>/skills/catalog. With write=false it only reports drift
// (one message per drifted file); with write=true it rewrites
// drifted files and reports what changed. Deterministic: same
// canonical inputs always produce identical bytes.
func ApplySkillGeneration(root string, write bool) (changed []string, err error) {
	reg, err := LoadEXRegistry()
	if err != nil {
		return nil, err
	}
	cat, err := LoadCatalog()
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, "skills", "catalog")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skill := e.Name()
		dir := filepath.Join(base, skill)
		mdBytes, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
		if err != nil {
			return nil, fmt.Errorf("skillsgen: %s: %w", skill, err)
		}
		// Content digest binds the hand-authored prose as committed;
		// the generated block itself is part of that prose, so the
		// digest covers the final SKILL.md bytes (stable fixpoint:
		// block depends only on registry, digest computed after).
		block := RenderBindingsBlock(reg, skill)
		newMD := applySkillBlock(mdBytes, block)
		gen := skillJSONGenerated(reg, cat, skill, newMD)
		rawJSON, err := os.ReadFile(filepath.Join(dir, "skill.json"))
		if err != nil {
			return nil, fmt.Errorf("skillsgen: %s: %w", skill, err)
		}
		newJSON, err := applySkillJSON(rawJSON, gen)
		if err != nil {
			return nil, fmt.Errorf("skillsgen: %s: %w", skill, err)
		}
		if !bytes.Equal(newMD, mdBytes) {
			changed = append(changed, filepath.Join(dir, "SKILL.md"))
			if write {
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), newMD, 0o644); err != nil {
					return nil, err
				}
			}
		}
		if !bytes.Equal(newJSON, rawJSON) {
			changed = append(changed, filepath.Join(dir, "skill.json"))
			if write {
				if err := os.WriteFile(filepath.Join(dir, "skill.json"), newJSON, 0o644); err != nil {
					return nil, err
				}
			}
		}
	}
	sort.Strings(changed)
	return changed, nil
}
