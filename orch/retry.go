package orch

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// RetryError marks an explicitly retryable failure with its delay. Only
// this type retries; every other error from a provider call is terminal
// for the attempt (recorded, possibly UNKNOWN — never blind-retried).
type RetryError struct {
	After time.Duration
	Err   error
}

func (e *RetryError) Error() string {
	return fmt.Sprintf("orch: retry after %s: %v", e.After, e.Err)
}

func (e *RetryError) Unwrap() error { return e.Err }

type requestIDKey struct{}

// WithRequestID returns ctx carrying id for end-to-end tracing.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFrom returns the carried request ID, or "" when absent.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// EnsureRequestID returns ctx with its existing ID, or mints a 128-bit
// hex ID when none is present.
func EnsureRequestID(ctx context.Context) context.Context {
	if RequestIDFrom(ctx) != "" {
		return ctx
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return ctx
	}
	return WithRequestID(ctx, hex.EncodeToString(raw[:]))
}

// RequireDeadline refuses contexts without a deadline. Orchestrator calls
// into provider surfaces must bound their waits explicitly.
func RequireDeadline(ctx context.Context) error {
	if _, ok := ctx.Deadline(); !ok {
		return fmt.Errorf("orch: context requires an explicit deadline")
	}
	return nil
}
