package main

import "testing"

func TestCrashRestart(t *testing.T) {
	if Stable(21) != 42 {
		t.Fatal("unstable")
	}
}
