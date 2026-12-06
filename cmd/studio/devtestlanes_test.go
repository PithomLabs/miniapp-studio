package main

import (
	"strings"
	"testing"
	"time"
)

func TestLaneRegistryValid(t *testing.T) {
	if err := validateLaneRegistry(time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestLanesSkipPattern(t *testing.T) {
	old := laneRegistry
	defer func() { laneRegistry = old }()
	laneRegistry = []LaneEntry{
		{Pattern: "pkg SlowTest", Lane: LaneExtended},
		{Pattern: "pkg FlakyTest", Lane: LaneQuarantined, Owner: "o",
			Reason: "r", Issue: "i", Evidence: "e", Expiry: "2999-01-01"},
	}
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	p, err := lanesSkipPattern("normal", now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p, "SlowTest") || !strings.Contains(p, "FlakyTest") {
		t.Fatalf("normal skip = %q, want both lanes", p)
	}
	p, err = lanesSkipPattern("extended", now)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(p, "SlowTest") || !strings.Contains(p, "FlakyTest") {
		t.Fatalf("extended skip = %q, want quarantine only", p)
	}
	p, err = lanesSkipPattern("all", now)
	if err != nil || p != "" {
		t.Fatalf("all skip = %q, %v; want empty", p, err)
	}
	if _, err := lanesSkipPattern("bogus", now); err == nil {
		t.Fatal("bogus lane accepted")
	}
}

func TestLaneQuarantineExpiresClosed(t *testing.T) {
	old := laneRegistry
	defer func() { laneRegistry = old }()
	laneRegistry = []LaneEntry{
		{Pattern: "pkg Old", Lane: LaneQuarantined, Owner: "o",
			Reason: "r", Issue: "i", Evidence: "e", Expiry: "2020-01-01"},
	}
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	if _, err := lanesSkipPattern("normal", now); err == nil {
		t.Fatal("expired quarantine accepted")
	}
	if err := validateLaneRegistry(now); err == nil {
		t.Fatal("expired quarantine validates")
	}
}

func TestLaneQuarantineRequiresFields(t *testing.T) {
	old := laneRegistry
	defer func() { laneRegistry = old }()
	laneRegistry = []LaneEntry{
		{Pattern: "pkg Bare", Lane: LaneQuarantined},
	}
	if err := validateLaneRegistry(time.Now()); err == nil {
		t.Fatal("fieldless quarantine validates")
	}
}
