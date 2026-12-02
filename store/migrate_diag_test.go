package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// testReadMigrationFile reads the on-disk migration source for the
// embed-vs-disk freshness comparison. Test-only.
func testReadMigrationFile(t *testing.T, name string) ([]byte, error) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("cannot locate test source")
	}
	return os.ReadFile(filepath.Join(filepath.Dir(thisFile), "migrations", name))
}

const locatorFixture = `-- leading comment; with semicolon
CREATE ROLE probe_a;
DO $$ BEGIN
  IF 1 = 1 THEN
    RAISE NOTICE 'semi;colon';
  END IF;
END $$;
GRANT probe_a TO SESSION_USER WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;
`

func TestLocateStatement(t *testing.T) {
	src := []byte(locatorFixture)
	// Position inside statement 1 (CREATE ROLE).
	if idx, _ := locateStatement(src, int32(strings.Index(locatorFixture, "CREATE ROLE")+1)); idx != 1 {
		t.Errorf("CREATE ROLE position maps to statement %d, want 1", idx)
	}
	// Position inside the dollar-quoted DO block: still statement 2,
	// despite interior semicolons.
	if idx, _ := locateStatement(src, int32(strings.Index(locatorFixture, "RAISE NOTICE")+1)); idx != 2 {
		t.Errorf("DO-body position maps to statement %d, want 2", idx)
	}
	// Position inside statement 3.
	if idx, excerpt := locateStatement(src, int32(strings.Index(locatorFixture, "GRANT probe_a")+1)); idx != 3 {
		t.Errorf("GRANT position maps to statement %d, want 3", idx)
	} else if !strings.HasPrefix(excerpt, "GRANT probe_a") {
		t.Errorf("excerpt = %q", excerpt)
	}
	// Out-of-range positions are unmappable, not errors.
	if idx, _ := locateStatement(src, 0); idx != 0 {
		t.Errorf("position 0 maps to %d, want unmappable", idx)
	}
	if idx, _ := locateStatement(src, int32(len(src)+99)); idx != 0 {
		t.Errorf("past-end position maps to %d, want unmappable", idx)
	}
}

type stubVersioner struct{ ver uint }

func (s stubVersioner) Version() (uint, bool, error) { return s.ver, true, nil }

func TestDiagnoseMigrateErr(t *testing.T) {
	pgErr := &pgconn.PgError{
		Severity: "ERROR", Code: "42501", Message: `must be able to SET ROLE "studio_lookup"`,
		Position: 10, Routine: "check_can_set_role",
	}
	// Wrap twice: errors.As must still reach the PgError.
	err := diagnoseMigrateErr(stubVersioner{ver: 2}, "up",
		fmt.Errorf("migration failed: %w", fmt.Errorf("driver: %w", pgErr)))
	msg := err.Error()
	for _, want := range []string{"schema version 2", "dirty=true", "000002_schema.up.sql", "sha256 ",
		"sqlstate=42501", "position=10", "routine=check_can_set_role", "SET ROLE"} {
		if !strings.Contains(msg, want) {
			t.Errorf("diagnostic lacks %q: %s", want, msg)
		}
	}
	// Non-PgError failures still pin version + hash.
	plain := diagnoseMigrateErr(stubVersioner{ver: 1}, "up", errors.New("boom"))
	if !strings.Contains(plain.Error(), "000001_roles.up.sql") || !strings.Contains(plain.Error(), "boom") {
		t.Errorf("plain diagnostic = %q", plain.Error())
	}
}

func TestMigrationDigestMatchesDisk(t *testing.T) {
	// Freshness at test time: embedded bytes equal the source files,
	// so tests below assert on what actually ships.
	for _, ver := range []uint{1, 2} {
		name, sum, raw := migrationDigest(ver)
		if name == "" || sum == "" || len(raw) == 0 {
			t.Fatalf("version %d: no embedded bytes", ver)
		}
		disk, err := testReadMigrationFile(t, name)
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != string(disk) {
			t.Errorf("version %d: embedded bytes drift from source file %s", ver, name)
		}
	}
}

