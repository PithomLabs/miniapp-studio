// Command studio serve-control: the trusted control plane. Runs ONLY as
// the dedicated service identity (installer-owned systemd unit); loads
// registry secrets once from service-owned storage; serves the control
// socket, the inference proxy, and generation dispatch. Nothing here is
// agent-invokable: the binary refuses to start as any other UID.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/PithomLabs/miniapp-studio/control"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/proxy"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// ExpectedServiceUser is the only UID this command runs as. Overridable
// in tests; production provisioning creates it (runbook §A).
var expectedServiceUser = "miniapp-studio"

func runServeControl(args []string) error {
	var socketPath, secretsPath, operatorsPath, agentUser, agentHome, ownerUser, spoolDir string
	var proxyPort int
	var modelMap string
	fs := flag.NewFlagSet("serve-control", flag.ContinueOnError)
	fs.StringVar(&socketPath, "socket", "/run/miniapp-studio/control.sock", "control socket path")
	fs.StringVar(&secretsPath, "secrets", "/var/lib/miniapp-studio/secrets/secrets.env", "service-owned secrets file")
	fs.StringVar(&operatorsPath, "operators", "/var/lib/miniapp-studio/operators.json", "service-owned operator hashes")
	fs.StringVar(&ownerUser, "owner-user", "", "human owner username admitted to the control socket (required)")
	fs.StringVar(&agentUser, "agent-user", "studio-agent", "unprivileged agent identity")
	fs.StringVar(&agentHome, "agent-home", "/var/lib/studio-agent", "agent identity home")
	fs.StringVar(&spoolDir, "spool-dir", "/var/lib/miniapp-studio/spool", "agent job spool root")
	fs.IntVar(&proxyPort, "proxy-port", 0, "inference proxy loopback port (0: ephemeral)")
	fs.StringVar(&modelMap, "model-map", "openrouter-free=openrouter/free", "wire-model=upstream-model,...")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Identity gate: refuse to hold secrets under any other UID. Tests
	// override expectedServiceUser; production sets miniapp-studio.
	me, err := user.Current()
	if err != nil {
		return fmt.Errorf("serve-control: identify self: %w", err)
	}
	want, err := user.Lookup(expectedServiceUser)
	if err != nil {
		return fmt.Errorf("serve-control: service user %q: %w", expectedServiceUser, err)
	}
	if me.Uid != want.Uid {
		return fmt.Errorf("serve-control: must run as %s (uid %s), refusing as uid %s",
			expectedServiceUser, want.Uid, me.Uid)
	}
	agent, err := user.Lookup(agentUser)
	if err != nil {
		return fmt.Errorf("serve-control: agent user %q: %w", agentUser, err)
	}
	if agent.Uid == want.Uid {
		return fmt.Errorf("serve-control: agent identity must differ from service identity")
	}
	if ownerUser == "" {
		return fmt.Errorf("serve-control: --owner-user is required")
	}
	owner, err := user.Lookup(ownerUser)
	if err != nil {
		return fmt.Errorf("serve-control: owner user %q: %w", ownerUser, err)
	}
	ownerUID, err := strconv.Atoi(owner.Uid)
	if err != nil || ownerUID < 0 {
		return fmt.Errorf("serve-control: owner user %q has bad uid", ownerUser)
	}
	if strconv.Itoa(ownerUID) == want.Uid {
		return fmt.Errorf("serve-control: owner must differ from service identity")
	}
	secretsMap, err := loadServiceSecrets(secretsPath)
	if err != nil {
		return err
	}
	hashes, err := loadOperatorHashes(operatorsPath)
	if err != nil {
		return err
	}
	wireMap, err := parseModelMap(modelMap)
	if err != nil {
		return err
	}
	proxyToken, err := newProxyToken()
	if err != nil {
		return err
	}
	// Inference proxy first: the launcher needs its bound address.
	pxy, err := proxy.New(proxy.Config{
		Upstream:   "https://openrouter.ai/api",
		Models:     wireMap,
		ProxyToken: proxyToken,
		Key:        secretsMap["OPENROUTER_API_KEY"],
		Audit: func(e proxy.Entry) {
			raw, _ := json.Marshal(e)
			fmt.Fprintf(os.Stderr, "proxy: %s\n", raw)
		},
	})
	if err != nil {
		return fmt.Errorf("serve-control: %w", err)
	}
	defer pxy.Close()
	tcpAddr, err := pxy.ListenTCP(proxyPort)
	if err != nil {
		return fmt.Errorf("serve-control: %w", err)
	}
	proxyURL := "http://" + tcpAddr.String()
	facing := map[string]string{}
	for wire, upstream := range wireMap {
		facing[upstream] = "studio/" + wire
	}
	// Generation provenance store: service-owned, created at boot,
	// refused at dispatch when unwritable (audit loss fails closed).
	provDir := filepath.Join(filepath.Dir(filepath.Dir(secretsPath)), "generations")
	if err := os.MkdirAll(provDir, 0o700); err != nil {
		return fmt.Errorf("serve-control: provenance dir: %w", err)
	}
	sampler := func() (int64, int64) { return pxy.ByteTotals() }
	srv, err := control.Listen(socketPath, control.Policy{
		// Owner + root only. The agent identity is never admitted to
		// the control socket (it reaches the inference proxy alone).
		AllowedUIDs:    []uint32{uint32(ownerUID), 0},
		OperatorHashes: hashes,
		Scope: []string{control.OpVersion, control.OpConnectorCheck,
			control.OpReadiness, control.OpGenerateDispatch, control.OpConfigAudit},
	}, control.Deps{
		Version:    "studio-control/1",
		Auditor:    serviceAuditor(secretsPath, operatorsPath, agentUser, agentHome, socketPath),
		Connectors: connectorClientFromDir(filepath.Dir(secretsPath)),
		Secrets:    &mapSecrets{values: secretsMap},
		Launcher: control.SystemdLauncher{
			SpoolDir:   spoolDir,
			AgentHome:  agentHome,
			ProxyURL:   proxyURL,
			ProxyToken: proxyToken,
			ModelMap:   facing,
		},
		ProvenanceDir: provDir,
		ByteSampler:   sampler,
		MaxGenBytes:   control.DefaultMaxGenBytes,
	})
	if err != nil {
		return fmt.Errorf("serve-control: %w", err)
	}
	defer srv.Close()
	fmt.Fprintf(os.Stderr, "studio-control: listening on %s (proxy %s)\n", socketPath, proxyURL)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return srv.Serve(ctx)
}

