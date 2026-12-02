package main

import (
	"strings"
	"testing"
)

func TestWorkloadBindRequiresTenantBinding(t *testing.T) {
	if err := runWorkloadBind(nil); err == nil || !strings.Contains(err.Error(), "--tenant") {
		t.Fatalf("no-args = %v, want usage error", err)
	}
	if err := runWorkloadBind([]string{"--tenant", "t"}); err == nil || !strings.Contains(err.Error(), "--binding") {
		t.Fatalf("no-binding = %v, want usage error", err)
	}
}
