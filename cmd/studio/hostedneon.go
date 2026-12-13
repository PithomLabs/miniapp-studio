package main

// G6 hosted-Neon branch picker (studio dev hosted-neon): discovers
// Neon projects/branches through the SAME authenticated `neon` CLI
// mechanisms as `dev bind` (projects/branches list -o json, streamed
// connection-string to a 0600 file), presents only ELIGIBLE scratch
// branches for numbered selection, verifies identity against the
// fetched DSN hostname, and writes a selection record the shell
// wrapper feeds to the allowlisted env loader. The owner selects
// and confirms by number + y — never types hostnames, branch IDs,
// DSNs, or env assignments (zero-CLI). No values are printed other
// than identifiers (project/branch names+IDs, endpoint hostname,
// protection status) which the bind verb already prints by design.

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// Seams for fixture tests (same pattern as smokeTerminal).
var neonProjectsList = func(ctx context.Context) ([]byte, error) {
	neon, err := exec.LookPath("neon")
	if err != nil {
		return nil, fmt.Errorf("hosted-neon: neon CLI not on PATH")
	}
	return exec.CommandContext(ctx, neon, "projects", "list", "-o", "json").Output()
}

var neonBranchesList = func(ctx context.Context, projectID string) ([]byte, error) {
	neon, err := exec.LookPath("neon")
	if err != nil {
		return nil, fmt.Errorf("hosted-neon: neon CLI not on PATH")
	}
	return exec.CommandContext(ctx, neon, "branches", "list", "--project-id", projectID, "-o", "json").Output()
}

var neonConnectionString = func(ctx context.Context, projectID, branchID, dbName string, out io.Writer) error {
	neon, err := exec.LookPath("neon")
	if err != nil {
		return fmt.Errorf("hosted-neon: neon CLI not on PATH")
	}
	cs := exec.CommandContext(ctx, neon, "connection-string", branchID,
		"--project-id", projectID, "--database-name", dbName)
	cs.Stdout = out
	var stderr strings.Builder
	cs.Stderr = &stderr
	if err := cs.Run(); err != nil {
		return fmt.Errorf("hosted-neon: neon connection-string: %v: %s", err, scrubDSN(stderr.String()))
	}
	return nil
}

type pickerBranch struct {
	ID        string
	Name      string
	Protected *bool
	Version   string // display only; "" = unverified in list payload
	HostHint  string // endpoint/host field if present in raw item
	ParentID  string
}

func parsePickerBranches(data []byte) ([]pickerBranch, error) {
	items, err := listItems(data, "branch", "branches")
	if err != nil {
		return nil, err
	}
	raws := rawListItems(data)
	var out []pickerBranch
	for i, it := range items {
		if it.ID == "" || it.Name == "" {
			return nil, fmt.Errorf("hosted-neon: unexpected branch list entry (missing id/name)")
		}
		b := pickerBranch{ID: it.ID, Name: it.Name, Protected: it.Protected}
		if i < len(raws) {
			b.Version = fishVersion(raws[i])
			b.HostHint = fishString(raws[i], "host")
			b.ParentID = firstString(raws[i], "parent_id", "parent_branch_id", "parent_branch")
		}
		out = append(out, b)
	}
	return out, nil
}

// rawListItems extracts raw item objects mirroring listItems'
// shape rules (bare array or plural/items/data/results wrapper).
func rawListItems(data []byte) []map[string]json.RawMessage {
	var arr []map[string]json.RawMessage
	if err := json.Unmarshal(data, &arr); err == nil {
		return arr
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil
	}
	for _, key := range []string{"branches", "items", "data", "results"} {
		if raw, ok := obj[key]; ok {
			var items []map[string]json.RawMessage
			if err := json.Unmarshal(raw, &items); err == nil {
				return items
			}
		}
	}
	return nil
}

func fishString(m map[string]json.RawMessage, substr string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Deterministic: exact key first, then alphabetical substring match.
	sortStrings(keys)
	for _, want := range []string{substr} {
		if v, ok := m[want]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err == nil && s != "" {
				return s
			}
		}
	}
	for _, k := range keys {
		if strings.Contains(strings.ToLower(k), substr) {
			var s string
			if err := json.Unmarshal(m[k], &s); err == nil && s != "" {
				return s
			}
		}
	}
	return ""
}

func firstString(m map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err == nil && s != "" {
				return s
			}
		}
	}
	return ""
}