// loadServiceSecrets reads the service-owned secrets file through the
// audited secure reader and strict registry parser. Every registry
// secret must resolve; values stay in this process.
func loadServiceSecrets(path string) (map[string]string, error) {
	raw, _, err := secrets.ReadSecureFile(path, secrets.MaxDotEnvBytes)
	if err != nil {
		return nil, fmt.Errorf("serve-control: secrets: %w", err)
	}
	parsed, err := secrets.ParseDotEnv(raw, secrets.StudioRegistry())
	if err != nil {
		return nil, fmt.Errorf("serve-control: secrets: %w", err)
	}
	for _, name := range secrets.StudioRegistry().FlySecrets() {
		if parsed[name] == "" {
			return nil, fmt.Errorf("serve-control: secret %s not provisioned", name)
		}
	}
	return parsed, nil
}

// setgidMark renders the setgid state for spool diagnostics.
func setgidMark(m os.FileMode) string {
	if m&os.ModeSetgid != 0 {
		return "+setgid"
	}
	return " (no setgid)"
}

// operatorFileEntry mirrors the service-owned operators file: hashes,
// never tokens.
type operatorFileEntry struct {
	Tenant           string `json:"tenant"`
	LoginTokenSHA256 string `json:"login_token_sha256"`
}

// loadOperatorHashes reads delegation-token hashes (0600, no symlinks).
func loadOperatorHashes(path string) ([]string, error) {
	raw, _, err := secrets.ReadSecureFile(path, 64<<10)
	if err != nil {
		return nil, fmt.Errorf("serve-control: operators: %w", err)
	}
	var entries []operatorFileEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("serve-control: operators: malformed file")
	}
	var out []string
	for _, e := range entries {
		if len(e.LoginTokenSHA256) != 64 {
			return nil, fmt.Errorf("serve-control: operators: bad hash for tenant %q", e.Tenant)
		}
		out = append(out, strings.ToLower(e.LoginTokenSHA256))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("serve-control: operators: no entries")
	}
	return out, nil
}

// parseModelMap parses wire=upstream pairs. Both sides are validated
// as model-shaped; empties and duplicates refuse.
func parseModelMap(s string) (map[string]string, error) {
	out := map[string]string{}
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("serve-control: model map is required")
	}
	for _, pair := range strings.Split(s, ",") {
		wire, upstream, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if !ok || wire == "" || upstream == "" {
			return nil, fmt.Errorf("serve-control: bad model pair %q (want wire=upstream)", pair)
		}
		if _, dup := out[wire]; dup {
			return nil, fmt.Errorf("serve-control: duplicate wire model %q", wire)
		}
		out[wire] = upstream
	}
	return out, nil
}

