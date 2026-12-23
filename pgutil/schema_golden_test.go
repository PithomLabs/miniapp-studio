package pgutil_test

// Golden schema-equivalence proof (v0.2.0 G0/A1, owner check #1): the fresh
// grants/broker chains must reproduce the applied v65 control-plane schema
// for the 6 transcribed tables + 3 functions EXACTLY (columns, constraints,
// indexes, policies, RLS flags, grants, function bodies, function ACLs),
// modulo exactly the two documented exclusions (invitation-lifecycle
// trigger + function, dead with invite/). The golden snapshot was captured
// from a v65-migrated template DB and committed as testdata; this test
// migrates the new chains on a scratch run DB and diffs the live catalog.
//
// Table/function owners are excluded (deployment detail); the migrating
// principal's EXECUTE grant is normalized to session_user (differs
// Docker-vs-Neon by design). Everything else compares byte-exact,
// including function bodies (prosrc): whitespace drift fails loudly so
// transcription stays verbatim.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/grants"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

var goldenTables = []string{"broker_credentials", "broker_leases",
	"capability_grants", "grant_ceremonies", "operators", "workload_bindings"}
var goldenFuncs = []string{"grant_subject_check", "ceremony_register",
	"ceremony_consume"}

func dumpCatalog(t *testing.T, ctx context.Context, dsn string) map[string]any {
	t.Helper()
	pool, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	rows := func(sql string, args ...any) [][]string {
		t.Helper()
		rs, err := pool.Query(ctx, sql, args...)
		if err != nil {
			t.Fatalf("catalog query: %v", err)
		}
		defer rs.Close()
		descs := rs.FieldDescriptions()
		var out [][]string
		for rs.Next() {
			vals, err := rs.Values()
			if err != nil {
				t.Fatalf("catalog scan: %v", err)
			}
			row := make([]string, len(vals))
			for i, v := range vals {
				if v == nil {
					continue
				}
				switch x := v.(type) {
				case string:
					row[i] = x
				case []byte:
					row[i] = string(x)
				case bool:
					// Match psql -tAX rendering (golden was captured via psql).
					if x {
						row[i] = "t"
					} else {
						row[i] = "f"
					}
				case int16, int32, int64, uint32, uint64:
					// Plain decimal, matching psql rendering.
					row[i] = fmt.Sprintf("%d", v)
				default:
					row[i] = ""
					t.Fatalf("unexpected catalog type %T (col %s) in %q", v,
						descs[i].Name, sql)
				}
			}
			out = append(out, row)
		}
		if err := rs.Err(); err != nil {
			t.Fatalf("catalog rows: %v", err)
		}
		if out == nil {
			out = [][]string{}
		}
		return out
	}
	golden := map[string]any{"tables": map[string]any{}, "functions": map[string]any{}}
	tables := golden["tables"].(map[string]any)
	for _, tbl := range goldenTables {
		cols := rows(`SELECT column_name, udt_name, is_nullable, COALESCE(column_default,'') FROM information_schema.columns WHERE table_schema='studio' AND table_name=$1 ORDER BY ordinal_position`, tbl)
		cons := rows(`SELECT conname, contype::text, pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=('studio.'||$1)::regclass ORDER BY conname`, tbl)
		idx := rows(`SELECT c.relname, pg_get_indexdef(c.oid) FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_class t ON t.oid=i.indrelid WHERE t.relname=$1 AND t.relnamespace='studio'::regnamespace ORDER BY c.relname`, tbl)
		pol := rows(`SELECT polname, polcmd::text, COALESCE((SELECT string_agg(r::regrole::text, ',' ORDER BY 1) FROM unnest(polroles) r),''), COALESCE(pg_get_expr(polqual, polrelid),''), COALESCE(pg_get_expr(polwithcheck, polrelid),'') FROM pg_policy WHERE polrelid=('studio.'||$1)::regclass ORDER BY polname`, tbl)
		gr := rows(`SELECT grantee, privilege_type FROM information_schema.role_table_grants WHERE table_schema='studio' AND table_name=$1 ORDER BY 1,2`, tbl)
		cgr := rows(`SELECT grantee, column_name, privilege_type FROM information_schema.role_column_grants WHERE table_schema='studio' AND table_name=$1 ORDER BY 1,2,3`, tbl)
		rls := rows(`SELECT relrowsecurity::text, relforcerowsecurity::text FROM pg_class WHERE relname=$1 AND relnamespace='studio'::regnamespace`, tbl)
		trg := rows(`SELECT tgname FROM pg_trigger WHERE tgrelid=('studio.'||$1)::regclass AND NOT tgisinternal`, tbl)
		tables[tbl] = map[string]any{"columns": cols, "constraints": cons,
			"indexes": idx, "policies": pol, "grants": gr, "col_grants": cgr,
			"rls": rls, "triggers": trg}
	}
	acl := rows(`SELECT nspacl::text FROM pg_namespace WHERE nspname='studio'`)
	golden["schema_acl"] = acl
	funcs := golden["functions"].(map[string]any)
	for _, fn := range goldenFuncs {
		def := rows(`SELECT p.proname, oidvectortypes(p.proargtypes), p.prosrc, p.provolatile::text, p.prosecdef, COALESCE(p.proconfig::text,'') FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='studio' AND p.proname=$1`, fn)
		g := rows(`SELECT grantee, privilege_type FROM information_schema.role_routine_grants WHERE specific_schema='studio' AND routine_name=$1 ORDER BY 1,2`, fn)
		funcs[fn] = map[string]any{"def": def, "grants": g}
	}
	return golden
}

