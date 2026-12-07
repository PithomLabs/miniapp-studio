package store

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// TestPrivilegeParity pins U5.12 invariant 5: the test role carries
// EXACTLY the live role's privilege set on run databases — derived
// from the migration grant audit (000002/3/5/6/9/10/11/12/13/14/28/29/30/31/32/33/34/35), and
// enforced here against the live catalog so any future migration that
// widens studio_app without widening the mirror fails loudly.
//
// Each entry asserts has_privilege(test) == has_privilege(live) ==
// want. A new table granted to the app role but missing from
// dbenv.GrantTestPrivileges breaks parity on the test side; a grant
// the mirror invents beyond the app role breaks it on the live side.
func TestPrivilegeParity(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	live, test := AppRoleName, dbenv.TestRoleName
	check := func(kind, object, priv string, want bool) {
		t.Helper()
		var fn string
		switch kind {
		case "table":
			fn = "has_table_privilege"
		case "sequence":
			fn = "has_sequence_privilege"
		case "function":
			fn = "has_function_privilege"
		case "schema":
			fn = "has_schema_privilege"
		default:
			t.Fatalf("unknown kind %q", kind)
		}
		var gotLive, gotTest bool
		q := `SELECT ` + fn + `($1, $2, $3)`
		if err := env.owner.QueryRow(ctx, q, live, object, priv).Scan(&gotLive); err != nil {
			t.Fatalf("%s %s %s live: %v", kind, object, priv, err)
		}
		if err := env.owner.QueryRow(ctx, q, test, object, priv).Scan(&gotTest); err != nil {
			t.Fatalf("%s %s %s test: %v", kind, object, priv, err)
		}
		if gotLive != want || gotTest != want {
			t.Errorf("%s %s %s: live=%v test=%v, want %v", kind, object, priv, gotLive, gotTest, want)
		}
	}
	studioTables := []string{"apps", "app_specs", "deployments", "runs",
		"conversations", "messages", "builds", "turns", "questions",
		"commands", "events", "conversation_stream", "artifacts", "approvals",
		"artifact_blobs", "artifact_verifications", "artifact_test_runs",
		"checkpoints", "sprite_lifecycle_receipts",
		"broker_credentials", "broker_leases",
		"invitations", "capability_snapshots",
		"attestations", "automations",
		"pilot_waits", "pilot_markers"}
	// F35-14: DELETE revoked on the F0 tables (000031/000032/000033);
	// the mirror grants the remainder without it. 000034/000035 never
	// grant DELETE in the first place.
	noDelete := map[string]bool{
		"broker_credentials": true, "broker_leases": true,
		"invitations": true, "capability_snapshots": true,
		"attestations": true, "automations": true,
		"pilot_waits": true, "pilot_markers": true,
	}
	for _, table := range studioTables {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			want := true
			if priv == "DELETE" && noDelete[table] {
				want = false
			}
			check("table", "studio."+table, priv, want)
		}
		// TRUNCATE is the one DML-adjacent privilege migrations never
		// grant; parity pins the negative too.
		check("table", "studio."+table, "TRUNCATE", false)
	}
	for _, table := range []string{"operators", "sessions"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			check("table", "studio."+table, priv, false)
		}
	}
	// K1 workload identity: no app-role table access (definer-only),
	// mirroring the sessions/operator posture.
	for _, table := range []string{"workload_bindings", "workload_identities"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			check("table", "studio."+table, priv, false)
		}
	}
	// K2-H2 ceremony ledger: no app-role table access (definer-only),
	// same posture as workload identity.
	for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
		check("table", "studio.grant_ceremonies", priv, false)
	}
	// W2 mirror: exact live-verb parity for orch + intake tables.
	for _, table := range []string{"orch_outbox", "orch_leases", "orch_freeze"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			check("table", "studio."+table, priv, true)
		}
	}
	for _, table := range []string{"orch_budgets", "orch_unknown", "bridge_lifecycle", "poll_cursors", "prompt_bundles"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE"} {
			check("table", "studio."+table, priv, true)
		}
		check("table", "studio."+table, "DELETE", false)
	}
	// v2.2 SOS mirror: live verb shapes from
	// 000055/000058/000060/000061; the dbenv test-role mirror must
	// match every verb or RLS-enforced tests observe phantom
	// denials.
	for _, table := range []string{"projects", "intents", "plans", "approval_requests", "skill_versions", "validation_runs", "webauthn_credentials"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE"} {
			check("table", "studio."+table, priv, true)
		}
		check("table", "studio."+table, "DELETE", false)
		check("table", "studio."+table, "TRUNCATE", false)
	}
	for _, table := range []string{"source_snapshots", "snapshot_files", "validation_checks"} {
		for _, priv := range []string{"SELECT", "INSERT"} {
			check("table", "studio."+table, priv, true)
		}
		check("table", "studio."+table, "UPDATE", false)
		check("table", "studio."+table, "DELETE", false)
		check("table", "studio."+table, "TRUNCATE", false)
	}
	for _, priv := range []string{"SELECT", "INSERT", "UPDATE"} {
		check("table", "studio.capability_grants", priv, true)
	}
	check("table", "studio.capability_grants", "DELETE", false)
	for _, table := range []string{"orch_journal", "prompt_bundle_blobs"} {
		for _, priv := range []string{"SELECT", "INSERT"} {
			check("table", "studio."+table, priv, true)
		}
		for _, priv := range []string{"UPDATE", "DELETE"} {
			check("table", "studio."+table, priv, false)
		}
	}
	for _, priv := range []string{"SELECT", "INSERT", "DELETE"} {
		check("table", "studio.orch_dedup", priv, true)
	}
	check("table", "studio.orch_dedup", "UPDATE", false)
	check("table", "studio.slack_actor_bindings", "SELECT", true)
	for _, priv := range []string{"INSERT", "UPDATE", "DELETE"} {
		check("table", "studio.slack_actor_bindings", priv, false)
	}
	for _, table := range []string{"invocations", "approvals", "effect_records", "kill_switches"} {
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			check("table", "app."+table, priv, true)
		}
	}
	// K2-M3: the audit ledger is append-only for the app role
	// (000054 revoked UPDATE/DELETE after impact analysis).
	for _, priv := range []string{"SELECT", "INSERT"} {
		check("table", "app.audit_events", priv, true)
	}
	for _, priv := range []string{"UPDATE", "DELETE"} {
		check("table", "app.audit_events", priv, false)
	}
	check("table", "studio_schema_migrations", "SELECT", true)
	check("table", "studio_schema_migrations", "INSERT", false)
	check("sequence", "app.audit_events_id_seq", "USAGE", true)
	check("sequence", "app.audit_events_id_seq", "SELECT", true)
	for _, fn := range []string{
		"studio.session_lookup(text)",
		"studio.session_create(text,text,text,text,timestamptz)",
		"studio.session_revoke(text)",
		"studio.invitation_accept(text)",
		"studio.slack_binding_for_actor(text,text)",
		"studio.workload_identity_lookup(text)",
		"studio.workload_identity_issue(text,text,text,text,timestamptz)",
		"studio.workload_identity_revoke(text)",
		"studio.grant_subject_check(text,text,text)",
		"studio.ceremony_consume(text,text,text)",
	} {
		check("function", fn, "EXECUTE", true)
	}
	// K1 remediation: no studio function may be PUBLIC executable.
	// has_function_privilege answers true via PUBLIC inheritance, so
	// the rows above pass vacuously on a PUBLIC hole (exactly the
	// k1-neon1 failure mode). This loop pins PUBLIC=false directly,
	// including the two trigger functions (uncallable arities, but
	// least privilege all the same).
	for _, fn := range []string{
		"studio.session_lookup(text)",
		"studio.session_create(text,text,text,text,timestamptz)",
		"studio.session_revoke(text)",
		"studio.operator_upsert(text,text,boolean)",
		"studio.operator_offboard(text,text)",
		"studio.invitation_accept(text)",
		"studio.invitation_reactivation_revoke()",
		"studio.automations_freeze()",
		"studio.slack_binding_for_actor(text,text)",
		"studio.workload_identity_lookup(text)",
		"studio.workload_identity_issue(text,text,text,text,timestamptz)",
		"studio.workload_identity_revoke(text)",
		"studio.workload_binding_upsert(text,text,boolean)",
		"studio.grant_subject_check(text,text,text)",
		"studio.ceremony_register(text,text,text,text,text,text,text)",
		"studio.ceremony_consume(text,text,text)",
	} {
		var got bool
		if err := env.owner.QueryRow(ctx,
			`SELECT has_function_privilege('public', $1, 'EXECUTE')`, fn).Scan(&got); err != nil {
			t.Fatalf("function %s PUBLIC check: %v", fn, err)
		}
		if got {
			t.Errorf("function %s EXECUTE: PUBLIC holds it (want revoked)", fn)
		}
	}
	check("function", "studio.operator_upsert(text,text,boolean)", "EXECUTE", false)
	check("function", "studio.workload_binding_upsert(text,text,boolean)", "EXECUTE", false)
	check("function", "studio.ceremony_register(text,text,text,text,text,text,text)", "EXECUTE", false)
	check("schema", "studio", "USAGE", true)
	check("schema", "app", "USAGE", true)
	var liveConn, testConn bool
	if err := env.owner.QueryRow(ctx,
		`SELECT has_database_privilege($1, current_database(), 'CONNECT')`, live).Scan(&liveConn); err != nil {
		t.Fatal(err)
	}
	if err := env.owner.QueryRow(ctx,
		`SELECT has_database_privilege($1, current_database(), 'CONNECT')`, test).Scan(&testConn); err != nil {
		t.Fatal(err)
	}
	if !testConn {
		t.Error("test role lacks CONNECT on the run database")
	}
	t.Logf("live CONNECT on run database: %v (informational; tests never dial it)", liveConn)
	if t.Failed() {
		t.Logf("function ACL state:\n%s", dumpFunctionACLs(ctx, env.owner))
	}
}
