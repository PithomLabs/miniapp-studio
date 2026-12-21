package mcp

import (
	"reflect"
	"testing"
)

func TestSupportedClasses(t *testing.T) {
	want := []string{"A", "B", "C", "D"}
	if got := SupportedClasses(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SupportedClasses = %v, want %v", got, want)
	}
	got := SupportedClasses()
	got[0] = "Z"
	if SupportedClasses()[0] != "A" {
		t.Fatal("SupportedClasses leaks its backing slice")
	}
}
