// Package store governs SOS persistence; this file is the
// promotion operator (W9/V2P3-03, ADR-0012): the governed
// manifest → import → verify path promoting SOS authority
// rows from local Docker to a Neon branch. It enforces:
// schema-revision match, exact column-set pins (any drift
// fails closed for operator review), byte-identity import
// (no triggers may skew the 7 tables — verified at author
// time, re-asserted by checksum verify), idempotent resume,
// explicit per-table conflict policy (refuse /
// keep-destination / take-source-with-audit — no silent
// winner), FK expectations, and a cooperating-writer freeze
// (advisory lock + CheckPromotionFreeze; non-cooperating
// writers are caught by reverify-abort, never trusted).
//
// What it is NOT: it performs NO production cutover (no
// authority flip exists in this file — the rehearsal proves
// mechanics on disposable branches; production cutover is a
// separately authorized operation). It moves NO business
// rows and NO auth material (webauthn excluded by the
// table allowlist, not by filter). Tenant isolation rides
// EXPLICIT tenant_id predicates (auditable under any role),
// with RLS context armed via InTenantTx as defense in
// depth. Canonical checksums pin session determinism
// (TIMEZONE UTC + extra_float_digits) so no session config
// can skew source-vs-dest comparison.
package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PromotionManifestVersion pins the manifest format.
const PromotionManifestVersion = "studio-promotion/v1"

// Conflict policies (ADR-0012, explicit per table).
const (
	ConflictRefuse          = "refuse"
	ConflictKeepDestination = "keep-destination"
	ConflictTakeSource      = "take-source"
)

// PromotionTable pins one SOS table: dependency order,
// tenant-scoped PK, and the EXACT column set (preflight
// enforces set equality — a migration touching these
// tables fails the operator closed until the pin is
// reviewed + updated; silent column drops are impossible).
type PromotionTable struct {
	Name    string
	PK      []string
	Columns []string
}

// PromotionTables is the closed SOS authority set in
// dependency order (projects → intents → plans first: the
// only FK chain). webauthn_credentials is absent BY
// ALLOWLIST (auth material never travels).
var PromotionTables = []PromotionTable{
	{Name: "studio.projects", PK: []string{"id"},
		Columns: []string{"tenant_id", "id", "name", "workspace", "profile", "created_at", "updated_at", "version"}},
	{Name: "studio.intents", PK: []string{"id"},
		Columns: []string{"tenant_id", "id", "project_id", "title", "narrative", "business_ctx", "contract_rev", "ir", "state", "created_at", "updated_at", "version", "digest", "idempotency_key"}},
	{Name: "studio.plans", PK: []string{"id"},
		Columns: []string{"tenant_id", "id", "intent_id", "version", "markdown", "plan_digest", "classes", "capabilities", "budget_minor", "summary", "state", "created_at", "updated_at", "idempotency_key", "contract_rev"}},
	{Name: "studio.approval_requests", PK: []string{"id"},
		Columns: []string{"tenant_id", "id", "project_id", "subject_type", "subject_id", "subject_digest", "scopes", "state", "approver", "decided_at", "expires_at", "idempotency_key", "created_at", "updated_at"}},
	{Name: "studio.skill_versions", PK: []string{"name", "version"},
		Columns: []string{"tenant_id", "name", "version", "fingerprint", "git_rev", "summary", "placement", "framework_min", "activated", "metadata", "created_at"}},
	{Name: "studio.capability_grants", PK: []string{"id"},
		Columns: []string{"tenant_id", "id", "subject_type", "subject_id", "object", "operations", "state", "expires_at", "ceremony_ref", "created_by", "created_at", "updated_at", "revoked_at", "version"}},
	{Name: "studio.orch_budgets", PK: []string{"scope", "unit"},
		Columns: []string{"tenant_id", "scope", "unit", "ceiling", "consumed", "updated_at"}},
}

// PromotionScope is one table's manifest entry: stable IDs,
// count, and canonical checksum.
type PromotionScope struct {
	Table    string   `json:"table"`
	IDs      []string `json:"stable_ids"`
	Count    int      `json:"count"`
	Checksum string   `json:"checksum"`
}

