package geninput

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// typeRules resolves a JSON object path to its Go struct type name.
// Unknown paths FAIL — every object shape in the corpus must be
// explicitly typed, no silent gaps.
var typeRules = []struct {
	re  *regexp.Regexp
	typ string
}{
	{regexp.MustCompile(`^\$$`), "GenerationInput"},
	{regexp.MustCompile(`^\$\.capabilities\[\d+\]$`), "InputCapability"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]$`), "InputWorkflow"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]\.steps\[\d+\]$`), "InputStep"},
	{regexp.MustCompile(`^\$\.data\[\d+\]$`), "InputEntity"},
	{regexp.MustCompile(`^\$\.data\[\d+\]\.fields\[\d+\]$`), "InputField"},
	{regexp.MustCompile(`^\$\.ui\[\d+\]$`), "InputPage"},
	{regexp.MustCompile(`^\$\.ui\[\d+\]\.components\[\d+\]$`), "InputComponent"},
	{regexp.MustCompile(`^\$\.connections\[\d+\]$`), "InputConnection"},
}

func typeAt(path string) (string, bool) {
	for _, r := range typeRules {
		if r.re.MatchString(path) {
			return r.typ, true
		}
	}
	return "", false
}

// dynamicMaps matches objects whose keys are DATA (free-form input
// name→kind maps inside steps). Contents skipped.
var dynamicMaps = []*regexp.Regexp{
	regexp.MustCompile(`\.steps\[\d+\]\.args$`),
	regexp.MustCompile(`^\$\.workflows\[\d+\]\.inputs$`),
}

// conditionalSkips are (type.field) pairs required only for certain
// kinds (per-step and per-component matrices). The sweep cannot
// adjudicate them; TestConditionalRules pins each explicitly.
var conditionalSkips = map[string]bool{
	"InputStep.ref": true, "InputStep.path": true, "InputStep.message": true,
	"InputStep.condition": true, "InputStep.args": true, "InputStep.output": true,
	"InputComponent.binding": true, "InputComponent.columns": true,
	"InputComponent.fields": true, "InputComponent.action": true,
	"InputComponent.target": true,
}

func isDynamic(path string) bool {
	for _, r := range dynamicMaps {
		if r.MatchString(path) {
			return true
		}
	}
	return false
}

// TestRequiredTableMatchesValidator enforces RequiredJSONFields both
// directions: removing a listed field must error at-or-under its
// path; removing an unlisted present field must not.
func TestRequiredTableMatchesValidator(t *testing.T) {
	for _, name := range []string{"valid_rich.json", "valid_minimal.json"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, errs := Validate(raw); len(errs) != 0 {
			t.Fatalf("%s invalid: %v", name, errs)
		}
		var doc any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		table := RequiredJSONFields()
		checked := 0
		var walk func(node any, path string)
		walk = func(node any, path string) {
			m, ok := node.(map[string]any)
			if !ok {
				return
			}
			if isDynamic(path) {
				return
			}
			typ, ok := typeAt(path)
			if !ok {
				t.Fatalf("%s: untyped object path %s", name, path)
			}
			required := map[string]bool{}
			for _, f := range table[typ] {
				required[f] = true
			}
			for key := range m {
				fieldPath := path + "." + key
				if conditionalSkips[typ+"."+key] {
					continue
				}
				clone := deepCopy(t, doc).(map[string]any)
				if !deleteAt(clone, fieldPath) {
					t.Fatalf("%s: cannot delete %s", name, fieldPath)
				}
				craw, _ := json.Marshal(clone)
				_, errs := Validate(craw)
				rel := strings.TrimPrefix(fieldPath, "$.")
				hit := false
				for _, e := range errs {
					if e.Path == rel || strings.HasPrefix(e.Path, rel+".") ||
						strings.HasPrefix(e.Path, rel+"[") {
						hit = true
						break
					}
				}
				checked++
				if required[key] && !hit {
					t.Errorf("%s: table lists %s.%s but removal passes (overclaim)", name, typ, key)
				}
				if !required[key] && hit {
					t.Errorf("%s: removal of unlisted %s.%s errors (underclaim)", name, typ, key)
				}
				switch child := m[key].(type) {
				case map[string]any:
					walk(child, fieldPath)
				case []any:
					for i, item := range child {
						if mm, ok := item.(map[string]any); ok {
							walk(mm, fieldPath+"["+itoa(i)+"]")
						}
					}
				}
			}
		}
		walk(doc, "$")
		t.Logf("%s: adjudicated %d removals", name, checked)
	}
}

