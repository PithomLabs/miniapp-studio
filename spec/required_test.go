package spec

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// typeRules resolves a JSON object path to its Go struct type name.
// Array indices match [*]; dynamic-key maps (step input, fixture
// input/expect/inputs) intentionally resolve to "" (skipped: their
// keys are data, not schema). Unknown paths FAIL the test — every
// object shape in the corpus must be explicitly typed, no silent gaps.
var typeRules = []struct {
	re  *regexp.Regexp
	typ string
}{
	{regexp.MustCompile(`^\$$`), "MiniappSpec"},
	{regexp.MustCompile(`^\$\.app$`), "AppSection"},
	{regexp.MustCompile(`^\$\.data$`), "DataSection"},
	{regexp.MustCompile(`^\$\.data\.entities\[\d+\]$`), "Entity"},
	{regexp.MustCompile(`^\$\.data\.entities\[\d+\]\.fields\[\d+\]$`), "Field"},
	{regexp.MustCompile(`^\$\.data\.entities\[\d+\]\.source$`), "DataSource"},
	{regexp.MustCompile(`^\$\.data\.queries\[\d+\]$`), "Query"},
	{regexp.MustCompile(`^\$\.data\.queries\[\d+\]\.filter\[\d+\]$`), "Filter"},
	{regexp.MustCompile(`^\$\.data\.queries\[\d+\]\.sort\[\d+\]$`), "SortKey"},
	{regexp.MustCompile(`^\$\.data\.queries\[\d+\]\.aggregates\[\d+\]$`), "Aggregate"},
	{regexp.MustCompile(`^\$\.ui$`), "UISection"},
	{regexp.MustCompile(`^\$\.ui\.pages\[\d+\]$`), "Page"},
	{regexp.MustCompile(`^\$\.ui\.pages\[\d+\]\.components\[\d+\]$`), "Component"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]$`), "Workflow"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]\.trigger$`), "Trigger"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]\.inputs\[\d+\]$`), "WorkflowInput"},
	{regexp.MustCompile(`^\$\.workflows\[\d+\]\.steps\[\d+\]$`), "Step"},
	{regexp.MustCompile(`^\$\.capabilities$`), "CapabilitiesSection"},
	{regexp.MustCompile(`^\$\.capabilities\.operations\[\d+\]$`), "CapabilityOp"},
	{regexp.MustCompile(`^\$\.business$`), "BusinessSection"},
	{regexp.MustCompile(`^\$\.business\.capabilities\[\d+\]$`), "BusinessCapability"},
	{regexp.MustCompile(`^\$\.policies$`), "PoliciesSection"},
	{regexp.MustCompile(`^\$\.policies\.confirmation$`), "ConfirmPolicy"},
	{regexp.MustCompile(`^\$\.policies\.roles\[\d+\]$`), "Role"},
	{regexp.MustCompile(`^\$\.policies\.limits$`), "Limits"},
	{regexp.MustCompile(`^\$\.fixtures\[\d+\]$`), "Fixture"},
	{regexp.MustCompile(`^\$\.presentation$`), "PresentationSection"},
	{regexp.MustCompile(`^\$\.metadata$`), "MetadataSection"},
	{regexp.MustCompile(`^\$\.metadata\.provenance$`), "Provenance"},
}

// dynamicMaps matches object paths whose keys are DATA, not schema
// (free-form maps inside fixtures and steps). Contents are skipped:
// requiredness cannot apply to dynamic keys.
var dynamicMaps = []*regexp.Regexp{
	regexp.MustCompile(`^\$\.fixtures\[\d+\]\.(input|expect|inputs)$`),
	regexp.MustCompile(`\.steps\[\d+\]\.input$`),
	regexp.MustCompile(`^\$\.presentation\.tokens$`),
}

func typeAt(path string) (string, bool) {
	for _, r := range dynamicMaps {
		if r.MatchString(path) {
			return "", true
		}
	}
	for _, r := range typeRules {
		if r.re.MatchString(path) {
			return r.typ, true
		}
	}
	return "", false
}

// conditionalSkips are (type.field) pairs whose requiredness depends
// on sibling values (per-step-type and per-component-type matrices).
// The sweep cannot adjudicate them (outcome depends on the instance),
// so they are skipped here and pinned by explicit hand cases in
// TestConditionalRules instead.
var conditionalSkips = map[string]bool{
	"Step.message": true, "Step.input": true, "Step.output": true,
	"Step.maxIterations": true, "Step.condition": true,
	"Step.operation": true, "Step.path": true,
	"Component.action": true, "Component.binding": true,
	"Component.columns": true, "Component.fields": true,
	"Component.target": true,
}

// TestRequiredTableMatchesValidator enforces the table in BOTH
// directions against the richest corpus fixture (all 10 sections,
// all 7 step types): removing a LISTED field must error at-or-under
// its path; removing an UNLISTED present field must produce NO error
// at-or-under its path. Errors elsewhere (dangling refs) are allowed
// in both cases — only the removed path's verdict counts.
func TestRequiredTableMatchesValidator(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "valid_invoice_review.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	table := RequiredJSONFields()
	checked := 0
	var walk func(node any, path string)
	walk = func(node any, path string) {
		switch n := node.(type) {
		case map[string]any:
			typ, ok := typeAt(path)
			if !ok {
				t.Fatalf("untyped object path %s (add a type rule — no silent gaps)", path)
			}
			if typ == "" {
				return // dynamic-key map: contents are data, not schema
			}
			required := map[string]bool{}
			for _, f := range table[typ] {
				required[f] = true
			}
			for key := range n {
				fieldPath := path + "." + key
				if conditionalSkips[typ+"."+key] {
					continue
				}
				clone := deepCopy(t, doc).(map[string]any)
				if !deleteAt(clone, fieldPath) {
					t.Fatalf("cannot delete %s", fieldPath)
				}
				craw, _ := json.Marshal(clone)
				_, errs := Validate(craw)
				// Validator paths are relative ("a.b"), ours rooted ("$.a.b").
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
					t.Errorf("table lists %s.%s but removal passes (overclaim)", typ, key)
				}
				if !required[key] && hit {
					t.Errorf("removal of unlisted %s.%s errors (underclaim)", typ, key)
				}
				// Recurse into the ORIGINAL child (pre-deletion shape).
				switch child := n[key].(type) {
				case map[string]any:
					walk(child, fieldPath)
				case []any:
					for i, item := range child {
						if m, ok := item.(map[string]any); ok {
							walk(m, fieldPath+"["+itoa(i)+"]")
						}
					}
				}
			}
		}
	}
	walk(doc, "$")
	if checked == 0 {
		t.Fatal("sweep checked nothing")
	}
	t.Logf("sweep adjudicated %d field removals", checked)
}

// TestConditionalRules pins per-subtype requirements the table cannot
// express (JSON Schema required[] is unconditional): each rule is
// proven by a fixture that violates exactly it.
func TestConditionalRules(t *testing.T) {
	base := map[string]any{}
	if err := json.Unmarshal([]byte(generateSkeletonForTest(t)), &base); err != nil {
		t.Fatal(err)
	}
	withWorkflows := func(t *testing.T, wfs string) map[string]any {
		t.Helper()
		clone := deepCopy(t, base).(map[string]any)
		var w []any
		if err := json.Unmarshal([]byte(wfs), &w); err != nil {
			t.Fatal(err)
		}
		clone["workflows"] = w
		return clone
	}
	cases := []struct {
		name    string
		doc     map[string]any
		wantErr string // substring of an expected diagnostic path
		wantOK  bool
	}{
		{"finish-needs-message", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"finish"}]}]`), "workflows[0].steps[0].message", false},
		{"finish-with-message", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"finish","message":"done"}]}]`), "", true},
		{"transform-needs-input", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"transform","output":"o"}]}]`), "workflows[0].steps[0].input", false},
		{"transform-needs-output", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"transform","input":{"a":"${input.x}"}}]}]`), "workflows[0].steps[0].output", false},
		{"loop-needs-max", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"bounded-loop","input":{"a":"b"},"output":"o"}]}]`), "workflows[0].steps[0].maxIterations", false},
		{"branch-needs-condition", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"branch"}]}]`), "workflows[0].steps[0].condition", false},
		{"operation-forbidden-on-finish", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"finish","message":"m","operation":"op"}]}]`), "workflows[0].steps[0].operation", false},
		{"path-forbidden-on-transform", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"transform","input":{"a":"b"},"output":"o","path":"/x"}]}]`), "workflows[0].steps[0].path", false},
		{"condition-forbidden-on-finish", withWorkflows(t, `[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"finish","message":"m","condition":"o"}]}]`), "workflows[0].steps[0].condition", false},
	}
	for _, tc := range cases {
		raw, _ := json.Marshal(tc.doc)
		_, errs := Validate(raw)
		if tc.wantOK {
			if len(errs) != 0 {
				t.Errorf("%s: unexpected errors %v", tc.name, errs)
			}
			continue
		}
		found := false
		for _, e := range errs {
			if strings.HasPrefix(e.Path, tc.wantErr) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: no error at %s (got %v)", tc.name, tc.wantErr, errs)
		}
	}
}

// generateSkeletonForTest returns a minimal valid doc WITHOUT importing
// generate (import cycle: generate imports spec).
func generateSkeletonForTest(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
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
	// Split "a.b[0].c" into segments.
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
			var idx int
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