// PromotionManifest is the ADR-0012 manifest (versioned,
// checksummed, tamper-evident).
type PromotionManifest struct {
	Version   string            `json:"manifest_version"`
	Tenant    string            `json:"tenant"`
	SourceRev uint              `json:"source_schema_revision"`
	DestRev   uint              `json:"dest_schema_revision"`
	Scopes    []PromotionScope  `json:"scopes"`
	IdemKey   string            `json:"idem_key"`
	Conflicts map[string]string `json:"conflict_policy"`
	BuiltAt   time.Time         `json:"built_at"`
	Digest    string            `json:"manifest_digest"`
}

// manifestSeal is the canonical sealed payload (struct
// order fixes the bytes). BuiltAt is PROVENANCE (outside
// the seal): identical content rebuilt later must digest
// identically, or idempotent resume would false-conflict
// against its own record.
type manifestSeal struct {
	Version   string            `json:"manifest_version"`
	Tenant    string            `json:"tenant"`
	SourceRev uint              `json:"source_schema_revision"`
	DestRev   uint              `json:"dest_schema_revision"`
	Scopes    []PromotionScope  `json:"scopes"`
	IdemKey   string            `json:"idem_key"`
	Conflicts map[string]string `json:"conflict_policy"`
}

// Seal computes the manifest digest (idempotent).
func (m *PromotionManifest) Seal() {
	raw, _ := json.Marshal(manifestSeal{
		Version: m.Version, Tenant: m.Tenant,
		SourceRev: m.SourceRev, DestRev: m.DestRev,
		Scopes: m.Scopes, IdemKey: m.IdemKey,
		Conflicts: m.Conflicts,
	})
	sum := sha256.Sum256(raw)
	m.Digest = "sha256:" + hex.EncodeToString(sum[:])
}

// VerifyDigest recomputes and refuses tampering.
func (m PromotionManifest) VerifyDigest() error {
	c := m
	c.Digest = ""
	c.Seal()
	if c.Digest != m.Digest {
		return &PromotionRefusal{Code: "manifest-tampered", Reason: "manifest digest does not recompute"}
	}
	return nil
}

// Overwrite records one take-source replacement (audit trail).
type Overwrite struct {
	Table string `json:"table"`
	ID    string `json:"id"`
}

// PromotionRefusal is a typed operator refusal.
type PromotionRefusal struct {
	Code   string
	Reason string
}

func (e *PromotionRefusal) Error() string {
	return fmt.Sprintf("promotion: %s: %s", e.Code, e.Reason)
}

// FreezeHeld reports a fenced concurrent attempt.
type FreezeHeld struct {
	Tenant string
}

func (e *FreezeHeld) Error() string {
	return fmt.Sprintf("promotion: tenant %s frozen for promotion (concurrent writer fenced)", e.Tenant)
}

// promoTx runs fn in a tenant-armed txn with deterministic
// session settings (UTC + float rendering pinned —
// checksums must not depend on server config).
func promoTx(ctx context.Context, pool *pgxpool.Pool, tenant string, fn func(pgx.Tx) error) error {
	return InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL TIMEZONE TO 'UTC'`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SET LOCAL extra_float_digits = 1`); err != nil {
			return err
		}
		return fn(tx)
	})
}

// FreezePromotion holds the tenant's promotion freeze
// (advisory session lock on a dedicated conn — the conn is
// held until release). Non-blocking: an already-frozen
// tenant refuses with FreezeHeld (no queueing — explicit).
// Release is idempotent.
func FreezePromotion(ctx context.Context, pool *pgxpool.Pool, tenant string) (release func(), err error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	var got bool
	err = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext('promotion-freeze'), hashtext($1))`, tenant).Scan(&got)
	if err != nil {
		conn.Release()
		return nil, err
	}
	if !got {
		conn.Release()
		return nil, &FreezeHeld{Tenant: tenant}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock(hashtext('promotion-freeze'), hashtext($1))`, tenant)
			conn.Release()
		})
	}, nil
}