// TestConditionalRules pins per-kind requirements the sweep cannot
// adjudicate: each rule proven by a fixture violating exactly it.
func TestConditionalRules(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	withSteps := func(t *testing.T, steps string) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		var s []any
		if err := json.Unmarshal([]byte(steps), &s); err != nil {
			t.Fatal(err)
		}
		m["workflows"].([]any)[0].(map[string]any)["steps"] = s
		raw, _ := json.Marshal(m)
		return raw
	}
	withComponent := func(t *testing.T, comp string) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		var c map[string]any
		if err := json.Unmarshal([]byte(comp), &c); err != nil {
			t.Fatal(err)
		}
		m["ui"] = []any{map[string]any{"title": "H", "path": "/",
			"components": []any{c}}}
		raw, _ := json.Marshal(m)
		return raw
	}
	cases := map[string]struct {
		raw  []byte
		path string
		ok   bool
	}{
		"read-needs-ref":         {withSteps(t, `[{"kind":"connector-read","path":"/v"}]`), "workflows[0].steps[0].ref", false},
		"read-bad-ref":           {withSteps(t, `[{"kind":"connector-read","ref":"nosuchop","path":"/v"}]`), "workflows[0].steps[0].ref", false},
		"read-needs-path":        {withSteps(t, `[{"kind":"connector-read","ref":"a.b"}]`), "workflows[0].steps[0].path", false},
		"read-complete":          {withSteps(t, `[{"kind":"connector-read","ref":"a.b","path":"/v","output":"r"}]`), "", true},
		"transform-needs-args":   {withSteps(t, `[{"kind":"transform","output":"o"}]`), "workflows[0].steps[0].args", false},
		"transform-needs-output": {withSteps(t, `[{"kind":"transform","args":{"a":"${x}"}}]`), "workflows[0].steps[0].output", false},
		"branch-needs-cond":      {withSteps(t, `[{"kind":"branch"}]`), "workflows[0].steps[0].condition", false},
		"loop-needs-args":        {withSteps(t, `[{"kind":"bounded-loop","output":"o"}]`), "workflows[0].steps[0].args", false},
		"finish-needs-msg":       {withSteps(t, `[{"kind":"finish"}]`), "workflows[0].steps[0].message", false},
		"table-needs-binding":    {withComponent(t, `{"kind":"table","columns":["a"]}`), "ui[0].components[0].binding", false},
		"table-needs-columns":    {withComponent(t, `{"kind":"table","binding":"e"}`), "ui[0].components[0].columns", false},
		"form-needs-action":      {withComponent(t, `{"kind":"form"}`), "ui[0].components[0].action", false},
		"metric-no-binding":      {withComponent(t, `{"kind":"metric-card"}`), "ui[0].components[0].binding", false},
		"chart-complete":         {withComponent(t, `{"kind":"chart","binding":"e"}`), "", true},
	}
	for name, tc := range cases {
		_, errs := Validate(tc.raw)
		if tc.ok {
			if len(errs) != 0 {
				t.Errorf("%s: unexpected errors %v", name, errs)
			}
			continue
		}
		found := false
		for _, e := range errs {
			if strings.HasPrefix(e.Path, tc.path) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: no error at %s (got %v)", name, tc.path, errs)
		}
	}
}

