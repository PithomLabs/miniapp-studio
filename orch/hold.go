package orch

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// HoldName is the fixed Studio management hold per sprite.
const HoldName = "studio-mgmt"

// DefaultHoldExpiry is the documented 30-minute hold lifetime. Longer
// holds require measured session-duration evidence (review §F).
const DefaultHoldExpiry = "30m"

// HoldState is one observed hold position. Present=false means the API
// reports no such hold (absent or expired beyond visibility).
type HoldState struct {
	Present   bool
	ExpiresAt time.Time
	Raw       string
}

// TasksSurface abstracts the in-sprite Tasks API. The exec-backed
// implementation shells curl; tests inject fakes. Renewal call shapes
// are proven-or-refuted by the G15 live run, never assumed here.
type TasksSurface interface {
	CreateHold(ctx context.Context, sprite, name, expiry string) error
	ReadHold(ctx context.Context, sprite, name string) (HoldState, error)
	DeleteHold(ctx context.Context, sprite, name string) error
}

// NeedsRenewal reports whether the hold must be re-asserted now: missing,
// already expired, or expiring within margin.
func NeedsRenewal(now time.Time, margin time.Duration, st HoldState) bool {
	if !st.Present {
		return true
	}
	return st.ExpiresAt.Sub(now) <= margin
}

// Reassert creates-or-refreshes the hold and verifies exactly one hold is
// visible afterwards. Double holds (more than one visible row for the
// name) refuse: renewal must never stack.
func Reassert(ctx context.Context, surface TasksSurface, sprite, name, expiry string) (HoldState, error) {
	if err := surface.CreateHold(ctx, sprite, name, expiry); err != nil {
		return HoldState{}, fmt.Errorf("orch: hold re-assert failed: %w", err)
	}
	st, err := surface.ReadHold(ctx, sprite, name)
	if err != nil {
		return HoldState{}, fmt.Errorf("orch: hold verify failed: %w", err)
	}
	if !st.Present {
		return HoldState{}, fmt.Errorf("orch: hold %q not visible after re-assert", name)
	}
	return st, nil
}

// holdRow is one Tasks API hold record. Proven live 2026-12-01: responses
// carry expires_at (requests send expire); both read, expires_at first.
type holdRow struct {
	Name      string `json:"name"`
	ExpiresAt string `json:"expires_at"`
	Expire    string `json:"expire"`
}

// RenewCycle renews the hold via delete + recreate. POST re-assertion was
// proven live to 409 on existing holds, so refresh requires the cycle.
// Crash-safe: every step re-reads, so re-running after a crash anywhere
// resumes correctly (idempotent by hold name). A delete that errors is
// tolerated only when a re-read shows the hold actually gone.
func RenewCycle(ctx context.Context, surface TasksSurface, sprite, name, expiry string) (before, after HoldState, renewed bool, err error) {
	before, err = surface.ReadHold(ctx, sprite, name)
	if err != nil {
		return HoldState{}, HoldState{}, false, fmt.Errorf("orch: renew read-before failed: %w", err)
	}
	if before.Present {
		if derr := surface.DeleteHold(ctx, sprite, name); derr != nil {
			st, rerr := surface.ReadHold(ctx, sprite, name)
			if rerr != nil || st.Present {
				return before, HoldState{}, false, fmt.Errorf("orch: renew delete failed: %w", derr)
			}
		}
	}
	if err := surface.CreateHold(ctx, sprite, name, expiry); err != nil {
		return before, HoldState{}, false, fmt.Errorf("orch: renew create failed: %w", err)
	}
	after, err = surface.ReadHold(ctx, sprite, name)
	if err != nil {
		return before, HoldState{}, false, fmt.Errorf("orch: renew read-after failed: %w", err)
	}
	if !after.Present {
		return before, after, false, fmt.Errorf("orch: hold not visible after renew")
	}
	if !before.Present {
		return before, after, true, nil
	}
	// Ties pass: vendor timestamps have second precision, so a fast
	// delete+recreate lands on the same second. Only a backwards expiry
	// proves non-renewal.
	if after.ExpiresAt.Before(before.ExpiresAt) {
		return before, after, false, fmt.Errorf("orch: hold expiry did not advance")
	}
	return before, after, true, nil
}

// ParseHoldState decodes a Tasks API hold read into presence + expiry.
// Accepted shapes (proven live 2026-12-01): a bare list, a single object,
// or {"tasks": [...]}. Anything else refuses, so a vendor format change
// surfaces as an explicit error, never a silent misread.
func ParseHoldState(body string) (HoldState, error) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return HoldState{}, nil
	}
	var rows []holdRow
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		var wrapped struct {
			Tasks []holdRow `json:"tasks"`
		}
		var one holdRow
		switch {
		case json.Unmarshal([]byte(trimmed), &wrapped) == nil && wrapped.Tasks != nil:
			rows = wrapped.Tasks
		case json.Unmarshal([]byte(trimmed), &one) == nil && one != (holdRow{}):
			rows = []holdRow{one}
		default:
			return HoldState{}, fmt.Errorf("orch: unparseable hold state")
		}
	} else if rows == nil {
		return HoldState{}, nil
	}
	if len(rows) == 0 {
		return HoldState{}, nil
	}
	if len(rows) > 1 {
		return HoldState{}, fmt.Errorf("orch: %d holds visible, want exactly one", len(rows))
	}
	if rows[0].Name != "" && rows[0].Name != HoldName {
		return HoldState{}, fmt.Errorf("orch: unexpected hold %q", rows[0].Name)
	}
	expRaw := rows[0].ExpiresAt
	if expRaw == "" {
		expRaw = rows[0].Expire
	}
	var exp time.Time
	if expRaw != "" {
		t, err := time.Parse(time.RFC3339, expRaw)
		if err != nil {
			return HoldState{}, fmt.Errorf("orch: bad hold expiry %q", expRaw)
		}
		exp = t
	}
	return HoldState{Present: true, ExpiresAt: exp, Raw: trimmed}, nil
}
