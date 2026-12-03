package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

type stubTxPolicy struct {
	allow bool
	err   error
	seen  *pgx.Tx
}

func (s *stubTxPolicy) Allows(context.Context, Permission) (bool, error) {
	return s.allow, s.err
}

func (s *stubTxPolicy) AllowsTx(_ context.Context, tx pgx.Tx, _ Permission) (bool, error) {
	if s.seen != nil {
		*s.seen = tx
	}
	return s.allow, s.err
}

func TestCheckTxMappingParity(t *testing.T) {
	ctx := context.Background()
	good := Permission{Subject: "a", Object: "o", Operation: "op"}
	if err := CheckTx(ctx, &stubTxPolicy{allow: true}, nil, good); err != nil {
		t.Fatalf("allow: %v", err)
	}
	if err := CheckTx(ctx, &stubTxPolicy{}, nil, good); err == nil {
		t.Fatal("deny accepted")
	}
	if err := CheckTx(ctx, &stubTxPolicy{err: errors.New("boom")}, nil, good); err == nil {
		t.Fatal("error accepted")
	}
	bad := Permission{Subject: "", Object: "o", Operation: "op"}
	if err := CheckTx(ctx, &stubTxPolicy{allow: true}, nil, bad); err == nil {
		t.Fatal("malformed accepted")
	}
	if err := CheckTx(ctx, nil, nil, good); err == nil {
		t.Fatal("nil policy accepted")
	}
	var typedNil *stubTxPolicy
	if err := CheckTx(ctx, typedNil, nil, good); err == nil {
		t.Fatal("typed-nil policy accepted")
	}
}

func TestBuiltinsDoNotImplementTxPolicy(t *testing.T) {
	// StaticPolicy and DenyAll MUST NOT satisfy TxPolicy: cancel
	// requires explicit transactional authorization, never a silent
	// downgrade to a non-transactional table (ADR decision 4/5).
	if _, ok := any(NewStaticPolicy(nil)).(TxPolicy); ok {
		t.Fatal("StaticPolicy implements TxPolicy")
	}
	if _, ok := any(DenyAll{}).(TxPolicy); ok {
		t.Fatal("DenyAll implements TxPolicy")
	}
}

func TestErrDeniedDistinguishesDenyFromInfra(t *testing.T) {
	ctx := context.Background()
	good := Permission{Subject: "a", Object: "o", Operation: "op"}
	// Boolean deny (both seams) is ErrDenied with the historical
	// message; infra errors and malformed permissions are errors
	// but NOT ErrDenied (callers audit only real denials).
	for name, err := range map[string]error{
		"check-deny":   Check(ctx, &stubTxPolicy{}, good),
		"checktx-deny": CheckTx(ctx, &stubTxPolicy{}, nil, good),
	} {
		if !errors.Is(err, ErrDenied) {
			t.Fatalf("%s: %v is not ErrDenied", name, err)
		}
		if err.Error() != "kernel: denied" {
			t.Fatalf("%s: message %q changed", name, err.Error())
		}
	}
	boom := errors.New("boom")
	for name, err := range map[string]error{
		"check-infra":   Check(ctx, &stubTxPolicy{err: boom}, good),
		"checktx-infra": CheckTx(ctx, &stubTxPolicy{err: boom}, nil, good),
		"checktx-bad":   CheckTx(ctx, &stubTxPolicy{allow: true}, nil, Permission{Object: "o", Operation: "op"}),
	} {
		if err == nil {
			t.Fatalf("%s: accepted", name)
		}
		if errors.Is(err, ErrDenied) {
			t.Fatalf("%s: infra/malformed %v misclassified as denial", name, err)
		}
	}
}