// CheckPromotionFreeze probes the freeze (cooperating
// writers call this; held → FreezeHeld, free → nil). The
// probe lock is released immediately (never leaks onto a
// pooled conn).
func CheckPromotionFreeze(ctx context.Context, pool *pgxpool.Pool, tenant string) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext('promotion-freeze'), hashtext($1))`, tenant).Scan(&got); err != nil {
		return err
	}
	if !got {
		return &FreezeHeld{Tenant: tenant}
	}
	_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock(hashtext('promotion-freeze'), hashtext($1))`, tenant)
	return nil
}

// scopeWhere builds the canonical scope for a table: stable
// IDs + count + sha256 over to_jsonb rows in PK order with
// 0x00 separators (BYTE-IDENTICAL to the V2P1-08 prototype
// scheme — verify compares across ends). idFilter restricts
// to manifest IDs (keep-destination subset verify); nil
// scans the whole tenant slice.
func scopeWhere(ctx context.Context, tx pgx.Tx, tbl PromotionTable, tenant string, idFilter map[string]bool) (PromotionScope, error) {
	var zero PromotionScope
	order := strings.Join(tbl.PK, ", ")
	q := fmt.Sprintf(`SELECT to_jsonb(t.*)::text FROM %s t WHERE tenant_id = $1 ORDER BY %s`, tbl.Name, order)
	rows, err := tx.Query(ctx, q, tenant)
	if err != nil {
		return zero, err
	}
	defer rows.Close()
	h := sha256.New()
	var ids []string
	count := 0
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return zero, err
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			return zero, err
		}
		parts := []string{}
		for _, col := range tbl.PK {
			parts = append(parts, fmt.Sprintf("%v", obj[col]))
		}
		id := strings.Join(parts, "|")
		if idFilter != nil && !idFilter[id] {
			continue
		}
		ids = append(ids, id)
		h.Write([]byte(raw))
		h.Write([]byte{0})
		count++
	}
	if err := rows.Err(); err != nil {
		return zero, err
	}
	if ids == nil {
		ids = []string{}
	}
	return PromotionScope{Table: tbl.Name, IDs: ids, Count: count, Checksum: "sha256:" + hex.EncodeToString(h.Sum(nil))}, nil
}

// BuildPromotionManifest builds the sealed manifest from
// source (schema match-or-refuse against the EXPECTED dest
// rev — preflight re-verifies the live dest before import).
func BuildPromotionManifest(ctx context.Context, src *pgxpool.Pool, tenant string, destRev uint, idemKey string, conflicts map[string]string) (PromotionManifest, error) {
	var zero PromotionManifest
	if tenant == "" || idemKey == "" {
		return zero, &PromotionRefusal{Code: "manifest", Reason: "tenant and idempotency key required"}
	}
	srcRev, dirty, err := CurrentVersion(ctx, src)
	if err != nil || dirty {
		return zero, &PromotionRefusal{Code: "schema-mismatch", Reason: fmt.Sprintf("source rev unreadable/dirty: %v", err)}
	}
	if srcRev != destRev {
		return zero, &PromotionRefusal{Code: "schema-mismatch", Reason: fmt.Sprintf("source rev %d != expected dest rev %d", srcRev, destRev)}
	}
	pol := map[string]string{}
	for _, tbl := range PromotionTables {
		pol[tbl.Name] = ConflictRefuse
	}
	for table, p := range conflicts {
		if _, ok := pol[table]; !ok {
			return zero, &PromotionRefusal{Code: "manifest", Reason: fmt.Sprintf("conflict policy for unknown table %q", table)}
		}
		if p != ConflictRefuse && p != ConflictKeepDestination && p != ConflictTakeSource {
			return zero, &PromotionRefusal{Code: "manifest", Reason: fmt.Sprintf("unknown conflict policy %q for %s", p, table)}
		}
		pol[table] = p
	}
	man := PromotionManifest{
		Version: PromotionManifestVersion, Tenant: tenant,
		SourceRev: srcRev, DestRev: destRev,
		IdemKey: idemKey, Conflicts: pol, BuiltAt: time.Now().UTC(),
	}
	err = promoTx(ctx, src, tenant, func(tx pgx.Tx) error {
		for _, tbl := range PromotionTables {
			sc, err := scopeWhere(ctx, tx, tbl, tenant, nil)
			if err != nil {
				return err
			}
			man.Scopes = append(man.Scopes, sc)
		}
		return nil
	})
	if err != nil {
		return zero, err
	}
	man.Seal()
	return man, nil
}