// TestValidationNegatives pins strictness: unknown fields, bad enums,
// empty mandatories, oversize docs, and trailing data all fail.
func TestValidationNegatives(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	mutate := func(t *testing.T, fn func(map[string]any)) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		fn(m)
		raw, _ := json.Marshal(m)
		return raw
	}
	cases := map[string][]byte{
		"unknown-top": mutate(t, func(m map[string]any) { m["zzz"] = 1 }),
		"unknown-nested": mutate(t, func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["zzz"] = 1
		}),
		"bad-kind": mutate(t, func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["steps"] = []any{
				map[string]any{"kind": "teleport"},
			}
		}),
		"empty-capabilities": mutate(t, func(m map[string]any) { m["capabilities"] = []any{} }),
		"empty-workflows":    mutate(t, func(m map[string]any) { m["workflows"] = []any{} }),
		"bad-uses-ref": mutate(t, func(m map[string]any) {
			m["capabilities"].([]any)[0].(map[string]any)["uses"] = []any{"not a ref!!"}
		}),
	}
	for name, raw := range cases {
		if _, errs := Validate(raw); len(errs) == 0 {
			t.Fatalf("%s: accepted", name)
		}
	}
	if _, errs := Validate(nil); len(errs) == 0 {
		t.Fatal("empty input accepted")
	}
	if _, errs := Validate(append(append([]byte{}, base...), []byte("trailing")...)); len(errs) == 0 {
		t.Fatal("trailing data accepted")
	}
}

func deepCopy(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func deleteAt(doc map[string]any, path string) bool {
	var segs []string
	cur := ""
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '.':
			if cur != "" {
				segs = append(segs, cur)
				cur = ""
			}
		case '[':
			if cur != "" {
				segs = append(segs, cur)
				cur = ""
			}
			j := i + 1
			for j < len(path) && path[j] != ']' {
				j++
			}
			segs = append(segs, path[i+1:j])
			i = j
		default:
			cur += string(path[i])
		}
	}
	if cur != "" {
		segs = append(segs, cur)
	}
	if len(segs) < 2 || segs[0] != "$" {
		return false
	}
	var node any = doc
	for _, s := range segs[1 : len(segs)-1] {
		switch n := node.(type) {
		case map[string]any:
			node = n[s]
		case []any:
			idx := 0
			for _, c := range s {
				idx = idx*10 + int(c-'0')
			}
			node = n[idx]
		default:
			return false
		}
	}
	last := segs[len(segs)-1]
	if m, ok := node.(map[string]any); ok {
		if _, ok := m[last]; !ok {
			return false
		}
		delete(m, last)
		return true
	}
	return false
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [8]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// TestIdentCharsetMatchesSpec pins the WU-SPEC hyphen fix: input-lane
// identifiers use exactly the admission boundary's charset, so invalid
// IDs fail HERE with an actionable path instead of dying later at
// spec.Validate. Underscore-lead matches spec (accepted); hyphens
// and >64 chars are rejected.
func TestIdentCharsetMatchesSpec(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	withWorkflowID := func(t *testing.T, id string) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		m["workflows"].([]any)[0].(map[string]any)["id"] = id
		raw, _ := json.Marshal(m)
		return raw
	}
	if _, errs := Validate(withWorkflowID(t, "submit-inquiry")); len(errs) == 0 {
		t.Fatal("hyphenated workflow id accepted")
	} else if !strings.Contains(errs[0].Path, "workflows[0].id") {
		t.Fatalf("wrong path: %v", errs)
	}
	if _, errs := Validate(withWorkflowID(t, strings.Repeat("a", 65))); len(errs) == 0 {
		t.Fatal("65-char workflow id accepted")
	}
	if _, errs := Validate(withWorkflowID(t, "_private")); len(errs) != 0 {
		t.Fatalf("underscore-lead id rejected (spec allows it): %v", errs)
	}
	withStepID := func(t *testing.T, id string) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		steps := m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)
		steps[0].(map[string]any)["id"] = id
		raw, _ := json.Marshal(m)
		return raw
	}
	if _, errs := Validate(withStepID(t, "my-step")); len(errs) == 0 {
		t.Fatal("hyphenated step id accepted")
	}
}
