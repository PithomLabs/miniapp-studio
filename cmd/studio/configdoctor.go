// Command studio config doctor/status: secret-safe bootstrap audit.
// Doctor is the provisioning gate (exit nonzero unless every row passes,
// including sudo-gated rows); status is the informational summary.
// Values never appear: names, modes, fingerprints, and counts only.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/control"
)

// Pinned dispatch assets (pinneddispatch.go, generated from the deploy
// files; a test fails on drift): the privileged doctor rows compare
// the installed files against these byte for byte (P3-9 lesson: exact
// match, never substring — appended rogue rules must fail).

// Installed dispatch-asset locations (vars: tests redirect them).
var (
	agentUnitPath      = "/etc/systemd/system/studio-agent-job@.service"
	polkitRulePath     = "/etc/polkit-1/rules.d/10-miniapp-studio-agent.rules"
	retiredSudoersPath = "/etc/sudoers.d/miniapp-studio"
)

// doctorRow is one audit row. OK=false fails the gate (including
// needsSudo rows when unprivileged — bootstrap isn't proven yet).
type doctorRow struct {
	Name    string
	OK      bool
	Detail  string
	Remedy  string
	NeedsSU bool
}

func runConfigDoctor(args []string, out io.Writer) error {
	var socketPath, tokenFile, agentHome string
	var skipSudo bool
	fs := flag.NewFlagSet("config doctor", flag.ContinueOnError)
	fs.StringVar(&socketPath, "control-socket", "", "control socket")
	fs.StringVar(&tokenFile, "operator-token-file", "", "delegation token file")
	fs.StringVar(&agentHome, "agent-home", "/var/lib/studio-agent", "expected agent home")
	fs.BoolVar(&skipSudo, "skip-sudo-gated", false, "omit root-only rows (owner pass; the privileged pass covers them)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rows := collectDoctorRows(socketPath, tokenFile, agentHome, uint32(os.Geteuid()), skipSudo)
	ready := true
	for _, r := range rows {
		status := "ok"
		if !r.OK {
			status = "FAIL"
			ready = false
		}
		fmt.Fprintf(out, "%-28s %s\n", r.Name, status)
		fmt.Fprintf(out, "  detail: %s\n", r.Detail)
		if r.Remedy != "" {
			fmt.Fprintf(out, "  remedy: %s\n", r.Remedy)
		}
	}
	if !ready {
		return fmt.Errorf("config doctor: bootstrap not satisfied (see FAIL rows above)")
	}
	fmt.Fprintln(out, "config doctor: ready")
	return nil
}

func collectDoctorRows(socketPath, tokenFile, agentHome string, euid uint32, skipSudo bool) []doctorRow {
	var rows []doctorRow
	row := func(name string, ok bool, detail, remedy string) {
		rows = append(rows, doctorRow{Name: name, OK: ok, Detail: detail, Remedy: remedy})
	}
	// No local.config-env row: the control plane reads zero owner-tree
	// paths, so no owner-side config file gates readiness. (A stray
	// config.env is inert; the reference template documents variables.)
	if tokenFile == "" {
		tokenFile = ownerTokenFile(doctorOwnerFor(uint32(os.Geteuid()), os.Getenv("SUDO_USER")))
	}
	token, err := readOperatorToken(tokenFile)
	if err != nil {
		row("local.token-file", false, err.Error(), "owner: studio config token-issue --out "+tokenFile)
	} else {
		sum := sha256.Sum256([]byte(token))
		row("local.token-file", true, "present, 0600, fingerprint "+hex.EncodeToString(sum[:])[:12], "")
	}
	if inMiniappUsers() {
		row("local.group", true, "owner is in miniapp-users", "")
	} else {
		row("local.group", false, "owner not in miniapp-users",
			"owner: sudo usermod -aG miniapp-users $USER, then log out/in")
	}
	// Service-side rows via delegation (or honest failure without it).
	if err == nil {
		client := dialControl(socketPath)
		var version map[string]string
		if err := client.Call(control.OpVersion, token, nil, &version); err != nil {
			row("service.reachable", false, err.Error(), "start the service: sudo systemctl start miniapp-studio")
		} else {
			row("service.reachable", true, "control plane "+version["version"], "")
			var audit []control.AuditEntry
			if err := client.Call(control.OpConfigAudit, token, nil, &audit); err != nil {
				row("service.audit", false, err.Error(), "check service logs: sudo journalctl -u miniapp-studio")
			} else {
				for _, a := range audit {
					remedy := ""
					if !a.OK {
						remedy = "see provisioning runbook §A–§F"
					}
					row(a.Name, a.OK, a.Detail, remedy)
				}
			}
		}
	}
	// Sudo-gated rows: verifiable only as root. The owner pass skips
	// them explicitly (the privileged pass covers them); a bare doctor
	// run keeps them as failing rows so nothing is silently unproven.
	if !skipSudo {
		rows = append(rows, sudoGatedRows(euid, agentHome)...)
	}
	return rows
}

// sudoGatedRows verifies root-only state. Unprivileged callers get
// failing rows with the sudo remediation (the gate stays red until a
// privileged pass proves them).
func sudoGatedRows(euid uint32, agentHome string) []doctorRow {
	if euid != 0 {
		return []doctorRow{
			{Name: "sudo.agent-home", Detail: "unverifiable unprivileged", Remedy: "re-run: sudo studio config doctor", NeedsSU: true},
			{Name: "sudo.agent-unit", Detail: "unverifiable unprivileged", Remedy: "re-run: sudo studio config doctor", NeedsSU: true},
			{Name: "sudo.polkit-rule", Detail: "unverifiable unprivileged", Remedy: "re-run: sudo studio config doctor", NeedsSU: true},
			{Name: "sudo.no-sudoers", Detail: "unverifiable unprivileged", Remedy: "re-run: sudo studio config doctor", NeedsSU: true},
		}
	}
	var rows []doctorRow
	// Phase 4: the retired sudoers drop-in must be GONE (dispatch is
	// systemd-only now). Presence fails the gate; absence passes.
	if _, err := os.Lstat(retiredSudoersPath); err == nil {
		rows = append(rows, doctorRow{Name: "sudo.no-sudoers", Detail: "retired drop-in still installed: " + retiredSudoersPath,
			Remedy: "re-run the owner bootstrap to remove it"})
	} else if !os.IsNotExist(err) {
		rows = append(rows, doctorRow{Name: "sudo.no-sudoers", Detail: "cannot inspect " + retiredSudoersPath,
			Remedy: "re-run the owner bootstrap to remove it"})
	} else {
		rows = append(rows, doctorRow{Name: "sudo.no-sudoers", OK: true, Detail: "retired drop-in absent"})
	}
	fi, err := os.Stat(agentHome)
	if err != nil || !fi.IsDir() {
		rows = append(rows, doctorRow{Name: "sudo.agent-home", Detail: "missing: " + agentHome,
			Remedy: "create per runbook §A"})
	} else {
		rows = append(rows, doctorRow{Name: "sudo.agent-home", OK: true, Detail: agentHome})
	}
	rows = append(rows, exactAssetRow("sudo.agent-unit", agentUnitPath, pinnedAgentUnit))
	rows = append(rows, exactAssetRow("sudo.polkit-rule", polkitRulePath, pinnedPolkitRule))
	return rows
}

// exactAssetRow compares an installed dispatch asset byte for byte
// against the shipped content. Any drift — appended rules, edited
// units, missing files — fails the gate.
func exactAssetRow(name, path, want string) doctorRow {
	raw, err := os.ReadFile(path)
	if err != nil {
		return doctorRow{Name: name, Detail: "missing " + path,
			Remedy: "re-run the owner bootstrap to install it"}
	}
	if string(raw) != want {
		return doctorRow{Name: name, Detail: path + " differs from the shipped asset",
			Remedy: "re-run the owner bootstrap to reinstall it"}
	}
	return doctorRow{Name: name, OK: true, Detail: "matches shipped asset"}
}

// doctorOwnerFor resolves whose identity the local.* rows evaluate.
// The privileged pass runs as root via sudo, but its local rows
// (token file, group membership) describe the invoking owner, not
// root — otherwise no single invocation can ever go fully green.
// Returns "" for "the current user" (unprivileged runs, or root
// without a sudo parent).
func doctorOwnerFor(euid uint32, sudoUser string) string {
	if euid == 0 && sudoUser != "" && sudoUser != "root" {
		return sudoUser
	}
	return ""
}

// ownerTokenFile defaults the delegation credential path for owner
// ("" = current user, resolved via $HOME like before).
func ownerTokenFile(owner string) string {
	if owner == "" {
		return DefaultOperatorTokenFile()
	}
	u, err := user.Lookup(owner)
	if err != nil || u.HomeDir == "" {
		return ""
	}
	return filepath.Join(u.HomeDir, ".config", "miniapp-studio", "operator-token.txt")
}

// inMiniappUsers reports group membership for socket traverse rights.
// It reads the group database (fresh), not the process group list
// (stale for the lifetime of the login session): a just-provisioned
// owner must not fail this row before re-login. The socket dial itself
// still depends on live process credentials — the script wraps the
// owner doctor pass in sg(1) for exactly that reason.
func inMiniappUsers() bool {
	if owner := doctorOwnerFor(uint32(os.Geteuid()), os.Getenv("SUDO_USER")); owner != "" {
		return userInGroup(owner, "miniapp-users")
	}
	return userInGroup(os.Getenv("USER"), "miniapp-users")
}

// userInGroup checks membership via user+group lookup (both database
// reads). Empty username resolves to the current user.
func userInGroup(username, group string) bool {
	if username == "" {
		u, err := user.Current()
		if err != nil {
			return false
		}
		username = u.Username
	}
	u, err := user.Lookup(username)
	if err != nil {
		return false
	}
	g, err := user.LookupGroup(group)
	if err != nil {
		return false
	}
	gids, err := u.GroupIds()
	if err != nil {
		return false
	}
	for _, gid := range gids {
		if gid == g.Gid {
			return true
		}
	}
	return false
}

func runConfigStatus(args []string, out io.Writer) error {
	var socketPath, tokenFile string
	fs := flag.NewFlagSet("config status", flag.ContinueOnError)
	fs.StringVar(&socketPath, "control-socket", "", "control socket")
	fs.StringVar(&tokenFile, "operator-token-file", "", "delegation token file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if tokenFile == "" {
		tokenFile = ownerTokenFile(doctorOwnerFor(uint32(os.Geteuid()), os.Getenv("SUDO_USER")))
	}
	fmt.Fprintf(out, "socket: %s\n", defaultSocket(socketPath))
	token, err := readOperatorToken(tokenFile)
	if err != nil {
		fmt.Fprintf(out, "token: missing (%v)\n", err)
		fmt.Fprintln(out, "service: unknown (no token)")
		return nil
	}
	sum := sha256.Sum256([]byte(token))
	fmt.Fprintf(out, "token: present, fingerprint %.12s\n", hex.EncodeToString(sum[:]))
	var version map[string]string
	if err := dialControl(socketPath).Call(control.OpVersion, token, nil, &version); err != nil {
		fmt.Fprintf(out, "service: unreachable (%v)\n", err)
		return nil
	}
	fmt.Fprintf(out, "service: %s reachable\n", version["version"])
	var entries []control.ReadinessEntry
	if err := dialControl(socketPath).Call(control.OpReadiness, token, nil, &entries); err != nil {
		fmt.Fprintf(out, "secrets: unknown (%v)\n", err)
		return nil
	}
	var missing []string
	for _, e := range entries {
		if !e.Configured {
			missing = append(missing, e.Name)
		}
	}
	fmt.Fprintf(out, "secrets: %d/%d provisioned\n", len(entries)-len(missing), len(entries))
	if len(missing) > 0 {
		fmt.Fprintf(out, "missing: %s\n", strings.Join(missing, ", "))
	}
	return nil
}

func defaultSocket(socketPath string) string {
	if socketPath == "" {
		return DefaultControlSocket
	}
	return socketPath
}