// tableByName resolves the pin (manifest tables are trusted
// only after VerifyDigest + pin membership).
func tableByName(name string) (PromotionTable, bool) {
	for _, tbl := range PromotionTables {
		if tbl.Name == name {
			return tbl, true
		}
	}
	return PromotionTable{}, false
}

// listIDs returns the tenant's composite PK IDs for a table.
func listIDs(ctx context.Context, tx pgx.Tx, tbl PromotionTable, tenant string) (map[string]bool, error) {
	cols := strings.Join(tbl.PK, ", ")
	rows, err := tx.Query(ctx, fmt.Sprintf(`SELECT %s FROM %s WHERE tenant_id = $1`, cols, tbl.Name), tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		parts := make([]string, 0, len(vals))
		for _, v := range vals {
			parts = append(parts, fmt.Sprintf("%v", v))
		}
		out[strings.Join(parts, "|")] = true
	}
	return out, rows.Err()
}

// pinColumns enforces the exact column-set pin (presence AND
// absence — drift in either direction fails closed for
// operator review, never silently).
func pinColumns(ctx context.Context, tx pgx.Tx, tbl PromotionTable) error {
	bare := strings.TrimPrefix(tbl.Name, "studio.")
	rows, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'studio' AND table_name = $1`, bare)
	if err != nil {
		return err
	}
	defer rows.Close()
	live := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return err
		}
		live[c] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	want := map[string]bool{}
	for _, c := range tbl.Columns {
		want[c] = true
	}
	var missing, extra []string
	for c := range want {
		if !live[c] {
			missing = append(missing, c)
		}
	}
	for c := range live {
		if !want[c] {
			extra = append(extra, c)
		}
	}
	if len(missing) != 0 || len(extra) != 0 {
		sort.Strings(missing)
		sort.Strings(extra)
		return &PromotionRefusal{Code: "schema-drift", Reason: fmt.Sprintf(
			"%s columns drifted (missing %v, extra %v) — operator pin needs review", tbl.Name, missing, extra)}
	}
	return nil
}

// PreflightPromotion verifies the destination BEFORE any
// write: manifest seal, live dest rev, exact column pins,
// and per-table conflict rule (refuse: dest rows must be a
// SUBSET of manifest IDs — empty normally, own-partial on
// resume; anything foreign aborts). Reads only.
func PreflightPromotion(ctx context.Context, dst *pgxpool.Pool, tenant string, man PromotionManifest) error {
	if err := man.VerifyDigest(); err != nil {
		return err
	}
	if tenant == "" || tenant != man.Tenant {
		return &PromotionRefusal{Code: "manifest", Reason: "preflight tenant must match the manifest"}
	}
	live, dirty, err := CurrentVersion(ctx, dst)
	if err != nil || dirty {
		return &PromotionRefusal{Code: "schema-mismatch", Reason: fmt.Sprintf("dest rev unreadable/dirty: %v", err)}
	}
	if live != man.DestRev {
		return &PromotionRefusal{Code: "schema-mismatch", Reason: fmt.Sprintf("dest rev %d != manifest dest rev %d", live, man.DestRev)}
	}
	manIDs := map[string]map[string]bool{}
	for _, sc := range man.Scopes {
		set := map[string]bool{}
		for _, id := range sc.IDs {
			set[id] = true
		}
		manIDs[sc.Table] = set
	}
	return promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
		for _, tbl := range PromotionTables {
			if err := pinColumns(ctx, tx, tbl); err != nil {
				return err
			}
			if man.Conflicts[tbl.Name] != ConflictRefuse {
				continue
			}
			have, err := listIDs(ctx, tx, tbl, tenant)
			if err != nil {
				return err
			}
			for id := range have {
				if !manIDs[tbl.Name][id] {
					return &PromotionRefusal{Code: "conflict", Reason: fmt.Sprintf(
						"%s holds foreign row %q under refuse policy (abort — never partial)", tbl.Name, id)}
				}
			}
		}
		return nil
	})
}

// ImportHooks carries fault injection (tests only; nil in prod).
type ImportHooks struct {
	// AfterTable runs after each table txn commits (return
	// non-nil to simulate a crash there).
	AfterTable func(table string) error
}

// ensurePromoRecord creates (or validates for resume) the
// promotions row: same key + same digest → proceed (converge
// or resume); same key + different digest → foreign
// promotion conflict (refuse, never merge).
func ensurePromoRecord(ctx context.Context, tx pgx.Tx, tenant string, man PromotionManifest) error {
	raw, _ := json.Marshal(man)
	if _, err := tx.Exec(ctx, `INSERT INTO studio.promotions
		(tenant_id, idem_key, manifest, manifest_digest, status)
		VALUES ($1, $2, $3, $4, 'in-progress')
		ON CONFLICT (tenant_id, idem_key) DO NOTHING`,
		tenant, man.IdemKey, string(raw), man.Digest); err != nil {
		return err
	}
	var digest, status string
	if err := tx.QueryRow(ctx, `SELECT manifest_digest, status FROM studio.promotions
		WHERE tenant_id = $1 AND idem_key = $2`, tenant, man.IdemKey).Scan(&digest, &status); err != nil {
		return err
	}
	if digest != man.Digest {
		return &PromotionRefusal{Code: "conflict", Reason: fmt.Sprintf(
			"key %q already records a different manifest (foreign promotion — refuse, never merge)", man.IdemKey)}
	}
	return nil
}

// ImportPromotion copies manifest rows source → dest, one
// table per txn in dependency order (crash-safe: re-run
// converges via ON CONFLICT). Returns rows actually
// written. Refuse/keep use DO NOTHING (dest wins ties);
// take-source overwrites + appends to the overwrite trail
// (deduped across re-runs).
func ImportPromotion(ctx context.Context, src, dst *pgxpool.Pool, tenant string, man PromotionManifest, hooks *ImportHooks) (int, error) {
	if err := man.VerifyDigest(); err != nil {
		return 0, err
	}
	if tenant == "" || tenant != man.Tenant {
		return 0, &PromotionRefusal{Code: "manifest", Reason: "import tenant must match the manifest"}
	}
	for _, sc := range man.Scopes {
		if _, ok := tableByName(sc.Table); !ok {
			return 0, &PromotionRefusal{Code: "manifest", Reason: fmt.Sprintf("manifest covers non-allowlisted table %q", sc.Table)}
		}
	}
	total := 0
	for _, tbl := range PromotionTables {
		// Source read (own txn). Values travel as TEXT:
		// native pgx decode→re-encode mangles JSONB (it
		// decodes to bytes, which re-insert as BYTEA);
		// text round-trips every column type here
		// (timestamptz/jsonb/arrays included — UTC pinned)
		// via assignment casts, and the checksum verify
		// proves transport fidelity (any skew fails
		// loudly, never silently).
		var rowsOut [][]any
		err := promoTx(ctx, src, tenant, func(tx pgx.Tx) error {
			textCols := make([]string, 0, len(tbl.Columns))
			for _, c := range tbl.Columns {
				textCols = append(textCols, c+"::text")
			}
			order := strings.Join(tbl.PK, ", ")
			rows, err := tx.Query(ctx, fmt.Sprintf(`SELECT %s FROM %s WHERE tenant_id = $1 ORDER BY %s`,
				strings.Join(textCols, ", "), tbl.Name, order), tenant)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				vals, err := rows.Values()
				if err != nil {
					return err
				}
				rowsOut = append(rowsOut, vals)
			}
			return rows.Err()
		})
		if err != nil {
			return total, err
		}
		// Dest write (own txn).
		policy := man.Conflicts[tbl.Name]
		if policy == "" {
			policy = ConflictRefuse
		}
		err = promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
			if err := ensurePromoRecord(ctx, tx, tenant, man); err != nil {
				return err
			}
			placeholders := make([]string, 0, len(tbl.Columns))
			for i := range tbl.Columns {
				placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
			}
			conflictCols := append([]string{"tenant_id"}, tbl.PK...)
			stmt := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO NOTHING`,
				tbl.Name, strings.Join(tbl.Columns, ", "), strings.Join(placeholders, ", "),
				strings.Join(conflictCols, ", "))
			var updateCols []string
			if policy == ConflictTakeSource {
				pkSet := map[string]bool{"tenant_id": true}
				for _, c := range tbl.PK {
					pkSet[c] = true
				}
				for _, c := range tbl.Columns {
					if !pkSet[c] {
						updateCols = append(updateCols, fmt.Sprintf("%s = EXCLUDED.%s", c, c))
					}
				}
				stmt = fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO UPDATE SET %s`,
					tbl.Name, strings.Join(tbl.Columns, ", "), strings.Join(placeholders, ", "),
					strings.Join(conflictCols, ", "), strings.Join(updateCols, ", "))
			}
			pkIdx := map[string]int{}
			for i, c := range tbl.Columns {
				pkIdx[c] = i
			}
			// Pre-existing IDs: the trail records true
			// OVERWRITES (conflict-updates), never fresh
			// inserts (both report RowsAffected 1).
			var preIDs map[string]bool
			if policy == ConflictTakeSource {
				var err error
				preIDs, err = listIDs(ctx, tx, tbl, tenant)
				if err != nil {
					return err
				}
			}
			var trail []Overwrite
			for _, vals := range rowsOut {
				tag, err := tx.Exec(ctx, stmt, vals...)
				if err != nil {
					return err
				}
				total += int(tag.RowsAffected())
				if policy == ConflictTakeSource && tag.RowsAffected() == 1 {
					parts := make([]string, 0, len(tbl.PK))
					for _, c := range tbl.PK {
						parts = append(parts, fmt.Sprintf("%v", vals[pkIdx[c]]))
					}
					if id := strings.Join(parts, "|"); preIDs[id] {
						trail = append(trail, Overwrite{Table: tbl.Name, ID: id})
					}
				}
			}
			if len(trail) != 0 {
				return mergeOverwrites(ctx, tx, tenant, man.IdemKey, trail)
			}
			return nil
		})
		if err != nil {
			return total, err
		}
		if hooks != nil && hooks.AfterTable != nil {
			if err := hooks.AfterTable(tbl.Name); err != nil {
				return total, err
			}
		}
	}
	return total, nil
}

// mergeOverwrites appends take-source replacements to the
// promotion trail (deduped: re-runs never double-record).
func mergeOverwrites(ctx context.Context, tx pgx.Tx, tenant, idemKey string, add []Overwrite) error {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT overwritten FROM studio.promotions
		WHERE tenant_id = $1 AND idem_key = $2`, tenant, idemKey).Scan(&raw); err != nil {
		return err
	}
	var have []Overwrite
	if err := json.Unmarshal(raw, &have); err != nil {
		return err
	}
	seen := map[Overwrite]bool{}
	for _, o := range have {
		seen[o] = true
	}
	for _, o := range add {
		if !seen[o] {
			seen[o] = true
			have = append(have, o)
		}
	}
	merged, _ := json.Marshal(have)
	_, err := tx.Exec(ctx, `UPDATE studio.promotions SET overwritten = $3
		WHERE tenant_id = $1 AND idem_key = $2`, tenant, idemKey, string(merged))
	return err
}

