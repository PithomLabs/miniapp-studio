package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDevAttestVerbsValidateArgs(t *testing.T) {
	var buf bytes.Buffer
	if err := runDevAttestRecord(nil, &buf); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("record without args err = %v", err)
	}
	if err := runDevAttestRevoke([]string{"--tenant", "t"}, &buf); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("revoke without id err = %v", err)
	}
	if err := runDevAttestList(nil, &buf); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("list without tenant err = %v", err)
	}
	if err := runDevAttestRecord([]string{"--tenant", "t", "--provider", "p", "--ref", "r", "--by", "o", "--ttl-hours", "9999"}, &buf); err == nil || !strings.Contains(err.Error(), "ttl-hours") {
		t.Fatalf("over-max TTL err = %v", err)
	}
}
