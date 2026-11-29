package deploy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Receipt is the durable evidence of one broker mutation: what ran,
// on which release, under which approval, with before/after states.
type Receipt struct {
	AppID        string `json:"appId"`
	Operation    string `json:"operation"`
	Target       string `json:"target"`
	RelID        string `json:"relId"`
	SpecDigest   string `json:"specDigest"`
	BundleDigest string `json:"bundleDigest,omitempty"`
	Permissions  string `json:"permissions,omitempty"`
	ApprovalFP   string `json:"approvalFp"`
	At           string `json:"at"`
	PreState     string `json:"preState"`
	PostState    string `json:"postState"`
}

func receiptsDir(workspace string) string {
	return filepath.Join(workspace, ".studio", "receipts")
}

// WriteReceipt persists one receipt, mode 0600. Filenames sort
// chronologically (UTC timestamp prefix).
func WriteReceipt(workspace string, r Receipt) (string, error) {
	dir := receiptsDir(workspace)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("deploy: receipts dir: %w", err)
	}
	if r.At == "" {
		r.At = time.Now().UTC().Format(time.RFC3339)
	}
	stamp := strings.ReplaceAll(strings.ReplaceAll(r.At, ":", ""), "-", "")
	name := fmt.Sprintf("%s-%s-%s.json", r.Operation, stamp, r.RelID)
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", fmt.Errorf("deploy: encode receipt: %w", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("deploy: write receipt: %w", err)
	}
	return path, nil
}

// ListReceipts returns all receipts, oldest first.
func ListReceipts(workspace string) ([]Receipt, error) {
	entries, err := os.ReadDir(receiptsDir(workspace))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("deploy: list receipts: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var out []Receipt
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(receiptsDir(workspace), name))
		if err != nil {
			return nil, fmt.Errorf("deploy: read receipt: %w", err)
		}
		var r Receipt
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("deploy: decode receipt %s: %w", name, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// LatestDeploy returns the most recent deploy receipt for the target,
// or an error when nothing was ever deployed there. Stop and rollback
// bind the deployed release through this — robust to workspace drift.
func LatestDeploy(workspace, target string) (*Receipt, error) {
	all, err := ListReceipts(workspace)
	if err != nil {
		return nil, err
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Operation == "deploy" && all[i].Target == target {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("deploy: no deployment of this app on %q yet", target)
}

// FindRelease returns the deploy receipt for one release id.
func FindRelease(workspace, relID string) (*Receipt, error) {
	all, err := ListReceipts(workspace)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].Operation == "deploy" && all[i].RelID == relID {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("deploy: release %q was never deployed by this broker", relID)
}