// VerifyPromotion re-reads dest and proves the promotion:
// per-table IDs + count + checksum (full slice, or the
// manifest-ID subset under keep-destination) plus FK
// expectations on the PROMOTED copy (plans→intents,
// intents→projects, approval digests live-matched).
// Anything off refuses — a promotion is all-or-nothing,
// never partial.
func VerifyPromotion(ctx context.Context, dst *pgxpool.Pool, tenant string, man PromotionManifest) error {
	if err := man.VerifyDigest(); err != nil {
		return err
	}
	if tenant == "" || tenant != man.Tenant {
		return &PromotionRefusal{Code: "manifest", Reason: "verify tenant must match the manifest"}
	}
	want := map[string]PromotionScope{}
	for _, sc := range man.Scopes {
		want[sc.Table] = sc
	}
	if err := promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
		for _, tbl := range PromotionTables {
			sc, ok := want[tbl.Name]
			if !ok {
				return &PromotionRefusal{Code: "manifest", Reason: fmt.Sprintf("manifest lacks scope for %s", tbl.Name)}
			}
			var filter map[string]bool
			if man.Conflicts[tbl.Name] == ConflictKeepDestination {
				filter = map[string]bool{}
				for _, id := range sc.IDs {
					filter[id] = true
				}
			}
			got, err := scopeWhere(ctx, tx, tbl, tenant, filter)
			if err != nil {
				return err
			}
			if got.Count != sc.Count || got.Checksum != sc.Checksum || !sameIDs(got.IDs, sc.IDs) {
				which := "checksum"
				if got.Count != sc.Count {
					which = fmt.Sprintf("count %d != %d", got.Count, sc.Count)
				} else if !sameIDs(got.IDs, sc.IDs) {
					which = "stable-id set"
				}
				return &PromotionRefusal{Code: "checksum", Reason: fmt.Sprintf(
					"%s mismatch (%s) — promotion incomplete or tampered, never partial", tbl.Name, which)}
			}
		}
		return verifyFK(ctx, tx, tenant)
	}); err != nil {
		return err
	}
	return nil
}