func fishVersion(m map[string]json.RawMessage) string {
	for _, k := range []string{"pg_version", "postgres_version", "version"} {
		if v, ok := m[k]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err == nil && s != "" {
				return s
			}
			var n float64
			if err := json.Unmarshal(v, &n); err == nil {
				return strconv.FormatFloat(n, 'f', -1, 64)
			}
		}
	}
	return ""
}

func sortStrings(xs []string) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}
}

// branchEligibility is the single rule for picker display and
// selection: protected marker must be present and false, and the
// production denylist must pass. Anything else is ineligible with
// a printed reason — never silently treated as eligible.
func branchEligibility(b pickerBranch) (bool, string) {
	if b.Protected == nil {
		return false, "protection marker missing (ineligible)"
	}
	if *b.Protected {
		return false, "protected"
	}
	pol := dbenv.EndpointPolicy{BranchName: b.Name, Protected: *b.Protected}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return false, "production-denylisted"
	}
	return true, ""
}

type hostedSelection struct {
	ProjectID     string   `json:"project_id"`
	BranchID      string   `json:"branch_id"`
	BranchName    string   `json:"branch_name"`
	ProjectName   string   `json:"project_name"`
	Protected     bool     `json:"protected"`
	EndpointHosts []string `json:"endpoint_hosts"`
	ParentBranch  string   `json:"parent_branch,omitempty"`
	BoundAt       string   `json:"bound_at,omitempty"`
}

