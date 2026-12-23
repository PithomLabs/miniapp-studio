// Command studio-op is the T-150 operator CLI (v3 §15):
// explain, list-held, resolve, redrive, cancel,
// contract-check, contract-diff, budget-reconcile,
// budget-settle, budget-release. Thin over runtime/operator
// (all authority + audit lives there); human operators run it
// directly or via Taskfile op:* tasks (zero-CLI: exact commands
// documented per task).
//
// Connection: -dsn or STUDIO_OP_DSN (Miniapp database DSN).
// Roles: -auth path to JSON grants
// ([{subject,object,operation}] — static operator role policy)
// or STUDIO_OP_AUTH. Actor: -actor (required, attributed).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/runtime/operator"
	"github.com/PithomLabs/miniapp-studio/secretspan"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	fs := flag.NewFlagSet("studio-op", flag.ContinueOnError)
	dsn := fs.String("dsn", os.Getenv("STUDIO_OP_DSN"), "Miniapp database DSN")
	authPath := fs.String("auth", os.Getenv("STUDIO_OP_AUTH"), "operator grants JSON path")
	actor := fs.String("actor", "", "operator actor (required)")
	devRoot := fs.String("dev-studio-root", os.Getenv("MINIAPP_STUDIO_DIR"), "explicit local development Studio checkout (UNRELEASED; mutually exclusive with -release-lock)")
	releaseLockPath := fs.String("release-lock", os.Getenv("MINIAPP_RELEASE_LOCK"), "operator release lock JSON (default release mode)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) == 0 || *actor == "" || *dsn == "" || *authPath == "" {
		fmt.Fprintln(os.Stderr, "usage: studio-op -dsn DSN -auth GRANTS.json -actor NAME [-release-lock LOCK.json | -dev-studio-root DIR] <verb> [flags]")
		fmt.Fprintln(os.Stderr, "verbs: explain report verify-receipts list-held resolve redrive cancel contract-check contract-diff budget-reconcile budget-settle budget-release budget-void budget-preflight")
		return 2
	}
	raw, err := os.ReadFile(*authPath)
	if err != nil {
		return fail("auth file: %v", err)
	}
	var grants []authz.Grant
	if err := json.Unmarshal(raw, &grants); err != nil {
		return fail("auth parse: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// Static DSN-path errors (pool/dial failures can echo DSN
	// material — never interpolated (Copy-B/AP1-A-03 precedent;
	// audited-file entry in policy/endpoint.go)).
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fail("cannot reach database (check DSN)")
	}
	defer pool.Close()
	var releaseLock admit.ModulesLock
	if *releaseLockPath != "" {
		raw, err := os.ReadFile(*releaseLockPath)
		if err != nil {
			return fail("release lock: %v", err)
		}
		if err := json.Unmarshal(raw, &releaseLock); err != nil {
			return fail("release lock parse: %v", err)
		}
	}
	op, err := operator.New(ctx, operator.Config{Pool: pool, Auth: authz.NewStaticPolicy(grants),
		ReleaseLock: releaseLock, DevStudioRoot: *devRoot})
	if err != nil {
		return fail("cannot open operator stores (check DSN)")
	}
	defer op.Close()
	out, err := dispatch(ctx, op, *actor, rest[0], rest[1:])
	if err != nil {
		return fail("%v", err)
	}
	// Text reports print as text; everything else stays machine-readable JSON.
	if text, ok := out.(fmt.Stringer); ok {
		fmt.Println(secretspan.RedactSpans(text.String()))
		return 0
	}
	printed, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fail("encode: %v", err)
	}
	// M-10: redact at the print boundary (outputs may embed
	// operator-supplied text; terminals get piped/logged).
	fmt.Println(secretspan.RedactSpans(string(printed)))
	return 0
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "studio-op: %s\n", secretspan.RedactSpans(fmt.Sprintf(format, args...)))
	return 1
}

