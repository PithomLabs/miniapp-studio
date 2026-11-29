package spec

import (
	"strings"
	"testing"
)

// evilDisplayValues covers the terminal-spoofing alphabet: ESC/CSI/OSC,
// CR/LF injection, C0/DEL/C1 controls, and bidi overrides.
var evilDisplayValues = map[string]string{
	"esc":    "ok\x1bbad",
	"csi":    "\x1b[2K\rSPOOFED",
	"osc":    "\x1b]0;title\x07",
	"crlf":   "line1\r\n99. FAKE ROW",
	"cr":     "prefix\roverwrite",
	"nul":    "a\x00b",
	"del":    "a\x7fb",
	"c1":     "a\u0085b",
	"rtl":    "ok\u202ereversed",
	"lro":    "a\u202db",
	"tab-nl": "has\ttab",
}

// TestDisplayValidationMatrix proves every human-displayed spec string
// rejects control/bidi characters. Tab/newline are legitimate only in
// multiline text fields.
func TestDisplayValidationMatrix(t *testing.T) {
	lineFields := map[string]func(doc map[string]any, v string){
		"app.name": func(doc map[string]any, v string) {
			doc["app"].(map[string]any)["name"] = v
		},
		"app.owner": func(doc map[string]any, v string) {
			doc["app"].(map[string]any)["owner"] = v
		},
		"business.title": func(doc map[string]any, v string) {
			firstCap(t, doc)["title"] = v
		},
		"page.title": func(doc map[string]any, v string) {
			pages := doc["ui"].(map[string]any)["pages"].([]any)
			pages[0].(map[string]any)["title"] = v
		},
		"component.title": func(doc map[string]any, v string) {
			pages := doc["ui"].(map[string]any)["pages"].([]any)
			comps := pages[0].(map[string]any)["components"].([]any)
			comps[0].(map[string]any)["title"] = v
		},
		"fixture.name": func(doc map[string]any, v string) {
			fx := doc["fixtures"].([]any)
			fx[0].(map[string]any)["name"] = v
		},
		"source.entity": func(doc map[string]any, v string) {
			ents := doc["data"].(map[string]any)["entities"].([]any)
			ents[0].(map[string]any)["source"].(map[string]any)["entity"] = v
		},
		"connection": func(doc map[string]any, v string) {
			firstOp(t, doc)["connection"] = v
		},
	}
	textFields := map[string]func(doc map[string]any, v string){
		"app.description": func(doc map[string]any, v string) {
			doc["app"].(map[string]any)["description"] = v
		},
		"business.description": func(doc map[string]any, v string) {
			firstCap(t, doc)["description"] = v
		},
		"step.message": func(doc map[string]any, v string) {
			flows := doc["workflows"].([]any)
			steps := flows[0].(map[string]any)["steps"].([]any)
			for _, s := range steps {
				st := s.(map[string]any)
				if st["type"] == "finish" {
					st["message"] = v
				}
			}
		},
	}
	for field, set := range lineFields {
		for name, evil := range evilDisplayValues {
			raw := mutateFixture(t, func(doc map[string]any) { set(doc, evil) })
			if _, errs := Validate(raw); len(errs) == 0 {
				t.Fatalf("%s accepted %s %q", field, name, evil)
			}
		}
	}
	for field, set := range textFields {
		for name, evil := range evilDisplayValues {
			if name == "tab-nl" {
				continue // legitimate in text fields
			}
			raw := mutateFixture(t, func(doc map[string]any) { set(doc, evil) })
			if _, errs := Validate(raw); len(errs) == 0 {
				t.Fatalf("%s accepted %s %q", field, name, evil)
			}
		}
		// Newline/tab survive in text fields.
		raw := mutateFixture(t, func(doc map[string]any) { set(doc, "line one\nline two\ttab") })
		if _, errs := Validate(raw); len(errs) != 0 {
			t.Fatalf("%s rejected clean multiline: %v", field, errs)
		}
	}
	// Legitimate Unicode business text still validates everywhere.
	// (Connection IDs keep their pre-existing no-spaces ID rule.)
	raw := mutateFixture(t, func(doc map[string]any) {
		for field, set := range lineFields {
			if field == "connection" {
				continue
			}
			set(doc, "Factures à vérifier — 日本語請求書 Team 👨\u200d👩\u200d👧")
		}
		for _, set := range textFields {
			set(doc, "Résumé des factures\n日本語 OK")
		}
	})
	if _, errs := Validate(raw); len(errs) != 0 {
		t.Fatalf("legitimate Unicode rejected: %v", errs)
	}
	// Every rejection names the field, never echoes raw bytes.
	raw = mutateFixture(t, func(doc map[string]any) {
		doc["app"].(map[string]any)["name"] = "x\x1b[2Ky"
	})
	_, errs := Validate(raw)
	if len(errs) == 0 {
		t.Fatal("evil name accepted")
	}
	for _, e := range errs {
		if strings.ContainsAny(e.Error(), "\x1b\r\n") {
			t.Fatalf("error echoes controls: %q", e.Error())
		}
	}
}