// TestMigrationFunctionOwnershipDiscipline pins the 000027 invariant
// for every migration that touches lookup-owned functions (live
// 42501 on the first 000031 attempt): function DDL/ACL executes
// ONLY between SET ROLE studio_lookup and RESET ROLE, while
// table-owner operations (CREATE TRIGGER, table GRANT/REVOKE)
// stay outside the role block.
func TestMigrationFunctionOwnershipDiscipline(t *testing.T) {
	up, err := testReadMigrationFile(t, "000031_offboard_correction.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	text := string(up)
	setAt := strings.Index(text, "SET ROLE studio_lookup;")
	resetAt := strings.Index(text, "RESET ROLE;")
	if setAt < 0 || resetAt < 0 || resetAt < setAt {
		t.Fatal("000031 up lacks a SET ROLE/RESET ROLE block")
	}
	inside := text[setAt:resetAt]
	outside := text[:setAt] + text[resetAt:]
	for _, want := range []string{"CREATE OR REPLACE FUNCTION studio.invitation_accept", "CREATE OR REPLACE FUNCTION studio.operator_offboard", "GRANT EXECUTE ON FUNCTION studio.invitation_accept"} {
		if !strings.Contains(inside, want) {
			t.Errorf("000031 up: %q outside the role block", want)
		}
	}
	for _, want := range []string{"CREATE TRIGGER operators_reactivation_revoke", "REVOKE DELETE ON studio.invitations", "GRANT UPDATE (revoked_at)"} {
		if !strings.Contains(outside, want) {
			t.Errorf("000031 up: %q inside the role block (table-owner op)", want)
		}
	}
	down, err := testReadMigrationFile(t, "000031_offboard_correction.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	dtext := string(down)
	dset := strings.Index(dtext, "SET ROLE studio_lookup;")
	dreset := strings.Index(dtext, "RESET ROLE;")
	if dset < 0 || dreset < 0 || dreset < dset {
		t.Fatal("000031 down lacks a SET ROLE/RESET ROLE block")
	}
	if !strings.Contains(dtext[dset:dreset], "DROP FUNCTION IF EXISTS studio.operator_offboard") {
		t.Error("000031 down: function drops outside the role block")
	}
	down29, err := testReadMigrationFile(t, "000029_invitations.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	d29 := string(down29)
	s29 := strings.Index(d29, "SET ROLE studio_lookup;")
	r29 := strings.Index(d29, "RESET ROLE;")
	if s29 < 0 || r29 < 0 || r29 < s29 || !strings.Contains(d29[s29:r29], "DROP FUNCTION IF EXISTS studio.invitation_accept") {
		t.Error("000029 down: function drop outside a role block")
	}
}

// grandfatheredFunctionACL is one KNOWN historical violation of the
// function-owner ACL invariant: a bare-migrator function ACL after an
// in-file ownership transfer (silently ineffective — the 000027 Card
// 001 mechanism: permitted via membership, but no effect). kind is
// "direct" (static REVOKE/GRANT) or "dynamic" (the EXECUTE
// format('GRANT ... TO session_user') idiom inside a DO block).
// Each entry names the evidenced repair migration that re-ran the ACL
// under SET ROLE; historical files stay untouched. The test below
// re-proves every named repair on every run, so no entry can become
// a blind spot, and the list grows only beside a named repair
// migration. (Complete as of 000054: the scan flags exactly these
// pairs and no other historical file.)
type grandfatheredFunctionACL struct {
	file, function, kind, repairedBy string
}

var grandfatheredFunctionACLs = []grandfatheredFunctionACL{
	{"000002_schema.up.sql", "studio.session_lookup", "direct", "000027_function_acl_repair.up.sql"},
	{"000002_schema.up.sql", "studio.session_create", "direct", "000027_function_acl_repair.up.sql"},
	{"000002_schema.up.sql", "studio.session_revoke", "direct", "000027_function_acl_repair.up.sql"},
	{"000002_schema.up.sql", "studio.operator_upsert", "direct", "000027_function_acl_repair.up.sql"},
	{"000002_schema.up.sql", "studio.operator_upsert", "dynamic", "000027_function_acl_repair.up.sql"},
	{"000009_lookup_id.up.sql", "studio.session_lookup", "direct", "000027_function_acl_repair.up.sql"},
	{"000029_invitations.up.sql", "studio.invitation_accept", "direct", "000031_offboard_correction.up.sql"},
	{"000047_slack_actor_bindings.up.sql", "studio.slack_binding_for_actor", "direct", "000051_function_acl_repair.up.sql"},
	{"000050_workload_identity.up.sql", "studio.workload_identity_lookup", "direct", "000051_function_acl_repair.up.sql"},
	{"000050_workload_identity.up.sql", "studio.workload_identity_issue", "direct", "000051_function_acl_repair.up.sql"},
	{"000050_workload_identity.up.sql", "studio.workload_identity_revoke", "direct", "000051_function_acl_repair.up.sql"},
	{"000050_workload_identity.up.sql", "studio.workload_binding_upsert", "direct", "000051_function_acl_repair.up.sql"},
	{"000050_workload_identity.up.sql", "studio.workload_binding_upsert", "dynamic", "000051_function_acl_repair.up.sql"},
}

// preFixRegisterBlock pins the exact k2-neon/k2-neon2 defect shape:
// ALTER OWNER followed by a bare-migrator REVOKE plus a misplaced
// dynamic owner-grant. The guard must flag both.
const preFixRegisterBlock = `ALTER FUNCTION studio.ceremony_register(TEXT) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_register(TEXT) FROM PUBLIC;
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ON FUNCTION studio.ceremony_register(TEXT) TO %I', session_user);
END $$;
`

// aclViolation is one function ACL statement executed by a role that
// is not the function's owner at that point in the file.
type aclViolation struct {
	function string
	kind     string // "direct" or "dynamic"
	stmt     string
}

var (
	alterOwnerRe = regexp.MustCompile(`ALTER\s+FUNCTION\s+([^\s(]+)\s*\([^)]*\)\s+OWNER\s+TO\s+([^\s;]+)`)
	aclStmtRe    = regexp.MustCompile(`(?:REVOKE|GRANT)\b[^;]*?\bON FUNCTION\s+([^\s(]+)`)
)

// scanFunctionACLViolations enforces the object-owner execution
// invariant over one migration's SQL: a REVOKE/GRANT ... ON FUNCTION
// statement must execute as the function's owner — directly when the
// migrator still owns it, inside a matching SET ROLE block after an
// ALTER ... OWNER TO transfer. This covers BOTH static statements and
// dynamic owner-grants (the EXECUTE format('GRANT ... TO session_user')
// idiom inside DO blocks — k2-neon2 proved misplacement there fails
// just as loudly); comments are stripped. Function identity is the
// lowercased qualified name (no same-name overloads with split
// ownership exist in-tree). Ownership is tracked IN-FILE only: a
// later file's ACL on an earlier-transferred function (e.g. 000026's
// no-op REVOKE of a never-held grant) is out of scope by design.
func scanFunctionACLViolations(sql string) []aclViolation {
	upper := strings.ToUpper(sql)
	// Record DO $$ ... END $$; bodies, then blank them (index-aligned
	// with sql) so static scanning skips their contents.
	type doBlock struct {
		start int
		body  string
	}
	var dos []doBlock
	blanked := []byte(sql)
	for {
		start := strings.Index(upper, "DO $$")
		if start < 0 {
			break
		}
		rest := upper[start:]
		endRel := strings.Index(rest, "END $$;")
		if endRel < 0 {
			break
		}
		end := start + endRel + len("END $$;")
		dos = append(dos, doBlock{start: start, body: upper[start:end]})
		for i := start; i < end; i++ {
			blanked[i] = ' '
		}
		upper = strings.ToUpper(string(blanked))
	}
	// Blank -- comments line-wise (DO bodies already gone). Blanking
	// (not cutting) preserves byte offsets: DO-span starts recorded
	// above stay valid in utext space.
	lines := strings.Split(string(blanked), "\n")
	for i, ln := range lines {
		if idx := strings.Index(ln, "--"); idx >= 0 {
			lines[i] = ln[:idx] + strings.Repeat(" ", len(ln)-idx)
		}
	}
	text := strings.Join(lines, "\n")
	utext := strings.ToUpper(text)

	// Owner map: ALTER FUNCTION <name>(...) OWNER TO <role>.
	// Everything below runs in utext space (ToUpper can shift byte
	// offsets for non-ASCII, so text/utext must never mix).
	owners := map[string]string{}
	for _, m := range alterOwnerRe.FindAllStringSubmatch(utext, -1) {
		owners[strings.ToLower(m[1])] = strings.ToLower(m[2])
	}
	// SET ROLE spans (no nesting in-tree).
	roleAt := func(off int) string {
		// Innermost enclosing SET ROLE..RESET ROLE span.
		best := -1
		role := ""
		search := utext
		base := 0
		for {
			rel := strings.Index(search, "SET ROLE ")
			if rel < 0 {
				break
			}
			abs := base + rel
			if abs > off {
				break
			}
			tail := search[rel+len("SET ROLE "):]
			semi := strings.Index(tail, ";")
			if semi < 0 {
				break
			}
			r := strings.ToLower(strings.TrimSpace(tail[:semi]))
			resetRel := strings.Index(search[rel:], "RESET ROLE;")
			end := len(utext)
			if resetRel >= 0 {
				end = abs + resetRel + len("RESET ROLE;")
			}
			if off < end && abs > best {
				best, role = abs, r
			}
			base = abs + 1
			search = utext[base:]
		}
		return role
	}
	var out []aclViolation
	for _, loc := range aclStmtRe.FindAllStringSubmatchIndex(utext, -1) {
		name := strings.ToLower(utext[loc[2]:loc[3]])
		owner, transferred := owners[name]
		if !transferred {
			continue // migrator-owned: direct execution allowed.
		}
		if roleAt(loc[0]) != owner {
			out = append(out, aclViolation{function: name, kind: "direct", stmt: strings.TrimSpace(utext[loc[0]:loc[1]])})
		}
	}
	// Dynamic owner-grants: a DO body containing both a GRANT ...
	// ON FUNCTION <fn> and the session_user target executes that
	// grant with the role active at the DO block. Postcondition and
	// helper DOs (no session_user grant) never match.
	for _, d := range dos {
		if !strings.Contains(d.body, "SESSION_USER") {
			continue
		}
		for _, m := range aclStmtRe.FindAllStringSubmatch(d.body, -1) {
			name := strings.ToLower(m[1])
			owner, transferred := owners[name]
			if !transferred {
				continue
			}
			if roleAt(d.start) != owner {
				out = append(out, aclViolation{function: name, kind: "dynamic", stmt: "DO GRANT " + name + " TO session_user"})
			}
		}
	}
	return out
}

func TestMigrationFunctionOwnerACLDiscipline(t *testing.T) {
	// 1. Detection proof: the pinned pre-fix defect shape flags BOTH
	// the bare REVOKE and the misplaced dynamic grant.
	got := scanFunctionACLViolations(preFixRegisterBlock)
	if len(got) != 2 {
		t.Fatalf("guard must flag 2 violations, got %v", got)
	}
	kinds := map[string]bool{}
	for _, v := range got {
		if v.function != "studio.ceremony_register" {
			t.Fatalf("guard flagged wrong function: %v", got)
		}
		kinds[v.kind] = true
	}
	if !kinds["direct"] || !kinds["dynamic"] {
		t.Fatalf("guard must flag direct+dynamic, got %v", got)
	}
	// The corrected shape (000051: both inside SET ROLE) passes.
	fixed := strings.Replace(preFixRegisterBlock,
		"REVOKE ALL ON FUNCTION",
		"SET ROLE studio_lookup;\nREVOKE ALL ON FUNCTION", 1) + "RESET ROLE;\n"
	if v := scanFunctionACLViolations(fixed); len(v) != 0 {
		t.Fatalf("guard flags the corrected shape: %v", v)
	}

	// 2. Scan every up-migration.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(thisFile), "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{}
	for _, a := range grandfatheredFunctionACLs {
		allowed[a.file+"\x00"+a.function+"\x00"+a.kind] = true
	}
	seenAllowed := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		raw, err := testReadMigrationFile(t, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range scanFunctionACLViolations(string(raw)) {
			key := name + "\x00" + v.function + "\x00" + v.kind
			if allowed[key] {
				seenAllowed[key] = true
				continue
			}
			t.Errorf("%s: function ACL by non-owner %q", name, v.stmt)
		}
	}
	// 3. Each grandfather entry must still be live (stale entries fail
	// loudly instead of lingering), and its named repair must exist
	// under the correct owner context — never a blind spot. Direct
	// entries are repaired by an in-role REVOKE; dynamic entries by
	// an in-role GRANT of the exact owner-grant (static or dynamic
	// form) — never a broad exception for the file or function.
	for _, a := range grandfatheredFunctionACLs {
		key := a.file + "\x00" + a.function + "\x00" + a.kind
		if !seenAllowed[key] {
			t.Errorf("stale grandfather entry %v: violation gone, remove it", a)
			continue
		}
		raw, err := testReadMigrationFile(t, a.repairedBy)
		if err != nil {
			t.Fatal(err)
		}
		utext := strings.ToUpper(string(raw))
		setAt := strings.Index(utext, "SET ROLE STUDIO_LOOKUP;")
		resetAt := strings.Index(utext, "RESET ROLE;")
		if setAt < 0 || resetAt < 0 || resetAt < setAt {
			t.Errorf("%s: no SET ROLE studio_lookup block", a.repairedBy)
			continue
		}
		inRole := utext[setAt:resetAt]
		fn := strings.ToUpper(a.function)
		switch a.kind {
		case "direct":
			if !strings.Contains(inRole, "REVOKE ALL ON FUNCTION "+fn) {
				t.Errorf("%s: named REVOKE repair of %s missing from SET ROLE block", a.repairedBy, a.function)
			}
		case "dynamic":
			// The exact owner-grant: GRANT ... ON FUNCTION <fn>
			// resolving to the migrating owner (TO SESSION_USER
			// statically, or TO %I', session_user dynamically).
			grantAt := strings.Index(inRole, "GRANT EXECUTE ON FUNCTION "+fn)
			if grantAt < 0 {
				grantAt = strings.Index(inRole, "GRANT ALL ON FUNCTION "+fn)
			}
			if grantAt < 0 {
				t.Errorf("%s: named GRANT repair of %s missing from SET ROLE block", a.repairedBy, a.function)
				continue
			}
			window := inRole[grantAt:]
			if semi := strings.Index(window, ";"); semi >= 0 {
				window = window[:semi]
			}
			if !strings.Contains(window, "SESSION_USER") {
				t.Errorf("%s: GRANT repair of %s does not target the migrating owner", a.repairedBy, a.function)
			}
		default:
			t.Errorf("unknown grandfather kind %q", a.kind)
		}
	}
}