func runDevHostedNeon(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("dev hosted-neon", flag.ContinueOnError)
	selOut := fs.String("selection-out", "", "selection JSON output path (0600, required)")
	dsnOut := fs.String("dsn-out", "", "DSN temp output path (0600, required; created by picker)")
	metaFile := fs.String("metadata-file", "", "existing binding metadata (default: ~/.config/miniapp-studio/dev-neon.json)")
	dbName := fs.String("database-name", "neondb", "database name for connection-string")
	projectFlag := fs.String("project", "", "project name preselect (optional; configured/sole project auto-selects)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *selOut == "" || *dsnOut == "" {
		return fmt.Errorf("hosted-neon: --selection-out and --dsn-out are required")
	}
	if *metaFile == "" {
		home, _ := os.UserHomeDir()
		*metaFile = filepath.Join(home, ".config", "miniapp-studio", "dev-neon.json")
	}
	ctx := context.Background()
	r := bufio.NewReader(in)

	// --- Project resolution ---
	projectsOut, err := neonProjectsList(ctx)
	if err != nil {
		return fmt.Errorf("hosted-neon: %v", err)
	}
	projects, err := listItems(projectsOut, "project", "projects")
	if err != nil {
		return fmt.Errorf("hosted-neon: %v", err)
	}
	if len(projects) == 0 {
		return fmt.Errorf("hosted-neon: no Neon projects visible (check neon CLI auth)")
	}
	var project named
	switch {
	case *projectFlag != "":
		id, err := findNamed(projectsOut, *projectFlag, "project")
		if err != nil {
			return fmt.Errorf("hosted-neon: %v", err)
		}
		for _, p := range projects {
			if p.ID == id {
				project = p
			}
		}
	default:
		if pol, perr := dbenv.PolicyFromFile(*metaFile); perr == nil {
			for _, p := range projects {
				if p.ID == pol.ProjectID {
					project = p
					break
				}
			}
		}
		if project.ID == "" && len(projects) == 1 {
			project = projects[0]
		}
		if project.ID == "" {
			fmt.Fprintf(out, "Select Neon project:\n")
			for i, p := range projects {
				fmt.Fprintf(out, "  %d. %s (%s)\n", i+1, p.Name, p.ID)
			}
			fmt.Fprintf(out, "Project number: ")
			line, rerr := r.ReadString('\n')
			if rerr != nil && strings.TrimSpace(line) == "" {
				return fmt.Errorf("hosted-neon: selection aborted (EOF/interrupt)")
			}
			n, aerr := strconv.Atoi(strings.TrimSpace(line))
			if aerr != nil || n < 1 || n > len(projects) {
				return fmt.Errorf("hosted-neon: invalid project selection %q", strings.TrimSpace(line))
			}
			project = projects[n-1]
		}
	}
	fmt.Fprintf(out, "project: %s (%s)\n", project.Name, project.ID)

	// --- Branch selection loop (always displayed; ineligible
	// picks refresh the list and re-choose, never substitute) ---
	for {
		branchesOut, err := neonBranchesList(ctx, project.ID)
		if err != nil {
			return fmt.Errorf("hosted-neon: %v", err)
		}
		branches, err := parsePickerBranches(branchesOut)
		if err != nil {
			return fmt.Errorf("hosted-neon: %v", err)
		}
		if len(branches) == 0 {
			return fmt.Errorf("hosted-neon: no branches in project %q (create a scratch branch in the Neon dashboard, then re-run)", project.Name)
		}
		anyEligible := false
		fmt.Fprintf(out, "Select scratch branch:\n")
		for i, b := range branches {
			elig, reason := branchEligibility(b)
			if elig {
				anyEligible = true
			}
			ver := b.Version
			if ver == "" {
				ver = "version unverified"
			}
			mark := ""
			if !elig {
				mark = " [INELIGIBLE: " + reason + "]"
			}
			prot := "unknown"
			if b.Protected != nil {
				prot = strconv.FormatBool(*b.Protected)
			}
			fmt.Fprintf(out, "  %d. %s (%s) protected=%s PG %s%s\n", i+1, b.Name, b.ID, prot, ver, mark)
		}
		if !anyEligible {
			return fmt.Errorf("hosted-neon: no eligible scratch branches in project %q (all protected, denylisted, or unmarked); refusing to invent a selection", project.Name)
		}
		fmt.Fprintf(out, "Branch number: ")
		line, rerr := r.ReadString('\n')
		if rerr != nil && strings.TrimSpace(line) == "" {
			return fmt.Errorf("hosted-neon: selection aborted (EOF/interrupt; nothing fetched)")
		}
		n, aerr := strconv.Atoi(strings.TrimSpace(line))
		if aerr != nil || n < 1 || n > len(branches) {
			fmt.Fprintf(out, "invalid selection %q — refreshing list\n", strings.TrimSpace(line))
			continue
		}
		chosen := branches[n-1]
		if elig, reason := branchEligibility(chosen); !elig {
			fmt.Fprintf(out, "branch %q is ineligible (%s) — refreshing list, choose another\n", chosen.Name, reason)
			continue
		}
		// Fetch DSN streamed to the 0600 temp file (never captured/printed).
		df, err := os.OpenFile(*dsnOut, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("hosted-neon: create DSN temp file: %w", err)
		}
		cerr := neonConnectionString(ctx, project.ID, chosen.ID, *dbName, df)
		df.Close()
		if cerr != nil {
			os.Remove(*dsnOut)
			return cerr
		}
		host, nerr := normalizeDSNFile(*dsnOut)
		if nerr != nil {
			os.Remove(*dsnOut)
			return fmt.Errorf("hosted-neon: %v", nerr)
		}
		if chosen.HostHint != "" && chosen.HostHint != host {
			os.Remove(*dsnOut)
			return fmt.Errorf("hosted-neon: branch identity mismatch: list endpoint %q != DSN host %q (refusing)", chosen.HostHint, host)
		}
		// Confirmation of the DISPLAYED identity (attestation substitute:
		// owner sees project+branch+host and confirms explicitly).
		fmt.Fprintf(out, "Selected: project %s (%s), branch %s (%s), host %s, protected=false\n", project.Name, project.ID, chosen.Name, chosen.ID, host)
		fmt.Fprintf(out, "Use this branch for the Kernel PG18 acceptance tests? [y/N] ")
		cline, _ := r.ReadString('\n')
		ans := strings.ToLower(strings.TrimSpace(cline))
		if ans != "y" && ans != "yes" {
			os.Remove(*dsnOut)
			return fmt.Errorf("hosted-neon: confirmation declined/EOF (nothing selected, DSN discarded)")
		}
		sel := hostedSelection{
			ProjectID: project.ID, BranchID: chosen.ID, BranchName: chosen.Name,
			ProjectName: project.Name, Protected: false,
			EndpointHosts: []string{host}, ParentBranch: chosen.ParentID,
		}
		raw, merr := json.MarshalIndent(sel, "", "  ")
		if merr != nil {
			os.Remove(*dsnOut)
			return merr
		}
		if err := os.WriteFile(*selOut, append(raw, '\n'), 0o600); err != nil {
			os.Remove(*dsnOut)
			return err
		}
		fmt.Fprintf(out, "hosted-neon: selection written: %s (DSN: %s, 0600, values never printed)\n", *selOut, *dsnOut)
		return nil
	}
}
