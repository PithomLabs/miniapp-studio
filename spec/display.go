package spec

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Display-string safety (P1-1). Agent-controlled spec strings reach
// owner-facing terminal output (review card, wizard, ceremony,
// diagnostics). Two boundaries, both required:
//
//  1. Validation rejects control/bidi characters in display fields
//     (see validator.checkDisplay).
//  2. Rendering sanitizes every interpolated value (below), so an
//     unexpected source — forged receipt, corrupt file, future
//     field — can never emit raw terminal control sequences.
//
// Legitimate text is preserved: printable Unicode (including CJK,
// accents, emoji with ZWJ) passes untouched. Only layout-meaningful
// code points are refused: C0/C1 controls, DEL, and bidirectional
// overrides, which can reorder, overwrite, or fake display lines.

// bidiControls reorder displayed text and spoof line meaning.
func isBidi(r rune) bool {
	switch {
	case r == 0x061C:
		return true
	case r == 0x200E || r == 0x200F:
		return true
	case r >= 0x202A && r <= 0x202E:
		return true
	case r >= 0x2066 && r <= 0x2069:
		return true
	}
	return false
}

// badRune reports whether r is unsafe in display text. Newline and
// tab are layout-significant only in single-line contexts. width is
// the decoded width: a replacement char from a decoding error (width
// 1) is unsafe, while a literal U+FFFD (width 3) is ordinary text.
func badRune(r rune, width int, allowNewline bool) bool {
	if r == '\n' || r == '\t' {
		return !allowNewline
	}
	if r == unicode.ReplacementChar {
		return width <= 1
	}
	if !utf8.ValidRune(r) {
		return true
	}
	return unicode.Is(unicode.Cc, r) || isBidi(r)
}

// DisplayOK reports whether s is safe to render: single-line when
// allowNewline is false, short multiline text otherwise.
func DisplayOK(s string, allowNewline bool) bool {
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if badRune(r, w, allowNewline) {
			return false
		}
		i += w
	}
	return true
}

// SanitizeLine renders s safe for single-line display: every unsafe
// rune (including newline) becomes U+FFFD. Already-valid strings pass
// through byte-identical.
func SanitizeLine(s string) string {
	if DisplayOK(s, false) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if badRune(r, w, false) {
			b.WriteRune(unicode.ReplacementChar)
		} else {
			b.WriteRune(r)
		}
		i += w
	}
	return b.String()
}

// SanitizeText renders s safe for multiline display: newline and tab
// survive, everything else unsafe becomes U+FFFD.
func SanitizeText(s string) string {
	if DisplayOK(s, true) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if badRune(r, w, true) {
			b.WriteRune(unicode.ReplacementChar)
		} else {
			b.WriteRune(r)
		}
		i += w
	}
	return b.String()
}
