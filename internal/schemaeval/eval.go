// Package schemaeval is a minimal JSON Schema draft-2020-12 subset
// evaluator for TESTS ONLY: type, properties, required, items,
// additionalProperties, enum, minItems. It proves generated-schema
// consistency — it must never gate production (spec.Validate and
// geninput.Validate are the authorities).
package schemaeval

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type schemaEval struct {
	defs map[string]any
	errs []string
}

func Eval(t *testing.T, doc []byte, schemaDoc map[string]any) []string {
	t.Helper()
	var v any
	if err := json.Unmarshal(doc, &v); err != nil {
		t.Fatalf("bad doc: %v", err)
	}
	defs, _ := schemaDoc["$defs"].(map[string]any)
	ev := &schemaEval{defs: defs}
	ev.node(v, schemaDoc, "$")
	return ev.errs
}

func (e *schemaEval) node(v any, sch map[string]any, path string) {
	if ref, ok := sch["$ref"].(string); ok {
		const pfx = "#/$defs/"
		if !strings.HasPrefix(ref, pfx) {
			e.errs = append(e.errs, path+": bad $ref "+ref)
			return
		}
		target, ok := e.defs[strings.TrimPrefix(ref, pfx)].(map[string]any)
		if !ok {
			e.errs = append(e.errs, path+": missing def "+ref)
			return
		}
		e.node(v, target, path)
		return
	}
	typ, _ := sch["type"].(string)
	switch typ {
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			e.errs = append(e.errs, fmt.Sprintf("%s: want object, got %T", path, v))
			return
		}
		if req, ok := sch["required"].([]any); ok {
			for _, r := range req {
				if name, ok := r.(string); ok {
					if _, ok := obj[name]; !ok {
						e.errs = append(e.errs, path+"."+name+": required")
					}
				}
			}
		}
		props, _ := sch["properties"].(map[string]any)
		additional := sch["additionalProperties"]
		for k, val := range obj {
			sub, ok := props[k].(map[string]any)
			if !ok {
				switch a := additional.(type) {
				case bool:
					if !a {
						e.errs = append(e.errs, path+"."+k+": unknown field")
					}
				case map[string]any:
					e.node(val, a, path+"."+k)
				default:
					e.errs = append(e.errs, path+"."+k+": unknown field")
				}
				continue
			}
			e.node(val, sub, path+"."+k)
		}
	case "array":
		arr, ok := v.([]any)
		if !ok {
			e.errs = append(e.errs, fmt.Sprintf("%s: want array, got %T", path, v))
			return
		}
		if m, ok := sch["minItems"].(float64); ok && len(arr) < int(m) {
			e.errs = append(e.errs, fmt.Sprintf("%s: minItems %d", path, int(m)))
		}
		if items, ok := sch["items"].(map[string]any); ok {
			for i, item := range arr {
				e.node(item, items, fmt.Sprintf("%s[%d]", path, i))
			}
		}
	case "string":
		s, ok := v.(string)
		if !ok {
			e.errs = append(e.errs, fmt.Sprintf("%s: want string, got %T", path, v))
			return
		}
		e.checkEnum(sch, path, s)
	case "integer":
		f, ok := v.(float64)
		if !ok || f != float64(int(f)) {
			e.errs = append(e.errs, fmt.Sprintf("%s: want integer, got %v", path, v))
			return
		}
		e.checkEnum(sch, path, f)
	case "number":
		if _, ok := v.(float64); !ok {
			e.errs = append(e.errs, fmt.Sprintf("%s: want number, got %T", path, v))
			return
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			e.errs = append(e.errs, fmt.Sprintf("%s: want boolean, got %T", path, v))
			return
		}
	case "":
		// Empty schema (dynamic maps, `any`): anything goes.
	default:
		e.errs = append(e.errs, path+": evaluator lacks type "+typ)
	}
}

func (e *schemaEval) checkEnum(sch map[string]any, path string, v any) {
	ev, ok := sch["enum"].([]any)
	if !ok {
		return
	}
	for _, c := range ev {
		if fmt.Sprintf("%v|%T", c, c) == fmt.Sprintf("%v|%T", v, v) {
			return
		}
	}
	e.errs = append(e.errs, fmt.Sprintf("%s: %v not in enum", path, v))
}
