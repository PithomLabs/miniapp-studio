package main

import (
	"testing"

	"golang.org/x/mod/semver"
)

func TestSemver(t *testing.T) {
	if !semver.IsValid("v1.2.3") || semver.Major("v1.2.3") != "v1" {
		t.Fatal("semver broken")
	}
}
