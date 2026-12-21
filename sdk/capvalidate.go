package sdk

// Canonical capability-declaration validation (v3 §11.1–11.3).
//
// This is THE single implementation of the declaration rules. Both the
// runtime bind path (runtime/execb.ValidateDeclaration, a thin wrapper)
// and static admission (admit, after type-aware extraction) call these
// functions, so the two views can never drift into subtly different
// validators. The SDK stays a lower-level authoring module: this file
// imports only the standard library and SDK types.

import (
	"fmt"
	"strings"
)

// ValidateCapabilityDeclaration enforces the v3 §11.1–11.3 declaration
// rules: kind required, limits coherent, idempotency/retention matched
// to the kind, and scope present when the provider honors the effect ID.
func ValidateCapabilityDeclaration(d CapabilityDeclaration) error {
	if d.Name == "" {
		return fmt.Errorf("sdk: declaration needs a name")
	}
	if err := ValidateLimits(d.Limits); err != nil {
		return fmt.Errorf("sdk: %q: %w", d.Name, err)
	}
	switch d.Kind {
	case CapabilityMutatingEffect:
		switch d.Idempotency.Mode {
		case ProviderHonorsEffectID:
			if d.Idempotency.Scope == "" {
				return fmt.Errorf("sdk: %q: idempotency scope required", d.Name)
			}
			switch d.Idempotency.Retention.Kind {
			case RetentionFinite:
				if d.Idempotency.Retention.Window <= 0 {
					return fmt.Errorf("sdk: %q: finite retention needs a window", d.Name)
				}
			case RetentionNeverExpires:
			default:
				return fmt.Errorf("sdk: %q: retention kind required", d.Name)
			}
		case NoProviderIdempotency:
			if d.Idempotency.Retention.Kind != RetentionNotApplicable {
				return fmt.Errorf("sdk: %q: retention must be N/A without provider idempotency", d.Name)
			}
		default:
			return fmt.Errorf("sdk: %q: idempotency mode required", d.Name)
		}
	case CapabilityReadOnly:
		if d.Idempotency.Mode != IdempotencyNotApplicable ||
			d.Idempotency.Retention.Kind != RetentionNotApplicable {
			return fmt.Errorf("sdk: %q: read-only requires N/A idempotency", d.Name)
		}
	default:
		return fmt.Errorf("sdk: %q: capability kind required", d.Name)
	}
	return nil
}

// ValidateLimits enforces §11.3 declaration rules: a finite bound needs
// a non-empty, separator-free scope and positive values; unspecified
// limits claim nothing.
func ValidateLimits(lim Limits) error {
	concFinite := lim.MaxConcurrency.State == LimitFinite
	rateFinite := lim.Rate.State == LimitFinite
	if !concFinite && !rateFinite {
		return nil // no claim — nothing to enforce
	}
	if lim.Scope == "" {
		return fmt.Errorf("finite limits need a non-empty scope")
	}
	if strings.ContainsAny(lim.Scope, "\x1f\x00") {
		return fmt.Errorf("limit scope carries a namespace separator")
	}
	if concFinite && lim.MaxConcurrency.Value == 0 {
		return fmt.Errorf("finite concurrency needs a positive value")
	}
	if rateFinite && (lim.Rate.Requests == 0 || lim.Rate.PerNanos <= 0) {
		return fmt.Errorf("finite rate needs positive requests + window")
	}
	return nil
}
