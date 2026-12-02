package orch

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Bridge states. Provisioning is the birth state; retired is terminal.
var bridgeStates = map[string]bool{
	"provisioning": true, "ready": true, "suspended": true, "retired": true,
}

// bridgeEdges lists legal SetState transitions from each state. Retired
// has no outgoing edges: a retired boundary never resumes through the
// state machine. Recommissioning happens only through Register with a
// NEW bridge identity (explicit, auditable); re-registering the retired
// identity itself is refused.
var bridgeEdges = map[string][]string{
	"provisioning": {"ready", "suspended", "retired"},
	"ready":        {"suspended", "retired"},
	"suspended":    {"ready", "retired"},
	"retired":      {},
}

// bridgePredecessors inverts the edge table for atomic enforcement.
func bridgePredecessors(to string) []string {
	var out []string
	for from, tos := range bridgeEdges {
		for _, t := range tos {
			if t == to {
				out = append(out, from)
			}
		}
	}
	return out
}

// ValidateAllowList enforces explicit allow-listing: non-empty, no blanks,
// and never a wildcard. There is no allow-all.
func ValidateAllowList(list []string) error {
	if len(list) == 0 {
		return fmt.Errorf("orch: allow-list must not be empty")
	}
	for _, entry := range list {
		if strings.TrimSpace(entry) == "" {
			return fmt.Errorf("orch: allow-list holds a blank entry")
		}
		if strings.Contains(entry, "*") {
			return fmt.Errorf("orch: allow-list must never wildcard")
		}
	}
	return nil
}

// Register creates or rotates the Bridge record for one boundary. Rotation
// re-verifies the allow-list. Re-registering a retired identity is refused:
// recommissioning requires a new bridge identity (explicit, auditable).
func Register(ctx context.Context, db DBTX, tenant, workspace, connection, bridgeID string, allowList []string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if bridgeID == "" {
		return fmt.Errorf("orch: bridge identity required")
	}
	if err := ValidateAllowList(allowList); err != nil {
		return err
	}
	raw, err := json.Marshal(allowList)
	if err != nil {
		return err
	}
	tag, err := db.Exec(ctx, `
INSERT INTO studio.bridge_lifecycle (tenant_id, workspace, connection, bridge_id, state, allow_list, updated_at)
VALUES ($1, $2, $3, $4, 'provisioning', $5, now())
ON CONFLICT (tenant_id, workspace, connection) DO UPDATE SET
  bridge_id = excluded.bridge_id, state = 'provisioning',
  allow_list = excluded.allow_list, updated_at = now()
WHERE bridge_lifecycle.state != 'retired' OR bridge_lifecycle.bridge_id != excluded.bridge_id`,
		tenant, workspace, connection, bridgeID, raw)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("orch: retired bridge %q needs a new identity to recommission", bridgeID)
	}
	return nil
}

// SetState moves one Bridge record along a legal edge. Enforcement is
// atomic (predecessor filter inside the UPDATE): concurrent transitions
// cannot smuggle an illegal edge, and retired never resumes.
func SetState(ctx context.Context, db DBTX, tenant, workspace, connection, state string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if !bridgeStates[state] {
		return fmt.Errorf("orch: unknown bridge state %q", state)
	}
	tag, err := db.Exec(ctx, `
UPDATE studio.bridge_lifecycle SET state = $1, updated_at = now()
WHERE tenant_id = $2 AND workspace = $3 AND connection = $4
  AND state = ANY($5)`,
		state, tenant, workspace, connection, bridgePredecessors(state))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var cur string
		err := db.QueryRow(ctx, `
SELECT state FROM studio.bridge_lifecycle
WHERE tenant_id = $1 AND workspace = $2 AND connection = $3`,
			tenant, workspace, connection).Scan(&cur)
		if err != nil {
			return fmt.Errorf("orch: no such bridge %s/%s/%s", tenant, workspace, connection)
		}
		return fmt.Errorf("orch: illegal bridge transition %s -> %s", cur, state)
	}
	return nil
}

// CheckConnection reports whether target is served by a ready Bridge whose
// verified allow-list contains it exactly. Anything else is refused.
func CheckConnection(ctx context.Context, db DBTX, tenant, workspace, connection, target string) (bool, error) {
	if err := checkTenantID(tenant); err != nil {
		return false, err
	}
	var state string
	var raw []byte
	err := db.QueryRow(ctx, `
SELECT state, allow_list FROM studio.bridge_lifecycle
WHERE tenant_id = $1 AND workspace = $2 AND connection = $3`,
		tenant, workspace, connection).Scan(&state, &raw)
	if err != nil {
		return false, err
	}
	if state != "ready" {
		return false, nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return false, err
	}
	for _, entry := range list {
		if entry == target {
			return true, nil
		}
	}
	return false, nil
}