func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// verifyFK checks FK expectations on the promoted copy:
// plans→intents, intents→projects membership plus approval
// subject-digest live match (plan/intent subjects).
// capability/deploy subjects are EXPLICITLY unverifiable
// (no digest anchor defined) — they refuse for operator
// review rather than passing silently.
func verifyFK(ctx context.Context, tx pgx.Tx, tenant string) error {
	intentIDs, err := idSet(ctx, tx, `SELECT id FROM studio.intents WHERE tenant_id = $1`, tenant)
	if err != nil {
		return err
	}
	projectIDs, err := idSet(ctx, tx, `SELECT id FROM studio.projects WHERE tenant_id = $1`, tenant)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id, intent_id FROM studio.plans WHERE tenant_id = $1`, tenant)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, intent string
		if err := rows.Scan(&id, &intent); err != nil {
			return err
		}
		if !intentIDs[intent] {
			return &PromotionRefusal{Code: "fk", Reason: fmt.Sprintf("plan %q intents %q missing from promoted copy", id, intent)}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows2, err := tx.Query(ctx, `SELECT id, project_id FROM studio.intents WHERE tenant_id = $1`, tenant)
	if err != nil {
		return err
	}
	defer rows2.Close()
	for rows2.Next() {
		var id, project string
		if err := rows2.Scan(&id, &project); err != nil {
			return err
		}
		if !projectIDs[project] {
			return &PromotionRefusal{Code: "fk", Reason: fmt.Sprintf("intent %q project %q missing from promoted copy", id, project)}
		}
	}
	if err := rows2.Err(); err != nil {
		return err
	}
	// Slurp before verifying: pgx txns hold one conn, so a
	// nested QueryRow inside the open rows loop dies "conn
	// busy" — collect, close, then check.
	type approval struct{ typ, subject, digest string }
	var approvals []approval
	rows3, err := tx.Query(ctx, `SELECT subject_type, subject_id, subject_digest FROM studio.approval_requests WHERE tenant_id = $1`, tenant)
	if err != nil {
		return err
	}
	for rows3.Next() {
		var a approval
		if err := rows3.Scan(&a.typ, &a.subject, &a.digest); err != nil {
			rows3.Close()
			return err
		}
		approvals = append(approvals, a)
	}
	if err := rows3.Err(); err != nil {
		rows3.Close()
		return err
	}
	rows3.Close()
	for _, a := range approvals {
		typ, subject, digest := a.typ, a.subject, a.digest
		var q string
		switch typ {
		case "plan":
			q = `SELECT plan_digest FROM studio.plans WHERE tenant_id = $1 AND id = $2`
		case "intent":
			q = `SELECT digest FROM studio.intents WHERE tenant_id = $1 AND id = $2`
		default:
			return &PromotionRefusal{Code: "fk", Reason: fmt.Sprintf(
				"approval subject kind %q has no digest anchor (operator review required — never silently passed)", typ)}
		}
		var live string
		if err := tx.QueryRow(ctx, q, tenant, subject).Scan(&live); err != nil || live != digest {
			return &PromotionRefusal{Code: "fk", Reason: fmt.Sprintf(
				"approval subject %s/%s digest mismatch (err=%v)", typ, subject, err)}
		}
	}
	return nil
}

func idSet(ctx context.Context, tx pgx.Tx, q, tenant string) (map[string]bool, error) {
	rows, err := tx.Query(ctx, q, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// markPromotionStatus transitions the promotions row.
func markPromotionStatus(ctx context.Context, dst *pgxpool.Pool, tenant, idemKey, status string) error {
	return promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE studio.promotions SET status = $3, finished_at = now()
			WHERE tenant_id = $1 AND idem_key = $2`, tenant, idemKey, status)
		return err
	})
}