// jsonKey renders one golden row for set-difference reporting.
func jsonKey(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return "marshal-error"
	}
	return string(raw)
}

// normalizeMigrator replaces the migrating principal's name with a stable
// placeholder. It differs legitimately by environment (Docker superuser
// vs Neon owner), so byte comparison must not depend on it. Safe as a
// plain substring replacement: within this test's verified catalog
// surface (our 6 tables + 3 functions + their ACLs/policies), the
// migrator name occurs ONLY as grantee/owner/ACL text — prosrc bodies
// and definitions contain no role names (asserted below by construction:
// any occurrence outside ACL/grantee contexts would itself be a diff).
func normalizeMigrator(s, migrator string) string {
	return strings.ReplaceAll(s, migrator, "<migrator>")
}

func TestGoldenSchemaEquivalence(t *testing.T) {
	ctx := context.Background()
	pol := testdb.Policy(t) // skips hermetically with the standard token
	// Bare scratch DB (NOT the template clone: the template carries the
	// migrated grants/broker chains, and these tables must not pre-exist).
	dsn := testdb.ScratchDSN(t)
	testdb.FrameworkBaseline(t, dsn)
	if err := dbenv.EnsureClusterRoles(ctx, dsn, pol); err != nil {
		t.Fatalf("roles: %v", err)
	}
	if err := grants.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("grants migrate: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	pool, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var migrator string
	if err := pool.QueryRow(ctx, `SELECT session_user`).Scan(&migrator); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/golden-schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got := dumpCatalog(t, ctx, dsn)
	// Normalize the migrating principal on both sides (differs by env).
	var normalize func(v any) any
	normalize = func(v any) any {
		switch x := v.(type) {
		case string:
			return normalizeMigrator(x, migrator)
		case []string:
			// Live side uses [][]string where JSON gives []any; normalize
			// both shapes or one side silently escapes normalization.
			out := make([]any, len(x))
			for i, e := range x {
				out[i] = normalizeMigrator(e, migrator)
			}
			return out
		case [][]string:
			out := make([]any, len(x))
			for i, e := range x {
				out[i] = normalize(e)
			}
			return out
		case []any:
			for i, e := range x {
				x[i] = normalize(e)
			}
			return x
		case map[string]any:
			for k, e := range x {
				x[k] = normalize(e)
			}
			return x
		default:
			return v
		}
	}
	wantN := normalize(want).(map[string]any)
	gotN := normalize(got).(map[string]any)
	// Compare tables + functions key by key (pinpointing), plus schema ACL.
	diffList := func(label string, w, g []any) {
		t.Helper()
		wm := map[string]bool{}
		for _, e := range w {
			wm[jsonKey(e)] = true
		}
		gm := map[string]bool{}
		for _, e := range g {
			gm[jsonKey(e)] = true
		}
		for k := range wm {
			if !gm[k] {
				t.Errorf("%s: missing live row: %.300s", label, k)
			}
		}
		for k := range gm {
			if !wm[k] {
				t.Errorf("%s: extra live row: %.300s", label, k)
			}
		}
	}
	for _, name := range goldenTables {
		w := wantN["tables"].(map[string]any)[name].(map[string]any)
		g := gotN["tables"].(map[string]any)[name].(map[string]any)
		for _, key := range []string{"columns", "constraints", "indexes", "policies", "grants", "col_grants", "rls", "triggers"} {
			wl, wok := w[key].([]any)
			gl, gok := g[key].([]any)
			if !wok || !gok || !reflect.DeepEqual(wl, gl) {
				t.Errorf("table %s key %s differs", name, key)
				if wok && gok {
					diffList(name+"/"+key, wl, gl)
				}
			}
		}
	}
	for _, name := range goldenFuncs {
		w := wantN["functions"].(map[string]any)[name].(map[string]any)
		g := gotN["functions"].(map[string]any)[name].(map[string]any)
		for _, key := range []string{"def", "grants"} {
			wl, wok := w[key].([]any)
			gl, gok := g[key].([]any)
			if !wok || !gok || !reflect.DeepEqual(wl, gl) {
				t.Errorf("function %s key %s differs", name, key)
				if wok && gok {
					diffList(name+"/"+key, wl, gl)
				}
			}
		}
	}
	// ACL entries are an unordered set (grant order differs legitimately
	// between the 65-migration chain and the fresh v1 chains); compare
	// as sorted sets after migrator normalization.
	sortAcl := func(v any) []string {
		rows, _ := v.([]any)
		if len(rows) == 0 {
			return nil
		}
		cols, _ := rows[0].([]any)
		if len(cols) == 0 {
			return nil
		}
		s, _ := cols[0].(string)
		s = strings.TrimPrefix(strings.TrimSuffix(s, "}"), "{")
		if s == "" {
			return nil
		}
		out := strings.Split(s, ",")
		sort.Strings(out)
		return out
	}
	if !reflect.DeepEqual(sortAcl(wantN["schema_acl"]), sortAcl(gotN["schema_acl"])) {
		t.Errorf("schema_acl differs: want=%v got=%v",
			wantN["schema_acl"], gotN["schema_acl"])
	}
	// Documented exclusions must be ABSENT (not merely unmatched).
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_trigger WHERE tgname='operators_reactivation_revoke'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("excluded trigger present: n=%d err=%v", n, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='studio' AND p.proname='invitation_reactivation_revoke'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("excluded function present: n=%d err=%v", n, err)
	}
	// Chain versions pinned (deliberate: the golden JSON proves the
	// transcribed surface byte-exact; broker v2 adds budgets, a new
	// table outside the pinned transcription — re-pin, don't weaken.
	// Grants v2 (G2-06) ENABLEs RLS on workload_bindings +
	// grant_ceremonies; golden rls rows flipped in the same commit).
	if v, _, err := grants.CurrentVersion(ctx, pool); err != nil || v != 2 {
		t.Errorf("grants version = %d, %v; want 2", v, err)
	}
	// broker v3 added the pre-send reservation table over the same budget
	// authority (Phase 5 integration); v4 (v0.2.4 AR-01) added the reservation
	// settlement result column; v5 (v0.2.9 R25-01) adds the per-effect
	// settlement identity (effect_key + partial unique index). Re-pin
	// deliberately, never weaken the golden surface check above.
	if v, _, err := broker.CurrentVersion(ctx, pool); err != nil || v != 5 {
		t.Errorf("broker version = %d, %v; want 5", v, err)
	}
}
