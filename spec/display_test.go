package spec

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestDisplayOK(t *testing.T) {
	clean := []string{
		"Invoice Review Desk",
		"Factures à vérifier — 日本語請求書",
		"review-1_team.x",
		"Team 👨\u200d👩\u200d👧 leadership", // ZWJ emoji preserved
		"tab\there",
		"line one\nline two",
	}
	for _, s := range clean {
		if !DisplayOK(s, true) {
			t.Errorf("text %q rejected", s)
		}
	}
	for _, s := range clean[:4] {
		if !DisplayOK(s, false) {
			t.Errorf("line %q rejected", s)
		}
	}
	if DisplayOK("line one\nline two", false) {
		t.Error("newline accepted in line mode")
	}
	evil := map[string]string{
		"esc":      "a\x1bb",
		"csi":      "\x1b[31mRED",
		"osc":      "\x1b]0;title\x07",
		"cr":       "a\rb",
		"crlf":     "a\r\nb",
		"nul":      "a\x00b",
		"del":      "a\x7fb",
		"c1":       "a\x85b", // NEL
		"rtl":      "a\u202eb",
		"lro":      "a\u202db",
		"isolate":  "a\u2066b",
		"arabicLM": "a\u061cb",
	}
	for name, s := range evil {
		if DisplayOK(s, true) {
			t.Errorf("text accepted %s %q", name, s)
		}
		if DisplayOK(s, false) {
			t.Errorf("line accepted %s %q", name, s)
		}
	}
}

func TestSanitize(t *testing.T) {
	if got := SanitizeLine("plain text 123"); got != "plain text 123" {
		t.Fatalf("clean line altered: %q", got)
	}
	got := SanitizeLine("a\x1b[31mR\r\nb\x7f\u202ec")
	for i := 0; i < len(got); {
		r, w := utf8.DecodeRuneInString(got[i:])
		if r != unicode.ReplacementChar && badRune(r, w, false) {
			t.Fatalf("unsafe rune %U survives: %q", r, got)
		}
		i += w
	}
	if DisplayOK("a\u0085b", true) || DisplayOK("a\u0085b", false) {
		t.Fatal("C1 NEL accepted")
	}
	if strings.ContainsAny(got, "\r\n\x1b\x7f") {
		t.Fatalf("controls survive: %q", got)
	}
	text := SanitizeText("l1\nl2\ttab\x1bX\rend\u202e")
	if !strings.Contains(text, "l1\nl2\ttab") {
		t.Fatalf("newline/tab lost: %q", text)
	}
	if strings.ContainsAny(text, "\r\x1b") || strings.Contains(text, "\u202e") {
		t.Fatalf("controls survive: %q", text)
	}
}
