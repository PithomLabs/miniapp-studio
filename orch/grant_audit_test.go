package orch

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// verbGrants maps each orch table to the privileges its API verbs need.
// Human-maintained contract: adding an API verb requires extending this
// table first, so grant coverage is a conscious decision, never an
// accident. Per-verb mapping:
//
//	journal: Append INSERT, ListSince SELECT.
//	outbox: Enqueue INSERT, Claim SELECT+UPDATE, Done/Fail UPDATE, Purge DELETE.
//	leases: Acquire INSERT+UPDATE, Verify SELECT, Release DELETE.
//	dedup: TryInsert INSERT, Get SELECT, Purge DELETE.
//	freeze: IsFrozen SELECT, Set INSERT+UPDATE, Clear DELETE.
//	budgets: SetCeiling INSERT+UPDATE, TryConsume SELECT+UPDATE.
//	unknown: Record INSERT, Reconcile UPDATE, ListOpen SELECT.
//	bridge_lifecycle: Register INSERT+UPDATE, SetState UPDATE, CheckConnection SELECT.
var verbGrants = map[string][]string{
	"studio.orch_journal":     {"SELECT", "INSERT"},
	"studio.orch_outbox":      {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"studio.orch_leases":      {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"studio.orch_dedup":       {"SELECT", "INSERT", "DELETE"},
	"studio.orch_freeze":      {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"studio.orch_budgets":     {"SELECT", "INSERT", "UPDATE"},
	"studio.orch_unknown":     {"SELECT", "INSERT", "UPDATE"},
	"studio.bridge_lifecycle": {"SELECT", "INSERT", "UPDATE"},
}

var grantRe = regexp.MustCompile(`(?i)GRANT\s+([\w,\s]+?)\s+ON\s+(studio\.\w+)\s+TO\s+(\w+)`)

// TestGrantCoverage audits migration files: every orch table's granted
// privileges must cover its API verbs, granted only to studio_app. DB-free
// by construction — it would have caught the missing orch_leases DELETE.
func TestGrantCoverage(t *testing.T) {
	dir := filepath.Join("..", "store", "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	granted := map[string]map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range grantRe.FindAllStringSubmatch(string(raw), -1) {
			table, grantee := m[2], m[3]
			if _, ok := verbGrants[table]; !ok {
				continue
			}
			if grantee != "studio_app" {
				t.Errorf("%s grants %s to %q, want studio_app only", e.Name(), table, grantee)
			}
			if granted[table] == nil {
				granted[table] = map[string]bool{}
			}
			for _, p := range strings.Split(m[1], ",") {
				granted[table][strings.ToUpper(strings.TrimSpace(p))] = true
			}
		}
	}
	for table, want := range verbGrants {
		for _, p := range want {
			if !granted[table][p] {
				t.Errorf("%s missing %s grant (have %v)", table, p, granted[table])
			}
		}
	}
}

// TestFreezeGlobalPolicy pins the global-freeze visibility design, which no
// app-role test can execute (global rows are writable only out-of-band by
// design, and run databases are provisioned fresh per process, so no test
// fixture can precede them). The migration text IS the mechanism: reads
// open to all tenants, writes tenant-scoped, scope/tenant coupling
// constrained. Any edit trips this test — applied migrations are frozen.
func TestFreezeGlobalPolicy(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "store", "migrations", "000040_orch_freeze.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, want := range []string{
		"CREATE POLICY freeze_read ON studio.orch_freeze FOR SELECT USING (true)",
		"CREATE POLICY freeze_write ON studio.orch_freeze FOR ALL",
		"USING (scope_kind = 'tenant' AND tenant_id = current_setting('app.tenant_id', true))",
		"WITH CHECK (scope_kind = 'tenant' AND tenant_id = current_setting('app.tenant_id', true))",
		"(scope_kind = 'global' AND tenant_id = '')",
		"(scope_kind = 'tenant' AND tenant_id = scope_id AND tenant_id <> '')",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("000040 missing %q", want)
		}
	}
}
