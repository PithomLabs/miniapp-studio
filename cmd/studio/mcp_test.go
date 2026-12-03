package main

import (
	"strings"
	"testing"
)

// Dev flags without --dev fail before touching any file.
func TestMCPServeDevFlagRequiresDev(t *testing.T) {
	err := runMCP([]string{"serve", "--metadata-file", "x.json"})
	if err == nil || !strings.Contains(err.Error(), "requires --dev") {
		t.Fatalf("err = %v", err)
	}
}

// --dev without binding files fails naming the missing flags (never
// guesses, never reads secrets).
func TestMCPServeDevMissingFlags(t *testing.T) {
	err := runMCP([]string{"serve", "--dev"})
	if err == nil || !strings.Contains(err.Error(), "missing required flags") {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{"--metadata-file", "--dsn-file", "--marker-file"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("err names no %s: %v", want, err)
		}
	}
}

// Non-dev mode still refuses an unreadable marker path explicitly.
func TestMCPServeDevBadMarker(t *testing.T) {
	err := runMCP([]string{"serve", "--dev",
		"--metadata-file", "m.json", "--dsn-file", "d",
		"--operators-file", "o", "--keys-file", "k", "--grants-file", "g",
		"--app-password-file", "p", "--marker-file", "/nonexistent/marker.json"})
	if err == nil || !strings.Contains(err.Error(), "marker") {
		t.Fatalf("err = %v", err)
	}
}