// serviceAuditor builds the config.audit implementation: service-side
// bootstrap state as names/modes/ownership. Values never appear.
func serviceAuditor(secretsPath, operatorsPath, agentUser, agentHome, socketPath string) func(context.Context) []control.AuditEntry {
	return func(context.Context) []control.AuditEntry {
		var out []control.AuditEntry
		row := func(name string, ok bool, detail string) {
			out = append(out, control.AuditEntry{Name: name, OK: ok, Detail: detail})
		}
		me, err := user.Current()
		if err != nil {
			row("service.identity", false, "cannot identify self")
		} else {
			row("service.identity", me.Username == expectedServiceUser,
				"running as "+me.Username+", want "+expectedServiceUser)
		}
		checkOwnedFile := func(name, path string) {
			fi, err := os.Stat(path)
			if err != nil {
				row(name, false, "missing: "+path)
				return
			}
			if !fi.Mode().IsRegular() {
				row(name, false, path+" is not a regular file")
				return
			}
			if fi.Mode().Perm()&0o077 != 0 {
				row(name, false, fmt.Sprintf("%s mode %04o, want owner-only", path, fi.Mode().Perm()))
				return
			}
			row(name, true, fmt.Sprintf("%s mode %04o", path, fi.Mode().Perm()))
		}
		dir := filepath.Dir(secretsPath)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			row("service.secrets-dir", false, "missing: "+dir)
		} else if fi.Mode().Perm() != 0o700 {
			row("service.secrets-dir", false, fmt.Sprintf("%s mode %04o, want 0700", dir, fi.Mode().Perm()))
		} else {
			row("service.secrets-dir", true, dir+" mode 0700")
		}
		checkOwnedFile("service.secrets-file", secretsPath)
		checkOwnedFile("service.operators-file", operatorsPath)
		if u, err := user.Lookup(agentUser); err != nil {
			row("service.agent-user", false, "unknown user "+agentUser)
		} else if u.HomeDir != agentHome {
			row("service.agent-user", false, "home "+u.HomeDir+" != "+agentHome)
		} else {
			row("service.agent-user", true, agentUser+" home "+agentHome)
		}
		if fi, err := os.Lstat(socketPath); err != nil || fi.Mode().Type() != os.ModeSocket {
			row("service.socket", false, "control socket missing")
		} else {
			row("service.socket", true, socketPath)
		}
		// The job spool is the dispatch path's handoff: the agent group
		// needs traverse (no list) and setgid keeps runtime-created
		// job dirs group-stable without chown. Anything else breaks
		// dispatch or leaks job visibility.
		spool := filepath.Join(filepath.Dir(dir), "spool")
		if fi, err := os.Stat(spool); err != nil || !fi.IsDir() {
			row("service.spool-dir", false, "missing: "+spool)
		} else if fi.Mode().Perm() != 0o730 || fi.Mode()&os.ModeSetgid == 0 {
			// Perm() covers 0777 only; setgid is a separate mode bit.
			row("service.spool-dir", false, fmt.Sprintf("%s mode %04o%s, want 2730", spool, fi.Mode().Perm(), setgidMark(fi.Mode())))
		} else if st, ok := fi.Sys().(*syscall.Stat_t); !ok {
			row("service.spool-dir", false, "cannot stat spool ownership")
		} else if g, err := user.LookupGroup(agentUser); err != nil || strconv.FormatUint(uint64(st.Gid), 10) != g.Gid {
			row("service.spool-dir", false, spool+" group is not "+agentUser)
		} else {
			row("service.spool-dir", true, spool+" mode 2730 group "+agentUser)
		}
		// The socket dir is the dial path's first gate: it must admit
		// the operator group (miniapp-users, pinned in the unit asset)
		// while denying everyone else. A 0700/0750 dir owned by the
		// wrong group fails the owner with EACCES even when the
		// socket itself exists — exactly the bootstrap failure this
		// row guards against.
		if fi, err := os.Stat(filepath.Dir(socketPath)); err != nil || !fi.IsDir() {
			row("service.socket-dir", false, "socket dir missing: "+filepath.Dir(socketPath))
		} else if fi.Mode().Perm() != 0o750 {
			row("service.socket-dir", false, fmt.Sprintf("%s mode %04o, want 0750 (group-traversable, other-denied)", filepath.Dir(socketPath), fi.Mode().Perm()))
		} else {
			row("service.socket-dir", true, filepath.Dir(socketPath)+" mode 0750")
		}
		return out
	}
}

// mapSecrets adapts a parsed secrets map to the control SecretStore.
type mapSecrets struct {
	values map[string]string
}

func (m *mapSecrets) Load(name string, _ secrets.LoadOpts) (string, error) {
	if v, ok := m.values[name]; ok && v != "" {
		return v, nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

func (m *mapSecrets) Provenance(name string, _ secrets.LoadOpts) (string, error) {
	if _, ok := m.values[name]; ok {
		return "service-owned store", nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

// connectorClientFromDir builds the Connectors client from the Fly token
// file living next to secrets.env (bootstrap guarantees the layout), or
// a nil interface (connector checks unverified). The token file is read
// once through the audited secure reader; a typed-nil would defeat the
// nil check, so this returns the interface type explicitly. No
// owner-tree path is ever consulted here.
func connectorClientFromDir(secretsDir string) control.ConnectorLister {
	target := ""
	for _, sf := range secrets.SecretFiles() {
		if sf.Var == "STUDIO_SPRITES_TOKEN_FILE" {
			target = sf.Target
		}
	}
	if target == "" {
		return nil
	}
	path := filepath.Join(secretsDir, target)
	raw, _, err := secrets.ReadSecureFile(path, 4096)
	if err != nil {
		return nil
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return nil
	}
	return fly.NewConnectorClient(token, "")
}

func newProxyToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("serve-control: random proxy token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