func dispatch(ctx context.Context, op *operator.Operator, actor, verb string, args []string) (any, error) {
	fs := flag.NewFlagSet(verb, flag.ContinueOnError)
	tenant := fs.String("tenant", "", "trusted tenant")
	ref := fs.String("ref", "", "execution locator (v1:<ref> or op/key)")
	ns := fs.String("ns", "", "effect namespace (resolve)")
	key := fs.String("key", "", "effect key (resolve)")
	outcome := fs.String("outcome", "", "CONFIRMED|FAILED (resolve)")
	evidence := fs.String("evidence", "", "evidence reference (resolve, budget-settle, budget-release)")
	reason := fs.String("reason", "", "reason (cancel)")
	dir := fs.String("dir", "", "miniapp dir (contract-check)")
	oldDir := fs.String("old", "", "old dir (contract-diff)")
	newDir := fs.String("new", "", "new dir (contract-diff)")
	id := fs.String("id", "", "reservation id (budget-settle, budget-release)")
	actual := fs.Int64("actual", -1, "settled amount in minor units, >= 0 (budget-settle)")
	jsonOut := fs.Bool("json", false, "machine-readable evidence instead of the text report (report)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	switch verb {
	case "explain":
		if *tenant == "" || *ref == "" {
			return nil, fmt.Errorf("explain needs -tenant and -ref")
		}
		return op.Explain(ctx, *tenant, actor, *ref)
	case "report":
		if *tenant == "" || *ref == "" {
			return nil, fmt.Errorf("report needs -tenant and -ref")
		}
		ev, err := op.Evidence(ctx, actor, *tenant, *ref)
		if err != nil {
			return nil, err
		}
		if *jsonOut {
			return ev, nil
		}
		return operator.Report(ev), nil
	case "verify-receipts":
		if *tenant == "" {
			return nil, fmt.Errorf("verify-receipts needs -tenant")
		}
		return op.VerifyReceipts(ctx, *tenant, actor)
	case "list-held":
		if *tenant == "" {
			return nil, fmt.Errorf("list-held needs -tenant")
		}
		return op.ListHeld(ctx, *tenant, actor, operator.ListHeldOptions{})
	case "resolve":
		if *tenant == "" || *ns == "" || *key == "" || *outcome == "" || *evidence == "" {
			return nil, fmt.Errorf("resolve needs -tenant -ns -key -outcome -evidence")
		}
		return nil, op.Resolve(ctx, *tenant, actor,
			journal.Key{Tenant: *tenant, Namespace: *ns, Key: *key},
			operator.ResolveOutcome(*outcome), *evidence)
	case "redrive":
		if *tenant == "" || *ref == "" {
			return nil, fmt.Errorf("redrive needs -tenant and -ref")
		}
		return nil, op.Redrive(ctx, *tenant, actor, *ref)
	case "cancel":
		if *tenant == "" || *ref == "" || *reason == "" {
			return nil, fmt.Errorf("cancel needs -tenant -ref -reason")
		}
		return nil, op.Cancel(ctx, *tenant, actor, *ref, *reason)
	case "contract-check":
		if *dir == "" {
			return nil, fmt.Errorf("contract-check needs -dir")
		}
		return op.ContractCheck(ctx, actor, *dir)
	case "contract-diff":
		if *oldDir == "" || *newDir == "" || *tenant == "" {
			return nil, fmt.Errorf("contract-diff needs -old -new -tenant")
		}
		return op.ContractDiff(ctx, actor, *oldDir, *newDir, *tenant)
	case "budget-reconcile":
		if *tenant == "" {
			return nil, fmt.Errorf("budget-reconcile needs -tenant")
		}
		return op.BudgetReconcile(ctx, *tenant, actor)
	case "budget-settle":
		if *tenant == "" || *id == "" || *evidence == "" || *actual < 0 {
			return nil, fmt.Errorf("budget-settle needs -tenant -id -actual(>=0) -evidence")
		}
		return nil, op.BudgetSettle(ctx, *tenant, actor, *id, *actual, *evidence)
	case "budget-release":
		if *tenant == "" || *id == "" || *evidence == "" {
			return nil, fmt.Errorf("budget-release needs -tenant -id -evidence")
		}
		return nil, op.BudgetRelease(ctx, *tenant, actor, *id, *evidence)
	case "budget-preflight":
		if *tenant == "" {
			return nil, fmt.Errorf("budget-preflight needs -tenant")
		}
		return op.BudgetPreflight(ctx, *tenant, actor)
	case "budget-void":
		if *tenant == "" || *id == "" || *evidence == "" {
			return nil, fmt.Errorf("budget-void needs -tenant -id -evidence")
		}
		return nil, op.BudgetVoid(ctx, *tenant, actor, *id, *evidence)
	default:
		return nil, fmt.Errorf("unknown verb %q", verb)
	}
}