// RunPromotion is the governed path: optional source freeze
// across the whole window, then build → preflight → import
// → verify, recording done/failed. The FIRST error marks
// failed and stops (resume with the same key converges).
func RunPromotion(ctx context.Context, src, dst *pgxpool.Pool, tenant, idemKey string, conflicts map[string]string, freeze bool) (PromotionManifest, error) {
	return RunPromotionHooks(ctx, src, dst, tenant, idemKey, conflicts, freeze, nil)
}

// RunPromotionHooks is RunPromotion with fault injection
// (rehearsal tests only; nil hooks in production).
func RunPromotionHooks(ctx context.Context, src, dst *pgxpool.Pool, tenant, idemKey string, conflicts map[string]string, freeze bool, hooks *ImportHooks) (PromotionManifest, error) {
	var zero PromotionManifest
	var release func()
	if freeze {
		var err error
		release, err = FreezePromotion(ctx, src, tenant)
		if err != nil {
			return zero, err
		}
		defer release()
	}
	dstRev, dirty, err := CurrentVersion(ctx, dst)
	if err != nil || dirty {
		return zero, &PromotionRefusal{Code: "schema-mismatch", Reason: fmt.Sprintf("dest rev unreadable/dirty: %v", err)}
	}
	man, err := BuildPromotionManifest(ctx, src, tenant, dstRev, idemKey, conflicts)
	if err != nil {
		return zero, err
	}
	fail := func(err error) (PromotionManifest, error) {
		_ = markPromotionStatus(ctx, dst, tenant, idemKey, "failed")
		return zero, err
	}
	if err := PreflightPromotion(ctx, dst, tenant, man); err != nil {
		return fail(err)
	}
	if _, err := ImportPromotion(ctx, src, dst, tenant, man, hooks); err != nil {
		return fail(err)
	}
	if err := VerifyPromotion(ctx, dst, tenant, man); err != nil {
		return fail(err)
	}
	if err := markPromotionStatus(ctx, dst, tenant, idemKey, "done"); err != nil {
		return zero, err
	}
	return man, nil
}

// PromotionStatus reads a promotion record's status.
func PromotionStatus(ctx context.Context, dst *pgxpool.Pool, tenant, idemKey string) (string, error) {
	var status string
	err := promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM studio.promotions
			WHERE tenant_id = $1 AND idem_key = $2`, tenant, idemKey).Scan(&status)
	})
	if err != nil {
		return "", err
	}
	return status, nil
}

// PromotionOverwrites reads the take-source audit trail.
func PromotionOverwrites(ctx context.Context, dst *pgxpool.Pool, tenant, idemKey string) ([]Overwrite, error) {
	var out []Overwrite
	err := promoTx(ctx, dst, tenant, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT overwritten FROM studio.promotions
			WHERE tenant_id = $1 AND idem_key = $2`, tenant, idemKey).Scan(&raw); err != nil {
			return err
		}
		return json.Unmarshal(raw, &out)
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []Overwrite{}
	}
	return out, nil
}
