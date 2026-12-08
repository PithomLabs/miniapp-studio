package mcp

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestMapServiceError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code string
		msg  string
	}{
		{"denied", &ServiceError{Code: ErrDenied, Msg: "no merge policy"}, "denied", "no merge policy"},
		{"conflict", &ServiceError{Code: ErrConflict, Msg: "head moved"}, "conflict", "head moved"},
		{"stale", &ServiceError{Code: ErrStale, Msg: "superseded"}, "stale", "superseded"},
		{"notfound", &ServiceError{Code: ErrNotFound, Msg: "unknown run"}, "not-found", "unknown run"},
		{"invalid", &ServiceError{Code: ErrInvalid, Msg: "bad cursor"}, "invalid", "bad cursor"},
		{"wrapped", fmt.Errorf("outer: %w", &ServiceError{Code: ErrDenied, Msg: "wrapped"}), "denied", "wrapped"},
		{"plain", errors.New("boom"), "internal", "pr prepare failed"},
		{"unlisted-code", &ServiceError{Code: ErrUnproven, Msg: "x"}, "internal", "pr prepare failed"},
	} {
		res := mapServiceError("pr prepare", tc.err)
		if !res.IsError {
			t.Fatalf("%s: not an error result", tc.name)
		}
		text := resultText(t, res)
		if !strings.Contains(text, tc.code) || !strings.Contains(text, tc.msg) {
			t.Fatalf("%s: got %q, want code %q msg %q", tc.name, text, tc.code, tc.msg)
		}
	}
}
