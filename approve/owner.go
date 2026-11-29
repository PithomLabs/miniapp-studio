package approve

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

// Owner binds a workspace to the identity that created it. Approval
// requires the invoking user to match: terminal detection alone does
// not prove owner control (an agent under the same account may also
// reach a terminal), so the ceremony checks both TTY presence and
// owner identity, failing closed when either cannot be established.
//
// Honest scope (same class as Tracker's F-01): this stops piped or
// scripted confirmation and cross-user authorization. It does not stop
// a malicious program already running as the owner UID.
type Owner struct {
	UID      uint32 `json:"uid"`
	Username string `json:"username"`
}

// CurrentOwner resolves the invoking identity. The UID never fails;
// the username is best-effort (containers may lack passwd entries).
func CurrentOwner() Owner {
	o := Owner{UID: uint32(os.Getuid())}
	if u, err := user.Current(); err == nil {
		o.Username = u.Username
	}
	return o
}

func ownerPath(workspace string) string {
	return filepath.Join(workspace, ".studio", "owner.json")
}

// RecordOwner persists the invoking identity at workspace creation.
// It refuses to overwrite: owner transfer is a deliberate delete and
// re-init, never a silent rewrite.
func RecordOwner(workspace string) error {
	dir := filepath.Join(workspace, ".studio")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("approve: state dir: %w", err)
	}
	path := ownerPath(workspace)
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("approve: owner already recorded (delete the workspace to transfer)")
	}
	raw, err := json.Marshal(CurrentOwner())
	if err != nil {
		return fmt.Errorf("approve: encode owner: %w", err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("approve: write owner: %w", err)
	}
	return nil
}

// CheckOwner verifies the invoking user controls the workspace. Missing
// or corrupt records, UID mismatch, and (when both sides are known)
// username mismatch all refuse.
func CheckOwner(workspace string) error {
	raw, err := os.ReadFile(ownerPath(workspace))
	if err != nil {
		return fmt.Errorf("approve: no owner record; cannot establish authority")
	}
	var rec Owner
	if err := json.Unmarshal(raw, &rec); err != nil {
		return fmt.Errorf("approve: corrupt owner record; cannot establish authority")
	}
	cur := CurrentOwner()
	if cur.UID != rec.UID {
		return fmt.Errorf("approve: invoking uid %d does not match workspace owner %d",
			cur.UID, rec.UID)
	}
	if cur.Username != "" && rec.Username != "" && cur.Username != rec.Username {
		return fmt.Errorf("approve: invoking user %q does not match workspace owner %q",
			cur.Username, rec.Username)
	}
	return nil
}

// DescribeOwner renders the recorded owner for ceremony display.
func DescribeOwner(workspace string) string {
	raw, err := os.ReadFile(ownerPath(workspace))
	if err != nil {
		return "unknown"
	}
	var rec Owner
	if err := json.Unmarshal(raw, &rec); err != nil {
		return "unknown"
	}
	if rec.Username != "" {
		return rec.Username + " (uid " + strconv.FormatUint(uint64(rec.UID), 10) + ")"
	}
	return "uid " + strconv.FormatUint(uint64(rec.UID), 10)
}
